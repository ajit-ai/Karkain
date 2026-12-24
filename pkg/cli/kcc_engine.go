package cli

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"karkain/pkg/codegen"
	"karkain/pkg/pm"
	"karkain/pkg/stdlibpath"
)

// winsockLibFlag returns "-lws2_32" on Windows hosts so native programs linking
// the net builtins resolve Winsock symbols (MinGW gcc ignores
// #pragma comment(lib, ...)). On POSIX hosts Winsock is not used and the flag
// is empty so links never reference a nonexistent library.
func winsockLibFlag() string {
	if runtime.GOOS == "windows" {
		return "-lws2_32"
	}
	return ""
}

// tlsLibFlags returns the platform libraries required by a generated C23
// program that calls https_request. WinHTTP supplies Schannel-backed TLS on
// Windows; OpenSSL supplies it elsewhere. The flags are appended to every kcc
// link path because the kcc compiler cannot tell the gate from the driver
// whether a program uses the builtin.
func tlsLibFlags() []string {
	if runtime.GOOS == "windows" {
		return []string{"-lwinhttp"}
	}
	return []string{"-lssl", "-lcrypto"}
}

// sqliteSourceArgs adds the vendored amalgamation when the generated C text
// actually calls a sqlite_* builtin. kcc cannot otherwise know whether the
// program needs a database driver, and unconditional compilation would slow
// every unrelated build.
func sqliteSourceArgs(cFile string) ([]string, error) {
	data, err := os.ReadFile(cFile)
	if err != nil {
		return nil, err
	}
	if !bytes.Contains(data, []byte("karkain_sqlite_open(")) {
		return nil, nil
	}
	src, err := codegen.WriteSQLiteVendor(filepath.Dir(cFile))
	if err != nil {
		return nil, err
	}
	args := []string{src}
	if runtime.GOOS != "windows" {
		args = append(args, "-Wno-discarded-qualifiers", "-ldl", "-lpthread")
	}
	return args, nil
}

// EngineKind selects which front end powers the check/build/run commands.
// Phase 95: the self-hosted compiler (kcc, bootstrapped from src/compiler) is
// the primary engine for lex + parse + C codegen. The Go front end remains the
// fallback for the LSP, test runner and tooling that still depend on parse ASTs.
type EngineKind int

const (
	// EngineGo uses the in-tree Go front end (pkg/lexer + pkg/parser + pkg/codegen).
	EngineGo EngineKind = iota
	// EngineKCC uses the self-hosted compiler binary produced from src/compiler.
	EngineKCC
)

// EngineFromEnv resolves the engine selection. Phase 97: the self-hosted
// engine (kcc) is the DEFAULT engine. KARKAIN_ENGINE=go explicitly selects the
// Go front end; anything else (and no value) uses kcc. The parity gates
// (phase95/phase96) prove kcc reproduces the conformance corpus, probe goldens
// and the test runner, so routing the core pipeline through kcc by default is
// safe while keeping the Go engine reachable.
func EngineFromEnv() EngineKind {
	if v := os.Getenv("KARKAIN_ENGINE"); v == "go" || v == "Go" || v == "GO" {
		return EngineGo
	}
	return EngineKCC
}

// EngineFlag recomputes the engine after a CLI --engine flag was parsed.
// Valid values: "go" and "kcc". Returns the resolved kind or an error for an
// unrecognized value.
func EngineFlag(v string) (EngineKind, error) {
	switch v {
	case "go":
		return EngineGo, nil
	case "kcc":
		return EngineKCC, nil
	default:
		return EngineGo, fmt.Errorf("unknown engine %q (supported: go, kcc)", v)
	}
}

// kccTargetPreflight validates every @target(...) attribute in the assembled
// source with the Go front-end analyzer before the self-hosted engine runs.
// kcc preserves the attribute as an inert C comment (Phase 98) and cannot
// reject an unknown target by itself, so the Go NPU analyzer is the semantic
// authority here, just as it is for `kark check` on the Go engine. When it
// reports, the diagnostics have been rendered and the caller must terminate
// with ExitCompile (the check path) so `@target(unknown)` never silently
// compiles into an inert comment.
func kccTargetPreflight(file, src string) (bool, int) {
	diags := npuTargetDiagnostics(file, src)
	if len(diags) == 0 {
		return false, 0
	}
	renderDiagnostics(src, diags)
	return true, len(diags)
}

// kccStagedPreflight runs npuTargetDiagnostics over every .kark file staged in
// a sandbox directory (used by the self-hosted test runner for mirrored test
// dirs), returning the aggregate failure count so the caller can stop before
// kcc compiles inert @target comments.
func kccStagedPreflight(dir string) (bool, int) {
	bad := 0
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".kark") {
			return nil
		}
		b, _ := os.ReadFile(path)
		if bFailed, n := kccTargetPreflight(path, string(b)); bFailed {
			bad += n
		}
		return nil
	})
	return bad > 0, bad
}

// kccRepoRoot locates the Karkain repository root (the directory containing
// cmd/kark and src/compiler). It walks upward from the working directory so
// the CLI can find src/compiler when invoked from a subdirectory.
func kccRepoRoot() string {
	// Walk from (1) the current working directory, (2) the directory holding
	// this CLI binary, and (3) the compile-time source directory baked into the
	// binary by runtime.Caller. `kark new` (Phase 221 kcc ownership) runs in a
	// fresh temp CWD with a test-built CLI in another temp dir, so only (3)
	// locates the repo whose src/compiler the CLI was built from. Installed
	// release binaries whose build tree no longer exists still return ""
	// honestly; KARKAIN_KCC remains the explicit override.
	starts := make([]string, 0, 3)
	if wd, err := os.Getwd(); err == nil {
		starts = append(starts, wd)
	}
	if exe, err := os.Executable(); err == nil {
		starts = append(starts, filepath.Dir(exe))
	}
	if _, file, _, ok := runtime.Caller(0); ok {
		starts = append(starts, filepath.Dir(file))
	}
	for _, start := range starts {
		dir := start
		for {
			if _, err := os.Stat(filepath.Join(dir, "src", "compiler", "main.kark")); err == nil {
				return dir
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return ""
}

// kccBinaryPath resolves the self-hosted compiler binary. Resolution order:
//  1. KARKAIN_KCC environment variable (explicit path, never built)
//  2. <kccRepoRoot>/kcc[.exe] â€” built on demand when src/compiler is present
//
// When building is required but impossible (no repo, no gcc), an error is
// returned so callers can fall back or report the missing engine.
func kccBinaryPath(w io.Writer) (string, error) {
	if env := os.Getenv("KARKAIN_KCC"); env != "" {
		if _, err := os.Stat(env); err != nil {
			return "", fmt.Errorf("KARKAIN_KCC points to missing binary %q", env)
		}
		return env, nil
	}
	root := kccRepoRoot()
	if root == "" {
		return "", fmt.Errorf("cannot locate src/compiler to build the self-hosted engine (set KARKAIN_KCC)")
	}
	bin := filepath.Join(root, "kcc.exe")
	if _, err := os.Stat(bin); err == nil && !kccStale(root, bin) {
		return bin, nil
	}
	return buildKCC(root, w)
}

// kccStale reports whether the on-disk kcc binary predates any of the
// self-hosted sources it was compiled from. A stale binary silently produces
// incorrect output, so the engine rebuilds whenever a src/compiler/*.kark
// source is newer than the binary.
func kccStale(root, bin string) bool {
	binInfo, err := os.Stat(bin)
	if err != nil {
		return true
	}
	srcDir := filepath.Join(root, "src", "compiler")
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return true
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".kark") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return true
		}
		if info.ModTime().After(binInfo.ModTime()) {
			return true
		}
	}
	return false
}

// buildKCC bootstraps the self-hosted compiler: it compiles src/compiler via
// the Go bootstrap compiler into C23, then links the stage-1 binary with gcc.
// Produces <root>/kcc.exe (gitignored build artifact).
func buildKCC(root string, w io.Writer) (string, error) {
	karkain, err := bootstrapKarkainBinary(root, w)
	if err != nil {
		return "", err
	}
	if _, err := exec.LookPath("gcc"); err != nil {
		return "", fmt.Errorf("gcc not available to build the self-hosted engine")
	}

	srcDir := filepath.Join(root, "src", "compiler")
	if _, err := os.Stat(filepath.Join(srcDir, "main.kark")); err != nil {
		return "", fmt.Errorf("src/compiler not found (not in a Karkain repo?)")
	}

	buildCmd := exec.Command(karkain, "build", filepath.Join(srcDir, "main.kark"))
	buildCmd.Dir = srcDir
	// Bootstrap contract: stage-1 must emit src/compiler/main.c through the Go
	// front end (pkg/bootstrap forceGoEngine). Pinning the engine here prevents
	// a default-kcc re-entry that would otherwise recurse through buildKCC when
	// the on-disk kcc.exe is stale (the very condition this rebuild is fixing).
	buildCmd.Env = append(os.Environ(), "KARKAIN_ENGINE=go")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("stage-1 build failed: %v\n%s", err, string(out))
	}

	stage1 := filepath.Join(srcDir, "main.c")
	bin := filepath.Join(root, "kcc.exe")
	linkArgs := []string{"-std=c99", "-x", "c", "-D_POSIX_C_SOURCE=200809L", stage1, "-o", bin, "-lgmp", "-lm", winsockLibFlag()}
	linkArgs = append(linkArgs, tlsLibFlags()...)
	sqliteArgs, serr := sqliteSourceArgs(stage1)
	if serr != nil {
		return "", fmt.Errorf("stage-1 SQLite source setup failed: %v", serr)
	}
	linkArgs = append(linkArgs, sqliteArgs...)
	linkCmd := exec.Command("gcc", linkArgs...)
	linkCmd.Dir = srcDir
	if out, err := linkCmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("stage-1 link failed: %v\n%s", err, string(out))
	}
	if w != nil {
		fmt.Fprintf(w, "bootstrapped self-hosted engine: %s\n", bin)
	}
	return bin, nil
}

// runKCC executes the self-hosted compiler binary with the given arguments and
// returns its combined output (stdout + stderr).
func runKCC(bin string, args ...string) (string, int) {
	return runKCCDir(bin, "", args...)
}

// KCCNativeSupported asks the SELF-HOSTED compiler whether a program can be
// lowered to a native image, using the same scan/plan as a real build but
// without emitting or writing anything. It is the only authority used for an
// implicit native default; a refusal keeps the historical C23 path.
func KCCNativeSupported(file string) bool {
	bin, err := kccBinaryPath(io.Discard)
	if err != nil {
		return false
	}
	// The probe must see EXACTLY the source KCCRunCommand would hand to kcc.
	// In particular trait/impl syntax is stripped by Go-side staging: feeding
	// the raw file to kcc makes its parser hang (measured: 90s timeout on a
	// trait program), which surfaced as a 5-minute gate timeout.
	sandbox, err := os.MkdirTemp("", "karkain-kcc-native-check")
	if err != nil {
		return false
	}
	defer func() {
		for i := 0; i < 25; i++ {
			if err := os.RemoveAll(sandbox); err == nil {
				return
			}
			os.RemoveAll(sandbox)
		}
	}()
	staged, err := kccStageInput(file, sandbox)
	if err != nil {
		return false
	}
	if err := applyKCCBridge(staged); err != nil {
		return false
	}
	out, code := runKCC(bin, "native-check", staged, "--target", NativeHostTarget())
	return code == 0 && strings.Contains(out, "[ok] native supported")
}

// runKCCDir is runKCC with a working directory (used to sandbox kcc's
// synthesized test-driver artifacts).
func runKCCDir(bin, dir string, args ...string) (string, int) {
	cmd := exec.Command(bin, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = -1
		}
	}
	return strings.TrimSpace(string(out)), code
}

// kccCheckPreflight runs the self-hosted engine's checker over an assembled
// source file. When the program is semantically invalid, the checker's
// diagnostics (error[K1xx] lines) are returned so `kark build`/`kark run`
// reject it with the same clean report and ExitCompile the check path uses —
// never raw gcc noise about an undeclared identifier. Returns ok=true (with
// the [ok] confirmation) when the checker is clean.
func kccCheckPreflight(bin, checkFile string) (ok bool, out string) {
	out, code := runKCC(bin, "check", checkFile)
	if code == 0 && strings.Contains(out, "[ok]") {
		return true, out
	}
	return false, out
}

// KCCCheckCommand routes `kark check` through the self-hosted engine. The
// corpus contract is the same as the Go path: parsing had better be clean.
// Phase 97: the source is assembled (manifest dependencies + siblings) into a
// temp file so kcc check validates the full project, matching the Go check
// pipeline (resolveSourcesCheck).
func KCCCheckCommand(w io.Writer, file string, verbose bool) CommandResult {
	// Phase 105: run the Go-side multi-file syntax preflight before handing to
	// the self-hosted engine, so BOTH engine paths surface every recoverable
	// syntax error in one invocation with precise per-file spans. Consistent
	// with kccTargetPreflight, which already runs Go-side for both engines.
	if errDiags := projectSyntaxDiagnostics(file); len(errDiags) > 0 {
		renderDiagnostics("", errDiags)
		return CommandResult{ExitCode: ExitCompile, Message: checkStageMessage(checkStageSyntax, len(errDiags))}
	}
	bin, err := kccBinaryPath(w)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: err.Error()}
	}
	prog, err := kccAssembleSource(file)
	if err != nil {
		return CommandResult{ExitCode: ExitFailure, Message: err.Error()}
	}
	if bad, n := kccTargetPreflight(file, prog); bad {
		return CommandResult{ExitCode: ExitCompile, Message: checkStageMessage(checkStageSema, n)}
	}
	sandbox, err := os.MkdirTemp("", "karkain-kcc-check")
	if err != nil {
		return CommandResult{ExitCode: ExitFailure, Message: err.Error()}
	}
	defer func() {
		for i := 0; i < 25; i++ {
			if err := os.RemoveAll(sandbox); err == nil {
				return
			}
			os.RemoveAll(sandbox)
		}
	}()
	// Phase 122: flat projects are staged (root + siblings + stdlib tree) so the
	// self-hosted engine's own assembler (assembleProject) composes the input;
	// everything else keeps the legacy single assembled file.
	checkFile, err := kccStageInput(file, sandbox)
	if err != nil {
		return CommandResult{ExitCode: ExitFailure, Message: err.Error()}
	}
	if err := applyKCCBridge(checkFile); err != nil {
		return CommandResult{ExitCode: ExitFailure, Message: err.Error()}
	}
	// v1.3.0 GA S2-A: the final validation is performed by the native Karkain
	// orchestration layer in src/compiler/kark_cli.kark. The Go-side preflight,
	// staging and trait bridge above remain TEMPORARY launcher/reference steps
	// until S3; there is no Go fallback if this invocation fails.
	out, code := runKCC(bin, "kark-check", checkFile)
	if code == 0 && strings.Contains(out, "[ok]") {
		return CommandResult{ExitCode: ExitSuccess, Message: out}
	}
	return CommandResult{ExitCode: ExitCompile, Message: out}
}

// KCCBuildCommand routes `kark build` through the self-hosted engine. It
// compiles the Karkain source to C23 and, unless compile-only, links a native
// executable with gcc. Phase 97: the Go-side assembler (resolveSources) pulls in
// manifest dependencies and sibling modules so the self-hosted engine compiles
// the full project, not just the root file. Assembly happens in a temp sandbox
// (as KCCRunCommand does) so kcc only ever loads the single assembled file and
// build artifacts never sit next to the source.
func KCCBuildCommand(w io.Writer, file, outputPath string, cfg codegen.Config, verbose bool) CommandResult {
	// Phase: run the Go-side multi-file syntax preflight before handing to the
	// self-hosted engine, exactly as KCCCheckCommand does. Without it, `build`
	// relied solely on kcc's own parser, which silently recovered several
	// malformed inputs (bare '@', `1 @ 2`, missing '}'/')', unterminated
	// strings) and produced an image — an invalid program that "built". The Go
	// reference parser is the authoritative syntax gate, so both engine paths
	// now reject the same inputs with precise per-file spans.
	if errDiags := projectSyntaxDiagnostics(file); len(errDiags) > 0 {
		renderDiagnostics("", errDiags)
		return CommandResult{ExitCode: ExitCompile, Message: checkStageMessage(checkStageSyntax, len(errDiags))}
	}
	bin, err := kccBinaryPath(w)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: err.Error()}
	}
	prog, err := kccAssembleSource(file)
	if err != nil {
		return CommandResult{ExitCode: ExitFailure, Message: err.Error()}
	}
	if bad, n := kccTargetPreflight(file, prog); bad {
		return CommandResult{ExitCode: ExitCompile, Message: checkStageMessage(checkStageSema, n)}
	}

	sandbox, err := os.MkdirTemp("", "karkain-kcc-build")
	if err != nil {
		return CommandResult{ExitCode: ExitFailure, Message: err.Error()}
	}
	defer func() {
		for i := 0; i < 25; i++ {
			if err := os.RemoveAll(sandbox); err == nil {
				return
			}
			os.RemoveAll(sandbox)
		}
	}()
	base := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	// Phase 122: same staging decision as KCCCheckCommand — the self-hosted
	// engine assembles flat projects itself inside the sandbox.
	srcFile, err := kccStageInput(file, sandbox)
	if err != nil {
		return CommandResult{ExitCode: ExitFailure, Message: err.Error()}
	}
	if err := applyKCCBridge(srcFile); err != nil {
		return CommandResult{ExitCode: ExitFailure, Message: err.Error()}
	}

	// Phase 117: same self-hosted checker gate as KCCRunCommand.
	if ok, chkOut := kccCheckPreflight(bin, srcFile); !ok {
		return CommandResult{ExitCode: ExitCompile, Message: chkOut}
	}

	// v1.2.x: native-first build. When no explicit --target was given (cfg.Target
	// is "native", "" or "c23"), resolve to the host's native target and ask kcc
	// to emit a C-free image first. Only if kcc refuses (K145, a construct it
	// cannot lower yet) do we fall back to the historical C23/gcc path. An
	// explicit --target c23 skips the native attempt entirely.
	effectiveTarget := cfg.Target
	nativeFirst := false
	implicitTarget := false
	switch effectiveTarget {
	case "", "native":
		effectiveTarget = NativeHostTarget()
		nativeFirst = true
		implicitTarget = true
	case "c23":
		nativeFirst = false
	default:
		if IsNativeTarget(effectiveTarget) {
			nativeFirst = true
		}
	}

	if nativeFirst {
		cfg.Target = effectiveTarget
		res := KCCNativeBuildCommand(file, outputPath, cfg, verbose)
		declined := res.ExitCode == ExitCompile || res.ExitCode == ExitEnv
		// K145 is the native driver's "not lowered" refusal; K139 is the KIR
		// decoder's "cannot represent this construct" refusal. Since v1.2.40
		// the production build lowers through KIR, so a construct the decoder
		// does not understand (e.g. spawn) arrives as K139. Treating only K145
		// as a decline made an implicit native build fail instead of taking the
		// documented C23 fallback with disclosure.
		nativeDeclined := strings.Contains(res.Message, "K145") || strings.Contains(res.Message, "K139")
		if declined && nativeDeclined && implicitTarget {
			// Native was attempted first and explicitly declined this program.
			// Disclose the switch on stderr even without --verbose: falling
			// back silently would claim a backend that did not produce the image.
			reason := strings.TrimSpace(strings.Split(res.Message, "\n")[0])
			fmt.Fprintf(os.Stderr, "native backend declined; using c23 backend: %s\n", reason)
		} else {
			return res
		}
	}

	out, code := runKCC(bin, "build", srcFile, "--target", "c23")
	if code != 0 || !strings.Contains(out, "[ok]") {
		return CommandResult{ExitCode: ExitCompile, Message: out}
	}
	// kcc writes the C23 artifact next to the assembled source, in the sandbox.
	artifact := replaceExt(srcFile, ".c23")

	if cfg.CompileOnly {
		// Surface the C artifact next to the source like the classic kcc
		// contract (src/<base>.c23) so --compile-only callers can consume it.
		userC23 := replaceExt(file, ".c23")
		if data, rerr := os.ReadFile(artifact); rerr == nil {
			_ = os.WriteFile(userC23, data, 0o644)
		}
		return CommandResult{ExitCode: ExitSuccess, Message: out}
	}

	exe := outputPath
	if exe == "" {
		exe = filepath.Join(filepath.Dir(file), base)
		if filepath.Ext(exe) == "" {
			exe += ".exe"
		}
	}
	sqliteArgs, serr := sqliteSourceArgs(artifact)
	if serr != nil {
		return CommandResult{ExitCode: ExitCompile, Message: fmt.Sprintf("SQLite source setup failed: %v", serr)}
	}

	// v1.2.37: a content-addressed kcc artifact cache. The source identity is
	// the exact generated C23 text; the compiler identity is the kcc binary's
	// SHA-256. A hit writes the cached executable and skips gcc entirely.
	cacheKey := ""
	var cacheMeta *kccCacheMeta
	if kccCacheEnabled() {
		if data, rerr := os.ReadFile(artifact); rerr == nil {
			if m, merr := kccCacheMetaFor("c23", filepath.Base(srcFile), data, bin, kccCacheC23Flags(cfg, sqliteArgs)); merr == nil {
				cacheMeta = m
				cacheKey = kccCacheKey(m)
				if cached, _, ok := kccCacheLoad(cacheKey, m, nil); ok {
					if werr := kccCacheWriteArtifact(exe, cached); werr != nil {
						return CommandResult{ExitCode: ExitFailure, Message: fmt.Sprintf("restore cached kcc artifact: %v", werr)}
					}
					if verbose {
						kccCacheNote(w, "c23")
					}
					return CommandResult{ExitCode: ExitSuccess, Message: out}
				}
			}
		}
	}

	if _, err := exec.LookPath("gcc"); err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: "gcc not available to link the self-hosted engine output"}
	}
	// Phase 137: -std=c2x like the Go reference backend (the embedded
	// concurrency runtime needs C11 atomics on this link path too).
	linkArgs := []string{"-std=c2x", codegen.ProfileOptFlag(cfg.Profile), "-x", "c", "-D_POSIX_C_SOURCE=200809L", artifact, "-o", exe, "-lgmp", "-lm", winsockLibFlag()}
	linkArgs = append(linkArgs, tlsLibFlags()...)
	linkArgs = append(linkArgs, sqliteArgs...)
	linkCmd := exec.Command("gcc", linkArgs...)
	if lout, err := linkCmd.CombinedOutput(); err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: fmt.Sprintf("gcc link failed: %v\n%s", err, string(lout))}
	}
	if cacheKey != "" && cacheMeta != nil {
		if exeData, rerr := os.ReadFile(exe); rerr == nil {
			_ = kccCacheStore(cacheKey, cacheMeta, exeData, "")
		}
	}
	if verbose && w != nil {
		fmt.Fprintf(w, "linked %s\n", exe)
	}
	return CommandResult{ExitCode: ExitSuccess, Message: out}
}

// kccAssembleSource returns the fully assembled Karkain source for a target
// file, mirroring the Go engine's module-aware loader (resolveSourcesRun):
// import-driven module assembly first (stdlib/local/registered modules via the
// module graph), falling back to the classic paths (project manifest
// dependencies + same-directory sibling modules upstream, root last) when the
// entry file declares no imports. Module import declarations
// (`import std.string`, `import math`) are then stripped from the text because
// the self-hosted parser only understands bare module names — `import math` —
// and chokes on the dotted stdlib names; all imported units are already
// present in the assembled text, so the declarations are pure surface syntax
// for the entry file. C import blocks (`import "C" { ... }`) are preserved.
func kccAssembleSource(file string) (string, error) {
	text, err := resolveSourcesRun(file)
	if err != nil {
		return "", err
	}
	re := regexp.MustCompile(`(?m)^[ \t]*import[ \t]+[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z0-9_]+)*[ \t]*\r?$`)
	text = re.ReplaceAllString(text, "")
	// v1.2.26 S4b-2: lower trait/impl declarations for the self-hosted
	// parser (Go side keeps the real declarations and their validation).
	return stripTraitImplForKCC(text), nil
}

// ---- Phase 122: flat project detection and sandbox mirroring ----

// dirHasKark reports whether dir contains at least one .kark entry.
func dirHasKark(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".kark") {
			return true
		}
	}
	return false
}

// findKarkainStdlib resolves the standard-library tree through the shared
// marker-gated policy. startDir is canonicalised by stdlibpath.Find, so a
// relative entry path from a subdirectory finds the same library as an
// absolute path, and installed/external projects can use KARKAIN_STDLIB or a
// stdlib tree adjacent to the executable.
func findKarkainStdlib(startDir string) string {
	return stdlibpath.Find(startDir)
}

// stageStdlibModules mirrors every canonical stdlib module into the sandbox's
// lib/ directory so the self-hosted assembler resolves std.* imports from the
// same tree the Go front end used. It is a no-op when no stdlib is findable;
// the module resolver then reports the missing module by name.
func stageStdlibModules(sandbox, startDir string) error {
	root := findKarkainStdlib(startDir)
	if root == "" {
		return nil
	}
	subs, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, sub := range subs {
		if !sub.IsDir() {
			continue
		}
		name := sub.Name()
		if _, serr := os.Stat(filepath.Join(root, name, name+".kark")); serr != nil {
			continue
		}
		if err := copyKarkDir(filepath.Join(root, name), filepath.Join(sandbox, "lib", name)); err != nil {
			return err
		}
	}
	return nil
}

// copyFileContents copies a file's bytes to dstPath.
func copyFileContents(srcPath, dstPath string) error {
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}
	return os.WriteFile(dstPath, data, 0o644)
}

// copyKarkDir copies every *.kark file from srcDir into dstDir (created),
// skipping subdirectories.
func copyKarkDir(srcDir, dstDir string) error {
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".kark") {
			continue
		}
		if err := copyFileContents(filepath.Join(srcDir, e.Name()), filepath.Join(dstDir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

// flatAssemblyEligible reports whether a target's project is FLAT: compilable
// by the self-hosted engine's own assembler (assembleProject in
// src/compiler/main.kark) with no Go-side module-graph assistance. A
// project is flat when it is not a manifest/workspace project (karkain.toml
// present), its root parses, and every declared import is either a
// standard-library name (std.*, with a stdlib tree available) or resolves to a
// sibling <name>.kark file or <name>/ directory of .kark files. Everything
// else keeps the legacy Go module-aware assembly.
func flatAssemblyEligible(targetFile string) (bool, error) {
	root := effectiveRootFile(targetFile)
	if proj, err := pm.FindProjectRoot(filepath.Dir(root)); err == nil {
		if _, serr := os.Stat(filepath.Join(proj, pm.ManifestFile)); serr == nil {
			return false, nil
		}
	}
	data, err := os.ReadFile(root)
	if err != nil {
		return false, err
	}
	prog := parseProgramStrict(string(data))
	if prog == nil {
		return false, nil
	}
	if len(prog.Imports) == 0 {
		return true, nil
	}
	dir := filepath.Dir(root)
	for _, imp := range prog.Imports {
		if strings.HasPrefix(imp.Name, "std.") {
			if findKarkainStdlib(dir) == "" {
				return false, nil
			}
			continue
		}
		if info, serr := os.Stat(filepath.Join(dir, imp.Name+".kark")); serr == nil && !info.IsDir() {
			continue
		}
		if dirHasKark(filepath.Join(dir, imp.Name)) {
			continue
		}
		return false, nil
	}
	return true, nil
}

// kccMirrorFlat stages a flat project's sources into the sandbox so the
// self-hosted engine's own assembler (assembleProject) composes the input
// text: the root file plus every sibling .kark, sibling module directories
// containing .kark files, and the standard-library tree under sandbox/lib are
// mirrored verbatim, then kcc is run on the staged root. Returns the staged
// root path. The file set is mirrored in sorted order so the assembly is
// deterministic and byte-identical to the legacy Go sibling join.
func kccMirrorFlat(targetFile, sandbox string) (string, error) {
	root := effectiveRootFile(targetFile)
	dir := filepath.Dir(root)
	base := filepath.Base(root)
	stagedRoot := filepath.Join(sandbox, base)
	if err := copyFileContents(root, stagedRoot); err != nil {
		return "", err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		if name == base {
			continue
		}
		srcPath := filepath.Join(dir, name)
		if strings.HasSuffix(name, ".kark") {
			if err := copyFileContents(srcPath, filepath.Join(sandbox, name)); err != nil {
				return "", err
			}
			continue
		}
		if info, serr := os.Stat(srcPath); serr == nil && info.IsDir() && dirHasKark(srcPath) {
			if err := copyKarkDir(srcPath, filepath.Join(sandbox, name)); err != nil {
				return "", err
			}
		}
	}
	if err := stageStdlibModules(sandbox, dir); err != nil {
		return "", err
	}
	return stagedRoot, nil
}

// pmWorkspaceRoot returns the nearest ancestor of dir (inclusive) holding
// a karkain.workspace.json marker, or "" when dir is not in a workspace
// (mirrors pm's unexported findWorkspaceRoot without importing internals).
func pmWorkspaceRoot(dir string) (string, error) {
	cur, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		if fi, serr := os.Stat(filepath.Join(cur, pm.WorkspaceFile)); serr == nil && !fi.IsDir() {
			return cur, nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", nil
		}
		cur = parent
	}
}

// kccMirrorProject stages a manifest-driven project for kcc-native assembly
// (Phase 144). Everything mirrors preserving paths relative to an anchor:
// the workspace root when the project lives in one, else the project dir
// itself. Mirrored: every *.kark, every karkain.toml, karkain.lock, and
// karkain.workspace.json. kcc reads the staged manifest/lock and resolves
// all dependency directories itself (projectDepSources in
// src/compiler/main.kark); Go injects NOTHING, so definitions cannot
// duplicate. Absolute-path dependencies resolve live (same-machine sandbox
// property) and are never staged. Registry/git cache dirs ride along
// inside the mirrored tree. Returns the staged root path.
func kccMirrorProject(projectDir, rootFile, sandbox string) (string, error) {
	anchor := projectDir
	if ws, err := pmWorkspaceRoot(projectDir); err == nil && ws != "" {
		anchor = ws
	}
	err := filepath.WalkDir(anchor, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		base := filepath.Base(path)
		if !strings.HasSuffix(base, ".kark") && base != pm.ManifestFile &&
			base != pm.LockFileName && base != pm.WorkspaceFile {
			return nil
		}
		rel, err := filepath.Rel(anchor, path)
		if err != nil {
			return nil
		}
		dst := filepath.Join(sandbox, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return copyFileContents(path, dst)
	})
	if err != nil {
		return "", err
	}
	// Manifest projects also need the standard library inside the sandbox:
	// the self-hosted assembler resolves std.* from <sandbox>/lib, and an
	// external project has no stdlib/ ancestor of its own.
	if err := stageStdlibModules(sandbox, projectDir); err != nil {
		return "", err
	}
	rel, err := filepath.Rel(anchor, rootFile)
	if err != nil {
		return "", err
	}
	return filepath.Join(sandbox, rel), nil
}

// kccStageInput composes the file the self-hosted engine will compile inside a
// sandbox and returns its absolute path. Manifest projects mirror for
// kcc-native assembly (Phase 144: kcc reads the staged manifest and resolves
// dependencies itself); flat projects mirror for the sibling assembler
// (Phase 122); otherwise the legacy Go module-aware assembler writes the
// single assembled file.
func kccStageInput(file, sandbox string) (string, error) {
	if proj, err := pm.FindProjectRoot(filepath.Dir(effectiveRootFile(file))); err == nil {
		if _, serr := os.Stat(filepath.Join(proj, pm.ManifestFile)); serr == nil {
			return kccMirrorProject(proj, effectiveRootFile(file), sandbox)
		}
	}
	flat, err := flatAssemblyEligible(file)
	if err != nil {
		return "", err
	}
	if flat {
		return kccMirrorFlat(file, sandbox)
	}
	prog, err := kccAssembleSource(file)
	if err != nil {
		return "", err
	}
	base := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	checkFile := filepath.Join(sandbox, base+".kark")
	if err := os.WriteFile(checkFile, []byte(prog), 0o644); err != nil {
		return "", err
	}
	return checkFile, nil
}

// kccTestSource returns the dependency-aware content for a test file: the
// project module scope (projectModuleSources — local/workspace/registry/git
// dependency sources + sibling modules without `func main`) prepended to the
// original file. Flat/non-project files return their verbatim content.
func kccTestSource(testFile string) (string, error) {
	orig, err := os.ReadFile(testFile)
	if err != nil {
		return "", err
	}
	modSrc, err := projectModuleSources(testFile)
	if err != nil {
		return "", err
	}
	if modSrc == "" {
		return string(orig), nil
	}
	return modSrc + "\n\n" + string(orig), nil
}

// kccMirrorTestDir recursively copies a test directory into dst, prepending the
// project module scope to every *_test.kark (dependency-aware test drivers).
// Non-test files are copied verbatim so the compiler/toolchain layout is
// preserved. Returns an error only when the source cannot be read.
func kccMirrorTestDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		srcPath := filepath.Join(src, e.Name())
		dstPath := filepath.Join(dst, e.Name())
		if e.IsDir() {
			if err := os.MkdirAll(dstPath, 0o755); err != nil {
				return err
			}
			if err := kccMirrorTestDir(srcPath, dstPath); err != nil {
				return err
			}
			continue
		}
		if strings.HasSuffix(e.Name(), "_test.kark") {
			prog, perr := kccTestSource(srcPath)
			if perr != nil {
				return perr
			}
			if werr := os.WriteFile(dstPath, []byte(prog), 0o644); werr != nil {
				return werr
			}
			continue
		}
		data, rerr := os.ReadFile(srcPath)
		if rerr != nil {
			return rerr
		}
		if werr := os.WriteFile(dstPath, data, 0o644); werr != nil {
			return werr
		}
	}
	return nil
}

// KCCRunCommand routes `kark run` through the self-hosted engine: build to
// C23, link with gcc, then execute the native binary and surface its output.
func KCCRunCommand(w io.Writer, file string, cfg codegen.Config, verbose bool) CommandResult {
	// Phase: same Go-side syntax preflight as KCCCheckCommand/KCCBuildCommand.
	// `run` is the default command and the default engine is kcc, so without
	// this gate a malformed program (bare '@', `1 @ 2`, missing '}'/')',
	// unterminated string) parsed by kcc's own error-recovering parser, linked,
	// and EXECUTED — the exact "invalid program builds and runs" defect. The Go
	// reference parser is authoritative; gate on it before any artifact exists.
	if errDiags := projectSyntaxDiagnostics(file); len(errDiags) > 0 {
		renderDiagnostics("", errDiags)
		return CommandResult{ExitCode: ExitCompile, Message: checkStageMessage(checkStageSyntax, len(errDiags))}
	}
	bin, err := kccBinaryPath(w)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: err.Error()}
	}
	base := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))

	// Work in a temp sandbox so build artifacts never sit next to the source.
	sandbox, err := os.MkdirTemp("", "karkain-kcc-run")
	if err != nil {
		return CommandResult{ExitCode: ExitFailure, Message: err.Error()}
	}
	defer func() {
		for i := 0; i < 25; i++ {
			if err := os.RemoveAll(sandbox); err == nil {
				return
			}
			os.RemoveAll(sandbox)
		}
	}()
	// Phase 122: same staging decision as KCCCheckCommand — the self-hosted
	// engine assembles flat projects itself inside the sandbox.
	copyPath, err := kccStageInput(file, sandbox)
	if err != nil {
		return CommandResult{ExitCode: ExitFailure, Message: err.Error()}
	}
	if err := applyKCCBridge(copyPath); err != nil {
		return CommandResult{ExitCode: ExitFailure, Message: err.Error()}
	}

	// Phase 117: gate on the self-hosted checker (like KCCCheckCommand) so a
	// semantically invalid program fails here with error[K1xx] + ExitCompile
	// instead of surfacing as a confusing gcc link failure exit code.
	if ok, chkOut := kccCheckPreflight(bin, copyPath); !ok {
		return CommandResult{ExitCode: ExitCompile, Message: chkOut}
	}

	out, code := runKCC(bin, "build", copyPath, "--target", "c23")
	if code != 0 || !strings.Contains(out, "[ok]") {
		return CommandResult{ExitCode: ExitCompile, Message: out}
	}
	c23 := replaceExt(copyPath, ".c23")
	exe := filepath.Join(sandbox, base+".exe")
	sqliteArgs, serr := sqliteSourceArgs(c23)
	if serr != nil {
		return CommandResult{ExitCode: ExitCompile, Message: fmt.Sprintf("SQLite source setup failed: %v", serr)}
	}

	// v1.2.37: same content-addressed kcc artifact cache as build. A hit
	// restores the previously linked executable into the sandbox and skips gcc.
	cacheKey := ""
	var cacheMeta *kccCacheMeta
	cacheHit := false
	if kccCacheEnabled() {
		if data, rerr := os.ReadFile(c23); rerr == nil {
			if m, merr := kccCacheMetaFor("c23", filepath.Base(copyPath), data, bin, kccCacheC23Flags(cfg, sqliteArgs)); merr == nil {
				cacheMeta = m
				cacheKey = kccCacheKey(m)
				if cached, _, ok := kccCacheLoad(cacheKey, m, nil); ok {
					if werr := kccCacheWriteArtifact(exe, cached); werr != nil {
						return CommandResult{ExitCode: ExitFailure, Message: fmt.Sprintf("restore cached kcc artifact: %v", werr)}
					}
					if verbose {
						kccCacheNote(w, "c23")
					}
					cacheHit = true
				}
			}
		}
	}

	if !cacheHit {
		if _, err := exec.LookPath("gcc"); err != nil {
			return CommandResult{ExitCode: ExitEnv, Message: "gcc not available to link the self-hosted engine output"}
		}
		// Phase 137: -std=c2x like the Go reference backend (the embedded
		// concurrency runtime needs C11 atomics on this link path too).
		linkArgs := []string{"-std=c2x", codegen.ProfileOptFlag(cfg.Profile), "-x", "c", "-D_POSIX_C_SOURCE=200809L", c23, "-o", exe, "-lgmp", "-lm", winsockLibFlag()}
		linkArgs = append(linkArgs, tlsLibFlags()...)
		linkArgs = append(linkArgs, sqliteArgs...)
		linkCmd := exec.Command("gcc", linkArgs...)
		if lout, err := linkCmd.CombinedOutput(); err != nil {
			return CommandResult{ExitCode: ExitEnv, Message: fmt.Sprintf("gcc link failed: %v\n%s", err, string(lout))}
		}
		if cacheKey != "" && cacheMeta != nil {
			if exeData, rerr := os.ReadFile(exe); rerr == nil {
				_ = kccCacheStore(cacheKey, cacheMeta, exeData, "")
			}
		}
	}

	runCmd := exec.Command(exe)
	// The program's stdout and stderr are DISTINCT streams and are kept
	// distinct. This used to be CombinedOutput() plus
	// strings.TrimSpace(...), which had two consequences a user could observe
	// on every `kark run`:
	//
	//   - the kcc build banner ("[ok] <file> -> <file>.c23 (c23)") was folded
	//     into the same string as the program's output, so a build diagnostic
	//     landed on the program's stdout and `kark run p.kark | ...` differed
	//     between the default engine and `--engine go`;
	//   - TrimSpace ate the program's trailing newline, and the CLI re-added it
	//     with fmt.Println, so the last line ended in a bare LF (0x0a) where
	//     the Go engine -- which streams the child with inherited stdio --
	//     emitted CRLF (0x0d 0x0a).
	//
	// The compiled programs were never wrong: a kcc-linked exe emits the same
	// bytes as a Go-linked one. The divergence was introduced entirely here,
	// which is why the Phase 114 corpus gate never saw it (it builds to
	// main.exe and runs that directly, capturing build output separately).
	//
	// The banner stays available for --verbose, on stderr, where a build
	// diagnostic belongs.
	var progOut, progErr bytes.Buffer
	runCmd.Stdout = &progOut
	runCmd.Stderr = &progErr
	runErr := runCmd.Run()
	if verbose && out != "" {
		fmt.Fprintln(os.Stderr, out)
	}

	// The program's stdout verbatim: no TrimSpace, so the exact bytes the
	// program wrote are what the CLI prints.
	msg := progOut.String()
	if runErr != nil {
		if detail := strings.TrimSpace(progErr.String()); detail != "" {
			if msg != "" {
				msg += "\n"
			}
			msg += detail
		} else if msg != "" {
			msg += "\n"
		} else {
			msg = fmt.Sprintf("Execution Error: %v", runErr)
		}
		return CommandResult{ExitCode: ExitFailure, Message: msg}
	}
	return CommandResult{ExitCode: ExitSuccess, Message: msg}
}

// kccSummaryRe matches the compact result line emitted by the self-hosted test
// runner (identical format to Go's summaryLine): "N passed; M failed; S skipped; T total".
var kccSummaryRe = regexp.MustCompile(`(\d+) passed;\s*(\d+) failed;\s*(\d+) skipped;\s*(\d+) total`)

// KCCTestCommand routes `kark test` through the self-hosted engine. kcc
// discovers *_test.kark files, synthesizes drivers and reports per-test
// PASS/FAIL plus the aggregate summary. Because the kcc process itself exits 0
// (generated main always returns 0), the Go wrapper maps the parsed summary to
// the ExitTest(4) exit code, exactly like TestCommandFiltered. The kcc process
// runs in a temp sandbox so its synthesized driver artifacts never land in the
// user's working directory. Phase 97: when the test files live inside a Karkain
// project, each test source is prefixed with the project module scope
// (projectModuleSources — manifest dependencies + sibling modules, no `func
// main`) so the self-hosted test drivers can exercise project code, matching
// the Go test pipeline. Flat/non-project directories are copied verbatim and
// behave exactly as before.
func KCCTestCommand(w io.Writer, testPath, filter string) CommandResult {
	bin, err := kccBinaryPath(w)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: err.Error()}
	}
	abs, err := filepath.Abs(testPath)
	if err != nil {
		abs = testPath
	}
	sandbox, err := os.MkdirTemp("", "karkain-kcc-test")
	if err != nil {
		return CommandResult{ExitCode: ExitFailure, Message: err.Error()}
	}
	defer func() {
		for i := 0; i < 25; i++ {
			if err := os.RemoveAll(sandbox); err == nil {
				return
			}
			os.RemoveAll(sandbox)
		}
	}()

	target := abs
	if info, serr := os.Stat(abs); serr == nil {
		if info.IsDir() {
			// Mirror the directory into the sandbox, injecting the project
			// module scope into each *_test.kark.
			if err := kccMirrorTestDir(abs, sandbox); err != nil {
				return CommandResult{ExitCode: ExitFailure, Message: err.Error()}
			}
			target = sandbox
		} else {
			prog, aerr := kccTestSource(abs)
			if aerr != nil {
				return CommandResult{ExitCode: ExitFailure, Message: aerr.Error()}
			}
			staged := filepath.Join(sandbox, filepath.Base(abs))
			if werr := os.WriteFile(staged, []byte(prog), 0o644); werr != nil {
				return CommandResult{ExitCode: ExitFailure, Message: werr.Error()}
			}
			target = staged
		}
	}

	// Preflight every staged test source: kcc treats @target(...) as inert C
	// comments, so invalid targets are rejected here before any test runs.
	if bad, n := kccStagedPreflight(sandbox); bad {
		return CommandResult{ExitCode: ExitCompile, Message: checkStageMessage(checkStageSema, n)}
	}

	args := []string{"test", target}
	if filter != "" {
		args = append(args, filter)
	}
	out, _ := runKCCDir(bin, sandbox, args...)
	out = strings.TrimSpace(out)

	// No test files / clean directory: mirror TestCommandFiltered.
	if strings.Contains(out, "No test files found.") {
		return CommandResult{ExitCode: ExitSuccess, Message: out}
	}
	m := kccSummaryRe.FindStringSubmatch(out)
	if m == nil {
		return CommandResult{ExitCode: ExitFailure, Message: out}
	}
	failed, _ := strconv.Atoi(m[2])
	if failed > 0 {
		return CommandResult{ExitCode: ExitTest, Message: out}
	}
	return CommandResult{ExitCode: ExitSuccess, Message: out}
}

// replaceExt swaps a path's extension for a new one while preserving the base.
func replaceExt(path, newExt string) string {
	return strings.TrimSuffix(path, filepath.Ext(path)) + newExt
}

// bootstrapKarkainBinary returns the Go bootstrap compiler binary, building
// root/karkain.exe on demand (mirrors buildBootstrap in phase88_test.go).
func bootstrapKarkainBinary(root string, w io.Writer) (string, error) {
	bin := filepath.Join(root, "karkain.exe")
	if _, err := os.Stat(bin); err == nil {
		return bin, nil
	}
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/karkain/")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("failed to build bootstrap compiler: %v\n%s", err, string(out))
	}
	if w != nil {
		fmt.Fprintf(w, "built bootstrap compiler: %s\n", bin)
	}
	return bin, nil
}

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
	// v1.3.0 GA TASK 1: public `kark check` is now owned end to end by the
	// native Karkain CLI (src/compiler/kark_cli.kark:karkCheckFile). Its own
	// assembleProject -> tokenize -> parseWithState -> typeCheckProgram ->
	// @target validation -> kirEmit/kirVerify pipeline performs assembly,
	// syntax, semantics and KIR verification with NO Go parsing, Go semantic
	// preflight, Go staging or applyKCCBridge. The Go CLI only resolves the
	// kcc binary and maps its output to the documented exit code.
	bin, err := kccBinaryPath(w)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: err.Error()}
	}
	out, code := runKCC(bin, "kark-check", file)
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
	// v1.3.0 GA TASK 2B1: the full public build contract lives in Karkain
	// (src/compiler/kark_cli.kark:karkPublicBuild, exposed as
	// `kcc kark-public-build`). No Go-side syntax preflight, source assembly,
	// applyKCCBridge, C23 generation, gcc link or artifact writing remains.
	// The Go CLI resolves kcc, provides a sandbox CWD for kcc's temporary C
	// artifact and maps the native [kark-exit] N status to the exit code.
	bin, err := kccBinaryPath(w)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: err.Error()}
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		abs = file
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

	// v1.2.37 / TASK 2D content-addressed cache of kcc-produced final
	// artifacts (C23 executables and C-free native images). The key is source
	// text + basename + kcc binary SHA + canonical flags (target, profile,
	// regalloc, gcc identity and host), so a hit proves the same compiler
	// would produce the same artifact. A native hit is validated with the
	// ORACLE's container parser before it can be restored. The Go side never
	// compiles, links, stages or writes an image from hex.
	nativeTarget := IsNativeTarget(cfg.Target)
	var cacheKey string
	var cacheMeta *kccCacheMeta
	cacheEligible := kccCacheEnabled() && !cfg.CompileOnly && (cfg.Target == "c23" || nativeTarget)
	if cacheEligible {
		if srcBytes, rerr := os.ReadFile(abs); rerr == nil {
			var m *kccCacheMeta
			var merr error
			var validate func([]byte) error
			noteTarget := "c23"
			if nativeTarget {
				m, _, merr = kccCacheMetaForNativeTarget(cfg.Target, cfg.Profile, filepath.Base(abs), srcBytes, bin)
				noteTarget = "native:" + cfg.Target
				validate = func(data []byte) error { return kccNativeValidateImage(data, cfg.Target) }
			} else {
				flags := kccCacheC23Flags(cfg, nil)
				m, merr = kccCacheMetaFor("c23", filepath.Base(abs), srcBytes, bin, flags)
			}
			if merr == nil {
				cacheMeta = m
				cacheKey = kccCacheKey(m)
				if cached, _, ok := kccCacheLoad(cacheKey, m, validate); ok {
					dst, perr := kccBuildOutputPath(abs, outputPath, cfg.Target)
					if perr != nil {
						return CommandResult{ExitCode: ExitFailure, Message: perr.Error()}
					}
					if werr := kccCacheWriteArtifact(dst, cached); werr != nil {
						return CommandResult{ExitCode: ExitFailure, Message: fmt.Sprintf("restore cached kcc artifact: %v", werr)}
					}
					if verbose {
						kccCacheNote(w, noteTarget)
					}
					msg := "[ok] " + dst
					if nativeTarget {
						// A cache hit restores bytes produced by kcc, so it MUST
						// still carry kcc's provenance and image marker: the frozen
						// 151 parity gates reject a provenance-less image as a
						// silent Go fallback regardless of its SHA.
						msg = fmt.Sprintf("%s %s (os=%s): %s\n%s%d bytes\n[ok] %s",
							kccNativeProvenance, cfg.Target, nativeTargetOSTag(cfg.Target),
							filepath.Base(abs), kccNativeImageMarker, len(cached), dst)
					}
					return CommandResult{ExitCode: ExitSuccess, Message: msg}
				}
			}
		}
	}

	args := []string{"kark-public-build", abs}
	if cfg.Target != "" {
		args = append(args, "--target", cfg.Target)
	}
	if outputPath != "" {
		outAbs, aerr := filepath.Abs(outputPath)
		if aerr == nil {
			outputPath = outAbs
		}
		args = append(args, "--output", outputPath)
	}
	if cfg.CompileOnly {
		args = append(args, "--compile-only")
	}
	if cfg.Profile != "" {
		args = append(args, "--profile", cfg.Profile)
	}
	if nativeTarget && natRegAllocArgs() != nil {
		args = append(args, "--regalloc")
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = sandbox
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	runErr := cmd.Run()
	if runErr != nil {
		if _, ok := runErr.(*exec.ExitError); !ok {
			return CommandResult{ExitCode: ExitEnv, Message: fmt.Sprintf("kark-public-build could not start: %v", runErr)}
		}
	}

	status := -1
	lines := strings.Split(strings.ReplaceAll(out.String(), "\r\n", "\n"), "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(line, "[kark-exit] ") {
			if n, perr := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "[kark-exit] "))); perr == nil {
				status = n
			}
			continue
		}
		kept = append(kept, line)
	}
	msg := strings.Join(kept, "\n")
	if verbose && errOut.Len() > 0 {
		fmt.Fprint(os.Stderr, errOut.String())
	}
	if status < 0 {
		if detail := strings.TrimSpace(errOut.String()); detail != "" {
			msg = strings.TrimRight(msg, "\n")
			if msg != "" {
				msg += "\n"
			}
			msg += detail
		} else if msg == "" {
			msg = fmt.Sprintf("Build Error: %v", runErr)
		}
		return CommandResult{ExitCode: ExitEnv, Message: msg}
	}
	if status == 3 {
		return CommandResult{ExitCode: ExitCompile, Message: msg}
	}
	if status != 0 {
		return CommandResult{ExitCode: ExitFailure, Message: msg}
	}
	if cacheKey != "" && cacheMeta != nil {
		dst, perr := kccBuildOutputPath(abs, outputPath, cfg.Target)
		if perr == nil {
			if data, rerr := os.ReadFile(dst); rerr == nil {
				if nativeTarget && kccNativeValidateImage(data, cfg.Target) != nil {
					return CommandResult{ExitCode: ExitFailure, Message: "kcc native image failed oracle container validation"}
				}
				_ = kccCacheStore(cacheKey, cacheMeta, data, "kcc")
			}
		}
	}
	return CommandResult{ExitCode: ExitSuccess, Message: msg}
}

// kccBuildOutputPath mirrors natPublicDefaultOutFor / natPublicDefaultOut in
// src/compiler/kark_cli.kark: an explicit C-free native target lands at
// <source dir>/build/<name><container ext>, while C23 and implicit builds keep
// <source dir>/<name>.exe. Cache hit, store and miss share this one helper.
func kccBuildOutputPath(abs, outputPath, target string) (string, error) {
	if outputPath != "" {
		return outputPath, nil
	}
	if IsNativeTarget(target) {
		return kccNativeOutputPath(abs, "", target)
	}
	base := strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs))
	return filepath.Join(filepath.Dir(abs), base+".exe"), nil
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

// KCCRunCommand routes `kark run` through the self-hosted engine's native
// orchestration (`src/compiler/kark_cli.kark:karkRunFile`, exposed as
// `kcc kark-run <file.kark>`).
//
// v1.3.0 GA TASK 2A: no Go-side syntax preflight, semantic preflight, source
// assembly/staging, applyKCCBridge, C23 generation, gcc link or child process
// execution remains here. The Go CLI only resolves the kcc binary, provides a
// sandbox working directory for kcc's own temporary C artifact, strips the
// native `[kark-exit] N` protocol line from program stdout, and maps that
// status to the documented exit code. All validation, compilation, linking and
// execution decisions belong to the .kark driver.
func KCCRunCommand(w io.Writer, file string, cfg codegen.Config, verbose bool) CommandResult {
	bin, err := kccBinaryPath(w)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: err.Error()}
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		abs = file
	}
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

	cmd := exec.Command(bin, "kark-run", abs)
	cmd.Dir = sandbox
	var progOut, progErr bytes.Buffer
	cmd.Stdout = &progOut
	cmd.Stderr = &progErr
	runErr := cmd.Run()
	if runErr != nil {
		if _, ok := runErr.(*exec.ExitError); !ok {
			return CommandResult{ExitCode: ExitEnv, Message: fmt.Sprintf("kark-run could not start: %v", runErr)}
		}
	}

	// Parse the native status protocol and strip it from program stdout
	// verbatim (no TrimSpace: the program's exact bytes are the contract).
	status := -1
	lines := strings.Split(strings.ReplaceAll(progOut.String(), "\r\n", "\n"), "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(line, "[kark-exit] ") {
			if n, perr := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "[kark-exit] "))); perr == nil {
				status = n
			}
			continue
		}
		kept = append(kept, line)
	}
	msg := strings.Join(kept, "\n")
	if verbose && progErr.Len() > 0 {
		fmt.Fprint(os.Stderr, progErr.String())
	}

	// The native driver always writes [kark-exit]; a missing status means the
	// compiler itself died rather than reporting a verdict.
	if status < 0 {
		if detail := strings.TrimSpace(progErr.String()); detail != "" {
			msg = strings.TrimRight(msg, "\n")
			if msg != "" {
				msg += "\n"
			}
			msg += detail
		} else if msg == "" {
			msg = fmt.Sprintf("Execution Error: %v", runErr)
		}
		return CommandResult{ExitCode: ExitEnv, Message: msg}
	}
	detail := strings.TrimSpace(kccStripCompilerDiagnostics(progErr.String()))
	if status != 0 {
		// gcc diagnostics (karkain_temp.c:<line>: warning: ..., source
		// excerpts, carets) are inherited on kcc's stderr while compiling.
		// They are compiler output, not the executed program's output, so
		// they must never reach the CLI's stdout message. Program diagnostics
		// emitted on stderr ("runtime error: ...", "assertion failed: ...")
		// are preserved verbatim, as is the child's exit status when the
		// program produced no output at all (matching the Go reference path).
		if detail != "" {
			msg = strings.TrimRight(msg, "\n")
			if msg != "" {
				msg += "\n"
			}
			msg += detail
		} else if msg == "" {
			msg = fmt.Sprintf("Execution Error: exit status %d", status)
		}
		if status == 3 || status == ExitCompile {
			return CommandResult{ExitCode: ExitCompile, Message: msg}
		}
		return CommandResult{ExitCode: ExitFailure, Message: msg}
	}
	return CommandResult{ExitCode: ExitSuccess, Message: msg}
}

// kccGCCDiagnosticRe matches gcc's own stderr diagnostics emitted while
// compiling karkain_temp.c: file:line:col: warning/error/note lines, numbered
// source excerpt lines ("  547 | ..."), bare bar lines and caret lines.
var kccGCCDiagnosticRe = regexp.MustCompile(`^(karkain_temp\.c:|\s*\d+\s*\||\s*\|\s|\s*\^)`)

func kccStripCompilerDiagnostics(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if kccGCCDiagnosticRe.MatchString(line) {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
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
	// v1.3.0 GA TASK 2C: discovery, module-scope assembly, test driver
	// synthesis, execution and exit mapping live in the .kark driver
	// (`kcc kark-test`, src/compiler/kark_cli.kark:karkTestDir + runTests).
	// No Go-side mirroring, preflight or summary parsing remains.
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

	args := []string{"kark-test", abs}
	if filter != "" {
		args = append(args, filter)
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = sandbox
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	runErr := cmd.Run()
	if runErr != nil {
		if _, ok := runErr.(*exec.ExitError); !ok {
			return CommandResult{ExitCode: ExitEnv, Message: fmt.Sprintf("kark-test could not start: %v", runErr)}
		}
	}

	status := -1
	lines := strings.Split(strings.ReplaceAll(out.String(), "\r\n", "\n"), "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(line, "[kark-exit] ") {
			if n, perr := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "[kark-exit] "))); perr == nil {
				status = n
			}
			continue
		}
		kept = append(kept, line)
	}
	msg := strings.TrimSpace(strings.Join(kept, "\n"))
	if errOut.Len() > 0 && status != 0 {
		msg = strings.TrimRight(msg, "\n")
		if msg != "" {
			msg += "\n"
		}
		msg += strings.TrimRight(errOut.String(), "\n")
	}
	if status < 0 {
		if msg == "" {
			msg = fmt.Sprintf("Test Error: %v", runErr)
		}
		return CommandResult{ExitCode: ExitFailure, Message: msg}
	}
	if status == 4 {
		return CommandResult{ExitCode: ExitTest, Message: msg}
	}
	if status == 3 {
		return CommandResult{ExitCode: ExitCompile, Message: msg}
	}
	if status != 0 {
		return CommandResult{ExitCode: ExitFailure, Message: msg}
	}
	return CommandResult{ExitCode: ExitSuccess, Message: msg}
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

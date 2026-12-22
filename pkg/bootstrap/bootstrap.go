// Package bootstrap implements a multi-stage self-hosting bootstrap pipeline
// for the Karkain compiler. It executes a 3-stage compilation where each
// successive compiler binary is produced by the previous one, culminating
// in a bitwise-identical stage2 == stage3 proof of self-hosting correctness.
package bootstrap

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// StageResult holds results for a single compilation stage.
type StageResult struct {
	Stage    int
	Binary   string
	Size     int64
	SHA256   string
	Duration time.Duration
}

func binDir(projectRoot string) string {
	return filepath.Join(projectRoot, "bin")
}

func exeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func binPath(projectRoot, name string) string {
	return filepath.Join(binDir(projectRoot), exeName(name))
}

func fileHash(path string) (string, int64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", 0, fmt.Errorf("reading %s: %w", path, err)
	}
	h := sha256.Sum256(data)
	return fmt.Sprintf("%x", h), int64(len(data)), nil
}

// reproducibleEpoch is a fixed SOURCE_DATE_EPOCH injected into child processes.
// GNU ld (binutils >= 2.40, as shipped with MSYS2/MinGW gcc 14.x) embeds the
// current wall-clock time into the PE TimeDateStamp of produced binaries unless
// SOURCE_DATE_EPOCH is set, which makes identical-input compiles produce
// byte-different executables. Fixing it to a constant makes the link step fully
// reproducible (stage2 == stage3 bitwise), which is exactly the deterministic
// self-hosting proof the bootstrap pipeline asserts. It is left untouched if the
// caller already exports one.
const reproducibleEpoch = "1072915200" // 2004-01-01T00:00:00Z

func runCmd(dir, name string, args ...string) error {
	return runCmdLabel(dir, "run "+filepath.Base(name), name, args...)
}

func runCmdOutput(dir, name string, args ...string) ([]byte, error) {
	return runCmdOutputLabel(dir, "run "+filepath.Base(name), name, args...)
}

// progressTick is the heartbeat interval for long-running child commands. The
// bootstrap transpile/compile steps routinely take 2-3 minutes on constrained
// hosts (Phase 99 raised the subprocess timeout 2min->5min for exactly this),
// so the parent prints a liveness line every interval instead of sitting silent.
const progressTick = 45 * time.Second

// childTimeout is the hard cap for ordinary bootstrap children (go build,
// gcc links). It stays at the historical 5 minutes: those commands finish in
// seconds, and a longer cap would only hide a hang.
const childTimeout = 5 * time.Minute

// defaultTranspileTimeout is the cap for the self-hosted transpile child in
// stages 2 and 3. Measured on ubuntu-latest, that transpile needs just over
// five minutes; the historical 5-minute child cap SIGKILLed it at exactly
// 300 s in three consecutive runs (docs/audit/P0-A2-BOOTSTRAP-DIAGNOSTICS.md).
// 20 minutes leaves headroom for a slower runner without weakening the guard:
// the child is still killed on expiry, and the K127 memory guard is untouched.
const defaultTranspileTimeout = 20 * time.Minute

// transpileTimeoutEnv overrides the transpile cap with a Go duration string
// (e.g. "15m", "30m"). An empty value means the default; a malformed or
// non-positive value is an error, never silently swallowed.
const transpileTimeoutEnv = "KARKAIN_BOOTSTRAP_TRANSPILE_TIMEOUT"

func transpileTimeout() (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(transpileTimeoutEnv))
	if raw == "" {
		return defaultTranspileTimeout, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s=%q: %w", transpileTimeoutEnv, raw, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("invalid %s=%q: must be positive", transpileTimeoutEnv, raw)
	}
	return d, nil
}

// startProgress prints a heartbeat line every progressTick while a child
// command is alive, so a multi-minute step reads as "still working" instead of
// "hung". The returned stop function stops the heartbeat and waits for the
// goroutine to exit; callers must defer it. It is self-terminating on context
// cancellation (the runCmd timeout), so it can never outlive the command it
// monitors.
func startProgress(ctx context.Context, label string) func() {
	done := make(chan struct{})
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		t := time.NewTicker(progressTick)
		defer t.Stop()
		start := time.Now()
		for {
			select {
			case <-ctx.Done():
				return
			case <-done:
				return
			case <-t.C:
				fmt.Printf("[%s] still running after %.0fs\n", label, time.Since(start).Seconds())
			}
		}
	}()
	return func() {
		close(done)
		<-stopped
	}
}

func runCmdLabel(dir, label, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), childTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	setSourceDateEpoch(cmd)
	stop := startProgress(ctx, label)
	defer stop()
	return cmd.Run()
}

func runCmdOutputLabel(dir, label, name string, args ...string) ([]byte, error) {
	return runCmdOutputLabelTimeout(dir, label, name, childTimeout, args...)
}

// runCmdOutputLabelTimeout is runCmdOutputLabel with an explicit cap. It is
// used only for the long self-hosted transpile; every other child keeps the
// historical childTimeout.
func runCmdOutputLabelTimeout(dir, label, name string, timeout time.Duration, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	setSourceDateEpoch(cmd)
	if goEnginePin {
		forceGoEngine(cmd)
	}
	compilerChildEnv = cmd.Env
	stop := startProgress(ctx, label)
	defer stop()
	return cmd.CombinedOutput()
}

func runCmdOutputTimeout(dir, name string, timeout time.Duration, args ...string) ([]byte, error) {
	return runCmdOutputLabelTimeout(dir, "run "+filepath.Base(name), name, timeout, args...)
}

// setSourceDateEpoch injects a fixed SOURCE_DATE_EPOCH into the child process
// environment unless one is already present. This guarantees reproducible
// binaries from gcc/go regardless of the host wall-clock.
func setSourceDateEpoch(cmd *exec.Cmd) {
	for _, kv := range cmd.Env {
		if len(kv) >= 17 && kv[:17] == "SOURCE_DATE_EPOCH=" {
			return
		}
	}
	cmd.Env = append(os.Environ(), "SOURCE_DATE_EPOCH="+reproducibleEpoch)
}

// forceGoEngine pins KARKAIN_ENGINE=go on the compiler-invoking commands. The
// bootstrap pipeline is definitionally the Go bootstrap: stage-1 requires the Go
// front end to emit src/compiler/main.c (kcc both defaults to the self-hosted
// engine since Phase 97 and emits C23 artifacts to a temp sandbox, not the
// source directory). Without this pin, the bootstrap would recurse into kcc and
// never produce the expected C artifact.
func forceGoEngine(cmd *exec.Cmd) {
	cmd.Env = append(cmd.Env, "KARKAIN_ENGINE=go")
}

// goEnginePin controls whether the bootstrap pipeline forces the Go engine on
// every compiler child it launches. Default: true (the pre-154 state, in which
// stages 2 and 3 also ran the Go engine). Increment 154 retires the pin: the
// compiler children then run the default engine, the self-hosted kcc, so
// "kcc builds kcc".
var goEnginePin = true

// SetGoEnginePin sets the pin (test helper).
func SetGoEnginePin(v bool) {
	goEnginePin = v
}

// GoEnginePinRetired reports whether the stage-1 Go engine pin is retired.
func GoEnginePinRetired() bool {
	return !goEnginePin
}

// RetireGoEnginePin retires the stage-1 Go engine pin. After this call, every
// compiler child the bootstrap launches runs the default engine (the
// self-hosted kcc) with no KARKAIN_ENGINE=go in its environment.
func RetireGoEnginePin() {
	goEnginePin = false
}

// compilerChildEnv records the environment of the last compiler child the
// pipeline launched, for the 154 pin-retired gate.
var compilerChildEnv []string

// CompilerChildEnv returns the environment of the last compiler child launched
// by the pipeline (nil before any child is launched).
func CompilerChildEnv() []string {
	return compilerChildEnv
}

// RunBootstrap executes the 3-stage bootstrap pipeline.
//
//  1. Go compiler compiles src/compiler/main.kark -> karkain-compiler1
//  2. karkain-compiler1 compiles src/compiler/main.kark -> karkain-compiler2
//  3. karkain-compiler2 compiles src/compiler/main.kark -> karkain-compiler3
//
// Returns Stage1, Stage2, Stage3 results and any error.
func RunBootstrap(projectRoot string) (*StageResult, *StageResult, *StageResult, error) {
	s1, err := RunStage1(projectRoot)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("stage 1 failed: %w", err)
	}

	s2, err := RunStage2(projectRoot, s1.Binary)
	if err != nil {
		return s1, nil, nil, fmt.Errorf("stage 2 failed: %w", err)
	}

	s3, err := RunStage3(projectRoot, s2.Binary)
	if err != nil {
		return s1, s2, nil, fmt.Errorf("stage 3 failed: %w", err)
	}

	return s1, s2, s3, nil
}

// VerifyIdentity checks that two StageResults have identical SHA256 hashes.
func VerifyIdentity(a, b *StageResult) (bool, error) {
	if a == nil || b == nil {
		return false, fmt.Errorf("nil stage result")
	}
	return a.SHA256 == b.SHA256, nil
}

// RunStage1 uses the Go compiler (go build) to produce the Go-based karkain
// binary, then uses it to compile src/compiler/main.kark via C transpilation
// and gcc into karkain-compiler1.
func RunStage1(projectRoot string) (*StageResult, error) {
	start := time.Now()

	bd := binDir(projectRoot)
	if err := os.MkdirAll(bd, 0755); err != nil {
		return nil, fmt.Errorf("creating bin directory: %w", err)
	}

	stage1GoBinary := binPath(projectRoot, "karkain-stage1")
	compiler1Binary := binPath(projectRoot, "karkain-compiler1")
	karSource := filepath.Join(projectRoot, "src", "compiler", "main.kark")

	// Step 1a: go build -o bin/karkain-stage1[.exe] ./cmd/karkain
	fmt.Printf("[Stage 1] Building Go compiler binary: %s\n", stage1GoBinary)
	if err := runCmd(projectRoot, "go", "build", "-o", stage1GoBinary, "./cmd/karkain"); err != nil {
		return nil, fmt.Errorf("go build failed: %w", err)
	}

	// Step 1b: Use Go-based karkain to transpile main.kark -> C
	fmt.Printf("[Stage 1] Transpiling %s -> C\n", karSource)
	output, err := runCmdOutput(projectRoot, stage1GoBinary, "build", karSource, "--target", "c23")
	if err != nil {
		// Log detailed failure reason
		if len(output) > 0 {
			fmt.Printf("[Stage 1] Transpilation failed with output:\n%s\n", string(output))
		}
		return nil, fmt.Errorf("karkain transpile failed: %v: %s", err, string(output))
	}

	// Step 1c: Find the generated C file and compile with gcc
	cFile := findGeneratedCFile(projectRoot, karSource)
	if cFile == "" {
		return nil, fmt.Errorf("generated C file not found after transpilation")
	}
	// Always clean up the generated C file, even if gcc compilation fails, so a
	// stale artifact cannot shadow a freshly generated file in later stages/tests.
	defer os.Remove(cFile)

	fmt.Printf("[Stage 1] Compiling C -> %s\n", compiler1Binary)
	if err := compileWithGCC(cFile, compiler1Binary); err != nil {
		return nil, fmt.Errorf("gcc compilation failed: %w", err)
	}

	sha, size, err := fileHash(compiler1Binary)
	if err != nil {
		return nil, err
	}

	result := &StageResult{
		Stage:    1,
		Binary:   compiler1Binary,
		Size:     size,
		SHA256:   sha,
		Duration: time.Since(start),
	}
	fmt.Printf("[Stage 1] Done: %s (%d bytes, %s, %v)\n", filepath.Base(compiler1Binary), size, sha[:16], result.Duration)
	return result, nil
}

// RunStage2 uses karkain-stage1 (the Go-based compiler) to compile
// src/compiler/main.kark -> C -> gcc -> karkain-compiler2.
func RunStage2(projectRoot string, stage1Binary string) (*StageResult, error) {
	return runCompileStage(projectRoot, 2, "karkain-compiler2", stage1Binary)
}

// RunStage3 uses karkain-compiler2 to compile
// src/compiler/main.kark -> C -> gcc -> karkain-compiler3.
func RunStage3(projectRoot string, stage2Binary string) (*StageResult, error) {
	return runCompileStage(projectRoot, 3, "karkain-compiler3", stage2Binary)
}

// runCompileStage is the common logic for stages 2 and 3.
// It invokes the given compiler binary to transpile main.kark, then compiles with gcc.
func runCompileStage(projectRoot string, stage int, outputName, compilerBinary string) (*StageResult, error) {
	start := time.Now()

	// Phase 127: guard the native self-hosted stages against the documented
	// low-RAM OOM/SEGFAULT class. A clean, actionable error is far better than
	// an exhausted-address-space crash from the child compiler.
	if err := CheckBootstrapMemory(stage); err != nil {
		return nil, err
	}

	// The self-hosted transpile is the one child that legitimately exceeds the
	// ordinary 5-minute cap on a slow runner. Resolve its cap here so a bad
	// override is an actionable error before any work starts.
	tmo, err := transpileTimeout()
	if err != nil {
		return nil, err
	}
	fmt.Printf("[Stage %d] transpile timeout: %v (env %s)\n", stage, tmo, transpileTimeoutEnv)

	bd := binDir(projectRoot)
	if err := os.MkdirAll(bd, 0755); err != nil {
		return nil, fmt.Errorf("creating bin directory: %w", err)
	}

	outputBinary := binPath(projectRoot, outputName)
	karSource := filepath.Join(projectRoot, "src", "compiler", "main.kark")

	// Step a: Use the compiler to transpile main.kark -> C
	fmt.Printf("[Stage %d] Transpiling %s -> C using %s\n", stage, karSource, filepath.Base(compilerBinary))
	output, err := runCmdOutputTimeout(projectRoot, compilerBinary, tmo, "build", karSource, "--target", "c23")
	if err != nil {
		return nil, fmt.Errorf("karkain transpile failed: %v: %s", err, string(output))
	}
	_ = output

	// Step b: Find the generated C file
	cFile := findGeneratedCFile(projectRoot, karSource)
	if cFile == "" {
		return nil, fmt.Errorf("generated C file not found after transpilation")
	}
	// Always clean up the generated C file, even if gcc compilation fails, so a
	// stale artifact cannot shadow a freshly generated file in later stages/tests.
	defer os.Remove(cFile)

	// Step c: Compile with gcc
	fmt.Printf("[Stage %d] Compiling C -> %s\n", stage, outputBinary)
	if err := compileWithGCC(cFile, outputBinary); err != nil {
		return nil, fmt.Errorf("gcc compilation failed: %w", err)
	}

	sha, size, err := fileHash(outputBinary)
	if err != nil {
		return nil, err
	}

	result := &StageResult{
		Stage:    stage,
		Binary:   outputBinary,
		Size:     size,
		SHA256:   sha,
		Duration: time.Since(start),
	}
	fmt.Printf("[Stage %d] Done: %s (%d bytes, %s, %v)\n", stage, filepath.Base(outputBinary), size, sha[:16], result.Duration)
	return result, nil
}

// findGeneratedCFile looks for the C file generated by the karkain compiler
// next to the source .kark file. The compiler writes output with a .c23 extension.
func findGeneratedCFile(projectRoot, karSource string) string {
	// The compiler writes output with the target extension, e.g., .c23
	candidate := karSource[:len(karSource)-len(filepath.Ext(karSource))] + ".c23"
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}
	// Also check .c extension
	candidate = karSource[:len(karSource)-len(filepath.Ext(karSource))] + ".c"
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}
	return ""
}

// compileWithGCC compiles a self-contained C source file (with an embedded
// by-value runtime emitted by the codegen preamble) into an output binary.
// IMPORTANT: the legacy pointer-based src/compiler/runtime.c is deliberately
// NOT linked — the generated main.c (and compiler2/compiler3 outputs) already
// define every runtime helper by-value, and linking runtime.c causes duplicate
// symbol errors. The runtimeFile parameter was removed to make this explicit
// (see docs/audit/C-ABI.md).
func compileWithGCC(cFile, outputBinary string) error {
	args := []string{
		"-std=c2x",
		"-o", outputBinary,
		// Every other generated-C link in the repo carries this (CLI,
		// kcc, cross-target): strict -std=c2x hides POSIX declarations
		// (getaddrinfo/freeaddrinfo) on glibc without it — Phase 143
		// caught the bootstrap link as the one missing it (Linux CI).
		"-D_POSIX_C_SOURCE=200809L",
		// The karkain compiler writes generated C with a target extension such
		// as ".c23", which gcc does not recognize as a C source by extension.
		// Force the input to be treated as C so gcc compiles it (instead of
		// handing an unknown file straight to the linker -> "file format not
		// recognized").
		"-x", "c",
		cFile,
		"-lm",
		"-lgmp",
	}
	// The generated-C preamble carries the net_* runtime unconditionally, and
	// MinGW gcc ignores #pragma comment(lib, ...): Winsock symbols must be
	// resolved through an explicit -lws2_32 on Windows hosts. POSIX hosts use
	// the syscall/socket API, so no extra library is needed there.
	if runtime.GOOS == "windows" {
		args = append(args, "-lws2_32")
	}

	return runCmd(filepath.Dir(outputBinary), "gcc", args...)
}

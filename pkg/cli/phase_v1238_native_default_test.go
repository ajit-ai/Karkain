// v1.2.38: direct `kcc run` uses the native backend by default for programs
// the self-hosted driver can lower, and keeps the historical C23 path when it
// cannot. The design and evidence are in docs/audit/V1.2.38-NATIVE-RUN-BASELINE.md.
//
// This gate drives the REAL kcc binary directly (not the Go CLI), with PATH
// shims for gcc and go. An empty shim log is only evidence when the sibling
// C23 case, run with the same shims, produces a non-empty one -- so every
// case here carries its own positive control.
package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const v1238Hello = `func main() {
    print("hello default")
}
`

// A float literal in print position is refused by the native driver but is
// ordinary C23. It needs no import, so a direct kcc run in a temp directory
// can compile it without the Go CLI's stdlib staging.
const v1238Unsupported = `func main() {
    print(1.5)
}
`

const v1238MissingModule = `import std.nope
func main() {
    print(1)
}
`

func v1238Source(t *testing.T, name, body string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name+".kark")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, path
}

// v1238DirectRun runs kcc from the source directory, because both run paths
// write their scratch artifacts (karkain_temp.c / karkain_native_temp) into
// the current working directory. Running from t.TempDir keeps the repository
// clean and matches how a user invokes kcc from their project directory.
func v1238DirectRun(t *testing.T, kccBin, shimDir, log, dir string, args ...string) (string, string, int) {
	t.Helper()
	if err := os.WriteFile(log, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, kccBin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+shimDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("kcc %v timed out\nstdout:\n%s\nstderr:\n%s", args, out.String(), errOut.String())
	}
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("kcc %v: %v", args, err)
		}
	}
	return out.String(), errOut.String(), code
}

func v1238Normalize(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// A supported program must produce exact program stdout with NO gcc/go call
// and no compiler chatter. The exact byte comparison matters: a missing
// newline was the historical Step 9b defect, and trimming would hide it.
func TestPhaseV1238_NativeDefaultForSupportedProgram(t *testing.T) {
	kccBin := phase95KCC(t)
	shimDir, log := a1Shims(t)
	dir, _ := v1238Source(t, "hello", v1238Hello)

	stdout, stderr, code := v1238DirectRun(t, kccBin, shimDir, log, dir, "run", "hello.kark")
	if code != 0 {
		t.Fatalf("direct kcc run exit = %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if got := v1238Normalize(stdout); got != "hello default\n" {
		t.Errorf("stdout = %q, want %q (raw:\n%s)", got, "hello default\n", stdout)
	}
	if calls := v1235bGccCalls(t, log); len(calls) != 0 {
		t.Errorf("native default invoked gcc/go: %v", calls)
	}
	for _, banned := range []string{"Compiling:", "--- Output ---", "[kcc]"} {
		if strings.Contains(stdout, banned) {
			t.Errorf("native default emitted %q on stdout:\n%s", banned, stdout)
		}
	}
}

// A program the native driver refuses must keep the historical C23 path.
// The non-empty shim log is the positive control for the empty one above.
func TestPhaseV1238_C23FallbackForUnsupportedProgram(t *testing.T) {
	kccBin := phase95KCC(t)
	shimDir, log := a1Shims(t)
	dir, _ := v1238Source(t, "unsupported", v1238Unsupported)

	stdout, stderr, code := v1238DirectRun(t, kccBin, shimDir, log, dir, "run", "unsupported.kark")
	if code != 0 {
		t.Fatalf("fallback run exit = %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if got := v1238Normalize(stdout); got != "1.5\n" {
		t.Errorf("stdout = %q, want %q (raw:\n%s)", got, "1.5\n", stdout)
	}
	if calls := v1235bGccCalls(t, log); len(calls) == 0 {
		t.Error("C23 fallback did not invoke gcc; the native support probe may have lied")
	}
	for _, banned := range []string{"Compiling:", "--- Output ---"} {
		if strings.Contains(stdout, banned) {
			t.Errorf("C23 fallback emitted %q on stdout:\n%s", banned, stdout)
		}
	}
}

// An explicit --target is never rewritten by the implicit default.
func TestPhaseV1238_ExplicitTargetsAreUnchanged(t *testing.T) {
	kccBin := phase95KCC(t)
	shimDir, log := a1Shims(t)
	dir, _ := v1238Source(t, "explicit", v1238Hello)

	_, _, c23Code := v1238DirectRun(t, kccBin, shimDir, log, dir, "run", "explicit.kark", "--target", "c23")
	if c23Code != 0 {
		t.Fatalf("explicit c23 exit = %d", c23Code)
	}
	if calls := v1235bGccCalls(t, log); len(calls) == 0 {
		t.Error("explicit c23 did not invoke gcc")
	}

	nativeStdout, nativeErr, nativeCode := v1238DirectRun(t, kccBin, shimDir, log, dir, "run", "explicit.kark", "--target", a1HostTarget())
	if nativeCode != 0 {
		t.Fatalf("explicit native exit = %d\nstdout:\n%s\nstderr:\n%s", nativeCode, nativeStdout, nativeErr)
	}
	if got := v1238Normalize(nativeStdout); got != "hello default\n" {
		t.Errorf("explicit native stdout = %q", got)
	}
	if calls := v1235bGccCalls(t, log); len(calls) != 0 {
		t.Errorf("explicit native invoked gcc/go: %v", calls)
	}
}

// A failed assembly prints its diagnostic once and stops. The probe and the
// fallback must not each assemble the program: that would print error[K122]
// twice, which reads as two different failures to a user.
func TestPhaseV1238_AssemblyFailureIsNotDuplicated(t *testing.T) {
	kccBin := phase95KCC(t)
	shimDir, log := a1Shims(t)
	dir, _ := v1238Source(t, "missing", v1238MissingModule)

	stdout, stderr, _ := v1238DirectRun(t, kccBin, shimDir, log, dir, "run", "missing.kark")
	combined := v1238Normalize(stdout + stderr)
	if n := strings.Count(combined, "error[K122]"); n != 1 {
		t.Errorf("error[K122] printed %d times, want exactly once:\n%s", n, combined)
	}
	if calls := v1235bGccCalls(t, log); len(calls) != 0 {
		t.Errorf("a failed assembly still invoked gcc/go: %v", calls)
	}
}

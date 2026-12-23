package cli

// NAT-DIV-RUNTIME -- checked integer `/` and `%` by a RUNTIME divisor in the
// kcc native driver.
//
// Before this slice the driver refused every non-literal divisor by name
// ("division by a non-literal is not lowered ... the runtime diagnostic is
// unavailable"), because `idiv` faults (#DE) on a zero divisor with no source
// location. The Phase-100 native reporter now exists and is exercised by the
// array-bounds path, so the guard can report the same diagnostic the C23
// backend does instead of refusing the program.
//
// Layers:
//  1. EXECUTED host-native goldens -- exact stdout bytes and exit codes.
//  2. A DIFFERENTIAL against the C23 backend -- the same source compiled the
//     old way. This is the semantic reference; the Go native backend has no
//     `/` lowering, so there is no byte-identity claim to make.
//  3. ZERO DIVISOR -- a runtime error, never a silent value. Exit status is the
//     portable observable; the diagnostic TEXT is asserted only where stderr
//     is observable (the Windows GetStdHandle limitation leaves it empty here).
//  4. MINIMUM INTEGER -- INT64_MIN / -1 is defined (reported), INT64_MIN % -1
//     is 0. The C23 route is undefined behaviour here, so this is the one
//     deliberate deviation and it is documented.
//  5. LITERAL-DIVISOR regression -- the frozen pre-slice sequence is unchanged.
//  6. EVERY NATIVE TARGET -- each of the three containers is built and
//     validated by the oracle's OWN parser; only the host's executes.
//  7. Determinism, non-vacuity and the CI-wiring check.

import (
	"bytes"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"karkain/pkg/native"
)

// natDivCorpus is the executed corpus. Every entry has a RUNTIME divisor.
// wantHex is MEASURED from the C backend and from the native execution, never
// computed by hand.
var natDivCorpus = []struct {
	name    string
	src     string
	wantHex string
}{
	{
		name:    "exact_divisor",
		src:     "func main() {\n    let n = 10\n    let d = 2\n    print(n / d)\n}\n",
		wantHex: "350a",
	},
	{
		name:    "non_exact_divisor",
		src:     "func main() {\n    let n = 7\n    let d = 2\n    print(n / d)\n}\n",
		wantHex: "330a",
	},
	{
		name:    "remainder",
		src:     "func main() {\n    let n = 7\n    let d = 3\n    print(n % d)\n}\n",
		wantHex: "310a",
	},
	{
		name:    "negative_dividend",
		src:     "func main() {\n    let n = 7\n    n = 0 - n\n    let d = 2\n    print(n / d)\n}\n",
		wantHex: "2d330a",
	},
	{
		name:    "negative_divisor",
		src:     "func main() {\n    let n = 7\n    let d = 2\n    d = 0 - d\n    print(n / d)\n}\n",
		wantHex: "2d330a",
	},
	{
		name:    "both_negative",
		src:     "func main() {\n    let n = 7\n    n = 0 - n\n    let d = 2\n    d = 0 - d\n    print(n / d)\n}\n",
		wantHex: "330a",
	},
	{
		name:    "negative_remainder",
		src:     "func main() {\n    let n = 7\n    n = 0 - n\n    let d = 3\n    print(n % d)\n}\n",
		wantHex: "2d310a",
	},
	{
		name:    "divisor_from_array",
		src:     "func main() {\n    let a = [3, 4]\n    print(12 / a[1])\n}\n",
		wantHex: "330a",
	},
	{
		name:    "divisor_from_call",
		src:     "func three() int {\n    return 3\n}\nfunc main() {\n    print(10 / three())\n}\n",
		wantHex: "330a",
	},
	{
		name:    "divisor_expression",
		src:     "func main() {\n    let n = 100\n    print(n / (2 + 3))\n}\n",
		wantHex: "32300a",
	},
	{
		name:    "divisor_in_loop",
		src:     "func main() {\n    for (let i = 1; i <= 3; i = i + 1) {\n        print(12 / i)\n    }\n}\n",
		wantHex: "31320a360a340a",
	},
	{
		name:    "divisor_in_if",
		src:     "func main() {\n    let n = 10\n    let d = 5\n    if d != 0 {\n        print(n / d)\n    }\n}\n",
		wantHex: "320a",
	},
	{
		name:    "divisor_in_callee",
		src:     "func half(n int, d int) int {\n    let q = n / d\n    return q\n}\nfunc main() {\n    print(half(20, 4))\n}\n",
		wantHex: "350a",
	},
	{
		name:    "two_divisions",
		src:     "func main() {\n    let a = 10\n    let b = 9\n    print(a / 2 + b / 3)\n}\n",
		wantHex: "380a",
	},
}

// natDivFaults must terminate in a runtime error: a non-zero exit and NO
// stdout value. wantBefore is the stdout produced BEFORE the failing division.
var natDivFaults = []struct {
	name       string
	src        string
	wantBefore string
}{
	{
		name:       "zero_divisor",
		src:        "func main() {\n    let n = 10\n    let d = 0\n    print(n / d)\n}\n",
		wantBefore: "EMPTY",
	},
	{
		name:       "zero_modulo",
		src:        "func main() {\n    let n = 10\n    let d = 0\n    print(n % d)\n}\n",
		wantBefore: "EMPTY",
	},
	{
		name:       "zero_after_output",
		src:        "func main() {\n    for (let i = 0; i < 3; i = i + 1) {\n        print(10 / (2 - i))\n    }\n}\n",
		wantBefore: "350a31300a",
	},
}

// natDivLiterals are the literal-divisor regression cases: the pre-slice
// sequence must be unchanged and still execute.
var natDivLiterals = []struct {
	name    string
	src     string
	wantHex string
}{
	{
		name:    "literal_div",
		src:     "func main() {\n    print(10 / 3)\n}\n",
		wantHex: "330a",
	},
	{
		name:    "literal_mod",
		src:     "func main() {\n    print(10 % 3)\n}\n",
		wantHex: "310a",
	},
	{
		name:    "literal_in_loop",
		src:     "func main() {\n    for (let i = 0; i < 3; i = i + 1) {\n        print(8 / 2)\n    }\n}\n",
		wantHex: "340a340a340a",
	},
}

// natDivMinOverflow is INT64_MIN / -1: defined on the native path (reported),
// undefined behaviour on the C23 path. natDivMinRemainder is INT64_MIN % -1,
// which is 0 arithmetically.
const natDivMinHelpers = "func minInt() int {\n    let m = 0 - 9223372036854775807 - 1\n    return m\n}\nfunc negOne() int {\n    return 0 - 1\n}\n"

var natDivMinOverflow = natDivMinHelpers + "func main() {\n    print(minInt() / negOne())\n}\n"
var natDivMinRemainder = natDivMinHelpers + "func main() {\n    print(minInt() % negOne())\n}\n"

// natDivHex decodes a hex expectation, failing loudly on an empty one so a
// forgotten measurement can never pass as an empty stdout comparison.
func natDivHex(t *testing.T, s, what string) []byte {
	t.Helper()
	if s == "" || s == "MEASURE" {
		t.Fatalf("%s has no measured expectation; measure it from the C backend and the native execution before relying on this gate", what)
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("%s is not hex (%q): %v", what, s, err)
	}
	return b
}

// natDivRunHost writes a host-native image to disk and executes it, returning
// stdout and stderr SEPARATELY (the fault layer asserts that stdout carries no
// value, which merging the streams would destroy).
func natDivRunHost(t *testing.T, img []byte, name string) (stdout, stderr []byte, code int) {
	t.Helper()
	ext := ""
	if runtime.GOOS == "windows" {
		if _, _, err := native.ParsePE(img); err != nil {
			t.Fatalf("%s: not a structurally valid PE: %v", name, err)
		}
		ext = ".exe"
	} else if runtime.GOOS == "darwin" {
		if _, _, err := native.ParseMachO(img); err != nil {
			t.Fatalf("%s: not a structurally valid Mach-O: %v", name, err)
		}
	} else {
		if _, _, err := native.Parse(img); err != nil {
			t.Fatalf("%s: not a structurally valid ELF: %v", name, err)
		}
	}
	path := filepath.Join(t.TempDir(), "prog"+ext)
	if err := os.WriteFile(path, img, 0o755); err != nil {
		t.Fatalf("%s: writing the image: %v", name, err)
	}
	cmd := exec.Command(path)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	if err := cmd.Start(); err != nil {
		t.Fatalf("%s: starting the image: %v", name, err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else if err != nil {
			t.Fatalf("%s: running the image: %v", name, err)
		}
		return outBuf.Bytes(), errBuf.Bytes(), code
	case <-time.After(20 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatalf("%s did not terminate within 20s", name)
	}
	return nil, nil, 0
}

// natDivBuildHost builds one source for the host target through kcc.
func natDivBuildHost(t *testing.T, karkain, src, name string) []byte {
	t.Helper()
	res := nativeBuildWithEngine(t, karkain, src, natRegHostTarget(), "kcc", name+".img")
	if res.ExitCode != 0 || !res.WroteImage {
		t.Fatalf("%s: kcc produced no image (exit %d):\n%s", name, res.ExitCode, res.Output)
	}
	return res.Image
}

// TestPhaseNATDivRuntime_ProgramsExecuteWithExactBytes is layer 1.
func TestPhaseNATDivRuntime_ProgramsExecuteWithExactBytes(t *testing.T) {
	karkain := phase130Karkain(t)
	for _, c := range natDivCorpus {
		c := c
		t.Run(c.name, func(t *testing.T) {
			img := natDivBuildHost(t, karkain, c.src, c.name)
			out, _, code := natDivRunHost(t, img, c.name)
			want := natDivHex(t, c.wantHex, c.name)
			if !nat9cBytesEq(out, want) {
				t.Errorf("stdout = % x, want % x (exit %d)\n  source:\n%s", out, want, code, c.src)
			}
			if code != 0 {
				t.Errorf("exit = %d, want 0", code)
			}
		})
	}
}

// TestPhaseNATDivRuntime_MatchesTheCBackend is layer 2: the C23 backend is
// the reference implementation of these semantics.
func TestPhaseNATDivRuntime_MatchesTheCBackend(t *testing.T) {
	karkain := phase130Karkain(t)
	all := append([]struct {
		name    string
		src     string
		wantHex string
	}(nil), natDivCorpus...)
	all = append(all, natDivLiterals...)
	for _, c := range all {
		c := c
		t.Run(c.name, func(t *testing.T) {
			img := natDivBuildHost(t, karkain, c.src, c.name)
			nativeOut, _, nativeCode := natDivRunHost(t, img, c.name)
			goOut, goCode := natIRunCBackend(t, karkain, c.src)
			goOut = natINormalizeCRLF(goOut)
			if !nat9cBytesEq(nativeOut, goOut) || nativeCode != goCode {
				t.Errorf("the native path and the C backend disagree.\n"+
					"  native : % x (exit %d)\n  c-path : % x (exit %d)\n  source:\n%s",
					nativeOut, nativeCode, goOut, goCode, c.src)
			}
		})
	}
}

// TestPhaseNATDivRuntime_ZeroDivisorIsARuntimeError is layer 3.
//
// On Windows the reporter's stderr is EMPTY (the GetStdHandle limitation), so
// only the exit status and the empty stdout are asserted there. On Linux the
// reporter works and the diagnostic TEXT is asserted too.
func TestPhaseNATDivRuntime_ZeroDivisorIsARuntimeError(t *testing.T) {
	karkain := phase130Karkain(t)
	for _, c := range natDivFaults {
		c := c
		t.Run(c.name, func(t *testing.T) {
			img := natDivBuildHost(t, karkain, c.src, c.name)
			out, errOut, code := natDivRunHost(t, img, c.name)
			if code == 0 {
				t.Errorf("a zero divisor exited 0; it must be a runtime error.\n"+
					"  stdout = % x\n  source:\n%s", out, c.src)
			}
			before := []byte(nil)
			if c.wantBefore != "EMPTY" {
				before = natDivHex(t, c.wantBefore, c.name+" stdout before the failure")
			}
			if !nat9cBytesEq(out, before) {
				t.Errorf("stdout = % x, want % x (the output before the failing division)\n"+
					"  source:\n%s", out, before, c.src)
			}
			if runtime.GOOS != "windows" {
				text := string(errOut)
				wantKind := "integer division by zero"
				if strings.Contains(c.src, "%") {
					wantKind = "integer modulo by zero"
				}
				if !strings.Contains(text, wantKind) || !strings.Contains(text, "probe.kark:") {
					t.Errorf("the diagnostic does not name the kind and the source location.\n"+
						"  want %q and a file:line\n  stderr:\n%s", wantKind, text)
				}
			}
		})
	}
}

// TestPhaseNATDivRuntime_MinimumIntegerIsHandled is layer 4.
func TestPhaseNATDivRuntime_MinimumIntegerIsHandled(t *testing.T) {
	karkain := phase130Karkain(t)
	t.Run("quotient_is_reported", func(t *testing.T) {
		img := natDivBuildHost(t, karkain, natDivMinOverflow, "min_over")
		out, _, code := natDivRunHost(t, img, "min_over")
		if code == 0 {
			t.Errorf("INT64_MIN / -1 exited 0; it is guarded and must report.\n  stdout = % x", out)
		}
		if len(out) != 0 {
			t.Errorf("INT64_MIN / -1 printed % x; a guarded fault must print no value", out)
		}
	})
	t.Run("remainder_is_zero", func(t *testing.T) {
		img := natDivBuildHost(t, karkain, natDivMinRemainder, "min_rem")
		out, _, code := natDivRunHost(t, img, "min_rem")
		if code != 0 {
			t.Errorf("INT64_MIN %% -1 exited %d; the remainder is 0 and must not fault", code)
		}
		if string(out) != "0\n" {
			t.Errorf("INT64_MIN %% -1 printed %q, want \"0\\n\"", out)
		}
	})
}

// TestPhaseNATDivRuntime_LiteralDivisorRegression is layer 5.
func TestPhaseNATDivRuntime_LiteralDivisorRegression(t *testing.T) {
	karkain := phase130Karkain(t)
	for _, c := range natDivLiterals {
		c := c
		t.Run(c.name, func(t *testing.T) {
			img := natDivBuildHost(t, karkain, c.src, c.name)
			out, _, code := natDivRunHost(t, img, c.name)
			want := natDivHex(t, c.wantHex, c.name)
			if !nat9cBytesEq(out, want) || code != 0 {
				t.Errorf("stdout = % x (exit %d), want % x (exit 0)", out, code, want)
			}
		})
	}
}

// TestPhaseNATDivRuntime_EveryNativeTargetEmitsAValidImage is layer 6.
//
// Each container is validated by the ORACLE's own parser, not by a check
// written here (which would share the writer's assumptions). Execution is
// limited to the host's target: Mach-O has no macOS runner in normal CI, and
// the Linux ELF only executes on Linux.
func TestPhaseNATDivRuntime_EveryNativeTargetEmitsAValidImage(t *testing.T) {
	karkain := phase130Karkain(t)
	const src = "func main() {\n    let n = 12\n    let d = 4\n    print(n / d)\n}\n"
	targets := []struct {
		name   string
		target string
	}{
		{"windows", NativeWindowsTarget},
		{"linux", NativeLinuxTarget},
		{"macos", NativeMacOSTarget},
	}
	for _, tc := range targets {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			res := nativeBuildWithEngine(t, karkain, src, tc.target, "kcc", "prog.img")
			if res.ExitCode != 0 || !res.WroteImage {
				t.Fatalf("kcc produced no %s image (exit %d):\n%s", tc.name, res.ExitCode, res.Output)
			}
			switch tc.name {
			case "windows":
				if _, _, err := native.ParsePE(res.Image); err != nil {
					t.Fatalf("not a valid PE: %v", err)
				}
			case "linux":
				if _, _, err := native.Parse(res.Image); err != nil {
					t.Fatalf("not a valid ELF: %v", err)
				}
			case "macos":
				if _, _, err := native.ParseMachO(res.Image); err != nil {
					t.Fatalf("not a valid Mach-O: %v", err)
				}
			}
			if tc.target == natRegHostTarget() {
				out, _, code := natDivRunHost(t, res.Image, tc.name)
				if string(out) != "3\n" || code != 0 {
					t.Errorf("host execution: stdout = %q (exit %d), want \"3\\n\" (exit 0)", out, code)
				}
			} else {
				t.Logf("%s image validated structurally only: this host cannot execute it", tc.name)
			}
		})
	}
}

// TestPhaseNATDivRuntime_DeterminismAndNonVacuity is layer 7.
func TestPhaseNATDivRuntime_DeterminismAndNonVacuity(t *testing.T) {
	karkain := phase130Karkain(t)
	const src = "func main() {\n    let n = 100\n    let d = 7\n    print(n / d)\n}\n"
	a := natDivBuildHost(t, karkain, src, "det_a")
	b := natDivBuildHost(t, karkain, src, "det_b")
	if !nat9cBytesEq(a, b) {
		t.Errorf("two builds of the same source differ (%d vs %d bytes)", len(a), len(b))
	}
	// Non-vacuity: changing the DIVISOR must change the image.
	c := natDivBuildHost(t, karkain, "func main() {\n    let n = 100\n    let d = 8\n    print(n / d)\n}\n", "det_c")
	if nat9cBytesEq(a, c) {
		t.Errorf("two programs whose divisor differs produced IDENTICAL images")
	}
}

// TestPhaseNATDivRuntime_GateIsWiredInCI is layer 8.
func TestPhaseNATDivRuntime_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("reading ci.yml: %v", err)
	}
	if !strings.Contains(string(raw), "TestPhaseNATDivRuntime_") {
		t.Errorf("ci.yml has no step running this gate's pattern 'TestPhaseNATDivRuntime_'")
	}
}

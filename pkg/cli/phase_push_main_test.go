package cli

// v1.2.x corrective slice — push() in the kcc native driver's main().
//
// The former gate (phase_push_main_test.go) pinned a PE-patch-guard REFUSAL
// that was measured when push() was swallowed by the generic string-call arm:
// natEmitStrCall emitted a call to the unmarked label `fn_push`, and the
// encoder answered `error[K117]: native encoder: undefined label 'fn_push'`.
// That refusal was real at the time, but it was a REFUSAL, not the capability.
//
// The root cause was fixed in src/compiler/native_value.kark by excluding
// push() from the string-call arm (`callFunc(v) != "push"`), so the dedicated
// push lowering below it is reached. The observable contract is now:
//
//   - every corpus program BUILDS a structurally valid native image;
//   - five programs EXECUTE with exact, measured stdout bytes;
//   - push_source_unchanged DIVERGES from C23 by design: a native array is a
//     fixed-footprint frame value, so push() allocates a NEW arena array and
//     leaves the source untouched, while the C23 backend mutates in place.
//
// The divergence is PINNED rather than hidden. A future engine change that
// makes native push mutate its source would silently lose the value model's
// defining property; this gate turns that into a red test.
//
// No byte-identity with the Go oracle is claimed: the Go backend's push() is
// not the same lowering, and the contract here is the executed VALUE.

import (
	"bytes"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"karkain/pkg/native"
)

// pushGoldenCase is one push program and its EXACT native stdout.
type pushGoldenCase struct {
	name    string
	src     string
	wantOut []byte // LF-terminated; the PE writes raw bytes, never trims
}

// natPushCases is the execution corpus. Every golden below was MEASURED by
// executing a kcc-produced PE on this host (kcc rebuilt from the working tree
// after the push exclusion). The exact bytes are stated rather than derived
// from the source text, so a driver that prints a plausible but wrong value
// cannot satisfy the gate.
var natPushCases = []pushGoldenCase{
	{
		name:    "push_single",
		src:     "func main() { let a = [1, 2, 3] let b = push(a, 4) print(b[0]) print(b[1]) print(b[2]) print(b[3]) print(len(b)) }",
		wantOut: []byte("1\n2\n3\n4\n4\n"),
	},
	{
		name:    "push_empty",
		src:     "func main() { let a = [] let b = push(a, 7) print(len(b)) print(b[0]) }",
		wantOut: []byte("1\n7\n"),
	},
	{
		name:    "push_source_unchanged",
		src:     "func main() { let a = [10, 20] let b = push(a, 30) print(a[0]) print(a[1]) print(len(a)) print(b[0]) print(b[2]) print(len(b)) }",
		wantOut: []byte("10\n20\n2\n10\n30\n3\n"),
	},
	{
		name:    "push_chain",
		src:     "func main() { let a = [1] let b = push(a, 2) let c = push(b, 3) print(len(c)) print(c[0]) print(c[1]) print(c[2]) }",
		wantOut: []byte("3\n1\n2\n3\n"),
	},
	{
		name:    "push_negative",
		src:     "func main() { let a = [5] let b = push(a, -7) print(b[0]) print(b[1]) }",
		wantOut: []byte("5\n-7\n"),
	},
	{
		name:    "push_computed_value",
		src:     "func main() { let a = [1, 2] let b = push(a, 3 + 4) print(b[2]) }",
		wantOut: []byte("7\n"),
	},
}

// pushWriteSource writes one case into a fresh directory. One directory per
// case is load-bearing: assembleProject adopts sibling .kark files that do not
// declare func main, so two programs in one directory can contaminate each
// other's assembly with thousands of phantom diagnostics.
func pushWriteSource(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "prog.kark")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatalf("writing program: %v", err)
	}
	return file
}

// pushImage compiles one source through the kcc native driver and returns the
// PE image, checking that it is a real image rather than a refusal or a crash.
func pushImage(t *testing.T, src, what string) []byte {
	t.Helper()
	file := pushWriteSource(t, src)
	karkain := phase130Karkain(t)
	out, err := exec.Command(karkain, "native-ast", file).CombinedOutput()
	s := strings.TrimSpace(string(out))
	if err != nil && s == "" {
		t.Fatalf("%s: kcc produced no output (err %v); a driver crash must not "+
			"be reported as a clean refusal", what, err)
	}
	if strings.Contains(s, "error[K") {
		t.Fatalf("%s: kcc refused a program this gate expects to compile:\n%.500s", what, s)
	}
	img, hexErr := hexDecodePush(s)
	if hexErr != nil {
		t.Fatalf("%s: kcc answer is not an image hex: %v\n%.200s", what, hexErr, s)
	}
	if _, _, err := native.ParsePE(img); err != nil {
		t.Fatalf("%s: kcc image is not a structurally valid PE: %v", what, err)
	}
	if n := len(nat9cRelocCount(t, img)); n < 12 {
		t.Errorf("%s: only %d DIR64 relocation entries, want at least 12 "+
			"(2 rodata + 3 bootstrap stores + 7 IAT loads)", what, n)
	}
	return img
}

// hexDecodePush decodes a bare lowercase hex image. PowerShell's hex helpers
// are not available in Go; encoding/hex is the direct equivalent.
func hexDecodePush(s string) ([]byte, error) {
	return hex.DecodeString(s)
}

// pushRunPE writes a PE image to disk and executes it, returning EXACT stdout
// bytes and the exit code. It never trims and never normalises newlines: the
// Step 9b defect was a MISSING newline byte, and trimming would have hidden it.
func pushRunPE(t *testing.T, img []byte) ([]byte, int) {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "prog.exe")
	if err := os.WriteFile(exe, img, 0o755); err != nil {
		t.Fatalf("writing PE image: %v", err)
	}
	got, err := exec.Command(exe).CombinedOutput()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("running PE image: %v", err)
	}
	return got, code
}

// TestPushMain_NativeProgramsExecuteWithExactBytes is the primary claim.
//
// Every case is a DIFFERENT .kark source, compiled by kcc's whole-program
// driver into a PE, validated with the ORACLE's own parser, executed, and
// compared byte for byte against a measured golden. On POSIX hosts execution
// is skipped honestly (no PE loader), but the structural layer still runs.
//
// The five distinct sources also produce pairwise DISTINCT images: a driver
// that hard-coded one right answer would satisfy a single golden, but cannot
// satisfy six different goldens with six different images.
func TestPushMain_NativeProgramsExecuteWithExactBytes(t *testing.T) {
	images := make([][]byte, len(natPushCases))
	for i, c := range natPushCases {
		c, i := c, i
		t.Run(c.name, func(t *testing.T) {
			img := pushImage(t, c.src, c.name)
			images[i] = img
			if runtime.GOOS != "windows" {
				t.Logf("%s: structural validation passed on %s; PE execution "+
					"is skipped (no PE loader)", c.name, runtime.GOOS)
				return
			}
			got, code := pushRunPE(t, img)
			if code != 0 {
				t.Errorf("%s: exit %d, want 0", c.name, code)
			}
			if !nat9cBytesEq(got, c.wantOut) {
				t.Errorf("%s: stdout = % x, want % x", c.name, got, c.wantOut)
			}
		})
	}
	// Anti-hardcoding layer. The images are built from six different programs;
	// none may be byte-identical to another. A constant emitter fails here even
	// if one of its constants happens to match one golden.
	for i := 0; i < len(images); i++ {
		for j := i + 1; j < len(images); j++ {
			if images[i] != nil && images[j] != nil && nat9cBytesEq(images[i], images[j]) {
				t.Errorf("%s and %s produced byte-identical images although their "+
					"sources differ", natPushCases[i].name, natPushCases[j].name)
			}
		}
	}
}

// pushRunC23 compiles a source through the Go front end to C23 and runs it,
// returning stdout with CRLF normalised to LF. Compiler diagnostics are kept
// in a SEPARATE buffer: on Linux gcc warnings are inherited and would
// otherwise be parsed as program output (the v1.2.19 trap).
func pushRunC23(t *testing.T, karkain, src string) string {
	t.Helper()
	file := pushWriteSource(t, src)
	var out, errOut bytes.Buffer
	cmd := exec.Command(karkain, "run", file, "--engine", "go", "--target", "c23")
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("C23 run failed: %v\nstdout:\n%s\nstderr:\n%s", err, out.String(), errOut.String())
	}
	return strings.ReplaceAll(out.String(), "\r\n", "\n")
}

// TestPushMain_C23AgreementAndTheSourceDivergence pins both directions of the
// contract: where the two engines agree, they must agree exactly; where they
// differ, BOTH outputs are stated and the difference is asserted.
//
// The source_unchanged divergence is the load-bearing case. Native push
// allocates a new arena array and leaves `a` at length 2. C23 mutates `a` in
// place, so `len(a)` becomes 3. Neither behaviour is a defect; pinning both is
// what stops a future "fix" from silently changing the native value model.
func TestPushMain_C23AgreementAndTheSourceDivergence(t *testing.T) {
	karkain := phase130Karkain(t)
	for _, c := range natPushCases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			got := pushRunC23(t, karkain, c.src)
			if c.name == "push_source_unchanged" {
				const c23Want = "10\n20\n3\n10\n30\n3\n"
				if got != c23Want {
					t.Errorf("C23 source_unchanged = %q, want %q", got, c23Want)
				}
				if got == string(c.wantOut) {
					t.Errorf("native and C23 AGREE on source_unchanged; the pinned "+
						"divergence was lost (native = %q)", string(c.wantOut))
				}
				return
			}
			if got != string(c.wantOut) {
				t.Errorf("%s: C23 = %q, native golden = %q", c.name, got, c.wantOut)
			}
		})
	}
}

// TestPushMain_RefusalsAreByName tests invalid inputs. These are the driver's
// own diagnostics, not a C compile failure and not a panic.
func TestPushMain_RefusalsAreByName(t *testing.T) {
	karkain := phase130Karkain(t)
	cases := []struct {
		name string
		src  string
		code string
		want string
	}{
		{
			name: "push_wrong_arity",
			src:  "func main() { let a = [1, 2] let b = push(a) print(len(b)) }",
			code: "error[K145]", want: "push() takes exactly 2 arguments",
		},
		{
			name: "push_non_array_receiver",
			src:  "func main() { let a = 5 let b = push(a, 1) print(len(b)) }",
			code: "error[K145]", want: "push() requires an array receiver",
		},
		{
			name: "push_non_int_element",
			src:  "func main() { let a = [1, 2] let b = push(a, \"hi\") print(len(b)) }",
			code: "error[K145]", want: "`StringLiteral` is not an integer expression",
		},
		{
			name: "push_undefined_receiver",
			src:  "func main() { let b = push(nope, 1) print(len(b)) }",
			code: "error[K102]", want: "undefined identifier",
		},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			file := pushWriteSource(t, c.src)
			out, err := exec.Command(karkain, "native-ast", file).CombinedOutput()
			s := string(out)
			if err != nil && s == "" {
				t.Fatalf("kcc produced no output: %v", err)
			}
			if !strings.Contains(s, c.code) {
				t.Errorf("output does not contain %s\n  output:\n%.400s", c.code, s)
			}
			if !strings.Contains(s, c.want) {
				t.Errorf("output does not contain %q\n  output:\n%.400s", c.want, s)
			}
		})
	}
}

// TestPushMain_NoGoFallback is the provenance layer. The old gate read a K117
// refusal from `native-ast`; that proved the driver was reached but not that a
// CLI-native BUILD used kcc. This test drives `karkain build --target native-*`
// with gcc/go PATH shims and asserts:
//
//   - kcc's own provenance lines are echoed;
//   - no gcc or go was invoked (the trace is EMPTY);
//   - the image validates with the ORACLE's container parser;
//   - the same shims DO log gcc on the legacy C23 path, so an empty trace is
//     evidence rather than a shim that never fired.
func TestPushMain_NoGoFallback(t *testing.T) {
	forinEnsurePATH(t)
	karkain := phase130Karkain(t)
	target := a1HostTarget()

	// Warm kcc OUTSIDE the trace. The claim is about compiling a USER PROGRAM
	// without gcc/go; building the compiler itself is not part of it.
	warmFile := pushWriteSource(t, "func main() { print(1) }")
	if out, err := exec.Command(karkain, "native-ast", warmFile).CombinedOutput(); err != nil && len(out) == 0 {
		t.Fatalf("warming kcc produced no output: %v", err)
	}

	shimDir, log := a1Shims(t)
	file := pushWriteSource(t, "func main() { let a = [1] let b = push(a, 2) print(b[1]) }")
	outPath := filepath.Join(t.TempDir(), "prog.img")

	cmd := exec.Command(karkain, "build", file, "--engine", "kcc", "--target", target, "-o", outPath)
	cmd.Env = append(os.Environ(),
		"PATH="+shimDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"KARKAIN_KCC_CACHE=0")
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("native build failed: %v\nstdout:\n%s\nstderr:\n%s", err, out.String(), errOut.String())
	}
	combined := out.String() + errOut.String()
	if !strings.Contains(combined, kccNativeProvenance) {
		t.Errorf("native build did not echo kcc provenance %q:\n%s", kccNativeProvenance, combined)
	}
	if calls := a1Calls(t, log); len(calls) != 0 {
		t.Errorf("native build invoked gcc/go: %v", calls)
	}
	img, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("reading native image: %v", err)
	}
	a1ValidateImage(t, img)

	// Positive control: the SAME shims must see gcc on the C23 path. `run` is
	// used deliberately -- `build --target c23` only transpiles to .c and never
	// invokes gcc, so it cannot serve as the control that proves the shim fires.
	c23Cmd := exec.Command(karkain, "run", file, "--engine", "go", "--target", "c23")
	c23Cmd.Env = append(os.Environ(),
		"PATH="+shimDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"KARKAIN_KCC_CACHE=0")
	var c23Out, c23Err bytes.Buffer
	c23Cmd.Stdout = &c23Out
	c23Cmd.Stderr = &c23Err
	if err := c23Cmd.Run(); err != nil {
		t.Fatalf("C23 control run failed: %v\n%s\n%s", err, c23Out.String(), c23Err.String())
	}
	if calls := a1Calls(t, log); len(calls) == 0 {
		t.Error("the gcc/go shims never fired on the C23 control; an empty native " +
			"trace would prove nothing")
	}
}

// TestPushMain_CIWiring is the companion rule from AGENTS.md: a gate is a test
// file PLUS a ci.yml step. A gate that only runs locally is not a gate.
func TestPushMain_CIWiring(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("reading ci.yml: %v", err)
	}
	ci := string(data)
	for _, want := range []string{
		"Run push-in-main native gate",
		"TestPushMain_",
	} {
		if !strings.Contains(ci, want) {
			t.Errorf("ci.yml does not contain %q; this gate must have its own step", want)
		}
	}
}

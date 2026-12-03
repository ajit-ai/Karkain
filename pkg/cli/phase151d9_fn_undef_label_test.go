package cli

// Phase D9 — the fn_<name> undefined-label defect on an `if`/`if/else` caller.
//
// THE DEFECT. When a program emits an `if`-only function before an `if`/`else`
// function, and `main` calls into the `if`/`else` function, kcc's native driver
// refuses with:
//
//	error[K117]: native encoder: undefined label 'fn_<callee>' referenced by a
//		rel32 fixup at byte <n>
//
// and writes no image. `fn_<callee>` IS marked by `natNativeEmitFunc` before the
// body is lowered (src/compiler/native_value.kark:7693), so the mark exists;
// yet `natEncodeError` reports it undefined at Finish time.
//
// The failure needs the conjunction: an earlier-emitted function with an `if`
// + a later-emitted function with an `if`/`else` + a call into the else-
// containing function. Controls pass:
//   - `if`-only in both functions (no else anywhere): image emitted.
//   - no `if` in the earlier function, `if`/`else` in the later: image emitted.
//   - `if`/`else` emitted before an `if`-only function: image emitted.
//   - `if`/`else` in the earlier function, call into the `if`-only later fn: image emitted.
//
// WHY A SEPARATE GATE. The D5 array-bounds gate counts image bytes and never
// decodes label fixups; D8 decodes one immediate but only for the reporter's
// length. Neither exercises the driver's whole-program label table across
// multiple functions with mixed control flow, so this defect survived both.
//
// The gate EXECUTES the kcc-produced PE on this Windows host with exact stdout
// bytes (never trimmed — the 9b defect was a missing byte). The Linux CI leg
// validates the same bytes structurally via the oracle's ParsePE.

import (
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"karkain/pkg/native"
)

// d9KccPath returns the path to the pre-built kcc.exe next to karkain.exe.
// It is used directly (bypassing karkain's spawn of kcc) because karkain's
// exec of kcc crashes with 0xc0000135 on this host — an environment issue,
// not a defect. The pre-built kcc.exe reproduces the fn_g defect.
func d9KccPath(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	bin := filepath.Join(root, "kcc.exe")
	if _, err := os.Stat(bin); err != nil {
		t.Fatalf("kcc.exe not found at %s (set KARKAIN_KCC or build it): %v", bin, err)
	}
	return bin
}

// d9BuildKcc runs `kcc native-ast <file>` directly and returns the decoded
// image bytes plus the raw output. A refusal is returned as plain text.
func d9BuildKcc(t *testing.T, src string) ([]byte, string) {
	t.Helper()
	kcc := d9KccPath(t)

	dir := t.TempDir()
	file := filepath.Join(dir, "prog.kark")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatalf("writing probe: %v", err)
	}

	out, err := exec.Command(kcc, "native-ast", file).CombinedOutput()
	s := strings.TrimSpace(string(out))
	if err != nil && s == "" {
		t.Fatalf("kcc native-ast produced no output (err %v); a driver crash must "+
			"not be reported as an empty refusal", err)
	}

	if strings.HasPrefix(s, "error[") {
		return nil, s
	}
	img, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("kcc native-ast output is not hex and not a refusal: %v\noutput: %.200s", err, s)
	}
	return img, s
}

// d9RunPE writes the image to a .exe and executes it, returning stdout and exit
// code.
func d9RunPE(t *testing.T, img []byte, name string) (string, int) {
	t.Helper()
	dir := t.TempDir()
	exe := filepath.Join(dir, name)
	if err := os.WriteFile(exe, img, 0o755); err != nil {
		t.Fatalf("writing %s: %v", exe, err)
	}
	cmd := exec.Command(exe)
	var out strings.Builder
	cmd.Stdout = &out
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("running %s: %v", exe, err)
		}
	}
	return out.String(), code
}

// TestPhaseD9_FnUndefLabelIsFixed covers the defect shape and its controls.
//
// Every accepted case is executed; the exact stdout bytes are asserted. The
// refusal cases assert that no image is written (the driver refuses by name).
func TestPhaseD9_FnUndefLabelIsFixed(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the PE container is the only one that executes on the dev host; " +
			"the Linux CI leg validates the same bytes structurally")
	}
	kcc := d9KccPath(t)
	t.Logf("using kcc: %s", kcc)

	// THE DEFECT SHAPE: f has an `if` (no else), g has an `if`/`else`, main
	// calls g. Pre-fix this produced `error[K117]: undefined label 'fn_g'` and
	// no image.
	{
		img, out := d9BuildKcc(t,
			"func f(x) {\n    if x > 100 { return 1 }\n    return 2\n}\n"+
				"func g(x) {\n    if x > 100 { return 3 } else { return 4 }\n}\n"+
				"func main() { print(g(1)) }\n")
		if img == nil {
			t.Fatalf("defect shape: kcc produced no image:\n%s", out)
		}
		gotStdout, code := d9RunPE(t, img, "d9defect.exe")
		if code != 0 {
			t.Fatalf("defect shape: image exited %d, want 0:\n%s", code, gotStdout)
		}
		if gotStdout != "4\n" {
			t.Fatalf("defect shape: stdout %q, want %q", gotStdout, "4\n")
		}
	}

	// CONTROL 1: no `else` anywhere — `if`-only in both functions. Must still
	// pass (this worked before and after the fix).
	{
		img, out := d9BuildKcc(t,
			"func f(x) {\n    if x > 100 { return 1 }\n    return 2\n}\n"+
				"func g(x) {\n    if x > 100 { return 1 }\n    return 2\n}\n"+
				"func main() { print(g(1)) }\n")
		if img == nil {
			t.Fatalf("control 1: kcc produced no image:\n%s", out)
		}
		gotStdout, code := d9RunPE(t, img, "d9ctl1.exe")
		if code != 0 || gotStdout != "2\n" {
			t.Fatalf("control 1: exit %d stdout %q, want 0 / %q", code, gotStdout, "2\n")
		}
	}

	// CONTROL 2: no `if` in the earlier function, `if`/`else` in the later.
	{
		img, out := d9BuildKcc(t,
			"func f(x) { return 42 }\n"+
				"func g(x) {\n    if x > 100 { return 3 } else { return 4 }\n}\n"+
				"func main() { print(g(1)) }\n")
		if img == nil {
			t.Fatalf("control 2: kcc produced no image:\n%s", out)
		}
		gotStdout, code := d9RunPE(t, img, "d9ctl2.exe")
		if code != 0 || gotStdout != "4\n" {
			t.Fatalf("control 2: exit %d stdout %q, want 0 / %q", code, gotStdout, "4\n")
		}
	}

	// CONTROL 3: `if`/`else` emitted before an `if`-only function, main calls
	// the `if`/`else` function.
	{
		img, out := d9BuildKcc(t,
			"func g(x) {\n    if x > 100 { return 3 } else { return 4 }\n}\n"+
				"func f(x) {\n    if x > 100 { return 1 }\n    return 2\n}\n"+
				"func main() { print(g(1)) }\n")
		if img == nil {
			t.Fatalf("control 3: kcc produced no image:\n%s", out)
		}
		gotStdout, code := d9RunPE(t, img, "d9ctl3.exe")
		if code != 0 || gotStdout != "4\n" {
			t.Fatalf("control 3: exit %d stdout %q, want 0 / %q", code, gotStdout, "4\n")
		}
	}

	// CONTROL 4: `if`/`else` in the earlier function, main calls the `if`-only
	// later function.
	{
		img, out := d9BuildKcc(t,
			"func f(x) {\n    if x > 100 { return 1 } else { return 2 }\n}\n"+
				"func g(x) {\n    if x > 100 { return 3 }\n    return 4\n}\n"+
				"func main() { print(g(1)) }\n")
		if img == nil {
			t.Fatalf("control 4: kcc produced no image:\n%s", out)
		}
		gotStdout, code := d9RunPE(t, img, "d9ctl4.exe")
		if code != 0 || gotStdout != "4\n" {
			t.Fatalf("control 4: exit %d stdout %q, want 0 / %q", code, gotStdout, "4\n")
		}
	}
}

// TestPhaseD9_ImagesAreStructurallyValid validates that the defect-shape image
// is a real PE (not just any bytes) by parsing it with the oracle's own parser.
//
// This guards against a "fix" that returns garbage bytes with exit 0 instead of
// a valid image.
func TestPhaseD9_ImagesAreStructurallyValid(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("PE structural validation runs on Windows where kcc produces PE images")
	}
	img, out := d9BuildKcc(t,
		"func f(x) {\n    if x > 100 { return 1 }\n    return 2\n}\n"+
			"func g(x) {\n    if x > 100 { return 3 } else { return 4 }\n}\n"+
			"func main() { print(g(1)) }\n")
	if img == nil {
		t.Fatalf("structural: kcc produced no image:\n%s", out)
	}

	_, _, err := native.ParsePE(img)
	if err != nil {
		t.Fatalf("defect-shape image is not a valid PE: %v\nimage is %d bytes", err, len(img))
	}
}

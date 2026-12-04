// v1.2.42 - KIR is the PRODUCTION input of the native backend.
//
// Before this slice, `kcc native-kir` was a measurement command while every
// real `kcc build` / `kcc run` lowered the original AST. The two paths are
// now unified at natKIRLower: emit KIR, decode it, lower only the decoded
// program. This gate drives the REAL build/run commands through a fresh kcc,
// checks the emitted image with the oracle's container parser, executes it,
// and proves with PATH shims that no gcc/go was involved.
//
// `--ast` remains as an explicit native-only escape hatch; it is compared
// byte for byte against the default path rather than left as an untested
// branch.
package cli

import (
	"bytes"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const v1242Program = "func main() {\n let x = 40\n print(x + 2)\n}\n"

func v1242Write(t *testing.T, dir, name, src string) string {
	t.Helper()
	p := filepath.Join(dir, name+".kark")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func v1242Out(dir, name string) string {
	p := filepath.Join(dir, name)
	// The test binary knows the real host; a GOOS env var set by callers
	// would not change which container the emitted image actually is.
	if isWindows() {
		p += ".exe"
	}
	return p
}

func v1242Build(t *testing.T, kcc, shimDir, src, out string, extra ...string) (string, string, int) {
	t.Helper()
	args := []string{"build", src, "--target", a1HostTarget(), "--output", out}
	args = append(args, extra...)
	return a1Run(t, kcc, args, shimDir)
}

// The default production build must consume KIR and produce the SAME image
// as an explicit AST build, with no external tool invocation on either path.
func TestPhaseV1242_ProductionBuildConsumesKIR(t *testing.T) {
	_, kcc := a1Prepare(t)
	shimDir, log := a1Shims(t)
	dir := t.TempDir()
	src := v1242Write(t, dir, "main", v1242Program)

	outKIR := v1242Out(dir, "from-kir")
	stdout, stderr, code := v1242Build(t, kcc, shimDir, src, outKIR)
	if code != 0 {
		t.Fatalf("kcc build exit %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "[kcc] native request ") {
		t.Fatalf("image was not attributed to kcc: %q", stdout)
	}
	imgKIR, err := os.ReadFile(outKIR)
	if err != nil {
		t.Fatalf("kcc did not write an image: %v\nstdout: %s", err, stdout)
	}
	a1ValidateImage(t, imgKIR)

	proc := exec.Command(outKIR)
	var runOut bytes.Buffer
	proc.Stdout = &runOut
	if err := proc.Run(); err != nil {
		t.Fatalf("executing production image: %v", err)
	}
	if runOut.String() != "42\n" {
		t.Fatalf("production stdout = %q, want %q", runOut.String(), "42\n")
	}

	outAST := v1242Out(dir, "from-ast")
	stdout2, stderr2, code2 := v1242Build(t, kcc, shimDir, src, outAST, "--ast")
	if code2 != 0 {
		t.Fatalf("kcc build --ast exit %d\nstdout:\n%s\nstderr:\n%s", code2, stdout2, stderr2)
	}
	imgAST, err := os.ReadFile(outAST)
	if err != nil {
		t.Fatalf("--ast path wrote no image: %v", err)
	}
	if !bytes.Equal(imgKIR, imgAST) {
		t.Fatalf("KIR production image (%d bytes, %s) differs from AST image (%d bytes, %s)",
			len(imgKIR), hex.EncodeToString(imgKIR[:16]), len(imgAST), hex.EncodeToString(imgAST[:16]))
	}

	if calls := a1Calls(t, log); len(calls) != 0 {
		t.Fatalf("native builds invoked external tools: %v", calls)
	}
}

// The implicit native default used by `karkain run --engine kcc` must go
// through the KIR path too. A C23 fallback here would be visible both as a
// disclosure line and as a gcc invocation, so either one fails the gate.
func TestPhaseV1242_CLIRunConsumesKIR(t *testing.T) {
	p0PrependTools(t)
	cli, kcc := a1Prepare(t)
	dir := t.TempDir()
	src := v1242Write(t, dir, "main", v1242Program)
	env := []string{"KARKAIN_KCC=" + kcc, "KARKAIN_KCC_CACHE=0", "KARKAIN_ENGINE=kcc"}
	out, code := p0Run(cli, dir, env, "run", src)
	if code != 0 {
		t.Fatalf("karkain run exit %d:\n%s", code, out)
	}
	got := strings.ReplaceAll(out, "\r\n", "\n")
	if got != "42\n" {
		t.Fatalf("stdout = %q, want %q", got, "42\n")
	}
	if strings.Contains(out, "native backend declined; using c23 backend:") {
		t.Fatalf("implicit native run silently took the C23 fallback: %q", out)
	}
}

// A construct the KIR decoder does not understand must be a LOUD K139
// refusal, never a C23 fallback that hides the missing decoder coverage.
func TestPhaseV1242_DecodeRefusalIsLoud(t *testing.T) {
	_, kcc := a1Prepare(t)
	shimDir, log := a1Shims(t)
	dir := t.TempDir()
	// An enum declaration renders as an KIR "enum" statement; nkDecode has
	// no arm for it, so the native build must refuse by name.
	src := v1242Write(t, dir, "enum", "enum Color { Red, Blue }\nfunc main() { print(1) }\n")
	stdout, _, code := a1Run(t, kcc, []string{"build", src, "--target", a1HostTarget()}, shimDir)
	if code != 0 {
		t.Fatalf("kcc build exit %d: %s", code, stdout)
	}
	if !strings.Contains(stdout, "error[K139]") || !strings.Contains(stdout, "unsupported statement 'enum'") {
		t.Fatalf("decoder refusal is not a controlled, named diagnostic: %q", stdout)
	}
	if strings.Contains(stdout, "MZ") || strings.Contains(stdout, "4d5a") {
		t.Fatal("an image was printed for a refused program")
	}
	if calls := a1Calls(t, log); len(calls) != 0 {
		t.Fatalf("refused build invoked external tools: %v", calls)
	}
}

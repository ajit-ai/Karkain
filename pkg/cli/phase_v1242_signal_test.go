// v1.2.41 corrective: signal disposition handler values were inverted.
// os_signal_ignore wrote SIG_DFL(0) and os_signal_default wrote SIG_IGN(1),
// so a raised SIGINT killed the process after the first print. This gate
// pins the .kark inversion and proves the executed behaviour where an ELF
// runner exists (Linux CI); on Windows the image is validated structurally.
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"karkain/pkg/native"
)

func TestPhaseV1242_SignalHandlerInversionInKark(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(repoRoot(t), "src", "compiler", "native_signal.kark"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	if !strings.Contains(src, "natMovRegImm32(s, natRegRAX(), 1 - dfl)") {
		t.Fatal("native_signal.kark does not invert the handler value")
	}
	if strings.Contains(src, "natMovRegImm32(s, natRegRAX(), dfl)") {
		t.Fatal("the inverted SIG_DFL/SIG_IGN write is still present")
	}
}

func TestPhaseV1242_NativeSignalImageAndExecution(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir, err := os.MkdirTemp("", "karkain-v1242-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	srcFile := filepath.Join(dir, "signal.kark")
	src := "func main() {\n    print(os_signal_ignore(2))\n    print(os_signal_raise(2))\n    print(42)\n}\n"
	if err := os.WriteFile(srcFile, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	img := filepath.Join(dir, "signal.img")
	cmd := exec.Command(kcc, "build", srcFile, "--target", "native-x86_64-linux", "--output", img)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("native build failed: %v\n%s", err, string(out))
	}
	data, err := os.ReadFile(img)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := native.Parse(data); err != nil {
		t.Fatalf("oracle rejected ELF: %v", err)
	}
	if runtime.GOOS != "linux" {
		t.Logf("ELF execution not attempted on %s/%s; structural validation only; Linux CI executes this gate",
			runtime.GOOS, runtime.GOARCH)
		return
	}
	run := exec.Command(img)
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("signal program failed: %v\n%s", err, string(out))
	}
	if string(out) != "0\n0\n42\n" {
		t.Fatalf("stdout = %q, want %q", string(out), "0\n0\n42\n")
	}
}

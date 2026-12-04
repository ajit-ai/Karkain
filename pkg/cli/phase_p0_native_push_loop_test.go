// P0 native reliability: push() inside a bounded loop lowers through the kcc
// native driver, and the native-first implicit build path discloses a C23
// fallback when kcc explicitly declines a construct it does not own.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhaseP0_NativePushInLoop(t *testing.T) {
	p0PrependTools(t)
	cli := buildKarkain(t)
	kcc := phase95KCC(t)
	env := []string{"KARKAIN_KCC=" + kcc, "KARKAIN_KCC_CACHE=0"}

	// A native-only program: no array print, no spawn. It proves push-in-loop
	// lowering and the bounded arena by executing the emitted PE.
	dir := t.TempDir()
	src := filepath.Join(dir, "main.kark")
	program := "func main() {\n    int[] a = []\n    int i = 0\n    while (i < 5) {\n        push(a, i)\n        i = i + 1\n    }\n    print(len(a))\n    print(a[0])\n    print(a[4])\n}\n"
	if err := os.WriteFile(src, []byte(program), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := p0Run(cli, dir, env, "run", src, "--engine", "kcc", "--target", nativeHostTargetName())
	if code != 0 {
		t.Fatalf("native push-in-loop run exit %d:\n%s", code, out)
	}
	got := strings.ReplaceAll(out, "\r\n", "\n")
	if got != "5\n0\n4\n" {
		t.Fatalf("native stdout = %q, want %q", got, "5\n0\n4\n")
	}
}

func TestPhaseP0_NativeFirstDisclosesFallback(t *testing.T) {
	p0PrependTools(t)
	root := repoRoot(t)
	cli := buildKarkain(t)
	kcc := phase95KCC(t)
	env := []string{"KARKAIN_KCC=" + kcc, "KARKAIN_KCC_CACHE=0"}

	cases := []struct {
		rel    string
		golden string
	}{
		{"examples/01-fundamentals/06_loops.kark", "0\n1\n2\n3\n4\n55\n[3, 2, 1]\n"},
		{"examples/08-concurrency/01_parallel_sum.kark", "285\n"},
	}
	for _, tc := range cases {
		t.Run(tc.rel, func(t *testing.T) {
			src := filepath.Join(root, filepath.FromSlash(tc.rel))
			exe := filepath.Join(t.TempDir(), "prog.exe")
			out, code := p0Run(cli, root, env, "build", src, "-o", exe, "--engine", "kcc")
			if code != 0 {
				t.Fatalf("native-first build exit %d:\n%s", code, out)
			}
			if !strings.Contains(out, "native backend declined; using c23 backend:") {
				t.Fatalf("C23 fallback was not disclosed: %q", out)
			}
			runOut, runCode := p0Run(exe, root, nil)
			if runCode != 0 {
				t.Fatalf("run exit %d:\n%s", runCode, runOut)
			}
			if strings.ReplaceAll(runOut, "\r\n", "\n") != tc.golden {
				t.Fatalf("stdout = %q, want %q", runOut, tc.golden)
			}
		})
	}
}

func nativeHostTargetName() string {
	if isWindows() {
		return NativeWindowsTarget
	}
	return NativeLinuxTarget
}

// Package cli — v1.2.x NAT-KAMA: executable native memory foundation.
//
// Separate from TestPhaseKAMARuntime_ (the C23 runtime gate). This gate
// executes real .kark programs through kcc's C-free native backend, with
// failing go/gcc/clang/cl shims proving no external tool was involved.
package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const nativeKAMAWant = "42\n1\n2\n2\n1\n0\n0\n64\n16\n32\n0\n1\n"

func nativeKAMATarget() string {
	switch runtime.GOOS {
	case "linux":
		return "native-x86_64-linux"
	case "darwin":
		return "native-x86_64-macos"
	default:
		return "native-x86_64-windows"
	}
}

func nativeKAMARun(t *testing.T, cli, kcc, engine, target, src, out, shimPath string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	args := []string{"run", src, "--engine", engine}
	if target != "" {
		args = append(args, "--target", target)
	}
	if out != "" {
		args = append(args, "-o", out)
	}
	cmd := exec.CommandContext(ctx, cli, args...)
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	if shimPath != "" {
		cmd.Env = append(cmd.Env, "PATH="+shimPath)
	}
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("timed out: %s %s %s", engine, target, src)
	}
	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	combined := strings.ReplaceAll(stdout.String(), "\r\n", "\n")
	if code != 0 {
		combined += stderr.String()
	}
	return combined, code
}

func nativeKAMASource(t *testing.T, name, body string) string {
	t.Helper()
	dir, err := os.MkdirTemp(repoRoot(t), "nativekama")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	p := filepath.Join(dir, name+".kark")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPhaseNativeKAMA_NativeExecutionExactBytes(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "kama", "02_native_runtime.kark")
	if _, err := os.Stat(src); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "tools.log")
	shims := natNetShims(t, dir, log)
	out, code := nativeKAMARun(t, cli, kcc, "kcc", nativeKAMATarget(), src, "", shims)
	if code != 0 || out != nativeKAMAWant {
		t.Errorf("native kcc: exit=%d stdout=%q want=%q", code, out, nativeKAMAWant)
	}
	if traced := natNetReadLog(t, log); strings.TrimSpace(traced) != "" {
		t.Errorf("native path invoked an external tool: %s", traced)
	}
}

func TestPhaseNativeKAMA_C23ReferenceParity(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "kama", "02_native_runtime.kark")
	for _, eng := range []string{"go", "kcc"} {
		out, code := nativeKAMARun(t, cli, kcc, eng, "c23", src, "", "")
		if code != 0 || out != nativeKAMAWant {
			t.Errorf("%s C23 reference: exit=%d stdout=%q want=%q", eng, code, out, nativeKAMAWant)
		}
	}
}

func TestPhaseNativeKAMA_RepeatedLifecycle(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := nativeKAMASource(t, "repeat", `func main() {
    let b1 = rc_new(7)
    let b2 = rc_new(9)
    let r1 = rc_retain(b1)
    let r2 = rc_retain(b2)
    let c1 = rc_strong_count(b1)
    let c2 = rc_strong_count(b2)
    let d1 = rc_release(b1)
    let d2 = rc_release(b2)
    let z1 = rc_release(b1)
    let z2 = rc_release(b2)
    let dead1 = rc_get(b1)
    let dead2 = rc_get(b2)
    print(r1)
    print(r2)
    print(c1)
    print(c2)
    print(d1)
    print(d2)
    print(z1)
    print(z2)
    print(dead1)
    print(dead2)
}
`)
	out, code := nativeKAMARun(t, cli, kcc, "kcc", nativeKAMATarget(), src, "", "")
	want := "2\n2\n2\n2\n1\n1\n0\n0\n0\n0\n"
	if code != 0 || out != want {
		t.Errorf("repeated lifecycle: exit=%d stdout=%q want=%q", code, out, want)
	}
}

func TestPhaseNativeKAMA_InvalidOperationsRefused(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct{ name, body, want string }{
		{"alignment", "func main() { let a = arena_new(9); print(1) }", "multiple of 8"},
		{"overflow", "func main() { let a = arena_new(8192); print(1) }", "4080"},
		{"zero", "func main() { let a = arena_new(0); print(1) }", "positive"},
		{"misaligned_alloc", "func main() { let a = arena_new(64); let p = arena_alloc(a, 9); print(1) }", "multiple of 8"},
		{"arity", "func main() { let b = rc_new(7); print(rc_retain(b, 2)) }", "rc_retain() takes 1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := nativeKAMASource(t, tc.name, tc.body+"\n")
			img := filepath.Join(t.TempDir(), "refused.exe")
			out, code := nativeKAMARun(t, cli, kcc, "kcc", nativeKAMATarget(), src, img, "")
			if code == 0 || !strings.Contains(out, "error[K145]") || !strings.Contains(out, tc.want) {
				t.Errorf("refusal is not precise: exit=%d out=%q want phrase %q", code, out, tc.want)
			}
			if _, err := os.Stat(img); err == nil {
				t.Errorf("refusal wrote an image at %s", img)
			}
		})
	}
}

func TestPhaseNativeKAMA_GoNativeBoundary(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := nativeKAMASource(t, "gonative", "func main() { let b = rc_new(7); print(rc_get(b)) }\n")
	out, code := nativeKAMARun(t, cli, kcc, "go", nativeKAMATarget(), src, "", "")
	if code == 0 || !strings.Contains(out, "rc_new") {
		t.Errorf("Go native backend must refuse rc_new by name: exit=%d out=%q", code, out)
	}
}

func TestPhaseNativeKAMA_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "Run v1.2.x NAT-KAMA native memory gate"); n != 2 {
		t.Errorf("native KAMA gate appears %d times in ci.yml, want 2", n)
	}
}

// Package cli — v1.3.0 GA S2-C: native `.kark` orchestration for `kark build`.
//
// The build responsibilities live in src/compiler/kark_cli.kark and
// buildNativeFile (src/compiler/main.kark). This gate drives the native driver
// DIRECTLY, validates the produced container with the Go oracle library, and
// keeps the public adapter on its existing working path.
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

	"karkain/pkg/native"
)

func v130S2CBuild(t *testing.T, kcc, src, target, out string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, kcc, "kark-build", src, "--target", target, "--output", out)
	outb, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("kcc kark-build timed out: %s", target)
	}
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("kcc kark-build: %v", err)
		}
	}
	// The driver prints a long hex image line; keep only contract lines.
	lines := []string{}
	for _, l := range strings.Split(strings.ReplaceAll(string(outb), "\r\n", "\n"), "\n") {
		if len(l) < 240 {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n"), code
}

func v130S2CSource(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPhaseV130GA_S2C_NativeWindowsBuildAndExecute(t *testing.T) {
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()
	src := v130S2CSource(t, dir, "hello.kark", "func main() { print(\"Hello, Karkain!\") }\n")
	out := filepath.Join(dir, "hello.exe")
	text, _ := v130S2CBuild(t, kcc, src, "native-x86_64-windows", out)

	if !strings.Contains(text, "[kcc] native request native-x86_64-windows") {
		t.Errorf("no kcc provenance: %s", text)
	}
	if !strings.Contains(text, "[kcc] native image") || !strings.Contains(text, "[ok] "+out) {
		t.Errorf("no build verdict for %s: %s", out, text)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("no image at requested output path: %v", err)
	}
	if _, _, err := native.ParsePE(data); err != nil {
		t.Errorf("oracle rejected the produced PE: %v", err)
	}
	if runtime.GOOS == "windows" {
		run, rerr := exec.Command(out).CombinedOutput()
		if rerr != nil || !strings.Contains(string(run), "Hello, Karkain!") {
			t.Errorf("built PE did not execute: %v %q", rerr, run)
		}
	}
}

func TestPhaseV130GA_S2C_TargetSelectionAndArtifacts(t *testing.T) {
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()
	src := v130S2CSource(t, dir, "hello.kark", "func main() { print(7) }\n")
	win := filepath.Join(dir, "p.exe")
	lin := filepath.Join(dir, "p.elf")
	tw, _ := v130S2CBuild(t, kcc, src, "native-x86_64-windows", win)
	tl, _ := v130S2CBuild(t, kcc, src, "native-x86_64-linux", lin)
	if !strings.Contains(tw, "os=windows") || !strings.Contains(tl, "os=linux") {
		t.Errorf("target selection not observable:\nwin=%s\nlinux=%s", tw, tl)
	}
	wd, werr := os.ReadFile(win)
	ld, lerr := os.ReadFile(lin)
	if werr != nil || lerr != nil {
		t.Fatalf("missing artifacts: %v %v", werr, lerr)
	}
	if _, _, err := native.ParsePE(wd); err != nil {
		t.Errorf("Windows artifact invalid: %v", err)
	}
	if _, _, err := native.Parse(ld); err != nil {
		t.Errorf("Linux artifact invalid: %v", err)
	}
	if string(wd) == string(ld) {
		t.Error("distinct targets produced identical images")
	}
}

func TestPhaseV130GA_S2C_NegativesAreNamed(t *testing.T) {
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()
	bad := v130S2CSource(t, dir, "bad.kark", "func main() { print(nope) }\n")

	out := filepath.Join(dir, "bad.exe")
	text, _ := v130S2CBuild(t, kcc, bad, "native-x86_64-windows", out)
	if !strings.Contains(text, "error[K102]") || strings.Contains(text, "[ok] ") {
		t.Errorf("invalid source not refused by name: %s", text)
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("invalid source produced an image")
	}

	out2 := filepath.Join(dir, "c23.exe")
	text, _ = v130S2CBuild(t, kcc, bad, "c23", out2)
	if !strings.Contains(text, "error[K145]") || !strings.Contains(text, "--target c23") {
		t.Errorf("unsupported target not refused by name: %s", text)
	}
	if _, err := os.Stat(out2); err == nil {
		t.Error("unsupported target produced an image")
	}

	out3 := filepath.Join(dir, "missing.exe")
	text, _ = v130S2CBuild(t, kcc, filepath.Join(dir, "missing.kark"), "native-x86_64-windows", out3)
	if strings.Contains(text, "[kcc] native request") || strings.Contains(text, "[ok] ") {
		t.Errorf("missing source reported a native build verdict: %s", text)
	}
	if _, err := os.Stat(out3); err == nil {
		t.Error("missing source produced an image")
	}
}

func TestPhaseV130GA_S2C_NoSilentGoFallback(t *testing.T) {
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()
	bad := v130S2CSource(t, dir, "bad.kark", "func main() { print(nope) }\n")
	text, _ := v130S2CBuild(t, kcc, bad, "native-x86_64-windows", filepath.Join(dir, "x.exe"))
	for _, leaked := range []string{"Go front end", "karkain build", "build successful"} {
		if strings.Contains(text, leaked) {
			t.Errorf("failure output contains Go adapter text %q: %s", leaked, text)
		}
	}
}

func TestPhaseV130GA_S2C_PublicBuildStillWorks(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := t.TempDir()
	src := v130S2CSource(t, dir, "hello.kark", "func main() { print(7) }\n")
	out := filepath.Join(dir, "public.exe")
	cmd := exec.Command(cli, "build", src, "--target", "native-x86_64-windows", "-o", out)
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	combined, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("public kark build regressed: %v\n%s", err, combined)
	}
	if _, err := os.Stat(out); err != nil {
		t.Errorf("public build produced no artifact: %v", err)
	}
}

func TestPhaseV130GA_S2C_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.3.0 GA S2-C native build gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.3.0 GA S2-C native build gate'")
	}
}

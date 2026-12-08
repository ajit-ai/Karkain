// Package cli — v1.3.0 GA S3d-2: native string helpers on the C-free CLI path.
//
// Concatenation is lowered natively by the existing string-value model
// (str_concat rewrites to `+`, with the arena-backed concat helper). This gate
// proves it through the PUBLIC native target with go/gcc/clang/cl intercepted.
// ASCII uppercase is NOT yet lowered: its refusal must be named, and this file
// pins that boundary rather than pretending the operation works.
package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func v130S3D2Shims(t *testing.T, dir, log string) string {
	t.Helper()
	for _, name := range []string{"go", "gcc", "clang", "cl"} {
		if runtimeWindows() {
			body := "@echo off\r\necho " + strings.ToUpper(name) + " %* >> \"" + log + "\"\r\nexit /b 127\r\n"
			if err := os.WriteFile(filepath.Join(dir, name+".cmd"), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		} else {
			body := "#!/bin/sh\necho '" + name + " '\"$*\" >> '" + log + "'\nexit 127\n"
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir + string(os.PathListSeparator) + os.Getenv("PATH")
}

func runtimeWindows() bool { return os.PathSeparator == '\\' }

func v130S3D2Run(t *testing.T, exe string, args []string, env []string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("timed out: %v", args)
	}
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatal(err)
		}
	}
	return strings.ReplaceAll(string(out), "\r\n", "\n"), code
}

func v130S3D2Source(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name+".kark")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPhaseV130GA_S3D2_NativeConcatIsCFree(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := t.TempDir()
	shimDir := filepath.Join(dir, "shims")
	if err := os.Mkdir(shimDir, 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "tool.log")
	shimPath := v130S3D2Shims(t, shimDir, log)
	src := v130S3D2Source(t, "concat", "func main() { print(\"ab\" + \"cd\") }\n")
	env := append(os.Environ(), "KARKAIN_KCC="+kcc, "PATH="+shimPath)

	out, code := v130S3D2Run(t, cli, []string{"run", src, "--engine", "kcc", "--target", a1HostTarget()}, env)
	if code != 0 || !strings.Contains(out, "abcd") {
		t.Errorf("native concat failed: code=%d out=%q", code, out)
	}
	if data, err := os.ReadFile(log); err == nil && len(data) > 0 {
		t.Errorf("native concat invoked a forbidden tool: %s", data)
	}

	// Positive control: the same shims MUST catch the C23 path.
	_ = os.Remove(log)
	_, c23code := v130S3D2Run(t, cli, []string{"run", src, "--engine", "kcc", "--target", "c23"}, env)
	data, err := os.ReadFile(log)
	// With gcc intercepted the C23 path MUST fail (ExitEnv=6) and MUST leave a
	// non-empty log. A successful C23 run here would mean the shim did not fire.
	if err != nil || len(data) == 0 {
		t.Errorf("positive control did not fire: code=%d err=%v log=%q", c23code, err, data)
	}
}

func TestPhaseV130GA_S3D2_UnsupportedUppercaseIsNamed(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	// stdlib discovery is repo-relative; a t.TempDir source fails staging before
	// the native driver is ever asked, which would prove nothing about the
	// wrapper refusal. Place the probe at the repository root and clean it up.
	src := filepath.Join(repoRoot(t), "s3d2_upper_probe.kark")
	if err := os.WriteFile(src, []byte("import std.string\nfunc main() { print(str_to_upper(\"abc\")) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(src)
	env := append(os.Environ(), "KARKAIN_KCC="+kcc)
	out, code := v130S3D2Run(t, cli, []string{"run", src, "--engine", "kcc", "--target", a1HostTarget()}, env)
	if code == 0 {
		t.Errorf("unsupported uppercase was accepted: %q", out)
	}
	if !strings.Contains(out, "str_to_upper") {
		t.Errorf("refusal does not name str_to_upper: %q", out)
	}
}

func TestPhaseV130GA_S3D2_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(raw), "Run v1.3.0 GA S3d-2 string helper gate") != 2 {
		t.Error("S3d-2 gate must be a step in both required jobs")
	}
}

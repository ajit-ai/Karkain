// Package cli — v1.3.0 GA S3d-2D: genuine C-free `stdlib_v2` acceptance.
//
// The shipped example imports three stdlib modules and is executed through the
// public native CLI with go/gcc/clang/cl intercepted. The C23 path is the
// positive control proving the shims detect attempted invocation.
package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var v130S3D2DWant = "5\nabcd\n00e0cba20c10cac449eb885a9926a4b646f0ac163ed7fbc5704d9d8a057ef44d\ncm91bmR0cmlw\n"

func v130S3D2DShims(t *testing.T, dir, log string) string {
	t.Helper()
	for _, name := range []string{"go", "gcc", "clang", "cl"} {
		if os.PathSeparator == '\\' {
			body := fmt.Sprintf("@echo off\r\necho %s %%* >> \"%s\"\r\nexit /b 127\r\n", strings.ToUpper(name), log)
			if err := os.WriteFile(filepath.Join(dir, name+".cmd"), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		} else {
			body := fmt.Sprintf("#!/bin/sh\necho '%s '\"$*\" >> '%s'\nexit 127\n", name, log)
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir + string(os.PathListSeparator) + os.Getenv("PATH")
}

func v130S3D2DRun(t *testing.T, exe string, args []string, env []string) (string, int) {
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

func TestPhaseV130GA_S3D2D_NativeStdlibAcceptance(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "stdlib_v2_native", "main.kark")
	if _, err := os.Stat(src); err != nil {
		t.Fatalf("shipped acceptance example missing: %v", err)
	}

	dir := t.TempDir()
	shimDir := filepath.Join(dir, "shims")
	if err := os.Mkdir(shimDir, 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "tool.log")
	shimPath := v130S3D2DShims(t, shimDir, log)
	baseEnv := os.Environ()
	nativeEnv := append(append([]string{}, baseEnv...), "KARKAIN_KCC="+kcc, "PATH="+shimPath)
	refEnv := append(append([]string{}, baseEnv...), "KARKAIN_KCC="+kcc)

	out, code := v130S3D2DRun(t, cli, []string{"run", src, "--engine", "kcc", "--target", a1HostTarget()}, nativeEnv)
	if code != 0 || out != v130S3D2DWant {
		t.Errorf("native stdlib acceptance: code=%d stdout=%q want=%q", code, out, v130S3D2DWant)
	}
	if data, err := os.ReadFile(log); err == nil && len(data) > 0 {
		t.Errorf("C-free native path invoked a forbidden tool: %s", data)
	}

	ref, rcode := v130S3D2DRun(t, cli, []string{"run", src, "--engine", "go"}, refEnv)
	if rcode != 0 || ref != v130S3D2DWant {
		t.Errorf("reference parity: code=%d stdout=%q want=%q", rcode, ref, v130S3D2DWant)
	}

	// Positive control: the same shims MUST fire on the C23 path.
	_ = os.Remove(log)
	_, c23code := v130S3D2DRun(t, cli, []string{"run", src, "--engine", "kcc", "--target", "c23"}, nativeEnv)
	data, err := os.ReadFile(log)
	if err != nil || len(data) == 0 {
		t.Errorf("positive control did not fire: code=%d err=%v", c23code, err)
	}
}

func TestPhaseV130GA_S3D2D_UnsupportedWrapperNamed(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	// stdlib discovery is repo-relative; a t.TempDir source fails staging before
	// the native driver is asked, which would prove nothing about the wrapper.
	src := filepath.Join(repoRoot(t), "s3d2d_unsupported_probe.kark")
	body := "import std.encoding\nfunc main() { print(hex_encode(\"abc\")) }\n"
	if err := os.WriteFile(src, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(src)
	env := append(os.Environ(), "KARKAIN_KCC="+kcc)
	out, code := v130S3D2DRun(t, cli, []string{"run", src, "--engine", "kcc", "--target", a1HostTarget()}, env)
	if code == 0 {
		t.Errorf("unsupported wrapper was accepted: %q", out)
	}
	if !strings.Contains(out, "hex_encode") {
		t.Errorf("refusal does not name hex_encode: %q", out)
	}
}

func TestPhaseV130GA_S3D2D_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(raw), "Run v1.3.0 GA S3d-2D native stdlib gate") != 2 {
		t.Error("S3d-2D gate must be a step in both required jobs")
	}
}

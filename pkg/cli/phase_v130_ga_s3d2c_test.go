// Package cli — v1.3.0 GA S3d-2C: CLI-level string equality.
//
// The direct-driver gate (TestPhaseV127Streq_) proves equality in the kcc
// driver. This gate proves the same operations through the PUBLIC native CLI
// with go/gcc/clang/cl intercepted. The accepted source form uses integer
// prints in the branches; printing a STRING LITERAL inside a branch is a
// separate, documented native-driver boundary and is pinned as a refusal.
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

func v130S3D2CShims(t *testing.T, dir, log string) string {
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

func v130S3D2CRun(t *testing.T, exe string, args []string, env []string) (string, int) {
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

func v130S3D2CSource(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(repoRoot(t), "s3d2c_"+name+".kark")
	if err := os.WriteFile(p, []byte(body+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(p) })
	return p
}

func TestPhaseV130GA_S3D2C_EqualityCFreeParity(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := t.TempDir()
	shimDir := filepath.Join(dir, "shims")
	if err := os.Mkdir(shimDir, 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "tool.log")
	shimPath := v130S3D2CShims(t, shimDir, log)
	// Independent copies: append() on os.Environ() can alias the backing array,
	// which would leak the shim PATH into the reference leg.
	baseEnv := os.Environ()
	nativeEnv := append(append([]string{}, baseEnv...), "KARKAIN_KCC="+kcc, "PATH="+shimPath)
	refEnv := append(append([]string{}, baseEnv...), "KARKAIN_KCC="+kcc)

	cases := []struct{ name, body, want string }{
		{"literal_eq", `func main() { if ("abc" == "abc") { print(1) } else { print(0) } }`, "1\n"},
		{"literal_ne", `func main() { if ("abc" != "abd") { print(1) } else { print(0) } }`, "1\n"},
		{"locals", "func main() { let a = \"x\"\nlet b = \"x\"\nif (a == b) { print(1) } }", "1\n"},
		{"empty", "func main() { let a = \"\"\nlet b = \"\"\nif (a == b) { print(1) } }", "1\n"},
		{"different_length", "func main() { let a = \"\"\nlet b = \"x\"\nif (a == b) { print(1) } else { print(0) } }", "0\n"},
		{"prefix", "func main() { let a = \"ab\"\nlet b = \"abc\"\nif (a == b) { print(1) } else { print(0) } }", "0\n"},
		{"case_sensitive", "func main() { let a = \"Ab\"\nlet b = \"ab\"\nif (a == b) { print(1) } else { print(0) } }", "0\n"},
		{"punctuation", "func main() { let a = \"a b!?\"\nlet b = \"a b!?\"\nif (a == b) { print(1) } else { print(0) } }", "1\n"},
	}
	for _, c := range cases {
		src := v130S3D2CSource(t, c.name, c.body)
		_ = os.Remove(log)
		out, code := v130S3D2CRun(t, cli, []string{"run", src, "--engine", "kcc", "--target", a1HostTarget()}, nativeEnv)
		if code != 0 || out != c.want {
			t.Errorf("%s: native exit=%d stdout=%q want=%q", c.name, code, out, c.want)
		}
		if data, err := os.ReadFile(log); err == nil && len(data) > 0 {
			t.Errorf("%s: native path invoked a forbidden tool: %s", c.name, data)
		}
		ref, rcode := v130S3D2CRun(t, cli, []string{"run", src, "--engine", "go"}, refEnv)
		if rcode != 0 || ref != c.want {
			t.Errorf("%s: reference exit=%d stdout=%q want=%q", c.name, rcode, ref, c.want)
		}
	}

	// Positive control: the same shims MUST fire on the C23 path.
	src := v130S3D2CSource(t, "control", cases[0].body)
	_ = os.Remove(log)
	_, code := v130S3D2CRun(t, cli, []string{"run", src, "--engine", "kcc", "--target", "c23"}, nativeEnv)
	data, err := os.ReadFile(log)
	if err != nil || len(data) == 0 {
		t.Errorf("positive control did not fire: code=%d err=%v", code, err)
	}
}

func TestPhaseV130GA_S3D2C_StringPrintInBranchBoundary(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := v130S3D2CSource(t, "strprint", `func main() { if ("abc" == "abc") { print("yes") } else { print("no") } }`)
	env := append(os.Environ(), "KARKAIN_KCC="+kcc)
	out, code := v130S3D2CRun(t, cli, []string{"run", src, "--engine", "kcc", "--target", a1HostTarget()}, env)
	if code == 0 {
		t.Errorf("string literal print in branch was accepted: %q", out)
	}
	if !strings.Contains(out, "StringLiteral") || !strings.Contains(out, "not an integer expression") {
		t.Errorf("boundary refusal is not named: %q", out)
	}
}

func TestPhaseV130GA_S3D2C_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(raw), "Run v1.3.0 GA S3d-2C equality gate") != 2 {
		t.Error("S3d-2C gate must be a step in both required jobs")
	}
}

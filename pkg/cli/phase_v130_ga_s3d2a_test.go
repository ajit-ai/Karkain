// Package cli — v1.3.0 GA S3d-2A: native ASCII uppercase with the verified
// string-return ABI (RAX = pointer, RDX = length).
//
// All programs are staged at the repository root so stdlib discovery succeeds;
// failing go/gcc/clang/cl shims observe the public native CLI path. The C23
// path is the positive control for the shims.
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

func v130S3D2AShims(t *testing.T, dir, log string) string {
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

func v130S3D2ARun(t *testing.T, exe string, args []string, env []string) (string, int) {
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

func v130S3D2ASource(t *testing.T, name, body string) string {
	t.Helper()
	root := repoRoot(t)
	p := filepath.Join(root, "s3d2a_"+name+".kark")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(p) })
	return p
}

func TestPhaseV130GA_S3D2A_UppercaseCFreeAndParity(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := t.TempDir()
	shimDir := filepath.Join(dir, "shims")
	if err := os.Mkdir(shimDir, 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "tool.log")
	shimPath := v130S3D2AShims(t, shimDir, log)
	nativeEnv := append(os.Environ(), "KARKAIN_KCC="+kcc, "PATH="+shimPath)

	cases := []struct{ name, body, want string }{
		{"literal", "import std.string\nfunc main() { print(str_to_upper(\"hello\")) }\n", "HELLO\n"},
		{"mixed", "import std.string\nfunc main() { print(str_to_upper(\"Hello World\")) }\n", "HELLO WORLD\n"},
		{"digits", "import std.string\nfunc main() { print(str_to_upper(\"abc123xyz!?\")) }\n", "ABC123XYZ!?\n"},
		{"empty", "import std.string\nfunc main() { print(str_to_upper(\"\")) }\n", "\n"},
		{"bind", "import std.string\nfunc main() { let u = str_to_upper(\"hello\"); print(u) }\n", "HELLO\n"},
		{"len", "import std.string\nfunc main() { let u = str_to_upper(\"hello\"); print(len(u)) }\n", "5\n"},
		{"repeat", "import std.string\nfunc main() { print(str_to_upper(\"ab\")); print(str_to_upper(\"cd\")) }\n", "AB\nCD\n"},
	}
	for _, c := range cases {
		src := v130S3D2ASource(t, c.name, c.body)
		_ = os.Remove(log)
		out, code := v130S3D2ARun(t, cli, []string{"run", src, "--engine", "kcc", "--target", "native-x86_64-windows"}, nativeEnv)
		if code != 0 || out != c.want {
			t.Errorf("%s: native exit=%d stdout=%q want=%q", c.name, code, out, c.want)
		}
		if data, err := os.ReadFile(log); err == nil && len(data) > 0 {
			t.Errorf("%s: native path invoked a forbidden tool: %s", c.name, data)
		}
		// Reference-engine parity with the same source.
		refEnv := append(os.Environ(), "KARKAIN_KCC="+kcc)
		ref, rcode := v130S3D2ARun(t, cli, []string{"run", src, "--engine", "go"}, refEnv)
		if rcode != 0 || ref != c.want {
			t.Errorf("%s: reference exit=%d stdout=%q want=%q", c.name, rcode, ref, c.want)
		}
	}

	// Positive control: same shims MUST detect the C23 path.
	src := v130S3D2ASource(t, "control", cases[0].body)
	_ = os.Remove(log)
	_, code := v130S3D2ARun(t, cli, []string{"run", src, "--engine", "kcc", "--target", "c23"}, nativeEnv)
	data, err := os.ReadFile(log)
	if err != nil || len(data) == 0 {
		t.Errorf("positive control did not fire: code=%d err=%v", code, err)
	}
}

func TestPhaseV130GA_S3D2A_NestedConcatRefused(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := v130S3D2ASource(t, "nested", "import std.string\nfunc main() { print(str_to_upper(\"ab\" + \"cd\")) }\n")
	env := append(os.Environ(), "KARKAIN_KCC="+kcc)
	out, code := v130S3D2ARun(t, cli, []string{"run", src, "--engine", "kcc", "--target", "native-x86_64-windows"}, env)
	if code == 0 {
		t.Errorf("nested concat was accepted: %q", out)
	}
	if !strings.Contains(out, "nested concatenation is not lowered") {
		t.Errorf("refusal does not name the boundary: %q", out)
	}
}

func TestPhaseV130GA_S3D2A_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(raw), "Run v1.3.0 GA S3d-2A uppercase gate") != 2 {
		t.Error("S3d-2A gate must be a step in both required jobs")
	}
}

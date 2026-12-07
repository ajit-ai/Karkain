// Package cli — v1.3.0 GA S3b: reusable native extra-source / link-flag model.
//
// The model lives in src/compiler/kark_cli.kark and is consumed by both C23
// link paths in src/compiler/main.kark. This gate proves three things with
// executable evidence: the C-free native build path invokes neither Go nor
// gcc; the model derives platform/TLS/extra-source arguments from the
// GENERATED C; and a missing extra source is a named refusal, not a silent
// fallback. Failing shims are the observation mechanism, with the legacy C23
// path as a non-empty-log positive control.
package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func v130S3BShims(t *testing.T, dir, log string) string {
	t.Helper()
	for _, name := range []string{"go", "gcc"} {
		if runtime.GOOS == "windows" {
			body := fmt.Sprintf("@echo off\r\necho %s %%* >> \"%s\"\r\nexit /b 127\r\n", strings.ToUpper(name), log)
			if err := os.WriteFile(filepath.Join(dir, name+".cmd"), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		} else {
			body := fmt.Sprintf("#!/bin/sh\necho '%s '\"$*\" >> '%s'\nexit 127\n", name, log)
			p := filepath.Join(dir, name)
			if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	parts := []string{dir}
	if runtime.GOOS == "windows" {
		parts = append(parts, `C:\msys64\mingw64\bin`, `C:\Windows\System32`, `C:\Windows`, `C:\Program Files\Git\cmd`)
	} else {
		parts = append(parts, "/usr/local/bin", "/usr/bin", "/bin")
	}
	return strings.Join(parts, string(os.PathListSeparator))
}

func v130S3BRun(t *testing.T, exe string, args []string, env []string) (string, string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Env = env
	var out, errb strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("command timed out: %s %v", exe, args)
	}
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("command failed: %v", err)
		}
	}
	return strings.ReplaceAll(out.String(), "\r\n", "\n"), errb.String(), code
}

func v130S3BSource(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPhaseV130GA_S3B_NativeBuildInvokesNoGoOrGCC(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := t.TempDir()
	src := v130S3BSource(t, dir, "hello.kark", "func main() { print(\"hello\") }\n")
	shimDir := filepath.Join(dir, "shims")
	if err := os.Mkdir(shimDir, 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "tool.log")
	shimPath := v130S3BShims(t, shimDir, log)
	env := append(os.Environ(), "KARKAIN_KCC="+kcc, "PATH="+shimPath)

	// Direct native driver, then the public command: both must be clean.
	out, _, code := v130S3BRun(t, kcc, []string{"kark-build", src, "--target", "native-x86_64-windows", "--output", filepath.Join(dir, "a.exe")}, env)
	if code != 0 || !strings.Contains(out, "[kcc] native image") {
		t.Errorf("direct native build failed: code=%d out=%s", code, out)
	}
	if data, err := os.ReadFile(log); err == nil && len(data) > 0 {
		t.Errorf("direct native build invoked a tool: %s", data)
	}

	os.Remove(log)
	out, _, code = v130S3BRun(t, cli, []string{"build", src, "--target", "native-x86_64-windows", "-o", filepath.Join(dir, "b.exe")}, env)
	if code != 0 {
		t.Errorf("public native build failed: code=%d out=%s", code, out)
	}
	if data, err := os.ReadFile(log); err == nil && len(data) > 0 {
		t.Errorf("public native build invoked a tool: %s", data)
	}

	// Positive control: the same shims MUST catch the legacy C23 path, or the
	// two empty logs above would prove nothing.
	os.Remove(log)
	_, _, code = v130S3BRun(t, kcc, []string{"kark-run", src}, env)
	data, err := os.ReadFile(log)
	if err != nil || len(data) == 0 {
		t.Errorf("shims never fired on the C23 path (code=%d): %v", code, err)
	}
}

func TestPhaseV130GA_S3B_LinkModelFromGeneratedC(t *testing.T) {
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()
	shimDir := filepath.Join(dir, "shims")
	if err := os.Mkdir(shimDir, 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "tool.log")
	env := append(os.Environ(), "PATH="+v130S3BShims(t, shimDir, log))

	// Run from the repository root so the vendored amalgamation is reachable
	// by the bounded walk-up in natSQLiteExtraSource().
	plainBody := "func main() { print(1) }\n"
	tlsBody := "func main() { print(https_request(\"GET\", \"localhost\", 443, \"/\", \"\", 0)) }\n"
	sqlBody := "func main() { print(sqlite_open(\":memory:\")) }\n"
	var cases []struct {
		name, body string
		want       []string
		notWant    []string
	}
	if runtime.GOOS == "windows" {
		cases = []struct {
			name, body string
			want       []string
			notWant    []string
		}{
			{"plain", plainBody, []string{"-lws2_32"}, []string{"-lwinhttp", "sqlite3.c"}},
			{"tls", tlsBody, []string{"-lws2_32", "-lwinhttp"}, []string{"sqlite3.c"}},
			{"sql", sqlBody, []string{"sqlite3.c", "-lws2_32"}, nil},
		}
	} else {
		// POSIX: OpenSSL for TLS, no Winsock, SQLite adds the qualifiers flag.
		cases = []struct {
			name, body string
			want       []string
			notWant    []string
		}{
			{"plain", plainBody, []string{"-ldl", "-lpthread"}, []string{"-lws2_32", "-lwinhttp", "sqlite3.c"}},
			{"tls", tlsBody, []string{"-lssl", "-lcrypto", "-ldl", "-lpthread"}, []string{"-lws2_32", "sqlite3.c"}},
			{"sql", sqlBody, []string{"sqlite3.c", "-Wno-discarded-qualifiers", "-ldl", "-lpthread"}, []string{"-lws2_32"}},
		}
	}
	for _, c := range cases {
		src := v130S3BSource(t, dir, c.name+".kark", c.body)
		os.Remove(log)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		cmd := exec.CommandContext(ctx, kcc, "kark-run", src)
		cmd.Dir = repoRoot(t)
		cmd.Env = env
		_ = cmd.Run()
		cancel()
		data, err := os.ReadFile(log)
		if err != nil || len(data) == 0 {
			t.Errorf("%s: the gcc shim did not fire", c.name)
			continue
		}
		line := string(data)
		for _, w := range c.want {
			if !strings.Contains(line, w) {
				t.Errorf("%s: link line missing %q: %s", c.name, w, line)
			}
		}
		for _, nw := range c.notWant {
			if strings.Contains(line, nw) {
				t.Errorf("%s: link line unexpectedly contains %q: %s", c.name, nw, line)
			}
		}
	}
}

func TestPhaseV130GA_S3B_MissingExtraSourceIsNamed(t *testing.T) {
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()
	src := v130S3BSource(t, dir, "sql.kark", "func main() { print(sqlite_open(\":memory:\")) }\n")
	shimDir := filepath.Join(dir, "shims")
	if err := os.Mkdir(shimDir, 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "tool.log")
	env := append(os.Environ(), "PATH="+v130S3BShims(t, shimDir, log))
	// Run in an isolated CWD with no staged karkain_sqlite3.c and no vendor
	// path within six parent steps. The model must refuse by name.
	cmd := exec.Command(kcc, "kark-run", src)
	cmd.Dir = dir
	cmd.Env = env
	out, _ := cmd.CombinedOutput()
	text := strings.ReplaceAll(string(out), "\r\n", "\n")
	if !strings.Contains(text, "error[K145]: SQLite extra source not found") {
		t.Errorf("missing extra source was not refused by name: %s", text)
	}
	if strings.Contains(text, "[kark-exit] 0") || strings.Contains(text, "hello") {
		t.Errorf("missing extra source reported success: %s", text)
	}
}

func TestPhaseV130GA_S3B_PublicCommandsPreserved(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := t.TempDir()
	src := v130S3BSource(t, dir, "hello.kark", "func main() { print(\"hello\") }\n")
	env := append(os.Environ(), "KARKAIN_KCC="+kcc)

	out, _, code := v130S3BRun(t, cli, []string{"check", src}, env)
	if code != 0 || !strings.Contains(out, "[ok]") {
		t.Errorf("public check regressed: code=%d %s", code, out)
	}
	out, _, code = v130S3BRun(t, cli, []string{"run", src}, env)
	if code != 0 || !strings.Contains(out, "hello") {
		t.Errorf("public run regressed: code=%d %s", code, out)
	}
	img := filepath.Join(dir, "p.exe")
	_, _, code = v130S3BRun(t, cli, []string{"build", src, "--target", "native-x86_64-windows", "-o", img}, env)
	if code != 0 {
		t.Errorf("public build regressed: code=%d", code)
	}
	if _, err := os.Stat(img); err != nil {
		t.Errorf("public build produced no image: %v", err)
	}
}

func TestPhaseV130GA_S3B_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(raw), "Run v1.3.0 GA S3b link-model gate") != 2 {
		t.Error("S3b gate must be a step in both required jobs")
	}
}

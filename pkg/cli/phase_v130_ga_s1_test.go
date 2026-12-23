// Package cli — v1.3.0 GA Slice 1: canonical `kark` public command.
//
// S1 establishes public command IDENTITY and compatibility only. The `kark`
// binary here is built from the same source as `karkain`, which is explicitly a
// temporary adapter; this gate does NOT claim native toolchain ownership.
// It asserts exact behaviour parity, alias/env preservation and a loud refusal
// for an unknown engine (no silent fallback).
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var v130Sandbox = regexp.MustCompile(`karkain-kcc-[a-z]+[0-9]+`)

func v130Norm(s string) string {
	return v130Sandbox.ReplaceAllString(strings.ReplaceAll(s, "\r\n", "\n"), "karkain-kcc-SANDBOX")
}

func v130BuildCommands(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	karkain := filepath.Join(dir, "karkain")
	if isWindows() {
		karkain += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", karkain, "karkain/cmd/karkain")
	cmd.Dir = repoRoot(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build karkain: %v\n%s", err, out)
	}
	data, err := os.ReadFile(karkain)
	if err != nil {
		t.Fatal(err)
	}
	kark := filepath.Join(dir, "kark")
	if isWindows() {
		kark += ".exe"
	}
	if err := os.WriteFile(kark, data, 0o755); err != nil {
		t.Fatal(err)
	}
	return kark, karkain
}

func v130Run(t *testing.T, bin string, env []string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run %s: %v", bin, err)
		}
	}
	return string(out), code
}

func v130HelloSource(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "examples", "01-fundamentals", "01_hello_world.kark")
}

func TestPhaseV130GA_S1_VersionIdentity(t *testing.T) {
	kark, _ := v130BuildCommands(t)
	out, code := v130Run(t, kark, nil, "--version")
	if code != 0 {
		t.Fatalf("kark --version exit %d: %s", code, out)
	}
	// Identity stays at 1.2.0 until final GA approval (owner scope item 11).
	if !strings.Contains(out, "Karkain Compiler v1.2.0") || !strings.Contains(out, "Stable Build") {
		t.Errorf("unexpected kark --version: %s", out)
	}
}

func TestPhaseV130GA_S1_CommandParity(t *testing.T) {
	kark, karkain := v130BuildCommands(t)
	hello := v130HelloSource(t)

	// check: same source path must give byte-identical output on both names.
	a, ca := v130Run(t, kark, nil, "check", hello)
	b, cb := v130Run(t, karkain, nil, "check", hello)
	if ca != 0 || cb != 0 || v130Norm(a) != v130Norm(b) {
		t.Errorf("check parity failed: kark(%d) %q vs karkain(%d) %q", ca, a, cb, b)
	}
	if !strings.Contains(a, "[ok]") {
		t.Errorf("check did not succeed: %q", a)
	}

	// run: exact program stdout.
	a, ca = v130Run(t, kark, nil, "run", hello)
	b, cb = v130Run(t, karkain, nil, "run", hello)
	if ca != 0 || cb != 0 || a != b {
		t.Errorf("run parity failed: kark(%d) %q vs karkain(%d) %q", ca, a, cb, b)
	}
	if !strings.Contains(a, "Hello, Karkain!") {
		t.Errorf("unexpected run stdout: %q", a)
	}

	// build: use separate temp copies so generated artifacts never touch the repo.
	for _, bin := range []string{kark, karkain} {
		dir := t.TempDir()
		src := filepath.Join(dir, "hello.kark")
		data, err := os.ReadFile(hello)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(src, data, 0o644); err != nil {
			t.Fatal(err)
		}
		out, code := v130Run(t, bin, nil, "build", src)
		if code != 0 {
			t.Errorf("%s build exit %d: %s", filepath.Base(bin), code, out)
		}
		if len(strings.TrimSpace(out)) == 0 {
			t.Errorf("%s build produced no output", filepath.Base(bin))
		}
	}

	// test: both names must agree on THIS host. The empty-directory contract
	// is platform-specific (Windows prints "No test files found." and exits 0;
	// Linux exits 1 with no output), so asserting a cross-platform golden here
	// would be wrong — parity of the two public names is the S1 contract.
	empty := t.TempDir()
	a, ca = v130Run(t, kark, nil, "test", empty)
	b, cb = v130Run(t, karkain, nil, "test", empty)
	if ca != cb || v130Norm(a) != v130Norm(b) {
		t.Errorf("test parity failed: kark(%d) %q vs karkain(%d) %q", ca, a, cb, b)
	}
}

func TestPhaseV130GA_S1_AliasesAndEngineEnv(t *testing.T) {
	kark, karkain := v130BuildCommands(t)
	_, kcc := v1244Prepare(t)
	hello := v130HelloSource(t)

	// karkain alias still works.
	out, code := v130Run(t, karkain, nil, "run", hello)
	if code != 0 || !strings.Contains(out, "Hello, Karkain!") {
		t.Errorf("karkain alias failed: exit %d %q", code, out)
	}

	// --engine go and KARKAIN_ENGINE=go still select the Go engine.
	out, code = v130Run(t, kark, nil, "run", hello, "--engine", "go")
	if code != 0 || !strings.Contains(out, "Hello, Karkain!") {
		t.Errorf("kark --engine go failed: exit %d %q", code, out)
	}
	out, code = v130Run(t, kark, []string{"KARKAIN_ENGINE=go"}, "run", hello)
	if code != 0 || !strings.Contains(out, "Hello, Karkain!") {
		t.Errorf("KARKAIN_ENGINE=go failed: exit %d %q", code, out)
	}

	// KARKAIN_KCC still selects a supplied compiler binary path.
	out, code = v130Run(t, kark, []string{"KARKAIN_KCC=" + kcc}, "run", hello, "--engine", "kcc")
	if code != 0 || !strings.Contains(out, "Hello, Karkain!") {
		t.Errorf("KARKAIN_KCC selection failed: exit %d %q", code, out)
	}
}

func TestPhaseV130GA_S1_NoSilentFallback(t *testing.T) {
	kark, _ := v130BuildCommands(t)
	out, code := v130Run(t, kark, nil, "run", v130HelloSource(t), "--engine", "bogus")
	if code == 0 {
		t.Errorf("unknown engine was silently accepted: %s", out)
	}
	if !strings.Contains(out, "unknown engine") {
		t.Errorf("unknown engine was not refused by name: %s", out)
	}
}

// TestPhaseV130GA_S1_CanonicalCommandStrings pins REQ-058: user-facing help,
// usage and advice name the canonical `kark` command, while `karkain` remains
// a byte-identical compatibility alias.
func TestPhaseV130GA_S1_CanonicalCommandStrings(t *testing.T) {
	kark, karkain := v130BuildCommands(t)
	help, code := v130Run(t, kark, nil, "--help")
	if code != 0 {
		t.Fatalf("--help exited %d", code)
	}
	for _, want := range []string{"kark run ", "kark build ", "kark new ", "kark pkg deps "} {
		if !strings.Contains(help, want) {
			t.Errorf("--help missing canonical %q", want)
		}
	}
	if strings.Contains(help, "karkain ") {
		t.Errorf("--help still names legacy alias 'karkain':\n%s", help)
	}
	aliasHelp, code := v130Run(t, karkain, nil, "--help")
	if code != 0 || aliasHelp != help {
		t.Errorf("karkain --help alias diverged from kark --help (exit %d)", code)
	}
	explainUsage, code := v130Run(t, kark, nil, "explain", "--help")
	if (code != 0 && code != 2) || !strings.Contains(explainUsage, "Usage: kark explain <error-code>") ||
		!strings.Contains(explainUsage, "Run 'kark --help'") {
		t.Errorf("explain usage not canonical: exit %d, output %q", code, explainUsage)
	}
}

func TestPhaseV130GA_S1_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.3.0 GA Slice 1 public command gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.3.0 GA Slice 1 public command gate'")
	}
}

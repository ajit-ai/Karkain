// Package cli — v1.3.0 GA S2-D: native `.kark` orchestration for `kark test`.
//
// The test responsibilities live in src/compiler/kark_cli.kark (karkTestDir)
// and runTests in src/compiler/main.kark, both written entirely in Karkain.
// This gate drives the native driver DIRECTLY and checks the Go-parity summary
// and [kark-exit] protocol. The public `kark test` path is verified unchanged.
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

func v130S2DTest(t *testing.T, kcc, path string, extra ...string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	args := append([]string{"kark-test", path}, extra...)
	cmd := exec.CommandContext(ctx, kcc, args...)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("kcc kark-test timed out: %s", path)
	}
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("kcc kark-test: %v (stderr: %s)", err, stderr.String())
		}
	}
	return strings.ReplaceAll(stdout.String(), "\r\n", "\n"), code
}

func v130S2DSource(t *testing.T, dir, body string) string {
	t.Helper()
	p := filepath.Join(dir, "suite_test.kark")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPhaseV130GA_S2D_NativeDriverSelection(t *testing.T) {
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()
	src := v130S2DSource(t, dir, "func test_ok() { assert_eq(2 + 3, 5) }\n")
	out, _ := v130S2DTest(t, kcc, src)
	if !strings.Contains(out, "[kcc] kark-test "+src) {
		t.Errorf("no native provenance line: %s", out)
	}
	// The Go adapter never emits this line, so a silent fallback cannot pass.
	if strings.Contains(out, "Go front end") || strings.Contains(out, "karkain test") {
		t.Errorf("Go adapter text leaked into native output: %s", out)
	}
}

func TestPhaseV130GA_S2D_PassFailAndProtocol(t *testing.T) {
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()
	src := v130S2DSource(t, dir,
		"func test_pass() { assert_eq(2 + 3, 5) }\n"+
			"func test_fail() { assert_eq(1, 2) }\n")

	all, _ := v130S2DTest(t, kcc, src)
	for _, want := range []string{
		"  PASS test_pass", "  FAIL test_fail",
		"2 tests, 1 passed, 1 failed, 0 skipped",
		"1 passed; 1 failed; 0 skipped; 2 total",
		"[kark-exit] 4",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("all-tests output missing %q:\n%s", want, all)
		}
	}

	pass, _ := v130S2DTest(t, kcc, src, "test_pass")
	if !strings.Contains(pass, "  PASS test_pass") || strings.Contains(pass, "FAIL") {
		t.Errorf("filter did not select only the passing test:\n%s", pass)
	}
	if !strings.Contains(pass, "1 passed; 0 failed; 0 skipped; 1 total") || !strings.Contains(pass, "[kark-exit] 0") {
		t.Errorf("pass-only protocol wrong:\n%s", pass)
	}

	fail, _ := v130S2DTest(t, kcc, src, "test_fail")
	if !strings.Contains(fail, "  FAIL test_fail") || !strings.Contains(fail, "[kark-exit] 4") {
		t.Errorf("fail-only protocol wrong:\n%s", fail)
	}
}

func TestPhaseV130GA_S2D_DiscoveryAndEmptyInput(t *testing.T) {
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()
	v130S2DSource(t, dir, "func test_one() { assert_eq(1, 1) }\n")

	// Directory discovery: *_test.kark under the directory is collected.
	out, _ := v130S2DTest(t, kcc, dir)
	if !strings.Contains(out, "=== Running tests in ") || !strings.Contains(out, "  PASS test_one") {
		t.Errorf("directory discovery failed:\n%s", out)
	}

	// Empty directory keeps the historical "No test files found." contract.
	empty := filepath.Join(dir, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	out, _ = v130S2DTest(t, kcc, empty)
	if !strings.Contains(out, "No test files found.") || !strings.Contains(out, "[kark-exit] 0") {
		t.Errorf("empty-directory contract broken:\n%s", out)
	}

	// Missing path is a named refusal, never a silent "no tests" success.
	missing := filepath.Join(dir, "missing.kark")
	out, _ = v130S2DTest(t, kcc, missing)
	if !strings.Contains(out, "error[K145]: kark-test path not found: "+missing) ||
		!strings.Contains(out, "[kark-exit] 3") {
		t.Errorf("missing path not refused by name: %s", out)
	}
	if strings.Contains(out, "passed;") || strings.Contains(out, "No test files found.") {
		t.Errorf("missing path reported a clean run: %s", out)
	}
}

func TestPhaseV130GA_S2D_PublicTestStillWorks(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := t.TempDir()
	src := v130S2DSource(t, dir, "func test_public() { assert_eq(6 * 7, 42) }\n")
	cmd := exec.Command(cli, "test", src)
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("public kark test regressed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "1 passed; 0 failed; 0 skipped; 1 total") {
		t.Errorf("public test summary missing:\n%s", out)
	}
}

func TestPhaseV130GA_S2D_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(raw), "Run v1.3.0 GA S2-D native test gate") != 2 {
		t.Error("S2-D gate must be a step in both required jobs")
	}
}

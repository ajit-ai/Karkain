package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// v1.3.0 GA TASK 2C -- native `kark test` ownership.
//
// KCCTestCommand no longer mirrors test directories, injects module scope,
// preflights staged sources or parses the summary in Go. It invokes
// `kcc kark-test <abs-path> [filter]` and maps the native `[kark-exit] N`
// protocol. A stub kcc plus go/gcc shims prove the Go side does no discovery,
// compilation or execution.

func v130TestExec(t *testing.T, bin, kccBin, shimDir, goLog, gccLog, cwd string, args ...string) (string, string, int) {
	t.Helper()
	os.WriteFile(goLog, nil, 0o644)
	os.WriteFile(gccLog, nil, 0o644)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(),
		"PATH="+shimDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"KARKAIN_ENGINE=kcc", "KARKAIN_KCC="+kccBin)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("%v: %v", args, err)
		}
	}
	g, _ := os.ReadFile(goLog)
	c, _ := os.ReadFile(gccLog)
	return strings.ReplaceAll(out.String()+errOut.String(), "\r\n", "\n"), "GO:" + string(g) + "\nGCC:" + string(c), code
}

func TestPhaseV130_NativeTestOwnershipAndParity(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	shimDir, goLog, gccLog := v130RunShims(t)

	dir := t.TempDir()
	suite := filepath.Join(dir, "suite_test.kark")
	if err := os.WriteFile(suite, []byte(
		"func test_pass() { assert_eq(2 + 3, 5) }\n"+
			"func test_fail() { assert_eq(1, 2) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Ownership proof 1: a stub kcc emitting only a summary plus native status.
	stubKCC := v130RunStubKCC(t, dir, "1 passed; 0 failed; 0 skipped; 1 total\n[kark-exit] 0")
	out, logs, code := v130TestExec(t, cliBin, stubKCC, shimDir, goLog, gccLog, dir, "test", suite)
	if code != 0 || !strings.Contains(out, "1 passed; 0 failed; 0 skipped; 1 total") {
		t.Fatalf("stub-kcc test = exit %d: %s", code, out)
	}
	if strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("stub-kcc test invoked Go/GCC:\n%s", logs)
	}

	// Ownership proof 2: real native test driver discovers and evaluates both
	// tests, reports the Go-parity summary, maps failed>0 to ExitTest(4), and
	// invokes gcc from inside kcc (never from the Go launcher).
	out, logs, code = v130TestExec(t, cliBin, kccBin, shimDir, goLog, gccLog, dir, "test", suite)
	if code != ExitTest || !strings.Contains(out, "1 passed; 1 failed; 0 skipped; 2 total") {
		t.Fatalf("native test = exit %d:\n%s\n%s", code, out, logs)
	}
	if !strings.Contains(out, "[kcc] kark-test ") {
		t.Errorf("no native provenance in test output:\n%s", out)
	}
	if strings.Contains(logs, "GO:\ngo ") || strings.Contains(logs, "karkain-kcc-test") {
		t.Errorf("Go launcher compiled or staged tests:\n%s", logs)
	}
	if !strings.Contains(logs, "GCC:gcc ") {
		t.Errorf("native test driver did not invoke gcc:\n%s", logs)
	}

	// Filter selection maps a clean result to ExitSuccess.
	out, logs, code = v130TestExec(t, cliBin, kccBin, shimDir, goLog, gccLog, dir, "test", suite, "--filter", "test_pass")
	if code != 0 || !strings.Contains(out, "1 passed; 0 failed; 0 skipped; 1 total") {
		t.Errorf("filtered native test = exit %d:\n%s\n%s", code, out, logs)
	}

	// Project module scope is injected natively (no Go kccMirrorTestDir).
	proj := t.TempDir()
	if err := os.WriteFile(filepath.Join(proj, "karkain.toml"),
		[]byte("[package]\nname = \"proj-tests\"\nversion = \"0.1.0\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, "helper.kark"),
		[]byte("func twice(x int) int {\n    return x + x\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ptest := filepath.Join(proj, "helper_test.kark")
	if err := os.WriteFile(ptest,
		[]byte("func test_twice() { assert_eq(twice(21), 42) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, logs, code = v130TestExec(t, cliBin, kccBin, shimDir, goLog, gccLog, proj, "test", proj)
	if code != 0 || !strings.Contains(out, "1 passed; 0 failed; 0 skipped; 1 total") {
		t.Errorf("project-scope native test = exit %d:\n%s\n%s", code, out, logs)
	}
	if strings.Contains(logs, "GO:\ngo ") {
		t.Errorf("project-scope test invoked Go:\n%s", logs)
	}

	// Negative: missing path is refused with a compile-style exit.
	_, _, code = v130TestExec(t, cliBin, kccBin, shimDir, goLog, gccLog, dir, "test", filepath.Join(dir, "nope.kark"))
	if code == 0 {
		t.Error("native test accepted a missing path")
	}
}

func TestPhaseV130_NativeTestGateIsWiredInCI(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "TestPhaseV130_NativeTest") {
		t.Error("TASK 2C native test ownership gate is not wired in ci.yml")
	}
}

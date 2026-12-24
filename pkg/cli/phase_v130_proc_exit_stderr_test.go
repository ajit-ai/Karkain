package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Corrective change against the PR #226 / #227 v1.3.0 GA baseline.
//
// CI failure (PR #226 run 51599366208, Test job 159484115700, step
// "Run v1.3.0 portable process stdlib gates", TestPhaseV130_ProcExitExits-
// ProcessBothEngines): on Linux, gcc emitted -Wformat-truncation warnings
// while compiling std.process's proc_exit fixture. TASK 2A moved C23
// compilation into `kcc kark-run`, so those warnings arrived on kcc's stderr.
// KCCRunCommand folded progErr into Message on status != 0, and the CLI prints
// Message to stdout -- so the program's stdout became gcc's warning text and
// lost the child's "exit status 7", failing the gate.
//
// This gate reproduces that exact class deterministically on any host with a
// gcc shim that writes a diagnostic to stderr, and pins both properties:
//   - the program's failure status is reported as "exit status 7";
//   - compiler stderr never appears in the program's stdout.

// Exact gcc -Wformat-truncation block from PR #226 CI run 51599366208
// (Test job 159484115700, TestPhaseV130_ProcExitExitsProcessBothEngines).
const v130ProcExitWarningText = `karkain_temp.c: In function 'karkain_os_process_list':
karkain_temp.c:547:45: warning: '%s' directive output may be truncated writing up to 255 bytes into a region of size 122 [-Wformat-truncation=]
  547 |         snprintf(path, sizeof(path), "/proc/%s/comm", p);
      |                                             ^~
karkain_temp.c:547:9: note: 'snprintf' output between 12 and 267 bytes into a destination of size 128
  547 |         snprintf(path, sizeof(path), "/proc/%s/comm", p);
      |                  ^~~~~~~~~~~~~~~~~~~~~~~
`

func v130StderrShims(t *testing.T) (string, string, string) {
	t.Helper()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go not on PATH")
	}
	gccBin, err := exec.LookPath("gcc")
	if err != nil {
		t.Skip("gcc not on PATH")
	}
	dir := t.TempDir()
	goLog := filepath.Join(dir, "go.log")
	gccLog := filepath.Join(dir, "gcc.log")
	warnFile := filepath.Join(dir, "gcc-warning.txt")
	if err := os.WriteFile(warnFile, []byte(v130ProcExitWarningText), 0o644); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		for _, tool := range []struct{ name, real, log string }{
			{"go", goBin, goLog}, {"gcc", gccBin, gccLog},
		} {
			body := "@echo off\r\n" +
				"echo " + tool.name + " %* >> \"" + tool.log + "\"\r\n"
			if tool.name == "gcc" {
				body += "type \"" + warnFile + "\" 1>&2\r\n"
			}
			body += "\"" + tool.real + "\" %*\r\n"
			if err := os.WriteFile(filepath.Join(dir, tool.name+".cmd"), []byte(body), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	} else {
		for _, tool := range []struct{ name, real, log string }{
			{"go", goBin, goLog}, {"gcc", gccBin, gccLog},
		} {
			body := "#!/bin/sh\n" +
				"echo \"" + tool.name + " $*\" >> '" + tool.log + "'\n"
			if tool.name == "gcc" {
				body += "cat '" + warnFile + "' >&2\n"
			}
			body += "exec '" + tool.real + "' \"$@\"\n"
			if err := os.WriteFile(filepath.Join(dir, tool.name), []byte(body), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir, goLog, gccLog
}

func TestPhaseV130C_ProcExitStdoutCleanUnderCompilerWarnings(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	shimDir, _, gccLog := v130StderrShims(t)

	dir := t.TempDir()
	src := filepath.Join(dir, "proc_exit.kark")
	if err := os.WriteFile(src, []byte("import std.process\n\nfunc main() {\n    proc_exit(7)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(gccLog, nil, 0o644)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, cliBin, "run", src, "--engine", "kcc")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"PATH="+shimDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"KARKAIN_ENGINE=kcc", "KARKAIN_KCC="+kccBin, "KARKAIN_KCC_CACHE=0",
		"KARKAIN_STDLIB="+filepath.Join(repoRoot(t), "stdlib"))
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run failed to start: %v", err)
		}
	}
	stdout := strings.ReplaceAll(out.String(), "\r\n", "\n")
	if code == 0 {
		t.Fatalf("proc_exit(7) exited 0; stdout=%q stderr=%q", stdout, errOut.String())
	}
	if !strings.Contains(stdout, "exit status 7") {
		t.Errorf("stdout does not report the child's exit status 7:\nstdout=%q\nstderr=%q", stdout, errOut.String())
	}
	if strings.Contains(stdout, "karkain_temp.c:") || strings.Contains(stdout, "warning:") {
		t.Errorf("compiler stderr leaked into program stdout:\n%s", stdout)
	}

	// Positive control: the gcc shim must actually have fired.
	logged, _ := os.ReadFile(gccLog)
	if !strings.Contains(string(logged), "gcc ") {
		t.Errorf("gcc shim positive control did not fire (log %q)", string(logged))
	}
}

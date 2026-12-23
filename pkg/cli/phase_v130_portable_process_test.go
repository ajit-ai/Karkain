package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// v1.3.0 GA Condition 8 -- portable std.process (proc_exit / proc_which).
//
// proc_exit used `system("exit N")`, which spawned a subshell and did NOT
// terminate the calling process; it now calls osctl_exit (real CRT exit).
// proc_which used `system("which ...")`, which fails on Windows; it now uses
// osctl_which (portable PATH scan). proc_run / proc_run_bg remain intentional
// shell-dispatch helpers by design.

const v130ProcessSource = `import std.process

func main() {
    print(proc_pid() > 0)
    print(proc_kill_pid(-1) == -1)
    print(proc_wait_pid(-1) == -1)
    print(proc_ignore_signal(2) == 0)
    print(proc_default_signal(2) == 0)
    print(proc_raise_signal(9) == -1)
    print(proc_which("") == "")
    print(len(proc_which("definitely-not-a-real-cmd-v130")) == 0)
    print(len(proc_which("go")) > 0)
    print("ok")
}
`

const v130ProcExitSource = `import std.process

func main() {
    proc_exit(7)
}
`

func v130ProcessRun(t *testing.T, bin, src, engine, name string) (string, int) {
	t.Helper()
	dir := filepath.Join(repoRoot(t), ".karkain-dev", "v130-"+name+"-"+engine)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	file := filepath.Join(dir, "main.kark")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	cmd := exec.Command(bin, "run", file, "--engine", engine)
	cmd.Dir = dir
	var out, errOut strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("--engine %s: %v\nstdout: %s\nstderr: %s", engine, err, out.String(), errOut.String())
		}
	}
	return strings.ReplaceAll(out.String(), "\r\n", "\n"), code
}

func TestPhaseV130_PortableProcessBothEngines(t *testing.T) {
	bin := buildKarkain(t)
	want := []string{"1", "1", "1", "1", "1", "1", "1", "1", "1", "ok"}
	for _, engine := range []string{"go", "kcc"} {
		out, code := v130ProcessRun(t, bin, v130ProcessSource, engine, "process_portable")
		if code != 0 {
			t.Fatalf("%s exited %d:\n%s", engine, code, out)
		}
		lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
		if len(lines) != len(want) {
			t.Fatalf("%s: got %d lines, want %d:\n%s", engine, len(lines), len(want), out)
		}
		for i, w := range want {
			if lines[i] != w {
				t.Errorf("%s: line %d = %q, want %q (full output:\n%s)", engine, i, lines[i], w, out)
			}
		}
	}
}

func TestPhaseV130_ProcExitExitsProcessBothEngines(t *testing.T) {
	bin := buildKarkain(t)
	for _, engine := range []string{"go", "kcc"} {
		out, code := v130ProcessRun(t, bin, v130ProcExitSource, engine, "proc_exit")
		// The CLI maps any failing child to ExitFailure(1) and reports the
		// child's own status in Message; "exit status 7" proves proc_exit
		// terminated the process (the old system("exit 7") spawned a
		// subshell and the program exited 0).
		if code == 0 || !strings.Contains(out, "exit status 7") {
			t.Errorf("%s: proc_exit(7) gave CLI exit %d and output %q, want non-zero and 'exit status 7'", engine, code, strings.TrimSpace(out))
		}
	}
}

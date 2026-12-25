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

// v1.3.0 GA TASK 2A -- native `kark run` ownership.
//
// KCCRunCommand no longer invokes Go parsing, Go semantic preflight, Go
// staging/bridge, Go C23 generation, Go gcc linking or Go child execution. It
// invokes `kcc kark-run <abs-file>` and maps the native `[kark-exit] N` status
// line. Two independent observations establish ownership:
//
//  1. A stub kcc that prints ONLY `[kark-exit] 0` plus a marker makes
//     `kark run` print exactly that marker with an EMPTY gcc log. A Go-side
//     compile/link path would have produced different output and fired gcc.
//  2. On a real program under go/gcc logging+forwarding shims, the go log is
//     empty and gcc sees the kcc driver's `karkain_temp.c` link, never the Go
//     launcher's `.c23` sandbox link. A --engine go positive control fires
//     gcc so the shim cannot be silently broken.

func v130RunShims(t *testing.T) (string, string, string) {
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
	if runtime.GOOS == "windows" {
		for _, tool := range []struct{ name, real, log string }{
			{"go", goBin, goLog}, {"gcc", gccBin, gccLog},
		} {
			script := "@echo off\r\n" +
				"echo " + tool.name + " %* >> \"" + tool.log + "\"\r\n" +
				"\"" + tool.real + "\" %*\r\n"
			if err := os.WriteFile(filepath.Join(dir, tool.name+".cmd"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	} else {
		for _, tool := range []struct{ name, real, log string }{
			{"go", goBin, goLog}, {"gcc", gccBin, gccLog},
		} {
			script := "#!/bin/sh\n" +
				"echo \"" + tool.name + " $*\" >> '" + tool.log + "'\n" +
				"exec '" + tool.real + "' \"$@\"\n"
			if err := os.WriteFile(filepath.Join(dir, tool.name), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir, goLog, gccLog
}

func v130RunExec(t *testing.T, bin, kccBin, shimDir, goLog, gccLog, cwd string, args ...string) (string, string, int) {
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
	return strings.ReplaceAll(out.String(), "\r\n", "\n"), "GO:" + string(g) + "\nGCC:" + string(c), code
}

func v130RunStubKCC(t *testing.T, dir, text string) string {
	t.Helper()
	name := "kcc-stub"
	if runtime.GOOS == "windows" {
		name += ".cmd"
		p := filepath.Join(dir, name)
		body := "@echo off\r\n"
		for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
			body += "echo " + line + "\r\n"
		}
		if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := filepath.Join(dir, name)
	body := "#!/bin/sh\nprintf '%s\\n' '" + text + "'\n"
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPhaseV130_NativeRunOwnershipAndParity(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	shimDir, goLog, gccLog := v130RunShims(t)

	dir := t.TempDir()
	main := filepath.Join(dir, "main.kark")
	if err := os.WriteFile(main, []byte("func main() {\n    print(42)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Ownership proof 1: a stub kcc that emits ONLY the native protocol line.
	// If the Go CLI parsed, compiled or linked anything itself, gcc would fire
	// and the program output would not be exactly the stub's marker.
	stubKCC := v130RunStubKCC(t, dir, "NATIVE-RUN-STUB\n[kark-exit] 0")
	out, logs, code := v130RunExec(t, cliBin, stubKCC, shimDir, goLog, gccLog, dir, "run", main)
	if code != 0 || out != "NATIVE-RUN-STUB\n" {
		t.Fatalf("stub-kcc run = exit %d, stdout %q (logs %s)", code, out, logs)
	}
	if strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("stub-kcc run invoked Go/GCC:\n%s", logs)
	}

	// Ownership proof 2: a C-free native program runs with an EMPTY gcc and go
	// log (the default native support probe selects kcc's own machine-code
	// backend, not the Go launcher's C23 path).
	mainOut, logs, code := v130RunExec(t, cliBin, kccBin, shimDir, goLog, gccLog, dir, "run", main)
	if code != 0 || strings.TrimSpace(mainOut) != "42" {
		t.Fatalf("native run = exit %d, stdout %q (logs %s)", code, mainOut, logs)
	}
	if strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("C-free native run invoked Go/GCC:\n%s", logs)
	}

	// Ownership proof 3: a program the native machine-code driver refuses
	// takes the C23 path through `kcc kark-run`. The go log stays empty and
	// gcc sees only kcc's karkain_temp.c link, never the Go launcher's .c23
	// sandbox artifact.
	flt := filepath.Join(dir, "flt.kark")
	if err := os.WriteFile(flt, []byte("func main() {\n    print(1.5)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, logs, code = v130RunExec(t, cliBin, kccBin, shimDir, goLog, gccLog, dir, "run", flt)
	if code != 0 || strings.TrimSpace(out) != "1.5" {
		t.Fatalf("C23 native-run = exit %d, stdout %q (logs %s)", code, out, logs)
	}
	if !strings.HasPrefix(logs, "GO:\nGCC:") || strings.TrimSpace(strings.TrimPrefix(logs, "GO:\nGCC:")) == "" {
		t.Errorf("C23 native-run did not invoke gcc from kcc:\n%s", logs)
	}
	if strings.Contains(logs, ".c23") {
		t.Errorf("Go launcher C23 link appeared in native run:\n%s", logs)
	}
	if strings.Contains(logs, "GO:\ngo ") {
		t.Errorf("native run invoked Go at runtime:\n%s", logs)
	}

	// Exact stdout parity against the Go reference engine.
	goCmd := exec.Command(cliBin, "run", main, "--engine", "go")
	var goOut bytes.Buffer
	goCmd.Stdout = &goOut
	if err := goCmd.Run(); err != nil {
		t.Fatalf("Go reference run failed: %v", err)
	}
	if strings.TrimSpace(goOut.String()) != strings.TrimSpace(mainOut) {
		t.Errorf("Go/kcc stdout diverged: Go %q vs native %q", goOut.String(), mainOut)
	}

	// Negative: a missing identifier must not produce an executable.
	bad := filepath.Join(dir, "bad.kark")
	if err := os.WriteFile(bad, []byte("func main() {\n    print(nope)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, logs, code = v130RunExec(t, cliBin, kccBin, shimDir, goLog, gccLog, dir, "run", bad)
	if code == 0 {
		t.Errorf("native run accepted undefined identifier:\n%s\n%s", out, logs)
	}

	// Positive control: the Go engine path MUST fire gcc through the shim.
	out, logs, code = v130RunExec(t, cliBin, kccBin, shimDir, goLog, gccLog, dir, "run", main, "--engine", "go")
	if code != 0 || !strings.Contains(logs, "GCC:gcc ") {
		t.Errorf("shim positive control failed (exit %d):\n%s\n%s", code, out, logs)
	}
}

func TestPhaseV130_NativeRunGateIsWiredInCI(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "TestPhaseV130_NativeRun") {
		t.Error("TASK 2A native run ownership gate is not wired in ci.yml")
	}
}

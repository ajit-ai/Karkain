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

	"karkain/pkg/native"
)

// v1.3.0 GA TASK 2B1 -- native `kark build` ownership.
//
// KCCBuildCommand no longer invokes Go parsing, Go semantic preflight, Go
// staging/bridge, C23 generation, gcc linking or artifact writing. It invokes
// `kcc kark-public-build <abs-file>` and maps the native `[kark-exit] N`
// protocol. A stub kcc plus PATH shims prove the Go side compiles nothing.

func v130BuildExec(t *testing.T, bin, kccBin, shimDir, goLog, gccLog, cwd string, args ...string) (string, string, int) {
	t.Helper()
	os.WriteFile(goLog, nil, 0o644)
	os.WriteFile(gccLog, nil, 0o644)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(),
		"PATH="+shimDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"KARKAIN_ENGINE=kcc", "KARKAIN_KCC="+kccBin, "KARKAIN_KCC_CACHE=0")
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

func TestPhaseV130_NativeBuildOwnershipAndParity(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	shimDir, goLog, gccLog := v130RunShims(t)

	dir := t.TempDir()
	src := filepath.Join(dir, "app.kark")
	if err := os.WriteFile(src, []byte("func main() {\n    print(42)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Ownership proof 1: stub kcc emitting only a native verdict. The Go CLI
	// must accept it without compiling, linking or invoking go/gcc.
	stubKCC := v130RunStubKCC(t, dir, "[ok] STUB-OUT\n[kark-exit] 0")
	out, logs, code := v130BuildExec(t, cliBin, stubKCC, shimDir, goLog, gccLog, dir,
		"build", src, "--target", "c23", "-o", filepath.Join(dir, "stub.exe"))
	if code != 0 || !strings.Contains(out, "STUB-OUT") {
		t.Fatalf("stub-kcc build = exit %d: %s", code, out)
	}
	if strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("stub-kcc build invoked Go/GCC:\n%s", logs)
	}

	// Ownership proof 2: real C23 build links through kcc's own driver.
	c23Out := filepath.Join(dir, "c23-app.exe")
	out, logs, code = v130BuildExec(t, cliBin, kccBin, shimDir, goLog, gccLog, dir,
		"build", src, "--target", "c23", "-o", c23Out)
	if code != 0 {
		t.Fatalf("C23 build = exit %d:\n%s\n%s", code, out, logs)
	}
	if strings.Contains(logs, "GO:\ngo ") || strings.Contains(logs, ".c23") {
		t.Errorf("Go launcher compiled/linked C23 instead of kcc:\n%s", logs)
	}
	if !strings.Contains(logs, "karkain_temp.c") {
		t.Errorf("kcc C23 link was not observed:\n%s", logs)
	}
	data, err := os.ReadFile(c23Out)
	if err != nil {
		t.Fatalf("missing C23 executable: %v", err)
	}
	_ = data
	if runtime.GOOS == "windows" {
		// gcc emits a conventional multi-section PE; native.ParsePE validates
		// kcc's own 3-section container, so execution is the oracle here.
		run, rerr := exec.Command(c23Out).CombinedOutput()
		if rerr != nil || !strings.Contains(string(run), "42") {
			t.Errorf("built C23 exe did not run: %v %q", rerr, run)
		}
	}

	// Ownership proof 3: implicit native target build uses kcc's C-free backend
	// with empty go/gcc shim logs and a validated PE image.
	natOut := filepath.Join(dir, "native-app.exe")
	out, logs, code = v130BuildExec(t, cliBin, kccBin, shimDir, goLog, gccLog, dir,
		"build", src, "-o", natOut)
	if code != 0 {
		t.Fatalf("native build = exit %d:\n%s\n%s", code, out, logs)
	}
	if strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("C-free native build invoked Go/GCC:\n%s", logs)
	}
	ndata, err := os.ReadFile(natOut)
	if err != nil {
		t.Fatalf("missing native image: %v", err)
	}
	if runtime.GOOS == "windows" {
		if _, _, perr := native.ParsePE(ndata); perr != nil {
			t.Errorf("oracle rejected native PE: %v", perr)
		}
		run, rerr := exec.Command(natOut).CombinedOutput()
		if rerr != nil || !strings.Contains(string(run), "42") {
			t.Errorf("built native PE did not run: %v %q", rerr, run)
		}
	}

	// --compile-only produces the .c23 artifact with no gcc invocation.
	_, logs, code = v130BuildExec(t, cliBin, kccBin, shimDir, goLog, gccLog, dir,
		"build", src, "--target", "c23", "--compile-only")
	if code != 0 || strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("compile-only = exit %d, logs %s", code, logs)
	}
	if _, serr := os.Stat(filepath.Join(dir, "app.c23")); serr != nil {
		t.Errorf("missing .c23 artifact: %v", serr)
	}

	// Negative: undefined identifier is refused with exit 3.
	bad := filepath.Join(dir, "bad.kark")
	if err := os.WriteFile(bad, []byte("func main() { print(nope) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, code = v130BuildExec(t, cliBin, kccBin, shimDir, goLog, gccLog, dir,
		"build", bad, "--target", "c23", "-o", filepath.Join(dir, "bad.exe"))
	if code != 3 {
		t.Errorf("undefined identifier build exit = %d, want 3", code)
	}

	// Positive control: the Go engine path fires gcc through the shim.
	_, logs, code = v130BuildExec(t, cliBin, kccBin, shimDir, goLog, gccLog, dir,
		"build", src, "--engine", "go", "--target", v1235cHostTriple(), "-o", filepath.Join(dir, "go-app.exe"))
	if code != 0 || !strings.Contains(logs, "GCC:gcc ") {
		t.Errorf("shim positive control failed (exit %d):\n%s", code, logs)
	}
}

func TestPhaseV130_NativeBuildGateIsWiredInCI(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "TestPhaseV130_NativeBuild") {
		t.Error("TASK 2B1 native build ownership gate is not wired in ci.yml")
	}
}

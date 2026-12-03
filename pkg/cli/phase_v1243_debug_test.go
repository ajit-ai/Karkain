package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPhaseV1243DebugLink(t *testing.T) {
	_, kcc := a1Prepare(t)

	// Build a simple program directly (normal path) to a persistent exe.
	directDir := t.TempDir()
	srcD := v1243Write(t, directDir, "main", "func main() {\n print(42)\n}\n")
	exeD := v1243ExeName(directDir, "app")
	stdoutD, codeD := v1243Run(t, kcc, "build", srcD, "--target", v1243HostTarget(), "--output", exeD)
	t.Logf("direct build: code=%d out=%q", codeD, stdoutD)
	if codeD != 0 {
		t.Fatalf("direct build failed")
	}

	// Build same source to .kobj, then link.
	dir := t.TempDir()
	src := v1243Write(t, dir, "main", "func main() {\n print(42)\n}\n")
	kobj := filepath.Join(dir, "main.kobj")
	v1243BuildKOBJ(t, kcc, src, kobj)

	exe := v1243ExeName(dir, "app")
	stdout := v1243Link(t, kcc, exe, kobj)
	t.Logf("link stdout: %q", stdout)

	if runtime.GOOS == "windows" {
		db, _ := os.ReadFile(exeD)
		t.Logf("direct exe size: %d", len(db))
		lb, _ := os.ReadFile(exe)
		t.Logf("linked exe size: %d", len(lb))
		// Compare first 512 bytes (headers)
		n := len(db)
		if len(lb) > n {
			n = len(lb)
		}
		same := true
		for i := 0; i < n; i++ {
			if db[i] != lb[i] {
				t.Logf("first diff at %d: direct=%x linked=%x", i, db[i], lb[i])
				same = false
				break
			}
		 }
		t.Logf("headers identical: %v", same)
	}

	out, code := v1243Run(t, exe)
	t.Logf("linked run: out=%q code=%d", out, code)

	cmd := exec.Command(exe)
	var out2, errB2 bytes.Buffer
	cmd.Stdout = &out2
	cmd.Stderr = &errB2
	err := cmd.Run()
	t.Logf("manual run err: %v, out=%q err=%q", err, out2.String(), errB2.String())
	if ee, ok := err.(*exec.ExitError); ok {
		t.Logf("it's an ExitError, code=%d", ee.ExitCode())
	} else {
		t.Logf("NOT an ExitError: %T", err)
	}

	// Also run the direct exe for comparison
	cmd2 := exec.Command(exeD)
	var out3, errB3 bytes.Buffer
	cmd2.Stdout = &out3
	cmd2.Stderr = &errB3
	err2 := cmd2.Run()
	t.Logf("direct run err: %v, out=%q", err2, out3.String())
	if ee, ok := err2.(*exec.ExitError); ok {
		t.Logf("direct it's an ExitError, code=%d", ee.ExitCode())
	}
}

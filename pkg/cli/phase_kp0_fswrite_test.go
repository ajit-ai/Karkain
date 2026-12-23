package cli

// KP-0 - native filesystem write (Group C).
//
// Before this slice the native driver lowered exactly one filesystem builtin,
// `os_file_write`, and only on POSIX: the Windows PE bootstrap published no
// file-open import. This gate covers the first KP-0 vertical slice:
//
//   - `writeFile(path, data)` is lowered on ALL THREE native targets and
//     reports a real 1/0 status; on Windows it goes through
//     CreateFileA -> WriteFile -> CloseHandle, on POSIX through
//     openat -> write -> close.
//   - `os_file_write` gains its Windows lowering (its historical contract,
//     always 0, is unchanged).
//
// Layers:
//  1. EXECUTED host-native goldens: the program runs, and the FILE IT WROTE is
//     read back and compared byte for byte. A gate that only checked stdout
//     would pass on a program that wrote nothing.
//  2. A DIFFERENTIAL against the C23 backend for the same source.
//  3. FAILURE paths: a missing parent directory must report 0 and create
//     nothing -- never a crash and never a silent success.
//  4. EVERY NATIVE TARGET: each container is built and validated by the
//     oracle's own parser; only the host's executes.
//  5. Determinism and non-vacuity.
//  6. Process-level independence (PATH shims, legacy positive control).
//  7. CI wiring.

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"karkain/pkg/native"
)

// kp0RunImage writes a host-native image to disk and executes it, returning
// stdout and stderr SEPARATELY (a failure assertion is about stdout carrying no
// value, which merging the streams would destroy).
func kp0RunImage(t *testing.T, img []byte, name string) (stdout, stderr []byte, code int) {
	t.Helper()
	switch runtime.GOOS {
	case "windows":
		if _, _, err := native.ParsePE(img); err != nil {
			t.Fatalf("%s: not a structurally valid PE: %v", name, err)
		}
	case "darwin":
		if _, _, err := native.ParseMachO(img); err != nil {
			t.Fatalf("%s: not a structurally valid Mach-O: %v", name, err)
		}
	default:
		if _, _, err := native.Parse(img); err != nil {
			t.Fatalf("%s: not a structurally valid ELF: %v", name, err)
		}
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	path := filepath.Join(t.TempDir(), "prog"+ext)
	if err := os.WriteFile(path, img, 0o755); err != nil {
		t.Fatalf("%s: writing the image: %v", name, err)
	}
	cmd := exec.Command(path)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	if err := cmd.Start(); err != nil {
		t.Fatalf("%s: starting the image: %v", name, err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else if err != nil {
			t.Fatalf("%s: running the image: %v", name, err)
		}
		return outBuf.Bytes(), errBuf.Bytes(), code
	case <-time.After(20 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatalf("%s did not terminate within 20s", name)
	}
	return nil, nil, 0
}

// kp0WriteSrc builds a program that writes `data` to `path` and prints the
// status. The path is absolute with forward slashes so both backends write
// into the test's own directory regardless of their working directory.
func kp0WriteSrc(path, data, call string) string {
	return fmt.Sprintf("func main() {\n    let p = %q\n    let d = %q\n    print(%s(p, d))\n}\n", path, data, call)
}

// kp0ReadFile reads a file the program was supposed to write.
func kp0ReadFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the program did not write %s: %v", path, err)
	}
	return b
}

// TestPhaseKP0_FileWriteExecutesAndTheFileIsExact is layer 1.
func TestPhaseKP0_FileWriteExecutesAndTheFileIsExact(t *testing.T) {
	karkain := phase130Karkain(t)
	cases := []struct {
		name string
		call string
		data string
	}{
		{"writeFile_text", "writeFile", "hello kp0"},
		{"writeFile_empty", "writeFile", ""},
		{"writeFile_overwrite_source", "writeFile", "second content"},
		// The kcc-only builtin, on the same path. Its contract is always 0.
		{"os_file_write_text", "os_file_write", "os write"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.ToSlash(filepath.Join(dir, "out.txt"))
			src := kp0WriteSrc(path, c.data, c.call)
			res := nativeBuildWithEngine(t, karkain, src, natRegHostTarget(), "kcc", c.name+".img")
			if res.ExitCode != 0 || !res.WroteImage {
				t.Fatalf("kcc produced no image (exit %d):\n%s", res.ExitCode, res.Output)
			}
			if !kccProducedImage(res.Output) {
				t.Errorf("the image has no kcc provenance:\n%s", res.Output)
			}
			out, _, code := kp0RunImage(t, res.Image, c.name)
			if code != 0 {
				t.Fatalf("program exited %d; stdout %q", code, out)
			}
			wantStatus := "0\n"
			if c.call == "writeFile" {
				wantStatus = "1\n"
			}
			if string(out) != wantStatus {
				t.Errorf("status = %q, want %q", out, wantStatus)
			}
			if got := string(kp0ReadFile(t, filepath.Join(dir, "out.txt"))); got != c.data {
				t.Errorf("file content = %q, want %q", got, c.data)
			}
		})
	}
}

// TestPhaseKP0_FileWriteMatchesTheCBackend is layer 2.
func TestPhaseKP0_FileWriteMatchesTheCBackend(t *testing.T) {
	karkain := phase130Karkain(t)
	for _, data := range []string{"differential", "a longer string with spaces"} {
		data := data
		t.Run(strings.ReplaceAll(data, " ", "_"), func(t *testing.T) {
			dir := t.TempDir()
			natPath := filepath.ToSlash(filepath.Join(dir, "native.txt"))
			goPath := filepath.ToSlash(filepath.Join(dir, "go.txt"))

			natRes := nativeBuildWithEngine(t, karkain, kp0WriteSrc(natPath, data, "writeFile"), natRegHostTarget(), "kcc", "diff.img")
			if natRes.ExitCode != 0 || !natRes.WroteImage {
				t.Fatalf("kcc produced no image (exit %d):\n%s", natRes.ExitCode, natRes.Output)
			}
			natOut, _, natCode := kp0RunImage(t, natRes.Image, "diff")

			goOut, goCode := natIRunCBackend(t, karkain, kp0WriteSrc(goPath, data, "writeFile"))
			goOut = natINormalizeCRLF(goOut)

			if !nat9cBytesEq(natOut, goOut) || natCode != goCode {
				t.Errorf("native %q (exit %d) vs C backend %q (exit %d)",
					natOut, natCode, goOut, goCode)
			}
			natFile := string(kp0ReadFile(t, filepath.Join(dir, "native.txt")))
			goFile := string(kp0ReadFile(t, filepath.Join(dir, "go.txt")))
			if natFile != goFile {
				t.Errorf("file content differs: native %q, C backend %q", natFile, goFile)
			}
		})
	}
}

// TestPhaseKP0_FileWriteFailureIsReported is layer 3.
func TestPhaseKP0_FileWriteFailureIsReported(t *testing.T) {
	karkain := phase130Karkain(t)
	dir := t.TempDir()
	// The parent directory does not exist, so the open must fail.
	badPath := filepath.ToSlash(filepath.Join(dir, "missing-dir", "out.txt"))
	for _, call := range []string{"writeFile"} {
		res := nativeBuildWithEngine(t, karkain, kp0WriteSrc(badPath, "x", call), natRegHostTarget(), "kcc", "fail.img")
		if res.ExitCode != 0 || !res.WroteImage {
			t.Fatalf("%s: kcc produced no image (exit %d):\n%s", call, res.ExitCode, res.Output)
		}
		out, _, code := kp0RunImage(t, res.Image, "fail_"+call)
		if code != 0 {
			t.Errorf("%s on a missing directory exited %d; it must report, not crash", call, code)
		}
		if string(out) != "0\n" {
			t.Errorf("%s on a missing directory printed %q, want \"0\\n\"", call, out)
		}
		if _, err := os.Stat(badPath); err == nil {
			t.Errorf("%s created a file under a directory that does not exist", call)
		}
	}
}

// TestPhaseKP0_EveryNativeTargetEmitsAValidImage is layer 4.
func TestPhaseKP0_EveryNativeTargetEmitsAValidImage(t *testing.T) {
	karkain := phase130Karkain(t)
	dir := t.TempDir()
	src := kp0WriteSrc(filepath.ToSlash(filepath.Join(dir, "t.txt")), "targets", "writeFile")
	targets := []struct {
		name   string
		target string
	}{
		{"windows", NativeWindowsTarget},
		{"linux", NativeLinuxTarget},
		{"macos", NativeMacOSTarget},
	}
	for _, tc := range targets {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			res := nativeBuildWithEngine(t, karkain, src, tc.target, "kcc", "prog.img")
			if res.ExitCode != 0 || !res.WroteImage {
				t.Fatalf("kcc produced no %s image (exit %d):\n%s", tc.name, res.ExitCode, res.Output)
			}
			switch tc.name {
			case "windows":
				if _, _, err := native.ParsePE(res.Image); err != nil {
					t.Fatalf("not a valid PE: %v", err)
				}
			case "linux":
				if _, _, err := native.Parse(res.Image); err != nil {
					t.Fatalf("not a valid ELF: %v", err)
				}
			case "macos":
				if _, _, err := native.ParseMachO(res.Image); err != nil {
					t.Fatalf("not a valid Mach-O: %v", err)
				}
			}
			if tc.target == natRegHostTarget() {
				out, _, code := kp0RunImage(t, res.Image, tc.name)
				if string(out) != "1\n" || code != 0 {
					t.Errorf("host execution: stdout %q (exit %d), want \"1\\n\" (exit 0)", out, code)
				}
			} else {
				t.Logf("%s image validated structurally only: this host cannot execute it", tc.name)
			}
		})
	}
}

// TestPhaseKP0_DeterminismAndNonVacuity is layer 5.
func TestPhaseKP0_DeterminismAndNonVacuity(t *testing.T) {
	karkain := phase130Karkain(t)
	dir := t.TempDir()
	path := filepath.ToSlash(filepath.Join(dir, "d.txt"))
	a := nativeBuildWithEngine(t, karkain, kp0WriteSrc(path, "one", "writeFile"), natRegHostTarget(), "kcc", "a.img")
	b := nativeBuildWithEngine(t, karkain, kp0WriteSrc(path, "one", "writeFile"), natRegHostTarget(), "kcc", "b.img")
	if !a.WroteImage || !b.WroteImage {
		t.Fatalf("a build wrote no image")
	}
	if !nat9cBytesEq(a.Image, b.Image) {
		t.Errorf("two builds of the same source differ (%d vs %d bytes)", len(a.Image), len(b.Image))
	}
	c := nativeBuildWithEngine(t, karkain, kp0WriteSrc(path, "two", "writeFile"), natRegHostTarget(), "kcc", "c.img")
	if !c.WroteImage {
		t.Fatalf("the changed build wrote no image")
	}
	if nat9cBytesEq(a.Image, c.Image) {
		t.Errorf("two programs whose data differs produced IDENTICAL images")
	}
}

// TestPhaseKP0_TheNativePathInvokesNeitherCNorGo is layer 6.
func TestPhaseKP0_TheNativePathInvokesNeitherCNorGo(t *testing.T) {
	karkain := phase130Karkain(t)
	dir := t.TempDir()
	src := kp0WriteSrc(filepath.ToSlash(filepath.Join(dir, "i.txt")), "independence", "writeFile")

	warm := natQualRunBuild(t, karkain, src, natRegHostTarget(), "")
	if warm.ExitCode != 0 || !warm.WroteImage {
		t.Fatalf("warm-up native build failed (exit %d):\n%s", warm.ExitCode, warm.Output)
	}
	shimDir, logPath := natQualShimDir(t)
	traced := natQualRunBuild(t, karkain, src, natRegHostTarget(), shimDir)
	if traced.ExitCode != 0 || !traced.WroteImage {
		t.Fatalf("traced native build failed (exit %d):\n%s", traced.ExitCode, traced.Output)
	}
	if log := natQualLogBytes(t, logPath); log != "" {
		t.Errorf("the native file-write build invoked a C compiler or Go:\n%s", log)
	}
	ctlDir, ctlLog := natQualShimDir(t)
	// The control build is EXPECTED to fail: the gcc shim logs the invocation
	// and then fails the link on purpose. What must hold is that it FIRED.
	ctl := natQualRunBuild(t, karkain, src, "c23", ctlDir)
	_ = ctl
	if natQualLogBytes(t, ctlLog) == "" {
		t.Errorf("the positive control did not fire: the shims cannot prove independence if they never log")
	}
}

// TestPhaseKP0_GateIsWiredInCI is layer 7.
func TestPhaseKP0_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("reading ci.yml: %v", err)
	}
	if !strings.Contains(string(raw), "TestPhaseKP0_") {
		t.Errorf("ci.yml has no step running this gate's pattern 'TestPhaseKP0_'")
	}
}

// P0 (v1.2.x corrective): native sysinfo regression gate.
//
// The committed PR #93 tree lowers os_cpu_count as a generic user call: the
// scanner accepts the builtin and natEmitSysinfo implements which=3, but
// natEmitIntCall omitted the name, so the call referenced a label no function
// marks. natFinish returned its K117 STRING to the linker, which produced a
// structurally invalid ELF with no diagnostic. Two corrections are pinned
// here: the dispatch arm, and the separate natEncodeError pre-check that lets
// the whole-program driver refuse with a diagnostic instead of an image.
package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"karkain/pkg/native"
)

var p0Once sync.Once
var p0CLI string
var p0Err error

func p0Prepare(t *testing.T) string {
	t.Helper()
	for _, dir := range []string{
		`C:\Program Files\Git\cmd`,
		`C:\Windows\System32\WindowsPowerShell\v1.0`,
		`C:\msys64\mingw64\bin`,
	} {
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			continue
		}
		found := false
		for _, p := range strings.Split(os.Getenv("PATH"), string(os.PathListSeparator)) {
			if strings.EqualFold(p, dir) {
				found = true
				break
			}
		}
		if !found {
			_ = os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		}
	}
	p0Once.Do(func() { p0Err = buildKarkainErr(t, &p0CLI) })
	if p0Err != nil {
		t.Fatalf("building karkain CLI: %v", p0Err)
	}
	// kcc is rebuilt by the CLI when a .kark source is newer, and that
	// stage-1 rebuild needs a C compiler. Make its absence an explicit skip
	// rather than a misleading "invalid image" failure.
	hasGCC(t)
	return p0CLI
}

func p0Source(t *testing.T, body string) (string, string) {
	t.Helper()
	dir, err := os.MkdirTemp("", "karkain-p0-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	src := filepath.Join(dir, "main.kark")
	data := []byte("func main() {\n" + body + "\n}\n")
	if err := os.WriteFile(src, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return src, dir
}

// The image must be structurally valid and must not be the 224-byte broken
// image produced by the unmarked-label path.
func TestPhaseP0_OsCpuCountNativeImage(t *testing.T) {
	cli := p0Prepare(t)
	src, dir := p0Source(t, "    print(os_cpu_count())")
	img := filepath.Join(dir, "cpu")
	if runtime.GOOS == "windows" {
		img += ".exe"
	}
	cmd := exec.Command(cli, "build", src, "--engine", "kcc",
		"--target", "native-x86_64-linux", "-o", img)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("native build failed: %v\n%s", err, string(out))
	}
	text := string(out)
	if strings.Contains(text, "error[K117]") || strings.Contains(text, "outside image") {
		t.Fatalf("encoder error leaked into the image path: %s", text)
	}
	data, err := os.ReadFile(img)
	if err != nil {
		t.Fatalf("no image written: %v\n%s", err, text)
	}
	if len(data) <= 300 {
		t.Fatalf("image is %d bytes; the broken unmarked-label image was 224", len(data))
	}
	if _, _, err := native.Parse(data); err != nil {
		t.Fatalf("oracle rejected the ELF image: %v", err)
	}
	// Execution evidence only where a Linux ELF runner exists. The dev host
	// is windows/amd64 with no WSL/Docker; the Linux CI leg executes it.
	if runtime.GOOS == "linux" {
		run := exec.Command(img)
		stdout, rerr := run.Output()
		if rerr != nil {
			t.Fatalf("executing native image: %v", rerr)
		}
		n, perr := strconv.Atoi(strings.TrimSpace(string(stdout)))
		if perr != nil || n <= 0 {
			t.Fatalf("cpu count is not a positive integer: %q", string(stdout))
		}
	}
}

// Source-level wiring check: the guard must remain callable by the driver
// without changing natFinish's return contract for the frozen corpora.
func TestPhaseP0_EncoderErrorGuardWired(t *testing.T) {
	root := repoRoot(t)
	emit, err := os.ReadFile(filepath.Join(root, "src", "compiler", "native_emit.kark"))
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{
		"func natEncodeError(s)",
		"func natFindDupLabel(s)",
		"string err = natEncodeError(s)",
		"if (err != \"\")",
	} {
		if !strings.Contains(string(emit), needle) {
			t.Errorf("native_emit.kark is missing %q", needle)
		}
	}
	value, err := os.ReadFile(filepath.Join(root, "src", "compiler", "native_value.kark"))
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{
		"fname == \"os_cpu_count\"",
		"string encErr = natEncodeError(s)",
		"if (encErr != \"\") { return [encErr, []] }",
	} {
		if !strings.Contains(string(value), needle) {
			t.Errorf("native_value.kark is missing %q", needle)
		}
	}
}

// The deliberate withdrawal must survive the correction: these builtins
// refuse by name on EVERY target and write no image.
func TestPhaseP0_WithdrawnMetricsStillRefused(t *testing.T) {
	cli := p0Prepare(t)
	for _, name := range []string{
		"os_total_mem_mb", "os_available_mem_mb", "os_uptime_ms",
	} {
		t.Run(name, func(t *testing.T) {
			src, dir := p0Source(t, "    print("+name+"())")
			img := filepath.Join(dir, "out")
			cmd := exec.Command(cli, "build", src, "--engine", "kcc",
				"--target", "native-x86_64-linux", "-o", img)
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("%s was accepted; expected a named refusal:\n%s", name, string(out))
			}
			if !strings.Contains(string(out), "sysinfo RAM/uptime-ms lowering is withdrawn") {
				t.Fatalf("refusal does not name the withdrawal: %s", string(out))
			}
			if _, statErr := os.Stat(img); statErr == nil {
				t.Fatalf("an image was written for a refused program")
			}
		})
	}
}

// The C23 path must keep working: the correction is native-only.
func TestPhaseP0_C23CpuCountUnchanged(t *testing.T) {
	cli := p0Prepare(t)
	src, _ := p0Source(t, "    print(os_cpu_count())")
	cmd := exec.Command(cli, "run", src, "--engine", "go")
	// Linux CI emits gcc -Wformat-truncation warnings from the pre-existing
	// osmetrics runtime on stderr. CombinedOutput used to mix them into the
	// program's stdout, so a correct `4` was parsed as a warning line. Parse
	// ONLY the child's stdout; stderr remains available for the failure text.
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("C23 run failed: %v\nstdout=%q\nstderr=%q", err, stdout.String(), stderr.String())
	}
	out := strings.TrimSpace(stdout.String())
	n, perr := strconv.Atoi(out)
	if perr != nil || n <= 0 {
		t.Fatalf("C23 cpu count is not a positive integer: stdout=%q stderr=%q", out, stderr.String())
	}
}

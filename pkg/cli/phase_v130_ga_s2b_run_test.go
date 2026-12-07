// Package cli — v1.3.0 GA S2-B: native `.kark` orchestration for `kark run`.
//
// The run pipeline is implemented in src/compiler/kark_cli.kark and exposed as
// `kcc kark-run <file> [program args...]`. The Go KCCRunCommand is a temporary
// launcher that maps the `[kark-exit] N` protocol to a process exit code; it
// does not compile, execute or reimplement the program on a native failure.
package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func v130S2BWrite(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// v130S2BNativeRun drives the .kark orchestration directly, with a bounded
// wait and an explicit working directory.
func v130S2BNativeRun(t *testing.T, kcc, dir string, argv ...string) (string, int, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, kcc, append([]string{"kark-run"}, argv...)...)
	cmd.Dir = dir
	var out, errBuf strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("kcc kark-run timed out: %v", argv)
	}
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("kcc kark-run: %v", err)
		}
	}
	return out.String(), code, errBuf.String()
}

func v130S2BStatus(out string) int {
	for _, line := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "[kark-exit] ") {
			if n, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "[kark-exit] "))); err == nil {
				return n
			}
		}
	}
	return -1
}

func v130S2BProgramOut(out string) string {
	lines := []string{}
	for _, line := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "[kark-exit] ") {
			continue
		}
		if line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

func TestPhaseV130GA_S2B_NativeSimpleAndArgs(t *testing.T) {
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()
	hello := v130S2BWrite(t, dir, "hello.kark", "func main() { print(\"Hello, Karkain!\") }\n")
	args := v130S2BWrite(t, dir, "args.kark", "func main() { let a = getArgs()\n print(len(a))\n print(a[1])\n print(a[2])\n}\n")

	out, code, _ := v130S2BNativeRun(t, kcc, dir, hello)
	if code != 0 || v130S2BStatus(out) != 0 || v130S2BProgramOut(out) != "Hello, Karkain!" {
		t.Errorf("simple run failed: kcc exit %d, status %d, stdout %q", code, v130S2BStatus(out), out)
	}

	out, code, _ = v130S2BNativeRun(t, kcc, dir, args, "alpha", "beta")
	if code != 0 || v130S2BStatus(out) != 0 {
		t.Fatalf("args run failed: exit %d %q", code, out)
	}
	if got := v130S2BProgramOut(out); got != "3\nalpha\nbeta" {
		t.Errorf("program arguments were altered: %q", got)
	}
}

func TestPhaseV130GA_S2B_NativeStreamsAndExitCodes(t *testing.T) {
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()
	fail := v130S2BWrite(t, dir, "fail.kark", "func main() { let z = 1 / 0\n print(z)\n}\n")
	invalid := v130S2BWrite(t, dir, "invalid.kark", "func main() { print(nope) }\n")

	out, code, errOut := v130S2BNativeRun(t, kcc, dir, fail)
	if v130S2BStatus(out) == 0 {
		t.Errorf("runtime failure did not propagate a non-zero status: %q", out)
	}
	combined := out + "\n" + errOut
	if !strings.Contains(combined, "runtime error") || !strings.Contains(combined, "division by zero") {
		t.Errorf("stderr diagnostic was lost: %q", combined)
	}

	out, code, _ = v130S2BNativeRun(t, kcc, dir, invalid)
	if v130S2BStatus(out) == 0 {
		t.Errorf("invalid source was run successfully: %q", out)
	}
	// Invalid source is refused by the compile/link step (the historical run
	// contract), so the observable failure is the non-zero status rather than
	// a checker diagnostic on stdout.
	if v130S2BStatus(out) != 1 && v130S2BStatus(out) != 3 {
		t.Errorf("invalid source status was %d: %q", v130S2BStatus(out), out)
	}
	if strings.Contains(out, "Go front end") || strings.Contains(out, "karkain run") {
		t.Errorf("compiler failure fell back to the Go path: %q", out)
	}

	out, code, _ = v130S2BNativeRun(t, kcc, dir, filepath.Join(dir, "missing.kark"))
	if v130S2BStatus(out) == 0 {
		t.Errorf("missing source was accepted: %q", out)
	}
	_ = code // kcc itself exits 0; the status line carries the mapped contract.
}

func TestPhaseV130GA_S2B_NativeRelativeImportAndCWD(t *testing.T) {
	_, kcc := v1244Prepare(t)
	proj := filepath.Join(repoRoot(t), "examples", "module_system")
	out, _, _ := v130S2BNativeRun(t, kcc, proj, "main.kark")
	if v130S2BStatus(out) != 0 {
		t.Fatalf("relative-import program failed: %q", out)
	}
	if got := v130S2BProgramOut(out); got != "42\n9" {
		t.Errorf("relative-import output diverged: %q", got)
	}
}

func TestPhaseV130GA_S2B_PublicParity(t *testing.T) {
	_, cli := v130BuildCommands(t)
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()
	hello := v130S2BWrite(t, dir, "hello.kark", "func main() { print(\"Hello, Karkain!\") }\n")

	cmd := exec.Command(cli, "run", hello, "--engine", "go")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Go reference run failed: %v\n%s", err, out)
	}
	want := strings.TrimSpace(v130Norm(string(out)))

	cmd = exec.Command(cli, "run", hello, "--engine", "kcc")
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	out, err = cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("native-orchestrated kark run failed: %v\n%s", err, out)
	}
	got := strings.TrimSpace(v130Norm(string(out)))
	if got != want {
		t.Errorf("native vs Go parity failed: native %q, go %q", got, want)
	}
	if strings.Contains(got, "[kark-exit]") {
		t.Errorf("launcher status protocol leaked to stdout: %q", got)
	}
}

func TestPhaseV130GA_S2B_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.3.0 GA S2-B native run gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.3.0 GA S2-B native run gate'")
	}
}

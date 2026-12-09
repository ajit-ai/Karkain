// Package cli — v1.2.x KAMA RUNTIME qualification.
//
// KAMA's planners (escape/destroy/alloc-plan/rc-plan/arena-plan/strategy) are
// analysis-only and are gated elsewhere. This gate exercises the REAL
// executable runtime exposed by std.kama: RC boxes and region arenas, on the
// C23 path on both engines, with explicit native refusals and negative cases.
package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const kamaRuntimeWant = "42\n1\n2\n2\n1\n0\n0\n0\n0\n0\n64\n16\n0\n0\n0\n1\n"

func kamaRuntimeTarget() string {
	switch runtime.GOOS {
	case "linux":
		return "native-x86_64-linux"
	case "darwin":
		return "native-x86_64-macos"
	default:
		return "native-x86_64-windows"
	}
}

func kamaRuntimeRun(t *testing.T, cli, kcc, engine, target, src, out string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	args := []string{"run", src, "--engine", engine}
	if target != "" {
		args = append(args, "--target", target)
	}
	if out != "" {
		args = append(args, "-o", out)
	}
	cmd := exec.CommandContext(ctx, cli, args...)
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("timed out: %s %s %s", engine, target, src)
	}
	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	combined := strings.ReplaceAll(stdout.String(), "\r\n", "\n")
	if code != 0 {
		combined += stderr.String()
	}
	return combined, code
}

func kamaRuntimeSource(t *testing.T, name, body string) string {
	t.Helper()
	dir, err := os.MkdirTemp(repoRoot(t), "kamaruntime")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	p := filepath.Join(dir, name+".kark")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPhaseKAMARuntime_C23BothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "kama", "01_runtime.kark")
	if _, err := os.Stat(src); err != nil {
		t.Fatal(err)
	}
	for _, eng := range []string{"go", "kcc"} {
		out, code := kamaRuntimeRun(t, cli, kcc, eng, "c23", src, "")
		if code != 0 || out != kamaRuntimeWant {
			t.Errorf("%s C23 runtime: exit=%d stdout=%q want=%q", eng, code, out, kamaRuntimeWant)
		}
	}
}

func TestPhaseKAMARuntime_NativeBoundary(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "kama", "01_runtime.kark")

	// v1.2.x native std.kama: the self-hosted driver now lowers runtime-sized
	// arena calls and int-returning user calls, so the wrappers execute on the
	// C-free target. Failing shims prove no external tool was involved.
	dir := t.TempDir()
	log := filepath.Join(dir, "tools.log")
	shims := natNetShims(t, dir, log)
	out, code := natNetRun(t, cli, kcc, "kcc", kamaRuntimeTarget(), src, "", []string{"PATH=" + shims})
	if code != 0 || out != kamaRuntimeWant {
		t.Errorf("kcc native wrappers: exit=%d stdout=%q want=%q", code, out, kamaRuntimeWant)
	}
	if traced := natNetReadLog(t, log); strings.TrimSpace(traced) != "" {
		t.Errorf("native path invoked an external tool: %s", traced)
	}

	// The Go native backend still refuses these builtins by name.
	out, code = kamaRuntimeRun(t, cli, kcc, "go", kamaRuntimeTarget(), src, "")
	// Which builtin is named first depends on scan order; require a KAMA
	// builtin name rather than a specific one, and still require non-zero.
	if code == 0 || (!strings.Contains(out, "rc_") && !strings.Contains(out, "arena_")) {
		t.Errorf("Go native must refuse a KAMA builtin by name: exit=%d out=%q", code, out)
	}
}

func TestPhaseKAMARuntime_AllocationRegression(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	// The disproved `alloc int[n]` spelling is NOT reopened. The real grammar
	// is alloc(int, n); this pins the measured 42 on both engines.
	src := kamaRuntimeSource(t, "alloc", "func main() {\n"+
		" let p = alloc(int, 2)\n p[0] = 42\n print(p[0])\n}\n")
	for _, eng := range []string{"go", "kcc"} {
		out, code := kamaRuntimeRun(t, cli, kcc, eng, "c23", src, "")
		if code != 0 || out != "42\n" {
			t.Errorf("%s alloc(int,2): exit=%d stdout=%q want=42", eng, code, out)
		}
	}
}

func TestPhaseKAMARuntime_ArityRejectedBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := kamaRuntimeSource(t, "arity", "import std.kama\n"+
		"func main() {\n let b = kama_rc_new(1)\n print(kama_rc_retain(b, 2))\n}\n")
	for _, eng := range []string{"go", "kcc"} {
		out, code := kamaRuntimeRun(t, cli, kcc, eng, "c23", src, "")
		if code == 0 {
			t.Errorf("%s accepted a wrong-arity runtime call: %q", eng, out)
		}
		if eng == "kcc" && (!strings.Contains(out, "K103") || !strings.Contains(out, "kama_rc_retain")) {
			t.Errorf("kcc refusal is not precise: %q", out)
		}
	}
}

// TestPhaseKAMARuntime_StrategyPlannerEmitsNoRuntime separates analysis from
// execution: the planner produces a decision but no executable image.
func TestPhaseKAMARuntime_StrategyPlannerEmitsNoRuntime(t *testing.T) {
	_, kcc := v1244Prepare(t)
	// Use an isolated source so a generated .c from an earlier run of the
	// same example cannot be mistaken for planner output.
	src := kamaRuntimeSource(t, "strategy", "func main() {\n"+
		" let b = rc_new(7)\n print(rc_get(b))\n print(rc_release(b))\n}\n")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, kcc, "strategy", src)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("kcc strategy failed: %v\n%s", err, out)
	}
	text := string(out)
	if !strings.Contains(text, "[ok]") || !strings.Contains(text, "strategy ") {
		t.Errorf("planner produced no decision: %q", text)
	}
	base := strings.TrimSuffix(src, ".kark")
	for _, suffix := range []string{".exe", ".c23", ".c"} {
		if _, err := os.Stat(base + suffix); err == nil {
			t.Errorf("planner wrote an executable artifact: %s", base+suffix)
		}
	}
}

func TestPhaseKAMARuntime_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "Run v1.2.x KAMA runtime gate"); n != 2 {
		t.Errorf("KAMA runtime gate appears %d times in ci.yml, want 2", n)
	}
}

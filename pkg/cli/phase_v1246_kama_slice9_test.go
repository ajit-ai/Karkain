// Package cli — KAMA Slice 9: native parity and safety qualification.
//
// This is a VERIFICATION slice. KAMA Slices 1-8 emitted no new runtime code,
// so the qualified native path must be unchanged by construction. The gate
// proves that with process-level evidence (gcc/go shims with a positive
// control), a named-refusal check for the KAMA-builtin boundary, and a
// machine-checkable benchmark artifact. No speed target is asserted in CI.
package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"karkain/pkg/native"
)

const kamaSlice9Program = "func main() {\n var a = 1\n var b = 2\n print(7)\n}\n"

func TestKAMASlice9_NativePathProvenUsed(t *testing.T) {
	cli, _ := v1244Prepare(t)
	// Warm the self-hosted compiler OUTSIDE the trace: its own build may use
	// gcc, but the claim is about compiling a user program.
	natQualRunBuild(t, cli, kamaSlice9Program, natQualHostTarget(), "")

	shimDir, logPath := natQualShimDir(t)
	res := natQualRunBuild(t, cli, kamaSlice9Program, natQualHostTarget(), shimDir)
	if res.ExitCode != 0 || !res.WroteImage || len(res.Image) == 0 {
		t.Fatalf("native build did not produce an image: exit %d, output %q", res.ExitCode, res.Output)
	}
	if trace := natQualLogBytes(t, logPath); trace != "" {
		t.Errorf("native build invoked gcc/go through the shims:\n%s", trace)
	}

	// Positive control: the SAME shims must fire on the legacy C23 path.
	ctrlDir, ctrlLog := natQualShimDir(t)
	// An EMPTY target is the implicit native default since v1.2.35 slice 2,
	// so the legacy positive control must ask for c23 explicitly.
	ctrl := natQualRunBuild(t, cli, kamaSlice9Program, "c23", ctrlDir)
	if trace := natQualLogBytes(t, ctrlLog); trace == "" {
		t.Errorf("positive control did not fire (exit %d, output %q):\n%s", ctrl.ExitCode, ctrl.Output, trace)
	} else if !strings.Contains(trace, "invoked ") || !strings.Contains(trace, "-std=c2x") {
		// The shim logs only its arguments, not its own name; the C23
		// compile flags are the positive evidence that gcc was reached.
		t.Errorf("positive control logged no C compile invocation:\n%s", trace)
	}

	// The produced image must validate with the ORACLE's parser, not a check
	// written in the code under test.
	var err error
	switch runtime.GOOS {
	case "windows":
		_, _, err = native.ParsePE(res.Image)
	case "darwin":
		_, _, err = native.ParseMachO(res.Image)
	default:
		_, _, err = native.Parse(res.Image)
	}
	if err != nil {
		t.Errorf("oracle rejected the KAMA native image: %v", err)
	}
}

func TestKAMASlice9_NativeBoundary(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	// v1.2.x NAT-KAMA promotes rc_*/arena_* to real native execution. Keep
	// the `alloc` K139 refusal; assert exact native stdout for the two
	// promoted fixtures instead of expecting a refusal that no longer exists.
	refused := map[string]string{"alloc.kark": "alloc"}
	executed := map[string]string{"rc.kark": "7\n0", "region.kark": "7"}
	for name, phrase := range refused {
		srcPath := kamaSlice8Path(t, name)
		stdout, stderr, code := v1245bRun(t, cli, kcc, "kcc", srcPath, a1HostTarget())
		combined := v1244Norm(stdout + "\n" + stderr)
		if code == 0 {
			t.Errorf("%s: native path accepted a KAMA builtin program: %s", name, combined)
		}
		if !strings.Contains(combined, "error[K139]") && !strings.Contains(combined, "error[K145]") {
			t.Errorf("%s: no named native refusal:\n%s", name, combined)
		}
		if !strings.Contains(combined, phrase) {
			t.Errorf("%s: refusal did not name %q:\n%s", name, phrase, combined)
		}
	}
	for name, want := range executed {
		stdout, _, code := v1245bRun(t, cli, kcc, "kcc", kamaSlice8Path(t, name), a1HostTarget())
		out := strings.TrimSpace(v1244Norm(stdout))
		if code != 0 || out != want {
			t.Errorf("%s: native exit=%d stdout=%q want=%q", name, code, out, want)
		}
	}
}

type kamaBenchmarkArtifact struct {
	Schema   string `json:"schema"`
	Measured string `json:"measured"`
	Fixture  string `json:"fixture"`
	Method   string `json:"method"`
	Claim    string `json:"claim"`
	Paths    map[string]struct {
		Runs      int     `json:"runs"`
		MinMS     float64 `json:"min_ms"`
		MedianMS  float64 `json:"median_ms"`
		MaxMS     float64 `json:"max_ms"`
		Stdout    string  `json:"stdout"`
	} `json:"paths"`
}

func TestKAMASlice9_BenchmarkArtifactIsWellFormed(t *testing.T) {
	path := filepath.Join(repoRoot(t), "docs", "inventory", "kama-native-benchmarks.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var a kamaBenchmarkArtifact
	if err := json.Unmarshal(raw, &a); err != nil {
		t.Fatalf("benchmark artifact is not valid JSON: %v", err)
	}
	if a.Schema != "karkain-kama-native-benchmarks-v1" {
		t.Errorf("unexpected schema %q", a.Schema)
	}
	if a.Measured == "" || a.Method == "" || a.Claim == "" {
		t.Errorf("artifact is missing measured/method/claim")
	}
	// It must describe the same fixture the independence check compiles.
	if a.Fixture != "kama/tests/strategy/stack.kark" {
		t.Errorf("artifact fixture %q does not match the independence fixture", a.Fixture)
	}
	for _, p := range []string{"c23", "native-x86_64-windows"} {
		v, ok := a.Paths[p]
		if !ok {
			t.Errorf("artifact has no %s path", p)
			continue
		}
		if v.Runs < 2 || v.MedianMS <= 0 || v.Stdout != "7" {
			t.Errorf("artifact %s has implausible values: %+v", p, v)
		}
	}
}

func TestKAMASlice9_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run KAMA Slice 9 native parity and safety qualification gate") {
		t.Error("ci.yml has no dedicated step 'Run KAMA Slice 9 native parity and safety qualification gate'")
	}
}

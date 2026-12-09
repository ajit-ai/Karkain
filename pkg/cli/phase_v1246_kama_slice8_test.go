// Package cli — KAMA Slice 8: adaptive allocation strategy planner.
//
// `kcc strategy` combines the five earlier KAMA ledgers into one deterministic
// decision per binding, with a stated reason. This gate pins exact decisions
// and proves NO semantic drift: every valid fixture still produces the same
// byte-exact stdout on both C23 engines. Since v1.2.x NAT-KAMA the native
// target executes rc_*/arena_* fixtures; `alloc` remains a named refusal.
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func kamaSlice8Path(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(repoRoot(t), "kama", "tests", "strategy", name)
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("missing KAMA strategy fixture %s: %v", p, err)
	}
	return p
}

func kccStrategyPlan(t *testing.T, kcc, path string) []string {
	t.Helper()
	out, err := exec.Command(kcc, "strategy", path).CombinedOutput()
	text := string(out)
	if err != nil {
		t.Fatalf("kcc strategy failed for %s: %v\n%s", path, err, text)
	}
	if !strings.Contains(text, "[ok]") {
		t.Fatalf("kcc strategy produced no verdict for %s:\n%s", path, text)
	}
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "strategy ") {
			lines = append(lines, l)
		}
	}
	return lines
}

var kamaSlice8Plans = map[string][]string{
	"stack.kark": {
		"strategy a stack reason=no_escape",
		"strategy b stack reason=no_escape",
	},
	"alloc.kark":     {"strategy p arena reason=bounded_literal"},
	"rc.kark":        {"strategy b rc reason=explicit_rc"},
	"region.kark":    {"strategy a region reason=region_owner"},
	"conflict.kark": {
		"strategy a region reason=region_owner",
		"strategy p refused reason=escape_invalid",
	},
	"loop_alloc.kark": {
		"strategy i stack reason=no_escape",
		"strategy p refused reason=loop_unbounded",
	},
	"rc_cycle.kark": {
		"strategy b refused reason=cycle_risk",
		"strategy i stack reason=no_escape",
	},
}

func TestKAMASlice8_ExactPlans(t *testing.T) {
	_, kcc := v1244Prepare(t)
	for name, want := range kamaSlice8Plans {
		name, want := name, want
		t.Run(name, func(t *testing.T) {
			got := kccStrategyPlan(t, kcc, kamaSlice8Path(t, name))
			if len(got) != len(want) {
				t.Fatalf("plan size: got %v, want %v", got, want)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Errorf("decision %d: got %q, want %q (full plan %v)", i, got[i], want[i], got)
				}
			}
		})
	}
}

// Stated goldens from the earlier slices' own gates; a strategy decision must
// not change what a valid program prints on either C23 engine.
var kamaSlice8Goldens = map[string]string{
	"stack.kark":   "7\n",
	"alloc.kark":   "42\n",
	"rc.kark":      "7\n0\n",
	"region.kark":  "7\n",
	"rc_cycle.kark": "7\n",
	"loop_alloc.kark": "",
}

func TestKAMASlice8_NoSemanticDrift(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	for name, want := range kamaSlice8Goldens {
		name, want := name, want
		t.Run(name, func(t *testing.T) {
			var first string
			for i, eng := range []string{"go", "kcc"} {
				stdout, stderr, code := v1245bRun(t, cli, kcc, eng, kamaSlice8Path(t, name), "c23")
				if code != 0 {
					t.Errorf("%s exit %d\nstdout:\n%s\nstderr:\n%s", eng, code, stdout, stderr)
				}
				got := v1244Norm(stdout)
				if i == 0 {
					first = got
				} else if got != first {
					t.Errorf("engine stdout differs: go %q, %s %q", first, eng, got)
				}
				if got != want {
					t.Errorf("%s stdout %q, want %q", eng, got, want)
				}
			}
		})
	}
	// conflict.kark deliberately prints an arena pointer, which is a raw
	// address and cannot be byte-compared across engines. Both engines must
	// still exit cleanly with exactly one non-empty integer line.
	path := kamaSlice8Path(t, "conflict.kark")
	for _, eng := range []string{"go", "kcc"} {
		stdout, _, code := v1245bRun(t, cli, kcc, eng, path, "c23")
		lines := strings.Split(strings.TrimSpace(v1244Norm(stdout)), "\n")
		if code != 0 || len(lines) != 1 || strings.TrimSpace(lines[0]) == "" {
			t.Errorf("%s conflict.kark exit %d, lines %q", eng, code, lines)
		}
	}
}

func TestKAMASlice8_NativeBoundaries(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	// v1.2.x NAT-KAMA promoted rc_*/arena_* to real native execution. Keep
	// the `alloc` refusal (the KIR back end still refuses that operator) and
	// assert exact native stdout for the two promoted programs.
	refused := map[string]string{"alloc.kark": "alloc"}
	executed := map[string]string{"rc.kark": "7\n0", "region.kark": "7"}
	for name, phrase := range refused {
		stdout, stderr, code := v1245bRun(t, cli, kcc, "kcc", kamaSlice8Path(t, name), a1HostTarget())
		combined := v1244Norm(stdout + "\n" + stderr)
		if code == 0 {
			t.Errorf("%s: native path accepted the program: %s", name, combined)
		}
		codeOK := strings.Contains(combined, "error[K145]") || strings.Contains(combined, "error[K139]")
		if !codeOK || !strings.Contains(combined, phrase) {
			t.Errorf("%s: native refusal did not name K139/K145 and %q:\n%s", name, phrase, combined)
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

func TestKAMASlice8_Determinism(t *testing.T) {
	_, kcc := v1244Prepare(t)
	for name := range kamaSlice8Plans {
		p := kamaSlice8Path(t, name)
		a := strings.Join(kccStrategyPlan(t, kcc, p), "|")
		b := strings.Join(kccStrategyPlan(t, kcc, p), "|")
		if a != b {
			t.Errorf("%s plan is not deterministic: %q vs %q", name, a, b)
		}
	}
}

func TestKAMASlice8_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run KAMA Slice 8 strategy planner gate") {
		t.Error("ci.yml has no dedicated step 'Run KAMA Slice 8 strategy planner gate'")
	}
}

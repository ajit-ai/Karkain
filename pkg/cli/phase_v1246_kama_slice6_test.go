// Package cli — KAMA Slice 6: reference-count / weak-reference plan.
//
// The C23 RC runtime is measured on both engines (upgrade retains; the last
// weak release invalidates) and the native path is asserted to REFUSE RC by
// name — no native RC runtime is claimed. `kcc rc-plan` is non-emitting.
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func kamaSlice6Path(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(repoRoot(t), "kama", "tests", "rc", name)
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("missing KAMA rc fixture %s: %v", p, err)
	}
	return p
}

func kccRCPlan(t *testing.T, kcc, path string) []string {
	t.Helper()
	out, err := exec.Command(kcc, "rc-plan", path).CombinedOutput()
	text := string(out)
	if err != nil {
		t.Fatalf("kcc rc-plan failed for %s: %v\n%s", path, err, text)
	}
	if !strings.Contains(text, "[ok]") {
		t.Fatalf("kcc rc-plan produced no verdict for %s:\n%s", path, text)
	}
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "rc ") {
			lines = append(lines, l)
		}
	}
	return lines
}

func TestKAMASlice6_C23ObservableContract(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := kamaSlice6Path(t, "basic.kark")
	want := "2\n1\n7\n1\n0\n1\n1\n"
	var first string
	for i, eng := range []string{"go", "kcc"} {
		stdout, stderr, code := v1245bRun(t, cli, kcc, eng, path, "c23")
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
}

func TestKAMASlice6_NativeRefusesRC(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := kamaSlice6Path(t, "basic.kark")
	stdout, stderr, code := v1245bRun(t, cli, kcc, "kcc", path, a1HostTarget())
	combined := v1244Norm(stdout + "\n" + stderr)
	if code == 0 {
		t.Errorf("native path accepted an RC program: %s", combined)
	}
	if !strings.Contains(combined, "error[K145]") {
		t.Errorf("native refusal did not name K145:\n%s", combined)
	}
	if !strings.Contains(combined, "rc_") && !strings.Contains(combined, "reference") {
		t.Errorf("native refusal did not name the construct:\n%s", combined)
	}
}

var kamaSlice6Plans = map[string][]string{
	"basic.kark": {
		"rc new b strong=1 weak=1",
		"rc weak_new w of b",
		"rc query rc_weak_count w",
		"rc query rc_strong_count b",
		"rc weak_upgrade w retain_on_success",
		"rc query rc_get u",
		"rc release u -1",
		"rc release b -1",
		"rc query rc_weak_count w",
		"rc weak_upgrade w retain_on_success",
		"rc cycle_limit no_auto_collection",
	},
	"imbalance.kark": {
		"rc new b strong=1 weak=1",
		"rc retain b +1",
		"rc query rc_strong_count b",
		"rc imbalance b retains=1 releases=0",
		"rc cycle_limit no_auto_collection",
	},
	"cycle_risk.kark": {
		"rc new b strong=1 weak=1",
		"rc cycle_risk b loop_retain",
		"rc imbalance b retains=1 releases=0",
		"rc cycle_limit no_auto_collection",
	},
	"weak_release.kark": {
		"rc new b strong=1 weak=1",
		"rc weak_new w of b",
		"rc weak_release w invalidate_when_last",
		"rc release b -1",
		"rc cycle_limit no_auto_collection",
	},
}

func TestKAMASlice6_ExactPlans(t *testing.T) {
	_, kcc := v1244Prepare(t)
	for name, want := range kamaSlice6Plans {
		name, want := name, want
		t.Run(name, func(t *testing.T) {
			got := kccRCPlan(t, kcc, kamaSlice6Path(t, name))
			if len(got) != len(want) {
				t.Fatalf("plan size: got %v, want %v", got, want)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Errorf("entry %d: got %q, want %q (full plan %v)", i, got[i], want[i], got)
				}
			}
		})
	}
}

func TestKAMASlice6_Determinism(t *testing.T) {
	_, kcc := v1244Prepare(t)
	for name := range kamaSlice6Plans {
		p := kamaSlice6Path(t, name)
		a := strings.Join(kccRCPlan(t, kcc, p), "|")
		b := strings.Join(kccRCPlan(t, kcc, p), "|")
		if a != b {
			t.Errorf("%s plan is not deterministic: %q vs %q", name, a, b)
		}
	}
}

func TestKAMASlice6_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run KAMA Slice 6 reference-count plan gate") {
		t.Error("ci.yml has no dedicated step 'Run KAMA Slice 6 reference-count plan gate'")
	}
}

// Package cli — KAMA Slice 7: arena / region plan.
//
// The C23 bulk-reclamation contract is re-measured on both engines. Since
// v1.2.x NAT-KAMA the native path EXECUTES the basic arena lifecycle (the
// former refusal was promoted, not deleted); `kcc arena-plan` itself remains
// a NON-EMITTING ledger: nested regions, bulk reclamation and invalid escapes
// are recorded there, not executed by the planner.
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func kamaSlice7Path(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(repoRoot(t), "kama", "tests", "arena", name)
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("missing KAMA arena fixture %s: %v", p, err)
	}
	return p
}

func kccArenaPlan(t *testing.T, kcc, path string) []string {
	t.Helper()
	out, err := exec.Command(kcc, "arena-plan", path).CombinedOutput()
	text := string(out)
	if err != nil {
		t.Fatalf("kcc arena-plan failed for %s: %v\n%s", path, err, text)
	}
	if !strings.Contains(text, "[ok]") {
		t.Fatalf("kcc arena-plan produced no verdict for %s:\n%s", path, text)
	}
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "arena ") {
			lines = append(lines, l)
		}
	}
	return lines
}

func TestKAMASlice7_C23BulkReclamation(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := kamaSlice7Path(t, "basic.kark")
	want := "128\n16\n0\n32\n42\n"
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

func TestKAMASlice7_NativeExecutesArena(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := kamaSlice7Path(t, "basic.kark")
	stdout, _, code := v1245bRun(t, cli, kcc, "kcc", path, a1HostTarget())
	// v1245bRun's second return already folds stdout into its combined text;
	// adding stdout again duplicated the golden. Use the program's own stdout.
	out := v1244Norm(stdout)
	// Promoted by v1.2.x NAT-KAMA: the self-hosted native driver now lowers
	// arena_new/alloc/reset/used/free. The old assertion expected a K145
	// refusal; measuring the promoted capability is strictly stronger.
	if code != 0 {
		t.Fatalf("native arena lifecycle failed: exit=%d out=%s", code, out)
	}
	want := "128\n16\n0\n32\n42"
	if strings.TrimSpace(out) != want {
		t.Errorf("native arena stdout = %q, want %q", strings.TrimSpace(out), want)
	}
}

var kamaSlice7Plans = map[string][]string{
	"basic.kark": {
		"arena new a cap=128 depth=0",
		"arena alloc p from a bytes=16",
		"arena reset a bulk_reclaim=1",
		"arena invalid p after_reset",
		"arena alloc q from a bytes=32",
		"arena free a bulk_reclaim=1",
		"arena invalid q after_free",
	},
	"nested.kark": {
		"arena new outer cap=128 depth=0",
		"arena new inner cap=64 depth=1",
		"arena nested inner depth=1",
		"arena alloc p from inner bytes=8",
		"arena reset inner bulk_reclaim=1",
		"arena invalid p after_reset",
		"arena free outer bulk_reclaim=0",
	},
	"reset_invalid.kark": {
		"arena new a cap=64 depth=0",
		"arena alloc p from a bytes=8",
		"arena reset a bulk_reclaim=1",
		"arena invalid p after_reset",
		"arena escape_invalid p after_reset",
	},
	"free_invalid.kark": {
		"arena new a cap=64 depth=0",
		"arena alloc p from a bytes=8",
		"arena free a bulk_reclaim=1",
		"arena invalid p after_free",
		"arena escape_invalid p after_free",
	},
}

func TestKAMASlice7_ExactPlans(t *testing.T) {
	_, kcc := v1244Prepare(t)
	for name, want := range kamaSlice7Plans {
		name, want := name, want
		t.Run(name, func(t *testing.T) {
			got := kccArenaPlan(t, kcc, kamaSlice7Path(t, name))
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

func TestKAMASlice7_Determinism(t *testing.T) {
	_, kcc := v1244Prepare(t)
	for name := range kamaSlice7Plans {
		p := kamaSlice7Path(t, name)
		a := strings.Join(kccArenaPlan(t, kcc, p), "|")
		b := strings.Join(kccArenaPlan(t, kcc, p), "|")
		if a != b {
			t.Errorf("%s plan is not deterministic: %q vs %q", name, a, b)
		}
	}
}

func TestKAMASlice7_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run KAMA Slice 7 arena plan gate") {
		t.Error("ci.yml has no dedicated step 'Run KAMA Slice 7 arena plan gate'")
	}
}

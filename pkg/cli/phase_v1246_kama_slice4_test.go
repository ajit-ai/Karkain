// Package cli — KAMA Slice 4: deterministic destruction plan.
//
// The kcc `destroy` subcommand prints a NON-EMITTING, exactly-once cleanup
// plan built on Slice 3's escape classification. The expected sequences below
// are stated from the documented rules (reverse declaration order on scope
// exit; innermost-first for return/?; nested before parent), not copied from
// emitted output, so a planner that simply froze its current behaviour could
// not satisfy them.
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func kamaSlice4Path(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(repoRoot(t), "kama", "tests", "destroy", name)
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("missing KAMA destroy fixture %s: %v", p, err)
	}
	return p
}

func kccDestroyLedger(t *testing.T, kcc, path string) []string {
	t.Helper()
	out, err := exec.Command(kcc, "destroy", path).CombinedOutput()
	text := string(out)
	if err != nil {
		t.Fatalf("kcc destroy failed for %s: %v\n%s", path, err, text)
	}
	if !strings.Contains(text, "[ok]") {
		t.Fatalf("kcc destroy produced no verdict for %s:\n%s", path, text)
	}
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "cleanup ") {
			lines = append(lines, l)
		}
	}
	return lines
}

// Stated from the Slice 4 contract, not generated from a run.
var kamaSlice4Plans = map[string][]string{
	"scope_exit.kark":   {"cleanup b exit", "cleanup a exit"},
	"block_exit.kark":   {"cleanup b exit", "cleanup a exit"},
	"early_return.kark": {"cleanup b return", "cleanup a return"},
	"propagate.kark":    {"cleanup a propagate"},
	"nested_value.kark": {"cleanup arr nested", "cleanup arr exit", "cleanup a exit"},
}

func TestKAMASlice4_ExactPlans(t *testing.T) {
	_, kcc := v1244Prepare(t)
	for name, want := range kamaSlice4Plans {
		name, want := name, want
		t.Run(name, func(t *testing.T) {
			got := kccDestroyLedger(t, kcc, kamaSlice4Path(t, name))
			if len(got) != len(want) {
				t.Fatalf("plan size: got %v, want %v", got, want)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Errorf("cleanup %d: got %q, want %q (full plan %v)", i, got[i], want[i], got)
				}
			}
		})
	}
}

func TestKAMASlice4_ExactlyOnce(t *testing.T) {
	_, kcc := v1244Prepare(t)
	for name := range kamaSlice4Plans {
		plan := kccDestroyLedger(t, kcc, kamaSlice4Path(t, name))
		terminal := map[string]int{}
		pair := map[string]int{}
		for _, line := range plan {
			parts := strings.Fields(line)
			if len(parts) != 3 {
				t.Fatalf("%s: malformed cleanup line %q", name, line)
			}
			binding, reason := parts[1], parts[2]
			pair[binding+"|"+reason]++
			if reason != "nested" {
				terminal[binding]++
			}
		}
		for k, n := range pair {
			if n != 1 {
				t.Errorf("%s: duplicate action %s (%d)", name, k, n)
			}
		}
		for binding, n := range terminal {
			if n != 1 {
				t.Errorf("%s: binding %s has %d terminal cleanups, want exactly 1", name, binding, n)
			}
		}
	}
}

func TestKAMASlice4_Determinism(t *testing.T) {
	_, kcc := v1244Prepare(t)
	for name := range kamaSlice4Plans {
		p := kamaSlice4Path(t, name)
		a := strings.Join(kccDestroyLedger(t, kcc, p), "|")
		b := strings.Join(kccDestroyLedger(t, kcc, p), "|")
		if a != b {
			t.Errorf("%s plan is not deterministic: %q vs %q", name, a, b)
		}
	}
}

func TestKAMASlice4_InvalidProgramRejected(t *testing.T) {
	_, kcc := v1244Prepare(t)
	path := filepath.Join(t.TempDir(), "bad.kark")
	// A checker rejection, not a parse recovery: `nope` is undefined.
	if err := os.WriteFile(path, []byte("func main() { print(nope) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _ := exec.Command(kcc, "destroy", path).CombinedOutput()
	text := string(out)
	if strings.Contains(text, "[ok]") || strings.Contains(text, "cleanup ") {
		t.Errorf("invalid program produced a plan:\n%s", text)
	}
	if !strings.Contains(text, "error") {
		t.Errorf("invalid program produced no diagnostic:\n%s", text)
	}
}

func TestKAMASlice4_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run KAMA Slice 4 deterministic destruction gate") {
		t.Error("ci.yml has no dedicated step 'Run KAMA Slice 4 deterministic destruction gate'")
	}
}

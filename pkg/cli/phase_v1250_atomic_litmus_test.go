// v1.2.50 — executable atomic litmus programs (v1.3.0 GA Condition 7).
//
// Before this slice the atomic surface was gated only by INSPECTING emitted C:
// the text cast a Value to `_Atomic(int)*`, so no atomic program could compile,
// let alone run. The gate that follows executes real litmus-shaped programs on
// both engines and pins exact values, plus a spawn/join visibility program whose
// outcome is deterministic because the store happens-before the spawn and the
// join happens-before the load.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const v1250RMWSource = `func main() {
    let p = 0
    print(@atomic_load(p, "seq_cst"))
    let a = @atomic_store(p, 7, "seq_cst")
    print(@atomic_load(p, "seq_cst"))
    print(@atomic_fetch_add(p, 2, "acq_rel"))
    print(@atomic_load(p, "relaxed"))
    print(@atomic_fetch_sub(p, 3, "release"))
    print(@atomic_exchange(p, 4, "acquire"))
    print(@atomic_load(p, "seq_cst"))
    print(@atomic_cas(p, 4, 9, "acq_rel"))
    print(@atomic_load(p, "seq_cst"))
}
`

// Exact values, derived from C11 semantics: initial 0; load 0; store 7; load 7;
// fetch_add returns the OLD value 7 and leaves 9; load 9; fetch_sub returns 9
// and leaves 6; exchange returns 6 and leaves 4; load 4; cas(4->9) succeeds and
// returns 1; final load 9.
const v1250RMWWant = "0\n7\n7\n9\n9\n6\n4\n1\n9\n"

const v1250ThreadSource = `func reader() int {
    let q = 0
    return @atomic_load(q, "seq_cst")
}

func main() {
    let p = 0
    let s = @atomic_store(p, 41, "seq_cst")
    spawn(reader)
    let seen = @atomic_load(p, "seq_cst")
    print(seen)
    print(@atomic_fetch_add(p, 1, "seq_cst"))
    print(@atomic_load(p, "seq_cst"))
}
`

func v1250Write(t *testing.T, src string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "main.kark")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPhaseV1250_RMWSequenceExecutesBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := v1250Write(t, v1250RMWSource)
	for _, eng := range []string{"go", "kcc"} {
		out, code := natNetRun(t, cli, kcc, eng, "c23", src, "", nil)
		if code != 0 {
			t.Fatalf("[%s] exit %d:\n%s", eng, code, out)
		}
		if normNL(out) != v1250RMWWant {
			t.Errorf("[%s] litmus mismatch\nwant %q\ngot  %q", eng, v1250RMWWant, out)
		}
	}
}

func TestPhaseV1250_CrossThreadVisibility(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := v1250Write(t, v1250ThreadSource)
	for _, eng := range []string{"go", "kcc"} {
		out, code := natNetRun(t, cli, kcc, eng, "c23", src, "", nil)
		if code != 0 {
			t.Fatalf("[%s] exit %d:\n%s", eng, code, out)
		}
		// The store precedes spawn and the join precedes the loads, so these
		// values are required by the happens-before model, not by luck.
		if normNL(out) != "41\n41\n42\n" {
			t.Errorf("[%s] want 41/41/42, got %q", eng, out)
		}
	}
}

func TestPhaseV1250_NativeStillRefuses(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := v1250Write(t, "func main() {\n    let p = 0\n    print(@atomic_load(p, \"relaxed\"))\n}\n")
	out, code := natNetRun(t, cli, kcc, "kcc", a1HostTarget(), src, "", nil)
	if code == 0 {
		t.Errorf("native target accepted an atomic op: %s", out)
	}
	if !strings.Contains(strings.ToLower(out), "atomic") {
		t.Errorf("refusal must name atomic:\n%s", out)
	}
}

func TestPhaseV1250_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "- name: Run v1.2.50 atomic litmus gate"); n != 2 {
		t.Errorf("v1.2.50 CI step appears %d times, want 2", n)
	}
}

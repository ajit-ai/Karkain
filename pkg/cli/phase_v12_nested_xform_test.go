// Package cli — v1.2.x nested string transforms on the C-free native target.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const nestedXformWant = "KARKAIN\nhello KARKAIN\n"

func TestPhaseV12NestedXform_NativeExecution(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "stdlib_v2_native", "nested_transform.kark")
	if _, err := os.Stat(src); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "tools.log")
	shims := natNetShims(t, dir, log)
	out, code := natNetRun(t, cli, kcc, "kcc", nativeKAMATarget(), src, "", []string{"PATH=" + shims})
	if code != 0 || out != nestedXformWant {
		t.Errorf("native nested transform: exit=%d stdout=%q want=%q", code, out, nestedXformWant)
	}
	if traced := natNetReadLog(t, log); strings.TrimSpace(traced) != "" {
		t.Errorf("native path invoked an external tool: %s", traced)
	}
}

func TestPhaseV12NestedXform_C23ReferenceParity(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "stdlib_v2_native", "nested_transform.kark")
	for _, eng := range []string{"go", "kcc"} {
		out, code := natNetRun(t, cli, kcc, eng, "c23", src, "", nil)
		if code != 0 || out != nestedXformWant {
			t.Errorf("%s C23 reference: exit=%d stdout=%q want=%q", eng, code, out, nestedXformWant)
		}
	}
}

func TestPhaseV12NestedXform_FullCorpusNowNative(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "stdlib_v2", "main.kark")
	// v1.2.48 closed the blocker this row used to pin: runtime-input str_split,
	// nested codec calls and bool printing all lower natively now. The row is
	// rewritten to assert the stronger state, not deleted.
	out, code := natNetRun(t, cli, kcc, "kcc", nativeKAMATarget(), src, "", nil)
	if code != 0 {
		t.Fatalf("full stdlib_v2 must build and run natively; exit=%d out=%q", code, out)
	}
	if out != stdlibV2Golden {
		t.Errorf("full corpus golden mismatch:\nwant %q\ngot  %q", stdlibV2Golden, out)
	}
}

func TestPhaseV12NestedXform_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "Run v1.2.x nested string transform gate"); n != 2 {
		t.Errorf("nested transform gate appears %d times, want 2", n)
	}
}

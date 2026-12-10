// Package cli — v1.2.x native string arrays from str_split.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const stringArrayWant = "2\nalpha\nbeta\n"

func TestPhaseV12StringArray_NativeExecution(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "stdlib_v2_native", "string_split.kark")
	if _, err := os.Stat(src); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "tools.log")
	shims := natNetShims(t, dir, log)
	out, code := natNetRun(t, cli, kcc, "kcc", nativeKAMATarget(), src, "", []string{"PATH=" + shims})
	if code != 0 || out != stringArrayWant {
		t.Errorf("native str_split: exit=%d stdout=%q want=%q", code, out, stringArrayWant)
	}
	if traced := natNetReadLog(t, log); strings.TrimSpace(traced) != "" {
		t.Errorf("native path invoked an external tool: %s", traced)
	}
}

func TestPhaseV12StringArray_C23ReferenceParity(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "stdlib_v2_native", "string_split.kark")
	for _, eng := range []string{"go", "kcc"} {
		out, code := natNetRun(t, cli, kcc, eng, "c23", src, "", nil)
		if code != 0 || out != stringArrayWant {
			t.Errorf("%s C23 reference: exit=%d stdout=%q want=%q", eng, code, out, stringArrayWant)
		}
	}
}

func TestPhaseV12StringArray_FullCorpusBlockerIsNamed(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "stdlib_v2", "main.kark")
	out, code := natNetRun(t, cli, kcc, "kcc", nativeKAMATarget(), src, "", nil)
	if code == 0 {
		t.Error("full stdlib_v2 corpus must not be claimed native until non-literal split input is lowered")
	}
	if !strings.Contains(out, "str_split") || !strings.Contains(out, "error[K145]") {
		t.Errorf("blocker is not named precisely: exit=%d out=%q", code, out)
	}
}

func TestPhaseV12StringArray_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "Run v1.2.x native string array gate"); n != 2 {
		t.Errorf("native string array gate appears %d times, want 2", n)
	}
}

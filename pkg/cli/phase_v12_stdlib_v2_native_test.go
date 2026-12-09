// Package cli — v1.2.x native stdlib_v2: collection wrappers without C.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const stdlibV2CollWant = "9\n26\n1\n0\n"

func stdlibV2CollRun(t *testing.T, cli, kcc, engine, target, src, shimPath string) (string, int) {
	t.Helper()
	return natNetRun(t, cli, kcc, engine, target, src, "", []string{"PATH=" + shimPath})
}

func TestPhaseV12StdlibV2_NativeCollections(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "stdlib_v2_native", "collections.kark")
	if _, err := os.Stat(src); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "tools.log")
	shims := natNetShims(t, dir, log)
	out, code := stdlibV2CollRun(t, cli, kcc, "kcc", nativeKAMATarget(), src, shims)
	if code != 0 || out != stdlibV2CollWant {
		t.Errorf("native collections: exit=%d stdout=%q want=%q", code, out, stdlibV2CollWant)
	}
	if traced := natNetReadLog(t, log); strings.TrimSpace(traced) != "" {
		t.Errorf("native path invoked an external tool: %s", traced)
	}
}

func TestPhaseV12StdlibV2_C23ReferenceParity(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "stdlib_v2_native", "collections.kark")
	// The native value model renders booleans as 1/0; the C23 Value printer
	// renders true/false. This is an observable engine difference, not a bug,
	// and both goldens are pinned so neither side is silently changed.
	c23Want := "9\n26\ntrue\nfalse\n"
	for _, eng := range []string{"go", "kcc"} {
		out, code := natNetRun(t, cli, kcc, eng, "c23", src, "", nil)
		if code != 0 || out != c23Want {
			t.Errorf("%s C23 reference: exit=%d stdout=%q want=%q", eng, code, out, c23Want)
		}
	}
}

func TestPhaseV12StdlibV2_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "Run v1.2.x native stdlib_v2 collections gate"); n != 2 {
		t.Errorf("native stdlib_v2 gate appears %d times, want 2", n)
	}
}

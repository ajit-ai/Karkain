// Package cli — v1.2.x native stdlib_v2: collection wrappers without C.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// v1.2.48: the native driver now prints bool-valued calls as the C23 words,
// so this golden matches the C23 reference below rather than pinning 1/0.
const stdlibV2CollWant = "9\n26\ntrue\nfalse\n"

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
	// v1.2.48 closed the old 1/0-vs-true/false difference: native and C23 now
	// print identical words. Both goldens remain pinned so neither side can
	// silently change; the corrected row asserts the stronger parity.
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

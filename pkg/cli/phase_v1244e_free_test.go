// Package cli — v1.2.44 slice 5: deallocation contract on both engines.
//
// The language settled this in Phase 121: memory is runtime-managed, `alloc`
// builds a managed array and `free(x)` lowers to a no-op cast. Both generated-C
// backends already agree; what was missing was a gate and an honest statement
// of the contract. This gate pins the observable behaviour and the emitted C
// on both engines, so a future decision to introduce real deallocation is a
// deliberate, visible change rather than a silent drift.
//
// A pre-existing `alloc int[n]` indexing defect is deliberately NOT exercised
// here: it fails identically on both engines and belongs to its own slice.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhaseV1244E_ManagedFreeBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		name, body string
	}{
		{"free_then_continue", "func main() {\n let p = alloc int[2]\n free(p)\n print(42)\n}\n"},
		{"double_free_is_safe", "func main() {\n let p = alloc int[2]\n free(p)\n free(p)\n print(42)\n}\n"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1244Source(t, tc.name, tc.body)
			for _, eng := range []string{"go", "kcc"} {
				stdout, stderr, code := v1244cBuild(t, cli, kcc, eng, path)
				if code != 0 {
					t.Errorf("%s exit %d on a managed free\nstdout:\n%s\nstderr:\n%s", eng, code, stdout, stderr)
				}
				// Build is intentionally silent; the executed program is the
				// observable contract, so run it too.
				out, errOut, runCode := v1244Run(t, cli, kcc, eng, path)
				if runCode != 0 || v1244Norm(out) != "42\n" {
					t.Errorf("%s run exit %d stdout %q stderr %q", eng, runCode, out, errOut)
				}
			}
		})
	}
}

// TestPhaseV1244E_FreeLowersToNoOpCast inspects the generated C on both
// engines: a real free() would introduce use-after-free and double-free into
// a language that currently promises managed memory.
func TestPhaseV1244E_FreeLowersToNoOpCast(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := v1244Source(t, "csrc_free", "func main() {\n let p = alloc int[2]\n free(p)\n print(42)\n}\n")
	for _, eng := range []string{"go", "kcc"} {
		if _, _, code := v1244cBuild(t, cli, kcc, eng, path); code != 0 {
			t.Fatalf("%s build failed", eng)
		}
		entries, err := os.ReadDir(filepath.Dir(path))
		if err != nil {
			t.Fatal(err)
		}
		var csrc string
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".c") || strings.HasSuffix(e.Name(), ".c23") {
				data, rerr := os.ReadFile(filepath.Join(filepath.Dir(path), e.Name()))
				if rerr == nil && strings.Contains(string(data), "int main(") {
					csrc = string(data)
					break
				}
			}
		}
		if csrc == "" {
			t.Fatalf("%s: no generated C for the free program", eng)
		}
		if !strings.Contains(csrc, "(void)(p)") {
			t.Errorf("%s: generated C has no no-op cast for free(p)", eng)
		}
		if strings.Contains(csrc, "free(p)") {
			t.Errorf("%s: generated C calls the real free(p) on managed memory", eng)
		}
	}
}

func TestPhaseV1244E_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.2.44 managed-free gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.44 managed-free gate'")
	}
}

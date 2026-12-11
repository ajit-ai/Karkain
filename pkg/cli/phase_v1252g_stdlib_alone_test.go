// v1.2.52g - every importable stdlib module must be importable ALONE.
//
// This guards a whole defect class rather than one instance: std.filesystem
// used to call env_get_or without importing std.env, so `import
// std.filesystem` alone failed on BOTH engines (fixed in v1.2.52c). A module
// is not importable if a reader has to import its dependencies by hand.
//
// `check` is the right level here: the defect was a resolve/assembly error
// (undefined identifier), which check reports without linking or executing,
// and it keeps the loop fast.
//
// std.gpu is EXCLUDED with a measured reason: it is SOURCE_ONLY by design
// (libc interop with no runtime backing) and kcc does not fail quickly on it -
// it hung for 480 s in this gate's first run and was killed by the timeout.
// Asserting a hang is not useful, so the exclusion is named here and the
// module stays SOURCE_ONLY in docs/inventory/stdlib-api-verdicts.json. If gpu
// ever becomes importable, another gate owns that claim.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func v1252gModules(t *testing.T) []string {
	t.Helper()
	root := filepath.Join(repoRoot(t), "stdlib")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var mods []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, serr := os.Stat(filepath.Join(root, e.Name(), e.Name()+".kark")); serr == nil {
			mods = append(mods, e.Name())
		}
	}
	if len(mods) < 20 {
		t.Fatalf("only %d stdlib modules discovered; the guard would be vacuous", len(mods))
	}
	return mods
}

func TestPhaseV1252G_EveryStdlibModuleImportsAlone(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "main.kark")
	excluded := map[string]bool{"gpu": true} // see the header: hangs kcc, SOURCE_ONLY
	checked := 0
	for _, m := range v1252gModules(t) {
		m := m
		if excluded[m] {
			continue
		}
		t.Run(m, func(t *testing.T) {
			src := "import std." + m + "\nfunc main() { print(1) }\n"
			if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			// The probe lives outside the repo, so the stdlib root is explicit
			// rather than left to ancestor discovery.
			env := []string{"KARKAIN_STDLIB=" + filepath.Join(repoRoot(t), "stdlib")}
			for _, eng := range []string{"go", "kcc"} {
				out, code := natNetRun(t, cli, kcc, eng, "c23", path, "", env)
				if code != 0 {
					t.Errorf("[%s] importing std.%s ALONE failed (exit %d):\n%s", eng, m, code, out)
				}
			}
		})
		checked++
	}
	if checked < 20 {
		t.Errorf("only %d modules checked; the guard would be vacuous", checked)
	}
}

func TestPhaseV1252G_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "- name: Run v1.2.52g stdlib import-alone gate"); n != 2 {
		t.Errorf("v1.2.52g CI step appears %d times, want 2", n)
	}
}

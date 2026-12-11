// v1.2.52c (v1.2.x continuation) - std.filesystem is importable ALONE.
//
// Measured baseline: importing std.filesystem by itself failed on BOTH engines
// because fs_temp_dir calls env_get_or from std.env and the module never
// imported it. A module that needs a sibling import to be usable is not
// importable, whatever the docs say. The fix is the module's own `import
// std.env`; this gate pins it on both engines.
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPhaseV1252C_FilesystemImportsAlone(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "main.kark")
	code := "import std.filesystem\nfunc main() {\n    print(fs_exists(\".\"))\n    print(len(fs_temp_dir()) > 0)\n}\n"
	if err := os.WriteFile(src, []byte(code), 0o644); err != nil {
		t.Fatal(err)
	}
	env := []string{"KARKAIN_STDLIB=" + filepath.Join(repoRoot(t), "stdlib")}
	for _, eng := range []string{"go", "kcc"} {
		out, exit := natNetRun(t, cli, kcc, eng, "c23", src, "", env)
		if exit != 0 {
			t.Fatalf("[%s] importing std.filesystem alone failed (exit %d):\n%s", eng, exit, out)
		}
		if normNL(out) != "1\n1\n" {
			t.Errorf("[%s] want 1/1, got %q", eng, out)
		}
	}
}

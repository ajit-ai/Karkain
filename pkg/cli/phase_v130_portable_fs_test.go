package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// v1.3.0 GA Condition 8 -- portable std.filesystem on BOTH engines.
//
// Before this slice std.filesystem shelled out to cp/mv/pwd/basename/dirname/
// sed, so it could not run on Windows CI or without POSIX tools. It now uses
// the portable osctl_fs_* / osctl_cwd / osctl_temp_dir builtins plus pure
// path components from std.path. Live predicates are asserted on both engines.

const v130FSSource = `import std.filesystem

func main() {
    string base = "__BASE__/fs"
    print(fs_mkdir(base) == 0)
    print(fs_is_dir(base))
    string f = base + "/a.txt"
    print(fs_write_file(f, "hello") == 0)
    print(fs_exists(f))
    print(fs_is_file(f))
    print(fs_stat_size(f) == 5)
    print(fs_stat_mtime(f) > 0)
    print(fs_copy(f, base + "/b.txt") == 0)
    print(fs_read_file(base + "/b.txt") == "hello")
    print(fs_move(base + "/b.txt", base + "/c.txt") == 0)
    print(fs_exists(base + "/c.txt"))
    print(fs_remove(base + "/c.txt") == 0)
    print(fs_remove(f) == 0)
    print(len(fs_cwd()) > 0)
    print(len(fs_temp_dir()) > 0)
    print(fs_basename("/a/b/c.txt") == "c.txt")
    print(fs_dirname("/a/b/c.txt") == "/a/b")
    print(fs_extension("/a/b/c.txt") == ".txt")
    print("ok")
}
`

func TestPhaseV130_PortableFilesystemBothEngines(t *testing.T) {
	bin := buildKarkain(t)
	base := filepath.ToSlash(t.TempDir())
	src := strings.ReplaceAll(v130FSSource, "__BASE__", base)
	want := []string{
		"1", "1", "1", "1", "1", "1", "1", "1", "1", "1",
		"1", "1", "1", "1", "1", "1", "1", "1", "ok",
	}
	for _, engine := range []string{"go", "kcc"} {
		dir := filepath.Join(repoRoot(t), ".karkain-dev", "v130-fs-"+engine)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
		file := filepath.Join(dir, "main.kark")
		if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
			t.Fatalf("write fixture: %v", err)
		}
		cmd := exec.Command(bin, "run", file, "--engine", engine)
		cmd.Dir = dir
		var out, errOut strings.Builder
		cmd.Stdout = &out
		cmd.Stderr = &errOut
		if err := cmd.Run(); err != nil {
			t.Fatalf("--engine %s failed: %v\nstdout: %s\nstderr: %s", engine, err, out.String(), errOut.String())
		}
		lines := strings.Split(strings.TrimRight(strings.ReplaceAll(out.String(), "\r\n", "\n"), "\n"), "\n")
		if len(lines) != len(want) {
			t.Fatalf("%s: got %d lines, want %d:\n%s", engine, len(lines), len(want), out.String())
		}
		for i, w := range want {
			if lines[i] != w {
				t.Errorf("%s: line %d = %q, want %q (full output:\n%s)", engine, i, lines[i], w, out.String())
			}
		}
	}
}

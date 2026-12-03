// Package stdlibpath locates the Karkain standard-library tree using one
// explicit policy shared by the Go front end and by the self-hosted engine's
// Go-side staging layer.
//
// Resolution never depends on the caller's current working directory alone:
// the search starts from an absolute form of the supplied directory. The
// canonical std.string module is the marker, so an unrelated directory named
// stdlib (for example examples/stdlib) is never mistaken for the real library.
//
// Order:
//  1. KARKAIN_STDLIB, when set and valid (explicit operator override);
//  2. ancestors of startDir (in-tree projects, including subdirectories);
//  3. stdlib adjacent to the running executable (installed layout).
package stdlibpath

import (
	"os"
	"path/filepath"
	"strings"
)

// EnvVar is the explicit standard-library location override.
const EnvVar = "KARKAIN_STDLIB"

// Find returns an absolute path to a valid stdlib tree, or "" when none is
// found. startDir may be relative; it is canonicalised before the walk.
func Find(startDir string) string {
	return find(startDir, "", false)
}

// FindFor resolves a stdlib root able to satisfy a specific module subpath
// (for example "collections" for "std.collections"). An project-local minimal
// stdlib is accepted when the requested module exists and does not declare its
// own func main; that last rule keeps the examples/stdlib demo from shadowing
// the real library.
func FindFor(startDir, sub string) string {
	return find(startDir, sub, true)
}

func find(startDir, sub string, acceptModule bool) string {
	if p := os.Getenv(EnvVar); p != "" {
		if abs, err := filepath.Abs(p); err == nil && validFor(abs, sub, acceptModule) {
			return abs
		}
	}
	if startDir != "" {
		if abs, err := filepath.Abs(startDir); err == nil {
			for dir := abs; ; {
				candidate := filepath.Join(dir, "stdlib")
				if validFor(candidate, sub, acceptModule) {
					return candidate
				}
				parent := filepath.Dir(dir)
				if parent == dir {
					break
				}
				dir = parent
			}
		}
	}
	if exe, err := os.Executable(); err == nil {
		if candidate := filepath.Join(filepath.Dir(exe), "stdlib"); validFor(candidate, sub, acceptModule) {
			return candidate
		}
	}
	return ""
}

// valid reports whether dir is a standard-library root. std.string is the
// canonical marker used by the self-hosted assembler as well.
func valid(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "string", "string.kark"))
	return err == nil && !info.IsDir()
}

func validFor(dir, sub string, acceptModule bool) bool {
	if valid(dir) {
		return true
	}
	if !acceptModule || sub == "" || strings.ContainsAny(sub, `/\`) {
		return false
	}
	moduleDir := filepath.Join(dir, sub)
	entries, err := os.ReadDir(moduleDir)
	if err != nil {
		return false
	}
	found := false
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".kark") {
			continue
		}
		data, rerr := os.ReadFile(filepath.Join(moduleDir, e.Name()))
		if rerr != nil {
			continue
		}
		if strings.Contains(string(data), "func main(") {
			return false
		}
		found = true
	}
	return found
}

package stdlibpath

import (
	"os"
	"path/filepath"
	"testing"
)

func writeMarker(t *testing.T, root string) {
	t.Helper()
	dir := filepath.Join(root, "string")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "string.kark"), []byte("func main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFind_AncestorAndMarker(t *testing.T) {
	base := t.TempDir()
	writeMarker(t, filepath.Join(base, "stdlib"))
	sub := filepath.Join(base, "examples", "02-algorithms")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvVar, "")
	got := Find(sub)
	want := filepath.Join(base, "stdlib")
	if got != want {
		t.Fatalf("Find(%q) = %q, want %q", sub, got, want)
	}

	// A demo directory named stdlib without the canonical string module must
	// never be adopted as the standard library.
	demo := t.TempDir()
	demoSub := filepath.Join(demo, "examples", "02-algorithms")
	if err := os.MkdirAll(filepath.Join(demo, "examples", "stdlib", "collections"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(demo, "examples", "stdlib", "collections", "main.kark"), []byte("func main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(demoSub, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := Find(demoSub); got != "" {
		t.Fatalf("Find adopted demo stdlib directory: %q", got)
	}
}

func TestFindFor_MinimalProjectStdlib(t *testing.T) {
	base := t.TempDir()
	moduleDir := filepath.Join(base, "stdlib", "core")
	if err := os.MkdirAll(moduleDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moduleDir, "core.kark"), []byte("func clamp() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvVar, "")
	sub := filepath.Join(base, "examples", "nested")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	got := FindFor(sub, "core")
	if got != filepath.Join(base, "stdlib") {
		t.Fatalf("FindFor(core) = %q, want %q", got, filepath.Join(base, "stdlib"))
	}

	// A demo module declaring its own main must not be adopted.
	demo := t.TempDir()
	demoModule := filepath.Join(demo, "examples", "stdlib", "collections")
	if err := os.MkdirAll(demoModule, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(demoModule, "main.kark"), []byte("func main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := FindFor(filepath.Join(demo, "examples", "02-algorithms"), "collections"); got != "" {
		t.Fatalf("FindFor adopted demo stdlib: %q", got)
	}
}

func TestFind_EnvOverride(t *testing.T) {
	base := t.TempDir()
	writeMarker(t, filepath.Join(base, "stdlib"))
	other := t.TempDir()
	t.Setenv(EnvVar, filepath.Join(base, "stdlib"))
	if got := Find(other); got != filepath.Join(base, "stdlib") {
		t.Fatalf("env override ignored: got %q", got)
	}
	t.Setenv(EnvVar, filepath.Join(base, "does-not-exist"))
	if got := Find(other); got != "" {
		t.Fatalf("invalid env override should not be adopted: %q", got)
	}
}

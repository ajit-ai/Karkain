package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"karkain/pkg/codegen"
	"karkain/pkg/native"
)

// TestPhaseV1237_CacheIdentityAndInvalidation is the pure half of the gate:
// the cache must be keyed by source, compiler identity and flags, and must
// refuse corrupt or unprovenanced entries. No compiler build is involved, so
// this runs even on hosts where a fresh kcc is too expensive.
func TestPhaseV1237_CacheIdentityAndInvalidation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("KARKAIN_KCC_CACHE_DIR", dir)
	t.Setenv("KARKAIN_KCC_CACHE", "")
	compilerA := filepath.Join(dir, "kccA.exe")
	compilerB := filepath.Join(dir, "kccB.exe")
	if err := os.WriteFile(compilerA, []byte("compiler A"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(compilerB, []byte("compiler B"), 0o644); err != nil {
		t.Fatal(err)
	}
	source := []byte("func main() { print(42) }\n")
	flags := []string{"c23", "-O0"}

	meta, err := kccCacheMetaFor("unit", "probe.kark", source, compilerA, flags)
	if err != nil {
		t.Fatal(err)
	}
	key := kccCacheKey(meta)
	artifact := []byte("linked-or-emitted artifact bytes")
	if err := kccCacheStore(key, meta, artifact, "kcc provenance line"); err != nil {
		t.Fatal(err)
	}

	got, attribution, ok := kccCacheLoad(key, meta, nil)
	if !ok || !bytes.Equal(got, artifact) || attribution != "kcc provenance line" {
		t.Fatalf("exact hit failed: ok=%v got=%q attribution=%q", ok, got, attribution)
	}
	_, _, metaPath := kccCachePaths(key)
	raw, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatal(err)
	}
	var after kccCacheMeta
	if err := json.Unmarshal(raw, &after); err != nil {
		t.Fatal(err)
	}
	if after.Hits != 1 {
		t.Errorf("hit count = %d, want 1", after.Hits)
	}

	// Source change is a miss.
	changedSource, _ := kccCacheMetaFor("unit", "probe.kark", []byte("func main() { print(43) }"), compilerA, flags)
	if _, _, ok := kccCacheLoad(kccCacheKey(changedSource), changedSource, nil); ok {
		t.Error("source change hit the cache")
	}
	// Compiler identity change is a miss.
	changedCompiler, _ := kccCacheMetaFor("unit", "probe.kark", source, compilerB, flags)
	if _, _, ok := kccCacheLoad(kccCacheKey(changedCompiler), changedCompiler, nil); ok {
		t.Error("compiler change hit the cache")
	}
	// Flag change is a miss.
	changedFlags, _ := kccCacheMetaFor("unit", "probe.kark", source, compilerA, []string{"c23", "-O2"})
	if _, _, ok := kccCacheLoad(kccCacheKey(changedFlags), changedFlags, nil); ok {
		t.Error("flag change hit the cache")
	}

	// Source basename is part of the image: kcc embeds it in runtime
	// diagnostics. Two gates can use identical source text with different file
	// names; they must not share a cache entry. This is the exact defect that
	// made TestPhaseD2_/array_index fail on CI after v1.2.37.
	changedBase, _ := kccCacheMetaFor("unit", "array_index.kark", source, compilerA, flags)
	if kccCacheKey(changedBase) == key {
		t.Error("source basename change did not change the cache key")
	}
	if _, _, ok := kccCacheLoad(kccCacheKey(changedBase), changedBase, nil); ok {
		t.Error("source basename change hit the cache")
	}

	// A corrupt artifact is a miss even with perfect metadata.
	_, artifactPath, _ := kccCachePaths(key)
	if err := os.WriteFile(artifactPath, []byte("corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := kccCacheLoad(key, meta, nil); ok {
		t.Error("corrupt artifact hit the cache")
	}
	if err := os.WriteFile(artifactPath, artifact, 0o644); err != nil {
		t.Fatal(err)
	}

	// A record without kcc provenance is a miss: no Go-emitted or anonymous
	// artifact can be mistaken for a kcc one.
	raw, _ = os.ReadFile(metaPath)
	var stripped kccCacheMeta
	if err := json.Unmarshal(raw, &stripped); err != nil {
		t.Fatal(err)
	}
	stripped.Provenance = "unknown"
	badMeta, _ := json.Marshal(stripped)
	if err := os.WriteFile(metaPath, badMeta, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := kccCacheLoad(key, meta, nil); ok {
		t.Error("unprovenanced record hit the cache")
	}
}

// TestPhaseV1237_BuildCacheReusesByteIdenticalArtifact drives the real kcc
// C23 path twice through an isolated cache. The second call must reuse the
// first executable byte-for-byte; no speed claim is made.
func TestPhaseV1237_BuildCacheReusesByteIdenticalArtifact(t *testing.T) {
	hasGCC(t)
	bin := phase95KCC(t)
	t.Setenv("KARKAIN_KCC", bin)
	cacheDir := filepath.Join(t.TempDir(), "cache")
	t.Setenv("KARKAIN_KCC_CACHE_DIR", cacheDir)
	t.Setenv("KARKAIN_KCC_CACHE", "")

	dir := t.TempDir()
	src := filepath.Join(dir, "hello.kark")
	if err := os.WriteFile(src, []byte("func main() { print(42) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := mustConfig(t)
	// The gate claims the "real kcc C23 path", but NewConfig() defaults to
	// "native" (codegen.go:42), so it had been exercising the native cache
	// while asserting a c23 cache note. Pin the target the comment names.
	cfg.Target = "c23"
	out1 := filepath.Join(dir, "first.exe")
	out2 := filepath.Join(dir, "second.exe")

	var log1, log2 bytes.Buffer
	if res := KCCBuildCommand(&log1, src, out1, cfg, true); res.ExitCode != ExitSuccess {
		t.Fatalf("first build failed: %d %s", res.ExitCode, res.Message)
	}
	if res := KCCBuildCommand(&log2, src, out2, cfg, true); res.ExitCode != ExitSuccess {
		t.Fatalf("second build failed: %d %s", res.ExitCode, res.Message)
	}
	if !strings.Contains(log2.String(), "reused cached kcc artifact (c23)") {
		t.Fatalf("second build did not report a cache hit:\n%s", log2.String())
	}
	b1, err := os.ReadFile(out1)
	if err != nil {
		t.Fatal(err)
	}
	b2, err := os.ReadFile(out2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b1, b2) {
		t.Errorf("cached executable differs: first=%d bytes second=%d bytes", len(b1), len(b2))
	}
}

// TestPhaseV1237_NativeCacheReusesValidatedImage checks the native half: a
// cached PE must still pass the oracle container validator and be byte-identical.
func TestPhaseV1237_NativeCacheReusesValidatedImage(t *testing.T) {
	hasGCC(t)
	bin := phase95KCC(t)
	t.Setenv("KARKAIN_KCC", bin)
	cacheDir := filepath.Join(t.TempDir(), "cache")
	t.Setenv("KARKAIN_KCC_CACHE_DIR", cacheDir)
	t.Setenv("KARKAIN_KCC_CACHE", "")

	dir := t.TempDir()
	src := filepath.Join(dir, "hello.kark")
	if err := os.WriteFile(src, []byte("func main() { print(42) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out1 := filepath.Join(dir, "first.exe")
	out2 := filepath.Join(dir, "second.exe")

	if res := KCCNativeBuildCommand(src, out1, codegen.Config{Target: NativeWindowsTarget}, false); res.ExitCode != ExitSuccess {
		t.Fatalf("first native build failed: %d %s", res.ExitCode, res.Message)
	}
	if res := KCCNativeBuildCommand(src, out2, codegen.Config{Target: NativeWindowsTarget}, false); res.ExitCode != ExitSuccess {
		t.Fatalf("second native build failed: %d %s", res.ExitCode, res.Message)
	}
	// KCCNativeBuildCommand prints verbose lines to stdout, not an io.Writer;
	// assert reuse through the persisted hit count instead of capturing stdout.
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	hitFound := false
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(cacheDir, e.Name(), "meta.json"))
		if err != nil {
			continue
		}
		var m kccCacheMeta
		if json.Unmarshal(raw, &m) != nil || m.Target != "native:"+NativeWindowsTarget {
			continue
		}
		if m.Hits >= 1 {
			hitFound = true
		}
	}
	if !hitFound {
		t.Error("native cache hit was not recorded in meta.json")
	}
	b1, err := os.ReadFile(out1)
	if err != nil {
		t.Fatal(err)
	}
	b2, err := os.ReadFile(out2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b1, b2) {
		t.Errorf("cached native image differs: first=%d bytes second=%d bytes", len(b1), len(b2))
	}
	if _, _, err := native.ParsePE(b2); err != nil {
		t.Errorf("cached image failed oracle validation: %v", err)
	}
}

package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TASK 2E — native ownership of incremental builds and the native artifact cache.
//
// The decision, identity, unit enumeration, cache I/O and in-process linking
// now live in src/compiler/kark_cli.kark (kcc kark-incremental and
// karkPublicBuild). Go supplies argv and maps [kark-exit]. These gates prove
// ownership through argv capture, exact identity fields, cache invalidation,
// failure recovery, clean-rebuild equivalence and PATH-shim independence.

func v130eCopyExample(t *testing.T, dir string) string {
	t.Helper()
	src := filepath.Join(repoRoot(t), "examples", "native_incremental")
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	var root string
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".kark") {
			continue
		}
		data, rerr := os.ReadFile(filepath.Join(src, e.Name()))
		if rerr != nil {
			t.Fatal(rerr)
		}
		dst := filepath.Join(dir, e.Name())
		if werr := os.WriteFile(dst, data, 0o644); werr != nil {
			t.Fatal(werr)
		}
		if e.Name() == "main.kark" {
			root = dst
		}
	}
	if root == "" {
		t.Fatal("examples/native_incremental/main.kark missing")
	}
	return root
}

func v130eIncArgs(root, exe, cache string) []string {
	return []string{"build", root, "--engine", "kcc", "--target", NativeHostTarget(),
		"--incremental", "--incremental-cache", cache, "-o", exe}
}

func v130eObjMetas(t *testing.T, cache string) map[string]kccObjectMeta {
	t.Helper()
	out := map[string]kccObjectMeta{}
	_ = filepath.Walk(filepath.Join(cache, "objects"), func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.Name() != "meta.json" {
			return nil
		}
		raw, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		var m kccObjectMeta
		if json.Unmarshal(raw, &m) == nil {
			out[m.SourceBase] = m
		}
		return nil
	})
	return out
}

func v130eRunImage(t *testing.T, exe, want string) {
	t.Helper()
	cmd := exec.Command(exe)
	var out, errB bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errB
	err := cmd.Run()
	if err != nil || strings.ReplaceAll(out.String(), "\r\n", "\n") != want {
		t.Fatalf("image stdout = %q exit %v stderr %q, want %q", out.String(), err, errB.String(), want)
	}
}

func TestPhaseV130E_IncrementalDriverOwnership(t *testing.T) {
	cliBin, _ := a1Prepare(t)
	shimDir, goLog, gccLog := v130RunShims(t)
	dir := t.TempDir()
	root := v130eCopyExample(t, dir)
	cache := filepath.Join(dir, "cache")
	exe := v1243ExeName(dir, "stub-app")
	argLog := filepath.Join(dir, "kcc-args.log")
	stub := v130dStubKCC(t, dir, argLog, "[kark-exit] 0")
	env := append(os.Environ(), "PATH="+shimDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"KARKAIN_ENGINE=kcc", "KARKAIN_KCC="+stub)

	out, code := v1241IncRun(t, cliBin, env, v130eIncArgs(root, exe, cache)...)
	if code != 0 {
		t.Fatalf("stub incremental build exit %d:\n%s", code, out)
	}
	args, err := os.ReadFile(argLog)
	if err != nil {
		t.Fatal(err)
	}
	argText := strings.ReplaceAll(string(args), "\r\n", "\n")
	for _, want := range []string{"kark-incremental", "--cache " + cache, "--target " + NativeHostTarget(), root} {
		if !strings.Contains(argText, want) {
			t.Errorf("kcc argv missing %q:\n%s", want, argText)
		}
	}
	g, _ := os.ReadFile(goLog)
	c, _ := os.ReadFile(gccLog)
	if len(g) != 0 || len(c) != 0 {
		t.Errorf("incremental transport invoked gcc/go: GO=%q GCC=%q", string(g), string(c))
	}
	// A stub verdict contains no image or object; Go must not invent any.
	if _, serr := os.Stat(exe); serr == nil {
		t.Error("Go wrote an image from a stub verdict")
	}
	if _, serr := os.Stat(filepath.Join(cache, "objects")); serr == nil {
		t.Error("Go created an object cache from a stub verdict")
	}
}

func TestPhaseV130E_IncrementalCacheIdentityInvalidationAndRebuild(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	dir := t.TempDir()
	root := v130eCopyExample(t, dir)
	cache := filepath.Join(dir, "cache")
	exe := v1243ExeName(dir, "app")
	env := append(os.Environ(), "KARKAIN_ENGINE=kcc", "KARKAIN_KCC="+kccBin)

	// 1. Cold build: every unit compiled, identity matches Go's SHA-256 of source.
	out, code := v1241IncRun(t, cliBin, env, v130eIncArgs(root, exe, cache)...)
	if code != 0 || !strings.Contains(out, "3 module(s), 3 compiled, 0 reused") {
		t.Fatalf("cold build exit %d:\n%s", code, out)
	}
	metas := v130eObjMetas(t, cache)
	if len(metas) != 3 {
		t.Fatalf("cached objects = %d, want 3", len(metas))
	}
	for name, m := range metas {
		if m.Schema != kccObjectSchema || m.Target != NativeHostTarget() {
			t.Errorf("%s metadata schema/target = %q/%q", name, m.Schema, m.Target)
		}
		want, rerr := os.ReadFile(filepath.Join(dir, name))
		if rerr != nil {
			t.Fatal(rerr)
		}
		if m.SourceSHA != sha256Hex(want) {
			t.Errorf("%s source_sha256 = %s, want %s", name, m.SourceSHA, sha256Hex(want))
		}
	}
	first, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	v130dValidate(t, first, NativeHostTarget())
	v130eRunImage(t, exe, "42\n")

	// 2. No-op rebuild: all objects reused, image byte-identical.
	out, code = v1241IncRun(t, cliBin, env, v130eIncArgs(root, exe, cache)...)
	if code != 0 || !strings.Contains(out, "0 compiled, 3 reused") {
		t.Fatalf("no-op build exit %d:\n%s", code, out)
	}
	again, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, again) {
		t.Fatal("unchanged rebuild produced a different image")
	}

	// 3. Compiler identity is part of the key: tampered compiler SHA forces a
	// rebuild of exactly that unit and restores valid metadata.
	mathMeta := filepath.Join(filepath.Dir(v1241IncObjects(t, cache)[0]), "meta.json")
	for _, p := range v1241IncObjects(t, cache) {
		mp := filepath.Join(filepath.Dir(p), "meta.json")
		raw, _ := os.ReadFile(mp)
		var m kccObjectMeta
		if json.Unmarshal(raw, &m) == nil && m.SourceBase == "math.kark" {
			mathMeta = mp
			break
		}
	}
	raw, err := os.ReadFile(mathMeta)
	if err != nil {
		t.Fatal(err)
	}
	var mm kccObjectMeta
	if err := json.Unmarshal(raw, &mm); err != nil {
		t.Fatal(err)
	}
	mm.CompilerSHA = strings.Repeat("0", 64)
	tampered, _ := json.Marshal(mm)
	if err := os.WriteFile(mathMeta, tampered, 0o644); err != nil {
		t.Fatal(err)
	}
	out, code = v1241IncRun(t, cliBin, env, v130eIncArgs(root, exe, cache)...)
	if code != 0 || !strings.Contains(out, "1 compiled, 2 reused") {
		t.Fatalf("compiler-invalidation build exit %d:\n%s", code, out)
	}
	v130eRunImage(t, exe, "42\n")

	// 4. Change ONE unit: exactly one object is recompiled.
	mathPath := filepath.Join(dir, "math.kark")
	if err := os.WriteFile(mathPath, []byte("func inc_answer() int {\n    return 50\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code = v1241IncRun(t, cliBin, env, v130eIncArgs(root, exe, cache)...)
	if code != 0 || !strings.Contains(out, "1 compiled, 2 reused") {
		t.Fatalf("changed-unit build exit %d:\n%s", code, out)
	}
	v130eRunImage(t, exe, "52\n")

	// 5. Corrupt cached object for the current math source: invalidated, recompiled.
	wantSHA := sha256Hex([]byte("func inc_answer() int {\n    return 50\n}\n"))
	var corrupt string
	for _, p := range v1241IncObjects(t, cache) {
		raw, rerr := os.ReadFile(filepath.Join(filepath.Dir(p), "meta.json"))
		if rerr != nil {
			continue
		}
		var m kccObjectMeta
		if json.Unmarshal(raw, &m) == nil && m.SourceSHA == wantSHA {
			corrupt = p
			break
		}
	}
	if corrupt == "" {
		t.Fatal("current math.kark object not found")
	}
	if err := os.WriteFile(corrupt, []byte("not a kobj"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code = v1241IncRun(t, cliBin, env, v130eIncArgs(root, exe, cache)...)
	if code != 0 || !strings.Contains(out, "invalidated") || !strings.Contains(out, "1 compiled") {
		t.Fatalf("corrupt-object rebuild exit %d:\n%s", code, out)
	}
	v130eRunImage(t, exe, "52\n")
	cleaned, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}

	// 6. Clean rebuild equivalence: remove cache, rebuild, compare image bytes.
	if err := os.RemoveAll(cache); err != nil {
		t.Fatal(err)
	}
	out, code = v1241IncRun(t, cliBin, env, v130eIncArgs(root, exe, cache)...)
	if code != 0 || !strings.Contains(out, "3 compiled") {
		t.Fatalf("clean rebuild exit %d:\n%s", code, out)
	}
	rebuilt, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(cleaned, rebuilt) {
		t.Fatal("clean rebuild produced a different image")
	}
	v130eRunImage(t, exe, "52\n")
}

func TestPhaseV130E_NativeFinalCacheOwnedByKark(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	src := filepath.Join(dir, "app.kark")
	if err := os.WriteFile(src, []byte("func main() {\n    print(42)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out1 := v1243ExeName(dir, "first")
	out2 := v1243ExeName(dir, "second")
	env := append(os.Environ(), "KARKAIN_ENGINE=kcc", "KARKAIN_KCC="+kccBin,
		"KARKAIN_KCC_CACHE=1", "KARKAIN_KCC_CACHE_DIR="+cache)

	for _, out := range []string{out1, out2} {
		o, code := v1241IncRun(t, cliBin, env, "build", src, "--target", NativeHostTarget(), "-o", out)
		if code != 0 || !strings.Contains(o, "[kcc] native request "+NativeHostTarget()) {
			t.Fatalf("native build %s exit %d:\n%s", out, code, o)
		}
	}
	entries := v130dCacheEntries(t, cache)
	if len(entries) != 1 {
		t.Fatalf("cache entries = %d, want 1: %+v", len(entries), entries)
	}
	m := entries[0]
	if m.Target != "native:"+NativeHostTarget() || m.Provenance != "kcc" || m.Hits != 1 {
		t.Fatalf("native cache metadata = %+v, want target native:%s provenance kcc hits 1", m, NativeHostTarget())
	}
	b1, err := os.ReadFile(out1)
	if err != nil {
		t.Fatal(err)
	}
	b2, err := os.ReadFile(out2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b1, b2) || m.ArtifactSHA != sha256Hex(b2) {
		t.Fatal("cached native artifact is not byte-identical / hash does not match")
	}
	v130dValidate(t, b2, NativeHostTarget())

	// Corrupt cached artifact: next build must not restore it.
	// kccCachePaths uses the process env root, while KARKAIN_KCC_CACHE_DIR was
	// set only on the child command, so join the isolated cache dir directly.
	artPath := filepath.Join(cache, kccCacheKey(&m), "artifact")
	if err := os.WriteFile(artPath, []byte("corrupt-image"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(out2); err != nil {
		t.Fatal(err)
	}
	o, code := v1241IncRun(t, cliBin, env, "build", src, "--target", NativeHostTarget(), "-o", out2)
	if code != 0 {
		t.Fatalf("rebuild after corrupt cache exit %d:\n%s", code, o)
	}
	v130dValidate(t, v130dMustRead(t, out2), NativeHostTarget())
	if bytes.Equal(v130dMustRead(t, out2), []byte("corrupt-image")) {
		t.Fatal("corrupt native artifact was restored")
	}

	// KARKAIN_KCC_CACHE=0 disables the native cache.
	offDir := filepath.Join(dir, "off-cache")
	offEnv := append(os.Environ(), "KARKAIN_ENGINE=kcc", "KARKAIN_KCC="+kccBin,
		"KARKAIN_KCC_CACHE=0", "KARKAIN_KCC_CACHE_DIR="+offDir)
	out3 := v1243ExeName(dir, "third")
	o, code = v1241IncRun(t, cliBin, offEnv, "build", src, "--target", NativeHostTarget(), "-o", out3)
	if code != 0 {
		t.Fatalf("cache-disabled build exit %d:\n%s", code, o)
	}
	offEntries, rerr := os.ReadDir(offDir)
	if rerr != nil && !os.IsNotExist(rerr) {
		t.Fatal(rerr)
	}
	if len(offEntries) != 0 {
		t.Fatalf("KARKAIN_KCC_CACHE=0 created %d cache entries", len(offEntries))
	}
}

func TestPhaseV130E_PathShimsAndCIWiring(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	shimDir, goLog, gccLog := v130RunShims(t)
	dir := t.TempDir()
	root := v130eCopyExample(t, dir)
	cache := filepath.Join(dir, "cache")
	exe := v1243ExeName(dir, "app")
	env := append(os.Environ(),
		"PATH="+shimDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"KARKAIN_ENGINE=kcc", "KARKAIN_KCC="+kccBin)

	_ = os.WriteFile(goLog, nil, 0o644)
	_ = os.WriteFile(gccLog, nil, 0o644)
	out, code := v1241IncRun(t, cliBin, env, v130eIncArgs(root, exe, cache)...)
	if code != 0 {
		t.Fatalf("native incremental build under shims exit %d:\n%s", code, out)
	}
	g, _ := os.ReadFile(goLog)
	c, _ := os.ReadFile(gccLog)
	if len(g) != 0 || len(c) != 0 {
		t.Fatalf("native incremental build invoked gcc/go: GO=%q GCC=%q", string(g), string(c))
	}
	v130eRunImage(t, exe, "42\n")

	// Positive control: the legacy C23 path must fire the same shims.
	_ = os.WriteFile(goLog, nil, 0o644)
	_ = os.WriteFile(gccLog, nil, 0o644)
	c23 := v1243ExeName(dir, "c23app")
	out, code = v1241IncRun(t, cliBin, env, "build", root, "--engine", "kcc", "--target", "c23", "-o", c23)
	if code != 0 {
		t.Fatalf("c23 control build exit %d:\n%s", code, out)
	}
	c, _ = os.ReadFile(gccLog)
	if len(c) == 0 {
		t.Fatal("PATH shim did not observe the C23 gcc link; an empty native log would prove nothing")
	}

	// CI wiring: dedicated step in both required jobs.
	ci, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(ci), "Run TASK 2E native incremental ownership gate") < 2 {
		t.Error("TASK 2E gate is not wired in both ci.yml jobs")
	}
	if runtime.GOOS == "windows" && !strings.Contains(string(ci), "shell: bash") {
		t.Error("ci.yml lost bash shell declaration")
	}
}

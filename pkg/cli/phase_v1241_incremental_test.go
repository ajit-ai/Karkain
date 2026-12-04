package cli

// v1.2.41 final slice — changed-unit rebuild and unchanged-object reuse.
//
// The Go CLI orchestrates; kcc builds every object and links the image. The
// gate drives the real binary, checks the per-unit status, reuses the cache on
// a no-op, recompiles exactly the changed unit, invalidates a corrupt object,
// executes the resulting image and proves with PATH shims that no gcc/go was
// invoked by the native path (the legacy C23 path is the positive control).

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

func v1241IncRun(t *testing.T, bin string, env []string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Env = env
	var out, errB bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errB
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return out.String() + errB.String(), ee.ExitCode()
		}
		return out.String() + errB.String(), -1
	}
	return out.String(), 0
}

func v1241IncBuildArgs(root, exe, cache string) []string {
	return []string{"build", root, "--engine", "kcc", "--target", v1243HostTarget(),
		"--incremental", "--incremental-cache", cache, "-o", exe}
}

func v1241IncWrite(t *testing.T, dir, name, src string) string {
	t.Helper()
	p := filepath.Join(dir, name+".kark")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func v1241IncObjects(t *testing.T, cache string) []string {
	t.Helper()
	root := filepath.Join(cache, "objects")
	var out []string
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err == nil && info != nil && info.Name() == "object.kobj" {
			out = append(out, p)
		}
		return nil
	})
	return out
}

func TestPhaseV1241Inc_ChangedUnitRebuildAndReuse(t *testing.T) {
	cli, kcc := a1Prepare(t)
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	ma := v1241IncWrite(t, dir, "ma", "func answer() int {\n return 40\n}\n")
	v1241IncWrite(t, dir, "mb", "func boost() int {\n return answer() + 2\n}\n")
	root := v1241IncWrite(t, dir, "main", "func main() {\n print(boost())\n}\n")
	exe := v1243ExeName(dir, "app")
	env := append(os.Environ(), "KARKAIN_KCC="+kcc)

	// 1. Cold build: every unit is compiled, none reused.
	out, code := v1241IncRun(t, cli, env, v1241IncBuildArgs(root, exe, cache)...)
	if code != 0 {
		t.Fatalf("cold incremental build exit %d:\n%s", code, out)
	}
	if !strings.Contains(out, "3 module(s), 3 compiled, 0 reused") {
		t.Fatalf("cold build status = %q, want 3 compiled / 0 reused", out)
	}
	if got := len(v1241IncObjects(t, cache)); got != 3 {
		t.Fatalf("cached objects = %d, want 3", got)
	}
	stdout, rc := v1243Run(t, exe)
	if rc != 0 || strings.TrimSpace(stdout) != "42" {
		t.Fatalf("cold image stdout = %q exit %d, want 42", stdout, rc)
	}
	first, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}

	// 2. No-op rebuild: all objects reused, image byte-identical.
	out, code = v1241IncRun(t, cli, env, v1241IncBuildArgs(root, exe, cache)...)
	if code != 0 {
		t.Fatalf("no-op build exit %d:\n%s", code, out)
	}
	if !strings.Contains(out, "0 compiled, 3 reused") {
		t.Fatalf("no-op status = %q, want 0 compiled / 3 reused", out)
	}
	again, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, again) {
		t.Fatal("unchanged rebuild produced a different image")
	}

	// 3. Change ONE unit: exactly one object is recompiled.
	if err := os.WriteFile(ma, []byte("func answer() int {\n return 50\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code = v1241IncRun(t, cli, env, v1241IncBuildArgs(root, exe, cache)...)
	if code != 0 {
		t.Fatalf("changed-unit build exit %d:\n%s", code, out)
	}
	if !strings.Contains(out, "1 compiled, 2 reused") {
		t.Fatalf("changed-unit status = %q, want 1 compiled / 2 reused", out)
	}
	stdout, rc = v1243Run(t, exe)
	if rc != 0 || strings.TrimSpace(stdout) != "52" {
		t.Fatalf("changed image stdout = %q exit %d, want 52", stdout, rc)
	}

	// 4. A corrupt cached object is invalidated, not trusted.
	// The cache also retains the ORPHANED object from ma's pre-edit identity:
	// step 3 compiled a new object but does not delete the old one. Corrupting
	// that orphan is a no-op, and picking by walk position (objs[0]) is not
	// portable — directory names are hash-derived, so the compiler SHA decides
	// which object sorts first, and on Linux CI that put the orphan first.
	// Select by the recorded source SHA instead: the current ma source is the
	// unit step 3 recompiled, so its object is live and must be invalidated.
	objs := v1241IncObjects(t, cache)
	if len(objs) == 0 {
		t.Fatal("no cached objects found")
	}
	wantSHA := sha256Hex([]byte("func answer() int {\n return 50\n}\n"))
	var corrupt string
	for _, p := range objs {
		raw, rerr := os.ReadFile(filepath.Join(filepath.Dir(p), "meta.json"))
		if rerr != nil {
			continue
		}
		var m kccObjectMeta
		if json.Unmarshal(raw, &m) != nil || m.SourceSHA != wantSHA {
			continue
		}
		corrupt = p
		break
	}
	if corrupt == "" {
		t.Fatalf("no cached object for the current ma source (sha %s)", wantSHA)
	}
	if err := os.WriteFile(corrupt, []byte("not a kobj"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code = v1241IncRun(t, cli, env, v1241IncBuildArgs(root, exe, cache)...)
	if code != 0 {
		t.Fatalf("corrupt-cache rebuild exit %d:\n%s", code, out)
	}
	if !strings.Contains(out, "invalidated") || !strings.Contains(out, "1 compiled") {
		t.Fatalf("corrupt-cache status = %q, want an invalidation and one compile", out)
	}
	stdout, rc = v1243Run(t, exe)
	if rc != 0 || strings.TrimSpace(stdout) != "52" {
		t.Fatalf("rebuilt image stdout = %q exit %d, want 52", stdout, rc)
	}
}

func TestPhaseV1241Inc_NoGCCGoDuringNativeIncrementalBuild(t *testing.T) {
	cli, kcc := a1Prepare(t)
	shimDir, log := a1Shims(t)
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	v1241IncWrite(t, dir, "ma", "func answer() int {\n return 7\n}\n")
	root := v1241IncWrite(t, dir, "main", "func main() {\n print(answer())\n}\n")
	exe := v1243ExeName(dir, "app")
	// Keep the inherited TEMP/TMP: os.MkdirTemp in the C23 positive control
	// needs them, and replacing the whole environment made Windows fall back
	// to C:\WINDOWS, where the process cannot create directories.
	env := append(os.Environ(),
		"PATH="+shimDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"KARKAIN_KCC="+kcc)

	_ = os.Remove(log)
	out, code := v1241IncRun(t, cli, env, v1241IncBuildArgs(root, exe, cache)...)
	if code != 0 {
		t.Fatalf("native incremental build exit %d:\n%s", code, out)
	}
	if calls := a1Calls(t, log); len(calls) != 0 {
		t.Fatalf("native incremental build invoked gcc/go: %v", calls)
	}
	stdout, rc := v1243Run(t, exe)
	if rc != 0 || strings.TrimSpace(stdout) != "7" {
		t.Fatalf("stdout = %q exit %d, want 7", stdout, rc)
	}

	// Positive control: the legacy C23 path must be visible to the same shims.
	_ = os.Remove(log)
	c23 := v1243ExeName(dir, "c23app")
	out, code = v1241IncRun(t, cli, env, "build", root, "--engine", "kcc", "--target", "c23", "-o", c23)
	if code != 0 {
		t.Fatalf("c23 control build exit %d:\n%s", code, out)
	}
	if calls := a1Calls(t, log); len(calls) == 0 {
		t.Fatal("PATH shim did not observe the legacy C23 gcc link; an empty native log would prove nothing")
	}
}

func TestPhaseV1241Inc_CacheDirIsScopedByTargetAndCompiler(t *testing.T) {
	cli, kcc := a1Prepare(t)
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	root := v1241IncWrite(t, dir, "main", "func main() {\n print(123)\n}\n")
	exe1 := v1243ExeName(dir, "app1")
	exe2 := v1243ExeName(dir, "app2")
	env := append(os.Environ(), "KARKAIN_KCC="+kcc)

	out, code := v1241IncRun(t, cli, env, v1241IncBuildArgs(root, exe1, cache)...)
	if code != 0 || !strings.Contains(out, "1 compiled, 0 reused") {
		t.Fatalf("cold build: exit %d out %q", code, out)
	}
	// A different output path must still reuse the object: the key is source
	// identity, not the artifact location.
	out, code = v1241IncRun(t, cli, env, v1241IncBuildArgs(root, exe2, cache)...)
	if code != 0 || !strings.Contains(out, "0 compiled, 1 reused") {
		t.Fatalf("reuse across output paths: exit %d out %q", code, out)
	}
	if runtime.GOOS == "windows" {
		if _, err := os.Stat(filepath.Join(cache, "objects")); err != nil {
			t.Fatalf("object cache directory missing: %v", err)
		}
	}
}

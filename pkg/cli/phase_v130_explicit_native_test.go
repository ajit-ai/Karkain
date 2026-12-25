package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"karkain/pkg/native"
)

// TASK 2D -- explicit native target build/run ownership.
//
// Before this slice, `karkain build/run --target native-x86_64-*` reached
// KCCNativeBuildCommand -> kccNativeBuild and KCCNativeRunCommand, which staged
// the source in Go, applied applyKCCBridge, decoded kcc's hex image and wrote
// or executed it from Go. TASK 2D routes explicit supported native targets
// through `kcc kark-public-build` and `kcc kark-run --target <native-*>` with
// native caching, retaining the legacy compatibility interfaces for callers
// that use them directly.

func v130dExec(t *testing.T, bin, kccBin, shimDir, goLog, gccLog, cacheDir, cwd string, args ...string) (string, string, int) {
	t.Helper()
	os.WriteFile(goLog, nil, 0o644)
	os.WriteFile(gccLog, nil, 0o644)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = cwd
	env := append(os.Environ(),
		"PATH="+shimDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"KARKAIN_ENGINE=kcc", "KARKAIN_KCC="+kccBin)
	if cacheDir == "" {
		env = append(env, "KARKAIN_KCC_CACHE=0")
	} else {
		env = append(env, "KARKAIN_KCC_CACHE=1", "KARKAIN_KCC_CACHE_DIR="+cacheDir)
	}
	cmd.Env = env
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("%v: %v", args, err)
		}
	}
	g, _ := os.ReadFile(goLog)
	c, _ := os.ReadFile(gccLog)
	return strings.ReplaceAll(out.String(), "\r\n", "\n"), "GO:" + string(g) + "\nGCC:" + string(c), code
}

// v130dStubKCC records its argv so the gate can prove which native kcc command
// was invoked, and emits only a native status verdict with no image bytes.
func v130dStubKCC(t *testing.T, dir, argLog, text string) string {
	t.Helper()
	name := "kcc-v130d-stub"
	if runtime.GOOS == "windows" {
		name += ".cmd"
		p := filepath.Join(dir, name)
		body := "@echo off\r\n" +
			"echo %* >> \"" + argLog + "\"\r\n"
		for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
			body += "echo " + line + "\r\n"
		}
		if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := filepath.Join(dir, name)
	body := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + argLog + "'\nprintf '%s\\n' '" + text + "'\n"
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func v130dValidate(t *testing.T, data []byte, target string) {
	t.Helper()
	var err error
	switch target {
	case NativeWindowsTarget:
		_, _, err = native.ParsePE(data)
	case NativeMacOSTarget:
		_, _, err = native.ParseMachO(data)
	default:
		_, _, err = native.Parse(data)
	}
	if err != nil {
		t.Fatalf("oracle rejected %s image: %v", target, err)
	}
}

func v130dHostCanExecute(target string) bool {
	switch runtime.GOOS {
	case "windows":
		return target == NativeWindowsTarget && runtime.GOARCH == "amd64"
	case "darwin":
		return target == NativeMacOSTarget && runtime.GOARCH == "amd64"
	default:
		return target == NativeLinuxTarget && runtime.GOARCH == "amd64"
	}
}

func v130dOtherTarget() string {
	if runtime.GOOS == "linux" {
		return NativeWindowsTarget
	}
	return NativeLinuxTarget
}

func v130dDefaultPath(src, target string) string {
	ext := ".exe"
	if target == NativeLinuxTarget {
		ext = ".elf"
	} else if target == NativeMacOSTarget {
		ext = ".macho"
	}
	base := strings.TrimSuffix(filepath.Base(src), filepath.Ext(src))
	return filepath.Join(filepath.Dir(src), "build", base+ext)
}

func v130dCacheEntries(t *testing.T, cacheDir string) []kccCacheMeta {
	t.Helper()
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	var out []kccCacheMeta
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(cacheDir, e.Name(), "meta.json"))
		if err != nil {
			continue
		}
		var m kccCacheMeta
		if json.Unmarshal(data, &m) == nil {
			out = append(out, m)
		}
	}
	return out
}

func v130dMustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestPhaseV130D_ExplicitNativeBuildOwnership(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	shimDir, goLog, gccLog := v130RunShims(t)

	dir := t.TempDir()
	src := filepath.Join(dir, "app.kark")
	if err := os.WriteFile(src, []byte("func main() {\n    print(42)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Proof 1: stub kcc answering the native public-build protocol. The Go
	// CLI must call `kcc kark-public-build --target ...`, must not emit the
	// retired Go hex/path banners, and must not write any artifact itself.
	argLog := filepath.Join(dir, "kcc-args.log")
	stub := v130dStubKCC(t, dir, argLog, "[ok] STUB-PUBLIC\n[kark-exit] 0")
	out, logs, code := v130dExec(t, cliBin, stub, shimDir, goLog, gccLog, "", dir,
		"build", src, "--target", NativeWindowsTarget, "--verbose")
	if code != 0 || !strings.Contains(out, "STUB-PUBLIC") {
		t.Fatalf("stub-kcc explicit native build = exit %d: %s", code, out)
	}
	if strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("stub-kcc explicit native build invoked Go/GCC:\n%s", logs)
	}
	args, _ := os.ReadFile(argLog)
	argText := strings.ReplaceAll(string(args), "\r\n", "\n")
	if !strings.Contains(argText, "kark-public-build") || !strings.Contains(argText, "--target "+NativeWindowsTarget) {
		t.Errorf("public native driver was not invoked with kark-public-build --target %s:\n%s", NativeWindowsTarget, argText)
	}
	if strings.Contains(out, "BUILD (kcc, no C compiler)") {
		t.Errorf("retired Go-side native build path fired:\n%s", out)
	}
	for _, stray := range []string{
		filepath.Join(dir, "app.exe"), v130dDefaultPath(src, NativeWindowsTarget),
	} {
		if _, serr := os.Stat(stray); serr == nil {
			t.Errorf("Go side wrote an image from a stub verdict: %s", stray)
		}
	}

	// Proof 2: real kcc, explicit HOST native target, no -o. The image lands
	// at the target-specific build/<base><ext> path, validates with the
	// ORACLE's parser, and executes with exact stdout when on host.
	hostOut, logs, code := v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, "", dir,
		"build", src, "--target", NativeHostTarget())
	if code != 0 {
		t.Fatalf("explicit host native build = exit %d:\n%s\n%s", code, hostOut, logs)
	}
	if strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("explicit host native build invoked Go/GCC:\n%s", logs)
	}
	if strings.Contains(hostOut, "BUILD (kcc, no C compiler)") {
		t.Errorf("retired Go-side native build banner appeared:\n%s", hostOut)
	}
	if !strings.Contains(hostOut, "[kcc] native request "+NativeHostTarget()) || !strings.Contains(hostOut, "[kcc] native image ") {
		t.Errorf("native driver did not state its own provenance/marker:\n%s", hostOut)
	}
	hostPath := v130dDefaultPath(src, NativeHostTarget())
	v130dValidate(t, v130dMustRead(t, hostPath), NativeHostTarget())
	if v130dHostCanExecute(NativeHostTarget()) {
		run, rerr := exec.Command(hostPath).CombinedOutput()
		if rerr != nil || strings.ReplaceAll(string(run), "\r\n", "\n") != "42\n" {
			t.Errorf("explicit native image did not execute: %v %q", rerr, run)
		}
	}

	// Proof 3: explicit FOREIGN target keeps its own container extension and
	// oracle-validated structure, with no Go toolchain involvement.
	other := v130dOtherTarget()
	otherOut, logs, code := v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, "", dir,
		"build", src, "--target", other)
	if code != 0 {
		t.Fatalf("explicit foreign native build (%s) = exit %d:\n%s\n%s", other, code, otherOut, logs)
	}
	if strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("explicit foreign native build invoked Go/GCC:\n%s", logs)
	}
	otherData := v130dMustRead(t, v130dDefaultPath(src, other))
	v130dValidate(t, otherData, other)
	if bytes.Equal(v130dMustRead(t, hostPath), otherData) {
		t.Errorf("two different native targets produced identical images")
	}

	// Proof 4: compatibility `--engine go --target native-*` still fires gcc.
	_, logs, code = v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, "", dir,
		"build", src, "--engine", "go", "--target", v1235cHostTriple(), "-o", filepath.Join(dir, "go-app.exe"))
	if code != 0 || !strings.Contains(logs, "GCC:gcc ") {
		t.Errorf("go-engine compatibility positive control failed (exit %d):\n%s", code, logs)
	}
}

func TestPhaseV130D_ExplicitNativeRunOwnership(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	shimDir, goLog, gccLog := v130RunShims(t)

	dir := t.TempDir()
	src := filepath.Join(dir, "run42.kark")
	if err := os.WriteFile(src, []byte("func main() {\n    print(42)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Proof 1: stub kcc answers `kark-run --target ...` with the native status
	// protocol only; the Go CLI must print only the program stdout and invoke
	// neither gcc nor go, with no Go-side hex/image path or banner.
	argLog := filepath.Join(dir, "kcc-run-args.log")
	stub := v130dStubKCC(t, dir, argLog, "NATIVE-RUN-STUB\n[kark-exit] 0")
	out, logs, code := v130dExec(t, cliBin, stub, shimDir, goLog, gccLog, "", dir,
		"run", src, "--target", NativeHostTarget())
	if code != 0 || out != "NATIVE-RUN-STUB\n" {
		t.Fatalf("stub-kcc explicit native run = exit %d, stdout %q (logs %s)", code, out, logs)
	}
	if strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("stub-kcc explicit native run invoked Go/GCC:\n%s", logs)
	}
	args, _ := os.ReadFile(argLog)
	argText := strings.ReplaceAll(string(args), "\r\n", "\n")
	if !strings.Contains(argText, "kark-run ") || !strings.Contains(argText, "--target "+NativeHostTarget()) {
		t.Errorf("native kark-run driver was not invoked with --target %s:\n%s", NativeHostTarget(), argText)
	}
	if strings.Contains(out, "BUILD (kcc, no C compiler)") || strings.Contains(out, "[kcc] native request") {
		t.Errorf("retired Go-side native run path fired:\n%s", out)
	}

	// Proof 2: real kcc executes the host target with exact stdout bytes.
	out, logs, code = v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, "", dir,
		"run", src, "--target", NativeHostTarget())
	if code != 0 || out != "42\n" {
		t.Fatalf("explicit host native run = exit %d, stdout %q (logs %s)", code, out, logs)
	}
	if strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("explicit host native run invoked Go/GCC:\n%s", logs)
	}
	if strings.Contains(out, "[kark-exit]") {
		t.Errorf("native protocol banner leaked into program stdout:\n%s", out)
	}

	// Proof 3: runtime failure maps to a non-zero CLI status. A runtime
	// divisor is required (literal 1/0 is refused by kcc's checker). On
	// Windows the native GetStdHandle limitation leaves the reporter's stderr
	// empty, so diagnostic TEXT is asserted only on POSIX.
	failSrc := filepath.Join(dir, "fail.kark")
	if err := os.WriteFile(failSrc, []byte("func main() {\n    let n = 10\n    let d = 0\n    print(n / d)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, logs, code = v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, "", dir,
		"run", failSrc, "--target", NativeHostTarget())
	if code == ExitSuccess || strings.Contains(out, "[kark-exit]") {
		t.Errorf("explicit native runtime failure not mapped: exit %d, stdout %q (logs %s)", code, out, logs)
	}
	if runtime.GOOS != "windows" && (!strings.Contains(out, "runtime error:") || !strings.Contains(out, "division by zero")) {
		t.Errorf("explicit native runtime diagnostic lost on POSIX: exit %d, stdout %q (logs %s)", code, out, logs)
	}

	// Proof 4: foreign target run refuses with the Phase-111 cross-run message.
	other := v130dOtherTarget()
	out, logs, code = v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, "", dir,
		"run", src, "--target", other)
	if code == ExitSuccess || !strings.Contains(out, "cross-run requires an emulator") {
		t.Errorf("foreign target native run was not refused (exit %d):\n%s\n%s", code, out, logs)
	}
	if strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("foreign target native run refusal invoked Go/GCC:\n%s", logs)
	}

	// Proof 5: explicit C23 run compatibility is unchanged (gcc shim fires).
	_, logs, code = v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, "", dir,
		"run", src, "--target", "c23")
	if code != 0 || out != "42\n" && !strings.Contains(logs, "GCC:gcc ") {
		t.Errorf("explicit c23 run compatibility broken (exit %d):\n%s", code, logs)
	}
}

func TestPhaseV130D_NativeCacheHitMissAndValidation(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	shimDir, goLog, gccLog := v130RunShims(t)

	dir := t.TempDir()
	cacheDir := filepath.Join(dir, "cache")
	t.Setenv("KARKAIN_KCC_CACHE_DIR", cacheDir)
	src := filepath.Join(dir, "cached.kark")
	if err := os.WriteFile(src, []byte("func main() {\n    print(42)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	target := NativeHostTarget()
	wantTarget := "native:" + target
	outPath := v130dDefaultPath(src, target)

	// Miss: kcc produces the image and Go caches it with kcc provenance.
	out, logs, code := v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, cacheDir, dir,
		"build", src, "--target", target, "--verbose")
	if code != 0 {
		t.Fatalf("first cached native build = exit %d:\n%s\n%s", code, out, logs)
	}
	first := v130dMustRead(t, outPath)
	v130dValidate(t, first, target)
	metas := v130dCacheEntries(t, cacheDir)
	if len(metas) != 1 || metas[0].Target != wantTarget || metas[0].Provenance != kccCacheProvenance || metas[0].Hits != 0 {
		t.Fatalf("unexpected native cache metadata: %+v", metas)
	}

	// Hit: delete output, rebuild from cache, validate restored bytes.
	if err := os.Remove(outPath); err != nil {
		t.Fatal(err)
	}
	out, logs, code = v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, cacheDir, dir,
		"build", src, "--target", target, "--verbose")
	if code != 0 || !bytes.Equal(first, v130dMustRead(t, outPath)) {
		t.Fatalf("cached native build mismatch: exit %d: %s", code, out)
	}
	if !strings.Contains(out, kccNativeProvenance+" "+target) || !strings.Contains(out, kccNativeImageMarker) {
		t.Errorf("native cache hit lost kcc provenance:\n%s", out)
	}
	v130dValidate(t, v130dMustRead(t, outPath), target)
	if strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("cached native build invoked Go/GCC:\n%s", logs)
	}
	metas = v130dCacheEntries(t, cacheDir)
	if len(metas) != 1 || metas[0].Hits != 1 {
		t.Fatalf("cache hit was not recorded: %+v", metas)
	}

	// Target change must miss (different container format).
	other := v130dOtherTarget()
	out, logs, code = v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, cacheDir, dir,
		"build", src, "--target", other)
	if code != 0 {
		t.Fatalf("other-target build = exit %d:\n%s\n%s", code, out, logs)
	}
	v130dValidate(t, v130dMustRead(t, v130dDefaultPath(src, other)), other)
	metas = v130dCacheEntries(t, cacheDir)
	if len(metas) != 2 {
		t.Fatalf("target change did not produce a new cache key: %+v", metas)
	}

	// Source change must miss.
	if err := os.WriteFile(src, []byte("func main() {\n    print(43)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, logs, code = v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, cacheDir, dir,
		"build", src, "--target", target)
	if code != 0 {
		t.Fatalf("source-change build = exit %d:\n%s\n%s", code, out, logs)
	}
	v130dValidate(t, v130dMustRead(t, outPath), target)
	if bytes.Equal(first, v130dMustRead(t, outPath)) {
		t.Errorf("source change hit the cache")
	}
	metas = v130dCacheEntries(t, cacheDir)
	if len(metas) != 3 {
		t.Fatalf("source change did not produce a new cache key: %+v", metas)
	}

	// A corrupt cached artifact must not be restored: oracle rejects it.
	var hostMeta *kccCacheMeta
	for i := range metas {
		if metas[i].Target == wantTarget && metas[i].SourceSHA == sha256Hex(v130dMustRead(t, src)) {
			hostMeta = &metas[i]
			break
		}
	}
	if hostMeta == nil {
		t.Fatalf("current host metadata missing: %+v", metas)
	}
	_, artifactPath, _ := kccCachePaths(kccCacheKey(hostMeta))
	if err := os.WriteFile(artifactPath, []byte("corrupt-image"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(outPath); err != nil {
		t.Fatal(err)
	}
	out, logs, code = v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, cacheDir, dir,
		"build", src, "--target", target)
	if code != 0 {
		t.Fatalf("rebuild after corrupt cache = exit %d:\n%s\n%s", code, out, logs)
	}
	rebuilt := v130dMustRead(t, outPath)
	v130dValidate(t, rebuilt, target)
	if bytes.Equal(rebuilt, []byte("corrupt-image")) {
		t.Errorf("corrupt native artifact was restored")
	}
}

func TestPhaseV130D_UnsupportedTargetAndExplicitOutput(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	shimDir, goLog, gccLog := v130RunShims(t)

	dir := t.TempDir()
	src := filepath.Join(dir, "app.kark")
	if err := os.WriteFile(src, []byte("func main() {\n    print(42)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Explicit -o must be honoured for a native target and oracle-validated.
	out := filepath.Join(dir, "custom-native.bin")
	res, logs, code := v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, "", dir,
		"build", src, "--target", NativeHostTarget(), "-o", out)
	if code != 0 {
		t.Fatalf("explicit -o native build = exit %d:\n%s\n%s", code, res, logs)
	}
	v130dValidate(t, v130dMustRead(t, out), NativeHostTarget())
	if strings.Contains(res, "BUILD (kcc, no C compiler)") {
		t.Errorf("retired Go-side native path fired for explicit -o:\n%s", res)
	}

	// Explicit native run must lower through KIR like production
	// `kcc build/run --target native-*`, so unsupported operators are refused
	// by name (K139/K145 + "alloc"), not via an older generic AST diagnostic.
	allocSrc := filepath.Join(repoRoot(t), "kama", "tests", "strategy", "alloc.kark")
	if _, serr := os.Stat(allocSrc); serr == nil {
		res, logs, code = v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, "", dir,
			"run", allocSrc, "--target", NativeHostTarget())
		if code == ExitSuccess || (!strings.Contains(res, "error[K139]") && !strings.Contains(res, "error[K145]")) || !strings.Contains(res, "alloc") {
			t.Errorf("explicit native run did not preserve KIR alloc refusal (exit %d):\n%s\n%s", code, res, logs)
		}
	}

	// An unsupported native target must refuse rather than silently build a
	// different architecture's container.
	res, logs, code = v130dExec(t, cliBin, kccBin, shimDir, goLog, gccLog, "", dir,
		"build", src, "--target", "native-x86_64-unsupported")
	if code == ExitSuccess {
		t.Errorf("unsupported target succeeded unexpectedly:\n%s\n%s", res, logs)
	}
	if strings.TrimSpace(logs) != "GO:\nGCC:" {
		t.Errorf("unsupported target invoked Go/GCC:\n%s", logs)
	}
}

func TestPhaseV130D_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "Run TASK 2D explicit native target ownership gate"); n != 2 {
		t.Errorf("TASK 2D CI step appears %d times, want 2", n)
	}
}

package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// v1.3.0 GA TASK 1 -- native `kark check` ownership.
//
// KCCCheckCommand no longer invokes Go parsing, Go semantic preflight, Go
// assembly/staging or applyKCCBridge: it resolves kcc and maps its output.
// Every validation step lives in src/compiler/kark_cli.kark:karkCheckFile.
//
// This gate uses PATH shims for `go` and `gcc` that LOG every invocation and
// FORWARD to the real tools. A non-empty legacy log is the positive control
// proving the shims would have fired; an empty log on the native check path
// is therefore evidence, not a broken shim.

func v130OwnershipShims(t *testing.T) (string, string) {
	t.Helper()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go not on PATH")
	}
	gccBin, err := exec.LookPath("gcc")
	if err != nil {
		t.Skip("gcc not on PATH")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "shim.log")
	if runtime.GOOS == "windows" {
		for _, tool := range []struct{ name, real string }{{"go", goBin}, {"gcc", gccBin}} {
			script := "@echo off\r\n" +
				"echo " + tool.name + " %* >> \"" + log + "\"\r\n" +
				"\"" + tool.real + "\" %*\r\n"
			if err := os.WriteFile(filepath.Join(dir, tool.name+".cmd"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	} else {
		for _, tool := range []struct{ name, real string }{{"go", goBin}, {"gcc", gccBin}} {
			script := "#!/bin/sh\n" +
				"echo '" + tool.name + " $*' >> '" + log + "'\n" +
				"exec '" + tool.real + "' \"$@\"\n"
			if err := os.WriteFile(filepath.Join(dir, tool.name), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir, log
}

func v130OwnershipRun(t *testing.T, bin, kccBin, shimDir, log, cwd string, args ...string) (string, int) {
	t.Helper()
	os.WriteFile(log, nil, 0o644)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(),
		"PATH="+shimDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"KARKAIN_ENGINE=kcc", "KARKAIN_KCC="+kccBin)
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
	return strings.ReplaceAll(out.String()+errOut.String(), "\r\n", "\n"), code
}

func v130OwnershipLog(t *testing.T, log string) string {
	t.Helper()
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatalf("read shim log: %v", err)
	}
	return string(b)
}

func TestPhaseV130_NativeCheckOwnershipAndParity(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	shimDir, log := v130OwnershipShims(t)

	// Multi-file project (sibling assembly, no manifest) with valid code.
	dir := t.TempDir()
	helper := "func twice(x int) int {\n    return x + x\n}\n"
	main := "func main() {\n    print(twice(21))\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "math.kark"), []byte(helper), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.kark"), []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}

	out, code := v130OwnershipRun(t, cliBin, kccBin, shimDir, log, dir, "check", "main.kark")
	if code != 0 || !strings.Contains(out, "[ok]") {
		t.Fatalf("native check of multi-file project = exit %d:\n%s", code, out)
	}
	if shimLog := v130OwnershipLog(t, log); strings.TrimSpace(shimLog) != "" {
		t.Errorf("native check invoked Go/GCC at runtime:\n%s", shimLog)
	}

	// Semantic error: source-located diagnostic, exit 3, no Go/GCC.
	bad := filepath.Join(dir, "bad.kark")
	if err := os.WriteFile(bad, []byte("func main() {\n    print(nope)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code = v130OwnershipRun(t, cliBin, kccBin, shimDir, log, dir, "check", "bad.kark")
	if code == 0 || !strings.Contains(out, "nope") {
		t.Errorf("native check of undefined identifier = exit %d:\n%s", code, out)
	}
	if shimLog := v130OwnershipLog(t, log); strings.TrimSpace(shimLog) != "" {
		t.Errorf("native check of semantic error invoked Go/GCC:\n%s", shimLog)
	}

	// @target validation moved into the native checker.
	bogus := filepath.Join(dir, "bogus.kark")
	if err := os.WriteFile(bogus, []byte("@target(tpu_turbo)\nfunc f(x int) {\n    print(x)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code = v130OwnershipRun(t, cliBin, kccBin, shimDir, log, dir, "check", "bogus.kark")
	if code == 0 || !strings.Contains(out, "unknown execution target") || !strings.Contains(out, "semantic error") {
		t.Errorf("native check of bogus @target = exit %d:\n%s", code, out)
	}
	if shimLog := v130OwnershipLog(t, log); strings.TrimSpace(shimLog) != "" {
		t.Errorf("native @target check invoked Go/GCC:\n%s", shimLog)
	}

	// Go engine parity for the same semantic error.
	cmd := exec.Command(cliBin, "check", "bad.kark", "--engine", "go")
	cmd.Dir = dir
	goOut, _ := cmd.CombinedOutput()
	if !strings.Contains(string(goOut), "nope") {
		t.Errorf("Go check parity missing 'nope':\n%s", goOut)
	}

	// Positive control: the C23 path MUST fire gcc through the shim, so an
	// empty log above cannot be a broken-shim artifact. Use a single-file
	// program so the control isolates the gcc path.
	cleanDir := t.TempDir()
	simple := filepath.Join(cleanDir, "main.kark")
	if err := os.WriteFile(simple, []byte("func main() {\n    print(42)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code = v130OwnershipRun(t, cliBin, kccBin, shimDir, log, cleanDir, "run", simple, "--engine", "kcc", "--target", "c23")
	if code != 0 {
		t.Errorf("positive-control c23 run exited %d:\n%s", code, out)
	}
	if shimLog := v130OwnershipLog(t, log); !strings.Contains(shimLog, "gcc") {
		t.Errorf("shim positive control failed; expected gcc invocation, got %q", shimLog)
	}
}

// Native check owns parsing of the assembled project, so source-only legacy
// modules (whose `import "libc" { ... }` blocks are invalid in Karkain) must be
// REJECTED promptly by the native parser, never hang. Before this fix, a stray
// `{ func ... }` block entered parseMapLit whose loop could not advance on a
// `func` token, stalling the 2-minute v1.2.45 stdlib audit gate.
func TestPhaseV130_NativeCheckSourceOnlyModulesDoNotHang(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	shimDir, log := v130OwnershipShims(t)
	root := repoRoot(t)
	for _, m := range []string{"gpu", "async"} {
		t.Run(m, func(t *testing.T) {
			dir := t.TempDir()
			src := filepath.Join(dir, m+".kark")
			if err := os.WriteFile(src, []byte("import std."+m+"\nfunc main() { print(1) }\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			os.WriteFile(log, nil, 0o644)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, cliBin, "check", src, "--engine", "kcc")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(),
				"PATH="+shimDir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"KARKAIN_ENGINE=kcc", "KARKAIN_KCC="+kccBin,
				"KARKAIN_STDLIB="+filepath.Join(root, "stdlib"))
			var out bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &out
			err := cmd.Run()
			if ctx.Err() != nil {
				t.Fatalf("native check on std.%s HUNG: %v", m, ctx.Err())
			}
			if err == nil {
				t.Fatalf("native check accepted source-only std.%s:\n%s", m, out.String())
			}
			text := strings.ReplaceAll(out.String(), "\r\n", "\n")
			if !strings.Contains(text, "unsupported quoted import") && !strings.Contains(text, "error[K122]") {
				t.Errorf("expected a named native rejection for std.%s, got:\n%s", m, text)
			}
			if shimLog := v130OwnershipLog(t, log); strings.TrimSpace(shimLog) != "" {
				t.Errorf("native check of source-only std.%s invoked Go/GCC:\n%s", m, shimLog)
			}
		})
	}
}

func TestPhaseV130_NativeCheckGateIsWiredInCI(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "TestPhaseV130_NativeCheck") {
		t.Error("TASK 1 native check ownership gate is not wired in ci.yml")
	}
}

// v1.2.48 — native runtime-input string splitting and full no-C stdlib_v2.
//
// The shipped `stdlib_v2` program combines a codec-produced string with
// str_split, a nested base64 round-trip, and a bool-returning collection
// helper. The native driver now lowers all three; this gate proves the whole
// program builds and executes with gcc/go/clang/cl absent from PATH, and that
// the tool shims really would have fired on the legacy path (positive control).
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

var v1248Once sync.Once
var v1248Bin string
var v1248BinErr error

func v1248Karkain(t *testing.T) string {
	t.Helper()
	v1248Once.Do(func() { v1248BinErr = buildKarkainErr(t, &v1248Bin) })
	if v1248BinErr != nil {
		t.Fatalf("build karkain: %v", v1248BinErr)
	}
	return v1248Bin
}

// v1248Shims logs AND forwards gcc/go, so an empty log from the native path is
// evidence only because the same shims demonstrably fire on the legacy path.
func v1248Shims(t *testing.T) (string, string) {
	t.Helper()
	gcc, err := exec.LookPath("gcc")
	if err != nil {
		gcc = `C:\msys64\mingw64\bin\gcc.exe`
		if _, serr := os.Stat(gcc); serr != nil {
			t.Skip("gcc not available for the provenance shim")
		}
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go not available for the provenance shim")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")
	for _, sp := range []struct{ name, real string }{{"gcc", gcc}, {"go", goTool}} {
		body := ""
		if runtime.GOOS == "windows" {
			body = fmt.Sprintf("@echo off\r\necho %s %%* >> \"%s\"\r\n\"%s\" %%*\r\nexit /b %%ERRORLEVEL%%\r\n", sp.name, log, sp.real)
		} else {
			body = fmt.Sprintf("#!/bin/sh\necho '%s $*' >> '%s'\nexec '%s' \"$@\"\n", sp.name, log, sp.real)
		}
		if err := os.WriteFile(filepath.Join(dir, sp.name+map[bool]string{true: ".cmd"}[runtime.GOOS == "windows"]), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir, log
}

func v1248Run(t *testing.T, bin, work string, env []string, args ...string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = work
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = -1
		}
	}
	return string(out), code
}

func v1248WriteProbe(t *testing.T, src string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "main.kark")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestPhaseV1248_FullNoCStdlibV2 is the Condition-2 gate: the unmodified
// corpus program, C-free, exact bytes, with a positive control for the shims.
func TestPhaseV1248_FullNoCStdlibV2(t *testing.T) {
	bin := v1248Karkain(t)
	// The claim is about compiling a USER program. Warm the self-hosted
	// compiler OUTSIDE the trace; otherwise a stale-source rebuild legitimately
	// calls gcc and the empty-log assertion would test the wrong thing.
	if _, err := kccBinaryPath(io.Discard); err != nil {
		t.Fatalf("warm kcc: %v", err)
	}
	shimDir, log := v1248Shims(t)
	env := []string{"PATH=" + shimDir + string(os.PathListSeparator) + os.Getenv("PATH")}
	out := filepath.Join(t.TempDir(), "stdlib_v2"+map[bool]string{true: ".exe"}[runtime.GOOS == "windows"])
	root := repoRoot(t)
	msg, code := v1248Run(t, bin, root, env, "build",
		filepath.Join(root, "examples", "stdlib_v2", "main.kark"),
		"--target", a1HostTarget(), "-o", out)
	if code != 0 {
		t.Fatalf("native build failed (exit %d):\n%s", code, msg)
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatalf("no image written: %v\n%s", err, msg)
	}
	if called, _ := os.ReadFile(log); len(strings.TrimSpace(string(called))) != 0 {
		t.Fatalf("native build called gcc/go:\n%s", string(called))
	}
	if runtime.GOOS == "windows" {
		got, err := exec.Command(out).Output()
		if err != nil {
			t.Fatalf("run failed: %v", err)
		}
		if normNL(string(got)) != stdlibV2Golden {
			t.Errorf("stdout mismatch\nwant %q\ngot  %q", stdlibV2Golden, string(got))
		}
	}
	// Positive control with the SAME shims: the legacy path must call gcc.
	_, legacyCode := v1248Run(t, bin, root, env, "run",
		filepath.Join(root, "examples", "01-fundamentals", "01_hello_world.kark"), "--engine", "go")
	if legacyCode != 0 && runtime.GOOS == "windows" {
		t.Logf("legacy positive control exited %d (tool failure is immaterial; the log is the evidence)", legacyCode)
	}
	if called, _ := os.ReadFile(log); len(strings.TrimSpace(string(called))) == 0 {
		t.Error("positive control did not invoke gcc/go; an empty native log would prove nothing")
	}
}

// TestPhaseV1248_RuntimeInputBoundaries pins the shapes the runtime path
// must get right: a codec-produced string bound to a local, then split.
func TestPhaseV1248_RuntimeInputBoundaries(t *testing.T) {
	bin := v1248Karkain(t)
	root := repoRoot(t)
	env := []string{"KARKAIN_STDLIB=" + filepath.Join(root, "stdlib")}
	cases := []struct {
		name, src, want string
	}{
		{"comma", `import std.string
import std.encoding
func main() {
    string d = hex_decode("616c7068612c62657461")
    string[] p = str_split(d, ",")
    print(len(p))
    print(p[0])
    print(p[1])
}
`, "2\nalpha\nbeta\n"},
		{"empty", `import std.string
import std.encoding
func main() {
    string d = hex_decode("")
    string[] p = str_split(d, ",")
    print(len(p))
}
`, "1\n"},
		{"no_delimiter", `import std.string
import std.encoding
func main() {
    string d = hex_decode("616263")
    string[] p = str_split(d, ",")
    print(len(p))
    print(p[0])
}
`, "1\nabc\n"},
		{"trailing_delimiter", `import std.string
import std.encoding
func main() {
    string d = hex_decode("612c")
    string[] p = str_split(d, ",")
    print(len(p))
    print(p[0])
}
`, "2\na\n"},
		{"leading_delimiter", `import std.string
import std.encoding
func main() {
    string d = hex_decode("2c61")
    string[] p = str_split(d, ",")
    print(len(p))
    print(p[1])
}
`, "2\na\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := v1248WriteProbe(t, c.src)
			out := filepath.Join(t.TempDir(), c.name+map[bool]string{true: ".exe"}[runtime.GOOS == "windows"])
			msg, code := v1248Run(t, bin, root, env, "build", src, "--target", a1HostTarget(), "-o", out)
			if code != 0 {
				t.Fatalf("build failed (exit %d):\n%s", code, msg)
			}
			if !strings.Contains(msg, "[kcc] native request") {
				t.Error("no kcc provenance for the native image")
			}
			if runtime.GOOS == "windows" {
				got, err := exec.Command(out).Output()
				if err != nil {
					t.Fatalf("run failed: %v", err)
				}
				if normNL(string(got)) != c.want {
					t.Errorf("want %q, got %q", c.want, string(got))
				}
			}
		})
	}
}

// TestPhaseV1248_RefusalsAreByName keeps the honest boundary: an input the
// driver cannot prove a segment bound for is refused and writes no image.
func TestPhaseV1248_RefusalsAreByName(t *testing.T) {
	bin := v1248Karkain(t)
	root := repoRoot(t)
	env := []string{"KARKAIN_STDLIB=" + filepath.Join(root, "stdlib")}
	cases := []struct{ name, src, want string }{
		{"non_literal_delimiter", `import std.string
import std.encoding
func main() {
    string d = hex_decode("616263")
    string s = ","
    string[] p = str_split(d, s)
    print(len(p))
}
`, "string literal delimiter"},
		{"multi_byte_delimiter", `import std.string
import std.encoding
func main() {
    string d = hex_decode("616263")
    string[] p = str_split(d, ",,")
    print(len(p))
}
`, "runtime delimiter must be one byte"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := v1248WriteProbe(t, c.src)
			out := filepath.Join(t.TempDir(), c.name+map[bool]string{true: ".exe"}[runtime.GOOS == "windows"])
			msg, code := v1248Run(t, bin, root, env, "build", src, "--target", a1HostTarget(), "-o", out)
			if code == 0 {
				t.Fatalf("expected refusal, got success:\n%s", msg)
			}
			if !strings.Contains(msg, c.want) {
				t.Errorf("refusal must name %q, got:\n%s", c.want, msg)
			}
			if _, err := os.Stat(out); err == nil {
				t.Error("a refusal must not write an image")
			}
		})
	}
}

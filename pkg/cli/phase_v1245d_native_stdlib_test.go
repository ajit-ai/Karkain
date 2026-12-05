// Package cli — v1.2.45 package 4: native stdlib runtime (bounded shim).
//
// Measured baseline: importing std.encoding or std.crypto natively was refused
// because the thin stdlib wrappers return strings and the native driver rejects
// string returns from user functions. The native backend already owns the
// codec helpers, so this slice rewrites the four shimmable wrapper calls to
// those helpers and skips the wrapper bodies. Unsupported wrappers refuse by
// name. This is a bounded subset, NOT full stdlib_v2 native parity.
package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func v1245dSrc(t *testing.T, name, body string) string {
	t.Helper()
	return v1244Source(t, name, body)
}

func v1245dRun(t *testing.T, cli, kcc, shimDir, target, path string) (string, string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, cli, "run", path, "--engine", "kcc", "--target", target)
	env := os.Environ()
	if shimDir != "" {
		env = append(env, "PATH="+shimDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	cmd.Env = append(env, "KARKAIN_KCC="+kcc)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("could not start CLI: %v", err)
		}
	}
	if ctx.Err() != nil {
		t.Fatalf("run timed out: %s", path)
	}
	return stdout.String(), stderr.String(), code
}

func v1245dClearLog(t *testing.T, log string) {
	t.Helper()
	_ = os.WriteFile(log, []byte{}, 0o644)
}

func v1245dReadLog(t *testing.T, log string) string {
	t.Helper()
	data, err := os.ReadFile(log)
	if err != nil {
		return ""
	}
	return string(data)
}

func TestPhaseV1245D_NativeStdlibShimExecutes(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	shimDir, shimLog := a1Shims(t)
	host := a1HostTarget()
	cases := []struct {
		name, body, want string
	}{
		{"hex_decode", "import std.encoding\nfunc main() { print(hex_decode(\"616263\")) }\n", "abc\n"},
		{"base64_encode", "import std.encoding\nfunc main() { print(base64_encode(\"foo\")) }\n", "Zm9v\n"},
		{"sha256", "import std.crypto\nfunc main() { print(sha256(\"abc\")) }\n", "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad\n"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1245dSrc(t, tc.name, tc.body)
			v1245dClearLog(t, shimLog)
			out, errOut, code := v1245dRun(t, cli, kcc, shimDir, host, path)
			if code != 0 || v1244Norm(out) != tc.want {
				t.Fatalf("native exit %d stdout %q want %q stderr %q", code, out, tc.want, errOut)
			}
			if traced := v1245dReadLog(t, shimLog); strings.TrimSpace(traced) != "" {
				t.Errorf("native stdlib build invoked gcc/go:\n%s", traced)
			}
			// The C23 path is the positive control: its shim log MUST be
			// non-empty, otherwise the empty native log proves nothing.
			v1245dClearLog(t, shimLog)
			c23, c23err, c23code := v1245dRun(t, cli, kcc, shimDir, "c23", path)
			if c23code != 0 || v1244Norm(c23) != tc.want {
				t.Errorf("C23 exit %d stdout %q want %q stderr %q", c23code, c23, tc.want, c23err)
			}
			if traced := v1245dReadLog(t, shimLog); strings.TrimSpace(traced) == "" {
				t.Error("C23 positive control left an empty gcc/go shim log")
			}
		})
	}
}

func TestPhaseV1245D_UnsupportedWrappersRefusedByName(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		name, body, want string
	}{
		{"hex_encode", "import std.encoding\nfunc main() { print(hex_encode(\"abc\")) }\n", "hex_encode"},
		{"sha512", "import std.crypto\nfunc main() { print(sha512(\"abc\")) }\n", "sha512"},
		{"utf8_valid", "import std.encoding\nfunc main() { print(utf8_valid(\"abc\")) }\n", "utf8_valid"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1245dSrc(t, tc.name, tc.body)
			out, errOut, code := v1245dRun(t, cli, kcc, "", a1HostTarget(), path)
			if code == 0 {
				t.Errorf("native build accepted unsupported wrapper %s", tc.name)
			}
			if combined := out + "\n" + errOut; !strings.Contains(combined, tc.want) {
				t.Errorf("refusal does not name %s: %q", tc.want, combined)
			}
		})
	}
}

func TestPhaseV1245D_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.2.45 native stdlib shim gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.45 native stdlib shim gate'")
	}
}

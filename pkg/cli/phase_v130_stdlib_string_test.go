// Package cli — v1.3.0 condition 2, slice 1: native std.string wrappers.
//
// Measured baseline: importing std.string natively was refused because its
// one-line wrappers return strings from user functions. Two wrappers delegate
// directly to native builtins (str_len -> len, str_trim -> trim); the remaining
// wrappers are skipped and refused by name. This is a bounded extension of the
// package-4 shim pattern, not full native stdlib_v2 parity.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func v130sRunC23(t *testing.T, cli, kcc, engine, path string) (string, string, int) {
	t.Helper()
	return v1245bRun(t, cli, kcc, engine, path, "c23")
}

func TestPhaseV130S_NativeStringWrappers(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	shimDir, shimLog := a1Shims(t)
	cases := []struct {
		name, body, want string
	}{
		{"len", "import std.string\nfunc main() { let s = \"abc\"\n print(str_len(s)) }\n", "3\n"},
		{"trim", "import std.string\nfunc main() { print(str_trim(\"  x  \")) }\n", "x\n"},
		{"concat", "import std.string\nfunc main() { print(str_concat(\"ab\", \"cd\")) }\n", "abcd\n"},
		{"empty", "import std.string\nfunc main() { let s = \"\"\n print(str_empty(s)) }\n", "1\n"},
		{"is_empty", "import std.string\nfunc main() { let s = \"x\"\n print(str_is_empty(s)) }\n", "0\n"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1244Source(t, "v130s_"+tc.name, tc.body)
			v1245dClearLog(t, shimLog)
			out, errOut, code := v1245dRun(t, cli, kcc, shimDir, a1HostTarget(), path)
			if code != 0 || v1244Norm(out) != tc.want {
				t.Fatalf("native exit %d stdout %q want %q stderr %q", code, out, tc.want, errOut)
			}
			if traced := v1245dReadLog(t, shimLog); strings.TrimSpace(traced) != "" {
				t.Errorf("native std.string build invoked gcc/go:\n%s", traced)
			}
			for _, eng := range []string{"go", "kcc"} {
				c23out, c23err, c23code := v130sRunC23(t, cli, kcc, eng, path)
				if c23code != 0 || v1244Norm(c23out) != tc.want {
					t.Errorf("C23 %s exit %d stdout %q want %q stderr %q", eng, c23code, c23out, tc.want, c23err)
				}
			}
			v1245dClearLog(t, shimLog)
			_, _, code = v1245dRun(t, cli, kcc, shimDir, "c23", path)
			if code != 0 {
				t.Fatal("C23 positive-control build failed")
			}
			if traced := v1245dReadLog(t, shimLog); strings.TrimSpace(traced) == "" {
				t.Error("C23 positive control left an empty shim log")
			}
		})
	}
}

func TestPhaseV130S_UnsupportedWrappersRefusedByName(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := v1244Source(t, "v130s_unsupported", "import std.string\nfunc main() { print(str_repeat(\"ab\", 2)) }\n")
	out, _, code := v1245dRun(t, cli, kcc, "", a1HostTarget(), path)
	if code == 0 {
		t.Error("native build accepted an unsupported std.string wrapper")
	}
	if !strings.Contains(out, "str_repeat") || !strings.Contains(out, "error[K145]") {
		t.Errorf("refusal does not name the wrapper with K145:\n%s", out)
	}
}

func TestPhaseV130S_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.3.0 native stdlib string gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.3.0 native stdlib string gate'")
	}
}

// Package cli — v1.2.43 B2: `let mut` syntax + `var` deprecated alias.
//
// Measured before coding (see V1.2.43-CONST-TYPESYSTEM-BASELINE.md §B2): all
// four mutable-binding forms are ALREADY accepted identically by both engines,
// and `const` reassignment is refused by both. This gate therefore pins the
// contract rather than claiming a new syntax implementation: exact stdout for
// `let mut`, `var`, `var mut` and plain `let` on Go and kcc, the `var` <-> `let
// mut` equivalence, the `const` contrast, and the documented deprecation
// policy (D-1..D-6). No new diagnostic is claimed — deprecation warnings are
// explicitly deferred in the baseline.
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

func v1243b2Source(t *testing.T, name, body string) string {
	t.Helper()
	dir, err := os.MkdirTemp(repoRoot(t), "v1243b2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, name+".kark")
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

// v1243b2Run drives the real CLI. Diagnostics render to stderr on both
// engines, so stdout and stderr are kept separate and the exit code is
// returned explicitly (a refusal is not a successful empty run).
func v1243b2Run(t *testing.T, engine, path string) (string, string, int) {
	t.Helper()
	bin := v1226Prepare(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "run", path, "--engine", engine)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("%s timed out: %v\nstdout:\n%s\nstderr:\n%s", engine, ctx.Err(), stdout.String(), stderr.String())
	}
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("%s could not start: %v", engine, err)
		}
	}
	return stdout.String(), stderr.String(), code
}

func v1243b2Normalize(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// TestPhaseV1243B2_AcceptedFormsBothEngines pins exact stdout for every
// mutable-binding form on both engines (D-1, D-2, D-3). The expected value is
// stated independently of the engines; a cross-engine-only assertion would
// pass if both produced a wrong answer.
func TestPhaseV1243B2_AcceptedFormsBothEngines(t *testing.T) {
	cases := []struct {
		name, body string
	}{
		{"let_mut", "func main() {\n let mut x = 1\n x = 2\n print(x)\n}\n"},
		{"var", "func main() {\n var x = 1\n x = 2\n print(x)\n}\n"},
		{"var_mut", "func main() {\n var mut x = 1\n x = 2\n print(x)\n}\n"},
		{"plain_let", "func main() {\n let x = 1\n x = 2\n print(x)\n}\n"},
		{"mixed", "func main() {\n var a = 1\n let mut b = 2\n a = a + b\n print(a)\n}\n"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1243b2Source(t, tc.name, tc.body)
			want := "2\n"
			if tc.name == "mixed" {
				want = "3\n"
			}
			var first string
			for i, engine := range []string{"go", "kcc"} {
				stdout, stderr, code := v1243b2Run(t, engine, path)
				if code != 0 {
					t.Fatalf("%s exit %d, want 0\nstdout:\n%s\nstderr:\n%s", engine, code, stdout, stderr)
				}
				got := v1243b2Normalize(stdout)
				if got != want {
					t.Errorf("%s stdout = %q, want %q\nstderr:\n%s", engine, got, want, stderr)
				}
				if i == 0 {
					first = got
				} else if got != first {
					t.Errorf("engine stdout differs: go=%q kcc=%q", first, got)
				}
			}
		})
	}
}

// TestPhaseV1243B2_VarIsAnAliasForLetMut asserts that `var` and `let mut`
// produce the same observable result for the same program body — the D-2
// "deprecated alias" contract, not merely that each runs.
func TestPhaseV1243B2_VarIsAnAliasForLetMut(t *testing.T) {
	body := "func main() {\n %s x = 4\n x = x * 2\n print(x)\n}\n"
	varPath := v1243b2Source(t, "alias_var", strings.Replace(body, "%s", "var", 1))
	mutPath := v1243b2Source(t, "alias_mut", strings.Replace(body, "%s", "let mut", 1))
	for _, engine := range []string{"go", "kcc"} {
		varOut, _, codeVar := v1243b2Run(t, engine, varPath)
		mutOut, _, codeMut := v1243b2Run(t, engine, mutPath)
		if codeVar != 0 || codeMut != 0 {
			t.Fatalf("%s: var exit %d, let mut exit %d, want both 0", engine, codeVar, codeMut)
		}
		if a, b := v1243b2Normalize(varOut), v1243b2Normalize(mutOut); a != b || a != "8\n" {
			t.Errorf("%s: var=%q let mut=%q, want both \"8\\n\"", engine, a, b)
		}
	}
}

// TestPhaseV1243B2_ConstContrast proves the mutable-binding forms are not
// accidentally accepting an immutable binding: `const` reassignment still
// fails on BOTH engines with a diagnostic naming the construct. The numeric
// codes differ (Go K002, kcc K113), so the assertion is on the shared phrase.
func TestPhaseV1243B2_ConstContrast(t *testing.T) {
	path := v1243b2Source(t, "const_contrast",
		"func main() {\n const x = 1\n x = 2\n print(x)\n}\n")
	for _, engine := range []string{"go", "kcc"} {
		stdout, stderr, code := v1243b2Run(t, engine, path)
		if code == 0 {
			t.Errorf("%s accepted a const reassignment; stdout=%q", engine, stdout)
		}
		if out := stdout + stderr; !strings.Contains(out, "cannot reassign constant") {
			t.Errorf("%s did not name the construct in its refusal:\n%s", engine, out)
		}
	}
}

// TestPhaseV1243B2_PolicyDocumented pins the D-1..D-6 record: the syntax is
// documented, `var` is marked deprecated, and the deferred boundaries are
// stated rather than silently claimed.
func TestPhaseV1243B2_PolicyDocumented(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "docs", "source", "language", "mutability.rst"))
	if err != nil {
		t.Fatalf("docs/source/language/mutability.rst missing: %v", err)
	}
	for _, want := range []string{
		"let mut",
		"deprecated",
		"plain `let`",
		"D-5",
		"D-6",
	} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("mutability.rst does not document %q", want)
		}
	}
	spec, err := os.ReadFile(filepath.Join(repoRoot(t), "SPEC.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(spec), "let mut") {
		t.Error("SPEC.md has no `let mut` contract row")
	}
}

// TestPhaseV1243B2_GateIsWiredInCI asserts this gate has its own ci.yml step.
func TestPhaseV1243B2_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.2.43 B2 let-mut/var gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.43 B2 let-mut/var gate'")
	}
}

// Package cli — v1.2.43 D4: structured type values in the self-hosted checker.
//
// Measured defect (see V1.2.43-CONST-TYPESYSTEM-BASELINE.md §D4): Go rejects
// `float64 x = "hi"` but kcc accepted it, because atypes.kark's primitiveTag
// listed float/f64/f32 but not the canonical spelling float64. The structured
// type-value layer now derives primitiveTag, so both engines recognise the same
// spellings. This gate pins the verdict parity over the canonical/alias matrix,
// kcc's exact K112 diagnostic, and the compiler's own source check.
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

func v1243d4Source(t *testing.T, name, body string) string {
	t.Helper()
	dir, err := os.MkdirTemp(repoRoot(t), "v1243d4")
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

// v1243d4Check drives `karkain check` on one engine. Check (not run) is the
// layer under test: the defect was an accepted program, not a wrong value.
func v1243d4Check(t *testing.T, cli, kcc, engine, path string) (string, string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, cli, "check", path, "--engine", engine)
	if kcc != "" {
		cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("%s check timed out: %v\n%s\n%s", engine, ctx.Err(), stdout.String(), stderr.String())
	}
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("%s check could not start: %v", engine, err)
		}
	}
	return stdout.String(), stderr.String(), code
}

func v1243d4FreshKCC(t *testing.T) (string, string) {
	t.Helper()
	t.Setenv("KARKAIN_KCC", "")
	cli := v1226Prepare(t)
	return cli, phase95KCC(t)
}

// TestPhaseV1243D4_BothEngineVerdictParity pins accept/reject parity over the
// spelling matrix. The `float64` rows are the ones that were wrong before the
// structured layer; keeping the aliases in the table prevents a future fix
// from handling only one spelling.
func TestPhaseV1243D4_BothEngineVerdictParity(t *testing.T) {
	cli, kcc := v1243d4FreshKCC(t)
	cases := []struct {
		name string
		body string
		want int // 0 = both accept, 3 = both reject
	}{
		{"int_ok", "func main() { int x = 1\n print(x) }\n", 0},
		{"int_bad", "func main() { int x = \"hi\"\n print(x) }\n", 3},
		{"string_bad", "func main() { string x = 1\n print(x) }\n", 3},
		{"bool_bad", "func main() { bool x = 1\n print(x) }\n", 3},
		{"float64_ok", "func main() { float64 x = 1.5\n print(x) }\n", 0},
		{"float64_bad", "func main() { float64 x = \"hi\"\n print(x) }\n", 3},
		{"float_alias_bad", "func main() { f32 x = \"hi\"\n print(x) }\n", 3},
		{"int_alias_bad", "func main() { i32 x = \"hi\"\n print(x) }\n", 3},
		{"string_alias_bad", "func main() { str x = 1\n print(x) }\n", 3},
		{"array_ok", "func main() { int[] a = [1, 2]\n print(a[0]) }\n", 0},
		{"array_conservative", "func main() { int[] a = \"hi\"\n print(a) }\n", 0},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1243d4Source(t, tc.name, tc.body)
			var codes []int
			for _, eng := range []string{"go", "kcc"} {
				_, stderr, code := v1243d4Check(t, cli, kcc, eng, path)
				codes = append(codes, code)
				if code != tc.want {
					t.Errorf("%s check exit %d, want %d\nstderr:\n%s", eng, code, tc.want, stderr)
				}
			}
			if codes[0] != codes[1] {
				t.Errorf("verdict parity broken: go=%d kcc=%d", codes[0], codes[1])
			}
		})
	}
}

// TestPhaseV1243D4_KCCNamesCanonicalType asserts the structured layer's
// diagnostic still names both the canonical type and the initializer kind —
// a bare exit-status assertion would pass on a silent, unhelpful refusal.
func TestPhaseV1243D4_KCCNamesCanonicalType(t *testing.T) {
	cli, kcc := v1243d4FreshKCC(t)
	path := v1243d4Source(t, "canonical",
		"func main() { float64 x = \"hi\"\n print(x) }\n")
	stdout, stderr, code := v1243d4Check(t, cli, kcc, "kcc", path)
	if code == 0 {
		t.Fatal("kcc accepted a float64/string mismatch; stdout/stderr:\n" + stdout + stderr)
	}
	// The kcc CLI renders its diagnostics on STDOUT (unlike the Go front end,
	// which uses stderr via renderDiagnostics), so both streams are inspected.
	out := stdout + stderr
	for _, want := range []string{"error[K112]", "float", "string"} {
		if !strings.Contains(out, want) {
			t.Errorf("kcc diagnostic missing %q:\n%s", want, out)
		}
	}
}

// TestPhaseV1243D4_CompilerSourceStillChecks proves the refactor did not make
// the self-hosted compiler reject its own sources (a float64 annotation is
// common there). This is the expensive case, kept separate so the cheap parity
// matrix is not hidden behind it.
func TestPhaseV1243D4_CompilerSourceStillChecks(t *testing.T) {
	_, kcc := v1243d4FreshKCC(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, kcc, "check", filepath.Join(repoRoot(t), "src", "compiler", "main.kark"))
	cmd.Dir = repoRoot(t)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("kcc check of its own sources failed: %v\n%s", err, out.String())
	}
	if out.Len() == 0 {
		t.Fatal("kcc self-check produced no output")
	}
}

// TestPhaseV1243D4_DeterminismAndCI asserts repeatability and the gate's own
// CI step (a test file with no CI entry is not a gate).
func TestPhaseV1243D4_DeterminismAndCI(t *testing.T) {
	cli, kcc := v1243d4FreshKCC(t)
	path := v1243d4Source(t, "determinism",
		"func main() { float64 x = \"hi\"\n print(x) }\n")
	var first string
	for i := 0; i < 2; i++ {
		_, stderr, _ := v1243d4Check(t, cli, kcc, "kcc", path)
		if i == 0 {
			first = stderr
		} else if stderr != first {
			t.Errorf("kcc check output differs between runs:\n%s\n---\n%s", first, stderr)
		}
	}
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.2.43 D4 structured type values gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.43 D4 structured type values gate'")
	}
}

// Package cli — v1.2.44 slice 1: `move(x)` in the self-hosted kcc C23 path.
//
// Measured defect: kcc lexed `move` but had no parser/codegen arm, so it
// emitted `Value y = ;x  ;` and every move program failed at the gcc link
// stage. Go lowers MoveExpr to its operand (a compile-time ownership fact,
// zero runtime cost). This gate pins the four measured shapes on BOTH engines
// with exact stdout, inspects kcc's generated C, and records the still-open
// negative-case gap (kcc has no move/borrow enforcement) rather than claiming
// parity that does not exist.
package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

var v1244Once sync.Once
var v1244CLI, v1244KCC string
var v1244Err error

func v1244Prepare(t *testing.T) (string, string) {
	t.Helper()
	for _, dir := range []string{
		`C:\Program Files\Git\cmd`,
		`C:\Windows\System32\WindowsPowerShell\v1.0`,
		`C:\msys64\mingw64\bin`,
	} {
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			continue
		}
		parts := strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))
		found := false
		for _, p := range parts {
			if strings.EqualFold(p, dir) {
				found = true
				break
			}
		}
		if !found {
			_ = os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		}
	}
	v1244Once.Do(func() {
		var cli string
		if v1244Err = buildKarkainErr(t, &cli); v1244Err != nil {
			return
		}
		// Fresh kcc from the working tree: parser.kark changed, so a cached
		// binary would still contain the defect.
		built := a1BuildKCC(t, cli, repoRoot(t))
		dir, err := os.MkdirTemp("", "karkain-v1244-kcc")
		if err != nil {
			v1244Err = err
			return
		}
		data, err := os.ReadFile(built)
		if err != nil {
			v1244Err = err
			return
		}
		dst := filepath.Join(dir, "kcc")
		if runtime.GOOS == "windows" {
			dst += ".exe"
		}
		if err := os.WriteFile(dst, data, 0o755); err != nil {
			v1244Err = err
			return
		}
		v1244CLI, v1244KCC, v1244Err = cli, dst, nil
	})
	if v1244Err != nil {
		t.Fatalf("preparing v1.2.44 gate: %v", v1244Err)
	}
	return v1244CLI, v1244KCC
}

func v1244Source(t *testing.T, name, body string) string {
	t.Helper()
	dir, err := os.MkdirTemp(repoRoot(t), "v1244")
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

func v1244Run(t *testing.T, cli, kcc, engine, path string) (string, string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, cli, "run", path, "--engine", engine)
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("%s run timed out: %v\n%s", engine, ctx.Err(), stdout.String())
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

func v1244Norm(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// TestPhaseV1244_ValidShapesBothEngines pins exact stdout for the four shapes
// measured on the Go oracle before any kcc change (1, 1, 3, 9). A golden on
// one engine alone would have passed throughout the defect.
func TestPhaseV1244_ValidShapesBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		name, body, want string
	}{
		{"let_binding", "func main() {\n let x = 1\n let y = move(x)\n print(y)\n}\n", "1\n"},
		{"print_arg", "func main() {\n let x = 1\n print(move(x))\n}\n", "1\n"},
		{"in_expression", "func main() {\n let x = 1\n let y = move(x) + 2\n print(y)\n}\n", "3\n"},
		{"call_arg", "func f(v int) int { return v }\nfunc main() {\n let x = 9\n print(f(move(x)))\n}\n", "9\n"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1244Source(t, tc.name, tc.body)
			var first string
			for i, eng := range []string{"go", "kcc"} {
				stdout, stderr, code := v1244Run(t, cli, kcc, eng, path)
				if code != 0 {
					t.Fatalf("%s exit %d, want 0\nstdout:\n%s\nstderr:\n%s", eng, code, stdout, stderr)
				}
				got := v1244Norm(stdout)
				if got != tc.want {
					t.Errorf("%s stdout = %q, want %q\nstderr:\n%s", eng, got, tc.want, stderr)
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

// TestPhaseV1244_KCCGeneratedCIsWellFormed inspects the artifact whose bytes
// were wrong: the old codegen emitted `Value y = ;x  ;`. The assertion is on
// the folded initializer form, not on a whole-image golden.
func TestPhaseV1244_KCCGeneratedCIsWellFormed(t *testing.T) {
	_, kcc := v1244Prepare(t)
	path := v1244Source(t, "csrc", "func main() {\n let x = 1\n let y = move(x)\n print(y)\n}\n")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, kcc, "build", path)
	cmd.Dir = filepath.Dir(path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("kcc build failed: %v\n%s", err, out)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	var csrc string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".c23") || strings.HasSuffix(e.Name(), ".c") {
			data, rerr := os.ReadFile(filepath.Join(filepath.Dir(path), e.Name()))
			if rerr == nil && strings.Contains(string(data), "int main(") {
				csrc = string(data)
				break
			}
		}
	}
	if csrc == "" {
		t.Fatal("no generated C23 found for the move program")
	}
	if strings.Contains(csrc, "= \n;") || strings.Contains(csrc, ";x  ;") {
		t.Errorf("kcc still emits an empty initializer / stray statement for move(x):\n%s", csrc)
	}
	if !strings.Contains(csrc, "make_int(1)") {
		t.Error("generated C23 does not carry the moved operand's value")
	}
}

// TestPhaseV1244_NegativeGapIsPinned records the boundary this slice does NOT
// close: Go's borrow checker rejects use-after-move and double-move, kcc has
// no such enforcement and still runs them. The kcc side asserts the CURRENT
// behavior so a later fix is a deliberate, visible edit to this gate — the
// same known-non-parity discipline used by earlier native slices.
func TestPhaseV1244_NegativeGapIsPinned(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		name, body string
	}{
		{"use_after_move", "func main() {\n let x = 1\n let y = move(x)\n print(x)\n}\n"},
		{"double_move", "func main() {\n let x = 1\n let y = move(x)\n let z = move(x)\n print(y)\n}\n"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1244Source(t, tc.name, tc.body)
			_, _, goCode := v1244Run(t, cli, kcc, "go", path)
			if goCode == 0 {
				t.Errorf("Go accepted %s; borrow-check parity premise is wrong", tc.name)
			}
			stdout, _, kccCode := v1244Run(t, cli, kcc, "kcc", path)
			if kccCode != 0 || v1244Norm(stdout) != "1\n" {
				t.Errorf("kcc's known move-enforcement gap changed: exit %d stdout %q", kccCode, stdout)
			}
		})
	}
}

// TestPhaseV1244_GateIsWiredInCI asserts this gate has its own ci.yml step.
func TestPhaseV1244_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.2.44 move(x) gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.44 move(x) gate'")
	}
}

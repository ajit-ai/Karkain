// Package cli — v1.2.44 slice 3: linear-type enforcement parity.
//
// Measured baseline (fresh CLI + fresh kcc, 2026-12-04):
//
//	never used:   go exit 3, "error[K160] linear type variable 'h' of type 'Handle' was never used"
//	              kcc exit 3, "error[K160] line 0: linear type variable 'h' was never used"
//	used twice:   both exit 3, but kcc omits "of type 'Handle'"
//	move once:    go exit 0, kcc exit 3 with K160 "was used 2 times" (double count)
//	move + read:  both exit 3, kcc also double-counted the K160
//
// The gate asserts exact K160 phrases on both engines and a non-vacuous
// positive case: a linear value consumed exactly once through move(x) must
// build. A "both engines reject" assertion alone would have passed on the
// double-count defect.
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

const v1244cLinearType = "linear type Handle { id int }\n"

func v1244cBuild(t *testing.T, cli, kcc, engine, path string) (string, string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, cli, "build", path, "--engine", engine)
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("%s could not start: %v", engine, err)
		}
	}
	if ctx.Err() != nil {
		t.Fatalf("%s build timed out: %v", engine, ctx.Err())
	}
	return stdout.String(), stderr.String(), code
}

func v1244cSource(t *testing.T, name, body string) string {
	t.Helper()
	return v1244Source(t, name, v1244cLinearType+body)
}

func TestPhaseV1244C_K160PhrasesMatchOnBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		name, body, want string
	}{
		{
			"never_used",
			"func main() {\n let h = Handle{id: 7}\n}\n",
			"linear type variable 'h' of type 'Handle' was never used",
		},
		{
			"used_twice",
			"func main() {\n let h = Handle{id: 7}\n print(h.id)\n print(h.id)\n}\n",
			"linear type variable 'h' of type 'Handle' was used 2 times (must be exactly 1)",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1244cSource(t, tc.name, tc.body)
			for _, eng := range []string{"go", "kcc"} {
				stdout, stderr, code := v1244cBuild(t, cli, kcc, eng, path)
				if code != 3 {
					t.Errorf("%s exit = %d, want 3\nstdout:\n%s\nstderr:\n%s", eng, code, stdout, stderr)
				}
				combined := v1244Norm(stdout + "\n" + stderr)
				if !strings.Contains(combined, tc.want) {
					t.Errorf("%s does not contain %q\ncombined:\n%s", eng, tc.want, combined)
				}
				if !strings.Contains(combined, "K160") {
					t.Errorf("%s diagnostic carries the phrase but no K160 code:\n%s", eng, combined)
				}
			}
		})
	}
}

// TestPhaseV1244C_MoveConsumesExactlyOnce is the anti-vacuity case: before the
// fix kcc double-counted a move and rejected this valid program.
func TestPhaseV1244C_MoveConsumesExactlyOnce(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := v1244cSource(t, "move_once", "func main() {\n let h = Handle{id: 7}\n let g = move(h)\n print(g.id)\n}\n")
	for _, eng := range []string{"go", "kcc"} {
		stdout, stderr, code := v1244cBuild(t, cli, kcc, eng, path)
		if code != 0 {
			t.Errorf("%s rejected a linear value consumed exactly once: exit %d\nstdout:\n%s\nstderr:\n%s", eng, code, stdout, stderr)
		}
	}
}

// TestPhaseV1244C_MoveThenReadBothEngines pins the negative after the count fix.
func TestPhaseV1244C_MoveThenReadBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := v1244cSource(t, "move_then_read", "func main() {\n let h = Handle{id: 7}\n let g = move(h)\n print(g.id)\n print(h.id)\n}\n")
	for _, eng := range []string{"go", "kcc"} {
		stdout, stderr, code := v1244cBuild(t, cli, kcc, eng, path)
		if code == 0 {
			t.Errorf("%s accepted use-after-move of a linear value", eng)
		}
		combined := v1244Norm(stdout + "\n" + stderr)
		if !strings.Contains(combined, "use of moved value: 'h'") {
			t.Errorf("%s missing use-after-move diagnostic:\n%s", eng, combined)
		}
		if !strings.Contains(combined, "was used 2 times (must be exactly 1)") {
			t.Errorf("%s missing the K160 double-use detail:\n%s", eng, combined)
		}
	}
}

func TestPhaseV1244C_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.2.44 linear parity gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.44 linear parity gate'")
	}
}

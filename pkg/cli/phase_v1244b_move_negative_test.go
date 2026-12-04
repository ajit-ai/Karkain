// Package cli — v1.2.44 slice 2: use-after-move and double-move rejection on
// BOTH engines.
//
// Measured baseline (fresh CLI + fresh kcc from the working tree, 2026-12-04):
//
//	use_after_move: go exit 3, "use of moved value: 'x'"
//	                kcc exit 0, stdout "1\n"   <-- the gap this slice closes
//	double_move:    go exit 3, "cannot move 'x' — already moved"
//	                kcc exit 0, stdout "1\n"   <-- the gap this slice closes
//
// The assertion is on the EXACT diagnostic phrase and the exit code on both
// engines, not on a byte comparison of one image: a differential that only
// compares stdout would pass while both engines accepted the invalid program.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhaseV1244B_NegativesRejectedOnBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		name, body, wantPhrase string
	}{
		{
			"use_after_move",
			"func main() {\n let x = 1\n let y = move(x)\n print(x)\n}\n",
			"use of moved value: 'x'",
		},
		{
			"double_move",
			"func main() {\n let x = 1\n let y = move(x)\n let z = move(x)\n print(y)\n}\n",
			"cannot move 'x' — already moved",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1244Source(t, tc.name, tc.body)
			for _, eng := range []string{"go", "kcc"} {
				stdout, stderr, code := v1244Run(t, cli, kcc, eng, path)
				if code != 3 {
					t.Errorf("%s exit = %d, want 3 (compile/borrow rejection)\nstdout:\n%s\nstderr:\n%s", eng, code, stdout, stderr)
				}
				combined := v1244Norm(stdout + "\n" + stderr)
				if !strings.Contains(combined, tc.wantPhrase) {
					t.Errorf("%s diagnostic does not contain %q\ncombined:\n%s", eng, tc.wantPhrase, combined)
				}
			}
			// A rejected program must leave no executable behind.
			exe := strings.TrimSuffix(path, ".kark") + ".exe"
			if _, err := os.Stat(exe); err == nil {
				t.Errorf("rejected program left an executable at %s", exe)
			}
		})
	}
}

// TestPhaseV1244B_PositiveControlIsNotVacuous guards the negative assertions:
// a valid move must still work on both engines. Without this, a compiler that
// rejected every program containing "move" would satisfy the negative cases.
func TestPhaseV1244B_PositiveControlIsNotVacuous(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := v1244Source(t, "positive_control", "func main() {\n let x = 1\n let y = move(x)\n print(y)\n}\n")
	var first string
	for i, eng := range []string{"go", "kcc"} {
		stdout, stderr, code := v1244Run(t, cli, kcc, eng, path)
		if code != 0 {
			t.Fatalf("%s exit %d on a valid move\nstdout:\n%s\nstderr:\n%s", eng, code, stdout, stderr)
		}
		got := v1244Norm(stdout)
		if got != "1\n" {
			t.Errorf("%s stdout = %q, want %q", eng, got, "1\n")
		}
		if i == 0 {
			first = got
		} else if got != first {
			t.Errorf("engines disagree: go=%q kcc=%q", first, got)
		}
	}
}

// TestPhaseV1244B_GateIsWiredInCI asserts the mandatory test-file-plus-CI-step
// contract: a gate that only ran locally is not a gate.
func TestPhaseV1244B_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.2.44 move-negative gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.44 move-negative gate'")
	}
}

// Package cli — v1.2.44 slice 6: exhaustive Option / Result match.
//
// Baseline: Go's borrow checker rejects a match that omits a variant, with
// "non-exhaustive match on Option: missing pattern(s): None" (and the Result
// equivalent). kcc accepted the same programs. The frozen v1.2.23 gate tested
// only the Go side, so the gap was visible but not gated on both engines.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhaseV1244F_NonExhaustiveRejectedBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		name, body, want string
	}{
		{
			"option_missing_none",
			"func main() {\n let o = Some(42)\n match o {\n  Some(v) => { print(v) }\n }\n}\n",
			"non-exhaustive match on Option: missing pattern(s): None",
		},
		{
			"result_missing_err",
			"func main() {\n let r = Ok(42)\n match r {\n  Ok(v) => { print(v) }\n }\n}\n",
			"non-exhaustive match on Result: missing pattern(s): Err",
		},
		{
			"option_missing_some",
			"func main() {\n let o = None\n match o {\n  None => { print(1) }\n }\n}\n",
			"non-exhaustive match on Option: missing pattern(s): Some",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1244Source(t, tc.name, tc.body)
			for _, eng := range []string{"go", "kcc"} {
				stdout, stderr, code := v1244cBuild(t, cli, kcc, eng, path)
				if code != 3 {
					t.Errorf("%s exit = %d, want 3\nstdout:\n%s\nstderr:\n%s", eng, code, stdout, stderr)
				}
				combined := v1244Norm(stdout + "\n" + stderr)
				if !strings.Contains(combined, tc.want) {
					t.Errorf("%s missing %q\n%s", eng, tc.want, combined)
				}
			}
		})
	}
}

// TestPhaseV1244F_ExhaustiveStillBuilds guards against a checker that rejects
// every match: both arms present must still compile on both engines.
func TestPhaseV1244F_ExhaustiveStillBuilds(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := v1244Source(t, "exhaustive", "func main() {\n let o = Some(42)\n match o {\n  Some(v) => { print(v) }\n  None => { print(0) }\n }\n}\n")
	for _, eng := range []string{"go", "kcc"} {
		_, _, code := v1244cBuild(t, cli, kcc, eng, path)
		if code != 0 {
			t.Errorf("%s rejected an exhaustive match", eng)
		}
	}
}

func TestPhaseV1244F_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.2.44 exhaustive-match gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.44 exhaustive-match gate'")
	}
}

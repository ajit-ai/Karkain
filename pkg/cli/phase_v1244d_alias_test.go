// Package cli — v1.2.44 slice 4: aliasing rules on both engines.
//
// Measured baseline (fresh CLI + fresh kcc, 2026-12-04):
//
//	shared borrows:       go exit 0; kcc exit 6 with `binary_op(, "&", x)`
//	mut after shared:     go exit 3, "cannot mutably borrow 'x' — already borrowed"
//	two exclusive:        go exit 3, same phrase
//	read while exclusive: go exit 3, "cannot use 'x' while mutably borrowed"
//
// Root cause was two-layered: kcc's parser had no prefix & / &mut arm (so the
// borrow fell into the infix bitwise family and emitted an empty left operand),
// and its checker tracked no borrow state at all.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhaseV1244D_AliasingBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		name, body, wantPhrase string
		wantOK                 bool
	}{
		{
			name:   "shared_borrows_allowed",
			body:   "func main() {\n let x = 1\n let a = &x\n let b = &x\n print(a)\n}\n",
			wantOK: true,
		},
		{
			name:       "mut_after_shared",
			body:       "func main() {\n let x = 1\n let a = &x\n let b = &mut x\n print(a)\n}\n",
			wantPhrase: "cannot mutably borrow 'x' — already borrowed",
		},
		{
			name:       "two_exclusive",
			body:       "func main() {\n let x = 1\n let a = &mut x\n let b = &mut x\n print(a)\n}\n",
			wantPhrase: "cannot mutably borrow 'x' — already borrowed",
		},
		{
			name:       "read_while_exclusive",
			body:       "func main() {\n let x = 1\n let a = &mut x\n print(x)\n}\n",
			wantPhrase: "cannot use 'x' while mutably borrowed",
		},
		{
			name:       "borrow_after_move",
			body:       "func main() {\n let x = 1\n let y = move(x)\n let a = &x\n print(y)\n}\n",
			wantPhrase: "cannot borrow moved value: 'x'",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1244Source(t, tc.name, tc.body)
			for _, eng := range []string{"go", "kcc"} {
				stdout, stderr, code := v1244cBuild(t, cli, kcc, eng, path)
				combined := v1244Norm(stdout + "\n" + stderr)
				if tc.wantOK {
					if code != 0 {
						t.Errorf("%s rejected valid shared borrows: exit %d\n%s", eng, code, combined)
					}
					continue
				}
				if code != 3 {
					t.Errorf("%s exit = %d, want 3\n%s", eng, code, combined)
				}
				if !strings.Contains(combined, tc.wantPhrase) {
					t.Errorf("%s missing %q\n%s", eng, tc.wantPhrase, combined)
				}
			}
		})
	}
}

func TestPhaseV1244D_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.2.44 aliasing gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.44 aliasing gate'")
	}
}

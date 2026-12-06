// Package cli — KAMA Slice 2: borrowing and lifetime analysis.
//
// Measured baseline (fresh CLI + kcc, 2026-12-06):
//
//	return r (r = &local)   go exit 3 "cannot return reference 'r' ..."   kcc exit 0
//	return &local          go exit 3 "would outlive the data"            kcc exit 0
//	block-local after end  go exit 3 "after its scope has ended"         kcc gcc link error
//	if-branch local after  go exit 3 "after its scope has ended"         kcc gcc link error
//
// The kcc checker now emits the same diagnostics. This gate drives the real
// CLI on both engines over native .kark fixtures under kama/tests/lifetime/.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func kamaSlice2Path(t *testing.T, parts ...string) string {
	t.Helper()
	p := filepath.Join(append([]string{repoRoot(t), "kama", "tests", "lifetime"}, parts...)...)
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("missing KAMA lifetime fixture %s: %v", p, err)
	}
	return p
}

func TestKAMASlice2_RejectedBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		file, phrase string
	}{
		{"return_borrow_local.kark", "which does not outlive the function"},
		{"return_direct_borrow.kark", "would outlive the data it points at"},
		{"block_scope_use.kark", "after its scope has ended"},
		{"if_scope_use.kark", "after its scope has ended"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.file, func(t *testing.T) {
			path := kamaSlice2Path(t, tc.file)
			for _, eng := range []string{"go", "kcc"} {
				stdout, stderr, code := v1245bRun(t, cli, kcc, eng, path, "c23")
				if code != 3 {
					t.Errorf("%s exit %d, want 3\nstdout:\n%s\nstderr:\n%s", eng, code, stdout, stderr)
				}
				if combined := v1244Norm(stdout + "\n" + stderr); !strings.Contains(combined, tc.phrase) {
					t.Errorf("%s missing %q:\n%s", eng, tc.phrase, combined)
				}
			}
		})
	}
}

func TestKAMASlice2_AcceptedBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		file, want string
	}{
		{"return_param_borrow.kark", "5\n"},
		{"shadow_redeclare.kark", "2\n"},
		// A block-local shadows a parameter; after the block the parameter is
		// live again. This shape broke the compiler's own self-check on CI.
		{"param_shadow_after_block.kark", "5\n"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.file, func(t *testing.T) {
			path := kamaSlice2Path(t, tc.file)
			for _, eng := range []string{"go", "kcc"} {
				stdout, stderr, code := v1245bRun(t, cli, kcc, eng, path, "c23")
				if code != 0 {
					t.Errorf("%s rejected a valid program: exit %d\nstdout:\n%s\nstderr:\n%s", eng, code, stdout, stderr)
					continue
				}
				if got := v1244Norm(stdout); got != tc.want {
					t.Errorf("%s stdout %q, want %q", eng, got, tc.want)
				}
			}
		})
	}
}

func TestKAMASlice2_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run KAMA Slice 2 lifetime gate") {
		t.Error("ci.yml has no dedicated step 'Run KAMA Slice 2 lifetime gate'")
	}
}
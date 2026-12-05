// Package cli — KAMA Slice 1 qualification.
//
// These are native .kark programs under kama/: one positive ownership/borrowing
// program and four negatives. Every program uses syntax already gated by
// v1.2.44 (let, move(x), &x, &mut x, print, int return); no syntax is invented.
// The gate drives the real CLI on both engines and asserts exact stdout for the
// positive and named diagnostics for the negatives.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func kamaSlice1Path(t *testing.T, parts ...string) string {
	t.Helper()
	p := filepath.Join(append([]string{repoRoot(t), "kama"}, parts...)...)
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("missing KAMA file %s: %v", p, err)
	}
	return p
}

func TestKAMASlice1_FoundationRecords(t *testing.T) {
	for _, name := range []string{
		"README.md", "KAMA_SPEC.md", "MEMORY_MODEL.md", "KAMA_ROADMAP.md",
		"KAMA_STATUS.md", "KAMA_FILE_MAP.md",
	} {
		kamaSlice1Path(t, name)
	}
	raw, err := os.ReadFile(kamaSlice1Path(t, "KAMA_FILE_MAP.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"src/compiler/checker.kark", "pkg/sema/borrow_checker.go",
		"pkg/parser/escape.go", "src/compiler/rc_runtime.kark",
		"src/compiler/arena_runtime.kark", "runtime/freestanding/karkain_memory.c",
	} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("KAMA file map does not classify %s", want)
		}
	}
}

func TestKAMASlice1_PositiveOwnershipBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := kamaSlice1Path(t, "compiler", "ownership", "qualification.kark")
	want := "1\n7\n7\n" // measured on both engines: 1, then the printed and returned 7
	var first string
	for i, eng := range []string{"go", "kcc"} {
		stdout, stderr, code := v1244Run(t, cli, kcc, eng, path)
		if code != 0 {
			t.Fatalf("%s exit %d\nstdout:\n%s\nstderr:\n%s", eng, code, stdout, stderr)
		}
		got := v1244Norm(stdout)
		if got != want {
			t.Errorf("%s stdout %q, want %q", eng, got, want)
		}
		if i == 0 {
			first = got
		} else if got != first {
			t.Errorf("engines disagree: go=%q kcc=%q", first, got)
		}
	}
}

func TestKAMASlice1_NegativesRejectedBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		file, phrase string
	}{
		{"use_after_move.kark", "use of moved value: 'x'"},
		{"double_move.kark", "cannot move 'x'"},
		{"mut_after_shared.kark", "cannot mutably borrow 'x'"},
		{"read_while_exclusive.kark", "cannot use 'x' while mutably borrowed"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.file, func(t *testing.T) {
			path := kamaSlice1Path(t, "tests", "ownership", tc.file)
			for _, eng := range []string{"go", "kcc"} {
				stdout, stderr, code := v1244Run(t, cli, kcc, eng, path)
				if code != 3 {
					t.Errorf("%s exit %d, want 3\nstdout:\n%s\nstderr:\n%s", eng, code, stdout, stderr)
				}
				combined := v1244Norm(stdout + "\n" + stderr)
				if !strings.Contains(combined, tc.phrase) {
					t.Errorf("%s missing %q:\n%s", eng, tc.phrase, combined)
				}
			}
		})
	}
}

func TestKAMASlice1_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run KAMA Slice 1 ownership gate") {
		t.Error("ci.yml has no dedicated step 'Run KAMA Slice 1 ownership gate'")
	}
}

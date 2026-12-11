// v1.2.51b - PM ownership: `karkain pkg list` is lowered by kcc.
//
// The gate reuses the v1.2.51 helpers (project writer, runner, normaliser) so
// the two PM gates cannot drift apart in how they compare output. It asserts
// byte parity on both engines AND ownership: with an unreachable kcc the
// command must fail and print no listing, which a Go fallback could not do.
package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const v1251bLock = "[[package]]\nname = \"alpha\"\nversion = \"0.1.5\"\n\n[[package]]\nname = \"zeta\"\nversion = \"1.2.0\"\n"

func TestPhaseV1251B_ListBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := v1251Project(t, v1251Manifest)
	if err := os.WriteFile(filepath.Join(dir, "karkain.lock"), []byte(v1251bLock), 0o644); err != nil {
		t.Fatal(err)
	}
	// The lock's alpha version (0.1.5) differs from the manifest's (0.1.0), so
	// a kcc that ignored the lockfile would print the wrong column.
	want := "Karkain Dependencies\n\nDirect:\n" +
		fmt.Sprintf("  %-20s %s\n", "alpha", "0.1.5") +
		fmt.Sprintf("  %-20s %s\n", "zeta", "1.2.0") +
		"\nTransitive:\n\n2 direct, 0 transitive\n"
	var first string
	for i, eng := range []string{"go", "kcc"} {
		out, errOut, code := v1251Run(t, cli, kcc, dir, eng, nil, "pkg", "list")
		if code != 0 {
			t.Fatalf("[%s] exit %d stderr=%s", eng, code, errOut)
		}
		got := v1251Norm(out)
		if got != want {
			t.Errorf("[%s] list = %q, want %q", eng, got, want)
		}
		if i == 0 {
			first = got
		} else if got != first {
			t.Errorf("engines disagree: go=%q kcc=%q", first, got)
		}
	}
}

func TestPhaseV1251B_ListWithoutLock(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := v1251Project(t, v1251Manifest)
	want := "Karkain Dependencies\n\nDirect:\n" +
		fmt.Sprintf("  %-20s %s\n", "alpha", "0.1.0") +
		fmt.Sprintf("  %-20s %s\n", "zeta", "1.2.0") +
		"\nTransitive:\n\n2 direct, 0 transitive\n"
	for _, eng := range []string{"go", "kcc"} {
		out, _, code := v1251Run(t, cli, kcc, dir, eng, nil, "pkg", "list")
		if code != 0 || v1251Norm(out) != want {
			t.Errorf("[%s] exit %d list %q want %q", eng, code, out, want)
		}
	}
}

func TestPhaseV1251B_ListEmpty(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := v1251Project(t, "name = \"probe\"\nversion = \"1.0.0\"\n")
	want := "Karkain Dependencies\n\n  (none)\n"
	for _, eng := range []string{"go", "kcc"} {
		out, _, code := v1251Run(t, cli, kcc, dir, eng, nil, "pkg", "list")
		if code != 0 || v1251Norm(out) != want {
			t.Errorf("[%s] exit %d list %q want %q", eng, code, out, want)
		}
	}
}

// TestPhaseV1251B_KccOwnsList is the ownership proof: a broken kcc must break
// the command. A Go fallback would print the listing anyway.
func TestPhaseV1251B_KccOwnsList(t *testing.T) {
	cli, _ := v1244Prepare(t)
	dir := v1251Project(t, v1251Manifest)
	missing := filepath.Join(t.TempDir(), "no-such-kcc.exe")
	out, _, code := v1251Run(t, cli, missing, dir, "kcc", nil, "pkg", "list")
	if code == 0 {
		t.Fatalf("kcc engine with a missing kcc exited 0 (a Go fallback?): %q", out)
	}
	if strings.Contains(out, "Karkain Dependencies") {
		t.Errorf("the Go implementation ran even though kcc was unavailable: %q", out)
	}
}

func TestPhaseV1251B_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "- name: Run v1.2.51b PM list gate"); n != 2 {
		t.Errorf("v1.2.51b CI step appears %d times, want 2", n)
	}
}

// v1.2.51c - PM ownership: `karkain tree` is lowered by kcc.
//
// The recursive renderer lives in src/compiler/main.kark and must reproduce
// pkg/pm TreeLines exactly: sorted roots and children, the UTF-8 connectors,
// the prefix that depends on whether the parent was the last child, and the
// reference's duplicate rendering of a diamond dependency. The ownership
// proof (a missing kcc must fail and print nothing) is what separates
// "agrees" from "fell back to Go".
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func v1251cWrite(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// v1251cProject builds: app -> liba -> libc, app -> libb -> libc (a diamond).
func v1251cProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	v1251cWrite(t, dir, "karkain.toml", "name = \"app\"\nversion = \"0.1.0\"\n\n[dependencies]\n"+
		"libb = { version = \"2.0.0\", source = \"local\", url = \"libb\" }\n"+
		"liba = { version = \"1.0.0\", source = \"local\", url = \"liba\" }\n")
	v1251cWrite(t, dir, "liba/karkain.toml", "name = \"liba\"\nversion = \"1.0.0\"\n\n[dependencies]\n"+
		"libc = { version = \"3.0.0\", source = \"local\", url = \"../libc\" }\n")
	v1251cWrite(t, dir, "libb/karkain.toml", "name = \"libb\"\nversion = \"2.0.0\"\n\n[dependencies]\n"+
		"libc = { version = \"3.0.0\", source = \"local\", url = \"../libc\" }\n")
	v1251cWrite(t, dir, "libc/karkain.toml", "name = \"libc\"\nversion = \"3.0.0\"\n")
	return dir
}

func TestPhaseV1251C_TreeBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := v1251cProject(t)
	// The diamond is printed once per edge (TreeLines recurses on children,
	// not on first visit) and liba sorts before libb.
	want := "app\n├── liba 1.0.0\n│   └── libc 3.0.0\n└── libb 2.0.0\n    └── libc 3.0.0\n"
	var first string
	for i, eng := range []string{"go", "kcc"} {
		out, errOut, code := v1251Run(t, cli, kcc, dir, eng, nil, "tree")
		if code != 0 {
			t.Fatalf("[%s] exit %d stderr=%s", eng, code, errOut)
		}
		got := v1251Norm(out)
		if got != want {
			t.Errorf("[%s] tree = %q, want %q", eng, got, want)
		}
		if i == 0 {
			first = got
		} else if got != first {
			t.Errorf("engines disagree: go=%q kcc=%q", first, got)
		}
	}
}

func TestPhaseV1251C_TreeWithoutDeps(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := t.TempDir()
	v1251cWrite(t, dir, "karkain.toml", "name = \"lonely\"\nversion = \"0.0.1\"\n")
	for _, eng := range []string{"go", "kcc"} {
		out, _, code := v1251Run(t, cli, kcc, dir, eng, nil, "tree")
		if code != 0 || v1251Norm(out) != "lonely\n" {
			t.Errorf("[%s] exit %d tree %q", eng, code, out)
		}
	}
}

// TestPhaseV1251C_KccOwnsTree is the ownership proof: a broken kcc must break
// the command. A Go fallback would print the tree anyway.
func TestPhaseV1251C_KccOwnsTree(t *testing.T) {
	cli, _ := v1244Prepare(t)
	dir := v1251cProject(t)
	missing := filepath.Join(t.TempDir(), "no-such-kcc.exe")
	out, _, code := v1251Run(t, cli, missing, dir, "kcc", nil, "tree")
	if code == 0 {
		t.Fatalf("kcc engine with a missing kcc exited 0 (a Go fallback?): %q", out)
	}
	if strings.Contains(out, "liba") {
		t.Errorf("the Go tree ran even though kcc was unavailable: %q", out)
	}
}

func TestPhaseV1251C_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "- name: Run v1.2.51c PM tree gate"); n != 2 {
		t.Errorf("v1.2.51c CI step appears %d times, want 2", n)
	}
}

// v1.2.51 — PM ownership: --tree and --outdated are lowered by kcc.
//
// Before this slice the Go CLI interpreted both flags itself. The gate proves
// OWNERSHIP, not just agreement: with an unreachable KARKAIN_KCC the kcc path
// must fail and print no tree, which a silent Go fallback could not do.
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func v1251Project(t *testing.T, manifest string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "karkain.toml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func v1251Run(t *testing.T, cli, kcc, dir, engine string, env []string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(cli, args...)
	cmd.Dir = dir
	base := append(os.Environ(), "KARKAIN_ENGINE="+engine, "KARKAIN_KCC="+kcc)
	cmd.Env = append(base, env...)
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("could not start CLI: %v", err)
		}
	}
	return stdout.String(), stderr.String(), code
}

// v1251Norm is the SAME contract the v1.3.0 PM gate uses: the same lines in
// the same order. kcc's C printf on Windows omits the final newline that Go's
// fmt emits, which is a line-ending quirk, not a different answer.
func v1251Norm(s string) string {
	return v130pNorm(s)
}

const v1251Manifest = "name = \"probe\"\nversion = \"1.0.0\"\n\n[dependencies]\n" +
	"zeta = { version = \"1.2.0\", source = \"local\", url = \"../zeta\" }\n" +
	"alpha = { version = \"0.1.0\", source = \"registry\" }\n"

func TestPhaseV1251_TreeBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := v1251Project(t, v1251Manifest)
	want := "probe@1.0.0\n├── alpha alpha@0.1.0 (registry)\n└── zeta zeta@1.2.0 (local)\n"
	var first string
	for i, eng := range []string{"go", "kcc"} {
		out, errOut, code := v1251Run(t, cli, kcc, dir, eng, nil, "pkg", "deps", "--tree")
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
	// Sorted, not manifest order: zeta is declared first but printed last.
	if strings.Index(v1251Norm(mustRun(t, cli, kcc, dir, "go", "pkg", "deps", "--tree")), "alpha") >
		strings.Index(v1251Norm(mustRun(t, cli, kcc, dir, "go", "pkg", "deps", "--tree")), "zeta") {
		t.Error("tree output is not name-sorted")
	}
}

func mustRun(t *testing.T, cli, kcc, dir, engine string, args ...string) string {
	t.Helper()
	out, errOut, code := v1251Run(t, cli, kcc, dir, engine, nil, args...)
	if code != 0 {
		t.Fatalf("exit %d stderr=%s", code, errOut)
	}
	return out
}

func TestPhaseV1251_OutdatedBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := v1251Project(t, v1251Manifest)
	// An EMPTY local registry makes the Go reference's lookup fail
	// deterministically, which is the same verdict kcc reports (it has no
	// registry client). Without a registry the reference could reach the
	// network and legitimately print a version.
	reg := t.TempDir()
	env := []string{"KARKAIN_REGISTRY=" + reg}
	want := "Checking for newer versions...\n  alpha 0.1.0 -> (unable to check)\n"
	for _, eng := range []string{"go", "kcc"} {
		out, errOut, code := v1251Run(t, cli, kcc, dir, eng, env, "pkg", "deps", "--outdated")
		if code != 0 {
			t.Fatalf("[%s] exit %d stderr=%s", eng, code, errOut)
		}
		if got := v1251Norm(out); got != want {
			t.Errorf("[%s] outdated = %q, want %q", eng, got, want)
		}
	}
}

// TestPhaseV1251_KccOwnsTheFlags is the ownership proof: a broken kcc must
// break the command. A Go fallback would print the tree anyway.
func TestPhaseV1251_KccOwnsTheFlags(t *testing.T) {
	cli, _ := v1244Prepare(t)
	dir := v1251Project(t, v1251Manifest)
	missing := filepath.Join(t.TempDir(), "no-such-kcc.exe")
	out, _, code := v1251Run(t, cli, missing, dir, "kcc", nil, "pkg", "deps", "--tree")
	if code == 0 {
		t.Fatalf("kcc engine with a missing kcc exited 0 (a Go fallback?): %q", out)
	}
	if strings.Contains(out, "└── zeta") {
		t.Errorf("the Go tree implementation ran even though kcc was unavailable: %q", out)
	}
}

func TestPhaseV1251_DefaultListingUnchanged(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := v1251Project(t, v1251Manifest)
	want := "alpha 0.1.0 registry\nzeta 1.2.0 local\n"
	for _, eng := range []string{"go", "kcc"} {
		if got := v1251Norm(mustRun(t, cli, kcc, dir, eng, "pkg", "deps")); got != want {
			t.Errorf("[%s] listing = %q, want %q", eng, got, want)
		}
	}
}

func TestPhaseV1251_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "- name: Run v1.2.51 PM ownership gate"); n != 2 {
		t.Errorf("v1.2.51 CI step appears %d times, want 2", n)
	}
}

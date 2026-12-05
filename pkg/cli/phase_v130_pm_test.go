// Package cli — v1.3.0 condition 4 slice 1: kcc owns `karkain pkg deps`.
//
// The manifest parser already lives in src/compiler/main.kark for dependency
// assembly; this slice exposes its deterministic listing as a kcc subcommand
// and routes the CLI to it when the kcc engine is selected. The Go reference
// path is made byte-identical (sorted, no header) rather than left as the old
// map-ordered table.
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

func v130pProject(t *testing.T, deps string) string {
	t.Helper()
	dir, err := os.MkdirTemp(repoRoot(t), "v130p")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	manifest := "name = \"probe\"\nversion = \"1.0.0\"\n\n[dependencies]\n" + deps
	if err := os.WriteFile(filepath.Join(dir, "karkain.toml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// v130pNorm makes Windows CRLF and a missing final newline irrelevant. The
// contract is the same lines in the same order, not identical line endings:
// Go's fmt and kcc's C printf use different newline handling on Windows.
func v130pNorm(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	return s + "\n"
}

func v130pRun(t *testing.T, cli, kcc, dir, engine string) (string, string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, cli, "pkg", "deps")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "KARKAIN_ENGINE="+engine, "KARKAIN_KCC="+kcc)
	var stdout, stderr bytes.Buffer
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

func TestPhaseV130P_PkgDepsBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		name, deps, want string
	}{
		{
			"two_deps_sorted",
			"zeta = { version = \"1.2.0\", source = \"local\", url = \"../zeta\" }\nalpha = { version = \"0.1.0\", source = \"registry\" }\n",
			"alpha 0.1.0 registry\nzeta 1.2.0 local\n",
		},
		{"no_deps", "", "No dependencies\n"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			dir := v130pProject(t, tc.deps)
			var first string
			for i, eng := range []string{"go", "kcc"} {
				stdout, stderr, code := v130pRun(t, cli, kcc, dir, eng)
				if code != 0 {
					t.Errorf("%s exit %d\nstdout:\n%s\nstderr:\n%s", eng, code, stdout, stderr)
					continue
				}
				if got := v130pNorm(stdout); got != tc.want {
					t.Errorf("%s stdout %q, want %q", eng, got, tc.want)
				}
				if i == 0 {
					first = v130pNorm(stdout)
				} else if v130pNorm(stdout) != first {
					t.Errorf("engines disagree: go=%q kcc=%q", first, stdout)
				}
			}
		})
	}
}

func TestPhaseV130P_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.3.0 kcc package manager gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.3.0 kcc package manager gate'")
	}
}

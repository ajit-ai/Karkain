// Package cli — v1.3.0 item 9: Deque[T] / Set[T] both-engine parity.
package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var v130GenWant = "2\n1\n1\n2\n2\ntrue\nfalse\n1\n"

func v130GenRun(t *testing.T, exe, src, engine, kcc string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "run", src, "--engine", engine)
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("timed out: %s %s", engine, src)
	}
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatal(err)
		}
	}
	return strings.ReplaceAll(string(out), "\r\n", "\n"), code
}

func TestPhaseV130_GenericCollections_BothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "generics", "06_deque_set.kark")
	if _, err := os.Stat(src); err != nil {
		t.Fatalf("example missing: %v", err)
	}
	for _, engine := range []string{"go", "kcc"} {
		out, code := v130GenRun(t, cli, src, engine, kcc)
		if code != 0 || out != v130GenWant {
			t.Errorf("%s: exit=%d stdout=%q want=%q", engine, code, out, v130GenWant)
		}
	}
}

func TestPhaseV130_GenericCollections_ExplicitTypeArgsRequired(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	// stdlib discovery is repo-relative; a t.TempDir source fails staging
	// before the generic-argument check can be observed.
	src := filepath.Join(repoRoot(t), "s3d2e_no_args_probe.kark")
	body := "import std.generics\nfunc main() { let d = deque_new(); let d1 = deque_push_back(d, 1); print(deque_len(d1)) }\n"
	if err := os.WriteFile(src, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(src)
	for _, engine := range []string{"go", "kcc"} {
		out, code := v130GenRun(t, cli, src, engine, kcc)
		if code == 0 {
			t.Errorf("%s: missing type args were accepted: %q", engine, out)
		}
		if !strings.Contains(out, "deque_push_back") || !strings.Contains(out, "type arguments") {
			t.Errorf("%s: refusal does not name the boundary: %q", engine, out)
		}
	}
}

func TestPhaseV130_GenericCollections_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(raw), "Run v1.3.0 generics collections gate") != 2 {
		t.Error("generics collections gate must be a step in both required jobs")
	}
}

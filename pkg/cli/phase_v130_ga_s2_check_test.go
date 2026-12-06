// Package cli — v1.3.0 GA S2-A: native `.kark` orchestration for check.
//
// The validation pipeline lives in src/compiler/kark_cli.kark and is reached
// through `kcc kark-check`. The Go launcher only maps the [ok] verdict to a
// process exit code; no Go-side checker reimplements a failed native check.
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

func v130S2Source(t *testing.T, rel string) string {
	t.Helper()
	return filepath.Join(repoRoot(t), filepath.FromSlash(rel))
}

func v130S2KCCCheck(t *testing.T, kcc, path string) (string, int) {
	t.Helper()
	// A bounded wait keeps a pre-existing parser hang from stalling CI.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, kcc, "kark-check", path).CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("kcc kark-check timed out for %s", path)
	}
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("kcc kark-check: %v", err)
		}
	}
	return v130Norm(string(out)), code
}

func v130S2PublicCheck(t *testing.T, cli, kcc, engine, path string) (string, int) {
	t.Helper()
	cmd := exec.Command(cli, "check", path, "--engine", engine)
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("kark check: %v", err)
		}
	}
	return v130Norm(string(out)), code
}

func TestPhaseV130GA_S2_Check_NativeDriverValid(t *testing.T) {
	_, kcc := v1244Prepare(t)
	out, code := v130S2KCCCheck(t, kcc, v130S2Source(t, "examples/01-fundamentals/01_hello_world.kark"))
	if code != 0 || !strings.Contains(out, "[ok]") || !strings.Contains(out, "parsed successfully") {
		t.Errorf("native check of valid source failed: exit %d %q", code, out)
	}
}

func TestPhaseV130GA_S2_Check_NativeDriverNegatives(t *testing.T) {
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()

	bad := filepath.Join(dir, "bad.kark")
	// A semantic error exercises the checker without the known pre-existing
	// parse-recovery hang (a dangling `let x = }` loops in the self-hosted
	// parser); that limitation is recorded in the S2-A baseline note.
	if err := os.WriteFile(bad, []byte("func main() { print(nope) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _ := v130S2KCCCheck(t, kcc, bad)
	if strings.Contains(out, "[ok]") {
		t.Errorf("invalid source was accepted: %q", out)
	}
	if !strings.Contains(out, "error") {
		t.Errorf("no diagnostic for invalid source: %q", out)
	}

	out, code := v130S2KCCCheck(t, kcc, filepath.Join(dir, "missing.kark"))
	if strings.Contains(out, "[ok]") {
		t.Errorf("missing file was accepted: %q", out)
	}
	if code == 0 && !strings.Contains(out, "error") {
		t.Errorf("missing file produced no diagnostic: %q", out)
	}
}

func TestPhaseV130GA_S2_Check_PublicParity(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	for _, rel := range []string{
		"examples/01-fundamentals/01_hello_world.kark",
		"examples/module_system/main.kark",
	} {
		path := v130S2Source(t, rel)
		nativeOut, nativeCode := v130S2PublicCheck(t, cli, kcc, "kcc", path)
		oracleOut, oracleCode := v130S2PublicCheck(t, cli, kcc, "go", path)
		if nativeCode != 0 || oracleCode != 0 {
			t.Errorf("%s: native exit %d, Go oracle exit %d\nnative: %s\ngo: %s", rel, nativeCode, oracleCode, nativeOut, oracleOut)
		}
		// The native driver and the Go oracle need not print identical text;
		// both must accept the source with a success verdict.
		if !strings.Contains(nativeOut, "[ok]") || !strings.Contains(oracleOut, "Check passed") {
			t.Errorf("%s: verdict mismatch\nnative: %s\ngo: %s", rel, nativeOut, oracleOut)
		}
	}
}

func TestPhaseV130GA_S2_Check_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.3.0 GA S2-A native check gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.3.0 GA S2-A native check gate'")
	}
}

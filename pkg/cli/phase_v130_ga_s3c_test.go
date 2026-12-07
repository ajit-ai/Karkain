// Package cli — v1.3.0 GA S3c: stdout byte fidelity and stdlib corpus parity.
//
// The historical missing-blank-line defect lived in the Go CLI's handling of
// an implicit public native default, which S2-B reverted. This gate measures
// the NATIVE .kark driver directly: its program stdout must be byte-identical
// to the Go engine across the full frozen stdlib corpus. The only tolerated
// addition is the temporary [kark-exit] launcher protocol, which is asserted
// explicitly rather than silently stripped.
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

func v130S3CCapture(t *testing.T, exe string, args []string, dir string) ([]byte, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = dir
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("command timed out: %s %v", exe, args)
	}
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("command failed: %v (stderr %s)", err, errb.String())
		}
	}
	return out.Bytes(), code
}

// v130S3CStdlibCases is the same frozen corpus as phase132Cases — the full
// stdlib example set with byte goldens on both engines.
func v130S3CStdlibCases() []string {
	return []string{
		"stdlib/strings/main.kark",
		"stdlib/collections/main.kark",
		"stdlib/io/main.kark",
		"stdlib/encoding_crypto/main.kark",
		"testing/main.kark",
		"09-ai/03_numerics_forward.kark",
		"04-networking/02_tcp_roundtrip.kark",
		"06-database/01_db_crud.kark",
		"07-web/02_http_codec.kark",
	}
}

func TestPhaseV130GA_S3C_ExactByteStdlibCorpus(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	root := repoRoot(t)
	for _, rel := range v130S3CStdlibCases() {
		src := filepath.Join(root, "examples", filepath.FromSlash(rel))
		goOut, goCode := v130S3CCapture(t, cli, []string{"run", src, "--engine", "go"}, root)
		kcOut, kcCode := v130S3CCapture(t, kcc, []string{"kark-run", src}, root)
		if goCode != 0 || kcCode != 0 {
			t.Errorf("%s: exit codes go=%d kcc=%d", rel, goCode, kcCode)
			continue
		}
		if len(goOut) == 0 {
			t.Errorf("%s: Go engine produced no stdout (vacuous comparison)", rel)
			continue
		}
		native, ok := v130S3CStripProtocol(t, rel, kcOut)
		if !ok {
			continue
		}
		if !bytes.Equal(goOut, native) {
			t.Errorf("%s: stdout differs\nGo  =%q\nKcc =%q", rel, goOut, native)
		}
	}
}

// v130S3CStripProtocol removes exactly one trailing [kark-exit] line and
// asserts it reports success. A missing or non-zero protocol line is a real
// failure — it means the native driver refused or the program failed.
func v130S3CStripProtocol(t *testing.T, name string, raw []byte) ([]byte, bool) {
	t.Helper()
	marker := []byte("[kark-exit] ")
	at := bytes.LastIndex(raw, marker)
	if at < 0 {
		t.Errorf("%s: missing [kark-exit] protocol line: %q", name, raw)
		return nil, false
	}
	lineStart := at
	if n := bytes.LastIndexByte(raw[:at], '\n'); n >= 0 {
		lineStart = n + 1
	} else if at != 0 {
		t.Errorf("%s: protocol line is not on its own line: %q", name, raw)
		return nil, false
	}
	line := bytes.TrimRight(raw[lineStart:], "\r\n")
	if !bytes.Equal(line, []byte("[kark-exit] 0")) {
		t.Errorf("%s: protocol line is not success: %q", name, line)
		return nil, false
	}
	// Preserve the program's RAW bytes, including its final newline and the
	// host's line-ending convention. Only the protocol line is removed.
	return raw[:lineStart], true
}

func TestPhaseV130GA_S3C_BlankLinePreserved(t *testing.T) {
	_, kcc := v1244Prepare(t)
	root := repoRoot(t)
	// examples/stdlib/io prints io_read_all("alpha\nbeta\n") via print(), so
	// the exact golden contains a BLANK LINE between "beta" and the next "1".
	// TrimSpace on the CLI side is exactly what dropped it in CI 47744069300.
	src := filepath.Join(root, "examples", "stdlib", "io", "main.kark")
	raw, code := v130S3CCapture(t, kcc, []string{"kark-run", src}, root)
	if code != 0 {
		t.Fatalf("io example failed: %d", code)
	}
	out, ok := v130S3CStripProtocol(t, "io", raw)
	if !ok {
		return
	}
	normalized := bytes.ReplaceAll(out, []byte("\r\n"), []byte("\n"))
	if !bytes.Contains(normalized, []byte("beta\n\n1")) {
		t.Errorf("blank line after beta was lost: %q", out)
	}
}

func TestPhaseV130GA_S3C_PublicCommandsPreserved(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "hello.kark")
	if err := os.WriteFile(src, []byte("func main() { print(\"hello\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "KARKAIN_KCC="+kcc)
	for _, args := range [][]string{
		{"check", src},
		{"run", src},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		cmd := exec.CommandContext(ctx, cli, args...)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		cancel()
		if err != nil || !bytes.Contains(out, []byte("hello")) && args[0] == "run" {
			t.Errorf("public %s regressed: %v %q", args[0], err, out)
		}
	}
}

func TestPhaseV130GA_S3C_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(raw), "Run v1.3.0 GA S3c stdout parity gate") != 2 {
		t.Error("S3c gate must be a step in both required jobs")
	}
}

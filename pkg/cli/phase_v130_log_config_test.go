package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// v1.3.0 GA Condition 1/8: complete both-engine gating of std.log and
// std.config. std.log's log_with_time now depends on the portable std.time,
// so the entire module works on both engines and every host.

const v130LogConfigSource = `import std.log
import std.config

func main() {
    log_info("hello")
    log_warn("careful")
    log_error("bad")
    log_debug("trace")
    print(log_format("INFO", "msg", "T"))
    log_with_time("INFO", "timed")
    print(config_get("KARKAIN_V130_LOGCFG", "fallback"))
    print(config_has("KARKAIN_V130_LOGCFG"))
    print(config_get_int("KARKAIN_V130_LOGNUM", -1))
    print(config_get_bool("KARKAIN_V130_LOGBOOL", false))
    print(config_require("KARKAIN_V130_LOGMISSING"))
    print("ok")
}
`

func TestPhaseV130_LogAndConfigBothEngines(t *testing.T) {
	bin := buildKarkain(t)
	dir := filepath.Join(repoRoot(t), ".karkain-dev", "v130-logcfg")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	file := filepath.Join(dir, "main.kark")
	if err := os.WriteFile(file, []byte(v130LogConfigSource), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	env := make([]string, 0, len(os.Environ())+4)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "KARKAIN_V130_LOG") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env,
		"KARKAIN_V130_LOGCFG=value",
		"KARKAIN_V130_LOGNUM=42",
		"KARKAIN_V130_LOGBOOL=yes",
	)

	for _, engine := range []string{"go", "kcc"} {
		cmd := exec.Command(bin, "run", file, "--engine", engine)
		cmd.Dir = dir
		cmd.Env = env
		var out, errOut strings.Builder
		cmd.Stdout = &out
		cmd.Stderr = &errOut
		if err := cmd.Run(); err != nil {
			t.Fatalf("--engine %s failed: %v\nstdout: %s\nstderr: %s", engine, err, out.String(), errOut.String())
		}
		lines := strings.Split(strings.TrimRight(strings.ReplaceAll(out.String(), "\r\n", "\n"), "\n"), "\n")
		if len(lines) != 13 {
			t.Fatalf("%s: got %d lines, want 13:\n%s", engine, len(lines), out.String())
		}
		fixedIdx := []int{0, 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12}
		expected := []string{
			"[INFO] hello", "[WARN] careful", "[ERROR] bad", "[DEBUG] trace",
			"[INFO] T msg", "value", "1", "42", "1",
			"ERROR: required config 'KARKAIN_V130_LOGMISSING' not set",
			"", "ok",
		}
		for i, idx := range fixedIdx {
			if lines[idx] != expected[i] {
				t.Errorf("%s: line %d = %q, want %q (full output:\n%s)", engine, idx, lines[idx], expected[i], out.String())
			}
		}
		// log_with_time prints "[INFO] <unix-seconds> timed"; the live
		// timestamp is checked by shape, never as a golden value.
		tsLine := lines[5]
		if !strings.HasPrefix(tsLine, "[INFO] ") || !strings.HasSuffix(tsLine, " timed") {
			t.Errorf("%s: log_with_time line = %q, want '[INFO] <unix-seconds> timed'", engine, tsLine)
			continue
		}
		mid := strings.TrimSuffix(strings.TrimPrefix(tsLine, "[INFO] "), " timed")
		if len(mid) < 9 {
			t.Errorf("%s: log_with_time timestamp %q is implausibly short", engine, mid)
		}
		for _, ch := range mid {
			if ch < '0' || ch > '9' {
				t.Errorf("%s: log_with_time timestamp %q is not numeric", engine, mid)
				break
			}
		}
	}
}

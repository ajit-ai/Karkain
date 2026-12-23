package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// v1.3.0 GA Condition 1 -- portable std.time and std.random on BOTH engines.
//
// Before this slice both modules shelled out to `powershell`, so they could not
// run on Linux CI at all. They now use portable C23 osctl_time_* / osctl_rand_*
// builtins (Win32 FILETIME / POSIX clock_gettime + strftime + rand).
//
// Live wall-clock/random values are checked by PREDICATES (never golden bytes);
// the deterministic subset is asserted byte-identical Go vs kcc after CRLF
// normalisation. The test runs through the real CLI on both engines.

const v130TimeSource = `import std.time

func main() {
    print(int(time_now()) > 1700000000)
    print(int(time_now_ms()) >= int(time_now()) * 1000)
    print(len(time_today()))
    print(len(time_str()))
    print(len(time_year()))
    print(len(time_month()))
    print(len(time_day()))
    print(len(time_weekday()))
    print(time_pad2(7))
    print(time_duration(3661))
    print(int(time_measure("")) >= 0)
    time_sleep(0)
    print("ok")
}
`

const v130RandomSource = `import std.random

func main() {
    int lo = 0
    int hi = 0
    int i = 0
    while (i < 20) {
        int v = random_int_range(1, 6)
        if (v < 1) { lo = 1 }
        if (v > 6) { hi = 1 }
        i = i + 1
    }
    print(lo)
    print(hi)
    print(random_int_range(5, 5))
    float f = random_float_01()
    print(f >= 0.0)
    print(f < 1.0)
    print(random_seeded(42, 100))
    string picked = random_choice(["a", "b"])
    print(len(picked) == 1)
    random_seed(7)
    print("ok")
}
`

func v130RunEngine(t *testing.T, bin, src, engine, name string) []byte {
	t.Helper()
	// The fixture must live inside the repo tree so stdlib resolution finds
	// stdlib/time and stdlib/random (the same layout v121Run uses).
	dir := filepath.Join(repoRoot(t), ".karkain-dev", "v130-"+name+"-"+engine)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	file := filepath.Join(dir, "main.kark")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	cmd := exec.Command(bin, "run", file, "--engine", engine)
	cmd.Dir = dir
	var out, errOut strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("--engine %s failed: %v\nstdout: %s\nstderr: %s", engine, err, out.String(), errOut.String())
	}
	return []byte(strings.ReplaceAll(out.String(), "\r\n", "\n"))
}

func v130Lines(t *testing.T, out []byte) []string {
	t.Helper()
	text := strings.TrimRight(string(out), "\n")
	if text == "" {
		t.Fatal("empty program output")
	}
	return strings.Split(text, "\n")
}

func TestPhaseV130_PortableTimeBothEngines(t *testing.T) {
	bin := buildKarkain(t)
	var goOut []byte
	for _, engine := range []string{"go", "kcc"} {
		out := v130RunEngine(t, bin, v130TimeSource, engine, "time_portable")
		if engine == "go" {
			goOut = out
		}
		lines := v130Lines(t, out)
		wantLen := []string{"1", "1", "10", "8", "4", "2", "2", "1", "07", "01:01:01", "1", "ok"}
		if len(lines) != len(wantLen) {
			t.Fatalf("%s: got %d lines, want %d:\n%s", engine, len(lines), len(wantLen), out)
		}
		for i, want := range wantLen {
			if lines[i] != want {
				t.Errorf("%s: line %d = %q, want %q (full output:\n%s)", engine, i, lines[i], want, out)
			}
		}
	}
	// The deterministic subset of the output must also agree between engines.
	if !strings.Contains(string(goOut), "07\n01:01:01\n") {
		t.Errorf("deterministic time helpers changed: %s", goOut)
	}
}

const v130SystemSource = `import std.system

func main() {
    print(platform_name() == "Windows" || platform_name() == "Linux" || platform_name() == "macOS")
    print(len(current_dir()) > 0)
    print(len(temp_dir()) > 0)
    string base = "__BASE__/v130"
    print(make_dir(base) == 0)
    print(is_dir(base))
    string f = base + "/a.txt"
    writeFile(f, "hello")
    print(file_exists(f))
    print(is_file(f))
    print(copy_file(f, base + "/b.txt") == 0)
    print(readFile(base + "/b.txt") == "hello")
    print(rename(base + "/b.txt", base + "/c.txt") == 0)
    print(file_exists(base + "/c.txt"))
    print(remove_file(base + "/c.txt") == 0)
    print(file_exists(f))
    print(remove_file(f) == 0)
    print(set_env("KARKAIN_V130_PROBE", "ok") == 0)
    print(get_env("KARKAIN_V130_PROBE") == "ok")
    print("ok")
}
`

func TestPhaseV130_PortableSystemBothEngines(t *testing.T) {
	bin := buildKarkain(t)
	base := filepath.ToSlash(t.TempDir())
	src := strings.ReplaceAll(v130SystemSource, "__BASE__", base)
	want := []string{
		"1", "1", "1", "1", "1", "1", "1", "1", "1", "1", "1", "1", "1", "1", "1", "1", "ok",
	}
	for _, engine := range []string{"go", "kcc"} {
		out := v130RunEngine(t, bin, src, engine, "system_portable")
		lines := v130Lines(t, out)
		if len(lines) != len(want) {
			t.Fatalf("%s: got %d lines, want %d:\n%s", engine, len(lines), len(want), out)
		}
		for i, w := range want {
			if lines[i] != w {
				t.Errorf("%s: line %d = %q, want %q (full output:\n%s)", engine, i, lines[i], w, out)
			}
		}
	}
}

func TestPhaseV130_PortableRandomBothEngines(t *testing.T) {
	bin := buildKarkain(t)
	for _, engine := range []string{"go", "kcc"} {
		out := v130RunEngine(t, bin, v130RandomSource, engine, "random_portable")
		lines := v130Lines(t, out)
		want := []string{"0", "0", "5", "1", "1", "48", "1", "ok"}
		if len(lines) != len(want) {
			t.Fatalf("%s: got %d lines, want %d:\n%s", engine, len(lines), len(want), out)
		}
		for i, w := range want {
			if lines[i] != w {
				t.Errorf("%s: line %d = %q, want %q (full output:\n%s)", engine, i, lines[i], w, out)
			}
		}
	}
}

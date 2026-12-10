// v1.2.49 — executable both-engine gates for the deterministic surfaces of
// std.time, std.random, std.log and std.system (v1.3.0 GA Condition 1).
//
// The shell-backed functions in these modules are host-dependent: CI runs the
// Test job on ubuntu-latest, where `powershell` is absent. This gate therefore
// pins the PURE surfaces added/found in this slice, which produce identical
// bytes on both engines and every host. Host-dependent functions remain named
// boundaries in the verdict ledger, not silently claimed.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const v1249Golden = "01:01:01\n00:00:00\n00:00:59\n48\n48\n3\n" +
	"[INFO] T msg\n[INFO] hello\n[WARN] careful\n[ERROR] bad\n[DEBUG] trace\n0\n"

const v1249Source = `import std.time
import std.random
import std.log
import std.system

func main() {
    print(time_duration(3661))
    print(time_duration(0))
    print(time_duration(59))
    print(random_seeded(42, 100))
    print(random_seeded(42, 100))
    print(random_seeded(7, 6))
    print(log_format("INFO", "msg", "T"))
    log_info("hello")
    log_warn("careful")
    log_error("bad")
    log_debug("trace")
    print(len(get_args()))
}
`

func v1249Write(t *testing.T, src string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "main.kark")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPhaseV1249_OSStdlibBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := v1249Write(t, v1249Source)
	env := []string{"KARKAIN_STDLIB=" + filepath.Join(repoRoot(t), "stdlib")}
	for _, eng := range []string{"go", "kcc"} {
		out, code := natNetRun(t, cli, kcc, eng, "c23", src, "", env)
		if code != 0 {
			t.Fatalf("[%s] exit %d:\n%s", eng, code, out)
		}
		if normNL(out) != v1249Golden {
			t.Errorf("[%s] golden mismatch\nwant %q\ngot  %q", eng, v1249Golden, out)
		}
	}
}

func TestPhaseV1249_SeededDeterminism(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	env := []string{"KARKAIN_STDLIB=" + filepath.Join(repoRoot(t), "stdlib")}
	cases := []struct {
		name, src, want string
	}{
		{"same_seed_repeats", `import std.random
func main() {
    int a = random_seeded(42, 1000)
    int b = random_seeded(42, 1000)
    print(a)
    print(b)
}
`, "48\n48\n"},
		{"different_seed_differs", `import std.random
func main() {
    print(random_seeded(1, 1000))
    print(random_seeded(2, 1000))
}
`, "590\n188\n"},
		{"zero_n_is_zero", `import std.random
func main() { print(random_seeded(42, 0)) }
`, "0\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := v1249Write(t, c.src)
			for _, eng := range []string{"go", "kcc"} {
				out, code := natNetRun(t, cli, kcc, eng, "c23", src, "", env)
				if code != 0 {
					t.Fatalf("[%s] exit %d:\n%s", eng, code, out)
				}
				if normNL(out) != c.want {
					t.Errorf("[%s] want %q, got %q", eng, c.want, out)
				}
			}
		})
	}
}

// TestPhaseV1249_VerdictLedgerAgrees makes the status machine-checkable: a
// module row naming this gate must exist, or the capability is not claimed.
func TestPhaseV1249_VerdictLedgerAgrees(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "docs", "inventory", "stdlib-api-verdicts.json"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, m := range []string{"std.time", "std.random", "std.log", "std.system"} {
		if !strings.Contains(text, `"`+m+`"`) {
			t.Errorf("verdict ledger has no row for %s", m)
		}
	}
	if n := strings.Count(text, "TestPhaseV1249_OSStdlibBothEngines"); n != 4 {
		t.Errorf("four module rows must name this gate, found %d", n)
	}
}

func TestPhaseV1249_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "- name: Run v1.2.49 OS stdlib gates"); n != 2 {
		t.Errorf("v1.2.49 CI step appears %d times, want 2", n)
	}
}

// Package cli — KAMA Slice 5: allocator metadata and failure behaviour.
//
// The pre-existing `alloc int[n]` indexing defect is REPRODUCED here, not
// repaired: both engines currently count the allocation as zero slots. The
// managed `free(p)` no-op contract is pinned separately so this slice cannot
// silently change deallocation. `kcc alloc-plan` prints a NON-EMITTING plan.
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func kamaSlice5Path(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(repoRoot(t), "kama", "tests", "allocator", name)
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("missing KAMA allocator fixture %s: %v", p, err)
	}
	return p
}

func kccAllocPlan(t *testing.T, kcc, path string) []string {
	t.Helper()
	out, err := exec.Command(kcc, "alloc-plan", path).CombinedOutput()
	text := string(out)
	if err != nil {
		t.Fatalf("kcc alloc-plan failed for %s: %v\n%s", path, err, text)
	}
	if !strings.Contains(text, "[ok]") {
		t.Fatalf("kcc alloc-plan produced no verdict for %s:\n%s", path, text)
	}
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "alloc ") || strings.HasPrefix(l, "free ") {
			lines = append(lines, l)
		}
	}
	return lines
}

// The defect is stated from the v1.2.44 baseline and re-measured here.
func TestKAMASlice5_AllocDefectReproducedOnBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := kamaSlice5Path(t, "defect.kark")
	for _, eng := range []string{"go", "kcc"} {
		stdout, stderr, code := v1245bRun(t, cli, kcc, eng, path, "c23")
		if code == 0 {
			t.Errorf("%s accepted the defective alloc program (stdout %q)", eng, stdout)
		}
		if combined := v1244Norm(stdout + "\n" + stderr); !strings.Contains(combined, "array index out of range") {
			t.Errorf("%s did not report the reproduced defect:\n%s", eng, combined)
		}
	}
}

func TestKAMASlice5_FreeContractUnchanged(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	body := "func main() {\n let p = alloc int[2]\n free(p)\n print(42)\n}\n"
	path := v1244Source(t, "kama5_free_contract", body)
	for _, eng := range []string{"go", "kcc"} {
		out, errOut, code := v1244Run(t, cli, kcc, eng, path)
		if code != 0 || v1244Norm(out) != "42\n" {
			t.Errorf("%s run exit %d stdout %q stderr %q", eng, code, out, errOut)
		}
		// Build and inspect immediately: both engines write C beside the same
		// source, so reading after both builds would inspect only the last one.
		if _, _, code := v1244cBuild(t, cli, kcc, eng, path); code != 0 {
			t.Fatalf("%s build failed", eng)
		}
		entries, err := os.ReadDir(filepath.Dir(path))
		if err != nil {
			t.Fatal(err)
		}
		var csrc string
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".c") || strings.HasSuffix(e.Name(), ".c23") {
				data, rerr := os.ReadFile(filepath.Join(filepath.Dir(path), e.Name()))
				if rerr == nil && strings.Contains(string(data), "int main(") {
					csrc = string(data)
					break
				}
			}
		}
		if csrc == "" {
			t.Fatalf("%s: no generated C for the free program", eng)
		}
		if !strings.Contains(csrc, "(void)(p)") {
			t.Errorf("%s: free no-op cast is gone", eng)
		}
		if strings.Contains(csrc, "free(p)") {
			t.Errorf("%s: generated C calls the real free(p)", eng)
		}
	}
}

var kamaSlice5Plans = map[string][]string{
	"fixed.kark":        {"alloc p int 2 8 arena ok", "free p noop"},
	"defect.kark":       {"alloc p int 2 8 arena ok"},
	"string_width.kark": {"alloc s string 3 16 arena ok", "free s noop"},
	"in_loop.kark":      {"alloc p int 4 8 refused loop_unbounded", "free p noop"},
}

func TestKAMASlice5_AllocatorPlanMetadata(t *testing.T) {
	_, kcc := v1244Prepare(t)
	for name, want := range kamaSlice5Plans {
		name, want := name, want
		t.Run(name, func(t *testing.T) {
			got := kccAllocPlan(t, kcc, kamaSlice5Path(t, name))
			if len(got) != len(want) {
				t.Fatalf("plan size: got %v, want %v", got, want)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Errorf("site %d: got %q, want %q (full plan %v)", i, got[i], want[i], got)
				}
			}
		})
	}
}

func TestKAMASlice5_Determinism(t *testing.T) {
	_, kcc := v1244Prepare(t)
	for name := range kamaSlice5Plans {
		p := kamaSlice5Path(t, name)
		a := strings.Join(kccAllocPlan(t, kcc, p), "|")
		b := strings.Join(kccAllocPlan(t, kcc, p), "|")
		if a != b {
			t.Errorf("%s plan is not deterministic: %q vs %q", name, a, b)
		}
	}
}

func TestKAMASlice5_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run KAMA Slice 5 allocator metadata gate") {
		t.Error("ci.yml has no dedicated step 'Run KAMA Slice 5 allocator metadata gate'")
	}
}

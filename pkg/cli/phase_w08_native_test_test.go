// W08: native .kark test migration gate.
//
// The Go test files being migrated must not simply be deleted: their
// language-visible behaviour must first run as .kark tests through the
// C-free native backend. This gate drives `kcc native-test`, checks the
// exact summary contract, and proves the failure path by running a
// deliberately failing .kark test.
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func w08Run(t *testing.T, kcc, path string) string {
	t.Helper()
	cmd := exec.Command(kcc, "native-test", path)
	cmd.Dir = filepath.Dir(path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("native-test failed: %v\n%s", err, string(out))
	}
	return string(out)
}

func TestPhaseW08_MigratedKarkTestsPassNatively(t *testing.T) {
	_, kcc := a1Prepare(t)
	path := filepath.Join(repoRoot(t), "native-tests", "kir_backend_test.kark")
	out := w08Run(t, kcc, path)
	for _, want := range []string{
		"=== Running native tests in ",
		"PASS test_let_and_int",
		"PASS test_integer_expressions",
		"PASS test_return_value",
		"PASS test_if_else",
		"PASS test_while_and_for",
		"PASS test_direct_call",
		"PASS test_string_literal_callee",
		"PASS test_array_index_callee",
		"PASS test_len_callee",
		"PASS test_concat_callee",
		"11 passed; 0 failed; 0 skipped; 11 total",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("native test output is missing %q:\n%s", want, out)
		}
	}
}

func TestPhaseW08_MainProgramKarkTestsPassNatively(t *testing.T) {
	_, kcc := a1Prepare(t)
	path := filepath.Join(repoRoot(t), "native-tests", "kir_string_test.kark")
	out := w08Run(t, kcc, path)
	for _, want := range []string{
		"PASS main_program",
		"1 passed; 0 failed; 0 skipped; 1 total",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("native string test output is missing %q:\n%s", want, out)
		}
	}
}

func TestPhaseW08_ArrayMainProgramKarkTestPassesNatively(t *testing.T) {
	_, kcc := a1Prepare(t)
	path := filepath.Join(repoRoot(t), "native-tests", "kir_array_main_test.kark")
	out := w08Run(t, kcc, path)
	for _, want := range []string{
		"PASS main_program",
		"1 passed; 0 failed; 0 skipped; 1 total",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("native array test output is missing %q:\n%s", want, out)
		}
	}
}

func TestPhaseW08_FailingKarkTestIsReported(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir, err := os.MkdirTemp("", "karkain-w08-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "failing_test.kark")
	src := "func test_fails() {\n    assert_eq(1, 2)\n}\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := w08Run(t, kcc, path)
	if !strings.Contains(out, "FAIL test_fails") {
		t.Errorf("a failing native test was not reported:\n%s", out)
	}
	if !strings.Contains(out, "0 passed; 1 failed; 0 skipped; 1 total") {
		t.Errorf("failure summary missing:\n%s", out)
	}
}

// The migrated test must not fall back to C23: assert_eq has no native
// implementation in this slice unless the driver was extended. A compiler
// that printed "[ok]" without a real image would also pass the two gates
// above, so pin the source-level wiring of the native assertion path.
func TestPhaseW08_NativeAssertIsImplementedInKark(t *testing.T) {
	root := repoRoot(t)
	for _, file := range []string{"native_value.kark", "main.kark"} {
		data, err := os.ReadFile(filepath.Join(root, "src", "compiler", file))
		if err != nil {
			t.Fatal(err)
		}
		needles := []string{"fname == \"assert_eq\""}
		if file == "main.kark" {
			needles = []string{"command == \"native-test\"", "func runNativeTests"}
		}
		for _, needle := range needles {
			if !strings.Contains(string(data), needle) {
				t.Errorf("%s is missing %q", file, needle)
			}
		}
	}
}

package cli

import (
	"os/exec"
	"strings"
	"testing"
)

// TestPhaseV1260_KccExplainParity proves that the .kark explain registry owned
// by kcc (src/compiler/explain.kark) matches the Go oracle for every
// registered code, in both exact and lowercase form, and that an unknown code
// is rejected. The Go implementation stays in place as the oracle: migration
// is ownership transfer, not deletion.
func TestPhaseV1260_KccExplainParity(t *testing.T) {
	root := repoRoot(t)
	kcc, err := buildKCC(root, nil)
	if err != nil {
		t.Fatalf("build kcc: %v", err)
	}
	run := func(args ...string) string {
		t.Helper()
		out, err := exec.Command(kcc, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("kcc %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return strings.TrimRight(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
	}

	for _, e := range errorRegistry {
		want, ok := explainCode(e.Code)
		if !ok {
			t.Fatalf("oracle does not explain %q", e.Code)
		}
		if got := run("explain", e.Code); got != want {
			t.Errorf("kcc explain %s:\n got %q\nwant %q", e.Code, got, want)
		}
		lower := strings.ToLower(e.Code)
		if lower != e.Code {
			if got := run("explain", lower); got != want {
				t.Errorf("kcc explain %s (lowercase):\n got %q\nwant %q", lower, got, want)
			}
		}
	}

	listOut, err := exec.Command(kcc, "explain", "--list").CombinedOutput()
	if err != nil {
		t.Fatalf("kcc explain --list: %v\n%s", err, listOut)
	}
	if got, want := strings.ReplaceAll(string(listOut), "\r\n", "\n"), ExplainListText(); got != want {
		t.Errorf("kcc explain --list mismatch: got %d bytes, want %d bytes", len(got), len(want))
	}

	out, _ := exec.Command(kcc, "explain", "NOPE-NOT-A-CODE").CombinedOutput()
	if !strings.Contains(string(out), "unknown error code") {
		t.Errorf("kcc explain of an unknown code should reject, got %q", out)
	}
}

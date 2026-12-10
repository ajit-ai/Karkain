package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestPhaseV1247_ is the mechanical gate for v1.2.47 (status reconciliation
// and owner numbering). It reads the three authoritative documents rather than
// a transcription of them, so a stale or mis-encoded record fails the gate.
// A golden copied from this file would pass while the documents were wrong.

func v1247Read(t *testing.T, rel ...string) string {
	t.Helper()
	parts := append([]string{repoRoot(t)}, rel...)
	b, err := os.ReadFile(filepath.Join(parts...))
	if err != nil {
		t.Fatalf("read %v: %v", rel, err)
	}
	return string(b)
}

func v1247RequireAll(t *testing.T, where, text string, needles ...string) {
	t.Helper()
	for _, n := range needles {
		if !strings.Contains(text, n) {
			t.Errorf("%s is missing %q", where, n)
		}
	}
}

func TestPhaseV1247_NumberingRecordIsComplete(t *testing.T) {
	doc := v1247Read(t, "docs", "audit", "V1.2.X-REMAINING-WORK-PLAN.md")

	v1247RequireAll(t, "work plan", doc,
		"OWNER-NUMBERED v1.2.47-v1.2.56",
		"All ten are v1.3.0 GA prerequisite work",
		"v1.3.0 GA is achieved",
		"VERSION` stays `1.2.0",
	)

	// Encoding discipline: this document shipped with cp1252/UTF-8
	// double-encoded fragments (Â§, â€”). The gate must fail if they return.
	for _, bad := range []string{"Â§", "â€", "\ufffd"} {
		if strings.Contains(doc, bad) {
			t.Errorf("work plan contains mojibake %q", bad)
		}
	}

	// Exactly ten numbered rows, one per increment, not merely ten mentions
	// scattered in prose. A gate counting mentions cannot detect a missing row.
	row := regexp.MustCompile(`^\|\s+\*\*v1\.2\.(\d+)\*\*\s+\|`)
	seen := map[string]bool{}
	for _, line := range strings.Split(doc, "\n") {
		m := row.FindStringSubmatch(strings.TrimSpace(line))
		if m != nil {
			seen[m[1]] = true
		}
	}
	for i := 47; i <= 56; i++ {
		n := fmt.Sprintf("%d", i)
		if !seen[n] {
			t.Errorf("numbered work queue has no row for v1.2.%s", n)
		}
	}
	if len(seen) != 10 {
		t.Errorf("numbered work queue has %d distinct rows, want exactly 10: %v", len(seen), seen)
	}

	// No extra numbered increment was invented past the owner's ten.
	for n := range seen {
		if n != "" && (len(n) > 2 || n < "47" || n > "56") {
			t.Errorf("unexpected numbered row v1.2.%s in work queue", n)
		}
	}
}

func TestPhaseV1247_AuthoritiesAgree(t *testing.T) {
	control := v1247Read(t, "docs", "audit", "KARKAIN-IMPLEMENTATION-CONTROL.md")
	checklist := v1247Read(t, "docs", "release", "v1.3.0-CHECKLIST.md")
	plan := v1247Read(t, "docs", "audit", "KARKAIN-VERSION-PLAN.md")

	v1247RequireAll(t, "implementation control", control,
		"Owner numbering decision (2026-12-10, v1.2.47)",
		"v1.2.47`–`v1.2.56",
		"Current state (2026-12-10",
	)
	v1247RequireAll(t, "v1.3.0 checklist", checklist,
		"Owner numbering of the remaining work (2026-12-10)",
		"All ten are v1.3.0 GA work",
		"v1.2.47`–`v1.2.56",
	)
	v1247RequireAll(t, "version plan", plan,
		"Owner numbering decision (2026-12-10, v1.2.47)",
		"v1.2.47`–`v1.2.56",
		"181–184 stay reserved",
	)

	for i := 47; i <= 56; i++ {
		want := fmt.Sprintf("v1.2.%d", i)
		for name, text := range map[string]string{
			"implementation control": control,
			"v1.3.0 checklist":       checklist,
			"version plan":           plan,
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not name %s", name, want)
			}
		}
	}
}

func TestPhaseV1247_CIWiringIsPresent(t *testing.T) {
	ci := v1247Read(t, ".github", "workflows", "ci.yml")
	if !strings.Contains(ci, "- name: Run v1.2.47 status reconciliation gate") {
		t.Error("ci.yml has no dedicated v1.2.47 step; a gate that only runs incidentally is not a gate")
	}
	if !strings.Contains(ci, "go test ./pkg/cli/ -run 'TestPhaseV1247_'") {
		t.Error("ci.yml v1.2.47 step does not run the TestPhaseV1247_ pattern")
	}
}

func TestPhaseV1247_NoPrematureReleaseClaim(t *testing.T) {
	doc := v1247Read(t, "docs", "audit", "V1.2.X-REMAINING-WORK-PLAN.md")
	v1247RequireAll(t, "work plan", doc,
		"no v1.3.0 tag or release exists",
		"v1.3.0 is not an eleventh work item",
	)
	if v := strings.TrimSpace(v1247Read(t, "VERSION")); v != "1.2.0" {
		t.Errorf("VERSION = %q, want 1.2.0 until the authorized release-prep slice", v)
	}
}

// Package cli — v1.3.0 release-document consistency gate.
//
// The release checklist, version plan and SPEC are the authoritative release
// contract. This test pins the reconciled facts so stale PR states or a
// reintroduced future version series fail automatically.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func v130Doc(t *testing.T, parts ...string) string {
	t.Helper()
	p := filepath.Join(append([]string{repoRoot(t)}, parts...)...)
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPhaseV130_Docs_ReleaseChecklistReconciled(t *testing.T) {
	w := v130Doc(t, "docs", "release", "v1.3.0-CHECKLIST.md")
	if strings.Contains(w, "PR #125 open") {
		t.Error("PR #125 is merged; checklist still calls it open")
	}
	if !strings.Contains(w, "v1.2.46") {
		t.Error("checklist does not record v1.2.46 as the v1.2.x endpoint")
	}
	if strings.Contains(w, "the active v1.2.x line now runs to **v1.2.36**") {
		t.Error("checklist still records v1.2.36 as the active endpoint")
	}
}

func TestPhaseV130_Docs_NoFutureLanguageSeries(t *testing.T) {
	w := v130Doc(t, "docs", "audit", "KARKAIN-VERSION-PLAN.md")
	for _, version := range []string{"v1.4.0", "v1.5.0", "v1.6.0", "v2.0.0"} {
		line := ""
		for _, l := range strings.Split(w, "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), "| "+version+" |") {
				line = l
				break
			}
		}
		if line == "" {
			t.Errorf("version plan has no %s row", version)
			continue
		}
		if !strings.Contains(line, "Historical / non-authoritative") && !strings.Contains(line, "Carried / retired") {
			t.Errorf("%s is still presented as an active language series: %s", version, line)
		}
	}
}

func TestPhaseV130_Docs_GateWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(raw), "Run v1.3.0 release-document gate") != 2 {
		t.Error("release-document gate must be a step in both required jobs")
	}
}

// Package cli — CI/CD stabilisation gate.
//
// Guards the workflow contract that replaced ad-hoc full-CI dispatches:
// develop-targeted PRs get validation, duplicate validation runs are
// superseded safely, intentional manual dispatch remains available, and no
// repository script launches CI/CD implicitly.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func cicdWorkflow(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPhaseCICD_PRValidationOnDevelop(t *testing.T) {
	w := cicdWorkflow(t)
	idx := strings.Index(w, "pull_request:")
	if idx < 0 {
		t.Fatal("ci.yml has no pull_request trigger")
	}
	section := w[idx : idx+200]
	if !strings.Contains(section, "branches: [main, develop]") {
		t.Errorf("pull_request does not validate develop-targeted PRs:\n%s", section)
	}
}

func TestPhaseCICD_SafeConcurrency(t *testing.T) {
	w := cicdWorkflow(t)
	for _, phrase := range []string{
		"concurrency:",
		"cancel-in-progress:",
		"github.event_name == 'pull_request'",
		"github.ref != 'refs/heads/main'",
	} {
		if !strings.Contains(w, phrase) {
			t.Errorf("concurrency guard is missing %q", phrase)
		}
	}
	// Manual dispatch must remain available for intentional diagnostics.
	if !strings.Contains(w, "workflow_dispatch:") {
		t.Error("workflow_dispatch was removed")
	}
}

func TestPhaseCICD_RequiredJobsPreserved(t *testing.T) {
	w := cicdWorkflow(t)
	for _, job := range []string{
		"changes:", "docs:", "pr-fast:", "test:", "kcc-whole-tree:",
		"bootstrap-closure:", "phase154-closure:", "build:", "release:",
	} {
		if !strings.Contains(w, "\n  "+job) {
			t.Errorf("required job %q missing", job)
		}
	}
	// The two discovery jobs stay non-gating and off the normal PR path.
	for _, phrase := range []string{
		"if: github.event_name == 'schedule' || github.event_name == 'workflow_dispatch'",
		"discovery, non-gating",
	} {
		if !strings.Contains(w, phrase) {
			t.Errorf("non-gating discovery contract missing %q", phrase)
		}
	}
}

func TestPhaseCICD_HeavySelfCheckHasOuterBudget(t *testing.T) {
	w := cicdWorkflow(t)
	idx := strings.Index(w, "TestPhase146_|TestPhase146B")
	if idx < 0 {
		t.Fatal("Phase 146 generics gate step missing")
	}
	section := w[idx : idx+260]
	// The SelfCheck subtest allows 600s for the inner `karkain check` child.
	// Go's default 10m package timeout can fire first on a slower runner and
	// turn a passing gate into a harness timeout (develop push run #1166).
	// The outer budget must be strictly larger; the inner 600s gate stays.
	if !strings.Contains(section, "-timeout 30m") {
		t.Errorf("Phase 146 step has no outer timeout budget:\n%s", section)
	}
}

func TestPhaseCICD_NoImplicitDispatchInScripts(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "scripts")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		p := filepath.Join(dir, e.Name())
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			t.Fatal(rerr)
		}
		s := string(b)
		for _, bad := range []string{"workflow_dispatch", "actions/workflows/ci.yml/dispatches", "gh workflow run"} {
			if strings.Contains(s, bad) {
				t.Errorf("%s can launch CI/CD implicitly via %q", e.Name(), bad)
			}
		}
	}
}

func TestPhaseCICD_GateIsWiredInCI(t *testing.T) {
	w := cicdWorkflow(t)
	if strings.Count(w, "Run CI/CD workflow contract gate") != 2 {
		t.Error("workflow contract gate must be a step in both required jobs")
	}
}

func promotionWorkflow(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "promotion.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPhaseCICD_PromotionOnlyForDevelopPushOrDispatch(t *testing.T) {
	w := promotionWorkflow(t)
	want := "if: github.event_name == 'workflow_dispatch' || (github.event_name == 'push' && github.ref == 'refs/heads/develop')"
	if !strings.Contains(w, want) {
		t.Errorf("promotion job lacks the explicit two-event guard:\n%s", w)
	}
	if strings.Contains(w, "pull_request:") {
		t.Error("promotion workflow must not have a pull_request trigger")
	}
	if !strings.Contains(w, "workflow_dispatch:") {
		t.Error("owner-initiated promotion dispatch was removed")
	}
	if !strings.Contains(w, "branches: [develop]") {
		t.Error("promotion push trigger is not limited to develop")
	}
}

func TestPhaseCICD_PromotionPreservesSafetyGuards(t *testing.T) {
	w := promotionWorkflow(t)
	for _, phrase := range []string{
		"secrets.PROMOTION_TOKEN || secrets.GITHUB_TOKEN",
		"gh pr list --base main --head develop --state open",
		"gh pr comment",
		"gh pr create --base main --head develop",
	} {
		if !strings.Contains(w, phrase) {
			t.Errorf("promotion safety guard missing %q", phrase)
		}
	}
	if strings.Contains(w, "gh pr merge") {
		t.Error("promotion workflow must never merge a PR")
	}
}

// Package cli — governance gate for the mandatory develop -> main promotion.
//
// The promotion workflow is part of the repository contract, not a suggestion.
// These tests pin the success-only trigger, exact-commit targeting,
// history-preserving merge behavior, failure handling, the no-force-push
// invariant, and the mandatory OpenCode post-merge verification procedure.
package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func promotionDoc(t *testing.T, parts ...string) string {
	t.Helper()
	p := filepath.Join(append([]string{repoRoot(t)}, parts...)...)
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPhasePromotion_WorkflowSuccessOnlyTrigger(t *testing.T) {
	w := promotionDoc(t, ".github", "workflows", "promotion.yml")
	for _, want := range []string{
		"name: Automatic Promotion",
		"workflow_run:",
		"workflows: [\"CI/CD\"]",
		"types: [completed]",
		"branches: [develop]",
		"conclusion == 'success'",
		"head_branch == 'develop'",
		"event == 'push'",
	} {
		if !strings.Contains(w, want) {
			t.Errorf("promotion workflow is missing success-only trigger %q", want)
		}
	}
	if strings.Contains(w, "branches: [main]") {
		t.Error("promotion workflow must not trigger on main CI")
	}
}

func TestPhasePromotion_ExactCommitTargeting(t *testing.T) {
	w := promotionDoc(t, ".github", "workflows", "promotion.yml")
	for _, want := range []string{
		"PROMOTED_SHA: ${{ github.event.workflow_run.head_sha }}",
		"git fetch origin \"$PROMOTED_SHA\"",
		"dev_sha=$(git rev-parse \"$PROMOTED_SHA\")",
		"main already contains promoted commit $dev_sha",
		"contained in the merge result",
	} {
		if !strings.Contains(w, want) {
			t.Errorf("promotion workflow is missing exact-commit guard %q", want)
		}
	}
}

func TestPhasePromotion_HistoryPreservingNoForcePush(t *testing.T) {
	w := promotionDoc(t, ".github", "workflows", "promotion.yml")
	for _, want := range []string{
		"git checkout -B main \"$main_sha\"",
		"git merge --no-edit \"$dev_sha\"",
		"git push origin main:main",
		"NO --force: shared history is never rewritten",
	} {
		if !strings.Contains(w, want) {
			t.Errorf("promotion workflow is missing history-safe operation %q", want)
		}
	}
	// Check actual commands, not explanatory comments: the workflow must say
	// "NO --force", so a raw substring scan would be a false positive.
	forbidden := regexp.MustCompile(`(?m)^\s*git (?:push\b[^\n]*\s(?:-f|--force)\b|reset\b)`)
	if m := forbidden.FindString(w); m != "" {
		t.Errorf("promotion workflow contains forbidden history rewrite: %q", strings.TrimSpace(m))
	}
}

func TestPhasePromotion_FailureHandling(t *testing.T) {
	w := promotionDoc(t, ".github", "workflows", "promotion.yml")
	for _, want := range []string{
		"promotion merge conflict for $dev_sha; owner intervention required",
		"promoted commit $dev_sha is not contained in the merge result",
		"exit 1",
	} {
		if !strings.Contains(w, want) {
			t.Errorf("promotion workflow is missing failure handling %q", want)
		}
	}
}

func TestPhasePromotion_AGENTSMandatoryProcedure(t *testing.T) {
	raw := promotionDoc(t, "AGENTS.md")
	for _, want := range []string{
		"Automatic promotion is the only normal promotion process",
		"Mandatory OpenCode post-merge promotion verification",
		"CI/CD` push run on that exact develop commit",
		"Automatic Promotion` workflow ran for that same commit",
		"main` contains that promoted commit",
		"both branch SHAs",
		"promotion workflow",
		"run URL",
		"P0 repository",
		"beginning of every new task",
	} {
		if !strings.Contains(raw, want) {
			t.Errorf("AGENTS.md is missing mandatory procedure item %q", want)
		}
	}
	for _, forbidden := range []string{
		"Promotion to `main` is a separate,",
		"owner-controlled manual PR; no automation creates it",
	} {
		if strings.Contains(raw, forbidden) {
			t.Errorf("AGENTS.md still contains the contradictory manual rule %q", forbidden)
		}
	}
}

func TestPhasePromotion_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "Run automatic promotion governance gate"); n != 2 {
		t.Errorf("promotion governance gate appears %d times in ci.yml, want 2", n)
	}
}

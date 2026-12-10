// Package cli — governance gate for automatic develop -> main promotion.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhasePromotion_WorkflowIsAutomatic(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "promotion.yml"))
	if err != nil {
		t.Fatal(err)
	}
	w := string(raw)
	for _, want := range []string{
		"name: Automatic Promotion",
		"workflow_run:",
		"workflows: [\"CI/CD\"]",
		"branches: [develop]",
		"conclusion == 'success'",
		"head_branch == 'develop'",
		"event == 'push'",
		"git push origin main:main",
		"git merge --no-edit \"$dev_sha\"",
		"no history rewrite",
		"git config user.name \"Ajit Kumar\"",
		"git config user.email \"ajitjava2@gmail.com\"",
	} {
		if !strings.Contains(w, want) {
			t.Errorf("promotion workflow is missing %q", want)
		}
	}
	if strings.Contains(w, "pull-requests: write") {
		t.Error("automatic promotion must not depend on creating a promotion PR")
	}
}

func TestPhasePromotion_GovernanceRecordReconciled(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	a := string(raw)
	if !strings.Contains(a, "Automatic promotion is the rule") {
		t.Error("AGENTS.md does not record automatic promotion as the rule")
	}
	if strings.Contains(a, "Promotion from `develop` to `main` is **owner-controlled and manual**") {
		t.Error("AGENTS.md still records manual-only promotion as current policy")
	}
}

func TestPhasePromotion_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "Run automatic promotion governance gate"); n != 2 {
		t.Errorf("promotion governance gate appears %d times, want 2", n)
	}
}

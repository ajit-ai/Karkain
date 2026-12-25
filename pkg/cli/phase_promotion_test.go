// Package cli -- governance gate for owner-controlled develop -> main promotion.
//
// Supersedes the former automatic-promotion gate. Under the authoritative
// Karkain Git & CI/CD Governance Policy (`docs/audit/KARKAIN-GIT-CICD-GOVERNANCE.md`):
// CI validates code but never authorizes merges, and no workflow, Action,
// bot or agent may independently merge develop into main or publish a release.
package cli

import (
	"os"
	"path/filepath"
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

func TestPhasePromotion_NoAutomaticPromotionWorkflow(t *testing.T) {
	root := repoRoot(t)
	workflows := filepath.Join(root, ".github", "workflows")
	if _, err := os.Stat(filepath.Join(workflows, "promotion.yml")); err == nil {
		t.Error(".github/workflows/promotion.yml still exists; automatic promotion must be disabled")
	}
	entries, err := os.ReadDir(workflows)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || (!strings.HasSuffix(e.Name(), ".yml") && !strings.HasSuffix(e.Name(), ".yaml")) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(workflows, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		w := string(data)
		if strings.Contains(w, "name: Automatic Promotion") || strings.Contains(w, "Automatic Promotion") {
			t.Errorf("%s still declares an Automatic Promotion workflow", e.Name())
		}
		// A workflow_run-triggered workflow that pushes to main is the exact
		// prohibited automation, regardless of file name.
		if strings.Contains(w, "workflow_run:") &&
			(strings.Contains(w, "git push origin main:main") || strings.Contains(w, "git merge --no-edit") && strings.Contains(w, "refs/heads/main")) {
			t.Errorf("%s can automatically merge into main on workflow_run", e.Name())
		}
	}
}

func TestPhasePromotion_OwnerControlledPRPolicyInAGENTS(t *testing.T) {
	raw := promotionDoc(t, "AGENTS.md")
	flat := strings.Join(strings.Fields(raw), " ")
	for _, want := range []string{
		"CI success is necessary but never sufficient authorization to promote.",
		"No automatic merge or promotion is permitted.",
		"prepare a **promotion PR from `develop` to `main`**",
		"Only the repository owner explicitly authorizes promotion from `develop` to `main`.",
		"OpenCode must never merge a PR",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("AGENTS.md is missing owner-controlled promotion clause %q", want)
		}
	}
	for _, forbidden := range []string{
		"Automatic promotion is the only normal promotion process",
		"Mandatory OpenCode post-merge promotion verification",
		"Automatic Promotion` workflow ran for that same commit",
	} {
		if strings.Contains(raw, forbidden) {
			t.Errorf("AGENTS.md still contains the contradictory automatic-promotion rule %q", forbidden)
		}
	}
}

func TestPhasePromotion_ReleaseRequiresOwnerTag(t *testing.T) {
	w := promotionDoc(t, ".github", "workflows", "ci.yml")
	if !strings.Contains(w, "if: startsWith(github.ref, 'refs/tags/v')") {
		t.Error("release job must be gated on an owner-created v* tag")
	}
	if strings.Contains(w, "needs: build") == false {
		t.Error("release job must depend on the build matrix")
	}
}

func TestPhasePromotion_GovernanceRecordPresent(t *testing.T) {
	raw := promotionDoc(t, "docs", "audit", "KARKAIN-GIT-CICD-GOVERNANCE.md")
	for _, want := range []string{
		"Official Git & CI/CD Governance Policy",
		"No automatic merge or promotion is permitted.",
		"CI success is necessary but never sufficient authorization to promote.",
		"GitHub settings requiring owner intervention",
	} {
		if !strings.Contains(raw, want) {
			t.Errorf("governance record is missing %q", want)
		}
	}
}

func TestPhasePromotion_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "Run owner-controlled promotion governance gate"); n != 2 {
		t.Errorf("owner-controlled promotion governance gate appears %d times in ci.yml, want 2", n)
	}
}

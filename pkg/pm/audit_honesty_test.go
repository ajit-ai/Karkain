package pm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAuditHonesty_NotImplementedIsExplicit(t *testing.T) {
	project := t.TempDir()
	// A populated cache used to make AuditDependencies return an empty non-nil
	// slice, which the CLI reported as "No known vulnerabilities found".
	cache := filepath.Join(project, CacheModules, "sample@1.0.0")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, "sample.kark"), []byte("func main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := AuditDependencies(project); got != nil {
		t.Fatalf("AuditDependencies with populated cache = %#v, want nil (not implemented)", got)
	}
	if got := CheckLicenses(project); got != nil {
		t.Fatalf("CheckLicenses with populated cache = %#v, want nil (not implemented)", got)
	}
	if got := AuditDependencies(filepath.Join(project, "missing")); got != nil {
		t.Fatalf("AuditDependencies without cache = %#v, want nil", got)
	}
	if got := CheckLicenses(filepath.Join(project, "missing")); got != nil {
		t.Fatalf("CheckLicenses without cache = %#v, want nil", got)
	}
}

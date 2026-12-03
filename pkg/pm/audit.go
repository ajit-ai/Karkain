package pm

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// VulnReport describes a known vulnerability.
type VulnReport struct {
	Name     string
	Version  string
	Advisory string
	Fix      string
}

// VerifyResult describes integrity check of one package.
type VerifyResult struct {
	Name    string
	Version string
	Valid   bool
	Error   string
}

// AuditDependencies reports known vulnerabilities. No advisory database is
// configured yet, so a nil result is the explicit "not implemented" signal.
// An empty non-nil result would let the CLI claim "No known vulnerabilities
// found" from an empty database, which is exactly the false assurance KPM-005
// forbids. The result therefore does not depend on whether a cache directory
// happens to exist.
func AuditDependencies(projectDir string) []VulnReport {
	_ = projectDir
	return nil
}

// CheckLicenses reports license-compatibility warnings. License analysis is
// not implemented; nil is the explicit "not implemented" signal, so the CLI
// must not print "All licenses compatible" from an empty slice.
func CheckLicenses(projectDir string) []string {
	_ = projectDir
	return nil
}

// VerifyIntegrity verifies checksums of all cached dependencies.
func VerifyIntegrity(projectDir string) []VerifyResult {
	var results []VerifyResult

	lockPath := filepath.Join(projectDir, LockFileName)
	lockfile, err := ReadLockFile(lockPath)
	if err != nil {
		return []VerifyResult{{
			Name:    "(lock file)",
			Version: "",
			Valid:   false,
			Error:   fmt.Sprintf("cannot read lock file: %v", err),
		}}
	}

	for _, pkg := range lockfile.Packages {
		dep := Dependency{Name: pkg.Name, Version: pkg.Version, Source: pkg.Source, URL: pkg.URL}
		cacheDir := filepath.Join(projectDir, CacheModules, cacheDirName(dep, pkg.Rev))
		if _, err := os.Stat(cacheDir); os.IsNotExist(err) {
			results = append(results, VerifyResult{
				Name:    pkg.Name,
				Version: pkg.Version,
				Valid:   false,
				Error:   "not cached — run 'karkain pkg fetch'",
			})
			continue
		}

		if pkg.Checksum == "" {
			results = append(results, VerifyResult{
				Name:    pkg.Name,
				Version: pkg.Version,
				Valid:   true,
			})
			continue
		}

		computed, err := ComputeDirChecksum(cacheDir)
		if err != nil {
			results = append(results, VerifyResult{
				Name:    pkg.Name,
				Version: pkg.Version,
				Valid:   false,
				Error:   fmt.Sprintf("checksum computation failed: %v", err),
			})
			continue
		}

		if computed != pkg.Checksum {
			results = append(results, VerifyResult{
				Name:    pkg.Name,
				Version: pkg.Version,
				Valid:   false,
				Error:   fmt.Sprintf("checksum mismatch: expected %s, got %s", pkg.Checksum[:16]+"...", computed[:16]+"..."),
			})
			continue
		}

		results = append(results, VerifyResult{
			Name:    pkg.Name,
			Version: pkg.Version,
			Valid:   true,
		})
	}

	return results
}

func parseCacheEntryName(name string) (string, string) {
	// "math@1.2.3" -> "math", "1.2.3"
	idx := strings.LastIndex(name, "@")
	if idx < 0 {
		return "", ""
	}
	return name[:idx], name[idx+1:]
}

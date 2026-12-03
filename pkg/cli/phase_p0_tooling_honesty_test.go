// P0 tooling honesty: audit and licence reporting must not claim safety from
// an empty or missing database, and the VS Code formatter provider must return
// the rewritten file rather than the CLI's status line.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhaseP0_AuditHonesty(t *testing.T) {
	bin := buildKarkain(t)
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "karkain.toml"),
		[]byte("[package]\nname = \"p0-audit\"\nversion = \"0.1.0\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(project, ".karkain", "cache", "sample@1.0.0")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, "sample.kark"), []byte("func main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		args    []string
		mustSay string
		mustNot string
	}{
		{"audit", []string{"pkg", "audit"}, "not implemented", "No known vulnerabilities found"},
		{"audit-json", []string{"pkg", "audit", "--json"}, "not_implemented", `"No known vulnerabilities found"`},
		{"licenses", []string{"pkg", "audit", "--licenses"}, "not implemented", "All licenses compatible"},
		{"licenses-json", []string{"pkg", "audit", "--json", "--licenses"}, "not_implemented", "All licenses compatible"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, code := p0Run(bin, project, nil, tc.args...)
			if code == 0 {
				t.Fatalf("%v exited 0; want a non-zero 'not implemented' status\n%s", tc.args, out)
			}
			if !strings.Contains(out, tc.mustSay) {
				t.Fatalf("%v output %q lacks %q", tc.args, out, tc.mustSay)
			}
			if strings.Contains(out, tc.mustNot) {
				t.Fatalf("%v output %q contains false assurance %q", tc.args, out, tc.mustNot)
			}
		})
	}
}

func TestPhaseP0_VSCodeFormatterReturnsFileContent(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "editors", "vscode", "extension.js"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(data)
	// A name-only check would have passed with the broken provider: it called
	// `karkain fmt` and returned stdout ("formatted.") as the whole document.
	if !strings.Contains(src, "readFile(path, 'utf8')") {
		t.Error("document formatting provider does not read back the rewritten file")
	}
	if strings.Contains(src, "resolve(stdout ? String(stdout) : null)") {
		t.Error("document formatting provider still returns the CLI status line as document text")
	}
}

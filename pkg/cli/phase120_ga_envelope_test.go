package cli

// Phase 120 — GA Envelope gate.
//
// This suite guards the Phase 120 GA Envelope invariants: a release pipeline
// that can be triggered manually and that produces the certified 13-archive
// set, a deterministic unit-test job (packages run sequentially, mitigating
// the Phase 107 concurrency flake), honest install documentation matching the
// certified archives, the developer-preview status pointer, the owner
// attribution files, and the unchanged v1.0.0 identity.

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// gaMatrixSpecs is the single source of truth for the certified 13-archive
// release matrix (matching ALL_MATRIX in .github/workflows/ci.yml and the
// archive table in installation.rst). Its names derive from VERSION so a
// version flip does not silently stale the pinning gate.
type gaMatrixSpec struct {
	goos, goarch, ext, format string
}

func gaMatrix() []gaMatrixSpec {
	return []gaMatrixSpec{
		{"windows", "amd64", ".exe", "zip"},
		{"windows", "arm64", ".exe", "zip"},
		{"linux", "amd64", "", "tar.gz"},
		{"linux", "arm64", "", "tar.gz"},
		{"linux", "arm", "", "tar.gz"},
		{"linux", "386", "", "tar.gz"},
		{"linux", "ppc64le", "", "tar.gz"},
		{"linux", "s390x", "", "tar.gz"},
		{"darwin", "amd64", "", "tar.gz"},
		{"darwin", "arm64", "", "tar.gz"},
		{"freebsd", "amd64", "", "tar.gz"},
		{"netbsd", "amd64", "", "tar.gz"},
		{"openbsd", "amd64", "", "tar.gz"},
	}
}

func certifiedArchives(t *testing.T) []string {
	t.Helper()
	ver := strings.TrimSpace(mustRead(t, filepath.Join(repoRoot(t), "VERSION")))
	archives := make([]string, 0, 13)
	for _, s := range gaMatrix() {
		archives = append(archives, fmt.Sprintf("karkain-v%s-%s-%s.%s", ver, s.goos, s.goarch, s.format))
	}
	return archives
}

// TestPhase120_GaEnvelope assembles the whole Phase 120 gate.
func TestPhase120_GaEnvelope(t *testing.T) {
	bin := buildPreviewBinary(t)
	root := repoRoot(t)

	t.Run("VersionIdentity", func(t *testing.T) {
		out, err := runBin(t, bin, t.TempDir(), "--version")
		if err != nil {
			t.Fatalf("karkain --version failed: %v\n%s", err, out)
		}
		for _, want := range []string{"Karkain Compiler v1.2.0", "Stable Build"} {
			if !strings.Contains(out, want) {
				t.Errorf("--version does not contain %q: %s", want, out)
			}
		}
		if ver := strings.TrimSpace(mustRead(t, filepath.Join(root, "VERSION"))); ver != "1.2.0" {
			t.Errorf("VERSION = %q, want %q", ver, "1.2.0")
		}
	})

	t.Run("CIWorkflow", func(t *testing.T) {
		ci := mustRead(t, filepath.Join(root, ".github", "workflows", "ci.yml"))
		// The release pipeline must be manually triggerable.
		if !strings.Contains(ci, "workflow_dispatch:") {
			t.Error("ci.yml is missing workflow_dispatch (manual release trigger)")
		}
		// Unit tests must run package-sequentially (Phase 107 flake mitigation).
		if !strings.Contains(ci, "go test -p 1 ./pkg/lexer/...") {
			t.Error("ci.yml unit-test step is not package-sequential (-p 1)")
		}
		// The dynamic ALL_MATRIX (introduced in v1.2.x CI stabilisation) must
		// carry every one of the certified 13-archive targets.
		for _, s := range gaMatrix() {
			want := fmt.Sprintf(`{"goos":"%s","goarch":"%s","ext":"%s","format":"%s"}`,
				s.goos, s.goarch, s.ext, s.format)
			if !strings.Contains(ci, want) {
				t.Errorf("ci.yml ALL_MATRIX missing %q", want)
			}
		}
		for _, bad := range []string{"armv7", "goarch: i386"} {
			if strings.Contains(ci, bad) {
				t.Errorf("ci.yml still references legacy goarch %q", bad)
			}
		}
		if !strings.Contains(ci, "- NetBSD (amd64)") || !strings.Contains(ci, "- OpenBSD (amd64)") {
			t.Error("ci.yml release body does not list NetBSD/OpenBSD")
		}
	})

	t.Run("InstallDocsMatchCertifiedArchives", func(t *testing.T) {
		doc := mustRead(t, filepath.Join(root, "docs", "source", "getting-started", "installation.rst"))
		for _, arch := range certifiedArchives(t) {
			if !strings.Contains(doc, arch) {
				t.Errorf("installation.rst missing certified archive %q", arch)
			}
		}
		for _, bad := range []string{"linux-armv7", "linux-i386"} {
			if strings.Contains(doc, bad) {
				t.Errorf("installation.rst still references legacy archive %q", bad)
			}
		}
		if !strings.Contains(doc, "13-archive set") {
			t.Error("installation.rst does not state the 13-archive set")
		}
	})

	t.Run("DeveloperPreviewPointer", func(t *testing.T) {
		doc := mustRead(t, filepath.Join(root, "docs", "source", "development", "developer-preview.rst"))
		if !strings.Contains(doc, "superseded by **Karkain 1.0.0 (Stable)**") {
			t.Error("developer-preview.rst does not point at the 1.0.0 stable status")
		}
		if !strings.Contains(doc, ":doc:`/status/index`") {
			t.Error("developer-preview.rst does not reference the current status page /status/index")
		}
	})

	t.Run("OwnerAttribution", func(t *testing.T) {
		authors := mustRead(t, filepath.Join(root, "AUTHORS"))
		if !strings.Contains(authors, "Ajit Kumar") {
			t.Error("AUTHORS does not name the maintainer")
		}
		readme := mustRead(t, filepath.Join(root, "README.md"))
		if !strings.Contains(readme, "Ajit Kumar") {
			t.Error("README.md does not credit the maintainer")
		}
		conf := mustRead(t, filepath.Join(root, "docs", "source", "conf.py"))
		if !strings.Contains(conf, `author = "Ajit Kumar"`) {
			t.Error("docs/source/conf.py does not set the author to the maintainer")
		}
	})
}
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Phase 221 made `kark new` owned by the self-hosted kcc engine. The CLI is
// routinely invoked from a brand-new directory outside the source tree (e.g.
// every Phase 135 registry consumer test), and test builds place the CLI binary
// in another temp dir. kccRepoRoot must therefore also walk from the
// compile-time source directory recorded by runtime.Caller, or `kark new`
// fails with exit 6 "cannot locate src/compiler ... (set KARKAIN_KCC)".
func TestPhaseKCCRepoRoot_FromUnrelatedCWD(t *testing.T) {
	skipIfNoCompiler(t)
	bin := buildKarkain(t)
	cwd := t.TempDir()
	cmd := exec.Command(bin, "new", "demo")
	cmd.Dir = cwd
	// Explicitly ensure no KARKAIN_KCC override masks the resolution path.
	env := make([]string, 0, len(os.Environ())+1)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "KARKAIN_KCC=") {
			env = append(env, kv)
		}
	}
	cmd.Env = append(env, "KARKAIN_KCC=")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("kark new from unrelated CWD failed: %v\n%s", err, out)
	}
	for _, rel := range []string{"demo", filepath.Join("demo", "karkain.toml"), filepath.Join("demo", "src", "main.kark")} {
		if _, serr := os.Stat(filepath.Join(cwd, rel)); serr != nil {
			t.Errorf("expected scaffold %s: %v", rel, serr)
		}
	}
}

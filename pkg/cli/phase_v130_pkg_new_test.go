package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// v1.3.0 GA Condition 4: kcc owns `karkain new <name>` scaffolding.
//
// The Go NewProject body remains the differential oracle. This gate asserts
// exact stdout parity after replacing each engine's temp cwd with a common
// token, byte-identical created files, duplicate-name refusal, and a kcc
// OWNERSHIP proof (missing KARKAIN_KCC must fail with no scaffold).

func v130NewRun(t *testing.T, bin, kccBin, cwd, engine string, extraEnv ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(bin, "new", "demo")
	cmd.Dir = cwd
	env := append(os.Environ(), "KARKAIN_ENGINE="+engine)
	if kccBin != "" {
		env = append(env, "KARKAIN_KCC="+kccBin)
	}
	env = append(env, extraEnv...)
	cmd.Env = env
	var out, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run new: %v\nstdout: %s\nstderr: %s", err, out.String(), errOut.String())
		}
	}
	text := strings.ReplaceAll(out.String()+errOut.String(), "\r\n", "\n")
	return strings.TrimRight(text, "\n") + "\n", code
}

func v130NewFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	return files
}

func TestPhaseV130_PkgNewBothEngines(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	// S1 establishes the canonical `kark` command as a byte-identical copy of
	// the shared cmd/karkain implementation; exercise that canonical name.
	karkBin := filepath.Join(t.TempDir(), "kark")
	if runtime.GOOS == "windows" {
		karkBin += ".exe"
	}
	data, err := os.ReadFile(cliBin)
	if err != nil {
		t.Fatalf("read cli binary: %v", err)
	}
	if err := os.WriteFile(karkBin, data, 0o755); err != nil {
		t.Fatalf("write kark alias: %v", err)
	}

	out := map[string]string{}
	files := map[string]map[string]string{}
	for _, engine := range []string{"go", "kcc"} {
		cwd := t.TempDir()
		text, code := v130NewRun(t, karkBin, kccBin, cwd, engine)
		if code != 0 {
			t.Fatalf("%s: kark new exited %d:\n%s", engine, code, text)
		}
		out[engine] = strings.ReplaceAll(text, cwd, "<CWD>")
		files[engine] = v130NewFiles(t, filepath.Join(cwd, "demo"))
	}
	if out["go"] != out["kcc"] {
		t.Errorf("stdout differs:\nGO:\n%s\nKCC:\n%s", out["go"], out["kcc"])
	}
	// The canonical user-facing command name must be `kark`, not `karkain`.
	if !strings.Contains(out["go"], "  kark add <dependency>\n  kark run\n") {
		t.Errorf("canonical Next steps missing 'kark':\n%s", out["go"])
	}
	if strings.Contains(out["go"], "karkain ") {
		t.Errorf("user-facing output still names legacy alias 'karkain':\n%s", out["go"])
	}
	if len(files["go"]) != 4 || len(files["kcc"]) != 4 {
		t.Fatalf("expected 4 scaffold files, got go=%d kcc=%d", len(files["go"]), len(files["kcc"]))
	}
	for name, content := range files["go"] {
		if files["kcc"][name] != content {
			t.Errorf("file %q differs:\nGO:  %q\nKCC: %q", name, content, files["kcc"][name])
		}
	}
}

func TestPhaseV130_PkgNewDuplicateAndOwnership(t *testing.T) {
	cliBin, kccBin := a1Prepare(t)
	karkBin := filepath.Join(t.TempDir(), "kark")
	if runtime.GOOS == "windows" {
		karkBin += ".exe"
	}
	data, err := os.ReadFile(cliBin)
	if err != nil {
		t.Fatalf("read cli binary: %v", err)
	}
	if err := os.WriteFile(karkBin, data, 0o755); err != nil {
		t.Fatalf("write kark alias: %v", err)
	}

	// Duplicate name is refused by both engines with the same message.
	for _, engine := range []string{"go", "kcc"} {
		cwd := t.TempDir()
		if _, code := v130NewRun(t, karkBin, kccBin, cwd, engine); code != 0 {
			t.Fatalf("%s: first new exited %d", engine, code)
		}
		text, code := v130NewRun(t, karkBin, kccBin, cwd, engine)
		if code == 0 || !strings.Contains(text, "already exists") {
			t.Errorf("%s: duplicate new gave exit %d and %q, want failure naming 'already exists'", engine, code, text)
		}
	}

	// Usage error names the canonical `kark` command.
	cwd := t.TempDir()
	usageCmd := exec.Command(karkBin, "new")
	usageCmd.Dir = cwd
	usageOut, err := usageCmd.CombinedOutput()
	if err == nil || !strings.Contains(string(usageOut), "Usage: kark new <name>") {
		t.Errorf("usage error did not name canonical 'kark': exit err %v, output %q", err, usageOut)
	}

	// Ownership proof: kcc engine with a missing kcc binary must fail and
	// print no scaffold (a silent Go fallback would succeed).
	cwd = t.TempDir()
	text, code := v130NewRun(t, karkBin, filepath.Join(cwd, "no-such-kcc.exe"), cwd, "kcc")
	if code == 0 || strings.Contains(text, "Created new project") {
		t.Errorf("kcc new silently fell back when kcc is missing: exit %d, output %q", code, text)
	}
}

func TestPhaseV130_PkgNewGateIsWiredInCI(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("read ci.yml: %v", err)
	}
	if !strings.Contains(string(data), "TestPhaseV130_PkgNew") {
		t.Error("v1.3.0 pkg-new gate is not wired in ci.yml")
	}
}

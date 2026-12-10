// P0 — module resolution reliability.
//
// The defect was path/CWD dependent: std.* imports resolved from the repository
// root but not from an example subdirectory with a relative entry path, and not
// at all from a project outside the repository. The gate drives the real CLI on
// both engines and covers relative/absolute entry paths, external projects,
// executable-adjacent stdlib discovery, transitive stdlib imports, local module
// imports and a genuine missing-module diagnostic.
package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func p0PrependTools(t *testing.T) {
	t.Helper()
	for _, dir := range []string{
		`C:\Program Files\Git\cmd`,
		`C:\Windows\System32\WindowsPowerShell\v1.0`,
		`C:\msys64\mingw64\bin`,
	} {
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			continue
		}
		if !strings.Contains(os.Getenv("PATH"), dir) {
			_ = os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		}
	}
}

func p0Write(t *testing.T, dir, name, src string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func p0Run(bin, cwd string, env []string, args ...string) (string, int) {
	cmd := exec.Command(bin, args...)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			return fmt.Sprintf("exec error: %v\n%s", err, out), -1
		}
	}
	return string(out), code
}

func p0ExpectRun(t *testing.T, bin, engine, cwd, source, want string, env []string) {
	t.Helper()
	out, code := p0Run(bin, cwd, env, "run", source, "--engine", engine)
	if code != 0 {
		t.Fatalf("[%s] run %s from %s: exit %d, output:\n%s", engine, source, cwd, code, out)
	}
	// The C23 path on Windows text-mode stdout emits CRLF; the native path
	// emits LF. Compare line structure, not the platform's terminator.
	normalized := strings.ReplaceAll(out, "\r\n", "\n")
	if !strings.Contains(normalized, want) {
		t.Fatalf("[%s] run %s: output %q does not contain %q", engine, source, out, want)
	}
}

func TestPhaseP0_ModuleResolutionReliability(t *testing.T) {
	p0PrependTools(t)
	root := repoRoot(t)
	stdlib := filepath.Join(root, "stdlib")

	cli := buildKarkain(t)
	kcc := phase95KCC(t)

	const freq = "3\n2\n1\n4"
	sub := filepath.Join(root, "examples", "02-algorithms")
	freqAbs := filepath.Join(sub, "05_frequency_count.kark")

	external := t.TempDir()
	p0Write(t, external, "karkain.toml", "[package]\nname = \"p0-external\"\nversion = \"0.1.0\"\n")
	extMain := p0Write(t, external, "main.kark",
		"import std.collections\n\nfunc main() {\n    int[] a = [4, 1, 4, 2, 4]\n    print(array_sum(a))\n    print(array_contains(a, 2))\n}\n")

	transitive := t.TempDir()
	p0Write(t, transitive, "main.kark",
		"import std.config\n\nfunc main() {\n    print(config_has(\"P0_TRANSITIVE\"))\n}\n")

	local := t.TempDir()
	p0Write(t, local, "main.kark", "import helper\n\nfunc main() {\n    print(twice(21))\n}\n")
	p0Write(t, local, "helper.kark", "func twice(x int) int {\n    return x + x\n}\n")

	missing := t.TempDir()
	p0Write(t, missing, "main.kark", "import std.does_not_exist\n\nfunc main() {\n    print(1)\n}\n")

	// Installed layout: binary and a stdlib/ tree beside it, no env override.
	installed := t.TempDir()
	binDir := filepath.Join(installed, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	installedCLI := filepath.Join(binDir, "karkain")
	if runtime.GOOS == "windows" {
		installedCLI += ".exe"
	}
	data, err := os.ReadFile(cli)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installedCLI, data, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, code := p0Run("cp", "", nil, "-R", stdlib, filepath.Join(binDir, "stdlib")); runtime.GOOS != "windows" && code != 0 {
		t.Fatalf("cp stdlib: %d %s", code, out)
	}
	if runtime.GOOS == "windows" {
		cmd := exec.Command("xcopy", stdlib, filepath.Join(binDir, "stdlib"), "/E", "/I", "/Y", "/Q")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("xcopy stdlib: %v\n%s", err, out)
		}
	}
	extProject2 := t.TempDir()
	p0Write(t, extProject2, "main.kark",
		"import std.collections\n\nfunc main() {\n    int[] a = [1, 2, 3]\n    print(array_sum(a))\n}\n")

	for _, engine := range []string{"go", "kcc"} {
		engine := engine
		t.Run(engine, func(t *testing.T) {
			// v1.2.48: the native driver now prints a bool-valued call as the
			// C23 word (true/false), so both engines must emit the SAME golden.
			// This row previously pinned the native 1/0 divergence; it is
			// corrected to the stronger parity assertion, not deleted, when
			// the divergence closed.
			boolWant := "15\ntrue"
			baseEnv := []string{
				"KARKAIN_KCC=" + kcc,
				"KARKAIN_KCC_CACHE=0",
				"KARKAIN_STDLIB=", // force canonicalisation/ancestor lookup
			}

			// A and C: repository root and subdirectory with a relative entry path.
			cwdSubEnv := append([]string{}, baseEnv...)
			p0ExpectRun(t, cli, engine, root, filepath.Join("examples", "02-algorithms", "05_frequency_count.kark"), freq, baseEnv)
			p0ExpectRun(t, cli, engine, sub, `.`+string(filepath.Separator)+"05_frequency_count.kark", freq, cwdSubEnv)

			// B: absolute entry path from the subdirectory.
			p0ExpectRun(t, cli, engine, sub, freqAbs, freq, baseEnv)

			// D: external project, explicit stdlib override, relative and absolute.
			envStd := append([]string{}, baseEnv...)
			envStd = append(envStd, "KARKAIN_STDLIB="+stdlib)
			p0ExpectRun(t, cli, engine, external, "main.kark", boolWant, envStd)
			p0ExpectRun(t, cli, engine, external, extMain, boolWant, envStd)

			// D2: external project, stdlib adjacent to the installed executable,
			// with no override at all.
			p0ExpectRun(t, installedCLI, engine, extProject2, "main.kark", "6", baseEnv)

			// Transitive stdlib import (std.config -> std.env) from outside the repo.
			if out, code := p0Run(cli, transitive, envStd, "check", "main.kark"); code != 0 {
				t.Fatalf("[%s] transitive std.config check: exit %d\n%s", engine, code, out)
			}

			// Project-local import still works.
			p0ExpectRun(t, cli, engine, local, "main.kark", "42", baseEnv)

			// A genuinely absent module is still diagnosed by name.
			out, code := p0Run(cli, missing, envStd, "check", "main.kark")
			if code == 0 || !strings.Contains(out, "does_not_exist") {
				t.Fatalf("[%s] missing module: exit %d, output %q", engine, code, out)
			}
		})
	}
}

// Package cli — v1.2.45 package 3: stdlib API audit.
//
// The capability matrix recorded nine modules as UNVERIFIED and three as
// SOURCE ONLY from an older baseline. Several have since gained gates; others
// have not. This gate makes the verdicts machine-checkable instead of prose:
// every VERIFIED/PARTIAL row must name a gate file that exists and actually
// contains the named test, and the executable witnesses and known gaps are
// pinned on both engines.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type stdlibVerdict struct {
	Module      string `json:"module"`
	Status      string `json:"status"`
	GateFile    string `json:"gate_file"`
	GatePattern string `json:"gate_pattern"`
	Note        string `json:"note"`
}

type stdlibVerdictDoc struct {
	Schema  string           `json:"schema"`
	Modules []stdlibVerdict  `json:"modules"`
}

func v1245cRegistry(t *testing.T) stdlibVerdictDoc {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "docs", "inventory", "stdlib-api-verdicts.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc stdlibVerdictDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("verdict registry is not valid JSON: %v", err)
	}
	if doc.Schema != "karkain-stdlib-api-verdicts-v1" {
		t.Errorf("unexpected schema %q", doc.Schema)
	}
	return doc
}

func TestPhaseV1245C_VerdictsAreEvidenceBacked(t *testing.T) {
	doc := v1245cRegistry(t)
	root := repoRoot(t)
	if len(doc.Modules) < 12 {
		t.Fatalf("only %d module verdicts, want at least 12", len(doc.Modules))
	}
	seen := map[string]bool{}
	for _, m := range doc.Modules {
		if seen[m.Module] {
			t.Errorf("duplicate verdict for %s", m.Module)
		}
		seen[m.Module] = true
		switch m.Status {
		case "VERIFIED", "PARTIAL":
			if m.GateFile == "" || m.GatePattern == "" {
				t.Errorf("%s is %s but names no gate", m.Module, m.Status)
				continue
			}
			data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(m.GateFile)))
			if err != nil {
				t.Errorf("%s names missing gate file %s", m.Module, m.GateFile)
				continue
			}
			if !strings.Contains(string(data), m.GatePattern) {
				t.Errorf("%s: gate file %s does not contain %s", m.Module, m.GateFile, m.GatePattern)
			}
		case "UNVERIFIED", "SOURCE_ONLY":
			if m.Note == "" {
				t.Errorf("%s is %s but gives no reason", m.Module, m.Status)
			}
			if m.GateFile != "" {
				t.Errorf("%s is %s but claims a gate", m.Module, m.Status)
			}
		default:
			t.Errorf("%s has unknown status %q", m.Module, m.Status)
		}
	}
	for _, want := range []string{"std.time", "std.random", "std.log", "std.core", "std.math", "std.system", "std.filesystem", "std.gpu", "std.async", "std.env", "std.process", "std.config"} {
		if !seen[want] {
			t.Errorf("no verdict for %s", want)
		}
	}
}

func TestPhaseV1245C_CoreAndMathWitnesses(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		name, body, want string
	}{
		{"core", "import std.core\nfunc main() { print(identity(7)) }\n", "7\n"},
		{"math", "import std.math\nfunc main() { print(math_gcd(12, 18)) }\n", "6\n"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1244Source(t, tc.name, tc.body)
			for _, eng := range []string{"go", "kcc"} {
				stdout, stderr, code := v1244Run(t, cli, kcc, eng, path)
				if code != 0 || v1244Norm(stdout) != tc.want {
					t.Errorf("%s exit %d stdout %q want %q stderr %q", eng, code, stdout, tc.want, stderr)
				}
			}
		})
	}
}

// TestPhaseV1245C_FilesystemImportGap pins the measured defect rather than
// silently raising the module to VERIFIED: std.filesystem calls env_get_or and
// therefore needs std.env imported explicitly on both engines.
func TestPhaseV1245C_FilesystemImportGap(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	alone := v1244Source(t, "fs_alone", "import std.filesystem\nfunc main() { print(1) }\n")
	for _, eng := range []string{"go", "kcc"} {
		stdout, stderr, code := v1244Run(t, cli, kcc, eng, alone)
		if code == 0 {
			t.Errorf("%s accepted std.filesystem without std.env", eng)
		}
		if combined := v1244Norm(stdout + "\n" + stderr); !strings.Contains(combined, "env_get_or") {
			t.Errorf("%s gap does not name env_get_or:\n%s", eng, combined)
		}
	}
	withEnv := v1244Source(t, "fs_with_env", "import std.env\nimport std.filesystem\nfunc main() { print(1) }\n")
	for _, eng := range []string{"go", "kcc"} {
		stdout, stderr, code := v1244Run(t, cli, kcc, eng, withEnv)
		if code != 0 || v1244Norm(stdout) != "1\n" {
			t.Errorf("%s with std.env: exit %d stdout %q stderr %q", eng, code, stdout, stderr)
		}
	}
}

func v1245cCheck(t *testing.T, cli, kcc, engine, path string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, cli, "check", path, "--engine", engine)
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("%s check could not start: %v", engine, err)
		}
	}
	if ctx.Err() != nil {
		t.Fatalf("%s check timed out on %s", engine, path)
	}
	return out.String(), code
}

func TestPhaseV1245C_SourceOnlyModulesRefused(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	for _, m := range []string{"gpu", "async"} {
		t.Run(m, func(t *testing.T) {
			path := v1244Source(t, m, "import std."+m+"\nfunc main() { print(1) }\n")
			for _, eng := range []string{"go", "kcc"} {
				_, code := v1245cCheck(t, cli, kcc, eng, path)
				if code == 0 {
					t.Errorf("%s accepted source-only std.%s", eng, m)
				}
			}
		})
	}
}

func TestPhaseV1245C_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.2.45 stdlib API audit gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.45 stdlib API audit gate'")
	}
}

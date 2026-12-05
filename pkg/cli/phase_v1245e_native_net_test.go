// Package cli — v1.2.45 package 5: native networking decision gate.
//
// The v1.2.10 decision said the native target has no socket syscalls and must
// refuse std.net by name while C23 keeps the full surface. The frozen
// TestPhaseV1210_ gate exercised only --engine go, so the kcc side of that
// decision was never gated. This gate covers both engines and both the TCP and
// UDP entry points.
package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func v1245eRun(t *testing.T, cli, kcc, engine, target, path, out string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	args := []string{"build", path, "--engine", engine, "--target", target}
	if out != "" {
		args = append(args, "-o", out)
	}
	cmd := exec.CommandContext(ctx, cli, args...)
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	var outBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &outBuf, &outBuf
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("could not start CLI: %v", err)
		}
	}
	if ctx.Err() != nil {
		t.Fatalf("build timed out: %s", path)
	}
	return outBuf.String(), code
}

func v1245eHostTarget() string {
	if runtime.GOOS == "linux" {
		return "native-x86_64-linux"
	}
	if runtime.GOOS == "darwin" {
		return "native-x86_64-macos"
	}
	return "native-x86_64-windows"
}

func TestPhaseV1245E_NativeNetworkingRefusedBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		name, body string
	}{
		{"tcp", "import std.net\nfunc main() {\n bool ep = net_endpoint(\"127.0.0.1\", 49051)\n print(ep)\n}\n"},
		{"udp", "import std.net\nfunc main() { print(udp_send_to(\"127.0.0.1\", 1, \"x\")) }\n"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1244Source(t, "net_"+tc.name, tc.body)
			for _, eng := range []string{"go", "kcc"} {
				outPath := strings.TrimSuffix(path, ".kark") + "_" + eng + ".exe"
				out, code := v1245eRun(t, cli, kcc, eng, v1245eHostTarget(), path, outPath)
				if code == 0 {
					t.Errorf("%s accepted a networking program on the native target", eng)
				}
				lower := strings.ToLower(out)
				if !strings.Contains(out, "error[K145]") {
					t.Errorf("%s refusal has no K145:\n%s", eng, out)
				}
				if !strings.Contains(lower, "network") && !strings.Contains(lower, "socket") &&
					!strings.Contains(lower, "net_") && !strings.Contains(lower, "udp_") {
					t.Errorf("%s refusal does not name the network capability:\n%s", eng, out)
				}
				if !strings.Contains(lower, "c23") {
					t.Errorf("%s refusal does not point to the C23 alternative:\n%s", eng, out)
				}
				if _, err := os.Stat(outPath); err == nil {
					t.Errorf("%s refusal wrote an image at %s", eng, outPath)
				}
			}
		})
	}
}

func TestPhaseV1245E_C23KeepsFullNetSurface(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := v1244Source(t, "net_c23", "import std.net\nfunc main() {\n bool ep = net_endpoint(\"127.0.0.1\", 49051)\n print(ep)\n}\n")
	for _, eng := range []string{"go", "kcc"} {
		out, code := v1245eRun(t, cli, kcc, eng, "c23", path, "")
		if code != 0 {
			t.Errorf("%s C23 build failed: %s", eng, out)
		}
	}
}

// TestPhaseV1245E_ChecklistIsReconciled makes the stale v1.2.10 status a gate:
// a decision that exists only in an audit note while the checklist says
// "open" is not a closed capability.
func TestPhaseV1245E_ChecklistIsReconciled(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "docs", "release", "v1.3.0-CHECKLIST.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "v1.2.45 package 5") {
		t.Error("v1.3.0 checklist does not record the package-5 networking decision gate")
	}
}

func TestPhaseV1245E_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.2.45 native networking gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.45 native networking gate'")
	}
}

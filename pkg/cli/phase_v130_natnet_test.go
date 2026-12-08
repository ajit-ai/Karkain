// Package cli — v1.2.x NAT-NET: native networking qualification.
//
// The v1.2.10 decision (frozen in TestPhaseV1245E_) refuses sockets on the
// C-free native target. This gate does not weaken that decision. It qualifies
// the address-validation capability that IS implementable in .kark and
// measures the exact native independence boundary:
//
//   - C23: full netaddr validation on both engines (executable golden).
//   - C-free native: the int port validator executes on BOTH engines;
//     the full module executes on the Go backend, while the self-hosted
//     driver refuses it by name with K145 and writes no image.
//   - sockets remain refused on native by both engines.
package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const natNetFullWant = "1\n0\n1\n0\n1\n1\n0\n0\n0\n1\n0\n0\n"
const natNetPortWant = "1\n0\n1\n0\n"

func natNetHostTarget() string {
	if runtime.GOOS == "linux" {
		return "native-x86_64-linux"
	}
	if runtime.GOOS == "darwin" {
		return "native-x86_64-macos"
	}
	return "native-x86_64-windows"
}

func natNetRun(t *testing.T, cli, kcc, engine, target, src, out string, env []string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	args := []string{"run", src, "--engine", engine}
	if target != "" {
		args = append(args, "--target", target)
	}
	if out != "" {
		args = append(args, "-o", out)
	}
	cmd := exec.CommandContext(ctx, cli, args...)
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	if len(env) > 0 {
		cmd.Env = append(cmd.Env, env...)
	}
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("timed out: %s %s %s", engine, target, src)
	}
	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	combined := strings.ReplaceAll(stdout.String(), "\r\n", "\n")
	if code != 0 {
		combined += stderr.String()
	}
	return combined, code
}

func natNetSource(t *testing.T, name, body string) string {
	t.Helper()
	dir, err := os.MkdirTemp(repoRoot(t), "natnet")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	p := filepath.Join(dir, name+".kark")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func natNetShims(t *testing.T, dir, log string) string {
	t.Helper()
	for _, name := range []string{"go", "gcc", "clang", "cl"} {
		if os.PathSeparator == '\\' {
			body := fmt.Sprintf("@echo off\r\necho %s %%* >> \"%s\"\r\nexit /b 127\r\n", strings.ToUpper(name), log)
			if err := os.WriteFile(filepath.Join(dir, name+".cmd"), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		} else {
			body := fmt.Sprintf("#!/bin/sh\necho '%s '\"$*\" >> '%s'\nexit 127\n", name, log)
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir + string(os.PathListSeparator) + os.Getenv("PATH")
}

func natNetReadLog(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return string(b)
}

func TestPhaseNATNetAddr_C23BothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := filepath.Join(repoRoot(t), "examples", "netaddr", "01_validate.kark")
	if _, err := os.Stat(src); err != nil {
		t.Fatal(err)
	}
	for _, eng := range []string{"go", "kcc"} {
		out, code := natNetRun(t, cli, kcc, eng, "c23", src, "", nil)
		if code != 0 || out != natNetFullWant {
			t.Errorf("%s C23: exit=%d stdout=%q want=%q", eng, code, out, natNetFullWant)
		}
	}
}

func TestPhaseNATNetAddr_PortValidatorCFreeBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := natNetSource(t, "port", "import std.netaddr\nfunc main() {\n"+
		" print(netaddr_valid_port(80))\n print(netaddr_valid_port(0))\n"+
		" print(netaddr_valid_port(65535))\n print(netaddr_valid_port(65536))\n}\n")
	for _, eng := range []string{"go", "kcc"} {
		out, code := natNetRun(t, cli, kcc, eng, natNetHostTarget(), src, "", nil)
		if eng == "kcc" {
			// The module contains string-taking validators the self-hosted
			// native driver cannot lower, so the whole module is refused.
			if code == 0 || !strings.Contains(out, "error[K145]") {
				t.Errorf("kcc native must refuse the module by name: exit=%d out=%q", code, out)
			}
			continue
		}
		if code != 0 || out != natNetPortWant {
			t.Errorf("%s native: exit=%d stdout=%q want=%q", eng, code, out, natNetPortWant)
		}
	}
}

func TestPhaseNATNetAddr_PortValidatorStandaloneCFree(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	// A self-contained int-only validator proves the native VALUE path itself
	// is C-free on both engines, independently of module assembly.
	src := natNetSource(t, "port_only", "int port_ok(int p) {\n"+
		" if (p < 1) { return 0 }\n if (p > 65535) { return 0 }\n return 1\n}\n"+
		"func main() {\n print(port_ok(80))\n print(port_ok(0))\n"+
		" print(port_ok(65535))\n print(port_ok(65536))\n}\n")
	for _, eng := range []string{"go", "kcc"} {
		out, code := natNetRun(t, cli, kcc, eng, natNetHostTarget(), src, "", nil)
		if code != 0 || out != natNetPortWant {
			t.Errorf("%s native int path: exit=%d stdout=%q want=%q", eng, code, out, natNetPortWant)
		}
	}
}

func TestPhaseNATNetAddr_SocketsStillRefused(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	src := natNetSource(t, "socket", "import std.net\n"+
		"func main() { print(udp_send_to(\"127.0.0.1\", 1, \"x\")) }\n")
	for _, eng := range []string{"go", "kcc"} {
		out, code := natNetRun(t, cli, kcc, eng, natNetHostTarget(), src, "", nil)
		if code == 0 || !strings.Contains(out, "error[K145]") {
			t.Errorf("%s accepted a socket on native: exit=%d out=%q", eng, code, out)
		}
	}
}

func TestPhaseNATNetAddr_PathShimIndependence(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	dir := t.TempDir()
	log := filepath.Join(dir, "tools.log")
	shimPath := natNetShims(t, dir, log)
	env := []string{"PATH=" + shimPath}

	// Positive control: the C23 path must reach gcc, so an empty shim log
	// would prove nothing about the native path.
	src := natNetSource(t, "c23_control", "import std.netaddr\nfunc main() { print(netaddr_valid_port(80)) }\n")
	_, _ = natNetRun(t, cli, kcc, "kcc", "c23", src, "", env)
	if strings.TrimSpace(natNetReadLog(t, log)) == "" {
		t.Error("positive control did not fire: gcc shim log is empty")
	}

	// The native path must not invoke gcc, go, clang or cl.
	if err := os.Remove(log); err == nil {
		_ = err
	}
	port := natNetSource(t, "native_port", "int port_ok(int p) {\n"+
		" if (p < 1) { return 0 }\n return 1\n}\nfunc main() { print(port_ok(80)) }\n")
	out, code := natNetRun(t, cli, kcc, "kcc", natNetHostTarget(), port, "", env)
	if code != 0 || out != "1\n" {
		t.Errorf("native port validator failed under shims: exit=%d out=%q", code, out)
	}
	if traced := natNetReadLog(t, log); strings.TrimSpace(traced) != "" {
		t.Errorf("native path invoked an external tool: %s", traced)
	}
}

func TestPhaseNATNetAddr_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(raw), "Run v1.2.x NAT-NET address-validation gate") != 2 {
		t.Error("NAT-NET gate must be a step in both required jobs")
	}
}

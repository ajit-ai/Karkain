// Package cli — v1.2.45 package 2: concurrency race model.
//
// The runtime has no race detector and the documentation had no happens-before
// model. This gate does not claim a detector: it pins the ordering guarantees
// that ARE supported (join, channel handoff, wait_all) with exact output on
// both engines and repeated fresh processes, pins the native refusal for
// concurrency, and asserts that the race-model section actually exists in the
// language documentation.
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

func v1245bRun(t *testing.T, cli, kcc, engine, path string, target string) (string, string, int) {
	t.Helper()
	// gcc is intermittently killed on the ~4 GB host. Retry ONLY a compiler
	// failure, never a program failure: a program's exit code is evidence.
	for attempt := 0; attempt < 3; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		cmd := exec.CommandContext(ctx, cli, "run", path, "--engine", engine, "--target", target)
		cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		cancel()
		code := 0
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else {
				t.Fatalf("%s could not start: %v", engine, err)
			}
		}
		combined := stdout.String() + "\n" + stderr.String()
		if code == 1 && (strings.Contains(combined, "C compilation failed") || strings.Contains(combined, "gcc link failed")) && attempt < 2 {
			continue
		}
		return stdout.String(), combined, code
	}
	return "", "", 1
}

func TestPhaseV1245B_HappensBeforeDeterminism(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		name, body, want string
	}{
		{
			"join_visibility",
			"func work(n) { return n * n }\nfunc main() {\n let t = spawn(work, 12)\n println(join(t))\n}\n",
			"144\n",
		},
		{
			"channel_handoff",
			"func prod(ch) {\n chanSend(ch, 10)\n chanSend(ch, 20)\n chanSend(ch, 30)\n chanClose(ch)\n}\nfunc main() {\n let ch = channel()\n spawn(prod, ch)\n println(receive(ch))\n println(receive(ch))\n println(receive(ch))\n println(receive(ch))\n}\n",
			"10\n20\n30\n0\n",
		},
		{
			"wait_all_completion",
			"func work(n) { return n }\nfunc main() {\n spawn(work, 7)\n spawn(work, 9)\n wait_all()\n println(42)\n}\n",
			"42\n",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1244Source(t, tc.name, tc.body)
			for _, eng := range []string{"go", "kcc"} {
				for run := 0; run < 3; run++ {
					stdout, stderr, code := v1245bRun(t, cli, kcc, eng, path, "c23")
					if code != 0 {
						t.Errorf("%s run %d exit %d\nstdout:\n%s\nstderr:\n%s", eng, run, code, stdout, stderr)
						continue
					}
					if got := v1244Norm(stdout); got != tc.want {
						t.Errorf("%s run %d stdout %q, want %q", eng, run, got, tc.want)
					}
				}
			}
		})
	}
}

func TestPhaseV1245B_NativeConcurrencyRefusedBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := v1244Source(t, "natrefused", "func work(n) { return n }\nfunc main() {\n let t = spawn(work, 1)\n println(join(t))\n}\n")
	host := "native-x86_64-windows"
	if runtime.GOOS == "linux" {
		host = "native-x86_64-linux"
	} else if runtime.GOOS == "darwin" {
		host = "native-x86_64-macos"
	}
	for _, eng := range []string{"go", "kcc"} {
		stdout, stderr, code := v1245bRun(t, cli, kcc, eng, path, host)
		if code == 0 {
			t.Errorf("%s accepted a concurrency program on the native target", eng)
		}
		lower := strings.ToLower(stdout + "\n" + stderr)
		if !strings.Contains(lower, "spawn") {
			t.Errorf("%s refusal does not name the construct:\n%s", eng, stdout+"\n"+stderr)
		}
	}
}

// TestPhaseV1245B_RaceModelIsDocumented makes the documentation half of the
// package a gate: a race model that exists only in a plan is not a contract.
func TestPhaseV1245B_RaceModelIsDocumented(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "docs", "source", "language", "concurrency.rst"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{
		"Race model",
		"join(task)",
		"send",
		"receive",
		"no race detection",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("concurrency.rst does not document %q", want)
		}
	}
}

func TestPhaseV1245B_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.2.45 race model gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.45 race model gate'")
	}
}

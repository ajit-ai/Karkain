package bootstrap

import (
	"os"
	"strings"
	"testing"
	"time"
)

// Gate for the Stage-2 transpile timeout corrective. The measured defect was
// three consecutive `signal: killed` failures exactly 300 s after Stage 2
// started: runCmdOutputLabel's 5-minute context killed a transpile that needs
// just over five minutes on ubuntu-latest. See
// docs/audit/BOOTSTRAP-TIMEOUT-CORRECTIVE.md.

func TestBootstrap_TranspileTimeoutDefaultAndOverride(t *testing.T) {
	t.Setenv(transpileTimeoutEnv, "")

	got, err := transpileTimeout()
	if err != nil {
		t.Fatalf("unset override: %v", err)
	}
	if got != defaultTranspileTimeout {
		t.Errorf("unset override = %v, want %v", got, defaultTranspileTimeout)
	}
	if defaultTranspileTimeout <= 5*time.Minute {
		t.Errorf("default transpile timeout %v must exceed the historical 5-minute child cap", defaultTranspileTimeout)
	}

	for _, tc := range []struct {
		raw  string
		want time.Duration
	}{
		{"7m", 7 * time.Minute},
		{" 12m ", 12 * time.Minute},
		{"1500ms", 1500 * time.Millisecond},
	} {
		t.Setenv(transpileTimeoutEnv, tc.raw)
		got, err := transpileTimeout()
		if err != nil {
			t.Errorf("override %q: %v", tc.raw, err)
			continue
		}
		if got != tc.want {
			t.Errorf("override %q = %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func TestBootstrap_TranspileTimeoutRejectsBadValues(t *testing.T) {
	for _, bad := range []string{"abc", "0", "-3m", "12GBX"} {
		t.Setenv(transpileTimeoutEnv, bad)
		if _, err := transpileTimeout(); err == nil {
			t.Errorf("override %q: expected an error, got none", bad)
		} else if !strings.Contains(err.Error(), transpileTimeoutEnv) {
			t.Errorf("override %q: error %q does not name the variable", bad, err)
		}
	}
}

// TestBootstrap_TranspileCallUsesResolvedTimeout guards the wiring, not just
// the helper: a correct transpileTimeout() is worthless if runCompileStage
// still calls the fixed-cap runCmdOutput.
func TestBootstrap_TranspileCallUsesResolvedTimeout(t *testing.T) {
	src, err := os.ReadFile("bootstrap.go")
	if err != nil {
		t.Fatalf("read bootstrap.go: %v", err)
	}
	text := string(src)
	if !strings.Contains(text, "runCmdOutputTimeout(projectRoot, compilerBinary, tmo,") {
		t.Error("runCompileStage no longer passes the resolved transpile timeout")
	}
	if strings.Contains(text, "runCmdOutput(projectRoot, compilerBinary,") {
		t.Error("runCompileStage still uses the fixed 5-minute runCmdOutput for the transpile")
	}
}

func TestBootstrap_OrdinaryChildTimeoutIsUnchanged(t *testing.T) {
	// The fix is deliberately narrow: go build and gcc links keep the
	// historical cap, so a hang there is still detected in five minutes.
	if childTimeout != 5*time.Minute {
		t.Errorf("ordinary child timeout = %v, want the historical 5m", childTimeout)
	}
}

// TestBootstrapTimeoutHelper is the child used by the kill test below. It is
// inert during a normal `go test ./...` run; only the explicitly spawned child
// with KARKAIN_BOOTSTRAP_TEST_HELPER=1 sleeps.
func TestBootstrapTimeoutHelper(t *testing.T) {
	if os.Getenv("KARKAIN_BOOTSTRAP_TEST_HELPER") != "1" {
		return
	}
	time.Sleep(2 * time.Second)
}

// TestBootstrap_TranspileTimeoutKillsTheChild is the behavioural half: a
// short cap really terminates a long-running child rather than being a label
// in a constant. A control with a generous cap proves the child does run.
func TestBootstrap_TranspileTimeoutKillsTheChild(t *testing.T) {
	t.Setenv("KARKAIN_BOOTSTRAP_TEST_HELPER", "1")
	dir := t.TempDir()
	args := []string{"-test.run=^TestBootstrapTimeoutHelper$"}

	start := time.Now()
	_, err := runCmdOutputTimeout(dir, os.Args[0], 200*time.Millisecond, args...)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatalf("a 200ms cap did not stop a 2s child: it finished in %v", elapsed)
	}
	if elapsed > 1500*time.Millisecond {
		t.Errorf("cap took %v to fire, want well under 1.5s (the child sleeps 2s)", elapsed)
	}

	// Positive control: the same child with a generous cap succeeds, so the
	// first assertion is not passing merely because the command cannot start.
	start = time.Now()
	_, err = runCmdOutputTimeout(dir, os.Args[0], 5*time.Second, args...)
	if err != nil {
		t.Errorf("generous cap failed: %v", err)
	}
	if time.Since(start) < 1500*time.Millisecond {
		t.Error("the helper child returned too quickly; the kill assertion would be vacuous")
	}
}

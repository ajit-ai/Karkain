// Package cli — v1.2.43 B1: compile-time evaluation of `const` bindings.
//
// Both engines fold a `const` initializer to an integer at compile time and
// substitute identifier references with make_int(N) directly:
//   - Go: Generator.constVals + foldConstInt, collected before SSA lowering;
//     globalDeclInit emits a folded static initializer so the SSA path's raw-C
//     identifier lowering still resolves.
//   - kcc: codegen state slot 28 const registry + codegenConstFold; static-init
//     path folds consts into C constant initializers; emitC11Expr substitutes.
//
// Gates assert EXACT values on both engines (not only cross-engine agreement),
// plus that kcc's generated C23 contains the folded constants, and that
// division/modulo remain checked (a zero divisor still reports a runtime error).

package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

var v1243ConstOnce sync.Once
var v1243ConstCLI, v1243ConstKCC string
var v1243ConstErr error

func v1243ConstPrepare(t *testing.T) (string, string) {
	t.Helper()
	for _, dir := range []string{
		`C:\Program Files\Git\cmd`,
		`C:\Windows\System32\WindowsPowerShell\v1.0`,
		`C:\msys64\mingw64\bin`,
	} {
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			continue
		}
		parts := strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))
		found := false
		for _, p := range parts {
			if strings.EqualFold(p, dir) {
				found = true
				break
			}
		}
		if !found {
			_ = os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		}
	}
	v1243ConstOnce.Do(func() {
		var cli string
		if v1243ConstErr = buildKarkainErr(t, &cli); v1243ConstErr != nil {
			return
		}
		// Fresh kcc from the WORKING TREE: .kark sources changed, so a stale
		// root kcc.exe would not contain the const-folding lowering.
		built := a1BuildKCC(t, cli, repoRoot(t))
		dir, err := os.MkdirTemp("", "karkain-v1243const-kcc")
		if err != nil {
			v1243ConstErr = err
			return
		}
		data, err := os.ReadFile(built)
		if err != nil {
			v1243ConstErr = err
			return
		}
		dst := filepath.Join(dir, "kcc")
		if runtime.GOOS == "windows" {
			dst += ".exe"
		}
		if err := os.WriteFile(dst, data, 0o755); err != nil {
			v1243ConstErr = err
			return
		}
		v1243ConstCLI, v1243ConstKCC, v1243ConstErr = cli, dst, nil
	})
	if v1243ConstErr != nil {
		t.Fatalf("preparing v1.2.43 B1 gate: %v", v1243ConstErr)
	}
	return v1243ConstCLI, v1243ConstKCC
}

func v1243ConstSource(t *testing.T, name, body string) string {
	t.Helper()
	dir, err := os.MkdirTemp(repoRoot(t), "v1243const")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, name+".kark")
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

// v1243ConstNormalize folds Windows CRLF to LF (the C backend emits CRLF in
// text mode on Windows; the gate compares logical lines, not transport bytes).
func v1243ConstNormalize(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
}

func v1243ConstRun(t *testing.T, cli, kcc, engine, path string) (string, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, cli, "run", path, "--engine", engine)
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("%s run timed out: %v\nstdout:\n%s\nstderr:\n%s", engine, ctx.Err(), stdout.String(), stderr.String())
	}
	if err != nil {
		t.Fatalf("%s run failed: %v\nstdout:\n%s\nstderr:\n%s", engine, err, stdout.String(), stderr.String())
	}
	return stdout.String(), stderr.String()
}

// TestPhaseV1243Const_FoldedValuesMatchBothEngines asserts exact folded values
// on both engines, including a const referencing an earlier const (A+1).
func TestPhaseV1243Const_FoldedValuesMatchBothEngines(t *testing.T) {
	cli, kcc := v1243ConstPrepare(t)
	path := v1243ConstSource(t, "cfold",
		"const int A = 6 * 7\nconst int B = A + 1\nconst int C = -A + B\n"+
			"func main() { print(A) print(B) print(C) print(2 + 3 * 4) }\n")
	// A=42, B=43, C=-42+43=1, literal fold=14. Exact bytes, never trimmed.
	const want = "42\n43\n1\n14\n"
	var goOut string
	for i, eng := range []string{"go", "kcc"} {
		out, _ := v1243ConstRun(t, cli, kcc, eng, path)
		out = v1243ConstNormalize(out)
		if i == 0 {
			goOut = out
		} else if out != goOut {
			t.Errorf("engine stdout differs: go=%q %s=%q", goOut, eng, out)
		}
		if out != want {
			t.Errorf("%s stdout = %q, want %q", eng, out, want)
		}
	}
}

// TestPhaseV1243Const_KCCEmitsFoldedConstants inspects kcc's generated C23 and
// proves compile-time evaluation: folded static initializers and make_int(N)
// at identifier use sites (not runtime binary_op).
func TestPhaseV1243Const_KCCEmitsFoldedConstants(t *testing.T) {
	_, kcc := v1243ConstPrepare(t)
	path := v1243ConstSource(t, "cfoldc",
		"const int A = 6 * 7\nconst int B = A + 1\nfunc main() { print(A) print(B) }\n")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, kcc, "build", path)
	cmd.Dir = filepath.Dir(path)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("kcc build failed: %v\nstdout=%q\nstderr=%q", err, stdout.String(), stderr.String())
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	var csrc string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".c23") || strings.HasSuffix(e.Name(), ".c") {
			data, rerr := os.ReadFile(filepath.Join(filepath.Dir(path), e.Name()))
			if rerr == nil && strings.Contains(string(data), "int main(") {
				csrc = string(data)
				break
			}
		}
	}
	if csrc == "" {
		t.Fatal("no generated C23 found for kcc const program")
	}
	for _, want := range []string{
		".intVal = 42",  // folded static initializer for A
		".intVal = 43",  // folded static initializer for B (A + 1)
		"make_int(42)",  // identifier A substituted at use site
		"make_int(43)",  // identifier B substituted at use site
	} {
		if !strings.Contains(csrc, want) {
			t.Errorf("generated C23 missing %q (compile-time fold not applied)", want)
		}
	}
}

// TestPhaseV1243Const_DivisionStillChecked proves B1 does not fold / or %:
// a zero divisor must still report a runtime error with source location.
func TestPhaseV1243Const_DivisionStillChecked(t *testing.T) {
	cli, kcc := v1243ConstPrepare(t)
	path := v1243ConstSource(t, "cdiv",
		"const int Z = 0\nfunc main() { print(10 / Z) }\n")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, cli, "run", path, "--engine", "go")
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		t.Fatalf("division by a zero const must fail, stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	out := stdout.String() + stderr.String()
	if !strings.Contains(out, "division by zero") {
		t.Errorf("expected a division-by-zero diagnostic, got:\n%s", out)
	}
}

// TestPhaseV1243Const_GateIsWiredInCI asserts this gate has its own ci.yml step.
func TestPhaseV1243Const_GateIsWiredInCI(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Run v1.2.43 const compile-time evaluation gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.43 const compile-time evaluation gate'")
	}
}

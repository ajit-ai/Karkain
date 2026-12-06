// Package cli — KAMA Slice 3: escape analysis in kcc.
//
// The kcc `escape` subcommand prints a deterministic eligibility ledger for
// every top-level `var` binding in every function body. This gate derives the
// expected ledger from the GO ORACLE at test time (pkg/parser.MarkVarEscaping)
// over the same fixture source — a golden pinned once would have frozen a
// shared misunderstanding and proved nothing about kcc's classifier.
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"karkain/pkg/lexer"
	"karkain/pkg/parser"
)

func kamaSlice3Path(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(repoRoot(t), "kama", "tests", "escape", name)
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("missing KAMA escape fixture %s: %v", p, err)
	}
	return p
}

// goEscapeLedger mirrors the oracle's own unit tests: MarkVarEscaping runs per
// function body, then only VarDeclStmt bindings (not LetDecl) carry a verdict.
func goEscapeLedger(t *testing.T, path string) []string {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	p := parser.New(lexer.New(string(src)))
	prog := p.ParseProgram()
	if len(p.Errors) > 0 {
		t.Fatalf("Go parser rejected fixture %s: %v", path, p.Errors)
	}
	var lines []string
	for _, st := range prog.Statements {
		fd, ok := st.(*parser.FuncDecl)
		if !ok {
			continue
		}
		body := append([]parser.Node(nil), fd.Body...)
		parser.MarkVarEscaping(body)
		for _, bs := range body {
			vd, ok := bs.(*parser.VarDeclStmt)
			if !ok {
				continue
			}
			kind := "stack"
			if vd.Escapes {
				kind = "escaping"
			}
			lines = append(lines, "escape "+vd.Name+" "+kind)
		}
	}
	return lines
}

func kccEscapeLedger(t *testing.T, kcc, path string) ([]string, string) {
	t.Helper()
	out, err := exec.Command(kcc, "escape", path).CombinedOutput()
	text := string(out)
	if err != nil {
		t.Fatalf("kcc escape failed for %s: %v\n%s", path, err, text)
	}
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "escape ") {
			lines = append(lines, l)
		}
	}
	if !strings.Contains(text, "[ok]") {
		t.Fatalf("kcc escape produced no verdict for %s:\n%s", path, text)
	}
	return lines, text
}

var kamaSlice3Fixtures = []string{
	"stack_read.kark",
	"call_arg.kark",
	"return_value.kark",
	"container.kark",
	"lambda_capture.kark",
	"nested_scope.kark",
}

func TestKAMASlice3_LedgerMatchesGoOracle(t *testing.T) {
	_, kcc := v1244Prepare(t)
	for _, name := range kamaSlice3Fixtures {
		name := name
		t.Run(name, func(t *testing.T) {
			path := kamaSlice3Path(t, name)
			got, text := kccEscapeLedger(t, kcc, path)
			want := goEscapeLedger(t, path)
			if len(got) != len(want) {
				t.Fatalf("ledger size: kcc %d (%v), Go oracle %d (%v)\n%s", len(got), got, len(want), want, text)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Errorf("binding %d: kcc %q, Go oracle %q\n%s", i, got[i], want[i], text)
				}
			}
		})
	}
}

func TestKAMASlice3_DeterminismAndNonVacuity(t *testing.T) {
	_, kcc := v1244Prepare(t)
	stack, escaping := 0, 0
	for _, name := range kamaSlice3Fixtures {
		path := kamaSlice3Path(t, name)
		first, text1 := kccEscapeLedger(t, kcc, path)
		second, text2 := kccEscapeLedger(t, kcc, path)
		if strings.ReplaceAll(text1, "\r\n", "\n") != strings.ReplaceAll(text2, "\r\n", "\n") ||
			strings.Join(first, "|") != strings.Join(second, "|") {
			t.Errorf("%s ledger is not deterministic", name)
		}
		for _, l := range first {
			if strings.HasSuffix(l, " stack") {
				stack++
			} else if strings.HasSuffix(l, " escaping") {
				escaping++
			} else {
				t.Errorf("unexpected ledger line %q", l)
			}
		}
	}
	// Anti-vacuity: a classifier that printed only one label could otherwise
	// satisfy every per-fixture agreement check on a single-label corpus.
	if stack < 4 || escaping < 2 {
		t.Errorf("non-vacuity failed: stack=%d escaping=%d, want >=4 and >=2", stack, escaping)
	}
}

func TestKAMASlice3_InvalidProgramRejected(t *testing.T) {
	_, kcc := v1244Prepare(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.kark")
	// A checker rejection, not a parse recovery: `nope` is undefined, so the
	// shared front end refuses before any ledger is printed.
	if err := os.WriteFile(path, []byte("func main() { print(nope) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _ := exec.Command(kcc, "escape", path).CombinedOutput()
	text := string(out)
	if strings.Contains(text, "[ok]") || strings.Contains(text, "escape ") {
		t.Errorf("invalid program produced a ledger:\n%s", text)
	}
	if !strings.Contains(text, "error") {
		t.Errorf("invalid program produced no diagnostic:\n%s", text)
	}
}

func TestKAMASlice3_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run KAMA Slice 3 escape analysis gate") {
		t.Error("ci.yml has no dedicated step 'Run KAMA Slice 3 escape analysis gate'")
	}
}

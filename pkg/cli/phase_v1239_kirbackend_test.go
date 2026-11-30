// v1.2.39 - KIR-driven native backend, initial subset.
//
// `kcc native-kir` is a REAL backend entry point: it takes a source file,
// parses and type-checks it, emits KIR v1 text with kirEmit, decodes that text
// with nkDecode, and hands ONLY the decoded program to the existing native
// lowering. The original AST is never passed to the driver on this path.
//
// This gate compares native-ast (the existing path) with native-kir (the new
// path) byte for byte, validates both with the ORACLE's PE parser, executes
// the KIR-produced image where a runner exists, and pins the by-name
// refusals. No Go backend is involved in producing either image.
package cli

import (
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"karkain/pkg/native"
)

type v1239Case struct {
	name string
	src  string
	out  string
}

func v1239Corpus() []v1239Case {
	return []v1239Case{
		{"let_and_int", "func main() {\n let x = 42\n print(x)\n}\n", "42\n"},
		{"integer_expr", "func main() {\n print(1 + 2 * 3)\n}\n", "7\n"},
		{"print", "func main() {\n print(7)\n}\n", "7\n"},
		{"return", "func five() int {\n return 5\n}\nfunc main() {\n print(five())\n}\n", "5\n"},
		{"if_else", "func main() {\n let x = 9\n if (x > 7) { print(1) } else { print(2) }\n}\n", "1\n"},
		{"loops", "func main() {\n let i = 0\n while (i < 3) { i = i + 1 }\n for (let j = 0; j < 2; j = j + 1) { print(j) }\n}\n", "0\n1\n"},
		{"direct_call", "func add(a int, b int) int {\n return a + b\n}\nfunc main() {\n print(add(20, 22))\n}\n", "42\n"},
		{"array_index", "func main() {\n let a = [1, 2, 3]\n print(a[1])\n}\n", "2\n"},
		// v1.2.40: string forms also reach code generation through KIR.
		{"string_literal", "func main() {\n print(\"hi\")\n}\n", "hi\n"},
		{"string_local", "func main() {\n let s = \"abc\"\n print(s)\n}\n", "abc\n"},
		{"string_len", "func main() {\n let s = \"abc\"\n print(len(s))\n}\n", "3\n"},
		{"string_concat", "func main() {\n print(\"a\" + \"b\")\n}\n", "ab\n"},
		{"string_equality", "func main() {\n if (\"a\" == \"a\") { print(1) } else { print(2) }\n}\n", "1\n"},
	}
}

func v1239Write(t *testing.T, name, src string) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "karkain-v1239-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	// UTF-8 WITHOUT BOM: PowerShell 5.1's Set-Content -Encoding UTF8 writes a
	// BOM that this lexer rejects, and that produces a misleading K002.
	path := filepath.Join(dir, name+".kark")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func v1239Run(t *testing.T, kcc, sub, path string) (string, error) {
	t.Helper()
	cmd := exec.Command(kcc, sub, path)
	cmd.Dir = filepath.Dir(path)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// Every supported group must produce byte-identical images through the two
// paths, and the KIR-produced image must be a valid PE by the oracle's rules.
func TestPhaseV1239_KIRIsTheNativeBackendInput(t *testing.T) {
	_, kcc := a1Prepare(t)
	for _, tc := range v1239Corpus() {
		t.Run(tc.name, func(t *testing.T) {
			path := v1239Write(t, tc.name, tc.src)
			astHex, aerr := v1239Run(t, kcc, "native-ast", path)
			if aerr != nil || astHex == "" {
				t.Fatalf("native-ast failed: %v\n%s", aerr, astHex)
			}
			kirHex, kerr := v1239Run(t, kcc, "native-kir", path)
			if kerr != nil || kirHex == "" {
				t.Fatalf("native-kir failed: %v\n%s", kerr, kirHex)
			}
			if kirHex != astHex {
				t.Fatalf("KIR and AST images differ for %s (ast=%d chars, kir=%d chars)",
					tc.name, len(astHex), len(kirHex))
			}
			data, err := hex.DecodeString(kirHex)
			if err != nil {
				t.Fatalf("native-kir did not print hex: %v", err)
			}
			if _, _, err := native.ParsePE(data); err != nil {
				t.Fatalf("oracle rejected the KIR-produced PE: %v", err)
			}
		})
	}
}

// Execute the KIR-produced image where the host can run a PE. On POSIX the
// byte differential above is the evidence; the PE is not runnable there and
// a skipped execution is reported rather than quietly omitted.
func TestPhaseV1239_NativeExecution(t *testing.T) {
	_, kcc := a1Prepare(t)
	if runtime.GOOS != "windows" {
		t.Logf("PE execution not attempted on %s/%s; byte differential is the evidence on this runner",
			runtime.GOOS, runtime.GOARCH)
		return
	}
	for _, tc := range v1239Corpus() {
		t.Run(tc.name, func(t *testing.T) {
			path := v1239Write(t, tc.name, tc.src)
			kirHex, err := v1239Run(t, kcc, "native-kir", path)
			if err != nil {
				t.Fatalf("native-kir failed: %v\n%s", err, kirHex)
			}
			data, derr := hex.DecodeString(kirHex)
			if derr != nil {
				t.Fatal(derr)
			}
			img := filepath.Join(filepath.Dir(path), "prog.exe")
			if err := os.WriteFile(img, data, 0o755); err != nil {
				t.Fatal(err)
			}
			run := exec.Command(img)
			out, rerr := run.CombinedOutput()
			if rerr != nil {
				t.Fatalf("executing KIR-produced image: %v\n%s", rerr, string(out))
			}
			if string(out) != tc.out {
				t.Fatalf("stdout = %q, want %q", string(out), tc.out)
			}
		})
	}
}

// Unsupported constructs must be refused BY NAME, with no image. This is the
// anti-silent-fallback half of the contract.
func TestPhaseV1239_UnsupportedRefusedByName(t *testing.T) {
	_, kcc := a1Prepare(t)
	cases := []struct {
		name, src, want string
	}{
		{"forin", "func main() {\n let a = [1, 2, 3]\n for x in a { print(x) }\n}\n", "unsupported statement 'forin'"},
		{"struct", "type P struct { x int }\nfunc main() { print(1) }\n", "unsupported statement 'struct'"},
		{"withdrawn_sysinfo", "func main() { print(os_total_mem_mb()) }\n", "sysinfo RAM/uptime-ms lowering is withdrawn"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := v1239Write(t, tc.name, tc.src)
			out, _ := v1239Run(t, kcc, "native-kir", path)
			if _, xerr := hex.DecodeString(out); xerr == nil {
				t.Fatalf("an image was emitted for a refused program: %q", out)
			}
			if !strings.Contains(out, tc.want) {
				t.Fatalf("refusal does not name the cause %q: %q", tc.want, out)
			}
			if !strings.Contains(out, "error[") {
				t.Fatalf("refusal is not a controlled diagnostic: %q", out)
			}
		})
	}
}

func TestPhaseV1239_DeterministicAndWired(t *testing.T) {
	_, kcc := a1Prepare(t)
	path := v1239Write(t, "det", "func main() { let x = 4\n print(x + 1) }\n")
	a, err := v1239Run(t, kcc, "native-kir", path)
	if err != nil {
		t.Fatal(err)
	}
	b, err := v1239Run(t, kcc, "native-kir", path)
	if err != nil || a != b {
		t.Fatalf("KIR backend is not deterministic: %v", err)
	}
	root := repoRoot(t)
	for _, file := range []string{"native_kir.kark", "main.kark"} {
		data, rerr := os.ReadFile(filepath.Join(root, "src", "compiler", file))
		if rerr != nil {
			t.Fatal(rerr)
		}
		if file == "native_kir.kark" && !strings.Contains(string(data), "func nkDecode(lines)") {
			t.Error("native_kir.kark is missing nkDecode")
		}
		if file == "main.kark" && !strings.Contains(string(data), "command == \"native-kir\"") {
			t.Error("main.kark is missing the native-kir dispatch")
		}
	}
}

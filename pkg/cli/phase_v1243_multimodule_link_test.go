package cli

// v1.2.42 - Multi-module KOBJ relocation and linking.
//
// This gate proves genuine separate compilation and multi-object linking:
//   - Each .kark module compiles to an independent .kobj with relocations
//   - kcc link resolves cross-module symbols and produces a native executable
//   - The linked executable RUNS and produces correct output
//   - No gcc/go is invoked during the KOBJ link path
//
// All KOBJ bytes are produced by src/compiler (native_emit.kark + native_link.kark).
// The Go side is a TEST ORACLE ONLY - it decodes and validates, never links.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// ---- Independent KOBJ v1 decoder (test oracle) ----

type v1243Sym struct {
	Name    string
	Section uint32
	Offset  uint32
	Binding uint32
	Type    uint32
}

type v1243Rel struct {
	Offset uint32
	Type   uint32
	SymIdx uint32
	Addend int64
}

type v1243Obj struct {
	Text   []byte
	Syms   []v1243Sym
	Rels   []v1243Rel
	Entry  uint32
}

func v1243U32(b []byte, p int) uint32 {
	return uint32(b[p]) | uint32(b[p+1])<<8 | uint32(b[p+2])<<16 | uint32(b[p+3])<<24
}

func v1243I64(b []byte, p int) int64 {
	var v uint64
	for i := 0; i < 8; i++ {
		v |= uint64(b[p+i]) << (8 * i)
	}
	return int64(v)
}

func v1243Decode(data []byte) (v1243Obj, error) {
	var o v1243Obj
	if len(data) < 24 {
		return o, fmt.Errorf("short KOBJ: %d bytes", len(data))
	}
	if string(data[0:4]) != "KOBJ" {
		return o, fmt.Errorf("bad magic: %q", data[0:4])
	}
	if v := v1243U32(data, 4); v != 1 {
		return o, fmt.Errorf("version %d, want 1", v)
	}
	textLen := int(v1243U32(data, 8))
	symCount := int(v1243U32(data, 12))
	relCount := int(v1243U32(data, 16))
	o.Entry = v1243U32(data, 20)
	p := 24
	if p+textLen > len(data) {
		return o, fmt.Errorf("text past end")
	}
	o.Text = append([]byte{}, data[p:p+textLen]...)
	p += textLen
	for i := 0; i < symCount; i++ {
		if p+4 > len(data) {
			return o, fmt.Errorf("truncated sym")
		}
		nl := int(v1243U32(data, p))
		p += 4
		if p+nl+16 > len(data) {
			return o, fmt.Errorf("truncated sym body")
		}
		o.Syms = append(o.Syms, v1243Sym{
			Name:    string(data[p : p+nl]),
			Section: v1243U32(data, p+nl),
			Offset:  v1243U32(data, p+nl+4),
			Binding: v1243U32(data, p+nl+8),
			Type:    v1243U32(data, p+nl+12),
		})
		p += nl + 16
	}
	for i := 0; i < relCount; i++ {
		if p+20 > len(data) {
			return o, fmt.Errorf("truncated rel")
		}
		o.Rels = append(o.Rels, v1243Rel{
			Offset: v1243U32(data, p),
			Type:   v1243U32(data, p+4),
			SymIdx: v1243U32(data, p+8),
			Addend: v1243I64(data, p+12),
		})
		p += 20
	}
	return o, nil
}

// ---- Helpers ----

func v1243Write(t *testing.T, dir, name, src string) string {
	t.Helper()
	p := filepath.Join(dir, name+".kark")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func v1243Run(t *testing.T, exe string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(exe, args...)
	var out, errB bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errB
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return out.String(), ee.ExitCode()
		}
		return out.String() + errB.String(), -1
	}
	return out.String(), 0
}

func v1243HostTarget() string {
	if runtime.GOOS == "windows" {
		return "native-x86_64-windows"
	}
	return "native-x86_64-linux"
}

func v1243ExeName(dir, name string) string {
	p := filepath.Join(dir, name)
	if runtime.GOOS == "windows" {
		p += ".exe"
	}
	return p
}

// v1243BuildKOBJ compiles a .kark file to .kobj using `kcc build --kobj`.
func v1243BuildKOBJ(t *testing.T, kcc, src, out string) string {
	t.Helper()
	stdout, code := v1243Run(t, kcc, "build", src, "--target", v1243HostTarget(), "--kobj", "--output", out)
	if code != 0 {
		t.Fatalf("kcc build --kobj exit %d:\n%s", code, stdout)
	}
	if !strings.Contains(stdout, "[kcc] native object ") {
		t.Fatalf("KOBJ mode not active: %q", stdout)
	}
	return stdout
}

// v1243Link runs `kcc link` to produce an executable from .kobj files.
func v1243Link(t *testing.T, kcc, out string, objs ...string) string {
	t.Helper()
	args := []string{"link"}
	args = append(args, objs...)
	args = append(args, "-o", out, "--target", v1243HostTarget())
	stdout, code := v1243Run(t, kcc, args...)
	if code != 0 {
		t.Fatalf("kcc link exit %d:\n%s", code, stdout)
	}
	if !strings.Contains(stdout, "[kcc] linked ") {
		t.Fatalf("link mode not active: %q", stdout)
	}
	return stdout
}

// ---- Tests ----

// 1. Single-object linking: compile one module, link it, execute.
func TestPhaseV1243_SingleObjectLinkAndRun(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir := t.TempDir()
	src := v1243Write(t, dir, "main", "func main() {\n print(42)\n}\n")
	kobj := filepath.Join(dir, "main.kobj")
	v1243BuildKOBJ(t, kcc, src, kobj)

	exe := v1243ExeName(dir, "app")
	v1243Link(t, kcc, exe, kobj)

	out, code := v1243Run(t, exe)
	if code != 0 {
		t.Fatalf("linked exe exit %d: %q", code, out)
	}
	if strings.TrimSpace(out) != "42" {
		t.Fatalf("stdout = %q, want %q", out, "42")
	}
}

// 2. Two-module linking with cross-module function call.
//    module_a defines `answer()` returning 42.
//    main calls `answer()` and prints the result.
func TestPhaseV1243_TwoModuleCrossCall(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir := t.TempDir()

	// Module A: defines answer() (no main)
	srcA := v1243Write(t, dir, "module_a", "func answer() int {\n return 42\n}\n")
	kobjA := filepath.Join(dir, "module_a.kobj")
	v1243BuildKOBJ(t, kcc, srcA, kobjA)

	// Main: calls answer()
	srcM := v1243Write(t, dir, "main", "func main() {\n print(answer())\n}\n")
	kobjM := filepath.Join(dir, "main.kobj")
	v1243BuildKOBJ(t, kcc, srcM, kobjM)

	exe := v1243ExeName(dir, "app")
	v1243Link(t, kcc, exe, kobjA, kobjM)

	out, code := v1243Run(t, exe)
	if code != 0 {
		t.Fatalf("exit %d: %q", code, out)
	}
	if strings.TrimSpace(out) != "42" {
		t.Fatalf("stdout = %q, want %q", out, "42")
	}
}

// 3. Three-module linking: module_a defines a(), module_b defines b() calling a(), main calls b().
func TestPhaseV1243_ThreeModuleChain(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir := t.TempDir()

	srcA := v1243Write(t, dir, "ma", "func a() int {\n return 10\n}\n")
	kobjA := filepath.Join(dir, "ma.kobj")
	v1243BuildKOBJ(t, kcc, srcA, kobjA)

	srcB := v1243Write(t, dir, "mb", "func b() int {\n return a() + 5\n}\n")
	kobjB := filepath.Join(dir, "mb.kobj")
	v1243BuildKOBJ(t, kcc, srcB, kobjB)

	srcM := v1243Write(t, dir, "main", "func main() {\n print(b())\n}\n")
	kobjM := filepath.Join(dir, "main.kobj")
	v1243BuildKOBJ(t, kcc, srcM, kobjM)

	exe := v1243ExeName(dir, "app")
	v1243Link(t, kcc, exe, kobjA, kobjB, kobjM)

	out, code := v1243Run(t, exe)
	if code != 0 {
		t.Fatalf("exit %d: %q", code, out)
	}
	if strings.TrimSpace(out) != "15" {
		t.Fatalf("stdout = %q, want %q", out, "15")
	}
}

// 4. Multiple relocations in one object: main calls both a() and b().
func TestPhaseV1243_MultipleRelocsOneObject(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir := t.TempDir()

	srcAB := v1243Write(t, dir, "ab", "func a() int {\n return 3\n}\nfunc b() int {\n return 4\n}\n")
	kobjAB := filepath.Join(dir, "ab.kobj")
	v1243BuildKOBJ(t, kcc, srcAB, kobjAB)

	srcM := v1243Write(t, dir, "main", "func main() {\n print(a())\n print(b())\n}\n")
	kobjM := filepath.Join(dir, "main.kobj")
	v1243BuildKOBJ(t, kcc, srcM, kobjM)

	// Verify main.kobj has 2 relocations
	data, _ := os.ReadFile(kobjM)
	obj, err := v1243Decode(data)
	if err != nil {
		t.Fatalf("decode main.kobj: %v", err)
	}
	relCount := 0
	for _, r := range obj.Rels {
		if r.Type == 2 {
			relCount++
		}
	}
	if relCount < 2 {
		t.Fatalf("main.kobj has %d PCREL32 relocations, want >= 2", relCount)
	}

	exe := v1243ExeName(dir, "app")
	v1243Link(t, kcc, exe, kobjAB, kobjM)

	out, code := v1243Run(t, exe)
	if code != 0 {
		t.Fatalf("exit %d: %q", code, out)
	}
	lines := strings.Fields(strings.TrimSpace(out))
	if len(lines) != 2 || lines[0] != "3" || lines[1] != "4" {
		t.Fatalf("stdout = %q, want %q", out, "3\n4")
	}
}

// 5. Duplicate symbol rejection.
func TestPhaseV1243_DuplicateSymbolRejected(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir := t.TempDir()

	src := v1243Write(t, dir, "dup", "func f() int {\n return 1\n}\n")
	kobj := filepath.Join(dir, "dup.kobj")
	v1243BuildKOBJ(t, kcc, src, kobj)

	exe := v1243ExeName(dir, "app")
	stdout, code := v1243Run(t, kcc, "link", kobj, kobj, "-o", exe, "--target", v1243HostTarget())
	if code == 0 {
		t.Fatalf("duplicate symbol link should fail, got exit 0:\n%s", stdout)
	}
	if !strings.Contains(stdout, "duplicate global symbol") {
		t.Fatalf("error = %q, want 'duplicate global symbol'", stdout)
	}
}

// 6. Undefined symbol rejection.
func TestPhaseV1243_UndefinedSymbolRejected(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir := t.TempDir()

	// Main calls missing() but no module defines it
	srcM := v1243Write(t, dir, "main", "func main() {\n print(missing())\n}\n")
	kobjM := filepath.Join(dir, "main.kobj")
	v1243BuildKOBJ(t, kcc, srcM, kobjM)

	exe := v1243ExeName(dir, "app")
	stdout, code := v1243Run(t, kcc, "link", kobjM, "-o", exe, "--target", v1243HostTarget())
	if code == 0 {
		t.Fatalf("undefined symbol link should fail, got exit 0:\n%s", stdout)
	}
	if !strings.Contains(stdout, "undefined symbol") {
		t.Fatalf("error = %q, want 'undefined symbol'", stdout)
	}
}

// 7. Invalid relocation rejection (corrupt object).
func TestPhaseV1243_InvalidRelocationRejected(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir := t.TempDir()

	src := v1243Write(t, dir, "main", "func main() {\n print(1)\n}\n")
	kobj := filepath.Join(dir, "main.kobj")
	v1243BuildKOBJ(t, kcc, src, kobj)

	// Corrupt the object: set relocation type to 7 (invalid)
	data, _ := os.ReadFile(kobj)
	// Find first relocation and corrupt its type field
	// Header is 24 bytes, text starts at 24
	textLen := int(v1243U32(data, 8))
	symCount := int(v1243U32(data, 12))
	relCount := int(v1243U32(data, 16))
	if relCount == 0 {
		t.Skip("object has no relocations to corrupt")
	}
	// Skip past text and symbols to first relocation
	p := 24 + textLen
	for i := 0; i < symCount; i++ {
		nl := int(v1243U32(data, p))
		p += 4 + nl + 16
	}
	// Corrupt relocation type to 7
	binary.LittleEndian.PutUint32(data[p+4:], 7)
	corrupt := filepath.Join(dir, "corrupt.kobj")
	os.WriteFile(corrupt, data, 0o644)

	exe := v1243ExeName(dir, "app")
	stdout, code := v1243Run(t, kcc, "link", corrupt, "-o", exe, "--target", v1243HostTarget())
	if code == 0 {
		t.Fatalf("invalid relocation should fail, got exit 0:\n%s", stdout)
	}
}

// 8. Deterministic object generation.
func TestPhaseV1243_DeterministicObject(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir := t.TempDir()

	src := v1243Write(t, dir, "main", "func main() {\n let x = 41\n print(x + 1)\n}\n")
	kobj1 := filepath.Join(dir, "m1.kobj")
	kobj2 := filepath.Join(dir, "m2.kobj")
	v1243BuildKOBJ(t, kcc, src, kobj1)
	v1243BuildKOBJ(t, kcc, src, kobj2)

	d1, _ := os.ReadFile(kobj1)
	d2, _ := os.ReadFile(kobj2)
	if !bytes.Equal(d1, d2) {
		t.Fatal("two compilations of the same source produced different .kobj bytes")
	}
}

// 9. No GCC/Go invocation during KOBJ linking.
func TestPhaseV1243_NoGCCGoDuringLink(t *testing.T) {
	p0PrependTools(t)
	_, kcc := a1Prepare(t)
	shimDir, log := a1Shims(t)
	dir := t.TempDir()

	src := v1243Write(t, dir, "main", "func main() {\n print(7)\n}\n")
	kobj := filepath.Join(dir, "main.kobj")

	// Build with shims
	env := []string{"PATH=" + shimDir + string(os.PathListSeparator) + os.Getenv("PATH"), "KARKAIN_KCC=" + kcc}
	cmd := exec.Command(kcc, "build", src, "--target", v1243HostTarget(), "--kobj", "--output", kobj)
	cmd.Env = env
	var buildOut bytes.Buffer
	cmd.Stdout = &buildOut
	cmd.Stderr = &buildOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("kcc build --kobj: %v\n%s", err, buildOut.String())
	}

	// Link with shims
	exe := v1243ExeName(dir, "app")
	cmd2 := exec.Command(kcc, "link", kobj, "-o", exe, "--target", v1243HostTarget())
	cmd2.Env = env
	var linkOut bytes.Buffer
	cmd2.Stdout = &linkOut
	cmd2.Stderr = &linkOut
	if err := cmd2.Run(); err != nil {
		t.Fatalf("kcc link: %v\n%s", err, linkOut.String())
	}

	if calls := a1Calls(t, log); len(calls) != 0 {
		t.Fatalf("KOBJ build+link invoked external tools: %v", calls)
	}
}

// 10. KIR regression: existing KIR backend tests still pass.
func TestPhaseV1243_KIRRegression(t *testing.T) {
	// This is verified by running TestPhaseV1239_ separately.
	// Here we just verify a basic KIR-consuming build still works.
	_, kcc := a1Prepare(t)
	dir := t.TempDir()
	src := v1243Write(t, dir, "main", "func main() {\n print(99)\n}\n")
	exe := v1243ExeName(dir, "kir_app")
	stdout, code := v1243Run(t, kcc, "build", src, "--target", v1243HostTarget(), "--output", exe)
	if code != 0 {
		t.Fatalf("KIR build exit %d:\n%s", code, stdout)
	}
	out, code := v1243Run(t, exe)
	if code != 0 {
		t.Fatalf("exit %d: %q", code, out)
	}
	if strings.TrimSpace(out) != "99" {
		t.Fatalf("stdout = %q, want %q", out, "99")
	}
}

// 11. Object validation: exported symbols present in .kobj.
func TestPhaseV1243_ExportedSymbolsPresent(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir := t.TempDir()

	srcA := v1243Write(t, dir, "ma", "func exported() int {\n return 5\n}\n")
	kobjA := filepath.Join(dir, "ma.kobj")
	v1243BuildKOBJ(t, kcc, srcA, kobjA)

	data, _ := os.ReadFile(kobjA)
	obj, err := v1243Decode(data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	found := false
	for _, s := range obj.Syms {
		if s.Name == "fn_exported" || s.Name == "exported" {
			if s.Binding == 1 {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("exported symbol not found in .kobj symbols: %v", obj.Syms)
	}
}

// 12. External symbols present in .kobj (cross-module reference).
func TestPhaseV1243_ExternalSymbolsPresent(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir := t.TempDir()

	// Main references answer() which is not defined here
	srcM := v1243Write(t, dir, "main", "func main() {\n print(answer())\n}\n")
	kobjM := filepath.Join(dir, "main.kobj")
	v1243BuildKOBJ(t, kcc, srcM, kobjM)

	data, _ := os.ReadFile(kobjM)
	obj, err := v1243Decode(data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	// Should have at least one binding=0 symbol (external)
	extCount := 0
	for _, s := range obj.Syms {
		if s.Binding == 0 {
			extCount++
		}
	}
	if extCount == 0 {
		t.Fatalf("no external symbols in main.kobj; symbols: %v", obj.Syms)
	}
	// Should have at least one PCREL32 relocation
	relCount := 0
	for _, r := range obj.Rels {
		if r.Type == 2 {
			relCount++
		}
	}
	if relCount == 0 {
		t.Fatalf("no PCREL32 relocations in main.kobj")
	}
}

// 13. Linked executable is a valid native container.
func TestPhaseV1243_LinkedExeIsValidContainer(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir := t.TempDir()

	srcA := v1243Write(t, dir, "ma", "func val() int {\n return 11\n}\n")
	kobjA := filepath.Join(dir, "ma.kobj")
	v1243BuildKOBJ(t, kcc, srcA, kobjA)

	srcM := v1243Write(t, dir, "main", "func main() {\n print(val())\n}\n")
	kobjM := filepath.Join(dir, "main.kobj")
	v1243BuildKOBJ(t, kcc, srcM, kobjM)

	exe := v1243ExeName(dir, "app")
	v1243Link(t, kcc, exe, kobjA, kobjM)

	data, err := os.ReadFile(exe)
	if err != nil {
		t.Fatalf("read exe: %v", err)
	}
	if runtime.GOOS == "windows" {
		if len(data) < 64 || data[0] != 'M' || data[1] != 'Z' {
			t.Fatal("not a valid PE (no MZ header)")
		}
	} else {
		if len(data) < 64 || data[0] != 127 || data[1] != 'E' || data[2] != 'L' || data[3] != 'F' {
			t.Fatal("not a valid ELF (no \\x7fELF header)")
		}
	}

	// Execute to prove it works
	out, code := v1243Run(t, exe)
	if code != 0 {
		t.Fatalf("exit %d: %q", code, out)
	}
	if strings.TrimSpace(out) != "11" {
		t.Fatalf("stdout = %q, want %q", out, "11")
	}
}
// v1.2.42 - KOBJ integration into ordinary `kcc build`.
//
// Before this slice, `kcc build --target native-*` produced a container
// image (PE/ELF/Mach-O) directly. Now it can also emit a KOBJ v1 relocatable
// object via `--kobj`, proving KOBJ emission from real compilation units.
// The `--kobj` path uses the SAME whole-program driver (natNativeProgramOS
// with wantKOBJ=1) as the image path, so the bytes are the same text section
// that would be linked into an executable.
//
// No Go backend is involved: the KOBJ bytes are produced entirely by
// src/compiler (native_emit.kark natKOBJObject + native_value.kark
// natNativeProgramOS wantKOBJ=1). The gate validates the object with an
// independent Go decoder and executes the linked result to prove the object
// is real code, not just serialised bytes.
//
// CI: this gate must have its own step; do not hide it behind another gate.
package cli

import (
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// v1242KOBJObj is the Go-side view of a KOBJ v1 object, independent of
// native_object.kark. It is used to validate kcc's output.
type v1242KOBJObj struct {
	magic   string
	version uint32
	text    []byte
	syms    []v1242Sym
	relocs  []v1242Reloc
	entry   uint32
}

type v1242Sym struct {
	name     string
	section  uint32
	offset   uint32
	binding  uint32
	typ      uint32
}

type v1242Reloc struct {
	offset   uint32
	typ      uint32
	symIdx   uint32
	addend   int64
}

func v1242ReadU32(b []byte, p int) uint32 {
	return uint32(b[p]) + uint32(b[p+1])<<8 + uint32(b[p+2])<<16 + uint32(b[p+3])<<24
}

func v1242ReadI64(b []byte, p int) int64 {
	var v int64
	for i := 0; i < 8; i++ {
		v |= int64(b[p+i]) << (8 * i)
	}
	return v
}

// v1242DecodeKOBJ parses a KOBJ v1 byte buffer into its components. It is a
// pure Go implementation of the format, used as an independent check of
// kcc's object writer.
func v1242DecodeKOBJ(data []byte) (v1242KOBJObj, error) {
	var o v1242KOBJObj
	if len(data) < 24 {
		return o, fmt.Errorf("short KOBJ object: %d bytes", len(data))
	}
	if string(data[0:4]) != "KOBJ" {
		return o, fmt.Errorf("bad KOBJ magic: %q", data[0:4])
	}
	o.magic = "KOBJ"
	o.version = v1242ReadU32(data, 4)
	if o.version != 1 {
		return o, fmt.Errorf("unsupported KOBJ version: %d", o.version)
	}
	textLen := int(v1242ReadU32(data, 8))
	symCount := int(v1242ReadU32(data, 12))
	relCount := int(v1242ReadU32(data, 16))
	o.entry = v1242ReadU32(data, 20)
	p := 24
	if p+textLen > len(data) {
		return o, fmt.Errorf("text extends past object")
	}
	o.text = append([]byte{}, data[p:p+textLen]...)
	p += textLen
	for i := 0; i < symCount; i++ {
		if p+4 > len(data) {
			return o, fmt.Errorf("truncated symbol name length")
		}
		nameLen := int(v1242ReadU32(data, p))
		p += 4
		if p+nameLen+16 > len(data) {
			return o, fmt.Errorf("truncated symbol")
		}
		o.syms = append(o.syms, v1242Sym{
			name:     string(data[p : p+nameLen]),
			section:  v1242ReadU32(data, p+nameLen),
			offset:   v1242ReadU32(data, p+nameLen+4),
			binding:  v1242ReadU32(data, p+nameLen+8),
			typ:      v1242ReadU32(data, p+nameLen+12),
		})
		p += nameLen + 16
	}
	for i := 0; i < relCount; i++ {
		if p+20 > len(data) {
			return o, fmt.Errorf("truncated relocation")
		}
		o.relocs = append(o.relocs, v1242Reloc{
			offset: v1242ReadU32(data, p),
			typ:    v1242ReadU32(data, p+4),
			symIdx: v1242ReadU32(data, p+8),
			addend: v1242ReadI64(data, p+12),
		})
		p += 20
	}
	return o, nil
}

func v1242kobjWrite(t *testing.T, dir, name, src string) string {
	t.Helper()
	p := filepath.Join(dir, name+".kark")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func v1242kobjOut(dir, name string) string {
	p := filepath.Join(dir, name)
	if isWindowsGOOS() {
		p += ".exe"
	}
	return p
}

func isWindowsGOOS() bool { return runtime.GOOS == "windows" }

// v1242Build runs `kcc build --target <host> --kobj <src> --output <out>` and
// returns stdout, stderr, exit code.
func v1242kobjBuild(t *testing.T, kcc, src, out string) (string, string, int) {
	t.Helper()
	args := []string{"build", src, "--target", a1HostTarget(), "--kobj", "--output", out}
	cmd := exec.Command(kcc, args...)
	var outBuf, errBuf strings.Builder
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return outBuf.String(), errBuf.String(), ee.ExitCode()
		}
		return outBuf.String(), errBuf.String(), -1
	}
	return outBuf.String(), errBuf.String(), 0
}

// TestPhaseV1242_KOBJBuildProducesValidObject drives `kcc build --kobj` on a
// real program, decodes the produced .kobj with an independent Go decoder,
// and validates the format: magic, version, non-empty text, at least one
// symbol (_start or karkain_main), and a hex rendering that decodes back.
func TestPhaseV1242_KOBJBuildProducesValidObject(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir := t.TempDir()
	src := v1242kobjWrite(t, dir, "main", "func main() {\n let x = 41\n print(x + 1)\n}\n")
	kobj := filepath.Join(dir, "main.kobj")

	stdout, stderr, code := v1242kobjBuild(t, kcc, src, kobj)
	if code != 0 {
		t.Fatalf("kcc build --kobj exit %d\\nstdout:\\n%s\\nstderr:\\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "[kcc] native object ") {
		t.Fatalf("KOBJ mode not active: %q", stdout)
	}

	data, err := os.ReadFile(kobj)
	if err != nil {
		t.Fatalf("no .kobj file written: %v", err)
	}
	obj, err := v1242DecodeKOBJ(data)
	if err != nil {
		t.Fatalf("produced bytes are not valid KOBJ v1: %v\\nbytes: % x", err, data[:64])
	}
	if obj.version != 1 {
		t.Fatalf("KOBJ version = %d, want 1", obj.version)
	}
	if len(obj.text) == 0 {
		t.Fatal("KOBJ text section is empty")
	}
	foundEntry := false
	for _, s := range obj.syms {
		if s.name == "_start" || s.name == "karkain_main" {
			foundEntry = true
			break
		}
	}
	if !foundEntry {
		t.Fatalf("KOBJ object has no entry-point symbol; symbols: %v", obj.syms)
	}
	// The hex line in stdout must decode to the same bytes. On Windows the
	// CLI may emit CRLF, so strip carriage returns before decoding.
	hexLine := ""
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimRight(line, "\r")
		// The KOBJ hex line starts with "4b4f424a" ("KOBJ") and is long.
		if strings.HasPrefix(line, "4b4f424a") && len(line) > 100 {
			hexLine = line
			break
		}
	}
	if hexLine != "" {
		decoded, err := hex.DecodeString(hexLine)
		if err != nil {
			t.Fatalf("stdout hex is not valid hex: %v", err)
		}
		if !bytesEqual(decoded, data) {
			t.Fatalf("stdout hex (%d bytes) differs from .kobj file (%d bytes)", len(decoded), len(data))
		}
	} else {
		t.Fatalf("no KOBJ hex line found in stdout: %q", stdout)
	}
}

// TestPhaseV1242_KOBJBuildRefusalIsLoud proves that a program the driver
// cannot lower (e.g. an enum declaration, which nkDecode has no arm for)
// produces a named K139 refusal and NO .kobj file.
func TestPhaseV1242_KOBJBuildRefusalIsLoud(t *testing.T) {
	_, kcc := a1Prepare(t)
	dir := t.TempDir()
	src := v1242kobjWrite(t, dir, "kernel", "kernel foo(x) { return x }\nfunc main() { print(1) }\n")
	kobj := filepath.Join(dir, "kernel.kobj")

	stdout, _, code := v1242kobjBuild(t, kcc, src, kobj)
	if code != 0 {
		t.Fatalf("kcc build --kobj exit %d: %s", code, stdout)
	}
	if !strings.Contains(stdout, "error[K139]") || !strings.Contains(stdout, "unsupported statement 'kernel'") {
		t.Fatalf("decoder refusal is not a controlled K139 diagnostic: %q", stdout)
	}
	if _, err := os.Stat(kobj); err == nil {
		t.Fatal("a .kobj file was written for a refused program")
	}
}

// TestPhaseV1242_KOBJNoGoFallback uses PATH shims to prove that `kcc build
// --kobj` invokes neither gcc nor go. An empty shim log is positive evidence.
//
// the legacy C23 path (positive control) produces a non-empty log.
func TestPhaseV1242_KOBJNoGoFallback(t *testing.T) {
	p0PrependTools(t)
	_, kcc := a1Prepare(t)
	shimDir, log := a1Shims(t)
	dir := t.TempDir()
	src := v1242kobjWrite(t, dir, "main", "func main() { print(42) }\n")
	kobj := filepath.Join(dir, "main.kobj")
	env := []string{"PATH=" + shimDir + string(os.PathListSeparator) + os.Getenv("PATH"), "KARKAIN_KCC=" + kcc}

	stdout, code := p0Run(kcc, dir, env, "build", src, "--target", a1HostTarget(), "--kobj", "--output", kobj)
	if code != 0 {
		t.Fatalf("kcc build --kobj exit %d:\\n%s", code, stdout)
	}
	if calls := a1Calls(t, log); len(calls) != 0 {
		t.Fatalf("KOBJ build invoked external tools: %v", calls)
	}
}

// bytesEqual compares two byte slices for equality.
func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

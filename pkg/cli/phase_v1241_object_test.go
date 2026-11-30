// v1.2.41 - KOBJ v1 relocatable object writer in Karkain.
//
// The first linker slice is an OBJECT format, not an executable image. This
// gate decodes the .kark-produced object bytes with an independent reader and
// checks the declaration/symbol/relocation fields stated in native_object.kark.
// No Go encoder is involved in producing the bytes.
package cli

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type kobjRel struct {
	Off, Typ, Sym int
	Add           int64
}

type kobjSym struct {
	Name       string
	Section    int
	Off        int
	Binding    int
	Type       int
}

type kobj struct {
	TextLen, SymCount, RelCount, Entry int
	Text                               []byte
	Syms                               []kobjSym
	Rels                               []kobjRel
	Extra                              int
}

func decodeKOBJ(t *testing.T, data []byte) kobj {
	t.Helper()
	if len(data) < 24 {
		t.Fatalf("object too short: %d bytes", len(data))
	}
	if !bytes.Equal(data[:4], []byte("KOBJ")) {
		t.Fatalf("bad magic: %x", data[:4])
	}
	o := kobj{}
	o.TextLen = int(binary.LittleEndian.Uint32(data[8:12]))
	o.SymCount = int(binary.LittleEndian.Uint32(data[12:16]))
	o.RelCount = int(binary.LittleEndian.Uint32(data[16:20]))
	o.Entry = int(binary.LittleEndian.Uint32(data[20:24]))
	if binary.LittleEndian.Uint32(data[4:8]) != 1 {
		t.Fatal("unexpected KOBJ version")
	}
	p := 24
	if p+o.TextLen > len(data) {
		t.Fatal("text extends past object")
	}
	o.Text = append([]byte(nil), data[p:p+o.TextLen]...)
	p += o.TextLen
	for i := 0; i < o.SymCount; i++ {
		if p+4 > len(data) {
			t.Fatal("truncated symbol name length")
		}
		n := int(binary.LittleEndian.Uint32(data[p : p+4]))
		p += 4
		if p+n+16 > len(data) {
			t.Fatal("truncated symbol")
		}
		s := kobjSym{Name: string(data[p : p+n])}
		p += n
		s.Section = int(binary.LittleEndian.Uint32(data[p : p+4]))
		s.Off = int(binary.LittleEndian.Uint32(data[p+4 : p+8]))
		s.Binding = int(binary.LittleEndian.Uint32(data[p+8 : p+12]))
		s.Type = int(binary.LittleEndian.Uint32(data[p+12 : p+16]))
		p += 16
		o.Syms = append(o.Syms, s)
	}
	for i := 0; i < o.RelCount; i++ {
		if p+20 > len(data) {
			t.Fatal("truncated relocation")
		}
		r := kobjRel{
			Off: int(binary.LittleEndian.Uint32(data[p : p+4])),
			Typ: int(binary.LittleEndian.Uint32(data[p+4 : p+8])),
			Sym: int(binary.LittleEndian.Uint32(data[p+8 : p+12])),
			Add: int64(binary.LittleEndian.Uint64(data[p+12 : p+20])),
		}
		p += 20
		o.Rels = append(o.Rels, r)
	}
	o.Extra = len(data) - p
	return o
}

func v1241Object(t *testing.T, n string) kobj {
	t.Helper()
	_, kcc := a1Prepare(t)
	cmd := exec.Command(kcc, "native-object", n)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("native-object %s failed: %v\n%s", n, err, string(out))
	}
	text := strings.TrimSpace(string(out))
	if strings.Contains(text, "error[") {
		t.Fatalf("native-object %s refused: %s", n, text)
	}
	data, derr := hex.DecodeString(text)
	if derr != nil {
		t.Fatalf("native-object did not print hex: %v", derr)
	}
	return decodeKOBJ(t, data)
}

func TestPhaseV1241_ObjectCorpus0(t *testing.T) {
	o := v1241Object(t, "0")
	if o.TextLen != 1 || o.SymCount != 1 || o.RelCount != 0 || o.Entry != 0 || o.Extra != 0 {
		t.Fatalf("bad header: %+v", o)
	}
	if !bytes.Equal(o.Text, []byte{0xC3}) {
		t.Fatalf("text = %x, want c3", o.Text)
	}
	want := kobjSym{Name: "main", Section: 0, Off: 0, Binding: 1, Type: 1}
	if o.Syms[0] != want {
		t.Fatalf("symbol = %+v, want %+v", o.Syms[0], want)
	}
}

func TestPhaseV1241_ObjectCorpus1PCRel(t *testing.T) {
	o := v1241Object(t, "1")
	if o.TextLen != 6 || o.SymCount != 2 || o.RelCount != 1 || o.Extra != 0 {
		t.Fatalf("bad header: %+v", o)
	}
	if !bytes.Equal(o.Text, []byte{0xE8, 0, 0, 0, 0, 0xC3}) {
		t.Fatalf("text = %x", o.Text)
	}
	if o.Syms[1].Name != "helper" || o.Syms[1].Off != 5 {
		t.Fatalf("helper symbol = %+v", o.Syms[1])
	}
	want := kobjRel{Off: 1, Typ: 2, Sym: 1, Add: -4}
	if o.Rels[0] != want {
		t.Fatalf("relocation = %+v, want %+v", o.Rels[0], want)
	}
}

func TestPhaseV1241_ObjectCorpus2Addr64(t *testing.T) {
	o := v1241Object(t, "2")
	if o.TextLen != 11 || o.SymCount != 1 || o.RelCount != 1 || o.Extra != 0 {
		t.Fatalf("bad header: %+v", o)
	}
	if o.Text[0] != 0x48 || o.Text[1] != 0xB8 || o.Text[10] != 0xC3 {
		t.Fatalf("text = %x", o.Text)
	}
	want := kobjRel{Off: 2, Typ: 1, Sym: 0, Add: 0}
	if o.Rels[0] != want {
		t.Fatalf("relocation = %+v, want %+v", o.Rels[0], want)
	}
}

func TestPhaseV1241_UnknownCorpusRefused(t *testing.T) {
	_, kcc := a1Prepare(t)
	cmd := exec.Command(kcc, "native-object", "3")
	out, err := cmd.CombinedOutput()
	if err != nil && !strings.Contains(string(out), "unknown KOBJ corpus") {
		t.Fatalf("wrong refusal: %v\n%s", err, string(out))
	}
	if !strings.Contains(string(out), "unknown KOBJ corpus") {
		t.Fatalf("unknown corpus was not refused by name: %s", string(out))
	}
}

func TestPhaseV1241_SourceWiring(t *testing.T) {
	// The writer must live in .kark; a Go object writer would satisfy the
	// byte gate while proving nothing about Karkain's own capability.
	b, err := os.ReadFile(filepath.Join(repoRoot(t), "src", "compiler", "native_object.kark"))
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{"func natObjCorpus(n)", "func natObjBegin(", "KOBJ"} {
		if !strings.Contains(string(b), needle) {
			t.Errorf("native_object.kark is missing %q", needle)
		}
	}
}

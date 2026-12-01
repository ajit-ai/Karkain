package cli

// v1.2.41 second slice — the KOBJ v1 static linker, owned by Karkain.
//
// The first slice shipped the object WRITER (native_object.kark) and an
// independent Go decoder gate. This slice ships the LINKER (native_link.kark):
// concatenate two objects' text, build the global symbol table, apply ADDR64
// and PCREL32 relocations, and refuse ambiguous or malformed inputs by name.
//
// The Go side here is a TEST ORACLE, not the production path. It builds the
// input objects and computes the expected linked bytes from the KOBJ format
// specification; the bytes under test come from kcc's native-link subcommand.
// A Go implementation of the linker would make the byte comparison vacuous.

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

// v1241Sym and v1241Rel are the test-side view of a KOBJ symbol/relocation.
// Keeping them small and explicit makes the independently computed expectation
// readable rather than a second copy of the Karkain implementation.
type v1241Sym struct {
	name                       string
	section, offset, binding   uint32
	typ                        uint32
}

type v1241Rel struct {
	offset, typ, symIdx uint32
	addend              int64
}

type v1241Obj struct {
	text  []byte
	syms  []v1241Sym
	rels  []v1241Rel
	entry uint32
}

func v1241U32(b *bytes.Buffer, v uint32) {
	var tmp [4]byte
	binary.LittleEndian.PutUint32(tmp[:], v)
	b.Write(tmp[:])
}

// v1241Build serialises one KOBJ v1 object. This is an independent writer used
// only to construct test inputs; the gate never asks Go to do the linking.
func v1241Build(o v1241Obj) []byte {
	var b bytes.Buffer
	b.WriteString("KOBJ")
	v1241U32(&b, 1)
	v1241U32(&b, uint32(len(o.text)))
	v1241U32(&b, uint32(len(o.syms)))
	v1241U32(&b, uint32(len(o.rels)))
	v1241U32(&b, o.entry)
	b.Write(o.text)
	for _, s := range o.syms {
		v1241U32(&b, uint32(len(s.name)))
		b.WriteString(s.name)
		v1241U32(&b, s.section)
		v1241U32(&b, s.offset)
		v1241U32(&b, s.binding)
		v1241U32(&b, s.typ)
	}
	for _, r := range o.rels {
		v1241U32(&b, r.offset)
		v1241U32(&b, r.typ)
		v1241U32(&b, r.symIdx)
		var tmp [8]byte
		binary.LittleEndian.PutUint64(tmp[:], uint64(r.addend))
		b.Write(tmp[:])
	}
	return b.Bytes()
}

// v1241Expect computes the linked bytes from the format specification, with no
// reference to native_link.kark. It is the oracle the kcc answer is compared
// against, and it is deliberately a plain function of the two inputs.
func v1241Expect(a, b v1241Obj) []byte {
	out := append(append([]byte{}, a.text...), b.text...)
	bases := []int{0, len(a.text)}
	objs := []v1241Obj{a, b}
	table := map[string]int{}
	for i, o := range objs {
		for _, s := range o.syms {
			if s.binding == 1 {
				table[s.name] = bases[i] + int(s.offset)
			}
		}
	}
	for i, o := range objs {
		for _, r := range o.rels {
			addr := table[o.syms[r.symIdx].name] + int(r.addend)
			dest := bases[i] + int(r.offset)
			switch r.typ {
			case 1:
				binary.LittleEndian.PutUint64(out[dest:dest+8], uint64(addr))
			case 2:
				binary.LittleEndian.PutUint32(out[dest:dest+4], uint32(addr-(dest+4)))
			}
		}
	}
	return out
}

// v1241Link invokes the real CLI, which stages and runs kcc. The kcc side has
// no Go fallback: the linked bytes are produced entirely by native_link.kark.
func v1241Link(t *testing.T, a, b []byte) string {
	t.Helper()
	karkain := phase130Karkain(t)
	cmd := exec.Command(karkain, "native-link", hex.EncodeToString(a), hex.EncodeToString(b))
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("native-link failed: %v\nstdout:\n%s\nstderr:\n%s", err, out.String(), errOut.String())
	}
	return strings.TrimSpace(out.String())
}

// v1241PositiveCases exercise each relocation type and their combination.
// The two objects are DIFFERENT and have different symbol names, so a linker
// that merely echoed one object, or that ignored a relocation, fails.
func v1241PositiveCases() []struct {
	name string
	a, b v1241Obj
} {
	return []struct {
		name string
		a, b v1241Obj
	}{
		{
			name: "plain_concat",
			a: v1241Obj{
				text: []byte{0x90, 0xC3},
				syms: []v1241Sym{{"fa", 0, 0, 1, 1}},
			},
			b: v1241Obj{
				text: []byte{0x90, 0x90, 0xC3},
				syms: []v1241Sym{{"fb", 0, 0, 1, 1}},
			},
		},
		{
			// ADDR64 in the SECOND object references a symbol in the FIRST:
			// the patch address is the base of the second object's text.
			name: "addr64_forward",
			a: v1241Obj{
				text: bytes.Repeat([]byte{0x90}, 4),
				syms: []v1241Sym{{"start", 0, 0, 1, 1}},
			},
			b: v1241Obj{
				text: []byte{0x48, 0xB8, 0, 0, 0, 0, 0, 0, 0, 0, 0xC3},
				syms: []v1241Sym{
					{"start", 0, 0, 0, 0}, // local reference, resolved globally
					{"tail", 0, 0, 1, 1},
				},
				rels: []v1241Rel{{2, 1, 0, 0}},
			},
		},
		{
			// PCREL32: value = target - (base + patchOffset + 4) + addend.
			name: "pcrel32_backward",
			a: v1241Obj{
				text: []byte{0xC3},
				syms: []v1241Sym{{"caller", 0, 0, 1, 1}},
			},
			b: v1241Obj{
				text: []byte{0xE8, 0, 0, 0, 0, 0xC3},
				syms: []v1241Sym{{"caller", 0, 0, 0, 1}},
				rels: []v1241Rel{{1, 2, 0, 0}},
			},
		},
		{
			// A non-zero addend must be included in both kinds of relocation.
			name: "both_kinds_with_addends",
			a: v1241Obj{
				text: []byte{0x48, 0xB8, 0, 0, 0, 0, 0, 0, 0, 0, 0xC3},
				syms: []v1241Sym{
					{"first", 0, 0, 1, 1},
					{"second", 0, 0, 0, 0},
				},
				rels: []v1241Rel{{2, 1, 0, 3}},
			},
			b: v1241Obj{
				text: []byte{0xE8, 0, 0, 0, 0, 0xC3},
				syms: []v1241Sym{{"first", 0, 0, 0, 1}},
				rels: []v1241Rel{{1, 2, 0, -4}},
			},
		},
	}
}

// TestPhaseV1241L_LinkedBytesMatchTheIndependentOracle is the primary claim.
func TestPhaseV1241L_LinkedBytesMatchTheIndependentOracle(t *testing.T) {
	for _, c := range v1241PositiveCases() {
		c := c
		t.Run(c.name, func(t *testing.T) {
			gotHex := v1241Link(t, v1241Build(c.a), v1241Build(c.b))
			got, err := hex.DecodeString(gotHex)
			if err != nil {
				t.Fatalf("kcc answer is not hex: %v\n%s", err, gotHex)
			}
			want := v1241Expect(c.a, c.b)
			if !bytes.Equal(got, want) {
				t.Errorf("linked bytes differ:\n  got  % x\n  want % x", got, want)
			}
			if len(got) != len(c.a.text)+len(c.b.text) {
				t.Errorf("linked length = %d, want %d", len(got), len(c.a.text)+len(c.b.text))
			}
		})
	}
}

// v1241NegativeCase is a malformed or ambiguous object pair. Each expects a
// K142 refusal naming the cause, and no image bytes.
type v1241NegativeCase struct {
	name string
	a, b []byte
	want string
}

func v1241Negatives() []v1241NegativeCase {
	good := v1241Build(v1241Obj{
		text: []byte{0xC3},
		syms: []v1241Sym{{"only", 0, 0, 1, 1}},
	})
	badMagic := append([]byte{}, good...)
	badMagic[0] = 'X'
	badVersion := append([]byte{}, good...)
	binary.LittleEndian.PutUint32(badVersion[4:], 2)
	truncatedSym := v1241Build(v1241Obj{
		text: []byte{0xC3},
		syms: []v1241Sym{{"only", 0, 0, 1, 1}},
	})
	truncatedSym = truncatedSym[:len(truncatedSym)-2]
	badAddend := v1241Build(v1241Obj{
		text: []byte{0x48, 0xB8, 0, 0, 0, 0, 0, 0, 0, 0, 0xC3},
		syms: []v1241Sym{{"self", 0, 0, 1, 1}},
		rels: []v1241Rel{{2, 1, 0, 0}},
	})
	// Corrupt the high word of the addend without rebuilding the object.
	addHi := len(badAddend) - 4
	binary.LittleEndian.PutUint32(badAddend[addHi:], 1)
	badOffset := v1241Build(v1241Obj{
		text: []byte{0xC3},
		syms: []v1241Sym{{"self", 0, 0, 1, 1}},
		rels: []v1241Rel{{1, 1, 0, 0}},
	})
	return []v1241NegativeCase{
		{"bad_magic", badMagic, good, "error[K142]: bad KOBJ magic"},
		{"bad_version", badVersion, good, "error[K142]: unsupported KOBJ version"},
		{"short_object", []byte{0x4B, 0x4F}, good, "error[K142]: short KOBJ object"},
		{"truncated_symbol", truncatedSym, good, "error[K142]: truncated symbol"},
		{"duplicate_global", good, good, "error[K142]: duplicate global symbol 'only'"},
		{"undefined_symbol", v1241Build(v1241Obj{
			text: []byte{0x48, 0xB8, 0, 0, 0, 0, 0, 0, 0, 0, 0xC3},
			syms: []v1241Sym{{"ghost", 0, 0, 0, 0}},
			rels: []v1241Rel{{2, 1, 0, 0}},
		}), good, "error[K142]: undefined symbol 'ghost'"},
		{"addend_out_of_range", badAddend, good, "error[K142]: relocation addend out of range"},
		{"relocation_offset_past_text", badOffset, good, "error[K142]: relocation offset past text"},
		{"unknown_relocation_type", v1241Build(v1241Obj{
			text: []byte{0x90, 0x90, 0x90, 0x90, 0x90, 0x90, 0x90, 0x90, 0x90, 0x90, 0xC3},
			syms: []v1241Sym{{"self", 0, 0, 1, 1}},
			rels: []v1241Rel{{1, 7, 0, 0}},
		}), good, "error[K142]: unknown relocation type"},
	}
}

func TestPhaseV1241L_MalformedObjectsAreRefusedByName(t *testing.T) {
	for _, c := range v1241Negatives() {
		c := c
		t.Run(c.name, func(t *testing.T) {
			got := v1241Link(t, c.a, c.b)
			if !strings.Contains(got, c.want) {
				t.Errorf("refusal = %q, want it to contain %q", got, c.want)
			}
			if _, err := hex.DecodeString(got); err == nil && len(got) > 32 {
				t.Errorf("a refused link still returned image bytes: %.100s", got)
			}
		})
	}
}

func TestPhaseV1241L_DeterministicAndNonVacuous(t *testing.T) {
	a := v1241Build(v1241Obj{
		text: []byte{0x48, 0xB8, 0, 0, 0, 0, 0, 0, 0, 0, 0xC3},
		syms: []v1241Sym{{"alpha", 0, 0, 1, 1}},
	})
	b := v1241Build(v1241Obj{
		text: []byte{0xC3},
		syms: []v1241Sym{{"beta", 0, 0, 1, 1}},
	})
	first := v1241Link(t, a, b)
	second := v1241Link(t, a, b)
	if first != second {
		t.Errorf("two links of the same objects differ: %s / %s", first, second)
	}
	if len(first) < 16 {
		t.Fatalf("corpus produced too little output to be evidence: %q", first)
	}
	// The positive control: a DIFFERENT input must produce a DIFFERENT link.
	other := v1241Build(v1241Obj{
		text: []byte{0x90, 0xC3},
		syms: []v1241Sym{{"gamma", 0, 0, 1, 1}},
	})
	if changed := v1241Link(t, a, other); changed == first {
		t.Error("a different second object produced the same link; the comparison is vacuous")
	}
}

func TestPhaseV1241L_CIWiring(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("reading ci.yml: %v", err)
	}
	ci := string(data)
	for _, want := range []string{
		"Run v1.2.41 KOBJ static linker gate",
		"TestPhaseV1241L_",
	} {
		if !strings.Contains(ci, want) {
			t.Errorf("ci.yml does not contain %q; this gate must have its own step", want)
		}
	}
}

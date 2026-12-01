package cli

// v1.2.41 third slice — the N-object KOBJ link.
//
// The second slice linked exactly two objects. This one generalises to N,
// which is the prerequisite for changed-unit rebuild and unchanged-object
// reuse: before a cache can reuse an object, the linker must accept a list of
// independently built translation units and place a relocation in any one of
// them, including the last.
//
// The Go side stays a test oracle only. It builds the input objects with the
// KOBJ writer from phase_v1241_link_test.go (same package) and computes the
// expected linked bytes from the format specification; the bytes under test
// come from kcc's native-link-many subcommand.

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

// v1241mExpect computes the linked bytes for N objects from the KOBJ spec.
// No call into native_link.kark and no Go linker implementation is used to
// produce the bytes under test — this is the expectation, not the subject.
func v1241mExpect(objs ...v1241Obj) []byte {
	out := []byte{}
	bases := make([]int, len(objs))
	base := 0
	for i, o := range objs {
		bases[i] = base
		base += len(o.text)
		out = append(out, o.text...)
	}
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

func v1241mLinkRaw(t *testing.T, objs ...[]byte) string {
	t.Helper()
	karkain := phase130Karkain(t)
	args := []string{"native-link-many"}
	for _, o := range objs {
		args = append(args, hex.EncodeToString(o))
	}
	cmd := exec.Command(karkain, args...)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("native-link-many failed: %v\nstdout:\n%s\nstderr:\n%s", err, out.String(), errOut.String())
	}
	return strings.TrimSpace(out.String())
}

func v1241mLink(t *testing.T, objs ...v1241Obj) string {
	t.Helper()
	raw := make([][]byte, len(objs))
	for i, o := range objs {
		raw[i] = v1241Build(o)
	}
	return v1241mLinkRaw(t, raw...)
}

// multiObjectCorpus: three and four objects, with relocations in the SECOND
// and LAST object naming a symbol defined in the FIRST. That shape is exactly
// what the two-object linker could not express.
func multiObjectCorpus() []struct {
	name string
	objs []v1241Obj
} {
	return []struct {
		name string
		objs []v1241Obj
	}{
		{
			name: "three_objects_cross_references",
			objs: []v1241Obj{
				{
					text: []byte{0x90, 0xC3},
					syms: []v1241Sym{{"alpha", 0, 0, 1, 1}},
				},
				{
					text: []byte{0x48, 0xB8, 0, 0, 0, 0, 0, 0, 0, 0, 0xC3},
					syms: []v1241Sym{
						{"alpha", 0, 0, 0, 0},
						{"beta", 0, 0, 1, 1},
					},
					rels: []v1241Rel{{2, 1, 0, 0}},
				},
				{
					text: []byte{0xE8, 0, 0, 0, 0, 0xC3},
					syms: []v1241Sym{
						{"alpha", 0, 0, 0, 1},
						{"gamma", 0, 0, 1, 1},
					},
					rels: []v1241Rel{{1, 2, 0, 0}},
				},
			},
		},
		{
			name: "four_objects_last_references_first",
			objs: []v1241Obj{
				{text: []byte{0xC3}, syms: []v1241Sym{{"first", 0, 0, 1, 1}}},
				{text: []byte{0x90, 0x90}, syms: []v1241Sym{{"mid1", 0, 0, 1, 1}}},
				{text: []byte{0x90, 0x90, 0x90}, syms: []v1241Sym{{"mid2", 0, 0, 1, 1}}},
				{
					text: []byte{0x48, 0xB8, 0, 0, 0, 0, 0, 0, 0, 0, 0xC3},
					syms: []v1241Sym{{"first", 0, 0, 0, 0}},
					rels: []v1241Rel{{2, 1, 0, 7}},
				},
			},
		},
	}
}

func TestPhaseV1241M_LinkedBytesMatchTheIndependentOracle(t *testing.T) {
	for _, c := range multiObjectCorpus() {
		c := c
		t.Run(c.name, func(t *testing.T) {
			gotHex := v1241mLink(t, c.objs...)
			got, err := hex.DecodeString(gotHex)
			if err != nil {
				t.Fatalf("kcc answer is not hex: %v\n%s", err, gotHex)
			}
			want := v1241mExpect(c.objs...)
			if !bytes.Equal(got, want) {
				t.Errorf("linked bytes differ:\n  got  % x\n  want % x", got, want)
			}
			total := 0
			for _, o := range c.objs {
				total += len(o.text)
			}
			if len(got) != total {
				t.Errorf("linked length = %d, want %d", len(got), total)
			}
		})
	}
}

// TestPhaseV1241M_NObjectAgreesWithTwoObjectPath is the regression guard for
// the generalisation: the pre-existing two-object command and the new N-object
// command must agree byte for byte on the same two inputs.
func TestPhaseV1241M_NObjectAgreesWithTwoObjectPath(t *testing.T) {
	a := v1241Obj{
		text: []byte{0x48, 0xB8, 0, 0, 0, 0, 0, 0, 0, 0, 0xC3},
		syms: []v1241Sym{{"alpha", 0, 0, 1, 1}},
	}
	b := v1241Obj{
		text: []byte{0xE8, 0, 0, 0, 0, 0xC3},
		syms: []v1241Sym{{"alpha", 0, 0, 0, 1}},
		rels: []v1241Rel{{1, 2, 0, -4}},
	}
	two := v1241Link(t, v1241Build(a), v1241Build(b))
	many := v1241mLink(t, a, b)
	if two != many {
		t.Errorf("two-object and N-object paths disagree:\n  native-link      %s\n  native-link-many %s", two, many)
	}
}

func TestPhaseV1241M_MalformedLaterObjectFailsWithoutPartialImage(t *testing.T) {
	good := v1241Build(v1241Obj{
		text: []byte{0xC3},
		syms: []v1241Sym{{"only", 0, 0, 1, 1}},
	})
	badMagic := append([]byte{}, good...)
	badMagic[0] = 'X'
	got := v1241mLinkRaw(t, good, good, badMagic)
	if !strings.Contains(got, "error[K142]: bad KOBJ magic") {
		t.Errorf("a malformed third object was not refused by name: %q", got)
	}
	if _, err := hex.DecodeString(got); err == nil && len(got) > 32 {
		t.Errorf("a failed N-object link still returned image bytes: %.100s", got)
	}
}

func TestPhaseV1241M_DuplicateAcrossNonAdjacentObjects(t *testing.T) {
	a := v1241Build(v1241Obj{text: []byte{0xC3}, syms: []v1241Sym{{"dup", 0, 0, 1, 1}}})
	mid := v1241Build(v1241Obj{text: []byte{0x90}, syms: []v1241Sym{{"mid", 0, 0, 1, 1}}})
	got := v1241mLinkRaw(t, a, mid, a)
	if !strings.Contains(got, "error[K142]: duplicate global symbol 'dup'") {
		t.Errorf("duplicate global across objects 0 and 2 was not refused: %q", got)
	}
}

func TestPhaseV1241M_DeterministicAndNonVacuous(t *testing.T) {
	objs := multiObjectCorpus()[0].objs
	first := v1241mLink(t, objs...)
	second := v1241mLink(t, objs...)
	if first != second {
		t.Errorf("two links of the same objects differ: %s / %s", first, second)
	}
	if len(first) < 32 {
		t.Fatalf("corpus produced too little output to be evidence: %q", first)
	}
	// Changing only the LAST object's relocation must change the link. A symbol
	// NAME is not enough: names never appear in the linked text (only resolved
	// addresses do), so renaming an unreferenced global is a valid no-op and an
	// earlier draft of this control failed for that reason.
	changed := append([]v1241Obj{}, objs...)
	last := changed[2]
	last.rels = []v1241Rel{{1, 2, 0, 11}}
	changed[2] = last
	if got := v1241mLink(t, changed...); got == first {
		t.Error("a different last-object relocation produced the same link; the comparison is vacuous")
	}
}

func TestPhaseV1241M_CIWiring(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("reading ci.yml: %v", err)
	}
	ci := string(data)
	for _, want := range []string{
		"Run v1.2.41 multi-object link gate",
		"TestPhaseV1241M_",
	} {
		if !strings.Contains(ci, want) {
			t.Errorf("ci.yml does not contain %q; this gate must have its own step", want)
		}
	}
}

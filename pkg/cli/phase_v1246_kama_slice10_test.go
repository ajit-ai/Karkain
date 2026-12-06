// Package cli — KAMA Slice 10: final qualification evidence.
//
// A verification gate. It mechanically checks that every KAMA slice has its
// baseline note, a real gate file containing its test pattern, and a CI step;
// that the KIR pin is consistent; and that the final report states its honest
// boundaries. This is a gate file plus a CI step, like every KAMA slice.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type kamaSliceRef struct {
	name, note, gateFile, gatePattern, ciStep string
}

var kamaSliceRefs = []kamaSliceRef{
	{"1", "V1.2.46-KAMA-SLICE1-BASELINE.md", "phase_v1246_kama_slice1_test.go", "TestKAMASlice1_", "Run KAMA Slice 1 ownership gate"},
	{"2", "V1.2.46-KAMA-SLICE2-BASELINE.md", "phase_v1246_kama_slice2_test.go", "TestKAMASlice2_", "Run KAMA Slice 2 lifetime gate"},
	{"3", "V1.2.46-KAMA-SLICE3-BASELINE.md", "phase_v1246_kama_slice3_test.go", "TestKAMASlice3_", "Run KAMA Slice 3 escape analysis gate"},
	{"4", "V1.2.46-KAMA-SLICE4-BASELINE.md", "phase_v1246_kama_slice4_test.go", "TestKAMASlice4_", "Run KAMA Slice 4 deterministic destruction gate"},
	{"5", "V1.2.46-KAMA-SLICE5-BASELINE.md", "phase_v1246_kama_slice5_test.go", "TestKAMASlice5_", "Run KAMA Slice 5 allocator metadata gate"},
	{"6", "V1.2.46-KAMA-SLICE6-BASELINE.md", "phase_v1246_kama_slice6_test.go", "TestKAMASlice6_", "Run KAMA Slice 6 reference-count plan gate"},
	{"7", "V1.2.46-KAMA-SLICE7-BASELINE.md", "phase_v1246_kama_slice7_test.go", "TestKAMASlice7_", "Run KAMA Slice 7 arena plan gate"},
	{"8", "V1.2.46-KAMA-SLICE8-BASELINE.md", "phase_v1246_kama_slice8_test.go", "TestKAMASlice8_", "Run KAMA Slice 8 strategy planner gate"},
	{"9", "V1.2.46-KAMA-SLICE9-BASELINE.md", "phase_v1246_kama_slice9_test.go", "TestKAMASlice9_", "Run KAMA Slice 9 native parity and safety qualification gate"},
	{"10", "V1.2.46-KAMA-SLICE10-BASELINE.md", "phase_v1246_kama_slice10_test.go", "TestKAMASlice10_", "Run KAMA Slice 10 final qualification gate"},
}

func kamaSlice10Read(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("reading %s: %v", rel, err)
	}
	return string(b)
}

func TestKAMASlice10_EvidenceIsBackedByRealFiles(t *testing.T) {
	ci := kamaSlice10Read(t, ".github/workflows/ci.yml")
	for _, s := range kamaSliceRefs {
		note := kamaSlice10Read(t, "docs/audit/"+s.note)
		if len(note) < 200 {
			t.Errorf("slice %s baseline note is too short to be evidence", s.name)
		}
		gate := kamaSlice10Read(t, "pkg/cli/"+s.gateFile)
		if !strings.Contains(gate, "func "+s.gatePattern) {
			t.Errorf("slice %s gate file does not define %s", s.name, s.gatePattern)
		}
		if strings.Count(ci, s.ciStep) != 2 {
			t.Errorf("slice %s CI step %q appears %d times, want 2 (both jobs)",
				s.name, s.ciStep, strings.Count(ci, s.ciStep))
		}
	}
}

func TestKAMASlice10_KIRPinConsistent(t *testing.T) {
	for _, rel := range []string{
		"pkg/cli/phase122_pipeline_ownership_test.go",
		"pkg/cli/phase151a5_win_test.go",
	} {
		src := kamaSlice10Read(t, rel)
		if !strings.Contains(src, "24799") {
			t.Errorf("%s does not assert the CI-measured KIR pin 24799", rel)
		}
	}
}

func TestKAMASlice10_FinalReportStatesBoundaries(t *testing.T) {
	report := kamaSlice10Read(t, "docs/audit/KAMA-FINAL-QUALIFICATION.md")
	lowerReport := strings.ToLower(report)
	for _, phrase := range []string{
		"no critical safety defect introduced by KAMA",
		"v1.3.0 GA is not achieved",
		"REPRODUCED",
		"Tracing GC",
		"24799",
	} {
		if !strings.Contains(lowerReport, strings.ToLower(phrase)) {
			t.Errorf("final qualification report omits %q", phrase)
		}
	}
	// The two machine-checkable artifacts the report relies on must exist.
	for _, rel := range []string{
		"docs/inventory/kama-native-benchmarks.json",
		"docs/inventory/native-feature-matrix.json",
		"kama/KAMA_STATUS.md",
		"kama/KAMA_SPEC.md",
	} {
		if len(kamaSlice10Read(t, rel)) < 100 {
			t.Errorf("artifact %s is missing or empty", rel)
		}
	}
	spec := kamaSlice10Read(t, "kama/KAMA_SPEC.md")
	if !strings.Contains(spec, "Tracing GC is outside") && !strings.Contains(spec, "Tracing GC remains outside") {
		t.Error("KAMA_SPEC.md does not record the no-tracing-GC boundary")
	}
}

func TestKAMASlice10_GateIsWiredInCI(t *testing.T) {
	ci := kamaSlice10Read(t, ".github/workflows/ci.yml")
	if !strings.Contains(ci, "Run KAMA Slice 10 final qualification gate") {
		t.Error("ci.yml has no dedicated step 'Run KAMA Slice 10 final qualification gate'")
	}
}

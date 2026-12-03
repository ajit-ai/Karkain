package cli

// Guard for the CI dynamic build matrix. The 2026-11-29 rework emitted a bare
// JSON array into strategy.matrix. GitHub rejected it with "A sequence was not
// expected", so the build job never materialised and every run concluded
// failure with zero failed checks and no release archives. The canonical form
// is a MAPPING whose `include` key holds the JSON array of entries.
//
// The Go side only READS the workflow; this is a static guard, not a CI
// reimplementation.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ciWorkflowText(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("read ci.yml: %v", err)
	}
	return string(data)
}

func TestCIMatrix_DynamicBuildMatrixUsesInclude(t *testing.T) {
	text := ciWorkflowText(t)
	var lines []string
	for _, l := range strings.Split(text, "\n") {
		lines = append(lines, strings.TrimSpace(l))
	}
	joined := strings.Join(lines, "\n")

	// 1. The canonical form: matrix is a mapping with an include array.
	want := "include: ${{ fromJSON(needs.changes.outputs.build_matrix) }}"
	if !strings.Contains(joined, want) {
		t.Fatalf("ci.yml does not wrap the dynamic matrix under include:\nwant %q", want)
	}

	// 2. The regression form must be gone. A bare sequence under strategy.matrix
	//    is exactly what GitHub rejected at ci.yml:2015.
	bare := "matrix: ${{ fromJSON(needs.changes.outputs.build_matrix) }}"
	if strings.Contains(joined, bare) {
		t.Fatalf("ci.yml still uses a bare JSON sequence as strategy.matrix:\n%s", bare)
	}

	// 3. The producer still declares and writes the output; the guard must not
	//    pass merely by deleting the dynamic matrix.
	if !strings.Contains(joined, "build_matrix: ${{ steps.matrix.outputs.build_matrix }}") {
		t.Error("changes job no longer declares the build_matrix output")
	}
	if !strings.Contains(joined, `echo "build_matrix=$PR_MATRIX" >> "$GITHUB_OUTPUT"`) {
		t.Error("changes job no longer emits the PR matrix")
	}
	if !strings.Contains(joined, `echo "build_matrix=$ALL_MATRIX" >> "$GITHUB_OUTPUT"`) {
		t.Error("changes job no longer emits the full matrix")
	}

	// 4. A gate is a test file PLUS CI steps. Both the PR fast gate and full
	//    regression must invoke this check.
	stepRuns := 0
	for _, l := range lines {
		if strings.HasPrefix(l, "run:") && strings.Contains(l, "TestCIMatrix_") {
			stepRuns++
		}
	}
	if stepRuns < 2 {
		t.Fatalf("TestCIMatrix_ is wired into %d CI steps, want at least 2 (PR fast gate and full regression)", stepRuns)
	}
}

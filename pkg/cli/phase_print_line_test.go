package cli

import (
	"bytes"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Gate for the KIR-decoded binary-expression line reconstruction.
//
// KIR v1 records ONE line per statement (the statement-line convention of
// parsePrint), while the parser gives a binary expression the following line.
// The `index` branch of nkParseExpr already restores `line + 1` so the
// bounds reporter matches the Go oracle; NAT-DIV's binary-expression reporter
// (natCheckedIntDiv -> binaryLine(e)) missed the same reconstruction, so
// `boom.kark:2` was reported for a division on line 3 where the Go engine and
// the kcc C23 path both report `boom.kark:3` (develop CI run 51071084472).
//
// This gate asserts the line on ALL THREE paths without depending on Windows
// stderr (the documented native GetStdHandle limitation), so it runs and
// fails meaningfully on every host.

const phasePrintLineFixture = "func main() {\n    let z = 0\n    print(10 / z)\n}\n"

func TestPhasePrintLine_KIRAndNativeAndC23Agree(t *testing.T) {
	kcc := phase95KCC(t)
	bin := buildKarkain(t)
	hasGCC(t)

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "boom.kark"), []byte(phasePrintLineFixture), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	// 1. KIR v1 statement line (the documented statement-line convention).
	kirCmd := exec.Command(kcc, "kir", "boom.kark")
	kirCmd.Dir = dir
	kirRaw, kirErr := kirCmd.CombinedOutput()
	if kirErr != nil {
		t.Fatalf("kcc kir failed: %v\n%s", kirErr, kirRaw)
	}
	if !strings.Contains(string(kirRaw), "print (/ 10 z) line: 2") {
		t.Errorf("KIR did not record the print statement line 2:\n%s", kirRaw)
	}

	// 2. C23 path (must remain unchanged).
	c23Cmd := exec.Command(kcc, "build", "boom.kark", "--target", "c23")
	c23Cmd.Dir = dir
	c23Raw, c23Err := c23Cmd.CombinedOutput()
	if c23Err != nil {
		t.Fatalf("kcc build --target c23 failed: %v\n%s", c23Err, c23Raw)
	}
	c23, err := os.ReadFile(filepath.Join(dir, "boom.c23"))
	if err != nil {
		t.Fatalf("read boom.c23: %v", err)
	}
	if !bytes.Contains(c23, []byte(`karkain_checked_div(make_int(10), z, "boom.kark", 3)`)) {
		t.Error("C23 path lost binaryLine 3 for the division")
	}

	// 3. Native path: both reporter sites (zero divisor and overflow) must pass
	// line 3 in R8 to karkain_runtime_error: `41 b8 03 00 00 00 e8`.
	img := filepath.Join(dir, "boom.elf")
	cmd := exec.Command(bin, "build", filepath.Join(dir, "boom.kark"),
		"--target", "native-x86_64-linux", "--engine", "kcc", "-o", img)
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("native build failed: %v\n%s", err, out)
	}
	data, err := os.ReadFile(img)
	if err != nil {
		t.Fatalf("read native image: %v", err)
	}
	hexBytes := hex.EncodeToString(data)
	wantCall := "41b803000000e8"
	oldCall := "41b802000000e8"
	got := strings.Count(hexBytes, wantCall)
	if got != 2 {
		t.Errorf("native reporter line-3 call sites = %d, want 2 (hex contains old line-2 form: %v)",
			got, strings.Contains(hexBytes, oldCall))
	}
}

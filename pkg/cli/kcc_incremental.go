package cli

// v1.2.41 final slice — changed-unit rebuild and unchanged-object reuse.
//
// TASK 2E transfers decision, identity, enumeration, cache I/O and linking
// ownership into the native .kark driver (`kcc kark-incremental`). The helpers
// below (kccObjectMeta, kccObjectKey, kccObjectLoad, kccObjectStore,
// kccValidObject) are retained as compatibility APIs for direct callers and
// frozen gates; the production --incremental path no longer calls them.

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"karkain/pkg/codegen"
)

const kccObjectSchema = "karkain-kobj-v1"

type kccObjectMeta struct {
	Schema      string `json:"schema"`
	Target      string `json:"target"`
	SourceBase  string `json:"source_base"`
	SourceSHA   string `json:"source_sha256"`
	CompilerSHA string `json:"compiler_sha256"`
	FlagsSHA    string `json:"flags_sha256"`
	ObjectSHA   string `json:"object_sha256"`
}

func kccObjectKey(m *kccObjectMeta) string {
	return sha256Hex([]byte(strings.Join([]string{
		m.Schema, m.Target, m.SourceBase, m.SourceSHA, m.CompilerSHA, m.FlagsSHA,
	}, "\x00")))
}

func kccObjectPaths(cacheDir, key string) (dir, object, meta string) {
	dir = filepath.Join(cacheDir, "objects", key)
	return dir, filepath.Join(dir, "object.kobj"), filepath.Join(dir, "meta.json")
}

// kccValidObject checks the KOBJ v1 envelope without building an object model.
// It exists so a cached file whose bytes were truncated or replaced cannot be
// fed to the linker as if it were a real object.
func kccValidObject(data []byte) error {
	if len(data) < 24 {
		return fmt.Errorf("short KOBJ: %d bytes", len(data))
	}
	if string(data[0:4]) != "KOBJ" {
		return fmt.Errorf("bad KOBJ magic %q", data[0:4])
	}
	if v := binaryLE32(data[4:8]); v != 1 {
		return fmt.Errorf("unsupported KOBJ version %d", v)
	}
	textLen := int(binaryLE32(data[8:12]))
	symCount := int(binaryLE32(data[12:16]))
	relCount := int(binaryLE32(data[16:20]))
	p := 24
	if textLen < 0 || p+textLen > len(data) {
		return fmt.Errorf("KOBJ text extends past object")
	}
	p += textLen
	for i := 0; i < symCount; i++ {
		if p+4 > len(data) {
			return fmt.Errorf("KOBJ symbol table truncated")
		}
		n := int(binaryLE32(data[p : p+4]))
		p += 4
		if n < 0 || p+n+16 > len(data) {
			return fmt.Errorf("KOBJ symbol body truncated")
		}
		p += n + 16
	}
	for i := 0; i < relCount; i++ {
		if p+20 > len(data) {
			return fmt.Errorf("KOBJ relocation table truncated")
		}
		p += 20
	}
	return nil
}

func binaryLE32(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

// kccObjectLoad returns a cached object on a FULL identity match. A mismatch
// is a miss, never an error: a stale cache entry is rebuilt, not a failed build.
func kccObjectLoad(cacheDir, key string, want *kccObjectMeta) ([]byte, bool) {
	_, objPath, metaPath := kccObjectPaths(cacheDir, key)
	raw, err := os.ReadFile(metaPath)
	if err != nil {
		return nil, false
	}
	var got kccObjectMeta
	if json.Unmarshal(raw, &got) != nil {
		return nil, false
	}
	if got.Schema != kccObjectSchema || got.Target != want.Target ||
		got.SourceBase != want.SourceBase || got.SourceSHA != want.SourceSHA ||
		got.CompilerSHA != want.CompilerSHA || got.FlagsSHA != want.FlagsSHA {
		return nil, false
	}
	data, err := os.ReadFile(objPath)
	if err != nil || len(data) == 0 || sha256Hex(data) != got.ObjectSHA {
		return nil, false
	}
	if kccValidObject(data) != nil {
		return nil, false
	}
	return data, true
}

// kccObjectStore writes the object first and the metadata LAST, so a crashed
// store can never advertise a partial artifact.
func kccObjectStore(cacheDir, key string, m *kccObjectMeta, data []byte) error {
	dir, objPath, metaPath := kccObjectPaths(cacheDir, key)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	m.ObjectSHA = sha256Hex(data)
	if err := atomicWriteKCC(objPath, data); err != nil {
		return err
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return atomicWriteKCC(metaPath, raw)
}

// BuildCommandIncrementalKCC is the kcc-engine entry point for --incremental.
// Native targets go through the native-owned `kcc kark-incremental` driver;
// every other target keeps the historical C23 incremental path. The Go engine
// keeps BuildCommandIncremental unchanged (including its documented native
// refusal), so no frozen gate loses an assertion it was written to make.
func BuildCommandIncrementalKCC(targetFile, outputPath string, cfg codegen.Config, verbose bool, cacheDir string) CommandResult {
	if IsNativeTarget(cfg.Target) {
		return buildNativeIncremental(targetFile, outputPath, cfg, verbose, cacheDir)
	}
	return BuildCommandIncremental(targetFile, outputPath, cfg, verbose, cacheDir)
}

// buildNativeIncremental is a thin transport around `kcc kark-incremental`.
// TASK 2E: Go resolves kcc, passes absolute paths and maps [kark-exit] N; it
// does not enumerate units, hash sources or the compiler, read/write cache
// metadata, validate KOBJ, link or write an image.
func buildNativeIncremental(targetFile, outputPath string, cfg codegen.Config, verbose bool, cacheDir string) CommandResult {
	w := io.Writer(os.Stdout)
	if !verbose {
		w = io.Discard
	}
	bin, err := kccBinaryPath(w)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: fmt.Sprintf("cannot locate kcc for a native incremental build: %v", err)}
	}
	abs, err := filepath.Abs(targetFile)
	if err != nil {
		abs = targetFile
	}
	cacheAbs, err := filepath.Abs(cacheDir)
	if err != nil {
		cacheAbs = cacheDir
	}
	args := []string{"kark-incremental", abs, "--target", cfg.Target, "--cache", cacheAbs}
	if outputPath != "" {
		outAbs, aerr := filepath.Abs(outputPath)
		if aerr == nil {
			outputPath = outAbs
		}
		args = append(args, "--output", outputPath)
	}
	if verbose {
		args = append(args, "--verbose")
	}
	out, code := runKCC(bin, args...)
	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	status := -1
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(line, "[kark-exit] ") {
			if n, perr := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "[kark-exit] "))); perr == nil {
				status = n
			}
			continue
		}
		kept = append(kept, line)
	}
	msg := strings.TrimRight(strings.Join(kept, "\n"), "\n")
	if code != 0 && status < 0 {
		return CommandResult{ExitCode: ExitEnv, Message: fmt.Sprintf("kark-incremental could not complete (exit %d):\n%s", code, msg)}
	}
	exitCode := ExitSuccess
	if status >= 0 {
		switch status {
		case 3:
			exitCode = ExitCompile
		case 2:
			exitCode = ExitUsage
		case 0:
		default:
			exitCode = ExitFailure
		}
	} else if code != 0 {
		exitCode = ExitCompile
	}
	return CommandResult{ExitCode: exitCode, Message: msg}
}

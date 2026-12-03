package cli

// v1.2.41 final slice — changed-unit rebuild and unchanged-object reuse.
//
// Go owns enumeration, hashing, cache I/O and orchestration. It never builds
// an object or links an image: both are done by kcc, through `kcc build --kobj`
// and `kcc link`. The Go side is not a second compiler, and the existing
// kccCache* machinery for FINAL artifacts is deliberately not reused here —
// an object is a different artifact with a different identity.

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
// Native targets go through the KOBJ object cache; every other target keeps the
// historical C23 incremental path. The Go engine keeps BuildCommandIncremental
// unchanged (including its documented native refusal), so no frozen gate
// loses an assertion it was written to make.
func BuildCommandIncrementalKCC(targetFile, outputPath string, cfg codegen.Config, verbose bool, cacheDir string) CommandResult {
	if IsNativeTarget(cfg.Target) {
		return buildNativeIncremental(targetFile, outputPath, cfg, verbose, cacheDir)
	}
	return BuildCommandIncremental(targetFile, outputPath, cfg, verbose, cacheDir)
}

// buildNativeIncremental is the native branch of `karkain build --incremental`.
// One KOBJ per unit; an unchanged unit is replayed from the cache; the objects
// are linked by kcc into the final image.
func buildNativeIncremental(targetFile, outputPath string, cfg codegen.Config, verbose bool, cacheDir string) CommandResult {
	files, err := unitFiles(targetFile)
	if err != nil {
		return CommandResult{ExitCode: ExitFailure, Message: fmt.Sprintf("resolve incremental units: %v", err)}
	}
	if len(files) == 0 {
		return CommandResult{ExitCode: ExitFailure, Message: "No source files resolved for incremental build."}
	}
	w := io.Writer(os.Stdout)
	if !verbose {
		w = io.Discard
	}
	bin, err := kccBinaryPath(w)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: fmt.Sprintf("cannot locate kcc for a native incremental build: %v", err)}
	}
	compilerSHA, err := sha256File(bin)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: fmt.Sprintf("cannot hash kcc: %v", err)}
	}

	flags := []string{
		"target=" + cfg.Target,
		"host=" + NativeHostTarget(),
		"kir=1",
	}
	flagSHA := sha256Hex([]byte(strings.Join(flags, "\x00")))

	objects := make([]string, 0, len(files))
	compiled, reused, invalidated := 0, 0, 0
	for _, f := range files {
		data, rerr := os.ReadFile(f)
		if rerr != nil {
			return CommandResult{ExitCode: ExitFailure, Message: fmt.Sprintf("read %s: %v", f, rerr)}
		}
		base := filepath.Base(f)
		meta := &kccObjectMeta{
			Schema:      kccObjectSchema,
			Target:      cfg.Target,
			SourceBase:  base,
			SourceSHA:   sha256Hex(data),
			CompilerSHA: compilerSHA,
			FlagsSHA:    flagSHA,
		}
		key := kccObjectKey(meta)
		dir, objPath, metaPath := kccObjectPaths(cacheDir, key)
		if _, ok := kccObjectLoad(cacheDir, key, meta); ok {
			objects = append(objects, objPath)
			reused++
			if verbose {
				fmt.Printf("  karkain incremental object: reused %s\n", base)
			}
			continue
		}
		if _, serr := os.Stat(metaPath); serr == nil {
			invalidated++
		}
		if merr := os.MkdirAll(dir, 0o755); merr != nil {
			return CommandResult{ExitCode: ExitFailure, Message: fmt.Sprintf("create object cache: %v", merr)}
		}
		_ = os.Remove(objPath)
		out, code := runKCC(bin, "build", f, "--target", cfg.Target, "--kobj", "--output", objPath)
		if code != 0 {
			_ = os.Remove(objPath)
			return CommandResult{ExitCode: ExitCompile, Message: fmt.Sprintf("kcc build --kobj failed for %s (exit %d):\n%s", base, code, out)}
		}
		built, rerr := os.ReadFile(objPath)
		if rerr != nil || kccValidObject(built) != nil {
			return CommandResult{ExitCode: ExitCompile, Message: fmt.Sprintf("kcc produced an invalid KOBJ for %s", base)}
		}
		if serr := kccObjectStore(cacheDir, key, meta, built); serr != nil {
			return CommandResult{ExitCode: ExitFailure, Message: fmt.Sprintf("store object cache: %v", serr)}
		}
		objects = append(objects, objPath)
		compiled++
		if verbose {
			fmt.Printf("  karkain incremental object: compiled %s\n", base)
		}
	}

	exe := incrementalExePath(targetFile, outputPath)
	linkArgs := append([]string{"link"}, objects...)
	linkArgs = append(linkArgs, "-o", exe, "--target", cfg.Target)
	linkOut, code := runKCC(bin, linkArgs...)
	if code != 0 {
		return CommandResult{ExitCode: ExitCompile, Message: fmt.Sprintf("kcc link failed (exit %d):\n%s", code, linkOut)}
	}
	image, rerr := os.ReadFile(exe)
	if rerr != nil {
		return CommandResult{ExitCode: ExitFailure, Message: fmt.Sprintf("linked image missing: %v", rerr)}
	}
	if verr := kccNativeValidateImage(image, cfg.Target); verr != nil {
		return CommandResult{ExitCode: ExitCompile, Message: fmt.Sprintf("linked image is not a valid native container: %v", verr)}
	}

	summary := fmt.Sprintf("incremental native: %d module(s), %d compiled, %d reused, %d invalidated",
		len(files), compiled, reused, invalidated)
	if verbose {
		fmt.Println(summary)
	}
	return CommandResult{ExitCode: ExitSuccess, Message: "Build successful (incremental native). " + summary}
}

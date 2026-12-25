package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"karkain/pkg/codegen"
)

// v1.2.37: persistent kcc artifact cache.
//
// The kcc C23 path and the kcc native path are both deterministic for a given
// source, compiler and flag set, but neither had a persistent cache: every
// `kark run` re-emitted C23 and invoked gcc (or kcc's native driver) again.
// This cache stores the FINAL artifact, not intermediate C, keyed by:
//
//   - artifact kind and target (c23 / native-<target>);
//   - the exact assembled source text handed to kcc (or generated C23 for the
//     link step);
//   - the kcc binary's bytes (compiler identity, so a rebuilt kcc invalidates);
//   - deterministic flags (profile, winsock/TLS/sqlite, native regalloc, GCC
//     identity where GCC participates).
//
// The metadata carries provenance: a hit is only accepted when the stored
// artifact's SHA-256 matches the recorded value and the structural validator
// for its kind passes (native images use the oracle container parser). No Go
// backend is consulted and no image can enter this cache from a Go path.
//
// No speed claim is made here. The gate proves hit/miss/invalidation and byte
// identity; timing is host-dependent and is not asserted.

const kccCacheSchema = "karkain-kcc-cache-v1"

// kccCacheProvenance is recorded only after kcc's own output has been accepted
// by the existing provenance/validator path. It is never reconstructed here.
const kccCacheProvenance = "kcc"

type kccCacheMeta struct {
	Schema      string `json:"schema"`
	Target      string `json:"target"`
	SourceBase  string `json:"source_base"`
	SourceSHA   string `json:"source_sha256"`
	CompilerSHA string `json:"compiler_sha256"`
	FlagsSHA    string `json:"flags_sha256"`
	ArtifactSHA string `json:"artifact_sha256"`
	Provenance  string `json:"provenance"`
	Attribution string `json:"attribution,omitempty"`
	Hits        int    `json:"hits"`
}

// kccCacheDir is the persistent cache root. KARKAIN_KCC_CACHE_DIR overrides it
// for isolated tests; KARKAIN_KCC_CACHE=0 disables caching without changing any
// compiler behaviour.
func kccCacheDir() string {
	if d := os.Getenv("KARKAIN_KCC_CACHE_DIR"); d != "" {
		return d
	}
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "karkain", "kcc-cache-v1")
}

func kccCacheEnabled() bool { return os.Getenv("KARKAIN_KCC_CACHE") != "0" }

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func sha256File(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return sha256Hex(data), nil
}

// kccCacheMetaFor builds the identity record for one artifact. source is the
// exact text kcc consumed; sourceBase is the basename kcc embeds in runtime
// diagnostics; flags are already canonical strings.
func kccCacheMetaFor(target, sourceBase string, source []byte, compilerPath string, flags []string) (*kccCacheMeta, error) {
	compilerSHA, err := sha256File(compilerPath)
	if err != nil {
		return nil, err
	}
	return &kccCacheMeta{
		Schema:      kccCacheSchema,
		Target:      target,
		SourceBase:  sourceBase,
		SourceSHA:   sha256Hex(source),
		CompilerSHA: compilerSHA,
		FlagsSHA:    sha256Hex([]byte(strings.Join(flags, "\x00"))),
		Provenance:  kccCacheProvenance,
	}, nil
}

func kccCacheKey(m *kccCacheMeta) string {
	return sha256Hex([]byte(strings.Join([]string{
		m.Schema, m.Target, m.SourceBase, m.SourceSHA, m.CompilerSHA, m.FlagsSHA,
	}, "\x00")))
}

func kccCachePaths(key string) (dir, artifact, meta string) {
	dir = filepath.Join(kccCacheDir(), key)
	return dir, filepath.Join(dir, "artifact"), filepath.Join(dir, "meta.json")
}

// kccCacheLoad returns a cached artifact on a full identity match: schema,
// target, source hash, compiler hash, flags hash and artifact hash must all
// agree, and the caller's validator must accept the bytes. A hit increments the
// persisted hit count so gates can observe reuse without timing the host.
func kccCacheLoad(key string, want *kccCacheMeta, validate func([]byte) error) ([]byte, string, bool) {
	_, artifactPath, metaPath := kccCachePaths(key)
	metaData, err := os.ReadFile(metaPath)
	if err != nil {
		return nil, "", false
	}
	var got kccCacheMeta
	if json.Unmarshal(metaData, &got) != nil {
		return nil, "", false
	}
	if got.Schema != kccCacheSchema || got.Target != want.Target ||
		got.SourceBase != want.SourceBase ||
		got.SourceSHA != want.SourceSHA || got.CompilerSHA != want.CompilerSHA ||
		got.FlagsSHA != want.FlagsSHA || got.Provenance != kccCacheProvenance {
		return nil, "", false
	}
	data, err := os.ReadFile(artifactPath)
	if err != nil || len(data) == 0 || sha256Hex(data) != got.ArtifactSHA {
		return nil, "", false
	}
	if validate != nil && validate(data) != nil {
		return nil, "", false
	}
	got.Hits++
	if bumped, err := json.Marshal(got); err == nil {
		_ = atomicWriteKCC(metaPath, bumped)
	}
	return data, got.Attribution, true
}

// kccCacheStore persists an artifact atomically. The metadata is written LAST
// so a crashed store never advertises a partial artifact.
func kccCacheStore(key string, m *kccCacheMeta, artifact []byte, attribution string) error {
	dir, artifactPath, metaPath := kccCachePaths(key)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	m.ArtifactSHA = sha256Hex(artifact)
	m.Attribution = attribution
	m.Hits = 0
	if err := atomicWriteKCC(artifactPath, artifact); err != nil {
		return err
	}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return atomicWriteKCC(metaPath, data)
}

func atomicWriteKCC(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".kcc-cache-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}

// kccCacheGCCIdentity makes a changed C toolchain invalidate C23 cache keys.
// A missing gcc yields a stable sentinel; the caller still fails normally when
// a real link is required.
func kccCacheGCCIdentity() string {
	out, err := exec.Command("gcc", "--version").CombinedOutput()
	if err != nil {
		return "gcc-unavailable"
	}
	lines := strings.Split(string(out), "\n")
	if len(lines) == 0 {
		return "gcc-empty"
	}
	return strings.TrimSpace(lines[0])
}

// kccCacheC23Flags canonicalises everything that can change the linked C23
// executable other than its source text and the kcc binary itself.
func kccCacheC23Flags(cfg codegen.Config, sqliteArgs []string) []string {
	flags := []string{
		"c23",
		codegen.ProfileOptFlag(cfg.Profile),
		winsockLibFlag(),
		"gcc:" + kccCacheGCCIdentity(),
		"go:" + runtime.Version(),
		"host:" + runtime.GOOS + "/" + runtime.GOARCH,
		"tls:" + strings.Join(tlsLibFlags(), ","),
	}
	for _, arg := range sqliteArgs {
		if fi, err := os.Stat(arg); err == nil && fi.Mode().IsRegular() {
			if h, err := sha256File(arg); err == nil {
				flags = append(flags, "sqlite-content:"+h)
				continue
			}
		}
		flags = append(flags, "sqlite-flag:"+arg)
	}
	return flags
}

// kccCacheNativeFlags canonicalises native lowering inputs. The register
// allocator switch is included because it changes emitted bytes.
func kccCacheNativeFlags(profile, target string) []string {
	return []string{
		"native:" + target,
		codegen.ProfileOptFlag(profile),
		"regalloc:" + os.Getenv("KARKAIN_NATIVE_REGALLOC"),
		"go:" + runtime.Version(),
		"host:" + runtime.GOOS + "/" + runtime.GOARCH,
	}
}

// kccCacheMetaForNativeTarget builds the identity record and canonical flags
// for a kcc-produced C-free native image. Target "native:"+target is the
// metadata namespace (distinct from "c23"), while kccCacheNativeFlags carries
// the "native:"+target string once alongside profile, regalloc, Go version and
// host. One helper so cache hit and cache store cannot disagree.
func kccCacheMetaForNativeTarget(target, profile, sourceBase string, source []byte, compilerPath string) (*kccCacheMeta, []string, error) {
	flags := kccCacheNativeFlags(profile, target)
	m, err := kccCacheMetaFor("native:"+target, sourceBase, source, compilerPath, flags)
	return m, flags, err
}

// kccCacheWriteArtifact writes a cached artifact to an output path with the
// executable bit set on POSIX. os.WriteFile does not chmod an existing file.
func kccCacheWriteArtifact(path string, data []byte) error {
	if err := os.WriteFile(path, data, 0o755); err != nil {
		return err
	}
	return os.Chmod(path, 0o755)
}

// kccCacheNote emits a visible, non-timing reuse line under --verbose. It is
// deliberately separate from the program's stdout contract.
func kccCacheNote(w io.Writer, target string) {
	if w != nil {
		fmt.Fprintf(w, "reused cached kcc artifact (%s)\n", target)
	}
}

// Package cli — v1.2.45 package 1: atomic surface qualification.
//
// Measured baseline: Go emitted C11 stdatomic calls for @atomic_*; kcc had no
// token/parser/codegen arm at all and rejected the same source with
// error[K101] undefined function 'atomic_load'. The native platform decision
// (v1.2.13) still refuses atomics by name on native targets, and this gate
// keeps that refusal pinned on the kcc engine as well as Go.
//
// The C-inspection layer is deliberate: `let p = 0` is not a raw pointer, so
// the generated C is not executable on either engine. The contract here is the
// *emitted operation and memory order*, byte-for-byte against the Go oracle.
package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func v1245aSource(t *testing.T, name, expr string) string {
	t.Helper()
	return v1244Source(t, name, "func main() {\n let p = 0\n print("+expr+")\n}\n")
}

func v1245aGoC(t *testing.T, cli, path string) string {
	t.Helper()
	if _, _, code := v1244cBuild(t, cli, "", "go", path); code != 0 {
		t.Fatalf("Go C23 build failed: %d", code)
	}
	return v1245aReadC(t, filepath.Dir(path), ".c")
}

func v1245aKccC(t *testing.T, kcc, path string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, kcc, "build", path)
	cmd.Dir = filepath.Dir(path)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("kcc build failed: %v\n%s", err, out.String())
	}
	return v1245aReadC(t, filepath.Dir(path), ".c23")
}

func v1245aReadC(t *testing.T, dir, suffix string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), suffix) {
			continue
		}
		data, rerr := os.ReadFile(filepath.Join(dir, e.Name()))
		if rerr == nil && strings.Contains(string(data), "int main(") {
			return string(data)
		}
	}
	t.Fatalf("no generated C with suffix %s in %s", suffix, dir)
	return ""
}

func TestPhaseV1245A_C23EmissionMatchesGo(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	cases := []struct {
		name, expr, want string
	}{
		// v1.2.50: the first argument names a bounded atomic cell (an int
		// Value) and the operations return a Value, so the emitted text is
		// compilable and the same program can execute. The assertions keep
		// the original intent: operation and memory order, identical on both
		// engines.
		{"load_relaxed", `@atomic_load(p, "relaxed")`, `make_int(atomic_load_explicit(karkain_atomic_cell((long long)p.intVal), memory_order_relaxed))`},
		{"store_release", `@atomic_store(p, 7, "release")`, `(atomic_store_explicit(karkain_atomic_cell((long long)p.intVal), (int)(make_int(7).intVal), memory_order_release), make_int(0))`},
		{"fetch_add", `@atomic_fetch_add(p, 2, "acq_rel")`, `make_int(atomic_fetch_add_explicit(karkain_atomic_cell((long long)p.intVal), (int)(make_int(2).intVal), memory_order_acq_rel))`},
		{"fetch_sub", `@atomic_fetch_sub(p, 3, "seq_cst")`, `make_int(atomic_fetch_sub_explicit(karkain_atomic_cell((long long)p.intVal), (int)(make_int(3).intVal), memory_order_seq_cst))`},
		{"exchange_acquire", `@atomic_exchange(p, 4, "acquire")`, `make_int(atomic_exchange_explicit(karkain_atomic_cell((long long)p.intVal), (int)(make_int(4).intVal), memory_order_acquire))`},
		{"cas", `@atomic_cas(p, 1, 2, "acq_rel")`, `make_int(karkain_atomic_cas(karkain_atomic_cell((long long)p.intVal), (int)(make_int(1).intVal), (int)(make_int(2).intVal), memory_order_acq_rel))`},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := v1245aSource(t, tc.name, tc.expr)
			goC := v1245aGoC(t, cli, path)
			kccC := v1245aKccC(t, kcc, path)
			if !strings.Contains(goC, tc.want) {
				t.Errorf("Go C does not contain %q", tc.want)
			}
			if !strings.Contains(kccC, tc.want) {
				t.Errorf("kcc C does not contain %q\n%s", tc.want, kccC)
			}
			if !strings.Contains(goC, "#include <stdatomic.h>") || !strings.Contains(kccC, "#include <stdatomic.h>") {
				t.Error("a backend preamble is missing <stdatomic.h>")
			}
			if !strings.Contains(kccC, "karkain_atomic_cas(") {
				t.Error("kcc preamble is missing the CAS helper")
			}
		})
	}
}

func TestPhaseV1245A_NativeRefusalBothEngines(t *testing.T) {
	cli, kcc := v1244Prepare(t)
	path := v1245aSource(t, "refused", `@atomic_load(p, "relaxed")`)
	host := "native-x86_64-windows"
	if runtime.GOOS == "linux" {
		host = "native-x86_64-linux"
	} else if runtime.GOOS == "darwin" {
		host = "native-x86_64-macos"
	}
	for _, eng := range []string{"go", "kcc"} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		cmd := exec.CommandContext(ctx, cli, "build", path, "--engine", eng, "--target", host)
		cmd.Env = append(os.Environ(), "KARKAIN_KCC="+kcc)
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		err := cmd.Run()
		cancel()
		if err == nil {
			t.Errorf("%s accepted an atomic on the native target", eng)
		}
		if !strings.Contains(out.String(), "atomic") {
			t.Errorf("%s refusal does not name atomic:\n%s", eng, out.String())
		}
	}
}

func TestPhaseV1245A_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Run v1.2.45 atomic qualification gate") {
		t.Error("ci.yml has no dedicated step 'Run v1.2.45 atomic qualification gate'")
	}
}

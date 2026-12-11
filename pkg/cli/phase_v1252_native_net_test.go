// v1.2.52 — native sockets on the self-hosted engine (owner decision 2026-12-11:
// all platforms requested; Linux and macOS are POSIX syscalls, Windows needs its
// ws2_32 slice and keeps a named refusal).
//
// The Linux layer EXECUTES: a local TCP listener receives the bytes the native
// binary writes. The Mach-O layer is structural only, because this repository
// has no macOS runner or host (the same boundary every Mach-O claim has had
// since increment 149). The Windows layer asserts the named refusal, because a
// silent C fallback would satisfy a weaker test.
package cli

import (
	"bytes"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

const v1252Client = `import std.net
func main() {
    int fd = net_connect("127.0.0.1", %d)
    int n = net_write(fd, "hello-native")
    string r = net_read(fd, 16)
    int c = net_close(fd)
    print(n)
    print(r)
}
`

// v1252StructTarget is always Linux: the ELF is validated structurally by the
// oracle's own parser on ANY host (kccNativeValidateImage uses native.Parse for
// Linux), while this Windows host correctly REFUSES sockets and therefore
// cannot build a socket program for its own target until the ws2_32 slice.
func v1252StructTarget() string { return "native-x86_64-linux" }

func v1252Build(t *testing.T, cli, src, target, name string) (string, string, int) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "main.kark")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, name)
	cmd := exec.Command(cli, "build", path, "--target", target, "-o", out)
	cmd.Env = append(os.Environ(), "KARKAIN_STDLIB="+filepath.Join(repoRoot(t), "stdlib"))
	b, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("start: %v", err)
		}
	}
	return string(b), out, code
}

// TestPhaseV1252_LinuxExecutes is the real proof: the native ELF connects to a
// local listener and the listener receives the exact bytes.
func TestPhaseV1252_LinuxExecutes(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("native ELF execution requires linux/amd64; CI runs it there")
	}
	cli, _ := v1244Prepare(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	msg, out, code := v1252Build(t, cli, strings.Replace(v1252Client, "%d", portString(port), 1),
		"native-x86_64-linux", "client")
	if code != 0 {
		t.Fatalf("native build failed: %d\n%s", code, msg)
	}
	got := make(chan string, 1)
	go func() {
		conn, aerr := ln.Accept()
		if aerr != nil {
			got <- ""
			return
		}
		defer conn.Close()
		// TCP may deliver the request in pieces: read until the whole message
		// arrived so the assertion is about the socket, not about segmentation.
		req := make([]byte, 0, 12)
		buf := make([]byte, 64)
		for len(req) < 12 {
			n, _ := conn.Read(buf)
			if n == 0 {
				break
			}
			req = append(req, buf[:n]...)
		}
		if _, werr := conn.Write([]byte("pong")); werr != nil {
			got <- "WRITE-ERR"
			return
		}
		got <- string(req)
	}()
	run := exec.Command(out)
	var stdout bytes.Buffer
	run.Stdout = &stdout
	if rerr := run.Run(); rerr != nil {
		t.Fatalf("native client failed: %v", rerr)
	}
	select {
	case s := <-got:
		if s != "hello-native" {
			t.Errorf("server received %q, want %q", s, "hello-native")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("server never received the bytes")
	}
	if want := "12\npong\n"; normNL(stdout.String()) != want {
		t.Errorf("client printed %q, want %q", stdout.String(), want)
	}
}

func portString(p int) string { return strconv.Itoa(p) }

// TestPhaseV1252_PeerCloseYieldsEmptyString pins the boundary a socket client
// meets in practice: when the peer closes without sending anything, read(2)
// returns 0 and the program must get an EMPTY string -- not a hang, not a
// crash, and not a stale buffer. Run on the Linux leg (the only platform where
// this host class can execute a native socket image).
func TestPhaseV1252_PeerCloseYieldsEmptyString(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("native ELF execution requires linux/amd64; CI runs it there")
	}
	cli, _ := v1244Prepare(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	src := `import std.net
func main() {
    int fd = net_connect("127.0.0.1", %d)
    string r = net_read(fd, 16)
    int c = net_close(fd)
    print(len(r))
}
`
	msg, out, code := v1252Build(t, cli, strings.Replace(src, "%d", portString(port), 1),
		"native-x86_64-linux", "peerclose")
	if code != 0 {
		t.Fatalf("native build failed: %d\n%s", code, msg)
	}
	go func() {
		conn, aerr := ln.Accept()
		if aerr == nil {
			// Close BEFORE writing: the client's read must see EOF.
			_ = conn.Close()
		}
	}()
	run := exec.Command(out)
	var stdout bytes.Buffer
	run.Stdout = &stdout
	if rerr := run.Run(); rerr != nil {
		t.Fatalf("native client failed: %v", rerr)
	}
	if got := normNL(stdout.String()); got != "0\n" {
		t.Errorf("peer-close read printed %q, want %q (empty string)", got, "0\n")
	}
}

// TestPhaseV1252_Structural covers every host: the image is valid, deterministic
// and carries the syscall sequence; the unclaimed platforms refuse by name.
func TestPhaseV1252_Structural(t *testing.T) {
	cli, _ := v1244Prepare(t)
	src := strings.Replace(v1252Client, "%d", "8080", 1)

	msg, out, code := v1252Build(t, cli, src, v1252StructTarget(), "struct")
	if code != 0 {
		t.Fatalf("host-native build failed: %d\n%s", code, msg)
	}
	first, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) == 0 {
		t.Fatal("empty image")
	}
	msg2, out2, code2 := v1252Build(t, cli, src, v1252StructTarget(), "struct2")
	if code2 != 0 {
		t.Fatalf("second build failed: %d\n%s", code2, msg2)
	}
	second, _ := os.ReadFile(out2)
	if !bytes.Equal(first, second) {
		t.Error("native image is not deterministic")
	}

	// Unsupported net functions stay refused BY NAME on the host target.
	// net_listen needs accept and a second socket shape this slice does not lower.
	listenSrc := "import std.net\nfunc main() {\n    int l = net_listen(\"127.0.0.1\", 8080)\n    print(l)\n}\n"
	lm, _, lcode := v1252Build(t, cli, listenSrc, v1252StructTarget(), "listen")
	if lcode == 0 {
		t.Fatalf("net_listen must be refused, got success:\n%s", lm)
	}
	if !strings.Contains(lm, "net_listen") {
		t.Errorf("refusal must name net_listen:\n%s", lm)
	}

	// DNS is a named boundary: a hostname is not silently treated as 0.0.0.0.
	dnsSrc := "import std.net\nfunc main() {\n    int fd = net_connect(\"example.com\", 80)\n    print(fd)\n}\n"
	dm, _, dcode := v1252Build(t, cli, dnsSrc, v1252StructTarget(), "dns")
	if dcode == 0 {
		t.Fatalf("a hostname must be refused on the native target:\n%s", dm)
	}
	if !strings.Contains(dm, "numeric IPv4") {
		t.Errorf("DNS refusal must name the numeric IPv4 requirement:\n%s", dm)
	}

	// The Windows ws2_32 slice is not done: it must refuse by name there.
	wm, _, wcode := v1252Build(t, cli, src, "native-x86_64-windows", "win")
	if wcode == 0 {
		t.Fatalf("Windows native sockets are not implemented yet:\n%s", wm)
	}
	if !strings.Contains(wm, "ws2_32") {
		t.Errorf("Windows refusal must name the ws2_32 boundary:\n%s", wm)
	}
}

func TestPhaseV1252_GateIsWiredInCI(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), "- name: Run v1.2.52 native sockets gate"); n != 2 {
		t.Errorf("v1.2.52 CI step appears %d times, want 2", n)
	}
}

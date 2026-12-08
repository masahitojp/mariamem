//go:build !windows

package snapshot

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

const testOwnedBuild = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func externalTemplate(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	data := filepath.Join(root, "data")
	if e := os.Mkdir(data, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(data, "seed"), []byte("prepared-state"), 0600); e != nil {
		t.Fatal(e)
	}
	entries, e := Inventory(data)
	if e != nil {
		t.Fatal(e)
	}
	writeOwnedManifest(t, root, Manifest{Format: "mariamem-cold-snapshot", Version: 1, WASM: testOwnedBuild, Storage: "memory", Entries: entries})
	return root
}
func writeOwnedManifest(t *testing.T, root string, m Manifest) {
	t.Helper()
	b, e := json.Marshal(m)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(root, "manifest.json"), b, 0600); e != nil {
		t.Fatal(e)
	}
}
func ownedFDCount(t *testing.T) int {
	t.Helper()
	if runtime.GOOS == "linux" {
		entries, e := os.ReadDir("/proc/self/fd")
		if e != nil {
			t.Fatal(e)
		}
		return len(entries)
	}
	var limit syscall.Rlimit
	if e := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &limit); e != nil {
		t.Fatal(e)
	}
	count := 0
	for fd := uint64(0); fd < limit.Cur; fd++ {
		_, _, e := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETFD, 0)
		if e == 0 {
			count++
		}
	}
	return count
}

func TestOwnedImportRejectsChangedInput(t *testing.T) {
	for _, kind := range []string{"content", "extra", "missing", "size", "link", "manifest", "guest", "format"} {
		t.Run(kind, func(t *testing.T) {
			root := externalTemplate(t)
			build := testOwnedBuild
			switch kind {
			case "content":
				os.WriteFile(filepath.Join(root, "data/seed"), []byte("CHANGED!-state"), 0600)
			case "extra":
				os.WriteFile(filepath.Join(root, "data/extra"), []byte("x"), 0600)
			case "missing":
				os.Remove(filepath.Join(root, "data/seed"))
			case "size":
				os.Truncate(filepath.Join(root, "data/seed"), 1)
			case "link":
				os.Remove(filepath.Join(root, "data/seed"))
				os.Symlink("/dev/null", filepath.Join(root, "data/seed"))
			case "manifest":
				os.WriteFile(filepath.Join(root, "manifest.json"), []byte("{invalid"), 0600)
			case "guest":
				build = strings.Repeat("b", 64)
			case "format":
				m, e := readManifest(root, build)
				if e != nil {
					t.Fatal(e)
				}
				m.Version = 2
				writeOwnedManifest(t, root, m)
			}
			if o, e := Import(root, build); e == nil {
				o.Close()
				t.Fatal("invalid input accepted")
			}
		})
	}
}
func TestOwnedImportDetachedAndPinned(t *testing.T) {
	root := externalTemplate(t)
	o, e := Import(root, testOwnedBuild)
	if e != nil {
		t.Fatal(e)
	}
	defer o.Close()
	views, release, e := o.Acquire(testOwnedBuild)
	if e != nil {
		t.Fatal(e)
	}
	fd := -1
	for _, v := range views {
		if !v.Directory {
			fd = v.FD
		}
	}
	if e = os.WriteFile(filepath.Join(root, "data/seed"), []byte("changed externally"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.RemoveAll(root); e != nil {
		t.Fatal(e)
	}
	got := make([]byte, len("prepared-state"))
	if _, e = syscall.Pread(fd, got, 0); e != nil || string(got) != "prepared-state" {
		t.Fatalf("external change affected owned backing: %q %v", got, e)
	}
	started, done := make(chan struct{}), make(chan error, 1)
	go func() { close(started); done <- o.Close() }()
	<-started
	select {
	case e := <-done:
		t.Fatalf("Close returned while pinned: %v", e)
	case <-time.After(20 * time.Millisecond):
	}
	release()
	if e = <-done; e != nil {
		t.Fatal(e)
	}
	var st syscall.Stat_t
	if e = syscall.Fstat(fd, &st); e != syscall.EBADF {
		t.Fatalf("descriptor retained: %v", e)
	}
	if _, _, e = o.Acquire(testOwnedBuild); e == nil {
		t.Fatal("closed template acquired")
	}
}
func TestOwnedFailureAndCloseNoFDLeak(t *testing.T) {
	root := externalTemplate(t)
	warm, e := Import(root, testOwnedBuild)
	if e != nil {
		t.Fatal(e)
	}
	warm.Close()
	before := ownedFDCount(t)
	for i := 0; i < 60; i++ {
		o, e := Import(root, testOwnedBuild)
		if e != nil {
			t.Fatal(e)
		}
		if _, _, e = o.Acquire(strings.Repeat("b", 64)); e == nil {
			t.Fatal("wrong guest acquired")
		}
		o.Close()
		o.Close()
		original, e := os.ReadFile(filepath.Join(root, "data/seed"))
		if e != nil {
			t.Fatal(e)
		}
		os.WriteFile(filepath.Join(root, "data/seed"), []byte("wrong"), 0600)
		if o, e := Import(root, testOwnedBuild); e == nil {
			o.Close()
			t.Fatal("corruption accepted")
		}
		os.WriteFile(filepath.Join(root, "data/seed"), original, 0600)
	}
	runtime.GC()
	if after := ownedFDCount(t); after != before {
		t.Fatalf("FD count %d -> %d", before, after)
	}
}
func TestInheritedFailureClosesTransferredFD(t *testing.T) {
	root := externalTemplate(t)
	o, e := Import(root, testOwnedBuild)
	if e != nil {
		t.Fatal(e)
	}
	defer o.Close()
	v, release, e := o.Acquire(testOwnedBuild)
	if e != nil {
		t.Fatal(e)
	}
	defer release()
	var fd int
	for _, x := range v {
		if !x.Directory {
			fd, e = syscall.Dup(x.FD)
			if e != nil {
				t.Fatal(e)
			}
		}
	}
	h := Handoff{Manifest: o.manifest, Files: []Descriptor{{Name: "seed", FD: fd}}}
	if received, e := ReceiveInherited(h, strings.Repeat("b", 64)); e == nil {
		received.Close()
		t.Fatal("wrong guest accepted")
	}
	var st syscall.Stat_t
	if e = syscall.Fstat(fd, &st); e != syscall.EBADF {
		t.Fatalf("transferred FD leaked: %v", e)
	}
}

func TestManifestValidationBoundaries(t *testing.T) {
	emptySum := sha256.Sum256(nil)
	emptyHash := hex.EncodeToString(emptySum[:])
	zero := int64(0)

	base := func(entries map[string]Entry) Manifest {
		return Manifest{
			Format:  "mariamem-cold-snapshot",
			Version: 1,
			Storage: "memory",
			WASM:    testOwnedBuild,
			Entries: entries,
		}
	}

	// owned.go:79 — 0-byte regular file (*e.Bytes == 0) must be accepted.
	if err := checkManifest(base(map[string]Entry{
		".":     {Kind: "directory"},
		"empty": {Kind: "file", Bytes: &zero, SHA256: emptyHash},
	}), testOwnedBuild); err != nil {
		t.Fatalf("0-byte file manifest rejected: %v", err)
	}

	// owned.go:70 — ".." has path.Dir("..") == "." (present in Entries), so only entry name validation rejects it.
	if err := checkManifest(base(map[string]Entry{
		".":  {Kind: "directory"},
		"..": {Kind: "directory"},
	}), testOwnedBuild); err == nil {
		t.Fatal("expected error for '..' entry")
	}

	// owned.go:85 — valid file path whose parent directory is missing must be rejected.
	if err := checkManifest(base(map[string]Entry{
		".":        {Kind: "directory"},
		"sub/file": {Kind: "file", Bytes: &zero, SHA256: emptyHash},
	}), testOwnedBuild); err == nil {
		t.Fatal("expected error for entry with missing parent directory")
	}
}

func TestOwnedImportDirectoryEntryHasNegativeFD(t *testing.T) {
	root := externalTemplate(t)
	o, err := Import(root, testOwnedBuild)
	if err != nil {
		t.Fatal(err)
	}
	defer o.Close()

	entries, release, err := o.Acquire(testOwnedBuild)
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	sawDir := false
	for _, entry := range entries {
		if entry.Directory {
			sawDir = true
			if entry.FD != -1 {
				t.Fatalf("directory entry %q has FD=%d, want -1", entry.Name, entry.FD)
			}
		}
	}
	if !sawDir {
		t.Fatal("expected at least one directory entry")
	}
}

func TestReceiveInheritedAcceptsFD3Boundary(t *testing.T) {
	if os.Getenv("MARIAMEM_TEST_INHERITED_FD3") == "1" {
		raw := os.Getenv("MARIAMEM_TEST_INHERITED_MANIFEST")
		var m Manifest
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatal(err)
		}
		o, err := ReceiveInherited(Handoff{
			Manifest: m,
			Files:    []Descriptor{{Name: "seed", FD: 3}},
		}, testOwnedBuild)
		if err != nil {
			t.Fatalf("ReceiveInherited with FD=3 failed: %v", err)
		}
		if err := o.Close(); err != nil {
			t.Fatal(err)
		}
		return
	}

	root := externalTemplate(t)
	o, err := Import(root, testOwnedBuild)
	if err != nil {
		t.Fatal(err)
	}
	defer o.Close()

	var seedFile *os.File
	entries, release, err := o.Acquire(testOwnedBuild)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range entries {
		if !x.Directory {
			dupFD, dupErr := syscall.Dup(x.FD)
			if dupErr != nil {
				release()
				t.Fatal(dupErr)
			}
			seedFile = os.NewFile(uintptr(dupFD), x.Name)
			break
		}
	}
	release()
	if seedFile == nil {
		t.Fatal("missing seed file")
	}
	defer seedFile.Close()

	rawManifest, err := json.Marshal(o.manifest)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestReceiveInheritedAcceptsFD3Boundary$")
	cmd.ExtraFiles = []*os.File{seedFile} // Guaranteed FD 3 in child process on Unix.
	cmd.Env = append(os.Environ(),
		"MARIAMEM_TEST_INHERITED_FD3=1",
		"MARIAMEM_TEST_INHERITED_MANIFEST="+string(rawManifest),
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("FD 3 child helper failed: %v\n%s", err, out)
	}
}

func TestInventoryDigestErrorPropagates(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read chmod 0000 files")
	}
	dir := t.TempDir()
	unreadable := filepath.Join(dir, "secret")
	if err := os.WriteFile(unreadable, []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(unreadable, 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(unreadable, 0o600)

	if _, err := inventory(context.Background(), dir); err == nil {
		t.Fatal("expected digest error for unreadable file")
	}
}

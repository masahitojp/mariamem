package base

import (
	"bytes"
	"encoding/binary"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"
)

func allocationModule() *Module {
	b := make([]byte, 65536)
	size := new(atomic.Uint64)
	size.Store(65536)
	return &Module{Memory: b, M: unsafe.Pointer(&b[0]), MemSize: size, MemShared: true}
}

func openTestFD(t *testing.T, w *WasiStubs, name string, rights int64) int32 {
	t.Helper()
	m := allocationModule()
	copy(m.Memory[256:], name)
	if rc := w.Path_open(m, 3, 0, 256, int32(len(name)), 0, rights, 0, 0, 320); rc != 0 {
		t.Fatalf("Path_open(%q) = %d", name, rc)
	}
	return int32(binary.LittleEndian.Uint32(m.Memory[320:]))
}

func TestAllocationContracts(t *testing.T) {
	for _, kind := range []string{"memory", "native"} {
		for _, c := range []struct {
			name   string
			off, n int64
			size   int64
			reject bool
		}{
			{"inside", 0, 4, 16, false},
			{"zero", 0, 0, 16, true},
			{"zero-beyond", 32, 0, 16, true},
			{"grow", 16, 16, 32, false},
			{"unsigned-wrap", -1, 1, 16, true},
			{"signed-limit", 1<<63 - 1, 1, 16, true},
		} {
			t.Run(kind+"/"+c.name, func(t *testing.T) {
				var fs FS
				var verify func() ([]byte, int64)
				if kind == "memory" {
					mfs := NewSliceMemFS()
					_ = mfs.WriteFile("f", []byte("0123456789abcdef"), 0600)
					fs = mfs
					verify = func() ([]byte, int64) {
						f, _ := mfs.OpenFile("f", os.O_RDONLY, 0)
						defer f.Close()
						st, _ := f.Stat()
						b := make([]byte, st.Size())
						_, _ = f.ReadAt(b, 0)
						return b, st.Size()
					}
				} else {
					dir := t.TempDir()
					_ = os.WriteFile(dir+"/f", []byte("0123456789abcdef"), 0600)
					hfs, err := HostFS(dir)
					if err != nil {
						t.Fatal(err)
					}
					if closer, ok := hfs.(interface{ Close() error }); ok {
						defer closer.Close()
					}
					fs = hfs
					verify = func() ([]byte, int64) {
						b, _ := os.ReadFile(dir + "/f")
						return b, int64(len(b))
					}
				}
				w := NewWASI(WASIConfig{FS: fs})
				defer w.CloseDescriptors()
				fd := openTestFD(t, w, "f", 2|64)
				rc := w.Fd_allocate(nil, fd, c.off, c.n)
				if (rc != 0) != c.reject {
					t.Fatal("errno", rc)
				}
				b, sz := verify()
				if sz != c.size {
					t.Fatal("size", sz)
				}
				if string(b[:16]) != "0123456789abcdef" || !bytes.Equal(b[16:], make([]byte, len(b)-16)) {
					t.Fatal("contents changed")
				}
			})
		}
	}
}

func TestAllocationReadonlyAndInvalid(t *testing.T) {
	for _, kind := range []string{"memory", "native"} {
		t.Run(kind, func(t *testing.T) {
			var fs FS
			if kind == "memory" {
				mfs := NewSliceMemFS()
				_ = mfs.WriteFile("f", []byte("contents"), 0600)
				fs = mfs
			} else {
				dir := t.TempDir()
				_ = os.WriteFile(dir+"/f", []byte("contents"), 0600)
				hfs, err := HostFS(dir)
				if err != nil {
					t.Fatal(err)
				}
				if closer, ok := hfs.(interface{ Close() error }); ok {
					defer closer.Close()
				}
				fs = hfs
			}
			w := NewWASI(WASIConfig{FS: fs})
			defer w.CloseDescriptors()
			fd := openTestFD(t, w, "f", 2) // read-only
			for _, n := range []int64{2, 32} {
				if rc := w.Fd_allocate(nil, fd, 0, n); rc != _wasiEBADF {
					t.Fatal("readonly", rc)
				}
			}
			if rc := w.Fd_allocate(nil, 999, 0, 2); rc != _wasiEBADF {
				t.Fatal("invalid", rc)
			}
		})
	}
}

func TestAllocationConcurrentHandles(t *testing.T) {
	for _, kind := range []string{"memory", "native"} {
		t.Run(kind, func(t *testing.T) {
			var fs FS
			var verify func() ([]byte, int64)
			if kind == "memory" {
				mfs := NewSliceMemFS()
				_ = mfs.WriteFile("f", []byte("0123456789abcdef"), 0600)
				fs = mfs
				verify = func() ([]byte, int64) {
					f, _ := mfs.OpenFile("f", os.O_RDONLY, 0)
					defer f.Close()
					st, _ := f.Stat()
					b := make([]byte, st.Size())
					_, _ = f.ReadAt(b, 0)
					return b, st.Size()
				}
			} else {
				dir := t.TempDir()
				_ = os.WriteFile(dir+"/f", []byte("0123456789abcdef"), 0600)
				hfs, err := HostFS(dir)
				if err != nil {
					t.Fatal(err)
				}
				if closer, ok := hfs.(interface{ Close() error }); ok {
					defer closer.Close()
				}
				fs = hfs
				verify = func() ([]byte, int64) {
					b, _ := os.ReadFile(dir + "/f")
					return b, int64(len(b))
				}
			}
			w0 := NewWASI(WASIConfig{FS: fs})
			w1 := NewWASI(WASIConfig{FS: fs})
			defer w0.CloseDescriptors()
			defer w1.CloseDescriptors()
			fd0 := openTestFD(t, w0, "f", 2|64)
			fd1 := openTestFD(t, w1, "f", 2|64)
			var wg sync.WaitGroup
			wg.Add(2)
			go func() {
				defer wg.Done()
				m := allocationModule()
				copy(m.Memory[32:], []byte("marker"))
				binary.LittleEndian.PutUint32(m.Memory[0:], 32)
				binary.LittleEndian.PutUint32(m.Memory[4:], 6)
				for i := 0; i < 1000; i++ {
					if w0.Fd_filestat_set_size(m, fd0, 4096) != 0 {
						t.Error("resize")
					}
					if w0.Fd_pwrite(m, fd0, 0, 1, 4090, 16) != 0 {
						t.Error("write")
					}
				}
			}()
			go func() {
				defer wg.Done()
				for i := 0; i < 1000; i++ {
					if w1.Fd_allocate(nil, fd1, 0, 32) != 0 {
						t.Error("allocate")
					}
				}
			}()
			wg.Wait()
			b, sz := verify()
			if sz != 4096 {
				t.Fatal("allocation shrank concurrent growth", sz)
			}
			if string(b[4090:4096]) != "marker" {
				t.Fatal("tail lost", string(b[4090:4096]))
			}
		})
	}
}

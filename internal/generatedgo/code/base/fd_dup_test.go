package base

import (
	"encoding/binary"
	"os"
	"testing"
)

type countedDupFile struct {
	File
	closes int
}

func (f *countedDupFile) Close() error { f.closes++; return f.File.Close() }

type dupTestFS struct {
	*BlockMemFS
	opened *countedDupFile
}

func (d *dupTestFS) OpenFile(name string, flag int, perm os.FileMode) (File, error) {
	f, err := d.BlockMemFS.OpenFile(name, flag, perm)
	if err != nil {
		return nil, err
	}
	if name == "dup" {
		d.opened = &countedDupFile{File: f}
		return d.opened, nil
	}
	return f, nil
}

func TestDuplicateLastAliasClosesUnderlyingFile(t *testing.T) {
	for _, closeOriginal := range []bool{false, true} {
		m := allocationModule()
		dfs := &dupTestFS{BlockMemFS: NewBlockMemFS()}
		if err := dfs.WriteFile("dup", []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
		w := NewWASI(WASIConfig{FS: dfs})
		copy(m.Memory[256:], "dup")
		if rc := w.Path_open(m, 3, 0, 256, 3, 0, 2|64, 0, 0, 320); rc != 0 {
			t.Fatal("open", rc)
		}
		origFD := int32(binary.LittleEndian.Uint32(m.Memory[320:]))
		f := dfs.opened
		if rc := w.Fd_dup(m, origFD, 64); rc != 0 {
			t.Fatal(rc)
		}
		alias := int32(binary.LittleEndian.Uint32(m.Memory[64:]))
		first, last := alias, origFD
		if closeOriginal {
			first, last = last, first
		}
		if rc := w.Fd_close(m, first); rc != 0 || f.closes != 0 {
			t.Fatal("closed underlying file before final alias", rc, f.closes)
		}
		if rc := w.Fd_close(m, last); rc != 0 || f.closes != 1 {
			t.Fatal("final alias did not close exactly once", rc, f.closes)
		}
		if err := w.CloseDescriptors(); err != nil || f.closes != 1 {
			t.Fatal("cleanup closed an already released file", err, f.closes)
		}
	}
}

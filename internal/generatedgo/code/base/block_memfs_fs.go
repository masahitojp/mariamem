package base

import (
	"io/fs"
	"os"
	"syscall"
	"time"
)

var (
	_ FS         = (*BlockMemFS)(nil)
	_ OpenRootFS = (*BlockMemFS)(nil)
	_ File       = (*blockMemFile)(nil)
	_ FS         = (*Directory)(nil)
	_ OpenRootFS = (*Directory)(nil)
)

func (fsys *BlockMemFS) Chmod(name string, mode os.FileMode) error {
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	n, err := fsys.lookup(name)
	if err != nil {
		return err
	}
	if n.dir {
		n.mode = os.ModeDir | (mode & os.ModePerm)
	} else {
		n.mode = mode & os.ModePerm
	}
	return nil
}
func (fsys *BlockMemFS) Chown(name string, uid, gid int) error  { return nil }
func (fsys *BlockMemFS) Lchown(name string, uid, gid int) error { return nil }
func (fsys *BlockMemFS) Lchtimes(name string, atime, mtime time.Time) error {
	return fsys.Chtimes(name, atime, mtime)
}
func (fsys *BlockMemFS) Unlink(name string) error {
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	parent, leaf, err := fsys.lookupParent(name)
	if err != nil {
		return err
	}
	n, ok := parent.children[leaf]
	if !ok {
		return fs.ErrNotExist
	}
	if n.dir {
		return syscall.EISDIR
	}
	delete(parent.children, leaf)
	return nil
}
func (fsys *BlockMemFS) Rmdir(name string) error {
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	parent, leaf, err := fsys.lookupParent(name)
	if err != nil {
		return err
	}
	n, ok := parent.children[leaf]
	if !ok {
		return fs.ErrNotExist
	}
	if !n.dir {
		return syscall.ENOTDIR
	}
	if len(n.children) > 0 {
		return syscall.ENOTEMPTY
	}
	delete(parent.children, leaf)
	return nil
}
func (fsys *BlockMemFS) Close() error { return nil }
func (fsys *BlockMemFS) OpenRoot(name string) (FS, error) {
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	n, err := fsys.lookup(name)
	if err != nil {
		return nil, err
	}
	if !n.dir {
		return nil, syscall.ENOTDIR
	}
	return &Directory{fs: fsys, node: n}, nil
}

func (f *blockMemFile) Chmod(mode os.FileMode) error {
	f.fsys.mu.Lock()
	defer f.fsys.mu.Unlock()
	if f.node.dir {
		f.node.mode = os.ModeDir | (mode & os.ModePerm)
	} else {
		f.node.mode = mode & os.ModePerm
	}
	return nil
}
func (f *blockMemFile) Chown(uid, gid int) error { return nil }

func (d *Directory) Chtimes(name string, _ time.Time, mtime time.Time) error {
	d.fs.mu.Lock()
	defer d.fs.mu.Unlock()
	n, err := d.lookup(name)
	if err != nil {
		return err
	}
	n.modTime = mtime
	return nil
}
func (d *Directory) Lchtimes(name string, atime, mtime time.Time) error {
	return d.Chtimes(name, atime, mtime)
}
func (d *Directory) Chmod(name string, mode os.FileMode) error {
	d.fs.mu.Lock()
	defer d.fs.mu.Unlock()
	n, err := d.lookup(name)
	if err != nil {
		return err
	}
	if n.dir {
		n.mode = os.ModeDir | (mode & os.ModePerm)
	} else {
		n.mode = mode & os.ModePerm
	}
	return nil
}
func (d *Directory) Chown(name string, uid, gid int) error  { return nil }
func (d *Directory) Lchown(name string, uid, gid int) error { return nil }
func (d *Directory) Mkdir(name string, perm os.FileMode) error {
	d.fs.mu.Lock()
	defer d.fs.mu.Unlock()
	parent, leaf, err := d.parent(name)
	if err != nil {
		return err
	}
	if _, exists := parent.children[leaf]; exists {
		return fs.ErrExist
	}
	now := time.Now()
	n := &blockMemNode{name: leaf, dir: true, mode: os.ModeDir | perm, modTime: now, parent: parent, children: make(map[string]*blockMemNode)}
	parent.children[leaf] = n
	return nil
}
func (d *Directory) Unlink(name string) error {
	d.fs.mu.Lock()
	defer d.fs.mu.Unlock()
	parent, leaf, err := d.parent(name)
	if err != nil {
		return err
	}
	n, ok := parent.children[leaf]
	if !ok {
		return fs.ErrNotExist
	}
	if n.dir {
		return syscall.EISDIR
	}
	delete(parent.children, leaf)
	return nil
}
func (d *Directory) Rmdir(name string) error {
	d.fs.mu.Lock()
	defer d.fs.mu.Unlock()
	parent, leaf, err := d.parent(name)
	if err != nil {
		return err
	}
	n, ok := parent.children[leaf]
	if !ok {
		return fs.ErrNotExist
	}
	if !n.dir {
		return syscall.ENOTDIR
	}
	if len(n.children) > 0 {
		return syscall.ENOTEMPTY
	}
	delete(parent.children, leaf)
	return nil
}
func (d *Directory) Rename(oldName, newName string) error {
	d.fs.mu.Lock()
	defer d.fs.mu.Unlock()
	op, ol, err := d.parent(oldName)
	if err != nil {
		return err
	}
	n, ok := op.children[ol]
	if !ok {
		return fs.ErrNotExist
	}
	np, nl, err := d.parent(newName)
	if err != nil {
		return err
	}
	delete(op.children, ol)
	n.name = nl
	n.parent = np
	np.children[nl] = n
	return nil
}
func (d *Directory) Stat(name string) (os.FileInfo, error) { return d.Lstat(name) }
func (d *Directory) Symlink(_, _ string) error             { return fs.ErrPermission }
func (d *Directory) Link(_, _ string) error                { return fs.ErrPermission }
func (d *Directory) Close() error                          { return nil }
func (d *Directory) OpenRoot(name string) (FS, error) {
	d.fs.mu.Lock()
	defer d.fs.mu.Unlock()
	n, err := d.lookup(name)
	if err != nil {
		return nil, err
	}
	if !n.dir {
		return nil, syscall.ENOTDIR
	}
	return &Directory{fs: d.fs, node: n}, nil
}

// IgnoreSIGPIPE prevents broken-pipe writes from terminating the guest via SIGPIPE,
// preserving the existing EPIPE errno contract across Unix and Windows.
func IgnoreSIGPIPE(_ SignalTarget, sig int32) (bool, error) { return sig == wasiSIGPIPE, nil }

// Handwritten BlockMemFS ownership; adapted from goccy/wasm2go (MIT), pinned
// BlockMemFS implementation migrated to goccy/wasm2go v0.6.6
// (00aa9c706bd201543ed977474c4ad419be9f3809) WASIConfig / OpenRootFS.
// See block_memfs_fs.go for the FS / File / OpenRootFS adapter.
package base

import (
	"github.com/masahitojp/mariamem/internal/prepared"
	"io"
	"io/fs"
	"os"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

// BlockMemFS is an in-memory read/write FS. Each value is an independent tree, so
// two interpreters given separate BlockMemFS values cannot observe each other's
// files (full per-interpreter filesystem isolation, no disk). Build one with
// NewSliceMemFS. Safe for concurrent use.
type BlockMemFS struct {
	blockStorage bool
	rootSource   *prepared.RootSource
	mu           sync.Mutex
	root         *blockMemNode
}

// NewSliceMemFS returns an empty in-memory filesystem with a root directory.
func NewSliceMemFS() *BlockMemFS {
	return &BlockMemFS{root: &blockMemNode{dir: true, mode: os.ModeDir | 0o755, modTime: time.Unix(0, 0), children: map[string]*blockMemNode{}}}
}

// blockMemNode is a file or directory in a BlockMemFS tree.
type blockMemNode struct {
	blocks   *blockStorage
	parent   *blockMemNode // stable parent identity; retained after unlink
	name     string
	dir      bool
	mode     os.FileMode
	modTime  time.Time
	data     []byte
	children map[string]*blockMemNode
}

func blockMemSplit(name string) []string {
	name = strings.Trim(name, "/")
	if name == "" {
		return nil
	}
	raw := strings.Split(name, "/")
	out := make([]string, 0, len(raw))
	for _, p := range raw {
		switch p {
		case "", ".":
		case "..":
			if len(out) > 0 {
				out = out[:len(out)-1]
			}
		default:
			out = append(out, p)
		}
	}
	return out
}

// lookup resolves name to a node. Caller holds fsys.mu.
func (fsys *BlockMemFS) lookup(name string) (*blockMemNode, error) {
	n := fsys.root
	for _, part := range blockMemSplit(name) {
		if !n.dir {
			return nil, fs.ErrNotExist
		}
		c, ok := n.children[part]
		if !ok {
			return nil, fs.ErrNotExist
		}
		n = c
	}
	return n, nil
}

// lookupParent resolves the parent dir of name. Caller holds fsys.mu.
func (fsys *BlockMemFS) lookupParent(name string) (*blockMemNode, string, error) {
	parts := blockMemSplit(name)
	if len(parts) == 0 {
		return nil, "", fs.ErrInvalid
	}
	n := fsys.root
	for _, part := range parts[:len(parts)-1] {
		c, ok := n.children[part]
		if !ok || !c.dir {
			return nil, "", fs.ErrNotExist
		}
		n = c
	}
	return n, parts[len(parts)-1], nil
}

func (fsys *BlockMemFS) OpenFile(name string, flag int, perm os.FileMode) (File, error) {
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	node, err := fsys.lookup(name)
	if err != nil {
		if flag&os.O_CREATE == 0 {
			return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
		}
		parent, base, perr := fsys.lookupParent(name)
		if perr != nil {
			return nil, &fs.PathError{Op: "open", Path: name, Err: perr}
		}
		node = &blockMemNode{parent: parent, name: base, mode: perm & 0o777, modTime: time.Now()}
		parent.children[base] = node
		fsys.enroll(node)
	} else {
		if flag&os.O_EXCL != 0 && flag&os.O_CREATE != 0 {
			return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrExist}
		}
		if flag&os.O_TRUNC != 0 && !node.dir {
			if node.blocks != nil {
				if err := node.blocks.resize(0); err != nil {
					return nil, err
				}
			} else {
				node.data = node.data[:0]
			}
			node.modTime = time.Now()
		}
	}
	f := &blockMemFile{fsys: fsys, node: node, writable: flag&(os.O_WRONLY|os.O_RDWR) != 0}
	if flag&os.O_APPEND != 0 {
		f.off = node.storageSize()
	}
	return f, nil
}

func (fsys *BlockMemFS) Mkdir(name string, perm os.FileMode) error {
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	parent, base, err := fsys.lookupParent(name)
	if err != nil {
		return &fs.PathError{Op: "mkdir", Path: name, Err: err}
	}
	if _, ok := parent.children[base]; ok {
		return &fs.PathError{Op: "mkdir", Path: name, Err: fs.ErrExist}
	}
	parent.children[base] = &blockMemNode{parent: parent, name: base, dir: true, mode: os.ModeDir | (perm & 0o777), modTime: time.Now(), children: map[string]*blockMemNode{}}
	return nil
}

func (fsys *BlockMemFS) Remove(name string) error {
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	parent, base, err := fsys.lookupParent(name)
	if err != nil {
		return &fs.PathError{Op: "remove", Path: name, Err: err}
	}
	n, ok := parent.children[base]
	if !ok {
		return &fs.PathError{Op: "remove", Path: name, Err: fs.ErrNotExist}
	}
	if n.dir && len(n.children) > 0 {
		return &fs.PathError{Op: "remove", Path: name, Err: fs.ErrInvalid}
	}
	delete(parent.children, base)
	return nil
}

func (fsys *BlockMemFS) Rename(oldName, newName string) error {
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	op, ob, err := fsys.lookupParent(oldName)
	if err != nil {
		return &fs.PathError{Op: "rename", Path: oldName, Err: err}
	}
	node, ok := op.children[ob]
	if !ok {
		return &fs.PathError{Op: "rename", Path: oldName, Err: fs.ErrNotExist}
	}
	np, nb, err := fsys.lookupParent(newName)
	if err != nil {
		return &fs.PathError{Op: "rename", Path: newName, Err: err}
	}
	// A directory cannot be moved into itself or a descendant.
	for p := np; p != nil; p = p.parent {
		if p == node {
			return &fs.PathError{Op: "rename", Path: oldName, Err: syscall.EINVAL}
		}
	}
	delete(op.children, ob)
	node.parent = np
	node.name = nb
	np.children[nb] = node
	return nil
}

func (fsys *BlockMemFS) Stat(name string) (os.FileInfo, error) {
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	n, err := fsys.lookup(name)
	if err != nil {
		return nil, &fs.PathError{Op: "stat", Path: name, Err: err}
	}
	return n.info(), nil
}

func (fsys *BlockMemFS) Lstat(name string) (os.FileInfo, error) { return fsys.Stat(name) }

// memfs has no symlinks/hardlinks.
func (fsys *BlockMemFS) Symlink(_, _ string) error { return fs.ErrPermission }
func (fsys *BlockMemFS) Link(_, _ string) error    { return fs.ErrPermission }
func (fsys *BlockMemFS) Readlink(name string) (string, error) {
	return "", &fs.PathError{Op: "readlink", Path: name, Err: fs.ErrInvalid}
}

// Chtimes implements the optional chtimesFS capability.
func (fsys *BlockMemFS) Chtimes(name string, _ time.Time, mtime time.Time) error {
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	n, err := fsys.lookup(name)
	if err != nil {
		return &fs.PathError{Op: "chtimes", Path: name, Err: err}
	}
	n.modTime = mtime
	return nil
}

// MkdirAll creates name and any missing parents. Exposed so embedders can
// populate the FS (e.g. unpack a stdlib bundle) before handing it to a module.
func (fsys *BlockMemFS) MkdirAll(name string, perm os.FileMode) error {
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	n := fsys.root
	for _, part := range blockMemSplit(name) {
		c, ok := n.children[part]
		if !ok {
			c = &blockMemNode{parent: n, name: part, dir: true, mode: os.ModeDir | (perm & 0o777), modTime: time.Now(), children: map[string]*blockMemNode{}}
			n.children[part] = c
		} else if !c.dir {
			return &fs.PathError{Op: "mkdir", Path: name, Err: fs.ErrExist}
		}
		n = c
	}
	return nil
}

// WriteFile creates (or overwrites) a file with data, making parent dirs as
// needed. Exposed for pre-populating the FS.
func (fsys *BlockMemFS) WriteFile(name string, data []byte, perm os.FileMode) error {
	if parts := blockMemSplit(name); len(parts) > 1 {
		if err := fsys.MkdirAll(strings.Join(parts[:len(parts)-1], "/"), 0o755); err != nil {
			return err
		}
	}
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	parent, base, err := fsys.lookupParent(name)
	if err != nil {
		return &fs.PathError{Op: "writefile", Path: name, Err: err}
	}
	node := &blockMemNode{parent: parent, name: base, mode: perm & 0o777, modTime: time.Now()}
	fsys.enroll(node)
	if node.blocks != nil {
		if _, err := node.blocks.writeAt(data, 0); err != nil {
			return err
		}
	} else {
		node.data = append([]byte(nil), data...)
	}
	parent.children[base] = node
	return nil
}

func (n *blockMemNode) info() os.FileInfo {
	if n.dir {
		return blockMemFileInfo{name: n.name, mode: os.ModeDir | (n.mode & 0o777), modTime: n.modTime}
	}
	return blockMemFileInfo{name: n.name, size: n.storageSize(), mode: n.mode & 0o777, modTime: n.modTime}
}

type blockMemFileInfo struct {
	name    string
	size    int64
	mode    os.FileMode
	modTime time.Time
}

func (fi blockMemFileInfo) Name() string       { return fi.name }
func (fi blockMemFileInfo) Size() int64        { return fi.size }
func (fi blockMemFileInfo) Mode() os.FileMode  { return fi.mode }
func (fi blockMemFileInfo) ModTime() time.Time { return fi.modTime }
func (fi blockMemFileInfo) IsDir() bool        { return fi.mode.IsDir() }
func (fi blockMemFileInfo) Sys() any           { return nil }

type blockMemDirEntry struct{ n *blockMemNode }

func (e blockMemDirEntry) Name() string { return e.n.name }
func (e blockMemDirEntry) IsDir() bool  { return e.n.dir }
func (e blockMemDirEntry) Type() os.FileMode {
	if e.n.dir {
		return os.ModeDir
	}
	return 0
}
func (e blockMemDirEntry) Info() (os.FileInfo, error) { return e.n.info(), nil }

// blockMemFile is an open handle into a BlockMemFS node.
type blockMemFile struct {
	writable bool
	fsys     *BlockMemFS
	node     *blockMemNode
	off      int64
	dirOff   int
}

// Allocate grows under the same node lock as WriteAt and Truncate. It never
// changes the handle position and never shrinks data, including mapped backing.
func (f *blockMemFile) Allocate(end int64) error {
	f.fsys.mu.Lock()
	defer f.fsys.mu.Unlock()
	if !f.writable {
		return syscall.EBADF
	}
	if f.node.dir {
		return syscall.EISDIR
	}
	if end < 0 {
		return syscall.EINVAL
	}
	if end > f.node.storageSize() {
		if f.node.blocks != nil {
			if err := f.node.blocks.resize(end); err != nil {
				return err
			}
		} else {
			f.node.data = resizeMemData(f.node.data, end)
		}
		f.node.modTime = time.Now()
	}
	return nil
}

var nativeFileResizeMu sync.Mutex

func lockNativeFileResize(f File) func() {
	if _, ok := f.(*os.File); ok {
		nativeFileResizeMu.Lock()
		return nativeFileResizeMu.Unlock
	}
	return func() {}
}

func (f *blockMemFile) Name() string { return f.node.name }
func (f *blockMemFile) Close() error { return nil }
func (f *blockMemFile) Sync() error  { return nil }

func (f *blockMemFile) Stat() (os.FileInfo, error) {
	f.fsys.mu.Lock()
	defer f.fsys.mu.Unlock()
	return f.node.info(), nil
}

func (f *blockMemFile) Read(p []byte) (int, error) {
	f.fsys.mu.Lock()
	defer f.fsys.mu.Unlock()
	if f.node.dir {
		return 0, &fs.PathError{Op: "read", Path: f.node.name, Err: fs.ErrInvalid}
	}
	if f.node.blocks != nil {
		n, e := f.node.blocks.readAt(p, f.off)
		f.off += int64(n)
		return n, e
	}
	if f.off >= f.node.storageSize() {
		return 0, io.EOF
	}
	n := copy(p, f.node.data[f.off:])
	f.off += int64(n)
	return n, nil
}

func (f *blockMemFile) ReadAt(p []byte, off int64) (int, error) {
	f.fsys.mu.Lock()
	defer f.fsys.mu.Unlock()
	if f.node.blocks != nil {
		return f.node.blocks.readAt(p, off)
	}
	if off >= f.node.storageSize() {
		return 0, io.EOF
	}
	n := copy(p, f.node.data[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// writeAt grows node.data as needed and writes p at off. Caller holds the lock.
func (f *blockMemFile) writeAt(p []byte, off int64) (int, error) {
	if !f.writable {
		return 0, syscall.EBADF
	}
	if f.node.dir {
		return 0, syscall.EISDIR
	}
	if off < 0 || off > int64(^uint(0)>>1)-int64(len(p)) {
		return 0, syscall.EFBIG
	}
	if len(p) == 0 {
		return 0, nil
	}
	if f.node.blocks != nil {
		n, e := f.node.blocks.writeAt(p, off)
		if e == nil {
			f.node.modTime = time.Now()
		}
		return n, e
	}
	end := off + int64(len(p))
	if end > f.node.storageSize() {
		f.node.data = resizeMemData(f.node.data, end)
	}
	copy(f.node.data[off:], p)
	f.node.modTime = time.Now()
	return len(p), nil
}
func (f *blockMemFile) Write(p []byte) (int, error) {
	f.fsys.mu.Lock()
	defer f.fsys.mu.Unlock()
	n, e := f.writeAt(p, f.off)
	f.off += int64(n)
	return n, e
}
func (f *blockMemFile) WriteAt(p []byte, off int64) (int, error) {
	f.fsys.mu.Lock()
	defer f.fsys.mu.Unlock()
	return f.writeAt(p, off)
}

func (f *blockMemFile) Seek(offset int64, whence int) (int64, error) {
	f.fsys.mu.Lock()
	defer f.fsys.mu.Unlock()
	switch whence {
	case io.SeekStart:
		f.off = offset
	case io.SeekCurrent:
		f.off += offset
	case io.SeekEnd:
		f.off = f.node.storageSize() + offset
	}
	return f.off, nil
}

func (f *blockMemFile) Truncate(size int64) error {
	f.fsys.mu.Lock()
	defer f.fsys.mu.Unlock()
	if !f.writable {
		return syscall.EBADF
	}
	if f.node.dir {
		return syscall.EISDIR
	}
	if size < 0 || size > int64(^uint(0)>>1) {
		return syscall.EINVAL
	}
	if f.node.blocks != nil {
		if e := f.node.blocks.resize(size); e != nil {
			return e
		}
	} else {
		f.node.data = resizeMemData(f.node.data, size)
	}
	f.node.modTime = time.Now()
	return nil
}

func (f *blockMemFile) ReadDir(n int) ([]os.DirEntry, error) {
	f.fsys.mu.Lock()
	defer f.fsys.mu.Unlock()
	if !f.node.dir {
		return nil, &fs.PathError{Op: "readdir", Path: f.node.name, Err: fs.ErrInvalid}
	}
	names := make([]string, 0, len(f.node.children))
	for name := range f.node.children {
		names = append(names, name)
	}
	sort.Strings(names)
	if f.dirOff >= len(names) {
		if n <= 0 {
			return nil, nil
		}
		return nil, io.EOF
	}
	end := len(names)
	if n > 0 && f.dirOff+n < end {
		end = f.dirOff + n
	}
	out := make([]os.DirEntry, 0, end-f.dirOff)
	for _, name := range names[f.dirOff:end] {
		out = append(out, blockMemDirEntry{f.node.children[name]})
	}
	f.dirOff = end
	return out, nil
}

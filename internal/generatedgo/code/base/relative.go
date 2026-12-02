package base

import (
	"io/fs"
	"os"
	"strings"
	"syscall"
	"time"
)

// This is deliberately an operation interface, not a pathname-producing hook.
// Directory retains the same BlockMemFS node as the open file descriptor. The GC
// keeps an unlinked node alive while a descriptor/operation still references it.
type relativeFileSystem interface {
	OpenFile(string, int, os.FileMode) (File, error)
	Lstat(string) (os.FileInfo, error)
	Readlink(string) (string, error)
}
type Directory struct {
	fs   *BlockMemFS
	node *blockMemNode
}

func (fsys *BlockMemFS) PinDirectory(f File) (*Directory, error) {
	mf, ok := f.(*blockMemFile)
	if !ok || mf.fsys != fsys {
		return nil, syscall.EBADF
	}
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	if !mf.node.dir {
		return nil, syscall.ENOTDIR
	}
	return &Directory{fs: fsys, node: mf.node}, nil
}

// Caller holds the single tree mutex. Resolve components from the held node;
// do not clean away missing/non-directory components before looking them up.
func (d *Directory) lookup(name string) (*blockMemNode, error) {
	if name == "" {
		return nil, fs.ErrNotExist
	}
	n := d.node
	if strings.HasPrefix(name, "/") {
		n = d.fs.root
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" {
			continue
		}
		if !n.dir {
			return nil, syscall.ENOTDIR
		}
		switch part {
		case ".":
		case "..":
			if n.parent != nil {
				n = n.parent
			}
		default:
			c, ok := n.children[part]
			if !ok {
				return nil, fs.ErrNotExist
			}
			n = c
		}
	}
	if strings.HasSuffix(name, "/") && !n.dir {
		return nil, syscall.ENOTDIR
	}
	return n, nil
}
func (d *Directory) parent(name string) (*blockMemNode, string, error) {
	// filepath.Clean/path.Clean would incorrectly erase e.g. missing/../file.
	clean := strings.TrimRight(name, "/")
	i := strings.LastIndex(clean, "/")
	parent, leaf := ".", clean
	if i >= 0 {
		parent, leaf = clean[:i], clean[i+1:]
		if parent == "" {
			parent = "/"
		}
	}
	if leaf == "" || leaf == "." || leaf == ".." {
		return nil, "", syscall.EINVAL
	}
	n, err := d.lookup(parent)
	if err != nil {
		return nil, "", err
	}
	if !n.dir {
		return nil, "", syscall.ENOTDIR
	}
	// Reads/stat of an unlinked directory remain valid, but it cannot receive
	// new entries. Never confuse a replacement entry with this directory.
	if n != d.fs.root && (n.parent == nil || n.parent.children[n.name] != n) {
		return nil, "", fs.ErrNotExist
	}
	return n, leaf, nil
}
func (d *Directory) OpenFile(name string, flag int, perm os.FileMode) (File, error) {
	d.fs.mu.Lock()
	defer d.fs.mu.Unlock()
	n, err := d.lookup(name)
	if err != nil {
		if err != fs.ErrNotExist || flag&os.O_CREATE == 0 {
			return nil, &fs.PathError{Op: "openat", Path: name, Err: err}
		}
		p, leaf, err := d.parent(name)
		if err != nil {
			return nil, &fs.PathError{Op: "openat", Path: name, Err: err}
		}
		n = &blockMemNode{parent: p, name: leaf, mode: perm & 0777, modTime: time.Now()}
		p.children[leaf] = n
		d.fs.enroll(n)
	} else if flag&os.O_CREATE != 0 && flag&os.O_EXCL != 0 {
		return nil, fs.ErrExist
	}
	if n.dir && flag&(os.O_WRONLY|os.O_RDWR|os.O_TRUNC) != 0 {
		return nil, syscall.EISDIR
	}
	if flag&os.O_TRUNC != 0 {
		if n.blocks != nil {
			if e := n.blocks.resize(0); e != nil {
				return nil, e
			}
		} else {
			n.data = n.data[:0]
		}
		n.modTime = time.Now()
	}
	f := &blockMemFile{fsys: d.fs, node: n, writable: flag&(os.O_WRONLY|os.O_RDWR) != 0}
	if flag&os.O_APPEND != 0 {
		f.off = n.storageSize()
	}
	return f, nil
}
func (d *Directory) Lstat(name string) (os.FileInfo, error) {
	d.fs.mu.Lock()
	defer d.fs.mu.Unlock()
	n, err := d.lookup(name)
	if err != nil {
		return nil, &fs.PathError{Op: "statat", Path: name, Err: err}
	}
	return n.info(), nil
}
func (d *Directory) Readlink(name string) (string, error) {
	d.fs.mu.Lock()
	defer d.fs.mu.Unlock()
	_, err := d.lookup(name)
	if err != nil {
		return "", &fs.PathError{Op: "readlinkat", Path: name, Err: err}
	}
	// BlockMemFS has no symlink nodes. Match readlink on a regular file/directory.
	return "", &fs.PathError{Op: "readlinkat", Path: name, Err: syscall.EINVAL}
}


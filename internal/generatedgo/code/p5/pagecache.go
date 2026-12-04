package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_pagecache_file_set_null_hooks(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
	v4 = int32(1188)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+28)) = v4
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+24)) = int32(1189)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = v4
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16)) = int32(1190)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = v4
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0)))) = int64(0)
	return
}

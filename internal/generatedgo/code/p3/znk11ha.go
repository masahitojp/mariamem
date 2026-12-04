package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11ha_innobase11table_flagsEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 4)))
		if v5 != 0 {
			v8 = v5
		} else {
			v7 = F__current_thd(m)
			mBase = m.M
			v8 = v7
		}
	} else {
		v7 = F__current_thd(m)
		mBase = m.M
		v8 = v7
	}
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1600, 8)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744974, 0, 1))))
	if v11 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		if v15 == int32(1) {
			v18 = v9 | int64(4096)
		} else {
			v18 = v9
		}
		v19 = v18
	} else {
		v19 = v9
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10356, 4)))
	if v22 < int32(2) {
		v25 = int64(4611686018427387904)
	} else {
		v25 = int64(34359738368)
	}
	return v19 | v25
}

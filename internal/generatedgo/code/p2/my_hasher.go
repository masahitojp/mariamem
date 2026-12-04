package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_hasher_xxh3_finalize(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v4 != 0 {
		v5 = F_XXH3_64bits_digest(m, v3)
		mBase = m.M
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v5
	} else {
	}
	if v3 != 0 {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3-int32(1))), 0, 1))))
		v10 = v3 - v9
		if v10 == int32(0) {
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v14 == int32(0) {
			} else {
				v18 = F_malloc_usable_size(m, v10)
				mBase = m.M
				v21 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v18))
			}
		}
		F_dlfree(m, v10)
		mBase = m.M
	} else {
	}
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	return v23
}

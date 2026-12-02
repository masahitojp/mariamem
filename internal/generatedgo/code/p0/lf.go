package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_lf_dynarray_iterate(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = F_recursive_iterate(m, v3, int32(0), int32(1174), l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		if v6 != 0 {
			return
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v11 = F_recursive_iterate(m, v8, int32(1), int32(1174), l1)
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return
			} else {
				if v11 != 0 {
					return
				} else {
					v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v16 = F_recursive_iterate(m, v13, int32(2), int32(1174), l1)
					mBase = m.M
					v17 = m.ExcPending
					if v17 != 0 {
						return
					} else {
						if v16 != 0 {
							return
						} else {
							v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v21 = F_recursive_iterate(m, v18, int32(3), int32(1174), l1)
							mBase = m.M
							v22 = m.ExcPending
							if v22 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			}
		}
	}
}

package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_hasher_base31(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v9, v9__h uint64
	_, _ = v9, v9__h
	v3 = int32(0)
	base.Simd_p_fx592(m, l0)
	return
}
func F_my_hasher_hash_num(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v8 == int32(0) {
		if l2 != 0 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v15 = l1
			v16 = v13
			v17 = v12
			for {
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
				v23 = v17 + int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v23
				v32 = v21*(v17+v16&int32(63)) + v16<<(uint(int32(8))%32) ^ v16
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v32
				v35 = v15 + int32(1)
				if base.Ui32(v35) < base.Ui32(l1+l2) {
					v15 = v35
					v16 = v32
					v17 = v23
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		return
	} else {
		m.T0[v8].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			return
		} else {
			return
		}
	}
}
func F_my_hasher_mysql5x_hash_num(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v6 int32
	_ = v6
	F_my_hash_sort_simple(m, l0, int32(18519836), l1, l2)
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		return
	}
}

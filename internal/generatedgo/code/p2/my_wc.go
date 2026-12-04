package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wc_mb_cp932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	v2 = l1
	if v2 <= int32(127) {
		if base.Ui32(l3) <= base.Ui32(l2) {
			return int32(-101)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v2)
			return int32(1)
		}
	} else {
		v13 = int32(0)
		if base.Ui32(int32(65535)) < base.Ui32(v2) {
			v41 = v13
			return v41
		} else {
			v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(1))%32))), 13929040, 2))))
			if v18 == int32(0) {
				v41 = v13
				return v41
			} else {
				if base.Ui32(v18) <= base.Ui32(int32(255)) {
					if base.Ui32(l3) <= base.Ui32(l2) {
						return int32(-101)
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v18)
						return int32(1)
					}
				} else {
					v29 = int32(2)
					if base.Ui32(l3) < base.Ui32(l2+v29) {
						return int32(-102)
					} else {
						v35 = int32(8)
						v39 = v18<<(uint(v35)%32) | int32(base.Ui32(v18)>>(uint(v35)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v39)
						v41 = v29
						return v41
					}
				}
			}
		}
	}
}
func F_my_wc_mb_utf8_null_terminated(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	if l1 == int32(0) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(0), l2, l3)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return v10
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13661896, 0, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			return v17
		}
	}
}

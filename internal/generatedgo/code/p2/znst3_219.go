package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l4
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if l2 != 0 {
		if l2 == int32(-1) {
			v19 = int32(18769992)
		} else {
			v19 = l2
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v19
	} else {
	}
	v21 = int32(-1)
	if v14 != 0 {
		v23 = v14
	} else {
		v23 = v21
	}
	if v23 == int32(18769992) {
		v26 = v21
	} else {
		v26 = v23
	}
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v28 = F_vsnprintf(m, l0, l1, l3, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		if v26 != 0 {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
			if v26 != 0 {
				if v26 == int32(-1) {
					v39 = int32(18769992)
				} else {
					v39 = v26
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v39
			} else {
			}
		} else {
		}
		m.G0 = v9 + int32(16)
		return v28
	}
}

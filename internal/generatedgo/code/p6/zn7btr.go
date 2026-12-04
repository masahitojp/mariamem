package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7btr_sea6unlockEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
	if v5 != 0 {
		v8 = int32(18673728)
		v10 = int32(0)
		for {
			for {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v22 = int32(1)
				v26 = v21 & int32(2147483647)
				if v26 != v22 {
					v29 = v21 - v22
				} else {
					v29 = int32(0)
				}
				if v26 != int32(2147483647) {
					v33 = v29
				} else {
					v33 = int32(0)
				}
				v35 = base.AtomicRmwCmpxchg32(m, v8, int32(0), v21, v33)
				if v35 != v21 {
					continue
				} else {
					break
				}
				break
			}
			if v33 != 0 {
			} else {
				v37 = int32(0)
				if base.B2i32(v20 == v37)&base.B2i32(v37 <= v21) != 0 {
				} else {
					F___wasilibc_futex_wake_wasix(m, v8, v26)
					mBase = m.M
				}
			}
			v49 = v10 + int32(1)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4)))
			if base.Ui32(v49) < base.Ui32(v51) {
				v8 = v8 + int32(128)
				v10 = v49
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	return
}

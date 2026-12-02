package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11purge_sys_t10view_guardD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	switch v4 + int32(1) {
	case 0:
		v7 = int32(27584960)
		for {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584960, 4, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584960, 0, 4)))
			v19 = int32(1)
			v23 = v18 & int32(2147483647)
			if v23 != v19 {
				v26 = v18 - v19
			} else {
				v26 = int32(0)
			}
			if v23 != int32(2147483647) {
				v30 = v26
			} else {
				v30 = int32(0)
			}
			v32 = base.AtomicRmwCmpxchg32(m, v7, int32(0), v18, v30)
			if v32 != v18 {
				continue
			} else {
				break
			}
			break
		}
		if v30 != 0 {
		} else {
			v34 = int32(0)
			if base.B2i32(v17 == v34)&base.B2i32(v34 <= v18) != 0 {
			} else {
				F___wasilibc_futex_wake_wasix(m, v7, v23)
				mBase = m.M
			}
		}
	default:
	case 2:
		v43 = int32(27584832)
		for {
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584832, 4, 4)))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584832, 0, 4)))
			v55 = int32(1)
			v59 = v54 & int32(2147483647)
			if v59 != v55 {
				v62 = v54 - v55
			} else {
				v62 = int32(0)
			}
			if v59 != int32(2147483647) {
				v66 = v62
			} else {
				v66 = int32(0)
			}
			v68 = base.AtomicRmwCmpxchg32(m, v43, int32(0), v54, v66)
			if v68 != v54 {
				continue
			} else {
				break
			}
			break
		}
		if v66 != 0 {
		} else {
			v70 = int32(0)
			if base.B2i32(v53 == v70)&base.B2i32(v70 <= v54) != 0 {
			} else {
				F___wasilibc_futex_wake_wasix(m, v43, v59)
				mBase = m.M
			}
		}
	}
	return
}

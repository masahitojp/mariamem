package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8MDL_waitD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = l0 + int32(28)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v14 == int32(0) {
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
		if v17 == int32(0) {
		} else {
			v21 = l0 + int32(40)
			for {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v29 = base.AtomicRmwCmpxchg32(m, v21, int32(0), v25, v25|int32(-2147483648))
				if v25 != v29 {
					continue
				} else {
					break
				}
				break
			}
			v32 = l0 + int32(36)
			for {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				v40 = base.AtomicRmwCmpxchg32(m, v32, int32(0), v36, v36+int32(1))
				if v36 != v40 {
					continue
				} else {
					break
				}
				break
			}
			v42 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v32, v42)
			mBase = m.M
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			if v44&v42 == int32(0) {
			} else {
				v50 = v44
				for {
					F___wait(m, v21, int32(0), v50)
					mBase = m.M
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					if v54&int32(2147483647) != 0 {
						v50 = v54
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	return
}

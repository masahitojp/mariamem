package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Histogram_json_hbD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int64
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int64
	_ = v93
	v5 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	if v5 < int32(0) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v9 == int32(0) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v13 == int32(0) {
			} else {
				v17 = F_malloc_usable_size(m, v9)
				mBase = m.M
				v20 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v17))
			}
		}
		F_dlfree(m, v9)
		mBase = m.M
	} else {
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v22 != 0 {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v22 != v23 {
			v28 = v23 - int32(32)
			for {
				v33 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(11))), 0, 1))))
				if v33 < int32(0) {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(8))), 0, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
					if v39 == int32(0) {
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v43 == int32(0) {
						} else {
							v47 = F_malloc_usable_size(m, v39)
							mBase = m.M
							v50 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v47))
						}
					}
					F_dlfree(m, v39)
					mBase = m.M
				} else {
				}
				if v28 != v22 {
					v28 = v28 - int32(32)
					continue
				} else {
					break
				}
				break
			}
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v57 = v55
		} else {
			v57 = v22
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v22
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		if v57 == int32(0) {
		} else {
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v65 == int32(0) {
			} else {
				v69 = F_malloc_usable_size(m, v57)
				mBase = m.M
				v72 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v69))
			}
		}
		F_dlfree(m, v57)
		mBase = m.M
	} else {
	}
	v78 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
	if v78 < int32(0) {
		v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v82 == int32(0) {
		} else {
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v86 == int32(0) {
			} else {
				v90 = F_malloc_usable_size(m, v82)
				mBase = m.M
				v93 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v90))
			}
		}
		F_dlfree(m, v82)
		mBase = m.M
	} else {
	}
	return
}

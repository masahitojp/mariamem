package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__217moneypunct_bynameIcLb0EEC2B8ne200100ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int64
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int64
	_ = v108
	v4 = m.G0
	v5 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16509856)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(20))), 0, 8))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(28))), 0, 8))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(36))), 0, 8))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(44))), 0, 8))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(52))), 0, 8))) = v5
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 11, 1))))
	if v32 < int32(0) {
		v35 = v31
	} else {
		v35 = l1
	}
	F__ZNSt3__217moneypunct_bynameIcLb0EE4initEPKc(m, l0, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		v38 = int32(m.ExcTag)
		v39 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v4
		v42 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 59, 1))))
		if v42 < int32(0) {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			if v46 == int32(0) {
			} else {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v50 == int32(0) {
				} else {
					v54 = F_malloc_usable_size(m, v46)
					mBase = m.M
					v57 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v54))
				}
			}
			F_dlfree(m, v46)
			mBase = m.M
		} else {
		}
		v59 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
		if v59 < int32(0) {
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			if v63 == int32(0) {
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v67 == int32(0) {
				} else {
					v71 = F_malloc_usable_size(m, v63)
					mBase = m.M
					v74 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v71))
				}
			}
			F_dlfree(m, v63)
			mBase = m.M
		} else {
		}
		v76 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 35, 1))))
		if v76 < int32(0) {
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v80 == int32(0) {
			} else {
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v84 == int32(0) {
				} else {
					v88 = F_malloc_usable_size(m, v80)
					mBase = m.M
					v91 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v88))
				}
			}
			F_dlfree(m, v80)
			mBase = m.M
		} else {
		}
		v93 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
		if v93 < int32(0) {
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v97 == int32(0) {
			} else {
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v101 == int32(0) {
				} else {
					v105 = F_malloc_usable_size(m, v97)
					mBase = m.M
					v108 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v105))
				}
			}
			F_dlfree(m, v97)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v38)
			m.ExcVals[0] = uint64(v39)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		return l0
	}
}

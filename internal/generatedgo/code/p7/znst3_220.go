package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__220__shared_ptr_emplaceI7SessionNS_9allocatorIS1_EEE16__on_zero_sharedEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	v4 = F__ZNSt3__26threadD2Ev(m, l0+int32(328))
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		v7 = l0 + int32(152)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = int32(0)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
		v18 = (v14 - v15) >> (uint(int32(2)) % 32)
		if base.Ui32(int32(3)) <= base.Ui32(v18) {
			v22 = v15
			for {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				F___wrap_free(m, v26)
				mBase = m.M
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				v30 = v28 + int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v30
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
				v34 = int32(2)
				v35 = (v32 - v30) >> (uint(v34) % 32)
				if base.Ui32(v34) < base.Ui32(v35) {
					v22 = v30
					continue
				} else {
					break
				}
				break
			}
			v39 = v30
			v40 = v32
			v41 = v35
		} else {
			v39 = v15
			v40 = v14
			v41 = v18
		}
		switch v41 - int32(1) {
		case 0:
			v47 = int32(2048)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v47
		case 1:
			v47 = int32(4096)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v47
		default:
		}
		if v39 == v40 {
		} else {
			v52 = v39
			for {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
				F___wrap_free(m, v56)
				mBase = m.M
				v59 = v52 + int32(4)
				if v59 != v40 {
					v52 = v59
					continue
				} else {
					break
				}
				break
			}
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
			if v61 == v62 {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v62 + (v61-v62+int32(3))&int32(-4)
			}
		}
		v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		if v76 != 0 {
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			F___wrap_free(m, v76)
			mBase = m.M
		} else {
		}
		v80 = l0 + int32(128)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 20, 4))) = int32(0)
		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
		v91 = (v87 - v88) >> (uint(int32(2)) % 32)
		if base.Ui32(int32(3)) <= base.Ui32(v91) {
			v95 = v88
			for {
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
				F___wrap_free(m, v99)
				mBase = m.M
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
				v103 = v101 + int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4))) = v103
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
				v107 = int32(2)
				v108 = (v105 - v103) >> (uint(v107) % 32)
				if base.Ui32(v107) < base.Ui32(v108) {
					v95 = v103
					continue
				} else {
					break
				}
				break
			}
			v112 = v103
			v113 = v105
			v114 = v108
		} else {
			v112 = v88
			v113 = v87
			v114 = v91
		}
		switch v114 - int32(1) {
		case 0:
			v120 = int32(2048)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4))) = v120
		case 1:
			v120 = int32(4096)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4))) = v120
		default:
		}
		if v112 == v113 {
		} else {
			v125 = v112
			for {
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
				F___wrap_free(m, v129)
				mBase = m.M
				v132 = v125 + int32(4)
				if v132 != v113 {
					v125 = v132
					continue
				} else {
					break
				}
				break
			}
			v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
			v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
			if v134 == v135 {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4))) = v135 + (v134-v135+int32(3))&int32(-4)
			}
		}
		v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
		if v149 != 0 {
			v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
			F___wrap_free(m, v149)
			mBase = m.M
		} else {
		}
		v154 = F__ZNSt3__218condition_variableD2Ev(m, l0+int32(80))
		mBase = m.M
		v155 = m.ExcPending
		if v155 != 0 {
			return
		} else {
			v158 = F__ZNSt3__25mutexD2Ev(m, l0+int32(56))
			mBase = m.M
			v159 = m.ExcPending
			if v159 != 0 {
				return
			} else {
				v162 = F__ZNSt3__25mutexD2Ev(m, l0+int32(32))
				mBase = m.M
				v163 = m.ExcPending
				if v163 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
func F__ZNSt3__220__shared_ptr_emplaceI7SessionNS_9allocatorIS1_EEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8965652)
	if l0 == int32(0) {
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v7 == int32(0) {
		} else {
			v11 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v14 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v11))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}

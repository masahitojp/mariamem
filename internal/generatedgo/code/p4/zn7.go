package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN7BtrBulk5latchEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	v13 = int32(-1)
	v14 = int32(0)
	goto L2
L1:
	;
	F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L17
	} else {
		goto L28
	}
L2:
	;
	v19 = v13 + int32(1)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32((v20-v21)>>(uint(int32(2))%32)) <= base.Ui32(v19) {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v14)), 0, 4)))
	v29 = v27 + int32(8)
	v30 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 688, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4))) = v30
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 2))) = uint16(v30)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v30
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 712, 4))) = v30
	v47 = v27 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 176, 4))) = v47
	v50 = v27 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 168, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 164, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 172, 4))) = v47
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 6, 1))))
	v56 = v54 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 6, 1))) = uint8(v56)
	goto L5
L5:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 32, 4)))
	if v61 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = v60
	goto L8
L7:
	;
	goto L8
L8:
	;
	v63 = m.G1
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(4))), 0, 4)))
	goto L10
L9:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 728, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
	if base.Ui32(v96) <= base.Ui32(v95) {
		goto L23
	} else {
		goto L24
	}
L10:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 728, 4)))
	v69 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v67, int32(164), 4)))))
	if v66 == v69 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 160, 4))) = v71 + int32(1)
	goto L9
L12:
	;
	goto L13
L13:
	;
	v76 = v67 + int32(32)
	v77 = int32(0)
	v80 = base.AtomicRmwCmpxchg32(m, v76, v77, v77, int32(3))
	if v80 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v76)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v85 = base.AtomicRmwOr32(m, v67, int32(156), int32(-2147483648))
	if v85 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	return
L18:
	;
	goto L16
L19:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v76, v85)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v67, int32(164), 4))), uint32(v66))
	goto L9
L22:
	;
	goto L21
L23:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v27+int32(28), v27+int32(40), int32(8))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L17
	} else {
		goto L26
	}
L24:
	;
	v106 = v95
	goto L25
L25:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 4)))
	v110 = v107 + v106<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v94
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4))) = v114 + int32(1)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v19) < base.Ui32(v120) {
		v13 = v19
		v14 = v14 + int32(4)
		goto L2
	} else {
		goto L27
	}
L26:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4)))
	v106 = v105
	goto L25
L27:
	;
	goto L3
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN7Manager5matchERK5Frame(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v29 int64
	_ = v29
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int64
	_ = v126
	var v131 int32
	_ = v131
	var v132 int64
	_ = v132
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int64
	_ = v153
	v8 = m.G0
	v10 = v8 - int32(96)
	m.G0 = v10
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 8)))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	if v12 != v13 {
		v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 8))) = v29 + int64(1)
		v33 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v33
		v35 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v35
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8))) = v33
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = v35
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 8))) = int64(5)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v12
		v44 = int32(110)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 1))) = uint8(v44)
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v46
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v33
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4))) = v35
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 8))) = v33
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 1))) = uint8(v35)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4))) = v10 + int32(76)
		v60 = F__Znwm(m, int32(5))
		mBase = m.M
		v61 = m.ExcPending
		if v61 != 0 {
			v62 = int32(m.ExcTag)
			v63 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v67 = v10 + int32(88)
			v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 1))))
			if v70 != 0 {
			} else {
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
				if v72 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v72
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
					F___wrap_free(m, v77)
					mBase = m.M
				}
			}
			{
				m.ExcTag = uint32(v62)
				m.ExcVals[0] = uint64(v63)
				m.ExcPending = 1
			}
			v131 = int32(m.ExcTag)
			v132 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v10+int32(8))
			mBase = m.M
			v138 = m.ExcPending
			if v138 != 0 {
			} else {
				{
					m.ExcTag = uint32(v131)
					m.ExcVals[0] = uint64(v132)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8649075, 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 1))) = uint8(v95)
			v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8649071, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v98
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v60
			v102 = v60 + int32(5)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = v102
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v102
			F__ZN7Manager4emitE5Frame(m, l1, v10+int32(16))
			mBase = m.M
			v108 = m.ExcPending
			if v108 != 0 {
				v109 = int32(m.ExcTag)
				v110 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
				if v113 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v113
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
					if v113 == int32(0) {
					} else {
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v119 == int32(0) {
						} else {
							v123 = F_malloc_usable_size(m, v113)
							mBase = m.M
							v126 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v123))
						}
					}
					F_dlfree(m, v113)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v109)
					m.ExcVals[0] = uint64(v110)
					m.ExcPending = 1
				}
				v131 = int32(m.ExcTag)
				v132 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v10+int32(8))
				mBase = m.M
				v138 = m.ExcPending
				if v138 != 0 {
				} else {
					{
						m.ExcTag = uint32(v131)
						m.ExcVals[0] = uint64(v132)
						m.ExcPending = 1
					}
				}
				return
			} else {
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
				if v140 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v140
					v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
					if v140 == int32(0) {
					} else {
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v146 == int32(0) {
						} else {
							v150 = F_malloc_usable_size(m, v140)
							mBase = m.M
							v153 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v150))
						}
					}
					F_dlfree(m, v140)
					mBase = m.M
				} else {
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
				m.G0 = v10 + int32(96)
				return
			}
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		if base.Ui32(int32(15)) < base.Ui32(v15) {
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 8))) = v29 + int64(1)
			v33 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v33
			v35 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v35
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8))) = v33
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = v35
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 8))) = int64(5)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v12
			v44 = int32(110)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 1))) = uint8(v44)
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v46
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v33
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4))) = v35
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 8))) = v33
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 1))) = uint8(v35)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4))) = v10 + int32(76)
			v60 = F__Znwm(m, int32(5))
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
				v62 = int32(m.ExcTag)
				v63 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v67 = v10 + int32(88)
				v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 1))))
				if v70 != 0 {
				} else {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
					if v72 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v72
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
						F___wrap_free(m, v77)
						mBase = m.M
					}
				}
				{
					m.ExcTag = uint32(v62)
					m.ExcVals[0] = uint64(v63)
					m.ExcPending = 1
				}
				v131 = int32(m.ExcTag)
				v132 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v10+int32(8))
				mBase = m.M
				v138 = m.ExcPending
				if v138 != 0 {
				} else {
					{
						m.ExcTag = uint32(v131)
						m.ExcVals[0] = uint64(v132)
						m.ExcPending = 1
					}
				}
				return
			} else {
				v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8649075, 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 1))) = uint8(v95)
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8649071, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v98
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v60
				v102 = v60 + int32(5)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = v102
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v102
				F__ZN7Manager4emitE5Frame(m, l1, v10+int32(16))
				mBase = m.M
				v108 = m.ExcPending
				if v108 != 0 {
					v109 = int32(m.ExcTag)
					v110 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
					if v113 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v113
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
						if v113 == int32(0) {
						} else {
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v119 == int32(0) {
							} else {
								v123 = F_malloc_usable_size(m, v113)
								mBase = m.M
								v126 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v123))
							}
						}
						F_dlfree(m, v113)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v109)
						m.ExcVals[0] = uint64(v110)
						m.ExcPending = 1
					}
					v131 = int32(m.ExcTag)
					v132 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v10+int32(8))
					mBase = m.M
					v138 = m.ExcPending
					if v138 != 0 {
					} else {
						{
							m.ExcTag = uint32(v131)
							m.ExcVals[0] = uint64(v132)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
					if v140 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v140
						v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
						if v140 == int32(0) {
						} else {
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v146 == int32(0) {
							} else {
								v150 = F_malloc_usable_size(m, v140)
								mBase = m.M
								v153 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v150))
							}
						}
						F_dlfree(m, v140)
						mBase = m.M
					} else {
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
					m.G0 = v10 + int32(96)
					return
				}
			}
		} else {
			v20 = l1 + v15<<(uint(int32(3))%32)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 216, 4)))
			if v21 == int32(0) {
				v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 8))) = v29 + int64(1)
				v33 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v33
				v35 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v35
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8))) = v33
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = v35
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 8))) = int64(5)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v12
				v44 = int32(110)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 1))) = uint8(v44)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v46
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v33
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4))) = v35
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 8))) = v33
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 1))) = uint8(v35)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4))) = v10 + int32(76)
				v60 = F__Znwm(m, int32(5))
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					v62 = int32(m.ExcTag)
					v63 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v67 = v10 + int32(88)
					v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 1))))
					if v70 != 0 {
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
						if v72 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v72
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
							F___wrap_free(m, v77)
							mBase = m.M
						}
					}
					{
						m.ExcTag = uint32(v62)
						m.ExcVals[0] = uint64(v63)
						m.ExcPending = 1
					}
					v131 = int32(m.ExcTag)
					v132 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v10+int32(8))
					mBase = m.M
					v138 = m.ExcPending
					if v138 != 0 {
					} else {
						{
							m.ExcTag = uint32(v131)
							m.ExcVals[0] = uint64(v132)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8649075, 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 1))) = uint8(v95)
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8649071, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v98
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v60
					v102 = v60 + int32(5)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = v102
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v102
					F__ZN7Manager4emitE5Frame(m, l1, v10+int32(16))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						v109 = int32(m.ExcTag)
						v110 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
						if v113 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v113
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
							if v113 == int32(0) {
							} else {
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v119 == int32(0) {
								} else {
									v123 = F_malloc_usable_size(m, v113)
									mBase = m.M
									v126 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v123))
								}
							}
							F_dlfree(m, v113)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v109)
							m.ExcVals[0] = uint64(v110)
							m.ExcPending = 1
						}
						v131 = int32(m.ExcTag)
						v132 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v10+int32(8))
						mBase = m.M
						v138 = m.ExcPending
						if v138 != 0 {
						} else {
							{
								m.ExcTag = uint32(v131)
								m.ExcVals[0] = uint64(v132)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
						if v140 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v140
							v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
							if v140 == int32(0) {
							} else {
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v146 == int32(0) {
								} else {
									v150 = F_malloc_usable_size(m, v140)
									mBase = m.M
									v153 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v150))
								}
							}
							F_dlfree(m, v140)
							mBase = m.M
						} else {
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
						m.G0 = v10 + int32(96)
						return
					}
				}
			} else {
				v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 8)))
				v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8)))
				if v24 == v25 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v21
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(216))), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v87
					if v87 == int32(0) {
					} else {
						v93 = base.AtomicRmwAdd32(m, v87, int32(4), int32(1))
					}
					m.G0 = v10 + int32(96)
					return
				} else {
					v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 8))) = v29 + int64(1)
					v33 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v33
					v35 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v35
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 8))) = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = v35
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 8))) = int64(5)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v12
					v44 = int32(110)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 1))) = uint8(v44)
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v46
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4))) = v35
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 8))) = v33
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 1))) = uint8(v35)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4))) = v10 + int32(76)
					v60 = F__Znwm(m, int32(5))
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						v62 = int32(m.ExcTag)
						v63 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v67 = v10 + int32(88)
						v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 1))))
						if v70 != 0 {
						} else {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
							if v72 == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v72
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
								F___wrap_free(m, v77)
								mBase = m.M
							}
						}
						{
							m.ExcTag = uint32(v62)
							m.ExcVals[0] = uint64(v63)
							m.ExcPending = 1
						}
						v131 = int32(m.ExcTag)
						v132 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v10+int32(8))
						mBase = m.M
						v138 = m.ExcPending
						if v138 != 0 {
						} else {
							{
								m.ExcTag = uint32(v131)
								m.ExcVals[0] = uint64(v132)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8649075, 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 1))) = uint8(v95)
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8649071, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v98
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v60
						v102 = v60 + int32(5)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = v102
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v102
						F__ZN7Manager4emitE5Frame(m, l1, v10+int32(16))
						mBase = m.M
						v108 = m.ExcPending
						if v108 != 0 {
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
							if v113 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v113
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
								if v113 == int32(0) {
								} else {
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v119 == int32(0) {
									} else {
										v123 = F_malloc_usable_size(m, v113)
										mBase = m.M
										v126 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v123))
									}
								}
								F_dlfree(m, v113)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v109)
								m.ExcVals[0] = uint64(v110)
								m.ExcPending = 1
							}
							v131 = int32(m.ExcTag)
							v132 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v10+int32(8))
							mBase = m.M
							v138 = m.ExcPending
							if v138 != 0 {
							} else {
								{
									m.ExcTag = uint32(v131)
									m.ExcVals[0] = uint64(v132)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
							if v140 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v140
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
								if v140 == int32(0) {
								} else {
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v146 == int32(0) {
									} else {
										v150 = F_malloc_usable_size(m, v140)
										mBase = m.M
										v153 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v150))
									}
								}
								F_dlfree(m, v140)
								mBase = m.M
							} else {
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
							m.G0 = v10 + int32(96)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN7ManagerD2Ev(m *base.Module, l0 int32) {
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int64
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int64
	_ = v122
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v134 int64
	_ = v134
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	v5 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 671, 1))))
	if v5 < int32(0) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 668, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
		if v9 == int32(0) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v13 == int32(0) {
			} else {
				v17 = F_malloc_usable_size(m, v9)
				mBase = m.M
				v20 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v17))
			}
		}
		F_dlfree(m, v9)
		mBase = m.M
	} else {
	}
	v24 = F__ZNSt3__26threadD2Ev(m, l0+int32(656))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return
	} else {
		v28 = F__ZNSt3__26threadD2Ev(m, l0+int32(652))
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return
		} else {
			v32 = F__ZNSt3__26threadD2Ev(m, l0+int32(648))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return
			} else {
				v34 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 1))))
				if v34 < int32(0) {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 4)))
					if v38 == int32(0) {
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v42 == int32(0) {
						} else {
							v46 = F_malloc_usable_size(m, v38)
							mBase = m.M
							v49 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v46))
						}
					}
					F_dlfree(m, v38)
					mBase = m.M
				} else {
				}
				v52 = l0 + int32(504)
				F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE5clearEv(m, v52)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
					if v55 != v56 {
						v59 = v55
						for {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
							if v62 == int32(0) {
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v66 == int32(0) {
								} else {
									v70 = F_malloc_usable_size(m, v62)
									mBase = m.M
									v73 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v70))
								}
							}
							F_dlfree(m, v62)
							mBase = m.M
							v76 = v59 + int32(4)
							if v76 != v56 {
								v59 = v76
								continue
							} else {
								break
							}
							break
						}
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
						v81 = v79
						v82 = v78
					} else {
						v81 = v55
						v82 = v56
					}
					if v81 != v82 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = v82 + (v81-v82+int32(3))&int32(-4)
					} else {
					}
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
					if v92 != 0 {
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
						if v92 == int32(0) {
						} else {
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v97 == int32(0) {
							} else {
								v101 = F_malloc_usable_size(m, v92)
								mBase = m.M
								v104 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v101))
							}
						}
						F_dlfree(m, v92)
						mBase = m.M
					} else {
					}
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = int32(0)
					if v106 != 0 {
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 40, 4)))
						if v109 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 44, 4))) = v109
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 48, 4)))
							if v109 == int32(0) {
							} else {
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v115 == int32(0) {
								} else {
									v119 = F_malloc_usable_size(m, v109)
									mBase = m.M
									v122 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v119))
								}
							}
							F_dlfree(m, v109)
							mBase = m.M
						} else {
						}
						if v106 == int32(0) {
						} else {
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v127 == int32(0) {
							} else {
								v131 = F_malloc_usable_size(m, v106)
								mBase = m.M
								v134 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v131))
							}
						}
						F_dlfree(m, v106)
						mBase = m.M
					} else {
					}
					v138 = l0 + int32(472)
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4)))
					v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4)))
					if v147 == v148 {
						v221 = v148
						v225 = v147
						v227 = l0 + int32(492)
						v229 = v148
					} else {
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4)))
						v155 = int32(73)
						v156 = base.I32_div_u_s(v154, v155)
						v157 = int32(2)
						v159 = v148 + v156<<(uint(v157)%32)
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
						v164 = int32(56)
						v166 = v160 + (v154-v156*v155)*v164
						v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 20, 4)))
						v168 = v167 + v154
						v170 = base.I32_div_u_s(v168, v155)
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v170<<(uint(v157)%32))), 0, 4)))
						v180 = v174 + (v168-v170*v155)*v164
						if v166 != v180 {
							v184 = v166
							v185 = v160
							v188 = v159
							for {
								v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 40, 4)))
								if v191 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 44, 4))) = v191
									v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 48, 4)))
									F___wrap_free(m, v191)
									mBase = m.M
									v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
									v196 = v195
								} else {
									v196 = v185
								}
								v198 = v184 + int32(56)
								if v198-v196 == int32(4088) {
									v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4)))
									v205 = v202
									v206 = v202
									v207 = v188 + int32(4)
								} else {
									v205 = v198
									v206 = v196
									v207 = v188
								}
								if v205 != v180 {
									v184 = v205
									v185 = v206
									v188 = v207
									continue
								} else {
									break
								}
								break
							}
							v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4)))
							v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4)))
							v212 = v210
							v216 = v209
						} else {
							v212 = v148
							v216 = v147
						}
						v221 = v212
						v225 = v216
						v227 = l0 + int32(492)
						v229 = v216
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = int32(0)
					v234 = (v229 - v221) >> (uint(int32(2)) % 32)
					if base.Ui32(int32(3)) <= base.Ui32(v234) {
						v238 = v221
						for {
							v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
							F___wrap_free(m, v246)
							mBase = m.M
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4)))
							v250 = v248 + int32(4)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4))) = v250
							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4)))
							v254 = int32(2)
							v255 = (v252 - v250) >> (uint(v254) % 32)
							if base.Ui32(v254) < base.Ui32(v255) {
								v238 = v250
								continue
							} else {
								break
							}
							break
						}
						v259 = v250
						v260 = v255
						v263 = v252
					} else {
						v259 = v221
						v260 = v234
						v263 = v225
					}
					switch v260 - int32(1) {
					case 0:
						v271 = int32(36)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4))) = v271
					case 1:
						v271 = int32(73)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4))) = v271
					default:
					}
					if v259 == v263 {
					} else {
						v276 = v259
						for {
							v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
							F___wrap_free(m, v284)
							mBase = m.M
							v287 = v276 + int32(4)
							if v287 != v263 {
								v276 = v287
								continue
							} else {
								break
							}
							break
						}
						v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4)))
						v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4)))
						if v289 == v290 {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4))) = v290 + (v289-v290+int32(3))&int32(-4)
						}
					}
					v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
					if v308 != 0 {
						v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4)))
						F___wrap_free(m, v308)
						mBase = m.M
					} else {
					}
					F__ZNSt3__25arrayINS_10shared_ptrI7SessionEELm16EED2Ev(m, l0+int32(216))
					mBase = m.M
					v314 = m.ExcPending
					if v314 != 0 {
						return
					} else {
						v317 = F__ZNSt3__218condition_variableD2Ev(m, l0+int32(168))
						mBase = m.M
						v318 = m.ExcPending
						if v318 != 0 {
							return
						} else {
							v321 = F__ZNSt3__218condition_variableD2Ev(m, l0+int32(120))
							mBase = m.M
							v322 = m.ExcPending
							if v322 != 0 {
								return
							} else {
								v325 = F__ZNSt3__218condition_variableD2Ev(m, l0+int32(72))
								mBase = m.M
								v326 = m.ExcPending
								if v326 != 0 {
									return
								} else {
									v329 = F__ZNSt3__25mutexD2Ev(m, l0+int32(48))
									mBase = m.M
									v330 = m.ExcPending
									if v330 != 0 {
										return
									} else {
										v333 = F__ZNSt3__25mutexD2Ev(m, l0+int32(24))
										mBase = m.M
										v334 = m.ExcPending
										if v334 != 0 {
											return
										} else {
											v335 = F__ZNSt3__25mutexD2Ev(m, l0)
											mBase = m.M
											v336 = m.ExcPending
											if v336 != 0 {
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
			}
		}
	}
}

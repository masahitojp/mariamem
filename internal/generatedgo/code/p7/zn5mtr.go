package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5mtr_t12write_binlogE9page_id_ttPKvm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	v8 = m.G0
	v12 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, l1, int32(0), l4, base.B2i32(base.Ui32(l4) < base.Ui32(int32(491))), l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if base.Ui32(l4) <= base.Ui32(int32(490)) {
			if l4 != 0 {
				base.MemoryCopy(m, v12, l3, l4)
			} else {
			}
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 516, 4))) = v12 + l4 - v17 - int32(8)
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
			v44 = v42 | int32(4)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v44)
			return
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 516, 4))) = v12 - v23 - int32(8)
			F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(160), l3, l4)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
				v44 = v42 | int32(4)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v44)
				return
			}
		}
	}
}
func F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v10 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v15 = v9
	v18 = v10 << (uint(int32(3)) % 32)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(v38) <= base.Ui32(v10) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if l1 == v20 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(4))), 0, 4)))
	if v24 == int32(256) {
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v27 = int32(8)
	v30 = v18 - v27
	if v30 != 0 {
		v15 = v15 + v27
		v18 = v30
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L9
L11:
	;
	goto L6
L12:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l0+int32(20), l0+int32(32), int32(8))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v49 = v9
	v50 = v10
	goto L14
L14:
	;
	v53 = v49 + v50<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = int32(256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = l1
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v57 + int32(1)
	goto L17
L15:
	;
	return
L16:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v49 = v48
	v50 = v47
	goto L14
L17:
	;
	v62 = l1 + int32(96)
	v65 = F___pthread_rwlock_trywrlock(m, v62)
	mBase = m.M
	if v65 != int32(10) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v134 = m.G1
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(4))), 0, 4)))
	goto L45
L20:
	;
	goto L18
L21:
	;
	goto L20
L22:
	;
	v70 = int32(-100)
	goto L23
L23:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v72 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v85 = F___pthread_rwlock_trywrlock(m, v62)
	mBase = m.M
	if v85 != int32(10) {
		goto L21
	} else {
		goto L31
	}
L25:
	;
	goto L24
L26:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v75 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v76 = base.AtomicFence(m)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v77 == int32(0) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v80 != 0 {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v81 = base.AtomicFence(m)
	v83 = v70 + int32(2)
	if v83 != 0 {
		v70 = v83
		goto L23
	} else {
		goto L30
	}
L30:
	;
	goto L25
L31:
	;
	goto L32
L32:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v91 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L21
L34:
	;
	v125 = F___pthread_rwlock_trywrlock(m, v62)
	mBase = m.M
	if v125 == int32(10) {
		goto L32
	} else {
		goto L44
	}
L35:
	;
	goto L36
L36:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v101 = base.AtomicRmwCmpxchg32(m, v62, int32(4), v97, v97+int32(1))
	if v97 != v101 {
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v104 = v91 | int32(-2147483648)
	v106 = base.AtomicRmwCmpxchg32(m, v62, int32(0), v91, v104)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
	v108 = F___timedwait(m, v62, v104)
	mBase = m.M
	goto L39
L38:
	;
	goto L37
L39:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v116 = base.AtomicRmwCmpxchg32(m, v62, int32(4), v112, v112-int32(1))
	if v112 != v116 {
		goto L39
	} else {
		goto L41
	}
L40:
	;
	if v108 == int32(0) {
		goto L34
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	if v108 != int32(27) {
		goto L21
	} else {
		goto L43
	}
L43:
	;
	goto L34
L44:
	;
	goto L33
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v137
	goto L1
}
func F__ZN5mtr_t12x_lock_spaceEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	if l1 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v22 != 0 {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	v20 = v12
	goto L1
L3:
	;
	goto L4
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v13 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	if l1 == v14 {
		v20 = v13
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v16 = F__Z13fil_space_getj(m, l1)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L7
L9:
	;
	return int32(0)
L10:
	;
	v20 = v16
	goto L1
L11:
	;
	return v20
L12:
	;
	v26 = v21
	v30 = v22 << (uint(int32(3)) % 32)
	goto L15
L13:
	;
	goto L14
L14:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(v50) <= base.Ui32(v22) {
		goto L22
	} else {
		goto L23
	}
L15:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if v20 == v32 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(4))), 0, 4)))
	if v36 == int32(256) {
		goto L11
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v39 = int32(8)
	v42 = v30 - v39
	if v42 != 0 {
		v26 = v26 + v39
		v30 = v42
		goto L15
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	goto L16
L22:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l0+int32(20), l0+int32(32), int32(8))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L9
	} else {
		goto L25
	}
L23:
	;
	v61 = v21
	v62 = v22
	goto L24
L24:
	;
	v65 = v61 + v62<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = int32(256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v20
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v69 + int32(1)
	goto L26
L25:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v61 = v60
	v62 = v59
	goto L24
L26:
	;
	v74 = v20 + int32(96)
	v77 = F___pthread_rwlock_trywrlock(m, v74)
	mBase = m.M
	if v77 != int32(10) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v146 = m.G1
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(4))), 0, 4)))
	goto L54
L29:
	;
	goto L27
L30:
	;
	goto L29
L31:
	;
	v82 = int32(-100)
	goto L32
L32:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v84 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v97 = F___pthread_rwlock_trywrlock(m, v74)
	mBase = m.M
	if v97 != int32(10) {
		goto L30
	} else {
		goto L40
	}
L34:
	;
	goto L33
L35:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	if v87 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v88 = base.AtomicFence(m)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v89 == int32(0) {
		goto L34
	} else {
		goto L37
	}
L37:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	if v92 != 0 {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	v93 = base.AtomicFence(m)
	v95 = v82 + int32(2)
	if v95 != 0 {
		v82 = v95
		goto L32
	} else {
		goto L39
	}
L39:
	;
	goto L34
L40:
	;
	goto L41
L41:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v103 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L30
L43:
	;
	v137 = F___pthread_rwlock_trywrlock(m, v74)
	mBase = m.M
	if v137 == int32(10) {
		goto L41
	} else {
		goto L53
	}
L44:
	;
	goto L45
L45:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v113 = base.AtomicRmwCmpxchg32(m, v74, int32(4), v109, v109+int32(1))
	if v109 != v113 {
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v116 = v103 | int32(-2147483648)
	v118 = base.AtomicRmwCmpxchg32(m, v74, int32(0), v103, v116)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	v120 = F___timedwait(m, v74, v116)
	mBase = m.M
	goto L48
L47:
	;
	goto L46
L48:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v128 = base.AtomicRmwCmpxchg32(m, v74, int32(4), v124, v124-int32(1))
	if v124 != v128 {
		goto L48
	} else {
		goto L50
	}
L49:
	;
	if v120 == int32(0) {
		goto L43
	} else {
		goto L51
	}
L50:
	;
	goto L49
L51:
	;
	if v120 != int32(27) {
		goto L30
	} else {
		goto L52
	}
L52:
	;
	goto L43
L53:
	;
	goto L42
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 128, 4))) = v149
	goto L11
}
func F__ZN5mtr_t18upgrade_buffer_fixEm14rw_lock_type_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v8 = v5 + l1<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = l2
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	switch l2 - int32(1) {
	case 0:
		goto L4
	case 1:
		goto L2
	default:
		goto L1
	case 3:
		goto L3
	}
L1:
	;
	return
L2:
	;
	v55 = m.G1
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(4))), 0, 4)))
	goto L22
L3:
	;
	v32 = m.G1
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(4))), 0, 4)))
	goto L14
L4:
	;
	v16 = int32(0)
	goto L5
L5:
	;
	v21 = base.AtomicRmwCmpxchg32(m, v10, int32(156), v16, v16+int32(1))
	v22 = base.B2i32(v21 == v16)
	if v22 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v21 == v16 {
		goto L1
	} else {
		goto L11
	}
L7:
	;
	if int32(0) <= v21 {
		v16 = v21
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	goto L9
L11:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v10+int32(32))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return
L13:
	;
	return
L14:
	;
	v37 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v10, int32(164), 4)))))
	if v35 == v37 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4))) = v39 + int32(65536)
	return
L16:
	;
	goto L17
L17:
	;
	v44 = v10 + int32(32)
	v45 = int32(0)
	v48 = base.AtomicRmwCmpxchg32(m, v44, v45, v45, int32(3))
	if v48 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v44)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L12
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4))) = int32(65536)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v10, int32(164), 4))), uint32(v35))
	return
L21:
	;
	goto L20
L22:
	;
	v60 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v10, int32(164), 4)))))
	if v58 == v60 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4))) = v62 + int32(1)
	return
L24:
	;
	goto L25
L25:
	;
	v67 = v10 + int32(32)
	v68 = int32(0)
	v71 = base.AtomicRmwCmpxchg32(m, v67, v68, v68, int32(3))
	if v71 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v67)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L12
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v76 = base.AtomicRmwOr32(m, v10, int32(156), int32(-2147483648))
	if v76 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L28
L30:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v67, v76)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L12
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v10, int32(164), 4))), uint32(v58))
	goto L1
L33:
	;
	goto L32
}
func F__ZN5mtr_t19process_freed_pagesEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v111 int64
	_ = v111
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 708, 4)))
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 4)))
	F__ZNSt3__25mutex4lockEv(m, v11+int32(140))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	m.G0 = v8 + int32(16)
	return
L4:
	;
	return
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 4)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 176, 8))) = v17
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v19&int32(32) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v89+int32(140))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L4
	} else {
		goto L33
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 708, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v27 = v24 + int32(4)
	if v25 == v27 {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 4)))
	v72 = v70 + int32(164)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 168, 4)))
	if v73 != 0 {
		goto L30
	} else {
		goto L31
	}
L10:
	;
	v30 = v25
	goto L11
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 4)))
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v35
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v37
	goto L13
L12:
	;
	goto L6
L13:
	;
	F__ZN9range_set9add_rangeE7range_t(m, v34+int32(164), v8)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	if v49 != 0 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	if v65 != v27 {
		v30 = v65
		goto L11
	} else {
		goto L28
	}
L19:
	;
	v53 = v49
	goto L22
L20:
	;
	goto L21
L21:
	;
	v57 = v30
	goto L25
L22:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v55 != 0 {
		v53 = v55
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v65 = v53
	goto L18
L25:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v57 != v62 {
		v57 = v61
		goto L25
	} else {
		goto L27
	}
L26:
	;
	v65 = v61
	goto L18
L27:
	;
	goto L26
L28:
	;
	goto L12
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 164, 4))) = v70 + int32(168)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 168, 8))) = int64(0)
	goto L6
L30:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v72, v74)
	mBase = m.M
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v72, v76)
	mBase = m.M
	F___wrap_free(m, v73)
	mBase = m.M
	goto L32
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 708, 4)))
	if v94 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
	if v95 != 0 {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	goto L36
L36:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 8))) = int64(0)
	goto L3
L37:
	;
	if v94 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v94, v96)
	mBase = m.M
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v94, v98)
	mBase = m.M
	F___wrap_free(m, v95)
	mBase = m.M
	goto L40
L39:
	;
	goto L40
L40:
	;
	goto L37
L41:
	;
	goto L36
L42:
	;
	F_dlfree(m, v94)
	mBase = m.M
	goto L41
L43:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v104 == int32(0) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v108 = F_malloc_usable_size(m, v94)
	mBase = m.M
	v111 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v108))
	goto L42
}
func F__ZN5mtr_t5writeILj1ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v20 int64
	_ = v20
	var v23 int64
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v62 int32
	_ = v62
	var v66 int64
	_ = v66
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v94 int32
	_ = v94
	var v97 int64
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	v4 = l3
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v5&int32(1) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v10 == v4&int32(255) {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v4)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v20) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L4
L6:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v94&int32(1) != 0 {
		goto L1
	} else {
		goto L24
	}
L7:
	;
	v23 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v23))
	goto L6
L8:
	;
	goto L9
L9:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v28 = v26 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v28)
	if v26&int32(3) == int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	goto L6
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v34 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v42 = v39
	v43 = v34 << (uint(int32(3)) % 32)
	goto L13
L13:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v46 != l1 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L10
L15:
	;
	v78 = int32(8)
	v81 = v43 - v78
	if v81 != 0 {
		v42 = v42 + v78
		v43 = v81
		goto L13
	} else {
		goto L23
	}
L16:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(4))), 0, 4)))
	if v50&int32(6) == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if v50&int32(16) != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(4))), 0, 4))) = v50 | int32(16)
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v62&int32(8) != 0 {
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v66 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v66) < base.Ui64(int64(2)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v74 = int32(8)
	goto L22
L21:
	;
	v74 = int32(0)
	goto L22
L22:
	;
	v75 = v67&int32(247) | v74
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v75)
	goto L6
L23:
	;
	goto L14
L24:
	;
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v98 = int32(1)
	v100 = l2 - v15
	v103 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v97, l1, v98, v98, v100&int32(65535))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return
L26:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v105)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 516, 4))) = v103 - v107 - int32(7)
	v113 = v100 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v113)
	goto L1
}
func F__ZN5mtr_t9page_lockEP11buf_block_tm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	switch l2 - int32(1) {
	case 0:
		goto L5
	default:
		goto L3
	case 3:
		goto L4
	case 7:
		v166 = l2
		goto L2
	}
L1:
	;
	return
L2:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(v170) <= base.Ui32(v169) {
		goto L60
	} else {
		goto L61
	}
L3:
	;
	v55 = l1 + int32(32)
	v56 = m.G1
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(4))), 0, 4)))
	goto L24
L4:
	;
	v29 = m.G1
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4)))
	goto L15
L5:
	;
	v11 = int32(0)
	goto L6
L6:
	;
	v17 = base.AtomicRmwCmpxchg32(m, l1, int32(156), v11, v11+int32(1))
	v18 = base.B2i32(v17 == v11)
	if v18 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v24 = int32(1)
	if v17 == v11 {
		v166 = v24
		goto L2
	} else {
		goto L12
	}
L8:
	;
	if int32(0) <= v17 {
		v11 = v17
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	goto L10
L12:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, l1+int32(32))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return
L14:
	;
	v166 = v24
	goto L2
L15:
	;
	v34 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(164), 4)))))
	if v32 == v34 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = v36 + int32(65536)
	v166 = int32(4)
	goto L2
L17:
	;
	goto L18
L18:
	;
	v42 = l1 + int32(32)
	v43 = int32(0)
	v46 = base.AtomicRmwCmpxchg32(m, v42, v43, v43, int32(3))
	if v46 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v42)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L13
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = int32(65536)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(164), 4))), uint32(v32))
	v166 = int32(4)
	goto L2
L22:
	;
	goto L21
L23:
	;
	v166 = int32(2)
	goto L2
L24:
	;
	v61 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(164), 4)))))
	if v59 == v61 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4)))
	if v63&int32(65535) != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v146 = int32(0)
	v149 = base.AtomicRmwCmpxchg32(m, v55, v146, v146, int32(3))
	if v149 != 0 {
		goto L52
	} else {
		goto L53
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = v63 + int32(1)
	goto L23
L29:
	;
	goto L30
L30:
	;
	v71 = base.AtomicRmwAdd32(m, l1, int32(156), int32(-2147483648))
	if v71 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v55, v71)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L13
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 162, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = v74
	v78 = base.AtomicRmwSub32(m, l1, int32(180), int32(1))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v79 == int32(0) {
		goto L1
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v84 = v79 << (uint(int32(3)) % 32)
	v85 = int32(8)
	v86 = v84 - v85
	if v86&v85 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	if v91 != l1 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v104 = v82
	goto L38
L38:
	;
	if v86 == int32(0) {
		goto L1
	} else {
		goto L42
	}
L39:
	;
	v104 = v82 + int32(8)
	goto L38
L40:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	if v93&int32(4) == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v93 ^ int32(6)
	goto L39
L42:
	;
	v110 = v104
	goto L43
L43:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	if v113 != l1 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L1
L45:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(8))), 0, 4)))
	if v129 != l1 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v115 = int32(4)
	v116 = v110 + v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	if v117&v115 == int32(0) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v117 ^ int32(6)
	goto L45
L48:
	;
	v144 = v110 + int32(16)
	if v144 != v84+v82 {
		v110 = v144
		goto L43
	} else {
		goto L51
	}
L49:
	;
	v132 = v110 + int32(12)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	if v133&int32(4) == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v133 ^ int32(6)
	goto L48
L51:
	;
	goto L44
L52:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v55)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L13
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v154 = base.AtomicRmwOr32(m, l1, int32(156), int32(-2147483648))
	if v154 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L54
L56:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v55, v154)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L13
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(164), 4))), uint32(v59))
	goto L23
L59:
	;
	goto L58
L60:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l0+int32(20), l0+int32(32), int32(8))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L13
	} else {
		goto L63
	}
L61:
	;
	v180 = v169
	goto L62
L62:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v184 = v181 + v180<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 4, 4))) = v166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4))) = l1
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v187 + int32(1)
	goto L1
L63:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v180 = v179
	goto L62
}
func F__ZN5mtr_tD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	if v7 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v44 != l0+int32(32) {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	if v8 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = int32(0)
	goto L1
L5:
	;
	v10 = v8
	goto L8
L6:
	;
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = l0 + int32(164)
	v34 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v34
	goto L1
L8:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	goto L10
L9:
	;
	goto L7
L10:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v7, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v14 != 0 {
		v10 = v14
		goto L8
	} else {
		goto L16
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	return
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	goto L9
L17:
	;
	goto L20
L18:
	;
	goto L19
L19:
	;
	return
L20:
	;
	F_my_free(m, v44)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L19
L22:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L14
	} else {
		goto L24
	}
L23:
	;
	goto L21
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}

package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN6LOGGER12set_handlersEyy(m *base.Module, l0 int64, l1 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v94 int64
	_ = v94
	var v95 int64
	_ = v95
	var v103 int64
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v149 int64
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v188 int32
	_ = v188
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	v6 = int32(27466580)
	v9 = F___pthread_rwlock_trywrlock(m, v6)
	mBase = m.M
	if v9 != int32(10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if (l0|l1)&int64(4) == int64(0) {
		v94 = l0
		v95 = l1
		goto L26
	} else {
		goto L27
	}
L2:
	;
	goto L1
L3:
	;
	v14 = int32(-100)
	goto L4
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 0, 4)))
	if v16 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v29 = F___pthread_rwlock_trywrlock(m, v6)
	mBase = m.M
	if v29 != int32(10) {
		goto L2
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 4, 4)))
	if v19 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v20 = base.AtomicFence(m)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 0, 4)))
	if v21 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 4, 4)))
	if v24 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v25 = base.AtomicFence(m)
	v27 = v14 + int32(2)
	if v27 != 0 {
		v14 = v27
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	goto L13
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 0, 4)))
	if v35 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L2
L15:
	;
	v69 = F___pthread_rwlock_trywrlock(m, v6)
	mBase = m.M
	if v69 == int32(10) {
		goto L13
	} else {
		goto L25
	}
L16:
	;
	goto L17
L17:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 4, 4)))
	v45 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v41, v41+int32(1))
	if v41 != v45 {
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v48 = v35 | int32(-2147483648)
	v50 = base.AtomicRmwCmpxchg32(m, v6, int32(0), v35, v48)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 8, 4)))
	v52 = F___timedwait(m, v6, v48)
	mBase = m.M
	goto L20
L19:
	;
	goto L18
L20:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 4, 4)))
	v60 = base.AtomicRmwCmpxchg32(m, v6, int32(4), v56, v56-int32(1))
	if v56 != v60 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if v52 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if v52 != int32(27) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L15
L25:
	;
	goto L14
L26:
	;
	if base.I32_wrap_i64(v94)&int32(1) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L27:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27466676, 0, 1))))
	if v81 != 0 {
		v94 = l0
		v95 = l1
		goto L26
	} else {
		goto L28
	}
L28:
	;
	F__Z15sql_print_errorPKcz(m, int32(8481338), int32(0))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	return
L30:
	;
	v86 = int64(4294967289)
	v88 = int64(2)
	v94 = l0&v86 | v88
	v95 = l1&v86 | v88
	goto L26
L31:
	;
	if base.I32_wrap_i64(v95)&int32(1) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L32:
	;
	v103 = v94 - int64(2)
	if base.Ui64(int64(4)) < base.Ui64(v103) {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	v131 = int32(64)
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(27466580))), 0, 4))) = int32(0)
	goto L31
L35:
	;
	v106 = int32(68)
	v107 = int32(64)
	switch base.I32_wrap_i64(v103) - int32(1) {
	case 0, 2:
		goto L31
	case 1:
		v118 = v106
		v119 = v107
		goto L37
	case 3:
		goto L38
	default:
		v121 = v106
		v122 = v107
		v123 = int32(44)
		goto L36
	}
L36:
	;
	v124 = int32(27466580)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+v124)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v124)), 0, 4))) = v128
	v131 = v121
	goto L34
L37:
	;
	v121 = v118
	v122 = v119
	v123 = int32(40)
	goto L36
L38:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466624, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466644, 0, 4))) = v114
	v118 = int32(72)
	v119 = int32(68)
	goto L37
L39:
	;
	v188 = int32(27466580)
	goto L48
L40:
	;
	v149 = v95 - int64(2)
	if base.Ui64(int64(4)) < base.Ui64(v149) {
		goto L39
	} else {
		goto L43
	}
L41:
	;
	v177 = int32(80)
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(27466580))), 0, 4))) = int32(0)
	goto L39
L43:
	;
	v152 = int32(84)
	v153 = int32(80)
	switch base.I32_wrap_i64(v149) - int32(1) {
	case 0, 2:
		goto L39
	case 1:
		v164 = v152
		v165 = v153
		goto L45
	case 3:
		goto L46
	default:
		v167 = v152
		v168 = v153
		v169 = int32(44)
		goto L44
	}
L44:
	;
	v170 = int32(27466580)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v170)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v170)), 0, 4))) = v174
	v177 = v167
	goto L42
L45:
	;
	v167 = v164
	v168 = v165
	v169 = int32(40)
	goto L44
L46:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466624, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466660, 0, 4))) = v160
	v164 = int32(88)
	v165 = int32(84)
	goto L45
L47:
	;
	return
L48:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 4, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 0, 4)))
	v200 = int32(1)
	v204 = v199 & int32(2147483647)
	if v204 != v200 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v211 != 0 {
		goto L57
	} else {
		goto L58
	}
L50:
	;
	v207 = v199 - v200
	goto L52
L51:
	;
	v207 = int32(0)
	goto L52
L52:
	;
	if v204 != int32(2147483647) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v211 = v207
	goto L55
L54:
	;
	v211 = int32(0)
	goto L55
L55:
	;
	v213 = base.AtomicRmwCmpxchg32(m, v188, int32(0), v199, v211)
	if v213 != v199 {
		goto L48
	} else {
		goto L56
	}
L56:
	;
	goto L49
L57:
	;
	goto L47
L58:
	;
	v215 = int32(0)
	if base.B2i32(v198 == v215)&base.B2i32(v215 <= v199) != 0 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	F___wasilibc_futex_wake_wasix(m, v188, v204)
	mBase = m.M
	goto L57
}
func F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v7 = m.G0
	v9 = v7 - int32(368)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l3
	if base.Ui32(int32(31)) <= base.Ui32(l2) {
		v20 = F_my_gcvt(m, l1, l4, int32(349), v9+int32(16), int32(0))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v28 = v20
			v32 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l0, v9+int32(16), v28, int32(18522012), l3, v9+int32(12))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				m.G0 = v9 + int32(368)
				return v32
			}
		}
	} else {
		v26 = F_my_fcvt(m, l1, l2, v9+int32(16))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = v26
			v32 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l0, v9+int32(16), v28, int32(18522012), l3, v9+int32(12))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				m.G0 = v9 + int32(368)
				return v32
			}
		}
	}
}
func F__ZN6String23append_for_single_quoteEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v82 int32
	_ = v82
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l2 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v82
L2:
	;
	v11 = l1 + l2
	v13 = l1
	goto L5
L3:
	;
	goto L4
L4:
	;
	v82 = int32(0)
	goto L1
L5:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	switch v18 {
	case 0:
		goto L16
	case 1, 2, 3, 4, 5, 6, 7, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto L9
	case 8:
		goto L15
	case 9:
		goto L14
	case 10:
		goto L13
	case 13:
		goto L12
	case 26:
		goto L11
	case 39:
		v50 = v18
		goto L8
	default:
		goto L10
	}
L6:
	;
	goto L4
L7:
	;
	v69 = v65 + int32(1)
	if base.Ui32(v69) < base.Ui32(v11) {
		v13 = v69
		goto L5
	} else {
		goto L33
	}
L8:
	;
	v51 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 13, 1))) = uint8(v51)
	v53 = int32(1)
	v57 = F__ZN6String6appendEPKcm(m, l0, v9+int32(13), v53)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L18
	} else {
		goto L29
	}
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 88, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32, int32) int32)(m, v27, v13, v11)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L18
	} else {
		goto L19
	}
L10:
	;
	if v18 == int32(92) {
		v50 = v18
		goto L8
	} else {
		goto L17
	}
L11:
	;
	v50 = int32(90)
	goto L8
L12:
	;
	v50 = int32(114)
	goto L8
L13:
	;
	v50 = int32(110)
	goto L8
L14:
	;
	v50 = int32(116)
	goto L8
L15:
	;
	v50 = int32(98)
	goto L8
L16:
	;
	v50 = int32(48)
	goto L8
L17:
	;
	goto L9
L18:
	;
	return int32(0)
L19:
	;
	if int32(0) < v30 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v36 = F__ZN6String6appendEPKcm(m, l0, v13, v30)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L18
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v42)
	v44 = int32(1)
	v48 = F__ZN6String6appendEPKcm(m, l0, v9+int32(15), v44)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L18
	} else {
		goto L27
	}
L23:
	;
	if v36 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v82 = int32(1)
	goto L1
L25:
	;
	goto L26
L26:
	;
	v65 = v13 + v30 - int32(1)
	goto L7
L27:
	;
	if v48 != 0 {
		v82 = v44
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v65 = v13
	goto L7
L29:
	;
	if v57 != 0 {
		v82 = v53
		goto L1
	} else {
		goto L30
	}
L30:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v50)
	v63 = F__ZN6String6appendEPKcm(m, l0, v9+int32(14), int32(1))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L18
	} else {
		goto L31
	}
L31:
	;
	if v63 != 0 {
		v82 = v53
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v65 = v13
	goto L7
L33:
	;
	goto L6
}
func F__ZN6String9append_wcEm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	v6 = int32(1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4)))
	v12 = v9 + v11
	v15 = F__ZN13Binary_string11realloc_rawEm(m, l0+int32(4), v12+v6)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			v60 = v6
			return v60
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v21 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v12)), 0, 1))) = uint8(v21)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v26 = v24 + v25
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 104, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32, int32, int32, int32) int32)(m, v23, l1, v26, v26+v27)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				if int32(0) < v31 {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v35 + v31
					return int32(0)
				} else {
					if l1 == int32(63) {
						v60 = v6
						return v60
					} else {
						if v31 != 0 {
							v60 = v6
							return v60
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v46 = v44 + v45
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 104, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 24, 4)))
							v51 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32) int32)(m, v42, int32(63), v46, v46+v47)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v54 = base.B2i32(v51 <= int32(0))
								if v51 <= int32(0) {
									v60 = v54
								} else {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v55 + v51
									v60 = v54
								}
								return v60
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN6String9set_asciiEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4)))
	if v11 == int32(1) {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
		if v14 == int32(1) {
			v17 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v17)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			F_my_free(m, v19)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v10
				m.G0 = v8 + int32(16)
				return
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v10
			m.G0 = v8 + int32(16)
			return
		}
	} else {
		v30 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l0, l1, l2, int32(18522012), v10, v8+int32(12))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			m.G0 = v8 + int32(16)
			return
		}
	}
}
func F__ZN6UniqueC2EPFiPvPKvS2_ES0_jmj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	v7 = int32(0)
	v8, v8__h = 0x0, 0x0
	v10 = m.G0
	v11 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 8))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l4
	base.Simd_p_v128_store(m, l0, int32(576), v8, v8__h)
	base.Simd_p_v128_store(m, l0, int32(592), v8, v8__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 8))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 781, 8))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 1))) = uint8(base.B2i32(l5 != v7))
	if l5 != 0 {
		v38 = l3 + int32(4)
	} else {
		v38 = l3
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4))) = v38
	v46 = int32(0)
	F_init_tree(m, l0+int32(200), int32(base.Ui32(l4)>>(uint(int32(4))%32)), v46, l3, l1, v46, l2, int32(65536))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		v109 = int32(m.ExcTag)
		v110 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		v113 = F__ZN9SORT_INFOD2Ev(m, l0+int32(568))
		mBase = m.M
		v116 = m.ExcPending
		if v116 != 0 {
		} else {
			{
				m.ExcTag = uint32(v109)
				m.ExcVals[0] = uint64(v110)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v51 = int32(0)
		v54 = int32(16)
		v57 = F_init_dynamic_array2(m, v51, l0, int32(48), v51, v54, v54, int32(65536))
		mBase = m.M
		v58 = m.ExcPending
		if v58 != 0 {
			v109 = int32(m.ExcTag)
			v110 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v113 = F__ZN9SORT_INFOD2Ev(m, l0+int32(568))
			mBase = m.M
			v116 = m.ExcPending
			if v116 != 0 {
			} else {
				{
					m.ExcTag = uint32(v109)
					m.ExcVals[0] = uint64(v110)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
			v65 = (v61 + int32(19)) & int32(-8)
			v66 = base.I32_div_u_s(v60, v65)
			if base.Ui32(v60) < base.Ui32(v65) {
				v68 = int32(1)
			} else {
				v68 = v66
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v68
			v72 = int32(27405984)
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
			if v76 == int32(0) {
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
				v101 = v80
			} else {
				v82 = int32(27406024)
				v83 = F___pthread_mutex_lock(m, v82)
				mBase = m.M
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4)))
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v85<<(uint(int32(2))%32))), 0, 4)))
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
				if v85 != v93 {
					v95 = v85 + int32(1)
				} else {
					v95 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4))) = v95
				v97 = F___pthread_mutex_unlock(m, v82)
				mBase = m.M
				v101 = v89
			}
			v105 = F_open_cached_file(m, l0+int32(40), v101, int32(8718604), int32(65536), int32(2097168))
			mBase = m.M
			v106 = m.ExcPending
			if v106 != 0 {
				v109 = int32(m.ExcTag)
				v110 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v113 = F__ZN9SORT_INFOD2Ev(m, l0+int32(568))
				mBase = m.M
				v116 = m.ExcPending
				if v116 != 0 {
				} else {
					{
						m.ExcTag = uint32(v109)
						m.ExcVals[0] = uint64(v110)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				return l0
			}
		}
	}
}

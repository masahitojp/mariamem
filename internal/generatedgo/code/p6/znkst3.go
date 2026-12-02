package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNKSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE13find_first_ofEPKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	v9 = int32(-1)
	if l3 == int32(0) {
		v60 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v60
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v13 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v15 = base.B2i32(v13 < int32(0))
	if v13 < int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v16 = v12
	goto L5
L4:
	;
	v16 = v13
	goto L5
L5:
	;
	if base.Ui32(v16) <= base.Ui32(l2) {
		v60 = v9
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v13 < int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v19 = v18
	goto L9
L8:
	;
	v19 = l0
	goto L9
L9:
	;
	v21 = v16 + v19
	v26 = v19 + l2
	goto L11
L10:
	;
	if v49 == v21 {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v31 = l1
	v36 = l3
	goto L13
L12:
	;
	v49 = v21
	goto L10
L13:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if v30 == v39 {
		v49 = v26
		goto L10
	} else {
		goto L15
	}
L14:
	;
	v46 = v26 + int32(1)
	if v46 != v21 {
		v26 = v46
		goto L11
	} else {
		goto L17
	}
L15:
	;
	v41 = int32(1)
	v44 = v36 - v41
	if v44 != 0 {
		v31 = v31 + v41
		v36 = v44
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	goto L12
L18:
	;
	v54 = int32(-1)
	goto L20
L19:
	;
	v54 = v49 - v19
	goto L20
L20:
	;
	v60 = v54
	goto L1
}
func F__ZNKSt3__212ctype_bynameIwE8do_widenEPKcS3_Pw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l1 != l2 {
		v14 = l1
		v16 = l3
		for {
			v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
			if v21 != 0 {
				if v21 == int32(-1) {
					v29 = int32(18769992)
				} else {
					v29 = v21
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v29
			} else {
			}
			v31 = int32(-1)
			if v24 != 0 {
				v33 = v24
			} else {
				v33 = v31
			}
			if v33 == int32(18769992) {
				v36 = v31
			} else {
				v36 = v33
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v36
			v40 = v20 & int32(255)
			if base.Ui32(int32(128)) <= base.Ui32(v40) {
				v43 = int32(-1)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
				if v49 != 0 {
					v50 = v43
				} else {
					v50 = base.I32_extend8_s(v20) & int32(57343)
				}
				if v20 == int32(-1) {
					v53 = v43
				} else {
					v53 = v50
				}
				v54 = v53
			} else {
				v54 = v40
			}
			if v36 != 0 {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
				if v36 != 0 {
					if v36 == int32(-1) {
						v65 = int32(18769992)
					} else {
						v65 = v36
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v65
				} else {
				}
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v54
			v80 = v14 + int32(1)
			if v80 != l2 {
				v14 = v80
				v16 = v16 + int32(4)
				continue
			} else {
				break
			}
			break
		}
		v83 = v80
	} else {
		v83 = l1
	}
	m.G0 = v10 + int32(16)
	return v83
}
func F__ZNKSt3__214__codecvt_utf8IDiE6do_outER11__mbstate_tPKDiS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v199 int32
	_ = v199
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = v11 + int32(12)
	v16 = v11 + int32(8)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l2
	if v18&int32(2) != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v209
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v211
	m.G0 = v11 + int32(16)
	return v208
L2:
	;
	v208 = v199
	goto L1
L3:
	;
	if l6-l5 < int32(3) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v45 = l2
	goto L5
L5:
	;
	if base.Ui32(v45) < base.Ui32(l3) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v208 = int32(1)
	goto L1
L7:
	;
	goto L8
L8:
	;
	v27 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5 + v27
	v30 = int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v30)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v32 + v27
	v36 = int32(187)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v36)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v38 + v27
	v42 = int32(191)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v42)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v45 = v44
	goto L5
L9:
	;
	v47 = v45
	goto L12
L10:
	;
	goto L11
L11:
	;
	v199 = int32(0)
	goto L2
L12:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if base.Ui32(v17) < base.Ui32(v55) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v208 = int32(2)
	goto L1
L15:
	;
	goto L16
L16:
	;
	if v55&int32(-2048) == int32(55296) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v208 = int32(2)
	goto L1
L18:
	;
	goto L19
L19:
	;
	if base.Ui32(v55) <= base.Ui32(int32(127)) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v179 = v177 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v179
	if base.Ui32(v179) < base.Ui32(l3) {
		v47 = v179
		goto L12
	} else {
		goto L40
	}
L21:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v66 <= int32(0) {
		v199 = int32(1)
		goto L2
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v55) <= base.Ui32(int32(2047)) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v66 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v55)
	goto L20
L25:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v76 < int32(2) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v99 = l6 - v98
	if base.Ui32(v55) <= base.Ui32(int32(65535)) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v208 = int32(1)
	goto L1
L29:
	;
	goto L30
L30:
	;
	v81 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v76 + v81
	v87 = int32(base.Ui32(v55)>>(uint(int32(6))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v87)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v89 + v81
	v96 = v55&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v96)
	goto L20
L31:
	;
	if v99 < int32(3) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	if v99 < int32(4) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v208 = int32(1)
	goto L1
L35:
	;
	goto L36
L36:
	;
	v105 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v98 + v105
	v111 = int32(base.Ui32(v55)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v111)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v113 + v105
	v119 = int32(63)
	v121 = int32(128)
	v122 = int32(base.Ui32(v55)>>(uint(int32(6))%32))&v119 | v121
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v122)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v124 + v105
	v131 = v55&v119 | v121
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v131)
	goto L20
L37:
	;
	v208 = int32(1)
	goto L1
L38:
	;
	goto L39
L39:
	;
	v136 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v98 + v136
	v142 = int32(base.Ui32(v55)>>(uint(int32(18))%32)) | int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v142)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v144 + v136
	v150 = int32(63)
	v152 = int32(128)
	v153 = int32(base.Ui32(v55)>>(uint(int32(12))%32))&v150 | v152
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))) = uint8(v153)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v155 + v136
	v164 = int32(base.Ui32(v55)>>(uint(int32(6))%32))&v150 | v152
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v164)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v166 + v136
	v173 = v55&v150 | v152
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))) = uint8(v173)
	goto L20
L40:
	;
	goto L13
}
func F__ZNKSt3__215__codecvt_utf16IDiLb0EE13do_max_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = int32(4)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v4&v3 != 0 {
		v7 = int32(6)
	} else {
		v7 = v3
	}
	return v7
}
func F__ZNKSt3__215__codecvt_utf16IDsLb0EE6do_outER11__mbstate_tPKDsS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v11&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v61
	return v60
L2:
	;
	if l6-l5 < int32(2) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v22 = l5
	goto L4
L4:
	;
	v23 = int32(0)
	if base.Ui32(l3) <= base.Ui32(l2) {
		v60 = v23
		v61 = l2
		v64 = v22
		goto L1
	} else {
		goto L8
	}
L5:
	;
	v60 = int32(1)
	v61 = l2
	v64 = l5
	goto L1
L6:
	;
	goto L7
L7:
	;
	v18 = int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v18)
	v22 = l5 + int32(2)
	goto L4
L8:
	;
	v28 = l2
	v31 = v22
	v32 = l6 - v22
	goto L9
L9:
	;
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 2))))
	if base.Ui32(v10) < base.Ui32(v35) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v60 = v23
	v61 = v57
	v64 = v55
	goto L1
L11:
	;
	v60 = int32(2)
	v61 = v28
	v64 = v31
	goto L1
L12:
	;
	goto L13
L13:
	;
	if v35&int32(63488) == int32(55296) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v60 = int32(2)
	v61 = v28
	v64 = v31
	goto L1
L15:
	;
	goto L16
L16:
	;
	if v32 < int32(2) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v60 = int32(1)
	v61 = v28
	v64 = v31
	goto L1
L18:
	;
	goto L19
L19:
	;
	v46 = int32(8)
	v50 = v35<<(uint(v46)%32) | int32(base.Ui32(v35)>>(uint(v46)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 2))) = uint16(v50)
	v52 = int32(2)
	v55 = v31 + v52
	v57 = v28 + v52
	if base.Ui32(v57) < base.Ui32(l3) {
		v28 = v57
		v31 = v55
		v32 = v32 - v52
		goto L9
	} else {
		goto L20
	}
L20:
	;
	goto L10
}
func F__ZNKSt3__215__codecvt_utf16IwLb0EE5do_inER11__mbstate_tPKcS5_RS5_PwS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	if l3-l2 < int32(2) {
		v32 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v34 = l3 - int32(1)
	if base.Ui32(v34) <= base.Ui32(v32) {
		v104 = v32
		v107 = l5
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v17&int32(4) == int32(0) {
		v32 = l2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v22 != int32(254) {
		v32 = l2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v27 == int32(255) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v30 = int32(2)
	goto L7
L6:
	;
	v30 = int32(0)
	goto L7
L7:
	;
	v32 = l2 + v30
	goto L1
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v118
	return v124
L9:
	;
	v118 = v104
	v121 = v107
	v124 = base.B2i32(base.Ui32(v104) < base.Ui32(l3))
	goto L8
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v39 = v32
	v42 = l5
	goto L11
L11:
	;
	if base.Ui32(l6) <= base.Ui32(v42) {
		v104 = v39
		v107 = v42
		goto L9
	} else {
		goto L13
	}
L12:
	;
	v104 = v100
	v107 = v99
	goto L9
L13:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v53 = v51 << (uint(int32(8)) % 32)
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	v55 = v53 | v54
	v56 = int32(2)
	v58 = v53 & int32(64512)
	if v58 != int32(55296) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v94
	v99 = v42 + int32(4)
	v100 = v95 + v39
	if base.Ui32(v100) < base.Ui32(v34) {
		v39 = v100
		v42 = v99
		goto L11
	} else {
		goto L25
	}
L15:
	;
	if v58 == int32(56320) {
		v118 = v39
		v121 = v42
		v124 = v56
		goto L8
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if l3-v39 < int32(4) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	if base.Ui32(v55) <= base.Ui32(v36) {
		v94 = v55
		v95 = int32(2)
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v118 = v39
	v121 = v42
	v124 = v56
	goto L8
L20:
	;
	v118 = v39
	v121 = v42
	v124 = int32(1)
	goto L8
L21:
	;
	goto L22
L22:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))))
	if v69&int32(252) != int32(220) {
		v118 = v39
		v121 = v42
		v124 = v56
		goto L8
	} else {
		goto L23
	}
L23:
	;
	v75 = int32(10)
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 3, 1))))
	v92 = v55<<(uint(v75)%32)&int32(983040) | v54<<(uint(v75)%32)&int32(64512) | (v84 | v69<<(uint(int32(8))%32)&int32(768)) + int32(65536)
	if base.Ui32(v36) < base.Ui32(v92) {
		v118 = v39
		v121 = v42
		v124 = v56
		goto L8
	} else {
		goto L24
	}
L24:
	;
	v94 = v92
	v95 = int32(4)
	goto L14
L25:
	;
	goto L12
}
func F__ZNKSt3__215time_get_bynameIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE7__am_pmEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(472)
}
func F__ZNKSt3__218__time_get_storageIwE15__do_date_orderEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v405 int32
	_ = v405
	v2 = int32(0)
	v9 = l0 + int32(508)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v12 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 519, 1))))
	v14 = base.B2i32(v12 < v2)
	if v12 < v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v12 < v2 {
		goto L25
	} else {
		goto L26
	}
L2:
	;
	v15 = v11
	goto L4
L3:
	;
	v15 = v12
	goto L4
L4:
	;
	if v15 == int32(0) {
		v54 = v2
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if v12 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v20 = v10
	goto L8
L7:
	;
	v20 = v9
	goto L8
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v21 == int32(37) {
		v54 = v2
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v24 = int32(1)
	if v15 == v24 {
		v54 = v24
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v27 == int32(37) {
		v54 = v24
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v30 = int32(2)
	if v15 == v30 {
		v54 = v30
		goto L1
	} else {
		goto L12
	}
L12:
	;
	if v12 < int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v35 = v10
	goto L15
L14:
	;
	v35 = v9
	goto L15
L15:
	;
	v39 = v30
	v41 = v35 + int32(8)
	goto L16
L16:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v45 == int32(37) {
		v54 = v39
		goto L1
	} else {
		goto L18
	}
L17:
	;
	v54 = v15
	goto L1
L18:
	;
	v51 = v39 + int32(1)
	if v15 != v51 {
		v39 = v51
		v41 = v41 + int32(4)
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	return v405
L21:
	;
	v405 = int32(0)
	goto L20
L22:
	;
	v304 = v54 + int32(2)
	if base.Ui32(v15) <= base.Ui32(v304) {
		v331 = v304
		goto L100
	} else {
		goto L101
	}
L23:
	;
	v207 = v54 + int32(2)
	if base.Ui32(v15) <= base.Ui32(v207) {
		v234 = v207
		goto L71
	} else {
		goto L72
	}
L24:
	;
	v70 = v54 + int32(2)
	if base.Ui32(v15) <= base.Ui32(v70) {
		v97 = v70
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v62 = v10
	goto L27
L26:
	;
	v62 = v9
	goto L27
L27:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54<<(uint(int32(2))%32)+v62+int32(4))), 0, 4)))
	switch v66 - int32(89) {
	case 0, 32:
		goto L24
	default:
		goto L21
	case 11:
		goto L22
	case 20:
		goto L23
	}
L28:
	;
	if v15 == v97 {
		goto L21
	} else {
		goto L37
	}
L29:
	;
	if v12 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v76 = v10
	goto L32
L31:
	;
	v76 = v9
	goto L32
L32:
	;
	v81 = v54<<(uint(int32(2))%32) + v76 + int32(8)
	v82 = v70
	goto L33
L33:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	if v87 == int32(37) {
		v97 = v82
		goto L28
	} else {
		goto L35
	}
L34:
	;
	goto L21
L35:
	;
	v93 = v82 + int32(1)
	if v15 != v93 {
		v81 = v81 + int32(4)
		v82 = v93
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	if v12 < int32(0) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v161 = v97 + int32(2)
	if base.Ui32(v15) <= base.Ui32(v161) {
		v189 = v161
		goto L57
	} else {
		goto L58
	}
L39:
	;
	v115 = v97 + int32(2)
	if base.Ui32(v15) <= base.Ui32(v115) {
		v143 = v115
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v107 = v10
	goto L42
L41:
	;
	v107 = v9
	goto L42
L42:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97<<(uint(int32(2))%32)+v107+int32(4))), 0, 4)))
	switch v111 - int32(100) {
	case 0:
		goto L38
	default:
		goto L21
	case 9:
		goto L39
	}
L43:
	;
	if v15 == v143 {
		goto L21
	} else {
		goto L52
	}
L44:
	;
	if v12 < int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v121 = v10
	goto L47
L46:
	;
	v121 = v9
	goto L47
L47:
	;
	v126 = v97<<(uint(int32(2))%32) + v121 + int32(8)
	v128 = v115
	goto L48
L48:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	if v132 == int32(37) {
		v143 = v128
		goto L43
	} else {
		goto L50
	}
L49:
	;
	goto L21
L50:
	;
	v138 = v128 + int32(1)
	if v15 != v138 {
		v126 = v126 + int32(4)
		v128 = v138
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	if v12 < int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v153 = v10
	goto L55
L54:
	;
	v153 = v9
	goto L55
L55:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143<<(uint(int32(2))%32)+v153+int32(4))), 0, 4)))
	if v157 != int32(100) {
		goto L21
	} else {
		goto L56
	}
L56:
	;
	v405 = int32(3)
	goto L20
L57:
	;
	if v15 == v189 {
		goto L21
	} else {
		goto L66
	}
L58:
	;
	if v12 < int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v167 = v10
	goto L61
L60:
	;
	v167 = v9
	goto L61
L61:
	;
	v172 = v97<<(uint(int32(2))%32) + v167 + int32(8)
	v174 = v161
	goto L62
L62:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	if v178 == int32(37) {
		v189 = v174
		goto L57
	} else {
		goto L64
	}
L63:
	;
	goto L21
L64:
	;
	v184 = v174 + int32(1)
	if v15 != v184 {
		v172 = v172 + int32(4)
		v174 = v184
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	if v12 < int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v199 = v10
	goto L69
L68:
	;
	v199 = v9
	goto L69
L69:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189<<(uint(int32(2))%32)+v199+int32(4))), 0, 4)))
	if v203 != int32(109) {
		goto L21
	} else {
		goto L70
	}
L70:
	;
	v405 = int32(4)
	goto L20
L71:
	;
	if v15 == v234 {
		goto L21
	} else {
		goto L80
	}
L72:
	;
	if v12 < int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v213 = v10
	goto L75
L74:
	;
	v213 = v9
	goto L75
L75:
	;
	v218 = v54<<(uint(int32(2))%32) + v213 + int32(8)
	v219 = v207
	goto L76
L76:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	if v224 == int32(37) {
		v234 = v219
		goto L71
	} else {
		goto L78
	}
L77:
	;
	goto L21
L78:
	;
	v230 = v219 + int32(1)
	if v15 != v230 {
		v218 = v218 + int32(4)
		v219 = v230
		goto L76
	} else {
		goto L79
	}
L79:
	;
	goto L77
L80:
	;
	if v12 < int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v244 = v10
	goto L83
L82:
	;
	v244 = v9
	goto L83
L83:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234<<(uint(int32(2))%32)+v244+int32(4))), 0, 4)))
	if v248 != int32(100) {
		goto L21
	} else {
		goto L84
	}
L84:
	;
	v252 = v234 + int32(2)
	if base.Ui32(v15) <= base.Ui32(v252) {
		v280 = v252
		goto L85
	} else {
		goto L86
	}
L85:
	;
	if v15 == v280 {
		goto L21
	} else {
		goto L94
	}
L86:
	;
	if v12 < int32(0) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v258 = v10
	goto L89
L88:
	;
	v258 = v9
	goto L89
L89:
	;
	v263 = v234<<(uint(int32(2))%32) + v258 + int32(8)
	v265 = v252
	goto L90
L90:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	if v269 == int32(37) {
		v280 = v265
		goto L85
	} else {
		goto L92
	}
L91:
	;
	goto L21
L92:
	;
	v275 = v265 + int32(1)
	if v15 != v275 {
		v263 = v263 + int32(4)
		v265 = v275
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	v285 = int32(2)
	if v12 < int32(0) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v288 = v10
	goto L97
L96:
	;
	v288 = v9
	goto L97
L97:
	;
	v290 = v280 + int32(1)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+v290<<(uint(int32(2))%32))), 0, 4)))
	if v294 == int32(121) {
		v405 = v285
		goto L20
	} else {
		goto L98
	}
L98:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+v290<<(uint(int32(2))%32))), 0, 4)))
	if v300 != int32(89) {
		goto L21
	} else {
		goto L99
	}
L99:
	;
	v405 = v285
	goto L20
L100:
	;
	if v15 == v331 {
		goto L21
	} else {
		goto L109
	}
L101:
	;
	if v12 < int32(0) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v310 = v10
	goto L104
L103:
	;
	v310 = v9
	goto L104
L104:
	;
	v315 = v54<<(uint(int32(2))%32) + v310 + int32(8)
	v316 = v304
	goto L105
L105:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	if v321 == int32(37) {
		v331 = v316
		goto L100
	} else {
		goto L107
	}
L106:
	;
	goto L21
L107:
	;
	v327 = v316 + int32(1)
	if v15 != v327 {
		v315 = v315 + int32(4)
		v316 = v327
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	if v12 < int32(0) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v341 = v10
	goto L112
L111:
	;
	v341 = v9
	goto L112
L112:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331<<(uint(int32(2))%32)+v341+int32(4))), 0, 4)))
	if v345 != int32(109) {
		goto L21
	} else {
		goto L113
	}
L113:
	;
	v349 = v331 + int32(2)
	if base.Ui32(v15) <= base.Ui32(v349) {
		v377 = v349
		goto L114
	} else {
		goto L115
	}
L114:
	;
	if v15 == v377 {
		goto L21
	} else {
		goto L123
	}
L115:
	;
	if v12 < int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v355 = v10
	goto L118
L117:
	;
	v355 = v9
	goto L118
L118:
	;
	v360 = v331<<(uint(int32(2))%32) + v355 + int32(8)
	v362 = v349
	goto L119
L119:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4)))
	if v366 == int32(37) {
		v377 = v362
		goto L114
	} else {
		goto L121
	}
L120:
	;
	goto L21
L121:
	;
	v372 = v362 + int32(1)
	if v15 != v372 {
		v360 = v360 + int32(4)
		v362 = v372
		goto L119
	} else {
		goto L122
	}
L122:
	;
	goto L120
L123:
	;
	v382 = int32(1)
	if v12 < int32(0) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v389 = v10
	goto L126
L125:
	;
	v389 = v9
	goto L126
L126:
	;
	v390 = (v377+v382)<<(uint(int32(2))%32) + v389
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
	if v391 == int32(121) {
		v405 = v382
		goto L20
	} else {
		goto L127
	}
L127:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
	if v394 == int32(89) {
		v405 = v382
		goto L20
	} else {
		goto L128
	}
L128:
	;
	goto L21
}
func F__ZNKSt3__220__codecvt_utf8_utf16IDiE6do_outER11__mbstate_tPKDiS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v281 int32
	_ = v281
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = v11 + int32(12)
	v16 = v11 + int32(8)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l2
	if v18&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v299
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v301
	m.G0 = v11 + int32(16)
	return v298
L2:
	;
	if l6-l5 < int32(3) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v47 = l2
	goto L4
L4:
	;
	if base.Ui32(v47) < base.Ui32(l3) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v298 = int32(1)
	goto L1
L6:
	;
	goto L7
L7:
	;
	v29 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5 + v29
	v32 = int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v32)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v34 + v29
	v38 = int32(187)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v38)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v40 + v29
	v44 = int32(191)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v44)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v47 = v46
	goto L4
L8:
	;
	v298 = v281
	goto L1
L9:
	;
	v49 = v47
	goto L12
L10:
	;
	goto L11
L11:
	;
	v281 = int32(0)
	goto L8
L12:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v61 = v59 & int32(65535)
	if base.Ui32(v17) < base.Ui32(v61) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v298 = int32(2)
	goto L1
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(v61) <= base.Ui32(int32(127)) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v264 = v262 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v264
	if base.Ui32(v264) < base.Ui32(l3) {
		v49 = v264
		goto L12
	} else {
		goto L51
	}
L18:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v67 <= int32(0) {
		v281 = int32(1)
		goto L8
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if base.Ui32(v61) <= base.Ui32(int32(2047)) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v67 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v59)
	goto L17
L22:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v77 < int32(2) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v61) <= base.Ui32(int32(55295)) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v298 = int32(1)
	goto L1
L26:
	;
	goto L27
L27:
	;
	v82 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v77 + v82
	v88 = int32(base.Ui32(v59)>>(uint(int32(6))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v88)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v90 + v82
	v97 = v59&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v97)
	goto L17
L28:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v101 < int32(3) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(v61) <= base.Ui32(int32(56319)) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	v298 = int32(1)
	goto L1
L32:
	;
	goto L33
L33:
	;
	v106 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v101 + v106
	v112 = int32(base.Ui32(v61)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))) = uint8(v112)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v114 + v106
	v120 = int32(63)
	v122 = int32(128)
	v123 = int32(base.Ui32(v59)>>(uint(int32(6))%32))&v120 | v122
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))) = uint8(v123)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v125 + v106
	v132 = v59&v120 | v122
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v132)
	goto L17
L34:
	;
	v136 = int32(1)
	if l3-v49 < int32(5) {
		v281 = v136
		goto L8
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	if base.Ui32(v61) < base.Ui32(int32(57344)) {
		goto L45
	} else {
		goto L46
	}
L37:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v140&int32(64512) != int32(56320) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v298 = int32(2)
	goto L1
L39:
	;
	goto L40
L40:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v146 < int32(4) {
		v281 = v136
		goto L8
	} else {
		goto L41
	}
L41:
	;
	v152 = int32(10)
	v157 = v59 & int32(960)
	if base.Ui32(v17) < base.Ui32(v140&int32(1023)|(v59<<(uint(v152)%32)&int32(64512)|v157<<(uint(v152)%32))+int32(65536)) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v298 = int32(2)
	goto L1
L43:
	;
	goto L44
L44:
	;
	v166 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v49 + v166
	v169 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v146 + v169
	v172 = int32(6)
	v175 = int32(base.Ui32(v157)>>(uint(v172)%32)) + v169
	v176 = int32(2)
	v179 = int32(base.Ui32(v175)>>(uint(v176)%32)) | int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v179)
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v181 + v169
	v187 = int32(48)
	v191 = int32(15)
	v194 = int32(128)
	v195 = v175<<(uint(v166)%32)&v187 | int32(base.Ui32(v59)>>(uint(v176)%32))&v191 | v194
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))) = uint8(v195)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v197 + v169
	v211 = int32(base.Ui32(v140)>>(uint(v172)%32))&v191 | v59<<(uint(v166)%32)&v187 | v194
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))) = uint8(v211)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v213 + v169
	v220 = v140&int32(63) | v194
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))) = uint8(v220)
	goto L17
L45:
	;
	v298 = int32(2)
	goto L1
L46:
	;
	goto L47
L47:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v225 < int32(3) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v298 = int32(1)
	goto L1
L49:
	;
	goto L50
L50:
	;
	v230 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v225 + v230
	v236 = int32(base.Ui32(v61)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))) = uint8(v236)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v238 + v230
	v244 = int32(63)
	v246 = int32(128)
	v247 = int32(base.Ui32(v59)>>(uint(int32(6))%32))&v244 | v246
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))) = uint8(v247)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v249 + v230
	v256 = v59&v244 | v246
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v256)
	goto L17
L51:
	;
	goto L13
}
func F__ZNKSt3__220__codecvt_utf8_utf16IwE6do_outER11__mbstate_tPKwS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v281 int32
	_ = v281
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = v11 + int32(12)
	v16 = v11 + int32(8)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l2
	if v18&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v299
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v301
	m.G0 = v11 + int32(16)
	return v298
L2:
	;
	if l6-l5 < int32(3) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v47 = l2
	goto L4
L4:
	;
	if base.Ui32(v47) < base.Ui32(l3) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v298 = int32(1)
	goto L1
L6:
	;
	goto L7
L7:
	;
	v29 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l5 + v29
	v32 = int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v32)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v34 + v29
	v38 = int32(187)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v38)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v40 + v29
	v44 = int32(191)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v44)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v47 = v46
	goto L4
L8:
	;
	v298 = v281
	goto L1
L9:
	;
	v49 = v47
	goto L12
L10:
	;
	goto L11
L11:
	;
	v281 = int32(0)
	goto L8
L12:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v61 = v59 & int32(65535)
	if base.Ui32(v17) < base.Ui32(v61) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v298 = int32(2)
	goto L1
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(v61) <= base.Ui32(int32(127)) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v264 = v262 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v264
	if base.Ui32(v264) < base.Ui32(l3) {
		v49 = v264
		goto L12
	} else {
		goto L51
	}
L18:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v67 <= int32(0) {
		v281 = int32(1)
		goto L8
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if base.Ui32(v61) <= base.Ui32(int32(2047)) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v67 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v59)
	goto L17
L22:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v77 < int32(2) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v61) <= base.Ui32(int32(55295)) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v298 = int32(1)
	goto L1
L26:
	;
	goto L27
L27:
	;
	v82 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v77 + v82
	v88 = int32(base.Ui32(v59)>>(uint(int32(6))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v88)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v90 + v82
	v97 = v59&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v97)
	goto L17
L28:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v101 < int32(3) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(v61) <= base.Ui32(int32(56319)) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	v298 = int32(1)
	goto L1
L32:
	;
	goto L33
L33:
	;
	v106 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v101 + v106
	v112 = int32(base.Ui32(v61)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))) = uint8(v112)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v114 + v106
	v120 = int32(63)
	v122 = int32(128)
	v123 = int32(base.Ui32(v59)>>(uint(int32(6))%32))&v120 | v122
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))) = uint8(v123)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v125 + v106
	v132 = v59&v120 | v122
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v132)
	goto L17
L34:
	;
	v136 = int32(1)
	if l3-v49 < int32(5) {
		v281 = v136
		goto L8
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	if base.Ui32(v61) < base.Ui32(int32(57344)) {
		goto L45
	} else {
		goto L46
	}
L37:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v140&int32(64512) != int32(56320) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v298 = int32(2)
	goto L1
L39:
	;
	goto L40
L40:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v146 < int32(4) {
		v281 = v136
		goto L8
	} else {
		goto L41
	}
L41:
	;
	v152 = int32(10)
	v157 = v59 & int32(960)
	if base.Ui32(v17) < base.Ui32(v140&int32(1023)|(v59<<(uint(v152)%32)&int32(64512)|v157<<(uint(v152)%32))+int32(65536)) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v298 = int32(2)
	goto L1
L43:
	;
	goto L44
L44:
	;
	v166 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v49 + v166
	v169 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v146 + v169
	v172 = int32(6)
	v175 = int32(base.Ui32(v157)>>(uint(v172)%32)) + v169
	v176 = int32(2)
	v179 = int32(base.Ui32(v175)>>(uint(v176)%32)) | int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v179)
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v181 + v169
	v187 = int32(48)
	v191 = int32(15)
	v194 = int32(128)
	v195 = v175<<(uint(v166)%32)&v187 | int32(base.Ui32(v59)>>(uint(v176)%32))&v191 | v194
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))) = uint8(v195)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v197 + v169
	v211 = int32(base.Ui32(v140)>>(uint(v172)%32))&v191 | v59<<(uint(v166)%32)&v187 | v194
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))) = uint8(v211)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v213 + v169
	v220 = v140&int32(63) | v194
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))) = uint8(v220)
	goto L17
L45:
	;
	v298 = int32(2)
	goto L1
L46:
	;
	goto L47
L47:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if l6-v225 < int32(3) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v298 = int32(1)
	goto L1
L49:
	;
	goto L50
L50:
	;
	v230 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v225 + v230
	v236 = int32(base.Ui32(v61)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))) = uint8(v236)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v238 + v230
	v244 = int32(63)
	v246 = int32(128)
	v247 = int32(base.Ui32(v59)>>(uint(int32(6))%32))&v244 | v246
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))) = uint8(v247)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v249 + v230
	v256 = v59&v244 | v246
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v256)
	goto L17
L51:
	;
	goto L13
}
func F__ZNKSt3__220__codecvt_utf8_utf16IwE9do_lengthER11__mbstate_tPKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v61 int32
	_ = v61
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v97 int32
	_ = v97
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v143 int32
	_ = v143
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if l3-l2 < int32(3) {
		v33 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v179 - l2
L2:
	;
	if base.Ui32(l3) <= base.Ui32(v33) {
		v179 = v33
		goto L10
	} else {
		goto L11
	}
L3:
	;
	if v7&int32(4) == int32(0) {
		v33 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v20 != int32(239) {
		v33 = l2
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v23 != int32(187) {
		v33 = l2
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if v28 == int32(191) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v31 = int32(3)
	goto L9
L8:
	;
	v31 = int32(0)
	goto L9
L9:
	;
	v33 = l2 + v31
	goto L2
L10:
	;
	goto L1
L11:
	;
	if l4 == int32(0) {
		v179 = v33
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v42 = v33
	v44 = int32(0)
	goto L13
L13:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if base.Ui32(v6) < base.Ui32(v47) {
		v179 = v42
		goto L10
	} else {
		goto L15
	}
L14:
	;
	v179 = v169
	goto L10
L15:
	;
	if int32(0) <= base.I32_extend8_s(v47) {
		v166 = v44
		v169 = v42 + int32(1)
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32(l3) <= base.Ui32(v169) {
		v179 = v169
		goto L10
	} else {
		goto L51
	}
L17:
	;
	if base.Ui32(v47) < base.Ui32(int32(194)) {
		v179 = v42
		goto L10
	} else {
		goto L18
	}
L18:
	;
	if base.Ui32(v47) <= base.Ui32(int32(223)) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if l3-v42 < int32(2) {
		v179 = v42
		goto L10
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if base.Ui32(v47) <= base.Ui32(int32(239)) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	if v61&int32(192) != int32(128) {
		v179 = v42
		goto L10
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32(v6) < base.Ui32(v61&int32(63)|v47<<(uint(int32(6))%32)&int32(1984)) {
		v179 = v42
		goto L10
	} else {
		goto L24
	}
L24:
	;
	v166 = v44
	v169 = v42 + int32(2)
	goto L16
L25:
	;
	if l3-v42 < int32(3) {
		v179 = v42
		goto L10
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(int32(244)) < base.Ui32(v47) {
		v179 = v42
		goto L10
	} else {
		goto L38
	}
L28:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))))
	v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	switch v47 - int32(224) {
	case 0:
		goto L32
	default:
		goto L30
	case 13:
		goto L31
	}
L29:
	;
	if v81&int32(192) != int32(128) {
		v179 = v42
		goto L10
	} else {
		goto L36
	}
L30:
	;
	if int32(-65) < v82 {
		v179 = v42
		goto L10
	} else {
		goto L35
	}
L31:
	;
	if v82 < int32(-96) {
		goto L29
	} else {
		goto L34
	}
L32:
	;
	if v82&int32(-32) == int32(-96) {
		goto L29
	} else {
		goto L33
	}
L33:
	;
	v179 = v42
	goto L10
L34:
	;
	v179 = v42
	goto L10
L35:
	;
	goto L29
L36:
	;
	v97 = int32(63)
	if base.Ui32(v6) < base.Ui32(v81&v97|(v47<<(uint(int32(12))%32)&int32(61440)|v82&v97<<(uint(int32(6))%32))) {
		v179 = v42
		goto L10
	} else {
		goto L37
	}
L37:
	;
	v166 = v44
	v169 = v42 + int32(3)
	goto L16
L38:
	;
	if l3-v42 < int32(4) {
		v179 = v42
		goto L10
	} else {
		goto L39
	}
L39:
	;
	if base.Ui32(l4-v44) < base.Ui32(int32(2)) {
		v179 = v42
		goto L10
	} else {
		goto L40
	}
L40:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 3, 1))))
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))))
	v122 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	switch v47 - int32(240) {
	case 0:
		goto L44
	default:
		goto L42
	case 4:
		goto L43
	}
L41:
	;
	if v121&int32(192) != int32(128) {
		v179 = v42
		goto L10
	} else {
		goto L48
	}
L42:
	;
	if int32(-65) < v122 {
		v179 = v42
		goto L10
	} else {
		goto L47
	}
L43:
	;
	if v122 < int32(-112) {
		goto L41
	} else {
		goto L46
	}
L44:
	;
	if base.Ui32((v122+int32(112))&int32(255)) < base.Ui32(int32(48)) {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v179 = v42
	goto L10
L46:
	;
	v179 = v42
	goto L10
L47:
	;
	goto L41
L48:
	;
	if v120&int32(192) != int32(128) {
		v179 = v42
		goto L10
	} else {
		goto L49
	}
L49:
	;
	v143 = int32(63)
	if base.Ui32(v6) < base.Ui32(v120&v143|(v121<<(uint(int32(6))%32)&int32(4032)|(v47<<(uint(int32(18))%32)&int32(1835008)|v122&v143<<(uint(int32(12))%32)))) {
		v179 = v42
		goto L10
	} else {
		goto L50
	}
L50:
	;
	v166 = v44 + int32(1)
	v169 = v42 + int32(4)
	goto L16
L51:
	;
	v172 = v166 + int32(1)
	if base.Ui32(v172) < base.Ui32(l4) {
		v42 = v169
		v44 = v172
		goto L13
	} else {
		goto L52
	}
L52:
	;
	goto L14
}
func F__ZNKSt3__220__time_get_c_storageIcE7__am_pmEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	v4 = base.AtomicLoad32_8u(m, int32(27462644), int32(0))
	if v4&int32(1) != 0 {
		v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462640, 0, 4)))
		return v74
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27462644))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462640, 0, 4)))
				return v74
			} else {
				v16 = base.AtomicLoad32_8u(m, int32(27463752), int32(0))
				if v16&int32(1) != 0 {
					v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27463739, 0, 1))))
					if v31 < int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463732, 0, 4))) = int32(2)
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463728, 0, 4)))
						v43 = v38
					} else {
						v40 = int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27463739, 0, 1))) = uint8(v40)
						v43 = int32(27463728)
					}
					v44 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))) = uint8(v44)
					v46 = int32(19777)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 2))) = uint16(v46)
					v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27463751, 0, 1))))
					if v49 < v44 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463744, 0, 4))) = int32(2)
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463740, 0, 4)))
						v61 = v56
					} else {
						v58 = int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27463751, 0, 1))) = uint8(v58)
						v61 = int32(27463740)
					}
					v62 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2, 1))) = uint8(v62)
					v64 = int32(19792)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))) = uint16(v64)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462640, 0, 4))) = int32(27463728)
					F___cxa_guard_release(m, int32(27462644))
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						return int32(0)
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462640, 0, 4)))
						return v74
					}
				} else {
					v20 = F___cxa_guard_acquire(m, int32(27463752))
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return int32(0)
					} else {
						if v20 == int32(0) {
							v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27463739, 0, 1))))
							if v31 < int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463732, 0, 4))) = int32(2)
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463728, 0, 4)))
								v43 = v38
							} else {
								v40 = int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27463739, 0, 1))) = uint8(v40)
								v43 = int32(27463728)
							}
							v44 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))) = uint8(v44)
							v46 = int32(19777)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 2))) = uint16(v46)
							v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27463751, 0, 1))))
							if v49 < v44 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463744, 0, 4))) = int32(2)
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463740, 0, 4)))
								v61 = v56
							} else {
								v58 = int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27463751, 0, 1))) = uint8(v58)
								v61 = int32(27463740)
							}
							v62 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2, 1))) = uint8(v62)
							v64 = int32(19792)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))) = uint16(v64)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462640, 0, 4))) = int32(27463728)
							F___cxa_guard_release(m, int32(27462644))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462640, 0, 4)))
								return v74
							}
						} else {
							F___cxa_atexit(m, int32(6974))
							mBase = m.M
							v26 = m.ExcPending
							if v26 != 0 {
								return int32(0)
							} else {
								F___cxa_guard_release(m, int32(27463752))
								mBase = m.M
								v29 = m.ExcPending
								if v29 != 0 {
									return int32(0)
								} else {
									v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27463739, 0, 1))))
									if v31 < int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463732, 0, 4))) = int32(2)
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463728, 0, 4)))
										v43 = v38
									} else {
										v40 = int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27463739, 0, 1))) = uint8(v40)
										v43 = int32(27463728)
									}
									v44 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))) = uint8(v44)
									v46 = int32(19777)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 2))) = uint16(v46)
									v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27463751, 0, 1))))
									if v49 < v44 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463744, 0, 4))) = int32(2)
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27463740, 0, 4)))
										v61 = v56
									} else {
										v58 = int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27463751, 0, 1))) = uint8(v58)
										v61 = int32(27463740)
									}
									v62 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2, 1))) = uint8(v62)
									v64 = int32(19792)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))) = uint16(v64)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462640, 0, 4))) = int32(27463728)
									F___cxa_guard_release(m, int32(27462644))
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										return int32(0)
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462640, 0, 4)))
										return v74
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
func F__ZNKSt3__220__time_get_c_storageIwE3__rEv(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	v2 = m.G0
	v5 = base.AtomicLoad32_8u(m, int32(27462756), int32(0))
	if v5&int32(1) != 0 {
		return int32(27462744)
	} else {
		v9 = F___cxa_guard_acquire(m, int32(27462756))
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				return int32(27462744)
			} else {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw(m, int32(27462744), int32(16501680))
				v18 = m.ExcPending
				if v18 != 0 {
					v19 = int32(m.ExcTag)
					v20 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v2
					F___cxa_guard_abort(m, int32(27462756))
					v25 = m.ExcPending
					if v25 != 0 {
					} else {
						{
							m.ExcTag = uint32(v19)
							m.ExcVals[0] = uint64(v20)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					F___cxa_atexit(m, int32(6983))
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						F___cxa_guard_release(m, int32(27462756))
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							return int32(27462744)
						}
					}
				}
			}
		}
	}
}
func F__ZNKSt3__223__system_error_category4nameEv(m *base.Module, l0 int32) int32 {
	return int32(8572257)
}
func F__ZNKSt3__27codecvtIwc11__mbstate_tE5do_inERS1_PKcS5_RS5_PwS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v95 int64
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v274 int32
	_ = v274
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v330 int32
	_ = v330
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v356 int32
	_ = v356
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v409 int32
	_ = v409
	var v420 int32
	_ = v420
	var v430 int32
	_ = v430
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v520 int32
	_ = v520
	var v531 int32
	_ = v531
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v576 int32
	_ = v576
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v602 int32
	_ = v602
	var v614 int32
	_ = v614
	var v618 int32
	_ = v618
	var v633 int32
	_ = v633
	var v639 int32
	_ = v639
	var v644 int32
	_ = v644
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v670 int32
	_ = v670
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v738 int32
	_ = v738
	var v749 int32
	_ = v749
	var v754 int32
	_ = v754
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v794 int32
	_ = v794
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v820 int32
	_ = v820
	var v832 int32
	_ = v832
	var v836 int32
	_ = v836
	var v851 int32
	_ = v851
	var v855 int32
	_ = v855
	var v858 int32
	_ = v858
	var v863 int32
	_ = v863
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v892 int32
	_ = v892
	var v904 int32
	_ = v904
	var v908 int32
	_ = v908
	var v912 int32
	_ = v912
	var v915 int32
	_ = v915
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v938 int32
	_ = v938
	var v954 int32
	_ = v954
	var v993 int32
	_ = v993
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v25 = base.B2i32(l3 == l2)
	if l3 == l2 {
		v60 = l3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = l5
	if l3 == l2 {
		v954 = l2
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v34 = l2
	goto L3
L3:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v46 == int32(0) {
		v60 = v34
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v60 = l3
	goto L1
L5:
	;
	v50 = v34 + int32(1)
	if v50 != l3 {
		v34 = v50
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	m.G0 = v23 + int32(16)
	return v993
L8:
	;
	v993 = base.B2i32(v954 != l3)
	goto L7
L9:
	;
	if l5 == l6 {
		v954 = l2
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v77 = l2
	v80 = l5
	v83 = v60
	goto L11
L11:
	;
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v95
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v97 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v954 = v932
	goto L8
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v112
	goto L26
L14:
	;
	if v97 == int32(-1) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v107 = int32(-1)
	if v100 != 0 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	v105 = int32(18769992)
	goto L19
L18:
	;
	v105 = v97
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v105
	goto L16
L20:
	;
	v109 = v100
	goto L22
L21:
	;
	v109 = v107
	goto L22
L22:
	;
	if v109 == int32(18769992) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v112 = v107
	goto L25
L24:
	;
	v112 = v109
	goto L25
L25:
	;
	goto L13
L26:
	;
	v114 = v83 - v77
	v115 = int32(0)
	v116 = m.G0
	v118 = v116 - int32(1040)
	m.G0 = v118
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4))) = v120
	if v80 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	if v112 != 0 {
		goto L119
	} else {
		goto L120
	}
L29:
	;
	v126 = (l6 - v80) >> (uint(int32(2)) % 32)
	goto L31
L30:
	;
	v126 = int32(256)
	goto L31
L31:
	;
	if v80 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v129 = v80
	goto L34
L33:
	;
	v129 = v118 + int32(16)
	goto L34
L34:
	;
	if v120 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	if v80 != 0 {
		goto L116
	} else {
		goto L117
	}
L36:
	;
	if v216 == int32(0) {
		v420 = v217
		goto L35
	} else {
		goto L64
	}
L37:
	;
	if v197 == int32(0) {
		v420 = v195
		goto L35
	} else {
		goto L63
	}
L38:
	;
	v194 = v126
	v195 = v115
	v197 = v120
	v199 = v114
	v200 = v129
	goto L37
L39:
	;
	goto L40
L40:
	;
	if v126 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v194 = v126
	v195 = v115
	v197 = v120
	v199 = v114
	v200 = v129
	goto L37
L42:
	;
	goto L43
L43:
	;
	v143 = v126
	v144 = v115
	v148 = v114
	v149 = v129
	v151 = v120
	goto L44
L44:
	;
	v155 = int32(base.Ui32(v148) >> (uint(int32(2)) % 32))
	if base.Ui32(int32(131)) < base.Ui32(v148) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v194 = v174
	v195 = v182
	v197 = v164
	v199 = v181
	v200 = v177
	goto L37
L46:
	;
	if base.Ui32(v155) < base.Ui32(v143) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	if base.Ui32(v143) <= base.Ui32(v155) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v216 = v143
	v217 = v144
	v219 = v151
	v221 = v148
	v222 = v149
	goto L36
L49:
	;
	v162 = v155
	goto L51
L50:
	;
	v162 = v143
	goto L51
L51:
	;
	v163 = F_mbsrtowcs(m, v149, v118+int32(12), v162, l1)
	mBase = m.M
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
	if v163 == int32(-1) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v194 = int32(0)
	v195 = int32(-1)
	v197 = v164
	v199 = v148
	v200 = v149
	goto L37
L53:
	;
	goto L54
L54:
	;
	if v149 != v118+int32(16) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v173 = v163
	goto L57
L56:
	;
	v173 = int32(0)
	goto L57
L57:
	;
	v174 = v143 - v173
	v177 = v149 + v173<<(uint(int32(2))%32)
	if v164 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v181 = v148 + v151 - v164
	goto L60
L59:
	;
	v181 = int32(0)
	goto L60
L60:
	;
	v182 = v144 + v163
	if v164 == int32(0) {
		v194 = v174
		v195 = v182
		v197 = v164
		v199 = v181
		v200 = v177
		goto L37
	} else {
		goto L61
	}
L61:
	;
	if v174 != 0 {
		v143 = v174
		v144 = v182
		v148 = v181
		v149 = v177
		v151 = v164
		goto L44
	} else {
		goto L62
	}
L62:
	;
	goto L45
L63:
	;
	v216 = v194
	v217 = v195
	v219 = v197
	v221 = v199
	v222 = v200
	goto L36
L64:
	;
	if v221 == int32(0) {
		v420 = v217
		goto L35
	} else {
		goto L65
	}
L65:
	;
	v242 = v217
	v245 = v219
	v247 = v221
	v248 = v222
	v249 = v216 - int32(1)
	goto L66
L66:
	;
	if l1 != 0 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	v420 = v402
	goto L35
L68:
	;
	v388 = int32(2)
	if base.Ui32(v387+v388) <= base.Ui32(v388) {
		goto L107
	} else {
		goto L108
	}
L69:
	;
	v258 = l1
	goto L71
L70:
	;
	v258 = int32(18966972)
	goto L71
L71:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	if v245 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v372
	v387 = int32(-2)
	goto L68
L73:
	;
	v387 = v368
	goto L68
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = int32(0)
	v356 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4))) = int32(25)
	v368 = int32(-1)
	goto L73
L75:
	;
	if v259 != 0 {
		goto L74
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	if v247 == int32(0) {
		v368 = int32(-2)
		goto L73
	} else {
		goto L79
	}
L78:
	;
	v387 = int32(0)
	goto L68
L79:
	;
	if v259 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))))
	v303 = int32(base.Ui32(v301) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v303-int32(16)|(v298>>(uint(int32(26))%32)+v303)) {
		goto L74
	} else {
		goto L96
	}
L81:
	;
	v297 = v245
	v298 = v259
	v300 = v247
	goto L80
L82:
	;
	goto L83
L83:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
	v267 = base.I32_extend8_s(v266)
	if int32(0) <= v267 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	if v248 != 0 {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v274 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = v266
	goto L89
L88:
	;
	goto L89
L89:
	;
	v387 = base.B2i32(v267 != int32(0))
	goto L68
L90:
	;
	if v248 == int32(0) {
		v368 = int32(1)
		goto L73
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v285 = v266 - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v285) {
		goto L74
	} else {
		goto L94
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = v267 & int32(57343)
	v387 = int32(1)
	goto L68
L94:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285<<(uint(int32(2))%32))), 8960560, 4)))
	v292 = v247 - int32(1)
	if v292 == int32(0) {
		v372 = v290
		goto L72
	} else {
		goto L95
	}
L95:
	;
	v297 = v245 + int32(1)
	v298 = v290
	v300 = v292
	goto L80
L96:
	;
	v312 = int32(1)
	v317 = v300 - v312
	v319 = v298
	v320 = v301
	v321 = v297 + v312
	goto L97
L97:
	;
	v330 = v320&int32(255) - int32(128) | v319<<(uint(int32(6))%32)
	if int32(0) <= v330 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L74
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = int32(0)
	if v248 != 0 {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	goto L101
L101:
	;
	if v317 == int32(0) {
		v372 = v330
		goto L72
	} else {
		goto L105
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = v330
	goto L104
L103:
	;
	goto L104
L104:
	;
	v387 = v247 - v317
	goto L68
L105:
	;
	v339 = int32(1)
	v341 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))))
	if v341 < int32(-64) {
		v317 = v317 - v339
		v319 = v330
		v320 = v341
		v321 = v321 + v339
		goto L97
	} else {
		goto L106
	}
L106:
	;
	goto L98
L107:
	;
	switch v387 + int32(1) {
	case 0:
		v420 = v387
		goto L35
	case 1:
		goto L111
	default:
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
	v399 = v398 + v387
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4))) = v399
	v402 = v242 + int32(1)
	if v249 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v420 = v242
	goto L35
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4))) = int32(0)
	v420 = v242
	goto L35
L112:
	;
	v420 = v402
	goto L35
L113:
	;
	goto L114
L114:
	;
	v409 = v247 - v387
	if v409 != 0 {
		v242 = v402
		v245 = v399
		v247 = v409
		v248 = v248 + int32(4)
		v249 = v249 - int32(1)
		goto L66
	} else {
		goto L115
	}
L115:
	;
	goto L67
L116:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v430
	goto L118
L117:
	;
	goto L118
L118:
	;
	m.G0 = v118 + int32(1040)
	goto L27
L119:
	;
	goto L122
L120:
	;
	goto L121
L121:
	;
	if v420 == int32(-1) {
		goto L138
	} else {
		goto L139
	}
L122:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v112 != 0 {
		goto L126
	} else {
		goto L127
	}
L123:
	;
	goto L121
L125:
	;
	goto L123
L126:
	;
	if v112 == int32(-1) {
		goto L129
	} else {
		goto L130
	}
L127:
	;
	goto L128
L128:
	;
	goto L132
L129:
	;
	v445 = int32(18769992)
	goto L131
L130:
	;
	v445 = v112
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v445
	goto L128
L132:
	;
	goto L134
L134:
	;
	goto L135
L135:
	;
	goto L137
L137:
	;
	goto L125
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v80
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v459 != v77 {
		goto L142
	} else {
		goto L143
	}
L139:
	;
	goto L140
L140:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	v694 = v691 + v420<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v694
	if v694 != l6 {
		goto L228
	} else {
		goto L229
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v463
	v993 = int32(2)
	goto L7
L142:
	;
	v463 = v77
	v466 = v80
	goto L145
L143:
	;
	v670 = v77
	goto L144
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v670
	v954 = v670
	goto L8
L145:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v481 != 0 {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	v670 = v665
	goto L144
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v496
	goto L160
L148:
	;
	if v481 == int32(-1) {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	goto L150
L150:
	;
	v491 = int32(-1)
	if v484 != 0 {
		goto L154
	} else {
		goto L155
	}
L151:
	;
	v489 = int32(18769992)
	goto L153
L152:
	;
	v489 = v481
	goto L153
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v489
	goto L150
L154:
	;
	v493 = v484
	goto L156
L155:
	;
	v493 = v491
	goto L156
L156:
	;
	if v493 == int32(18769992) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v496 = v491
	goto L159
L158:
	;
	v496 = v493
	goto L159
L159:
	;
	goto L147
L160:
	;
	v498 = v83 - v463
	if v23 != 0 {
		goto L164
	} else {
		goto L165
	}
L161:
	;
	if v496 != 0 {
		goto L202
	} else {
		goto L203
	}
L163:
	;
	goto L161
L164:
	;
	v504 = v23
	goto L166
L165:
	;
	v504 = int32(18966972)
	goto L166
L166:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	if v463 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4))) = v618
	v633 = int32(-2)
	goto L163
L168:
	;
	v633 = v614
	goto L163
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4))) = int32(0)
	v602 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 4))) = int32(25)
	v614 = int32(-1)
	goto L168
L170:
	;
	if v505 != 0 {
		goto L169
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	if v498 == int32(0) {
		v614 = int32(-2)
		goto L168
	} else {
		goto L174
	}
L173:
	;
	v633 = int32(0)
	goto L163
L174:
	;
	if v505 != 0 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	v547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 1))))
	v549 = int32(base.Ui32(v547) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v549-int32(16)|(v544>>(uint(int32(26))%32)+v549)) {
		goto L169
	} else {
		goto L191
	}
L176:
	;
	v543 = v463
	v544 = v505
	v546 = v498
	goto L175
L177:
	;
	goto L178
L178:
	;
	v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))))
	v513 = base.I32_extend8_s(v512)
	if int32(0) <= v513 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	if v466 != 0 {
		goto L182
	} else {
		goto L183
	}
L180:
	;
	goto L181
L181:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v520 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4))) = v512
	goto L184
L183:
	;
	goto L184
L184:
	;
	v633 = base.B2i32(v513 != int32(0))
	goto L163
L185:
	;
	if v466 == int32(0) {
		v614 = int32(1)
		goto L168
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	v531 = v512 - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v531) {
		goto L169
	} else {
		goto L189
	}
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4))) = v513 & int32(57343)
	v633 = int32(1)
	goto L163
L189:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531<<(uint(int32(2))%32))), 8960560, 4)))
	v538 = v498 - int32(1)
	if v538 == int32(0) {
		v618 = v536
		goto L167
	} else {
		goto L190
	}
L190:
	;
	v543 = v463 + int32(1)
	v544 = v536
	v546 = v538
	goto L175
L191:
	;
	v558 = int32(1)
	v563 = v546 - v558
	v565 = v544
	v566 = v547
	v567 = v543 + v558
	goto L192
L192:
	;
	v576 = v566&int32(255) - int32(128) | v565<<(uint(int32(6))%32)
	if int32(0) <= v576 {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	goto L169
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4))) = int32(0)
	if v466 != 0 {
		goto L197
	} else {
		goto L198
	}
L195:
	;
	goto L196
L196:
	;
	if v563 == int32(0) {
		v618 = v576
		goto L167
	} else {
		goto L200
	}
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4))) = v576
	goto L199
L198:
	;
	goto L199
L199:
	;
	v633 = v498 - v563
	goto L163
L200:
	;
	v585 = int32(1)
	v587 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 1))))
	if v587 < int32(-64) {
		v563 = v563 - v585
		v565 = v576
		v566 = v587
		v567 = v567 + v585
		goto L192
	} else {
		goto L201
	}
L201:
	;
	goto L193
L202:
	;
	goto L205
L203:
	;
	goto L204
L204:
	;
	switch v633 + int32(2) {
	case 0:
		goto L223
	case 1:
		goto L141
	case 2:
		v660 = int32(1)
		goto L221
	default:
		goto L222
	}
L205:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v496 != 0 {
		goto L209
	} else {
		goto L210
	}
L206:
	;
	goto L204
L208:
	;
	goto L206
L209:
	;
	if v496 == int32(-1) {
		goto L212
	} else {
		goto L213
	}
L210:
	;
	goto L211
L211:
	;
	goto L215
L212:
	;
	v644 = int32(18769992)
	goto L214
L213:
	;
	v644 = v496
	goto L214
L214:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v644
	goto L211
L215:
	;
	goto L217
L217:
	;
	goto L218
L218:
	;
	goto L220
L220:
	;
	goto L208
L221:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	v663 = v661 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v663
	v665 = v463 + v660
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v665 != v666 {
		v463 = v665
		v466 = v663
		goto L145
	} else {
		goto L224
	}
L222:
	;
	v660 = v633
	goto L221
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v463
	v993 = int32(1)
	goto L7
L224:
	;
	goto L146
L225:
	;
	if v932 == l3 {
		v954 = v932
		goto L8
	} else {
		goto L312
	}
L226:
	;
	v932 = v912
	v935 = v915
	v938 = l3
	goto L225
L227:
	;
	if v714 != 0 {
		goto L287
	} else {
		goto L288
	}
L228:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if l3 == v83 {
		v912 = v697
		v915 = v694
		goto L226
	} else {
		goto L231
	}
L229:
	;
	goto L230
L230:
	;
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v954 = v855
	goto L8
L231:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v699 != 0 {
		goto L233
	} else {
		goto L234
	}
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v714
	goto L245
L233:
	;
	if v699 == int32(-1) {
		goto L236
	} else {
		goto L237
	}
L234:
	;
	goto L235
L235:
	;
	v709 = int32(-1)
	if v702 != 0 {
		goto L239
	} else {
		goto L240
	}
L236:
	;
	v707 = int32(18769992)
	goto L238
L237:
	;
	v707 = v699
	goto L238
L238:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v707
	goto L235
L239:
	;
	v711 = v702
	goto L241
L240:
	;
	v711 = v709
	goto L241
L241:
	;
	if v711 == int32(18769992) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v714 = v709
	goto L244
L243:
	;
	v714 = v711
	goto L244
L244:
	;
	goto L232
L245:
	;
	if l1 != 0 {
		goto L249
	} else {
		goto L250
	}
L248:
	;
	goto L227
L249:
	;
	v722 = l1
	goto L251
L250:
	;
	v722 = int32(18966972)
	goto L251
L251:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4)))
	if v697 == int32(0) {
		goto L255
	} else {
		goto L256
	}
L252:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4))) = v836
	v851 = int32(-2)
	goto L248
L253:
	;
	v851 = v832
	goto L248
L254:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4))) = int32(0)
	v820 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 0, 4))) = int32(25)
	v832 = int32(-1)
	goto L253
L255:
	;
	if v723 != 0 {
		goto L254
	} else {
		goto L258
	}
L256:
	;
	goto L257
L257:
	;
	goto L259
L258:
	;
	v851 = int32(0)
	goto L248
L259:
	;
	if v723 != 0 {
		goto L261
	} else {
		goto L262
	}
L260:
	;
	v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 1))))
	v767 = int32(base.Ui32(v765) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v767-int32(16)|(v723>>(uint(int32(26))%32)+v767)) {
		goto L254
	} else {
		goto L276
	}
L261:
	;
	goto L260
L262:
	;
	goto L263
L263:
	;
	v730 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 1))))
	v731 = base.I32_extend8_s(v730)
	if int32(0) <= v731 {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	if v694 != 0 {
		goto L267
	} else {
		goto L268
	}
L265:
	;
	goto L266
L266:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v738 == int32(0) {
		goto L270
	} else {
		goto L271
	}
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 4))) = v730
	goto L269
L268:
	;
	goto L269
L269:
	;
	v851 = base.B2i32(v731 != int32(0))
	goto L248
L270:
	;
	if v694 == int32(0) {
		v832 = int32(1)
		goto L253
	} else {
		goto L273
	}
L271:
	;
	goto L272
L272:
	;
	v749 = v730 - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v749) {
		goto L254
	} else {
		goto L274
	}
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 4))) = v731 & int32(57343)
	v851 = int32(1)
	goto L248
L274:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749<<(uint(int32(2))%32))), 8960560, 4)))
	v836 = v754
	goto L252
L276:
	;
	v781 = int32(0)
	v783 = v723
	v784 = v765
	v785 = v697 + int32(1)
	goto L277
L277:
	;
	v794 = v784&int32(255) - int32(128) | v783<<(uint(int32(6))%32)
	if int32(0) <= v794 {
		goto L279
	} else {
		goto L280
	}
L278:
	;
	goto L254
L279:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4))) = int32(0)
	if v694 != 0 {
		goto L282
	} else {
		goto L283
	}
L280:
	;
	goto L281
L281:
	;
	if v781 == int32(0) {
		v836 = v794
		goto L252
	} else {
		goto L285
	}
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 4))) = v794
	goto L284
L283:
	;
	goto L284
L284:
	;
	v851 = int32(1) - v781
	goto L248
L285:
	;
	v803 = int32(1)
	v805 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 1))))
	if v805 < int32(-64) {
		v781 = v781 - v803
		v783 = v794
		v784 = v805
		v785 = v785 + v803
		goto L277
	} else {
		goto L286
	}
L286:
	;
	goto L278
L287:
	;
	goto L290
L288:
	;
	goto L289
L289:
	;
	if v851 != 0 {
		v993 = int32(2)
		goto L7
	} else {
		goto L306
	}
L290:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v714 != 0 {
		goto L294
	} else {
		goto L295
	}
L291:
	;
	goto L289
L293:
	;
	goto L291
L294:
	;
	if v714 == int32(-1) {
		goto L297
	} else {
		goto L298
	}
L295:
	;
	goto L296
L296:
	;
	goto L300
L297:
	;
	v863 = int32(18769992)
	goto L299
L298:
	;
	v863 = v714
	goto L299
L299:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v863
	goto L296
L300:
	;
	goto L302
L302:
	;
	goto L303
L303:
	;
	goto L305
L305:
	;
	goto L293
L306:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	v877 = v875 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v877
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v881 = v879 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v881
	if v881 == l3 {
		v912 = v881
		v915 = v877
		goto L226
	} else {
		goto L307
	}
L307:
	;
	v892 = v881
	goto L308
L308:
	;
	v904 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 0, 1))))
	if v904 == int32(0) {
		v932 = v881
		v935 = v877
		v938 = v892
		goto L225
	} else {
		goto L310
	}
L309:
	;
	v912 = v881
	v915 = v877
	goto L226
L310:
	;
	v908 = v892 + int32(1)
	if v908 != l3 {
		v892 = v908
		goto L308
	} else {
		goto L311
	}
L311:
	;
	goto L309
L312:
	;
	if v935 != l6 {
		v77 = v932
		v80 = v935
		v83 = v938
		goto L11
	} else {
		goto L313
	}
L313:
	;
	goto L12
}
func F__ZNKSt3__27collateIcE10do_compareEPKcS3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	if l3 != l4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v48
L2:
	;
	v13 = l1
	v15 = l3
	goto L5
L3:
	;
	v41 = l1
	goto L4
L4:
	;
	v48 = base.B2i32(v41 != l2)
	goto L1
L5:
	;
	v20 = int32(-1)
	if v13 == l2 {
		v48 = v20
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v41 = l1 + (l4 - l3)
	goto L4
L7:
	;
	v22 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	v23 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	if v22 < v23 {
		v48 = v20
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if v23 < v22 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(1)
L10:
	;
	goto L11
L11:
	;
	v28 = int32(1)
	v31 = v15 + v28
	if v31 != l4 {
		v13 = v13 + v28
		v15 = v31
		goto L5
	} else {
		goto L12
	}
L12:
	;
	goto L6
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE15__do_get_signedIlEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v423 int32
	_ = v423
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v450 int32
	_ = v450
	var v457 int32
	_ = v457
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v524 int32
	_ = v524
	var v525 int64
	_ = v525
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v543 int64
	_ = v543
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v560 int64
	_ = v560
	var v567 int32
	_ = v567
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v587 int64
	_ = v587
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v604 int64
	_ = v604
	v12 = m.G0
	v14 = v12 - int32(224)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v18 = v16 & int32(74)
	switch v18 {
	case 0:
		goto L4
	case 1, 2, 3, 4, 5, 6, 7:
		goto L2
	case 8:
		goto L5
	default:
		goto L3
	}
L1:
	;
	F__ZNSt3__29__num_getIcE17__stage2_int_prepERNS_8ios_baseERc(m, v14+int32(208), l3, v14+int32(223))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v25 = int32(10)
	goto L1
L3:
	;
	if v18 == int32(64) {
		v25 = int32(8)
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v25 = int32(0)
	goto L1
L5:
	;
	v25 = int32(16)
	goto L1
L6:
	;
	goto L2
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(200))), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 8))) = int64(0)
	goto L11
L9:
	;
	v572 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v572 < int32(0) {
		goto L190
	} else {
		goto L191
	}
L10:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v567 | int32(2)
	goto L9
L11:
	;
	v44 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), int32(10), int32(0))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v500^base.B2i32(v511 == int32(-1)) != 0 {
		goto L9
	} else {
		goto L189
	}
L13:
	;
	v524 = int32(m.ExcTag)
	v525 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v528 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v528 < int32(0) {
		goto L175
	} else {
		goto L176
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v49 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v49 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v52 = v46
	goto L17
L16:
	;
	v52 = v14 + int32(192)
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v14 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(0)
	v60 = l1
	v61 = l2
	v62 = v52
	goto L18
L18:
	;
	if v60 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	v317 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v317 < int32(0) {
		goto L118
	} else {
		goto L119
	}
L20:
	;
	if v61 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L21:
	;
	v86 = int32(1)
	v87 = int32(0)
	goto L20
L22:
	;
	goto L23
L23:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
	if v74 != v75 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v86 = int32(0)
	v87 = v60
	goto L20
L25:
	;
	goto L26
L26:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 36, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v60)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L13
	} else {
		goto L27
	}
L27:
	;
	v84 = base.B2i32(v81 == int32(-1))
	if v81 == int32(-1) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v85 = int32(0)
	goto L30
L29:
	;
	v85 = v60
	goto L30
L30:
	;
	v86 = v84
	v87 = v85
	goto L20
L31:
	;
	goto L19
L32:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4)))
	v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v111 < int32(0) {
		goto L46
	} else {
		goto L47
	}
L33:
	;
	v90 = int32(0)
	if v86 == v90 {
		v107 = v90
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
	if v93 != v94 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v311 = v90
	v312 = v62
	goto L31
L37:
	;
	if v86 == int32(0) {
		v311 = v61
		v312 = v62
		goto L31
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 36, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32) int32)(m, v61)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L13
	} else {
		goto L41
	}
L40:
	;
	v107 = v61
	goto L32
L41:
	;
	v104 = base.B2i32(v101 == int32(-1))
	if v101 == int32(-1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v105 = int32(0)
	goto L44
L43:
	;
	v105 = v61
	goto L44
L44:
	;
	if v86 == v104 {
		v311 = v105
		v312 = v62
		goto L31
	} else {
		goto L45
	}
L45:
	;
	v107 = v105
	goto L32
L46:
	;
	v114 = v110
	goto L48
L47:
	;
	v114 = v111
	goto L48
L48:
	;
	if v109 == v62+v114 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	if int32(0) < v114 {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	v181 = v62
	goto L51
L51:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v184 == v185 {
		goto L80
	} else {
		goto L81
	}
L52:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v144 = v140&int32(2147483647) - int32(1)
	v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	v148 = base.B2i32(v146 < int32(0))
	if v146 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L53:
	;
	v122 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), v114, int32(0))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L13
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v125 = v114 << (uint(int32(1)) % 32)
	if v111 < int32(0) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L52
L57:
	;
	v137 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v135)), 0, 1))) = uint8(v137)
	goto L52
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4))) = v125
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v135 = v129
	goto L57
L59:
	;
	goto L60
L60:
	;
	v131 = v125 & int32(126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))) = uint8(v131)
	v135 = v14 + int32(192)
	goto L57
L61:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v174 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v174 < int32(0) {
		goto L76
	} else {
		goto L77
	}
L62:
	;
	v149 = v144
	goto L64
L63:
	;
	v149 = int32(10)
	goto L64
L64:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4)))
	if v146 < int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v151 = v150
	goto L67
L66:
	;
	v151 = v146
	goto L67
L67:
	;
	if base.Ui32(v151) < base.Ui32(v149) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v157 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), v149-v151, int32(0))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L13
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	if v146 < int32(0) {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L61
L72:
	;
	v169 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v149)), 0, 1))) = uint8(v169)
	goto L61
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4))) = v144
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v167 = v162
	goto L72
L74:
	;
	goto L75
L75:
	;
	v163 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))) = uint8(v163)
	v167 = v14 + int32(192)
	goto L72
L76:
	;
	v177 = v171
	goto L78
L77:
	;
	v177 = v14 + int32(192)
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4))) = v177 + v114
	v181 = v177
	goto L51
L79:
	;
	v193 = base.I32_extend8_s(v192)
	v195 = v14 + int32(188)
	v197 = v14 + int32(8)
	v198 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 223, 1))))
	v200 = v14 + int32(208)
	v204 = v14 + int32(12)
	v205 = int32(16499664)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	if v208 != v181 {
		goto L86
	} else {
		goto L87
	}
L80:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 36, 4)))
	v189 = m.T0[v188].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L13
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
	v192 = v191
	goto L79
L83:
	;
	v192 = v189
	goto L79
L84:
	;
	if v299 != 0 {
		v311 = v107
		v312 = v181
		goto L31
	} else {
		goto L112
	}
L85:
	;
	v292 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v292
	v299 = v292
	goto L84
L86:
	;
	if v193 != v198 {
		goto L93
	} else {
		goto L94
	}
L87:
	;
	v211 = v193 & int32(255)
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16499664, 24, 1))))
	if v211 == v212 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v218 = int32(43)
	goto L90
L89:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16499664, 25, 1))))
	if v211 != v215 {
		goto L86
	} else {
		goto L91
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v208 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v218)
	goto L85
L91:
	;
	v218 = int32(45)
	goto L90
L92:
	;
	v299 = v287
	goto L84
L93:
	;
	v243 = int32(-1)
	v245 = F_memchr(m, v205, v193, int32(26))
	mBase = m.M
	if v245 != 0 {
		goto L100
	} else {
		goto L101
	}
L94:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
	v226 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 11, 1))))
	if v226 < int32(0) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v229 = v225
	goto L97
L96:
	;
	v229 = v226
	goto L97
L97:
	;
	if v229 == int32(0) {
		goto L93
	} else {
		goto L98
	}
L98:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	if int32(159) < v233-(v14+int32(16)) {
		v287 = int32(0)
		goto L92
	} else {
		goto L99
	}
L99:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v237
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = v233 + int32(4)
	goto L85
L100:
	;
	v248 = v245
	goto L102
L101:
	;
	v248 = int32(16499690)
	goto L102
L102:
	;
	v249 = v248 - v205
	if int32(23) < v249 {
		v287 = v243
		goto L92
	} else {
		goto L103
	}
L103:
	;
	switch v25 - int32(8) {
	case 0, 2:
		goto L105
	default:
		goto L104
	case 8:
		goto L106
	}
L104:
	;
	v274 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v208 + v274
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(16499664))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v279)
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v281 + v274
	v287 = int32(0)
	goto L92
L105:
	;
	if v25 <= v249 {
		v287 = v243
		goto L92
	} else {
		goto L111
	}
L106:
	;
	if v249 < int32(22) {
		goto L104
	} else {
		goto L107
	}
L107:
	;
	if v181 == v208 {
		v287 = v243
		goto L92
	} else {
		goto L108
	}
L108:
	;
	if int32(2) < v208-v181 {
		v287 = v243
		goto L92
	} else {
		goto L109
	}
L109:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208-int32(1))), 0, 1))))
	if v262 != int32(48) {
		v287 = v243
		goto L92
	} else {
		goto L110
	}
L110:
	;
	v265 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = v208 + int32(1)
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 16499664, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v270)
	v299 = v265
	goto L84
L111:
	;
	goto L104
L112:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v300 == v301 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 40, 4)))
	v305 = m.T0[v304].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L13
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))) = v300 + int32(1)
	v60 = v87
	v61 = v107
	v62 = v181
	goto L18
L116:
	;
	v60 = v87
	v61 = v107
	v62 = v181
	goto L18
L117:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v336 = F__ZNSt3__225__num_get_signed_integralB8ne200100IlEET_PKcS3_Rji(m, v312, v335, l4, v25)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L13
	} else {
		goto L123
	}
L118:
	;
	v320 = v316
	goto L120
L119:
	;
	v320 = v317
	goto L120
L120:
	;
	if v320 == int32(0) {
		goto L117
	} else {
		goto L121
	}
L121:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if int32(159) < v323-(v14+int32(16)) {
		goto L117
	} else {
		goto L122
	}
L122:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4))) = v329
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v323 + int32(4)
	goto L117
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v336
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v340-(v14+int32(16)) < int32(5) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	if v87 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L125:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	v347 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v347 < int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v350 = v346
	goto L128
L127:
	;
	v350 = v347
	goto L128
L128:
	;
	if v350 == int32(0) {
		goto L124
	} else {
		goto L129
	}
L129:
	;
	v354 = v340 - int32(4)
	if v14+int32(16) == v340 {
		v384 = v347
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	v400 = base.B2i32(base.I32_extend8_s(v384) < int32(0))
	if base.I32_extend8_s(v384) < int32(0) {
		goto L136
	} else {
		goto L137
	}
L131:
	;
	if base.Ui32(v354) <= base.Ui32(v14+int32(16)) {
		v384 = v347
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v363 = v354
	v366 = v14 + int32(16)
	goto L133
L133:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v375
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4))) = v374
	v378 = int32(4)
	v379 = v366 + v378
	v381 = v363 - v378
	if base.Ui32(v379) < base.Ui32(v381) {
		v363 = v381
		v366 = v379
		goto L133
	} else {
		goto L135
	}
L134:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	v384 = v383
	goto L130
L135:
	;
	goto L134
L136:
	;
	v401 = v395
	goto L138
L137:
	;
	v401 = v14 + int32(208)
	goto L138
L138:
	;
	if base.Ui32(v14+int32(16)) < base.Ui32(v354) {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	goto L124
L140:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	if base.I32_extend8_s(v384) < int32(0) {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	v442 = v401
	goto L142
L142:
	;
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 1))))
	if base.Ui32(int32(125)) < base.Ui32((v450-int32(1))&int32(255)) {
		goto L124
	} else {
		goto L153
	}
L143:
	;
	v408 = v405
	goto L145
L144:
	;
	v408 = v384 & int32(255)
	goto L145
L145:
	;
	v412 = v14 + int32(16)
	v415 = v401
	goto L146
L146:
	;
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))))
	if base.Ui32((v423-int32(1))&int32(255)) <= base.Ui32(int32(125)) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v442 = v435
	goto L142
L148:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	if v430 != v423 {
		goto L139
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	v435 = v415 + base.B2i32(int32(1) < v401+v408-v415)
	v437 = v412 + int32(4)
	if base.Ui32(v437) < base.Ui32(v354) {
		v412 = v437
		v415 = v435
		goto L146
	} else {
		goto L152
	}
L151:
	;
	goto L150
L152:
	;
	goto L147
L153:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	if base.Ui32(v457-int32(1)) < base.Ui32(v450) {
		goto L124
	} else {
		goto L154
	}
L154:
	;
	goto L139
L155:
	;
	if v311 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L156:
	;
	v500 = int32(1)
	v501 = int32(0)
	goto L155
L157:
	;
	goto L158
L158:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v488 != v489 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v500 = int32(0)
	v501 = v87
	goto L155
L160:
	;
	goto L161
L161:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 36, 4)))
	v495 = m.T0[v494].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		goto L13
	} else {
		goto L162
	}
L162:
	;
	v498 = base.B2i32(v495 == int32(-1))
	if v495 == int32(-1) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v499 = int32(0)
	goto L165
L164:
	;
	v499 = v87
	goto L165
L165:
	;
	v500 = v498
	v501 = v499
	goto L155
L166:
	;
	if v500 != 0 {
		goto L10
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 12, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 16, 4)))
	if v504 != v505 {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	goto L9
L170:
	;
	if v500 == int32(0) {
		goto L10
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 36, 4)))
	v511 = m.T0[v510].(func(*base.Module, int32) int32)(m, v311)
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L13
	} else {
		goto L174
	}
L173:
	;
	goto L9
L174:
	;
	goto L12
L175:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	if v532 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L176:
	;
	goto L177
L177:
	;
	v545 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v545 < int32(0) {
		goto L182
	} else {
		goto L183
	}
L178:
	;
	goto L177
L179:
	;
	F_dlfree(m, v532)
	mBase = m.M
	goto L178
L180:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v536 == int32(0) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v540 = F_malloc_usable_size(m, v532)
	mBase = m.M
	v543 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v540))
	goto L179
L182:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	if v549 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L183:
	;
	goto L184
L184:
	;
	{
		m.ExcTag = uint32(v524)
		m.ExcVals[0] = uint64(v525)
		m.ExcPending = 1
	}
	goto L7
L185:
	;
	goto L184
L186:
	;
	F_dlfree(m, v549)
	mBase = m.M
	goto L185
L187:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v553 == int32(0) {
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v557 = F_malloc_usable_size(m, v549)
	mBase = m.M
	v560 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v557))
	goto L186
L189:
	;
	goto L10
L190:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	if v576 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L191:
	;
	goto L192
L192:
	;
	v589 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v589 < int32(0) {
		goto L197
	} else {
		goto L198
	}
L193:
	;
	goto L192
L194:
	;
	F_dlfree(m, v576)
	mBase = m.M
	goto L193
L195:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v580 == int32(0) {
		goto L194
	} else {
		goto L196
	}
L196:
	;
	v584 = F_malloc_usable_size(m, v576)
	mBase = m.M
	v587 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v584))
	goto L194
L197:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	if v593 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L198:
	;
	goto L199
L199:
	;
	m.G0 = v14 + int32(224)
	return v501
L200:
	;
	goto L199
L201:
	;
	F_dlfree(m, v593)
	mBase = m.M
	goto L200
L202:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v597 == int32(0) {
		goto L201
	} else {
		goto L203
	}
L203:
	;
	v601 = F_malloc_usable_size(m, v593)
	mBase = m.M
	v604 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v601))
	goto L201
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_get_floating_pointIdEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v235 int32
	_ = v235
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v292 float64
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v379 int32
	_ = v379
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v406 int32
	_ = v406
	var v413 int32
	_ = v413
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v480 int32
	_ = v480
	var v481 int64
	_ = v481
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v499 int64
	_ = v499
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v516 int64
	_ = v516
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v543 int64
	_ = v543
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v560 int64
	_ = v560
	v12 = m.G0
	v14 = v12 - int32(256)
	m.G0 = v14
	F__ZNSt3__29__num_getIcE19__stage2_float_prepERNS_8ios_baseEPcRcS5_(m, v14+int32(208), l3, v14+int32(224), v14+int32(223), v14+int32(222))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(200))), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 8))) = int64(0)
	goto L5
L3:
	;
	v528 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v528 < int32(0) {
		goto L174
	} else {
		goto L175
	}
L4:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v523 | int32(2)
	goto L3
L5:
	;
	v38 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), int32(10), int32(0))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v456^base.B2i32(v467 == int32(-1)) != 0 {
		goto L3
	} else {
		goto L173
	}
L7:
	;
	v480 = int32(m.ExcTag)
	v481 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v484 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v484 < int32(0) {
		goto L159
	} else {
		goto L160
	}
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v43 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v43 < int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v46 = v40
	goto L11
L10:
	;
	v46 = v14 + int32(192)
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v14 + int32(16)
	v51 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v51
	v53 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 7, 1))) = uint8(v53)
	v55 = int32(69)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))) = uint8(v55)
	v58 = v51
	v59 = l1
	v60 = l2
	v61 = v46
	goto L12
L12:
	;
	if v59 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	v268 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v268 < int32(0) {
		goto L101
	} else {
		goto L102
	}
L14:
	;
	if v60 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L15:
	;
	v85 = int32(0)
	v86 = int32(1)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4)))
	if v73 != v74 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v85 = v59
	v86 = int32(0)
	goto L14
L19:
	;
	goto L20
L20:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 36, 4)))
	v80 = m.T0[v79].(func(*base.Module, int32) int32)(m, v59)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L7
	} else {
		goto L21
	}
L21:
	;
	v83 = base.B2i32(v80 == int32(-1))
	if v80 == int32(-1) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v84 = int32(0)
	goto L24
L23:
	;
	v84 = v59
	goto L24
L24:
	;
	v85 = v84
	v86 = v83
	goto L14
L25:
	;
	goto L13
L26:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4)))
	v110 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v110 < int32(0) {
		goto L40
	} else {
		goto L41
	}
L27:
	;
	v89 = int32(0)
	if v86 == v89 {
		v106 = v89
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
	if v92 != v93 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v261 = v89
	v262 = v61
	goto L25
L31:
	;
	if v86 == int32(0) {
		v261 = v60
		v262 = v61
		goto L25
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 36, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32) int32)(m, v60)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L7
	} else {
		goto L35
	}
L34:
	;
	v106 = v60
	goto L26
L35:
	;
	v103 = base.B2i32(v100 == int32(-1))
	if v100 == int32(-1) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v104 = int32(0)
	goto L38
L37:
	;
	v104 = v60
	goto L38
L38:
	;
	if v86 == v103 {
		v261 = v104
		v262 = v61
		goto L25
	} else {
		goto L39
	}
L39:
	;
	v106 = v104
	goto L26
L40:
	;
	v113 = v109
	goto L42
L41:
	;
	v113 = v110
	goto L42
L42:
	;
	if v108 == v61+v113 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	if int32(0) < v113 {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v179 = v61
	goto L45
L45:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
	if v183 == v184 {
		goto L74
	} else {
		goto L75
	}
L46:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v143 = v139&int32(2147483647) - int32(1)
	v145 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	v147 = base.B2i32(v145 < int32(0))
	if v145 < int32(0) {
		goto L56
	} else {
		goto L57
	}
L47:
	;
	v121 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), v113, int32(0))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L7
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v124 = v113 << (uint(int32(1)) % 32)
	if v110 < int32(0) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L46
L51:
	;
	v136 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+v134)), 0, 1))) = uint8(v136)
	goto L46
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4))) = v124
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v134 = v128
	goto L51
L53:
	;
	goto L54
L54:
	;
	v130 = v124 & int32(126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))) = uint8(v130)
	v134 = v14 + int32(192)
	goto L51
L55:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v173 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v173 < int32(0) {
		goto L70
	} else {
		goto L71
	}
L56:
	;
	v148 = v143
	goto L58
L57:
	;
	v148 = int32(10)
	goto L58
L58:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4)))
	if v145 < int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v150 = v149
	goto L61
L60:
	;
	v150 = v145
	goto L61
L61:
	;
	if base.Ui32(v150) < base.Ui32(v148) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v156 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), v148-v150, int32(0))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L7
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	if v145 < int32(0) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L55
L66:
	;
	v168 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v148)), 0, 1))) = uint8(v168)
	goto L55
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4))) = v143
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v166 = v161
	goto L66
L68:
	;
	goto L69
L69:
	;
	v162 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))) = uint8(v162)
	v166 = v14 + int32(192)
	goto L66
L70:
	;
	v176 = v170
	goto L72
L71:
	;
	v176 = v14 + int32(192)
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4))) = v176 + v113
	v179 = v176
	goto L45
L73:
	;
	v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 223, 1))))
	v200 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 222, 1))))
	v211 = F__ZNSt3__29__num_getIcE19__stage2_float_loopEcRbRcPcRS4_ccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjS4_(m, base.I32_extend8_s(v191), v14+int32(7), v14+int32(6), v179, v14+int32(188), v199, v200, v14+int32(208), v14+int32(16), v14+int32(12), v14+int32(8), v14+int32(224))
	mBase = m.M
	if v211 != 0 {
		v261 = v106
		v262 = v179
		goto L25
	} else {
		goto L78
	}
L74:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 36, 4)))
	v188 = m.T0[v187].(func(*base.Module, int32) int32)(m, v85)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L7
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	v191 = v190
	goto L73
L77:
	;
	v191 = v188
	goto L73
L78:
	;
	if v58&int32(1) != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
	if v250 == v251 {
		goto L96
	} else {
		goto L97
	}
L80:
	;
	v246 = int32(1)
	goto L79
L81:
	;
	goto L82
L82:
	;
	v215 = int32(0)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v217 = v216 - v179
	if v217 <= v215 {
		v246 = v215
		goto L79
	} else {
		goto L83
	}
L83:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	v222 = v220 - int32(43)
	switch v222 {
	case 0, 2:
		goto L84
	default:
		goto L85
	}
L84:
	;
	if v217 == int32(1) {
		v246 = v215
		goto L79
	} else {
		goto L90
	}
L85:
	;
	if v220 == int32(46) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v246 = int32(1)
	goto L79
L87:
	;
	goto L88
L88:
	;
	if base.Ui32(int32(10)) <= base.Ui32((v220-int32(48))&int32(255)) {
		v261 = v106
		v262 = v179
		goto L25
	} else {
		goto L89
	}
L89:
	;
	v246 = int32(1)
	goto L79
L90:
	;
	switch v222 {
	case 0, 2:
		goto L91
	default:
		v246 = v215
		goto L79
	}
L91:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 1, 1))))
	if v235 == int32(46) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v246 = int32(1)
	goto L79
L93:
	;
	goto L94
L94:
	;
	if base.Ui32(int32(9)) < base.Ui32((v235-int32(48))&int32(255)) {
		v261 = v106
		v262 = v179
		goto L25
	} else {
		goto L95
	}
L95:
	;
	v246 = int32(1)
	goto L79
L96:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 40, 4)))
	v255 = m.T0[v254].(func(*base.Module, int32) int32)(m, v85)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L7
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4))) = v250 + int32(1)
	v58 = v246
	v59 = v85
	v60 = v106
	v61 = v179
	goto L12
L99:
	;
	v58 = v246
	v59 = v85
	v60 = v106
	v61 = v179
	goto L12
L100:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v292 = F__ZNSt3__215__num_get_floatB8ne200100IdEET_PKcS3_Rj(m, v262, v291, l4)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L7
	} else {
		goto L107
	}
L101:
	;
	v271 = v267
	goto L103
L102:
	;
	v271 = v268
	goto L103
L103:
	;
	if v271 == int32(0) {
		goto L100
	} else {
		goto L104
	}
L104:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 7, 1))))
	if v274&int32(1) == int32(0) {
		goto L100
	} else {
		goto L105
	}
L105:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if int32(159) < v279-(v14+int32(16)) {
		goto L100
	} else {
		goto L106
	}
L106:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v285
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v279 + int32(4)
	goto L100
L107:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v292
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v296-(v14+int32(16)) < int32(5) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	if v85 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L109:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	v303 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v303 < int32(0) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v306 = v302
	goto L112
L111:
	;
	v306 = v303
	goto L112
L112:
	;
	if v306 == int32(0) {
		goto L108
	} else {
		goto L113
	}
L113:
	;
	v310 = v296 - int32(4)
	if v14+int32(16) == v296 {
		v340 = v303
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	v356 = base.B2i32(base.I32_extend8_s(v340) < int32(0))
	if base.I32_extend8_s(v340) < int32(0) {
		goto L120
	} else {
		goto L121
	}
L115:
	;
	if base.Ui32(v310) <= base.Ui32(v14+int32(16)) {
		v340 = v303
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v319 = v310
	v322 = v14 + int32(16)
	goto L117
L117:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = v331
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = v330
	v334 = int32(4)
	v335 = v322 + v334
	v337 = v319 - v334
	if base.Ui32(v335) < base.Ui32(v337) {
		v319 = v337
		v322 = v335
		goto L117
	} else {
		goto L119
	}
L118:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	v340 = v339
	goto L114
L119:
	;
	goto L118
L120:
	;
	v357 = v351
	goto L122
L121:
	;
	v357 = v14 + int32(208)
	goto L122
L122:
	;
	if base.Ui32(v14+int32(16)) < base.Ui32(v310) {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	goto L108
L124:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	if base.I32_extend8_s(v340) < int32(0) {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	v398 = v357
	goto L126
L126:
	;
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))))
	if base.Ui32(int32(125)) < base.Ui32((v406-int32(1))&int32(255)) {
		goto L108
	} else {
		goto L137
	}
L127:
	;
	v364 = v361
	goto L129
L128:
	;
	v364 = v340 & int32(255)
	goto L129
L129:
	;
	v368 = v14 + int32(16)
	v371 = v357
	goto L130
L130:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	if base.Ui32((v379-int32(1))&int32(255)) <= base.Ui32(int32(125)) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v398 = v391
	goto L126
L132:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	if v386 != v379 {
		goto L123
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v391 = v371 + base.B2i32(int32(1) < v357+v364-v371)
	v393 = v368 + int32(4)
	if base.Ui32(v393) < base.Ui32(v310) {
		v368 = v393
		v371 = v391
		goto L130
	} else {
		goto L136
	}
L135:
	;
	goto L134
L136:
	;
	goto L131
L137:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	if base.Ui32(v413-int32(1)) < base.Ui32(v406) {
		goto L108
	} else {
		goto L138
	}
L138:
	;
	goto L123
L139:
	;
	if v261 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L140:
	;
	v456 = int32(1)
	v457 = int32(0)
	goto L139
L141:
	;
	goto L142
L142:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
	if v444 != v445 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v456 = int32(0)
	v457 = v85
	goto L139
L144:
	;
	goto L145
L145:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 36, 4)))
	v451 = m.T0[v450].(func(*base.Module, int32) int32)(m, v85)
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L7
	} else {
		goto L146
	}
L146:
	;
	v454 = base.B2i32(v451 == int32(-1))
	if v451 == int32(-1) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v455 = int32(0)
	goto L149
L148:
	;
	v455 = v85
	goto L149
L149:
	;
	v456 = v454
	v457 = v455
	goto L139
L150:
	;
	if v456 != 0 {
		goto L4
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 12, 4)))
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 4)))
	if v460 != v461 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	goto L3
L154:
	;
	if v456 == int32(0) {
		goto L4
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 36, 4)))
	v467 = m.T0[v466].(func(*base.Module, int32) int32)(m, v261)
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L7
	} else {
		goto L158
	}
L157:
	;
	goto L3
L158:
	;
	goto L6
L159:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	if v488 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L160:
	;
	goto L161
L161:
	;
	v501 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v501 < int32(0) {
		goto L166
	} else {
		goto L167
	}
L162:
	;
	goto L161
L163:
	;
	F_dlfree(m, v488)
	mBase = m.M
	goto L162
L164:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v492 == int32(0) {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v496 = F_malloc_usable_size(m, v488)
	mBase = m.M
	v499 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v496))
	goto L163
L166:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	if v505 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L167:
	;
	goto L168
L168:
	;
	{
		m.ExcTag = uint32(v480)
		m.ExcVals[0] = uint64(v481)
		m.ExcPending = 1
	}
	goto L1
L169:
	;
	goto L168
L170:
	;
	F_dlfree(m, v505)
	mBase = m.M
	goto L169
L171:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v509 == int32(0) {
		goto L170
	} else {
		goto L172
	}
L172:
	;
	v513 = F_malloc_usable_size(m, v505)
	mBase = m.M
	v516 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v513))
	goto L170
L173:
	;
	goto L4
L174:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	if v532 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L175:
	;
	goto L176
L176:
	;
	v545 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 219, 1))))
	if v545 < int32(0) {
		goto L181
	} else {
		goto L182
	}
L177:
	;
	goto L176
L178:
	;
	F_dlfree(m, v532)
	mBase = m.M
	goto L177
L179:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v536 == int32(0) {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v540 = F_malloc_usable_size(m, v532)
	mBase = m.M
	v543 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v540))
	goto L178
L181:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	if v549 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L182:
	;
	goto L183
L183:
	;
	m.G0 = v14 + int32(256)
	return v457
L184:
	;
	goto L183
L185:
	;
	F_dlfree(m, v549)
	mBase = m.M
	goto L184
L186:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v553 == int32(0) {
		goto L185
	} else {
		goto L187
	}
L187:
	;
	v557 = F_malloc_usable_size(m, v549)
	mBase = m.M
	v560 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v557))
	goto L185
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_getES4_S4_RNS_8ios_baseERjRb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int64
	_ = v189
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int64
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v245 int64
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v266 int64
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v283 int64
	_ = v283
	var v287 int32
	_ = v287
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = l1
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if v13&int32(1) == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(-1)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, v10)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			switch v26 {
			case 0:
				v84 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v84)
				v287 = v22
			case 1:
				v27 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v27)
				v287 = v22
			default:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
				v31 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v31)
				v287 = v22
			}
			m.G0 = v10 + int32(48)
			return v287
		}
	} else {
		v37 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(32), l3+int32(28))
		mBase = m.M
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(27462536)
		v43 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462536), int32(0), 4)))))
		if v43 != int32(-1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v10 + int32(40)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v10
			F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462536), v10+int32(44), int32(6967))
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				v75 = int32(m.ExcTag)
				v76 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v81 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
				} else {
					{
						m.ExcTag = uint32(v75)
						m.ExcVals[0] = uint64(v76)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
				v59 = v57 - int32(1)
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
				if base.Ui32(v59) < base.Ui32((v60-v61)>>(uint(int32(2))%32)) {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v59<<(uint(int32(2))%32))), 0, 4)))
					if v69 != 0 {
						v88 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
						mBase = m.M
						v89 = m.ExcPending
						if v89 != 0 {
							return int32(0)
						} else {
							v94 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(32), l3+int32(28))
							mBase = m.M
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(27462592)
							v100 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462592), int32(0), 4)))))
							if v100 != int32(-1) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v10 + int32(40)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v10
								F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462592), v10+int32(44), int32(6967))
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									v132 = int32(m.ExcTag)
									v133 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
									} else {
										{
											m.ExcTag = uint32(v132)
											m.ExcVals[0] = uint64(v133)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462596, 0, 4)))
									v116 = v114 - int32(1)
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
									if base.Ui32(v116) < base.Ui32((v117-v118)>>(uint(int32(2))%32)) {
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v116<<(uint(int32(2))%32))), 0, 4)))
										if v126 != 0 {
											v143 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
											mBase = m.M
											v144 = m.ExcPending
											if v144 != 0 {
												return int32(0)
											} else {
												v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
												v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 4)))
												m.T0[v146].(func(*base.Module, int32, int32))(m, v10, v126)
												mBase = m.M
												v148 = m.ExcPending
												if v148 != 0 {
													v155 = v10
													v156 = int32(m.ExcTag)
													v157 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													if v155 != v10 {
														v166 = v155 - int32(12)
														for {
															v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
															if v172 < int32(0) {
																v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
																v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
																if v178 == int32(0) {
																} else {
																	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v182 == int32(0) {
																	} else {
																		v186 = F_malloc_usable_size(m, v178)
																		mBase = m.M
																		v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																	}
																}
																F_dlfree(m, v178)
																mBase = m.M
															} else {
															}
															if v166 != v10 {
																v166 = v166 - int32(12)
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													{
														m.ExcTag = uint32(v156)
														m.ExcVals[0] = uint64(v157)
														m.ExcPending = 1
													}
													return int32(0)
												} else {
													v150 = v10 | int32(12)
													v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
													v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 28, 4)))
													m.T0[v152].(func(*base.Module, int32, int32))(m, v150, v126)
													mBase = m.M
													v154 = m.ExcPending
													if v154 != 0 {
														v155 = v150
														v156 = int32(m.ExcTag)
														v157 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														if v155 != v10 {
															v166 = v155 - int32(12)
															for {
																v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
																if v172 < int32(0) {
																	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
																	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
																	if v178 == int32(0) {
																	} else {
																		v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																		if v182 == int32(0) {
																		} else {
																			v186 = F_malloc_usable_size(m, v178)
																			mBase = m.M
																			v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																		}
																	}
																	F_dlfree(m, v178)
																	mBase = m.M
																} else {
																}
																if v166 != v10 {
																	v166 = v166 - int32(12)
																	continue
																} else {
																	break
																}
																break
															}
														} else {
														}
														{
															m.ExcTag = uint32(v156)
															m.ExcVals[0] = uint64(v157)
															m.ExcPending = 1
														}
														return int32(0)
													} else {
														v207 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(36), l2, v10, v10+int32(24), v69, l4, int32(1))
														mBase = m.M
														v208 = m.ExcPending
														if v208 != 0 {
															v209 = int32(m.ExcTag)
															v210 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
															if v213 < int32(0) {
																v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
																v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
																if v217 == int32(0) {
																} else {
																	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v221 == int32(0) {
																	} else {
																		v225 = F_malloc_usable_size(m, v217)
																		mBase = m.M
																		v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
																	}
																}
																F_dlfree(m, v217)
																mBase = m.M
															} else {
															}
															v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
															if v230 < int32(0) {
																v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
																v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
																if v234 == int32(0) {
																} else {
																	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v238 == int32(0) {
																	} else {
																		v242 = F_malloc_usable_size(m, v234)
																		mBase = m.M
																		v245 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v242))
																	}
																}
																F_dlfree(m, v234)
																mBase = m.M
															} else {
															}
															{
																m.ExcTag = uint32(v209)
																m.ExcVals[0] = uint64(v210)
																m.ExcPending = 1
															}
															return int32(0)
														} else {
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(v207 == v10))
															v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
															v251 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
															if v251 < int32(0) {
																v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
																v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
																if v255 == int32(0) {
																} else {
																	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v259 == int32(0) {
																	} else {
																		v263 = F_malloc_usable_size(m, v255)
																		mBase = m.M
																		v266 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v263))
																	}
																}
																F_dlfree(m, v255)
																mBase = m.M
															} else {
															}
															v268 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
															if int32(0) <= v268 {
																v287 = v250
															} else {
																v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
																v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
																if v272 == int32(0) {
																} else {
																	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v276 == int32(0) {
																	} else {
																		v280 = F_malloc_usable_size(m, v272)
																		mBase = m.M
																		v283 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v280))
																	}
																}
																F_dlfree(m, v272)
																mBase = m.M
																v287 = v250
															}
															m.G0 = v10 + int32(48)
															return v287
														}
													}
												}
											}
										} else {
											F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
											mBase = m.M
											v129 = m.ExcPending
											if v129 != 0 {
												v132 = int32(m.ExcTag)
												v133 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
												mBase = m.M
												v139 = m.ExcPending
												if v139 != 0 {
												} else {
													{
														m.ExcTag = uint32(v132)
														m.ExcVals[0] = uint64(v133)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										}
									} else {
										F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
										mBase = m.M
										v129 = m.ExcPending
										if v129 != 0 {
											v132 = int32(m.ExcTag)
											v133 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
											mBase = m.M
											v139 = m.ExcPending
											if v139 != 0 {
											} else {
												{
													m.ExcTag = uint32(v132)
													m.ExcVals[0] = uint64(v133)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									}
								}
							} else {
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462596, 0, 4)))
								v116 = v114 - int32(1)
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
								if base.Ui32(v116) < base.Ui32((v117-v118)>>(uint(int32(2))%32)) {
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v116<<(uint(int32(2))%32))), 0, 4)))
									if v126 != 0 {
										v143 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											return int32(0)
										} else {
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 4)))
											m.T0[v146].(func(*base.Module, int32, int32))(m, v10, v126)
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
												v155 = v10
												v156 = int32(m.ExcTag)
												v157 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												if v155 != v10 {
													v166 = v155 - int32(12)
													for {
														v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
														if v172 < int32(0) {
															v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
															v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
															if v178 == int32(0) {
															} else {
																v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v182 == int32(0) {
																} else {
																	v186 = F_malloc_usable_size(m, v178)
																	mBase = m.M
																	v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																}
															}
															F_dlfree(m, v178)
															mBase = m.M
														} else {
														}
														if v166 != v10 {
															v166 = v166 - int32(12)
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												{
													m.ExcTag = uint32(v156)
													m.ExcVals[0] = uint64(v157)
													m.ExcPending = 1
												}
												return int32(0)
											} else {
												v150 = v10 | int32(12)
												v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
												v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 28, 4)))
												m.T0[v152].(func(*base.Module, int32, int32))(m, v150, v126)
												mBase = m.M
												v154 = m.ExcPending
												if v154 != 0 {
													v155 = v150
													v156 = int32(m.ExcTag)
													v157 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													if v155 != v10 {
														v166 = v155 - int32(12)
														for {
															v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
															if v172 < int32(0) {
																v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
																v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
																if v178 == int32(0) {
																} else {
																	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v182 == int32(0) {
																	} else {
																		v186 = F_malloc_usable_size(m, v178)
																		mBase = m.M
																		v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																	}
																}
																F_dlfree(m, v178)
																mBase = m.M
															} else {
															}
															if v166 != v10 {
																v166 = v166 - int32(12)
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													{
														m.ExcTag = uint32(v156)
														m.ExcVals[0] = uint64(v157)
														m.ExcPending = 1
													}
													return int32(0)
												} else {
													v207 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(36), l2, v10, v10+int32(24), v69, l4, int32(1))
													mBase = m.M
													v208 = m.ExcPending
													if v208 != 0 {
														v209 = int32(m.ExcTag)
														v210 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
														if v213 < int32(0) {
															v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
															v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															if v217 == int32(0) {
															} else {
																v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v221 == int32(0) {
																} else {
																	v225 = F_malloc_usable_size(m, v217)
																	mBase = m.M
																	v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
																}
															}
															F_dlfree(m, v217)
															mBase = m.M
														} else {
														}
														v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
														if v230 < int32(0) {
															v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
															if v234 == int32(0) {
															} else {
																v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v238 == int32(0) {
																} else {
																	v242 = F_malloc_usable_size(m, v234)
																	mBase = m.M
																	v245 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v242))
																}
															}
															F_dlfree(m, v234)
															mBase = m.M
														} else {
														}
														{
															m.ExcTag = uint32(v209)
															m.ExcVals[0] = uint64(v210)
															m.ExcPending = 1
														}
														return int32(0)
													} else {
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(v207 == v10))
														v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
														v251 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
														if v251 < int32(0) {
															v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
															v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															if v255 == int32(0) {
															} else {
																v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v259 == int32(0) {
																} else {
																	v263 = F_malloc_usable_size(m, v255)
																	mBase = m.M
																	v266 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v263))
																}
															}
															F_dlfree(m, v255)
															mBase = m.M
														} else {
														}
														v268 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
														if int32(0) <= v268 {
															v287 = v250
														} else {
															v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
															if v272 == int32(0) {
															} else {
																v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v276 == int32(0) {
																} else {
																	v280 = F_malloc_usable_size(m, v272)
																	mBase = m.M
																	v283 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v280))
																}
															}
															F_dlfree(m, v272)
															mBase = m.M
															v287 = v250
														}
														m.G0 = v10 + int32(48)
														return v287
													}
												}
											}
										}
									} else {
										F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
										mBase = m.M
										v129 = m.ExcPending
										if v129 != 0 {
											v132 = int32(m.ExcTag)
											v133 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
											mBase = m.M
											v139 = m.ExcPending
											if v139 != 0 {
											} else {
												{
													m.ExcTag = uint32(v132)
													m.ExcVals[0] = uint64(v133)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v129 = m.ExcPending
									if v129 != 0 {
										v132 = int32(m.ExcTag)
										v133 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
										} else {
											{
												m.ExcTag = uint32(v132)
												m.ExcVals[0] = uint64(v133)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							}
						}
					} else {
						F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							v75 = int32(m.ExcTag)
							v76 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v81 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
							} else {
								{
									m.ExcTag = uint32(v75)
									m.ExcVals[0] = uint64(v76)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						v75 = int32(m.ExcTag)
						v76 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v81 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
						} else {
							{
								m.ExcTag = uint32(v75)
								m.ExcVals[0] = uint64(v76)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		} else {
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
			v59 = v57 - int32(1)
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
			if base.Ui32(v59) < base.Ui32((v60-v61)>>(uint(int32(2))%32)) {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v59<<(uint(int32(2))%32))), 0, 4)))
				if v69 != 0 {
					v88 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
					mBase = m.M
					v89 = m.ExcPending
					if v89 != 0 {
						return int32(0)
					} else {
						v94 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(32), l3+int32(28))
						mBase = m.M
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(27462592)
						v100 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462592), int32(0), 4)))))
						if v100 != int32(-1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v10 + int32(40)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v10
							F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462592), v10+int32(44), int32(6967))
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								v132 = int32(m.ExcTag)
								v133 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
								mBase = m.M
								v139 = m.ExcPending
								if v139 != 0 {
								} else {
									{
										m.ExcTag = uint32(v132)
										m.ExcVals[0] = uint64(v133)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462596, 0, 4)))
								v116 = v114 - int32(1)
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
								if base.Ui32(v116) < base.Ui32((v117-v118)>>(uint(int32(2))%32)) {
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v116<<(uint(int32(2))%32))), 0, 4)))
									if v126 != 0 {
										v143 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											return int32(0)
										} else {
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 4)))
											m.T0[v146].(func(*base.Module, int32, int32))(m, v10, v126)
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
												v155 = v10
												v156 = int32(m.ExcTag)
												v157 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												if v155 != v10 {
													v166 = v155 - int32(12)
													for {
														v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
														if v172 < int32(0) {
															v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
															v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
															if v178 == int32(0) {
															} else {
																v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v182 == int32(0) {
																} else {
																	v186 = F_malloc_usable_size(m, v178)
																	mBase = m.M
																	v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																}
															}
															F_dlfree(m, v178)
															mBase = m.M
														} else {
														}
														if v166 != v10 {
															v166 = v166 - int32(12)
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												{
													m.ExcTag = uint32(v156)
													m.ExcVals[0] = uint64(v157)
													m.ExcPending = 1
												}
												return int32(0)
											} else {
												v150 = v10 | int32(12)
												v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
												v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 28, 4)))
												m.T0[v152].(func(*base.Module, int32, int32))(m, v150, v126)
												mBase = m.M
												v154 = m.ExcPending
												if v154 != 0 {
													v155 = v150
													v156 = int32(m.ExcTag)
													v157 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													if v155 != v10 {
														v166 = v155 - int32(12)
														for {
															v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
															if v172 < int32(0) {
																v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
																v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
																if v178 == int32(0) {
																} else {
																	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v182 == int32(0) {
																	} else {
																		v186 = F_malloc_usable_size(m, v178)
																		mBase = m.M
																		v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																	}
																}
																F_dlfree(m, v178)
																mBase = m.M
															} else {
															}
															if v166 != v10 {
																v166 = v166 - int32(12)
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													{
														m.ExcTag = uint32(v156)
														m.ExcVals[0] = uint64(v157)
														m.ExcPending = 1
													}
													return int32(0)
												} else {
													v207 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(36), l2, v10, v10+int32(24), v69, l4, int32(1))
													mBase = m.M
													v208 = m.ExcPending
													if v208 != 0 {
														v209 = int32(m.ExcTag)
														v210 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
														if v213 < int32(0) {
															v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
															v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															if v217 == int32(0) {
															} else {
																v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v221 == int32(0) {
																} else {
																	v225 = F_malloc_usable_size(m, v217)
																	mBase = m.M
																	v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
																}
															}
															F_dlfree(m, v217)
															mBase = m.M
														} else {
														}
														v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
														if v230 < int32(0) {
															v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
															if v234 == int32(0) {
															} else {
																v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v238 == int32(0) {
																} else {
																	v242 = F_malloc_usable_size(m, v234)
																	mBase = m.M
																	v245 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v242))
																}
															}
															F_dlfree(m, v234)
															mBase = m.M
														} else {
														}
														{
															m.ExcTag = uint32(v209)
															m.ExcVals[0] = uint64(v210)
															m.ExcPending = 1
														}
														return int32(0)
													} else {
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(v207 == v10))
														v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
														v251 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
														if v251 < int32(0) {
															v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
															v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															if v255 == int32(0) {
															} else {
																v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v259 == int32(0) {
																} else {
																	v263 = F_malloc_usable_size(m, v255)
																	mBase = m.M
																	v266 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v263))
																}
															}
															F_dlfree(m, v255)
															mBase = m.M
														} else {
														}
														v268 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
														if int32(0) <= v268 {
															v287 = v250
														} else {
															v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
															if v272 == int32(0) {
															} else {
																v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v276 == int32(0) {
																} else {
																	v280 = F_malloc_usable_size(m, v272)
																	mBase = m.M
																	v283 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v280))
																}
															}
															F_dlfree(m, v272)
															mBase = m.M
															v287 = v250
														}
														m.G0 = v10 + int32(48)
														return v287
													}
												}
											}
										}
									} else {
										F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
										mBase = m.M
										v129 = m.ExcPending
										if v129 != 0 {
											v132 = int32(m.ExcTag)
											v133 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
											mBase = m.M
											v139 = m.ExcPending
											if v139 != 0 {
											} else {
												{
													m.ExcTag = uint32(v132)
													m.ExcVals[0] = uint64(v133)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v129 = m.ExcPending
									if v129 != 0 {
										v132 = int32(m.ExcTag)
										v133 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
										} else {
											{
												m.ExcTag = uint32(v132)
												m.ExcVals[0] = uint64(v133)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							}
						} else {
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462596, 0, 4)))
							v116 = v114 - int32(1)
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
							if base.Ui32(v116) < base.Ui32((v117-v118)>>(uint(int32(2))%32)) {
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v116<<(uint(int32(2))%32))), 0, 4)))
								if v126 != 0 {
									v143 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
									mBase = m.M
									v144 = m.ExcPending
									if v144 != 0 {
										return int32(0)
									} else {
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 4)))
										m.T0[v146].(func(*base.Module, int32, int32))(m, v10, v126)
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
											v155 = v10
											v156 = int32(m.ExcTag)
											v157 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											if v155 != v10 {
												v166 = v155 - int32(12)
												for {
													v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
													if v172 < int32(0) {
														v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
														v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
														if v178 == int32(0) {
														} else {
															v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v182 == int32(0) {
															} else {
																v186 = F_malloc_usable_size(m, v178)
																mBase = m.M
																v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
															}
														}
														F_dlfree(m, v178)
														mBase = m.M
													} else {
													}
													if v166 != v10 {
														v166 = v166 - int32(12)
														continue
													} else {
														break
													}
													break
												}
											} else {
											}
											{
												m.ExcTag = uint32(v156)
												m.ExcVals[0] = uint64(v157)
												m.ExcPending = 1
											}
											return int32(0)
										} else {
											v150 = v10 | int32(12)
											v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
											v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 28, 4)))
											m.T0[v152].(func(*base.Module, int32, int32))(m, v150, v126)
											mBase = m.M
											v154 = m.ExcPending
											if v154 != 0 {
												v155 = v150
												v156 = int32(m.ExcTag)
												v157 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												if v155 != v10 {
													v166 = v155 - int32(12)
													for {
														v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
														if v172 < int32(0) {
															v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
															v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
															if v178 == int32(0) {
															} else {
																v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v182 == int32(0) {
																} else {
																	v186 = F_malloc_usable_size(m, v178)
																	mBase = m.M
																	v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																}
															}
															F_dlfree(m, v178)
															mBase = m.M
														} else {
														}
														if v166 != v10 {
															v166 = v166 - int32(12)
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												{
													m.ExcTag = uint32(v156)
													m.ExcVals[0] = uint64(v157)
													m.ExcPending = 1
												}
												return int32(0)
											} else {
												v207 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(36), l2, v10, v10+int32(24), v69, l4, int32(1))
												mBase = m.M
												v208 = m.ExcPending
												if v208 != 0 {
													v209 = int32(m.ExcTag)
													v210 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
													if v213 < int32(0) {
														v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
														v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
														if v217 == int32(0) {
														} else {
															v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v221 == int32(0) {
															} else {
																v225 = F_malloc_usable_size(m, v217)
																mBase = m.M
																v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
															}
														}
														F_dlfree(m, v217)
														mBase = m.M
													} else {
													}
													v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
													if v230 < int32(0) {
														v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
														v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
														if v234 == int32(0) {
														} else {
															v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v238 == int32(0) {
															} else {
																v242 = F_malloc_usable_size(m, v234)
																mBase = m.M
																v245 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v242))
															}
														}
														F_dlfree(m, v234)
														mBase = m.M
													} else {
													}
													{
														m.ExcTag = uint32(v209)
														m.ExcVals[0] = uint64(v210)
														m.ExcPending = 1
													}
													return int32(0)
												} else {
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(v207 == v10))
													v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
													v251 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
													if v251 < int32(0) {
														v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
														v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
														if v255 == int32(0) {
														} else {
															v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v259 == int32(0) {
															} else {
																v263 = F_malloc_usable_size(m, v255)
																mBase = m.M
																v266 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v263))
															}
														}
														F_dlfree(m, v255)
														mBase = m.M
													} else {
													}
													v268 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
													if int32(0) <= v268 {
														v287 = v250
													} else {
														v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
														v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
														if v272 == int32(0) {
														} else {
															v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v276 == int32(0) {
															} else {
																v280 = F_malloc_usable_size(m, v272)
																mBase = m.M
																v283 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v280))
															}
														}
														F_dlfree(m, v272)
														mBase = m.M
														v287 = v250
													}
													m.G0 = v10 + int32(48)
													return v287
												}
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v129 = m.ExcPending
									if v129 != 0 {
										v132 = int32(m.ExcTag)
										v133 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
										} else {
											{
												m.ExcTag = uint32(v132)
												m.ExcVals[0] = uint64(v133)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							} else {
								F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
								mBase = m.M
								v129 = m.ExcPending
								if v129 != 0 {
									v132 = int32(m.ExcTag)
									v133 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
									} else {
										{
											m.ExcTag = uint32(v132)
											m.ExcVals[0] = uint64(v133)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						v75 = int32(m.ExcTag)
						v76 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v81 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
						} else {
							{
								m.ExcTag = uint32(v75)
								m.ExcVals[0] = uint64(v76)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					v75 = int32(m.ExcTag)
					v76 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v81 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
					} else {
						{
							m.ExcTag = uint32(v75)
							m.ExcVals[0] = uint64(v76)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_getES4_S4_RNS_8ios_baseERjRy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedIyEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedIjEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v429 int32
	_ = v429
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v457 int32
	_ = v457
	var v464 int32
	_ = v464
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v533 int32
	_ = v533
	var v534 int64
	_ = v534
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v552 int64
	_ = v552
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v569 int64
	_ = v569
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v595 int32
	_ = v595
	var v598 int64
	_ = v598
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v615 int64
	_ = v615
	v13 = m.G0
	v15 = v13 - int32(320)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v19 = v17 & int32(74)
	switch v19 {
	case 0:
		goto L4
	case 1, 2, 3, 4, 5, 6, 7:
		goto L2
	case 8:
		goto L5
	default:
		goto L3
	}
L1:
	;
	v29 = F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_(m, l0, l3, v15+int32(208))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v26 = int32(10)
	goto L1
L3:
	;
	if v19 == int32(64) {
		v26 = int32(8)
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v26 = int32(0)
	goto L1
L5:
	;
	v26 = int32(16)
	goto L1
L6:
	;
	goto L2
L7:
	;
	return int32(0)
L8:
	;
	F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw(m, v15+int32(196), l3, v15+int32(316))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(192))), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 8))) = int64(0)
	goto L14
L10:
	;
	v583 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v583 < int32(0) {
		goto L192
	} else {
		goto L193
	}
L11:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v578 | int32(2)
	goto L10
L12:
	;
	if base.B2i32(v573 == int32(-1))^v510 != 0 {
		goto L10
	} else {
		goto L191
	}
L13:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 4)))
	v573 = v572
	goto L12
L14:
	;
	v49 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(184), int32(10), int32(0))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v533 = int32(m.ExcTag)
	v534 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v537 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v537 < int32(0) {
		goto L177
	} else {
		goto L178
	}
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	v54 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v54 < int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v57 = v51
	goto L20
L19:
	;
	v57 = v15 + int32(184)
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v15 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(0)
	v65 = l1
	v66 = l2
	v67 = v57
	goto L21
L21:
	;
	if v65 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 4)))
	v320 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	if v320 < int32(0) {
		goto L122
	} else {
		goto L123
	}
L23:
	;
	if v66 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L24:
	;
	v93 = int32(1)
	v94 = int32(0)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	if v81 == v82 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v91 = base.B2i32(v89 == int32(-1))
	if v89 == int32(-1) {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 36, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32) int32)(m, v65)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L16
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v89 = v88
	goto L27
L31:
	;
	v89 = v86
	goto L27
L32:
	;
	v92 = int32(0)
	goto L34
L33:
	;
	v92 = v65
	goto L34
L34:
	;
	v93 = v91
	v94 = v92
	goto L23
L35:
	;
	goto L22
L36:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
	v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v118 < int32(0) {
		goto L50
	} else {
		goto L51
	}
L37:
	;
	v97 = int32(0)
	if v93 == v97 {
		v114 = v97
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4)))
	if v101 == v102 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v314 = v97
	v315 = v67
	goto L35
L41:
	;
	v111 = base.B2i32(v109 == int32(-1))
	if v109 == int32(-1) {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 36, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v66)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L16
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v109 = v108
	goto L41
L45:
	;
	v109 = v106
	goto L41
L46:
	;
	v112 = int32(0)
	goto L48
L47:
	;
	v112 = v66
	goto L48
L48:
	;
	if v93 == v111 {
		v314 = v112
		v315 = v67
		goto L35
	} else {
		goto L49
	}
L49:
	;
	v114 = v112
	goto L36
L50:
	;
	v121 = v117
	goto L52
L51:
	;
	v121 = v118
	goto L52
L52:
	;
	if v116 == v67+v121 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	if int32(0) < v121 {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v188 = v67
	goto L55
L55:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16, 4)))
	if v191 == v192 {
		goto L84
	} else {
		goto L85
	}
L56:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
	v151 = v147&int32(2147483647) - int32(1)
	v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	v155 = base.B2i32(v153 < int32(0))
	if v153 < int32(0) {
		goto L66
	} else {
		goto L67
	}
L57:
	;
	v129 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(184), v121, int32(0))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L16
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v132 = v121 << (uint(int32(1)) % 32)
	if v118 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L56
L61:
	;
	v144 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+v132)), 0, 1))) = uint8(v144)
	goto L56
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4))) = v132
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	v142 = v136
	goto L61
L63:
	;
	goto L64
L64:
	;
	v138 = v132 & int32(126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))) = uint8(v138)
	v142 = v15 + int32(184)
	goto L61
L65:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	v181 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v181 < int32(0) {
		goto L80
	} else {
		goto L81
	}
L66:
	;
	v156 = v151
	goto L68
L67:
	;
	v156 = int32(10)
	goto L68
L68:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
	if v153 < int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v158 = v157
	goto L71
L70:
	;
	v158 = v153
	goto L71
L71:
	;
	if base.Ui32(v158) < base.Ui32(v156) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v164 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(184), v156-v158, int32(0))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L16
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	if v153 < int32(0) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L65
L76:
	;
	v176 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v156)), 0, 1))) = uint8(v176)
	goto L65
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4))) = v151
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	v174 = v169
	goto L76
L78:
	;
	goto L79
L79:
	;
	v170 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))) = uint8(v170)
	v174 = v15 + int32(184)
	goto L76
L80:
	;
	v184 = v178
	goto L82
L81:
	;
	v184 = v15 + int32(184)
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4))) = v184 + v121
	v188 = v184
	goto L55
L83:
	;
	v201 = v15 + int32(180)
	v203 = v15 + int32(8)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 316, 4)))
	v206 = v15 + int32(196)
	v210 = v15 + int32(12)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	if v212 != v188 {
		goto L90
	} else {
		goto L91
	}
L84:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 36, 4)))
	v196 = m.T0[v195].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L16
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v199 = v198
	goto L83
L87:
	;
	v199 = v196
	goto L83
L88:
	;
	if v302 != 0 {
		v314 = v114
		v315 = v188
		goto L35
	} else {
		goto L116
	}
L89:
	;
	v296 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v296
	v302 = v296
	goto L88
L90:
	;
	if v199 != v204 {
		goto L97
	} else {
		goto L98
	}
L91:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 96, 4)))
	if v214 == v199 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v220 = int32(43)
	goto L94
L93:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 100, 4)))
	if v199 != v217 {
		goto L90
	} else {
		goto L95
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v212 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v220)
	goto L89
L95:
	;
	v220 = int32(45)
	goto L94
L96:
	;
	v302 = v292
	goto L88
L97:
	;
	v244 = int32(-1)
	v246 = F_wmemchr(m, v29, v199, int32(26))
	mBase = m.M
	if v246 != 0 {
		goto L104
	} else {
		goto L105
	}
L98:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	v227 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 11, 1))))
	if v227 < int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v230 = v226
	goto L101
L100:
	;
	v230 = v227
	goto L101
L101:
	;
	if v230 == int32(0) {
		goto L97
	} else {
		goto L102
	}
L102:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	if int32(159) < v234-(v15+int32(16)) {
		v292 = int32(0)
		goto L96
	} else {
		goto L103
	}
L103:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4))) = v234 + int32(4)
	goto L89
L104:
	;
	v249 = v246
	goto L106
L105:
	;
	v249 = v29 + int32(104)
	goto L106
L106:
	;
	v252 = (v249 - v29) >> (uint(int32(2)) % 32)
	if int32(23) < v252 {
		v292 = v244
		goto L96
	} else {
		goto L107
	}
L107:
	;
	switch v26 - int32(8) {
	case 0, 2:
		goto L109
	default:
		goto L108
	case 8:
		goto L110
	}
L108:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	v279 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v278 + v279
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+int32(16499664))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))) = uint8(v284)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v286 + v279
	v292 = int32(0)
	goto L96
L109:
	;
	if v26 <= v252 {
		v292 = v244
		goto L96
	} else {
		goto L115
	}
L110:
	;
	if v252 < int32(22) {
		goto L108
	} else {
		goto L111
	}
L111:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	if v259 == v188 {
		v292 = v244
		goto L96
	} else {
		goto L112
	}
L112:
	;
	if int32(2) < v259-v188 {
		v292 = v244
		goto L96
	} else {
		goto L113
	}
L113:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259-int32(1))), 0, 1))))
	if v266 != int32(48) {
		v292 = v244
		goto L96
	} else {
		goto L114
	}
L114:
	;
	v269 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v269
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v259 + int32(1)
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 16499664, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))) = uint8(v274)
	v302 = v269
	goto L88
L115:
	;
	goto L108
L116:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16, 4)))
	if v303 == v304 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 40, 4)))
	v308 = m.T0[v307].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L16
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4))) = v303 + int32(4)
	v65 = v94
	v66 = v114
	v67 = v188
	goto L21
L120:
	;
	v65 = v94
	v66 = v114
	v67 = v188
	goto L21
L121:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4)))
	v339 = F__ZNSt3__227__num_get_unsigned_integralB8ne200100IjEET_PKcS3_Rji(m, v315, v338, l4, v26)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L16
	} else {
		goto L127
	}
L122:
	;
	v323 = v319
	goto L124
L123:
	;
	v323 = v320
	goto L124
L124:
	;
	if v323 == int32(0) {
		goto L121
	} else {
		goto L125
	}
L125:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if int32(159) < v326-(v15+int32(16)) {
		goto L121
	} else {
		goto L126
	}
L126:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))) = v332
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v326 + int32(4)
	goto L121
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v339
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v343-(v15+int32(16)) < int32(5) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	if v94 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L129:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 4)))
	v350 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	if v350 < int32(0) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v353 = v349
	goto L132
L131:
	;
	v353 = v350
	goto L132
L132:
	;
	if v353 == int32(0) {
		goto L128
	} else {
		goto L133
	}
L133:
	;
	v357 = v343 - int32(4)
	if v15+int32(16) == v343 {
		v388 = v350
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 4)))
	v405 = base.B2i32(base.I32_extend8_s(v388) < int32(0))
	if base.I32_extend8_s(v388) < int32(0) {
		goto L140
	} else {
		goto L141
	}
L135:
	;
	if base.Ui32(v357) <= base.Ui32(v15+int32(16)) {
		v388 = v350
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v366 = v357
	v369 = v15 + int32(16)
	goto L137
L137:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4))) = v379
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v378
	v382 = int32(4)
	v383 = v369 + v382
	v385 = v366 - v382
	if base.Ui32(v383) < base.Ui32(v385) {
		v366 = v385
		v369 = v383
		goto L137
	} else {
		goto L139
	}
L138:
	;
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	v388 = v387
	goto L134
L139:
	;
	goto L138
L140:
	;
	v406 = v400
	goto L142
L141:
	;
	v406 = v15 + int32(196)
	goto L142
L142:
	;
	if base.Ui32(v15+int32(16)) < base.Ui32(v357) {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	goto L128
L144:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 4)))
	if base.I32_extend8_s(v388) < int32(0) {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	v448 = v406
	goto L146
L146:
	;
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 1))))
	if base.Ui32(int32(125)) < base.Ui32((v457-int32(1))&int32(255)) {
		goto L128
	} else {
		goto L157
	}
L147:
	;
	v413 = v410
	goto L149
L148:
	;
	v413 = v388 & int32(255)
	goto L149
L149:
	;
	v417 = v15 + int32(16)
	v420 = v406
	goto L150
L150:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 1))))
	if base.Ui32((v429-int32(1))&int32(255)) <= base.Ui32(int32(125)) {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v448 = v441
	goto L146
L152:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
	if v436 != v429 {
		goto L143
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	v441 = v420 + base.B2i32(int32(1) < v406+v413-v420)
	v443 = v417 + int32(4)
	if base.Ui32(v443) < base.Ui32(v357) {
		v417 = v443
		v420 = v441
		goto L150
	} else {
		goto L156
	}
L155:
	;
	goto L154
L156:
	;
	goto L151
L157:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	if base.Ui32(v464-int32(1)) < base.Ui32(v457) {
		goto L128
	} else {
		goto L158
	}
L158:
	;
	goto L143
L159:
	;
	if v314 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L160:
	;
	v510 = int32(1)
	v511 = int32(0)
	goto L159
L161:
	;
	goto L162
L162:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16, 4)))
	if v498 == v499 {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	v508 = base.B2i32(v506 == int32(-1))
	if v506 == int32(-1) {
		goto L168
	} else {
		goto L169
	}
L164:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 36, 4)))
	v503 = m.T0[v502].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L16
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4)))
	v506 = v505
	goto L163
L167:
	;
	v506 = v503
	goto L163
L168:
	;
	v509 = int32(0)
	goto L170
L169:
	;
	v509 = v94
	goto L170
L170:
	;
	v510 = v508
	v511 = v509
	goto L159
L171:
	;
	if v510 != 0 {
		goto L11
	} else {
		goto L174
	}
L172:
	;
	goto L173
L173:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 12, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 16, 4)))
	if v514 != v515 {
		goto L13
	} else {
		goto L175
	}
L174:
	;
	goto L10
L175:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 36, 4)))
	v519 = m.T0[v518].(func(*base.Module, int32) int32)(m, v314)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L16
	} else {
		goto L176
	}
L176:
	;
	v573 = v519
	goto L12
L177:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	if v541 == int32(0) {
		goto L181
	} else {
		goto L182
	}
L178:
	;
	goto L179
L179:
	;
	v554 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	if v554 < int32(0) {
		goto L184
	} else {
		goto L185
	}
L180:
	;
	goto L179
L181:
	;
	F_dlfree(m, v541)
	mBase = m.M
	goto L180
L182:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v545 == int32(0) {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v549 = F_malloc_usable_size(m, v541)
	mBase = m.M
	v552 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v549))
	goto L181
L184:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 4)))
	if v558 == int32(0) {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	goto L186
L186:
	;
	{
		m.ExcTag = uint32(v533)
		m.ExcVals[0] = uint64(v534)
		m.ExcPending = 1
	}
	goto L7
L187:
	;
	goto L186
L188:
	;
	F_dlfree(m, v558)
	mBase = m.M
	goto L187
L189:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v562 == int32(0) {
		goto L188
	} else {
		goto L190
	}
L190:
	;
	v566 = F_malloc_usable_size(m, v558)
	mBase = m.M
	v569 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v566))
	goto L188
L191:
	;
	goto L11
L192:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	if v587 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L193:
	;
	goto L194
L194:
	;
	v600 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	if v600 < int32(0) {
		goto L199
	} else {
		goto L200
	}
L195:
	;
	goto L194
L196:
	;
	F_dlfree(m, v587)
	mBase = m.M
	goto L195
L197:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v591 == int32(0) {
		goto L196
	} else {
		goto L198
	}
L198:
	;
	v595 = F_malloc_usable_size(m, v587)
	mBase = m.M
	v598 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v595))
	goto L196
L199:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4)))
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 4)))
	if v604 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L200:
	;
	goto L201
L201:
	;
	m.G0 = v15 + int32(320)
	return v511
L202:
	;
	goto L201
L203:
	;
	F_dlfree(m, v604)
	mBase = m.M
	goto L202
L204:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v608 == int32(0) {
		goto L203
	} else {
		goto L205
	}
L205:
	;
	v612 = F_malloc_usable_size(m, v604)
	mBase = m.M
	v615 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v612))
	goto L203
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedIyEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v339 int64
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v429 int32
	_ = v429
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v457 int32
	_ = v457
	var v464 int32
	_ = v464
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v533 int32
	_ = v533
	var v534 int64
	_ = v534
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v552 int64
	_ = v552
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v569 int64
	_ = v569
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v595 int32
	_ = v595
	var v598 int64
	_ = v598
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v615 int64
	_ = v615
	v13 = m.G0
	v15 = v13 - int32(320)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v19 = v17 & int32(74)
	switch v19 {
	case 0:
		goto L4
	case 1, 2, 3, 4, 5, 6, 7:
		goto L2
	case 8:
		goto L5
	default:
		goto L3
	}
L1:
	;
	v29 = F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_(m, l0, l3, v15+int32(208))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v26 = int32(10)
	goto L1
L3:
	;
	if v19 == int32(64) {
		v26 = int32(8)
		goto L1
	} else {
		goto L6
	}
L4:
	;
	v26 = int32(0)
	goto L1
L5:
	;
	v26 = int32(16)
	goto L1
L6:
	;
	goto L2
L7:
	;
	return int32(0)
L8:
	;
	F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw(m, v15+int32(196), l3, v15+int32(316))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(192))), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 8))) = int64(0)
	goto L14
L10:
	;
	v583 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v583 < int32(0) {
		goto L192
	} else {
		goto L193
	}
L11:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v578 | int32(2)
	goto L10
L12:
	;
	if base.B2i32(v573 == int32(-1))^v510 != 0 {
		goto L10
	} else {
		goto L191
	}
L13:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 4)))
	v573 = v572
	goto L12
L14:
	;
	v49 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(184), int32(10), int32(0))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v533 = int32(m.ExcTag)
	v534 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v537 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v537 < int32(0) {
		goto L177
	} else {
		goto L178
	}
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	v54 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v54 < int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v57 = v51
	goto L20
L19:
	;
	v57 = v15 + int32(184)
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v15 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(0)
	v65 = l1
	v66 = l2
	v67 = v57
	goto L21
L21:
	;
	if v65 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 4)))
	v320 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	if v320 < int32(0) {
		goto L122
	} else {
		goto L123
	}
L23:
	;
	if v66 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L24:
	;
	v93 = int32(1)
	v94 = int32(0)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	if v81 == v82 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v91 = base.B2i32(v89 == int32(-1))
	if v89 == int32(-1) {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 36, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32) int32)(m, v65)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L16
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v89 = v88
	goto L27
L31:
	;
	v89 = v86
	goto L27
L32:
	;
	v92 = int32(0)
	goto L34
L33:
	;
	v92 = v65
	goto L34
L34:
	;
	v93 = v91
	v94 = v92
	goto L23
L35:
	;
	goto L22
L36:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
	v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v118 < int32(0) {
		goto L50
	} else {
		goto L51
	}
L37:
	;
	v97 = int32(0)
	if v93 == v97 {
		v114 = v97
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4)))
	if v101 == v102 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v314 = v97
	v315 = v67
	goto L35
L41:
	;
	v111 = base.B2i32(v109 == int32(-1))
	if v109 == int32(-1) {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 36, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v66)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L16
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v109 = v108
	goto L41
L45:
	;
	v109 = v106
	goto L41
L46:
	;
	v112 = int32(0)
	goto L48
L47:
	;
	v112 = v66
	goto L48
L48:
	;
	if v93 == v111 {
		v314 = v112
		v315 = v67
		goto L35
	} else {
		goto L49
	}
L49:
	;
	v114 = v112
	goto L36
L50:
	;
	v121 = v117
	goto L52
L51:
	;
	v121 = v118
	goto L52
L52:
	;
	if v116 == v67+v121 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	if int32(0) < v121 {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v188 = v67
	goto L55
L55:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16, 4)))
	if v191 == v192 {
		goto L84
	} else {
		goto L85
	}
L56:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
	v151 = v147&int32(2147483647) - int32(1)
	v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	v155 = base.B2i32(v153 < int32(0))
	if v153 < int32(0) {
		goto L66
	} else {
		goto L67
	}
L57:
	;
	v129 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(184), v121, int32(0))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L16
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v132 = v121 << (uint(int32(1)) % 32)
	if v118 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L56
L61:
	;
	v144 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+v132)), 0, 1))) = uint8(v144)
	goto L56
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4))) = v132
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	v142 = v136
	goto L61
L63:
	;
	goto L64
L64:
	;
	v138 = v132 & int32(126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))) = uint8(v138)
	v142 = v15 + int32(184)
	goto L61
L65:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	v181 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))))
	if v181 < int32(0) {
		goto L80
	} else {
		goto L81
	}
L66:
	;
	v156 = v151
	goto L68
L67:
	;
	v156 = int32(10)
	goto L68
L68:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4)))
	if v153 < int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v158 = v157
	goto L71
L70:
	;
	v158 = v153
	goto L71
L71:
	;
	if base.Ui32(v158) < base.Ui32(v156) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v164 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(184), v156-v158, int32(0))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L16
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	if v153 < int32(0) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L65
L76:
	;
	v176 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+v156)), 0, 1))) = uint8(v176)
	goto L65
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 188, 4))) = v151
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	v174 = v169
	goto L76
L78:
	;
	goto L79
L79:
	;
	v170 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 195, 1))) = uint8(v170)
	v174 = v15 + int32(184)
	goto L76
L80:
	;
	v184 = v178
	goto L82
L81:
	;
	v184 = v15 + int32(184)
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4))) = v184 + v121
	v188 = v184
	goto L55
L83:
	;
	v201 = v15 + int32(180)
	v203 = v15 + int32(8)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 316, 4)))
	v206 = v15 + int32(196)
	v210 = v15 + int32(12)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	if v212 != v188 {
		goto L90
	} else {
		goto L91
	}
L84:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 36, 4)))
	v196 = m.T0[v195].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L16
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v199 = v198
	goto L83
L87:
	;
	v199 = v196
	goto L83
L88:
	;
	if v302 != 0 {
		v314 = v114
		v315 = v188
		goto L35
	} else {
		goto L116
	}
L89:
	;
	v296 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v296
	v302 = v296
	goto L88
L90:
	;
	if v199 != v204 {
		goto L97
	} else {
		goto L98
	}
L91:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 96, 4)))
	if v214 == v199 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v220 = int32(43)
	goto L94
L93:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 100, 4)))
	if v199 != v217 {
		goto L90
	} else {
		goto L95
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v212 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v220)
	goto L89
L95:
	;
	v220 = int32(45)
	goto L94
L96:
	;
	v302 = v292
	goto L88
L97:
	;
	v244 = int32(-1)
	v246 = F_wmemchr(m, v29, v199, int32(26))
	mBase = m.M
	if v246 != 0 {
		goto L104
	} else {
		goto L105
	}
L98:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	v227 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 11, 1))))
	if v227 < int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v230 = v226
	goto L101
L100:
	;
	v230 = v227
	goto L101
L101:
	;
	if v230 == int32(0) {
		goto L97
	} else {
		goto L102
	}
L102:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	if int32(159) < v234-(v15+int32(16)) {
		v292 = int32(0)
		goto L96
	} else {
		goto L103
	}
L103:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4))) = v234 + int32(4)
	goto L89
L104:
	;
	v249 = v246
	goto L106
L105:
	;
	v249 = v29 + int32(104)
	goto L106
L106:
	;
	v252 = (v249 - v29) >> (uint(int32(2)) % 32)
	if int32(23) < v252 {
		v292 = v244
		goto L96
	} else {
		goto L107
	}
L107:
	;
	switch v26 - int32(8) {
	case 0, 2:
		goto L109
	default:
		goto L108
	case 8:
		goto L110
	}
L108:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	v279 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v278 + v279
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+int32(16499664))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))) = uint8(v284)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v286 + v279
	v292 = int32(0)
	goto L96
L109:
	;
	if v26 <= v252 {
		v292 = v244
		goto L96
	} else {
		goto L115
	}
L110:
	;
	if v252 < int32(22) {
		goto L108
	} else {
		goto L111
	}
L111:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	if v259 == v188 {
		v292 = v244
		goto L96
	} else {
		goto L112
	}
L112:
	;
	if int32(2) < v259-v188 {
		v292 = v244
		goto L96
	} else {
		goto L113
	}
L113:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259-int32(1))), 0, 1))))
	if v266 != int32(48) {
		v292 = v244
		goto L96
	} else {
		goto L114
	}
L114:
	;
	v269 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v269
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v259 + int32(1)
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 16499664, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))) = uint8(v274)
	v302 = v269
	goto L88
L115:
	;
	goto L108
L116:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16, 4)))
	if v303 == v304 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 40, 4)))
	v308 = m.T0[v307].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L16
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4))) = v303 + int32(4)
	v65 = v94
	v66 = v114
	v67 = v188
	goto L21
L120:
	;
	v65 = v94
	v66 = v114
	v67 = v188
	goto L21
L121:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4)))
	v339 = F__ZNSt3__227__num_get_unsigned_integralB8ne200100IyEET_PKcS3_Rji(m, v315, v338, l4, v26)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L16
	} else {
		goto L127
	}
L122:
	;
	v323 = v319
	goto L124
L123:
	;
	v323 = v320
	goto L124
L124:
	;
	if v323 == int32(0) {
		goto L121
	} else {
		goto L125
	}
L125:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if int32(159) < v326-(v15+int32(16)) {
		goto L121
	} else {
		goto L126
	}
L126:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))) = v332
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v326 + int32(4)
	goto L121
L127:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v339
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v343-(v15+int32(16)) < int32(5) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	if v94 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L129:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 4)))
	v350 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	if v350 < int32(0) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v353 = v349
	goto L132
L131:
	;
	v353 = v350
	goto L132
L132:
	;
	if v353 == int32(0) {
		goto L128
	} else {
		goto L133
	}
L133:
	;
	v357 = v343 - int32(4)
	if v15+int32(16) == v343 {
		v388 = v350
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 4)))
	v405 = base.B2i32(base.I32_extend8_s(v388) < int32(0))
	if base.I32_extend8_s(v388) < int32(0) {
		goto L140
	} else {
		goto L141
	}
L135:
	;
	if base.Ui32(v357) <= base.Ui32(v15+int32(16)) {
		v388 = v350
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v366 = v357
	v369 = v15 + int32(16)
	goto L137
L137:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4))) = v379
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v378
	v382 = int32(4)
	v383 = v369 + v382
	v385 = v366 - v382
	if base.Ui32(v383) < base.Ui32(v385) {
		v366 = v385
		v369 = v383
		goto L137
	} else {
		goto L139
	}
L138:
	;
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	v388 = v387
	goto L134
L139:
	;
	goto L138
L140:
	;
	v406 = v400
	goto L142
L141:
	;
	v406 = v15 + int32(196)
	goto L142
L142:
	;
	if base.Ui32(v15+int32(16)) < base.Ui32(v357) {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	goto L128
L144:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 200, 4)))
	if base.I32_extend8_s(v388) < int32(0) {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	v448 = v406
	goto L146
L146:
	;
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 1))))
	if base.Ui32(int32(125)) < base.Ui32((v457-int32(1))&int32(255)) {
		goto L128
	} else {
		goto L157
	}
L147:
	;
	v413 = v410
	goto L149
L148:
	;
	v413 = v388 & int32(255)
	goto L149
L149:
	;
	v417 = v15 + int32(16)
	v420 = v406
	goto L150
L150:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 1))))
	if base.Ui32((v429-int32(1))&int32(255)) <= base.Ui32(int32(125)) {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v448 = v441
	goto L146
L152:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
	if v436 != v429 {
		goto L143
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	v441 = v420 + base.B2i32(int32(1) < v406+v413-v420)
	v443 = v417 + int32(4)
	if base.Ui32(v443) < base.Ui32(v357) {
		v417 = v443
		v420 = v441
		goto L150
	} else {
		goto L156
	}
L155:
	;
	goto L154
L156:
	;
	goto L151
L157:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	if base.Ui32(v464-int32(1)) < base.Ui32(v457) {
		goto L128
	} else {
		goto L158
	}
L158:
	;
	goto L143
L159:
	;
	if v314 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L160:
	;
	v510 = int32(1)
	v511 = int32(0)
	goto L159
L161:
	;
	goto L162
L162:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16, 4)))
	if v498 == v499 {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	v508 = base.B2i32(v506 == int32(-1))
	if v506 == int32(-1) {
		goto L168
	} else {
		goto L169
	}
L164:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 36, 4)))
	v503 = m.T0[v502].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L16
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4)))
	v506 = v505
	goto L163
L167:
	;
	v506 = v503
	goto L163
L168:
	;
	v509 = int32(0)
	goto L170
L169:
	;
	v509 = v94
	goto L170
L170:
	;
	v510 = v508
	v511 = v509
	goto L159
L171:
	;
	if v510 != 0 {
		goto L11
	} else {
		goto L174
	}
L172:
	;
	goto L173
L173:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 12, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 16, 4)))
	if v514 != v515 {
		goto L13
	} else {
		goto L175
	}
L174:
	;
	goto L10
L175:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 36, 4)))
	v519 = m.T0[v518].(func(*base.Module, int32) int32)(m, v314)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L16
	} else {
		goto L176
	}
L176:
	;
	v573 = v519
	goto L12
L177:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	if v541 == int32(0) {
		goto L181
	} else {
		goto L182
	}
L178:
	;
	goto L179
L179:
	;
	v554 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	if v554 < int32(0) {
		goto L184
	} else {
		goto L185
	}
L180:
	;
	goto L179
L181:
	;
	F_dlfree(m, v541)
	mBase = m.M
	goto L180
L182:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v545 == int32(0) {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v549 = F_malloc_usable_size(m, v541)
	mBase = m.M
	v552 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v549))
	goto L181
L184:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 4)))
	if v558 == int32(0) {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	goto L186
L186:
	;
	{
		m.ExcTag = uint32(v533)
		m.ExcVals[0] = uint64(v534)
		m.ExcPending = 1
	}
	goto L7
L187:
	;
	goto L186
L188:
	;
	F_dlfree(m, v558)
	mBase = m.M
	goto L187
L189:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v562 == int32(0) {
		goto L188
	} else {
		goto L190
	}
L190:
	;
	v566 = F_malloc_usable_size(m, v558)
	mBase = m.M
	v569 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v566))
	goto L188
L191:
	;
	goto L11
L192:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 192, 4)))
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 184, 4)))
	if v587 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L193:
	;
	goto L194
L194:
	;
	v600 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 207, 1))))
	if v600 < int32(0) {
		goto L199
	} else {
		goto L200
	}
L195:
	;
	goto L194
L196:
	;
	F_dlfree(m, v587)
	mBase = m.M
	goto L195
L197:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v591 == int32(0) {
		goto L196
	} else {
		goto L198
	}
L198:
	;
	v595 = F_malloc_usable_size(m, v587)
	mBase = m.M
	v598 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v595))
	goto L196
L199:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4)))
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 196, 4)))
	if v604 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L200:
	;
	goto L201
L201:
	;
	m.G0 = v15 + int32(320)
	return v511
L202:
	;
	goto L201
L203:
	;
	F_dlfree(m, v604)
	mBase = m.M
	goto L202
L204:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v608 == int32(0) {
		goto L203
	} else {
		goto L205
	}
L205:
	;
	v612 = F_malloc_usable_size(m, v604)
	mBase = m.M
	v615 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v612))
	goto L203
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_getES4_S4_RNS_8ios_baseERjRb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int64
	_ = v189
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int64
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v245 int64
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v266 int64
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v283 int64
	_ = v283
	var v287 int32
	_ = v287
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = l1
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if v13&int32(1) == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(-1)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, v10)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			switch v26 {
			case 0:
				v84 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v84)
				v287 = v22
			case 1:
				v27 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v27)
				v287 = v22
			default:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
				v31 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v31)
				v287 = v22
			}
			m.G0 = v10 + int32(48)
			return v287
		}
	} else {
		v37 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(32), l3+int32(28))
		mBase = m.M
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(27462528)
		v43 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462528), int32(0), 4)))))
		if v43 != int32(-1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v10 + int32(40)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v10
			F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462528), v10+int32(44), int32(6967))
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				v75 = int32(m.ExcTag)
				v76 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v81 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
				} else {
					{
						m.ExcTag = uint32(v75)
						m.ExcVals[0] = uint64(v76)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
				v59 = v57 - int32(1)
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
				if base.Ui32(v59) < base.Ui32((v60-v61)>>(uint(int32(2))%32)) {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v59<<(uint(int32(2))%32))), 0, 4)))
					if v69 != 0 {
						v88 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
						mBase = m.M
						v89 = m.ExcPending
						if v89 != 0 {
							return int32(0)
						} else {
							v94 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(32), l3+int32(28))
							mBase = m.M
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(27462600)
							v100 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462600), int32(0), 4)))))
							if v100 != int32(-1) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v10 + int32(40)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v10
								F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462600), v10+int32(44), int32(6967))
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									v132 = int32(m.ExcTag)
									v133 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
									} else {
										{
											m.ExcTag = uint32(v132)
											m.ExcVals[0] = uint64(v133)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462604, 0, 4)))
									v116 = v114 - int32(1)
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
									if base.Ui32(v116) < base.Ui32((v117-v118)>>(uint(int32(2))%32)) {
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v116<<(uint(int32(2))%32))), 0, 4)))
										if v126 != 0 {
											v143 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
											mBase = m.M
											v144 = m.ExcPending
											if v144 != 0 {
												return int32(0)
											} else {
												v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
												v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 4)))
												m.T0[v146].(func(*base.Module, int32, int32))(m, v10, v126)
												mBase = m.M
												v148 = m.ExcPending
												if v148 != 0 {
													v155 = v10
													v156 = int32(m.ExcTag)
													v157 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													if v155 != v10 {
														v166 = v155 - int32(12)
														for {
															v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
															if v172 < int32(0) {
																v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
																v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
																if v178 == int32(0) {
																} else {
																	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v182 == int32(0) {
																	} else {
																		v186 = F_malloc_usable_size(m, v178)
																		mBase = m.M
																		v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																	}
																}
																F_dlfree(m, v178)
																mBase = m.M
															} else {
															}
															if v166 != v10 {
																v166 = v166 - int32(12)
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													{
														m.ExcTag = uint32(v156)
														m.ExcVals[0] = uint64(v157)
														m.ExcPending = 1
													}
													return int32(0)
												} else {
													v150 = v10 | int32(12)
													v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
													v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 28, 4)))
													m.T0[v152].(func(*base.Module, int32, int32))(m, v150, v126)
													mBase = m.M
													v154 = m.ExcPending
													if v154 != 0 {
														v155 = v150
														v156 = int32(m.ExcTag)
														v157 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														if v155 != v10 {
															v166 = v155 - int32(12)
															for {
																v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
																if v172 < int32(0) {
																	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
																	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
																	if v178 == int32(0) {
																	} else {
																		v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																		if v182 == int32(0) {
																		} else {
																			v186 = F_malloc_usable_size(m, v178)
																			mBase = m.M
																			v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																		}
																	}
																	F_dlfree(m, v178)
																	mBase = m.M
																} else {
																}
																if v166 != v10 {
																	v166 = v166 - int32(12)
																	continue
																} else {
																	break
																}
																break
															}
														} else {
														}
														{
															m.ExcTag = uint32(v156)
															m.ExcVals[0] = uint64(v157)
															m.ExcPending = 1
														}
														return int32(0)
													} else {
														v207 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(36), l2, v10, v10+int32(24), v69, l4, int32(1))
														mBase = m.M
														v208 = m.ExcPending
														if v208 != 0 {
															v209 = int32(m.ExcTag)
															v210 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
															if v213 < int32(0) {
																v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
																v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
																if v217 == int32(0) {
																} else {
																	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v221 == int32(0) {
																	} else {
																		v225 = F_malloc_usable_size(m, v217)
																		mBase = m.M
																		v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
																	}
																}
																F_dlfree(m, v217)
																mBase = m.M
															} else {
															}
															v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
															if v230 < int32(0) {
																v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
																v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
																if v234 == int32(0) {
																} else {
																	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v238 == int32(0) {
																	} else {
																		v242 = F_malloc_usable_size(m, v234)
																		mBase = m.M
																		v245 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v242))
																	}
																}
																F_dlfree(m, v234)
																mBase = m.M
															} else {
															}
															{
																m.ExcTag = uint32(v209)
																m.ExcVals[0] = uint64(v210)
																m.ExcPending = 1
															}
															return int32(0)
														} else {
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(v207 == v10))
															v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
															v251 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
															if v251 < int32(0) {
																v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
																v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
																if v255 == int32(0) {
																} else {
																	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v259 == int32(0) {
																	} else {
																		v263 = F_malloc_usable_size(m, v255)
																		mBase = m.M
																		v266 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v263))
																	}
																}
																F_dlfree(m, v255)
																mBase = m.M
															} else {
															}
															v268 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
															if int32(0) <= v268 {
																v287 = v250
															} else {
																v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
																v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
																if v272 == int32(0) {
																} else {
																	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v276 == int32(0) {
																	} else {
																		v280 = F_malloc_usable_size(m, v272)
																		mBase = m.M
																		v283 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v280))
																	}
																}
																F_dlfree(m, v272)
																mBase = m.M
																v287 = v250
															}
															m.G0 = v10 + int32(48)
															return v287
														}
													}
												}
											}
										} else {
											F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
											mBase = m.M
											v129 = m.ExcPending
											if v129 != 0 {
												v132 = int32(m.ExcTag)
												v133 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
												mBase = m.M
												v139 = m.ExcPending
												if v139 != 0 {
												} else {
													{
														m.ExcTag = uint32(v132)
														m.ExcVals[0] = uint64(v133)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										}
									} else {
										F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
										mBase = m.M
										v129 = m.ExcPending
										if v129 != 0 {
											v132 = int32(m.ExcTag)
											v133 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
											mBase = m.M
											v139 = m.ExcPending
											if v139 != 0 {
											} else {
												{
													m.ExcTag = uint32(v132)
													m.ExcVals[0] = uint64(v133)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									}
								}
							} else {
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462604, 0, 4)))
								v116 = v114 - int32(1)
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
								if base.Ui32(v116) < base.Ui32((v117-v118)>>(uint(int32(2))%32)) {
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v116<<(uint(int32(2))%32))), 0, 4)))
									if v126 != 0 {
										v143 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											return int32(0)
										} else {
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 4)))
											m.T0[v146].(func(*base.Module, int32, int32))(m, v10, v126)
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
												v155 = v10
												v156 = int32(m.ExcTag)
												v157 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												if v155 != v10 {
													v166 = v155 - int32(12)
													for {
														v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
														if v172 < int32(0) {
															v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
															v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
															if v178 == int32(0) {
															} else {
																v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v182 == int32(0) {
																} else {
																	v186 = F_malloc_usable_size(m, v178)
																	mBase = m.M
																	v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																}
															}
															F_dlfree(m, v178)
															mBase = m.M
														} else {
														}
														if v166 != v10 {
															v166 = v166 - int32(12)
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												{
													m.ExcTag = uint32(v156)
													m.ExcVals[0] = uint64(v157)
													m.ExcPending = 1
												}
												return int32(0)
											} else {
												v150 = v10 | int32(12)
												v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
												v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 28, 4)))
												m.T0[v152].(func(*base.Module, int32, int32))(m, v150, v126)
												mBase = m.M
												v154 = m.ExcPending
												if v154 != 0 {
													v155 = v150
													v156 = int32(m.ExcTag)
													v157 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													if v155 != v10 {
														v166 = v155 - int32(12)
														for {
															v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
															if v172 < int32(0) {
																v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
																v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
																if v178 == int32(0) {
																} else {
																	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v182 == int32(0) {
																	} else {
																		v186 = F_malloc_usable_size(m, v178)
																		mBase = m.M
																		v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																	}
																}
																F_dlfree(m, v178)
																mBase = m.M
															} else {
															}
															if v166 != v10 {
																v166 = v166 - int32(12)
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													{
														m.ExcTag = uint32(v156)
														m.ExcVals[0] = uint64(v157)
														m.ExcPending = 1
													}
													return int32(0)
												} else {
													v207 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(36), l2, v10, v10+int32(24), v69, l4, int32(1))
													mBase = m.M
													v208 = m.ExcPending
													if v208 != 0 {
														v209 = int32(m.ExcTag)
														v210 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
														if v213 < int32(0) {
															v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
															v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															if v217 == int32(0) {
															} else {
																v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v221 == int32(0) {
																} else {
																	v225 = F_malloc_usable_size(m, v217)
																	mBase = m.M
																	v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
																}
															}
															F_dlfree(m, v217)
															mBase = m.M
														} else {
														}
														v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
														if v230 < int32(0) {
															v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
															if v234 == int32(0) {
															} else {
																v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v238 == int32(0) {
																} else {
																	v242 = F_malloc_usable_size(m, v234)
																	mBase = m.M
																	v245 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v242))
																}
															}
															F_dlfree(m, v234)
															mBase = m.M
														} else {
														}
														{
															m.ExcTag = uint32(v209)
															m.ExcVals[0] = uint64(v210)
															m.ExcPending = 1
														}
														return int32(0)
													} else {
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(v207 == v10))
														v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
														v251 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
														if v251 < int32(0) {
															v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
															v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															if v255 == int32(0) {
															} else {
																v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v259 == int32(0) {
																} else {
																	v263 = F_malloc_usable_size(m, v255)
																	mBase = m.M
																	v266 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v263))
																}
															}
															F_dlfree(m, v255)
															mBase = m.M
														} else {
														}
														v268 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
														if int32(0) <= v268 {
															v287 = v250
														} else {
															v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
															if v272 == int32(0) {
															} else {
																v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v276 == int32(0) {
																} else {
																	v280 = F_malloc_usable_size(m, v272)
																	mBase = m.M
																	v283 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v280))
																}
															}
															F_dlfree(m, v272)
															mBase = m.M
															v287 = v250
														}
														m.G0 = v10 + int32(48)
														return v287
													}
												}
											}
										}
									} else {
										F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
										mBase = m.M
										v129 = m.ExcPending
										if v129 != 0 {
											v132 = int32(m.ExcTag)
											v133 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
											mBase = m.M
											v139 = m.ExcPending
											if v139 != 0 {
											} else {
												{
													m.ExcTag = uint32(v132)
													m.ExcVals[0] = uint64(v133)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v129 = m.ExcPending
									if v129 != 0 {
										v132 = int32(m.ExcTag)
										v133 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
										} else {
											{
												m.ExcTag = uint32(v132)
												m.ExcVals[0] = uint64(v133)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							}
						}
					} else {
						F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							v75 = int32(m.ExcTag)
							v76 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v81 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
							} else {
								{
									m.ExcTag = uint32(v75)
									m.ExcVals[0] = uint64(v76)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						v75 = int32(m.ExcTag)
						v76 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v81 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
						} else {
							{
								m.ExcTag = uint32(v75)
								m.ExcVals[0] = uint64(v76)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		} else {
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
			v59 = v57 - int32(1)
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
			if base.Ui32(v59) < base.Ui32((v60-v61)>>(uint(int32(2))%32)) {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v59<<(uint(int32(2))%32))), 0, 4)))
				if v69 != 0 {
					v88 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
					mBase = m.M
					v89 = m.ExcPending
					if v89 != 0 {
						return int32(0)
					} else {
						v94 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(32), l3+int32(28))
						mBase = m.M
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(27462600)
						v100 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462600), int32(0), 4)))))
						if v100 != int32(-1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v10 + int32(40)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = v10
							F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462600), v10+int32(44), int32(6967))
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								v132 = int32(m.ExcTag)
								v133 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
								mBase = m.M
								v139 = m.ExcPending
								if v139 != 0 {
								} else {
									{
										m.ExcTag = uint32(v132)
										m.ExcVals[0] = uint64(v133)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462604, 0, 4)))
								v116 = v114 - int32(1)
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
								if base.Ui32(v116) < base.Ui32((v117-v118)>>(uint(int32(2))%32)) {
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v116<<(uint(int32(2))%32))), 0, 4)))
									if v126 != 0 {
										v143 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											return int32(0)
										} else {
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 4)))
											m.T0[v146].(func(*base.Module, int32, int32))(m, v10, v126)
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
												v155 = v10
												v156 = int32(m.ExcTag)
												v157 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												if v155 != v10 {
													v166 = v155 - int32(12)
													for {
														v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
														if v172 < int32(0) {
															v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
															v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
															if v178 == int32(0) {
															} else {
																v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v182 == int32(0) {
																} else {
																	v186 = F_malloc_usable_size(m, v178)
																	mBase = m.M
																	v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																}
															}
															F_dlfree(m, v178)
															mBase = m.M
														} else {
														}
														if v166 != v10 {
															v166 = v166 - int32(12)
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												{
													m.ExcTag = uint32(v156)
													m.ExcVals[0] = uint64(v157)
													m.ExcPending = 1
												}
												return int32(0)
											} else {
												v150 = v10 | int32(12)
												v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
												v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 28, 4)))
												m.T0[v152].(func(*base.Module, int32, int32))(m, v150, v126)
												mBase = m.M
												v154 = m.ExcPending
												if v154 != 0 {
													v155 = v150
													v156 = int32(m.ExcTag)
													v157 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													if v155 != v10 {
														v166 = v155 - int32(12)
														for {
															v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
															if v172 < int32(0) {
																v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
																v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
																if v178 == int32(0) {
																} else {
																	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v182 == int32(0) {
																	} else {
																		v186 = F_malloc_usable_size(m, v178)
																		mBase = m.M
																		v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																	}
																}
																F_dlfree(m, v178)
																mBase = m.M
															} else {
															}
															if v166 != v10 {
																v166 = v166 - int32(12)
																continue
															} else {
																break
															}
															break
														}
													} else {
													}
													{
														m.ExcTag = uint32(v156)
														m.ExcVals[0] = uint64(v157)
														m.ExcPending = 1
													}
													return int32(0)
												} else {
													v207 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(36), l2, v10, v10+int32(24), v69, l4, int32(1))
													mBase = m.M
													v208 = m.ExcPending
													if v208 != 0 {
														v209 = int32(m.ExcTag)
														v210 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
														if v213 < int32(0) {
															v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
															v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															if v217 == int32(0) {
															} else {
																v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v221 == int32(0) {
																} else {
																	v225 = F_malloc_usable_size(m, v217)
																	mBase = m.M
																	v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
																}
															}
															F_dlfree(m, v217)
															mBase = m.M
														} else {
														}
														v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
														if v230 < int32(0) {
															v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
															if v234 == int32(0) {
															} else {
																v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v238 == int32(0) {
																} else {
																	v242 = F_malloc_usable_size(m, v234)
																	mBase = m.M
																	v245 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v242))
																}
															}
															F_dlfree(m, v234)
															mBase = m.M
														} else {
														}
														{
															m.ExcTag = uint32(v209)
															m.ExcVals[0] = uint64(v210)
															m.ExcPending = 1
														}
														return int32(0)
													} else {
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(v207 == v10))
														v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
														v251 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
														if v251 < int32(0) {
															v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
															v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															if v255 == int32(0) {
															} else {
																v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v259 == int32(0) {
																} else {
																	v263 = F_malloc_usable_size(m, v255)
																	mBase = m.M
																	v266 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v263))
																}
															}
															F_dlfree(m, v255)
															mBase = m.M
														} else {
														}
														v268 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
														if int32(0) <= v268 {
															v287 = v250
														} else {
															v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
															if v272 == int32(0) {
															} else {
																v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v276 == int32(0) {
																} else {
																	v280 = F_malloc_usable_size(m, v272)
																	mBase = m.M
																	v283 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v280))
																}
															}
															F_dlfree(m, v272)
															mBase = m.M
															v287 = v250
														}
														m.G0 = v10 + int32(48)
														return v287
													}
												}
											}
										}
									} else {
										F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
										mBase = m.M
										v129 = m.ExcPending
										if v129 != 0 {
											v132 = int32(m.ExcTag)
											v133 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
											mBase = m.M
											v139 = m.ExcPending
											if v139 != 0 {
											} else {
												{
													m.ExcTag = uint32(v132)
													m.ExcVals[0] = uint64(v133)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v129 = m.ExcPending
									if v129 != 0 {
										v132 = int32(m.ExcTag)
										v133 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
										} else {
											{
												m.ExcTag = uint32(v132)
												m.ExcVals[0] = uint64(v133)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							}
						} else {
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462604, 0, 4)))
							v116 = v114 - int32(1)
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
							if base.Ui32(v116) < base.Ui32((v117-v118)>>(uint(int32(2))%32)) {
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v116<<(uint(int32(2))%32))), 0, 4)))
								if v126 != 0 {
									v143 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
									mBase = m.M
									v144 = m.ExcPending
									if v144 != 0 {
										return int32(0)
									} else {
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 4)))
										m.T0[v146].(func(*base.Module, int32, int32))(m, v10, v126)
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
											v155 = v10
											v156 = int32(m.ExcTag)
											v157 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											if v155 != v10 {
												v166 = v155 - int32(12)
												for {
													v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
													if v172 < int32(0) {
														v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
														v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
														if v178 == int32(0) {
														} else {
															v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v182 == int32(0) {
															} else {
																v186 = F_malloc_usable_size(m, v178)
																mBase = m.M
																v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
															}
														}
														F_dlfree(m, v178)
														mBase = m.M
													} else {
													}
													if v166 != v10 {
														v166 = v166 - int32(12)
														continue
													} else {
														break
													}
													break
												}
											} else {
											}
											{
												m.ExcTag = uint32(v156)
												m.ExcVals[0] = uint64(v157)
												m.ExcPending = 1
											}
											return int32(0)
										} else {
											v150 = v10 | int32(12)
											v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
											v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 28, 4)))
											m.T0[v152].(func(*base.Module, int32, int32))(m, v150, v126)
											mBase = m.M
											v154 = m.ExcPending
											if v154 != 0 {
												v155 = v150
												v156 = int32(m.ExcTag)
												v157 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												if v155 != v10 {
													v166 = v155 - int32(12)
													for {
														v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(11))), 0, 1))))
														if v172 < int32(0) {
															v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(8))), 0, 4)))
															v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
															if v178 == int32(0) {
															} else {
																v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v182 == int32(0) {
																} else {
																	v186 = F_malloc_usable_size(m, v178)
																	mBase = m.M
																	v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
																}
															}
															F_dlfree(m, v178)
															mBase = m.M
														} else {
														}
														if v166 != v10 {
															v166 = v166 - int32(12)
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												{
													m.ExcTag = uint32(v156)
													m.ExcVals[0] = uint64(v157)
													m.ExcPending = 1
												}
												return int32(0)
											} else {
												v207 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(36), l2, v10, v10+int32(24), v69, l4, int32(1))
												mBase = m.M
												v208 = m.ExcPending
												if v208 != 0 {
													v209 = int32(m.ExcTag)
													v210 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
													if v213 < int32(0) {
														v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
														v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
														if v217 == int32(0) {
														} else {
															v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v221 == int32(0) {
															} else {
																v225 = F_malloc_usable_size(m, v217)
																mBase = m.M
																v228 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v225))
															}
														}
														F_dlfree(m, v217)
														mBase = m.M
													} else {
													}
													v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
													if v230 < int32(0) {
														v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
														v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
														if v234 == int32(0) {
														} else {
															v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v238 == int32(0) {
															} else {
																v242 = F_malloc_usable_size(m, v234)
																mBase = m.M
																v245 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v242))
															}
														}
														F_dlfree(m, v234)
														mBase = m.M
													} else {
													}
													{
														m.ExcTag = uint32(v209)
														m.ExcVals[0] = uint64(v210)
														m.ExcPending = 1
													}
													return int32(0)
												} else {
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(v207 == v10))
													v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
													v251 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
													if v251 < int32(0) {
														v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
														v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
														if v255 == int32(0) {
														} else {
															v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v259 == int32(0) {
															} else {
																v263 = F_malloc_usable_size(m, v255)
																mBase = m.M
																v266 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v263))
															}
														}
														F_dlfree(m, v255)
														mBase = m.M
													} else {
													}
													v268 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
													if int32(0) <= v268 {
														v287 = v250
													} else {
														v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
														v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
														if v272 == int32(0) {
														} else {
															v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v276 == int32(0) {
															} else {
																v280 = F_malloc_usable_size(m, v272)
																mBase = m.M
																v283 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v280))
															}
														}
														F_dlfree(m, v272)
														mBase = m.M
														v287 = v250
													}
													m.G0 = v10 + int32(48)
													return v287
												}
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v129 = m.ExcPending
									if v129 != 0 {
										v132 = int32(m.ExcTag)
										v133 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
										} else {
											{
												m.ExcTag = uint32(v132)
												m.ExcVals[0] = uint64(v133)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							} else {
								F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
								mBase = m.M
								v129 = m.ExcPending
								if v129 != 0 {
									v132 = int32(m.ExcTag)
									v133 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v138 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
									} else {
										{
											m.ExcTag = uint32(v132)
											m.ExcVals[0] = uint64(v133)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						v75 = int32(m.ExcTag)
						v76 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v81 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
						} else {
							{
								m.ExcTag = uint32(v75)
								m.ExcVals[0] = uint64(v76)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					v75 = int32(m.ExcTag)
					v76 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v81 = F__ZNSt3__26localeD1Ev(m, v10+int32(32))
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
					} else {
						{
							m.ExcTag = uint32(v75)
							m.ExcVals[0] = uint64(v76)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_getES4_S4_RNS_8ios_baseERjRl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE15__do_get_signedIlEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_putES4_RNS_8ios_baseEcx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IxEES4_S4_RNS_8ios_baseEcT_PKc(m, l0, l1, l2, l3, l4, int32(8576338))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_putES4_RNS_8ios_baseEwx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IxEES4_S4_RNS_8ios_baseEwT_PKc(m, l0, l1, l2, l3, l4, int32(8576338))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE11__get_year4ERiRS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(4))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
		if v10&int32(4) == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v8 - int32(1900)
		} else {
		}
		return
	}
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE13__get_percentERS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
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
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v8 == int32(0) {
		v27 = int32(1)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l2 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	if v12 != v13 {
		v27 = int32(0)
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	if v17 != int32(-1) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v27 = base.B2i32(v21 == int32(0))
	goto L1
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v27 = int32(1)
	goto L1
L9:
	;
	return
L10:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v122 | v123
	goto L9
L11:
	;
	v122 = int32(6)
	goto L10
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
	if v51 == v52 {
		goto L27
	} else {
		goto L28
	}
L13:
	;
	v30 = int32(0)
	if v27 == v30 {
		v47 = v30
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v34 != v35 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v122 = int32(6)
	goto L10
L17:
	;
	if v27 != 0 {
		v47 = l2
		goto L12
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L4
	} else {
		goto L21
	}
L20:
	;
	v122 = int32(6)
	goto L10
L21:
	;
	v43 = base.B2i32(v40 == int32(-1))
	if v27 == v43 {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	if v40 == int32(-1) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v46 = int32(0)
	goto L25
L24:
	;
	v46 = l2
	goto L25
L25:
	;
	v47 = v46
	goto L12
L26:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 36, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32) int32)(m, l4, base.I32_extend8_s(v59), int32(0))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L4
	} else {
		goto L31
	}
L27:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 36, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32) int32)(m, v50)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L4
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v59 = v58
	goto L26
L30:
	;
	v59 = v56
	goto L26
L31:
	;
	if v64 != int32(37) {
		v122 = int32(4)
		goto L10
	} else {
		goto L32
	}
L32:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4)))
	if v69 != v70 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	if v47 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L34:
	;
	v101 = int32(1)
	goto L33
L35:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16, 4)))
	if v84 != v85 {
		v101 = int32(0)
		goto L33
	} else {
		goto L41
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4))) = v69 + int32(1)
	v82 = v68
	goto L35
L37:
	;
	goto L38
L38:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 40, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v68)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L4
	} else {
		goto L39
	}
L39:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v79 == int32(0) {
		goto L34
	} else {
		goto L40
	}
L40:
	;
	v82 = v79
	goto L35
L41:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 36, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32) int32)(m, v82)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L4
	} else {
		goto L42
	}
L42:
	;
	if v89 != int32(-1) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v101 = base.B2i32(v93 == int32(0))
	goto L33
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	goto L34
L46:
	;
	v122 = int32(2)
	goto L10
L47:
	;
	if v101 != 0 {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
	if v104 != v105 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L9
L51:
	;
	if v101 == int32(0) {
		goto L46
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 36, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L4
	} else {
		goto L55
	}
L54:
	;
	goto L9
L55:
	;
	if v101^base.B2i32(v111 == int32(-1)) != 0 {
		goto L9
	} else {
		goto L56
	}
L56:
	;
	goto L46
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE15__get_monthnameERiRS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0+int32(8))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v16 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, l2, l3, v11, v11+int32(288), l5, l4, int32(0))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			v18 = v16 - v11
			if v18 <= int32(287) {
				v21 = int32(12)
				v22 = base.I32_div_s(v18, v21)
				v24 = base.I32_rem_s(v22, v21)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24
			} else {
			}
			return
		}
	}
}
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE10__get_yearERiRS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(4))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
		if v10&int32(4) == int32(0) {
			if base.Ui32(v8) < base.Ui32(int32(100)) {
				v21 = v8 + int32(1900)
			} else {
				v21 = v8
			}
			if v8 < int32(69) {
				v24 = v8 + int32(2000)
			} else {
				v24 = v21
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24 - int32(1900)
		} else {
		}
		return
	}
}
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE11__get_monthERiRS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(2))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v12 = v8 - int32(1)
		if base.Ui32(int32(11)) < base.Ui32(v12) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v10 | int32(4)
			return
		} else {
			if v10&int32(4) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v10 | int32(4)
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v12
				return
			}
		}
	}
}
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE11__get_year4ERiRS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(4))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
		if v10&int32(4) == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v8 - int32(1900)
		} else {
		}
		return
	}
}
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE14do_get_weekdayES4_S4_RNS_8ios_baseERjP2tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = l1
	v17 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(12), l3+int32(28))
	mBase = m.M
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = int32(27462528)
	v23 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462528), int32(0), 4)))))
	if v23 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v10 + int32(20)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v10 + int32(28)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462528), v10+int32(24), int32(6967))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			v57 = int32(m.ExcTag)
			v58 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v63 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
			} else {
				{
					m.ExcTag = uint32(v57)
					m.ExcVals[0] = uint64(v58)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
			v41 = v39 - int32(1)
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
			if base.Ui32(v41) < base.Ui32((v42-v43)>>(uint(int32(2))%32)) {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v41<<(uint(int32(2))%32))), 0, 4)))
				if v51 != 0 {
					v70 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						return int32(0)
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, l0+int32(8))
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return int32(0)
						} else {
							v83 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(16), l2, v78, v78+int32(168), v51, l4, int32(0))
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								v85 = v83 - v78
								if v85 <= int32(167) {
									v89 = base.I32_div_s(v85, int32(12))
									v91 = base.I32_rem_s(v89, int32(7))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v91
								} else {
								}
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
								m.G0 = v10 + int32(32)
								return v93
							}
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						v57 = int32(m.ExcTag)
						v58 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v63 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
						} else {
							{
								m.ExcTag = uint32(v57)
								m.ExcVals[0] = uint64(v58)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v63 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
		v41 = v39 - int32(1)
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
		if base.Ui32(v41) < base.Ui32((v42-v43)>>(uint(int32(2))%32)) {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v41<<(uint(int32(2))%32))), 0, 4)))
			if v51 != 0 {
				v70 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
					v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, l0+int32(8))
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return int32(0)
					} else {
						v83 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(16), l2, v78, v78+int32(168), v51, l4, int32(0))
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return int32(0)
						} else {
							v85 = v83 - v78
							if v85 <= int32(167) {
								v89 = base.I32_div_s(v85, int32(12))
								v91 = base.I32_rem_s(v89, int32(7))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v91
							} else {
							}
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
							m.G0 = v10 + int32(32)
							return v93
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v63 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v63 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
				} else {
					{
						m.ExcTag = uint32(v57)
						m.ExcVals[0] = uint64(v58)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE15__get_monthnameERiRS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0+int32(8))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v16 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, l2, l3, v11, v11+int32(288), l5, l4, int32(0))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			v18 = v16 - v11
			if v18 <= int32(287) {
				v21 = int32(12)
				v22 = base.I32_div_s(v18, v21)
				v24 = base.I32_rem_s(v22, v21)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v24
			} else {
			}
			return
		}
	}
}
func F__ZNKSt3__28time_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_putES4_RNS_8ios_baseEwPK2tmcc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	v8 = m.G0
	v9 = int32(416)
	v10 = v8 - v9
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + v9
	F__ZNKSt3__210__time_put8__do_putEPwRS1_PK2tmcc(m, l0+int32(8), v10+int32(16), v10+int32(12), l4, l5, l6)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if v25 == v10+int32(16) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v10 + int32(416)
	return v61
L4:
	;
	v61 = l1
	goto L3
L5:
	;
	goto L6
L6:
	;
	v32 = l1
	v37 = v10 + int32(16)
	goto L7
L7:
	;
	if v32 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v61 = v56
	goto L3
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
	if v40 == v41 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v56 = int32(0)
	goto L11
L11:
	;
	v59 = v37 + int32(4)
	if v59 != v25 {
		v32 = v56
		v37 = v59
		goto L7
	} else {
		goto L20
	}
L12:
	;
	if v51 != int32(-1) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 52, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32) int32)(m, v32, v39)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L1
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4))) = v40 + int32(4)
	v51 = v39
	goto L12
L16:
	;
	v51 = v45
	goto L12
L17:
	;
	v55 = v32
	goto L19
L18:
	;
	v55 = int32(0)
	goto L19
L19:
	;
	v56 = v55
	goto L11
L20:
	;
	goto L8
}

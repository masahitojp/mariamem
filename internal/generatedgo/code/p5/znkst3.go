package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNKSt3__210moneypunctIcLb0EE16do_negative_signEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v3 = int32(45)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v3)
	v5 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v5)
	return
}
func F__ZNKSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17find_first_not_ofEPKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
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
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v195 int32
	_ = v195
	v8 = int32(-1)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v12 = base.B2i32(v10 < int32(0))
	if v10 < int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v195
L2:
	;
	v13 = v9
	goto L4
L3:
	;
	v13 = v10
	goto L4
L4:
	;
	if base.Ui32(v13) <= base.Ui32(l2) {
		v195 = v8
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v10 < int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v16 = v15
	goto L8
L7:
	;
	v16 = l0
	goto L8
L8:
	;
	v17 = v16 + l2
	if l3 == int32(0) {
		v182 = v17
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v195 = v182 - v16
	goto L1
L10:
	;
	v21 = v17
	v23 = v13 - l2
	goto L11
L11:
	;
	v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v29 = int32(0)
	if l1&int32(3) == v29 {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	v195 = v8
	goto L1
L13:
	;
	if v175 == int32(0) {
		v182 = v21
		goto L9
	} else {
		goto L47
	}
L14:
	;
	v175 = int32(0)
	goto L13
L15:
	;
	v153 = v145
	v154 = v146
	goto L41
L16:
	;
	if v100 == int32(0) {
		goto L14
	} else {
		goto L32
	}
L17:
	;
	v98 = l1
	v99 = l3
	v100 = base.B2i32(l3 != v29)
	goto L16
L18:
	;
	if l3 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v40 == v28&int32(255) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v145 = l1
	v146 = l3
	goto L15
L21:
	;
	goto L22
L22:
	;
	v44 = int32(1)
	v45 = l3 - v44
	v46 = int32(0)
	v47 = base.B2i32(v45 != v46)
	v49 = l1 + v44
	if v49&int32(3) == v46 {
		v98 = v49
		v99 = v45
		v100 = v47
		goto L16
	} else {
		goto L23
	}
L23:
	;
	if v45 == int32(0) {
		v98 = v49
		v99 = v45
		v100 = v47
		goto L16
	} else {
		goto L24
	}
L24:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v56 == v28&int32(255) {
		v145 = v49
		v146 = v45
		goto L15
	} else {
		goto L25
	}
L25:
	;
	v60 = int32(2)
	v61 = l3 - v60
	v62 = int32(0)
	v63 = base.B2i32(v61 != v62)
	v65 = l1 + v60
	if v65&int32(3) == v62 {
		v98 = v65
		v99 = v61
		v100 = v63
		goto L16
	} else {
		goto L26
	}
L26:
	;
	if v61 == int32(0) {
		v98 = v65
		v99 = v61
		v100 = v63
		goto L16
	} else {
		goto L27
	}
L27:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v72 == v28&int32(255) {
		v145 = v65
		v146 = v61
		goto L15
	} else {
		goto L28
	}
L28:
	;
	v76 = int32(3)
	v77 = l3 - v76
	v78 = int32(0)
	v79 = base.B2i32(v77 != v78)
	v81 = l1 + v76
	if v81&v76 == v78 {
		v98 = v81
		v99 = v77
		v100 = v79
		goto L16
	} else {
		goto L29
	}
L29:
	;
	if v77 == int32(0) {
		v98 = v81
		v99 = v77
		v100 = v79
		goto L16
	} else {
		goto L30
	}
L30:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	if v88 == v28&int32(255) {
		v145 = v81
		v146 = v77
		goto L15
	} else {
		goto L31
	}
L31:
	;
	v92 = int32(4)
	v95 = l3 - v92
	v98 = l1 + v92
	v99 = v95
	v100 = base.B2i32(v95 != int32(0))
	goto L16
L32:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	if v103 == v28&int32(255) {
		v137 = v98
		v138 = v99
		goto L33
	} else {
		goto L34
	}
L33:
	;
	if v138 == int32(0) {
		goto L14
	} else {
		goto L40
	}
L34:
	;
	if base.Ui32(v99) < base.Ui32(int32(4)) {
		v137 = v98
		v138 = v99
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v116 = v98
	v117 = v99
	goto L36
L36:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v121 = v120 ^ v28&int32(255)*int32(16843009)
	v124 = int32(-2139062144)
	if (int32(16843008)-v121|v121)&v124 != v124 {
		v145 = v116
		v146 = v117
		goto L15
	} else {
		goto L38
	}
L37:
	;
	v137 = v129
	v138 = v131
	goto L33
L38:
	;
	v128 = int32(4)
	v129 = v116 + v128
	v131 = v117 - v128
	if base.Ui32(int32(3)) < base.Ui32(v131) {
		v116 = v129
		v117 = v131
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v145 = v137
	v146 = v138
	goto L15
L41:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	if v28&int32(255) == v156 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L14
L43:
	;
	v175 = v153
	goto L13
L44:
	;
	goto L45
L45:
	;
	v158 = int32(1)
	v161 = v154 - v158
	if v161 != 0 {
		v153 = v153 + v158
		v154 = v161
		goto L41
	} else {
		goto L46
	}
L46:
	;
	goto L42
L47:
	;
	v178 = int32(1)
	v181 = v23 - v178
	if v181 != 0 {
		v21 = v21 + v178
		v23 = v181
		goto L11
	} else {
		goto L48
	}
L48:
	;
	goto L12
}
func F__ZNKSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE4copyEPcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v8 < int32(0) {
		v11 = v7
	} else {
		v11 = v8
	}
	if base.Ui32(l3) <= base.Ui32(v11) {
		v13 = v11 - l3
		if base.Ui32(v13) < base.Ui32(l2) {
			v15 = v13
		} else {
			v15 = l2
		}
		if v15 == int32(0) {
		} else {
			if v15 == int32(0) {
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v8 < int32(0) {
					v23 = v20
				} else {
					v23 = l0
				}
				base.MemoryCopy(m, l1, v23+l3, v15)
			}
		}
		return v15
	} else {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNKSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7compareEmmPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	v8 = F_strlen(m, l3)
	mBase = m.M
	if v8 != int32(-1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v12 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v12 < int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v15 = v11
	goto L7
L6:
	;
	v15 = v12
	goto L7
L7:
	;
	if base.Ui32(l1) <= base.Ui32(v15) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L4
L9:
	;
	return int32(0)
L10:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L11:
	;
	v26 = v23
	goto L13
L12:
	;
	v26 = l0
	goto L13
L13:
	;
	v28 = v15 - l1
	if base.Ui32(v28) < base.Ui32(l2) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v30 = v28
	goto L16
L15:
	;
	v30 = l2
	goto L16
L16:
	;
	if base.Ui32(v8) < base.Ui32(v30) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v32 = v8
	goto L19
L18:
	;
	v32 = v30
	goto L19
L19:
	;
	v33 = int32(0)
	if v32 == v33 {
		v57 = v33
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v57 != 0 {
		goto L29
	} else {
		goto L30
	}
L21:
	;
	goto L20
L22:
	;
	v38 = v26 + l1
	v39 = l3
	v40 = v32
	goto L23
L23:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if v44 == v45 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v57 = v44 - v45
	goto L21
L25:
	;
	v47 = int32(1)
	v52 = v40 - v47
	if v52 != 0 {
		v38 = v38 + v47
		v39 = v39 + v47
		v40 = v52
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	v57 = v33
	goto L21
L29:
	;
	v63 = v57
	goto L31
L30:
	;
	v63 = base.B2i32(base.Ui32(v8) < base.Ui32(v30)) - base.B2i32(base.Ui32(v30) < base.Ui32(v8))
	goto L31
L31:
	;
	return v63
}
func F__ZNKSt3__214__codecvt_utf8IDsE13do_max_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v4&int32(4) != 0 {
		v7 = int32(6)
	} else {
		v7 = int32(3)
	}
	return v7
}
func F__ZNKSt3__214error_category23default_error_conditionEi(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
	return
}
func F__ZNKSt3__215__codecvt_utf16IDsLb0EE5do_inER11__mbstate_tPKcS5_RS5_PDsS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	if l3-l2 < int32(2) {
		v29 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = l3 - int32(1)
	if base.Ui32(v31) <= base.Ui32(v29) {
		v67 = v29
		v70 = l5
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v14&int32(4) == int32(0) {
		v29 = l2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v19 != int32(254) {
		v29 = l2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v24 == int32(255) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v27 = int32(2)
	goto L7
L6:
	;
	v27 = int32(0)
	goto L7
L7:
	;
	v29 = l2 + v27
	goto L1
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v78
	return v77
L9:
	;
	v77 = base.B2i32(base.Ui32(v67) < base.Ui32(l3))
	v78 = v67
	v81 = v70
	goto L8
L10:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v36 = v29
	v39 = l5
	goto L11
L11:
	;
	if base.Ui32(l6) <= base.Ui32(v39) {
		v67 = v36
		v70 = v39
		goto L9
	} else {
		goto L13
	}
L12:
	;
	v67 = v63
	v70 = v61
	goto L9
L13:
	;
	v45 = int32(2)
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 2))))
	v47 = int32(8)
	v51 = v46<<(uint(v47)%32) | int32(base.Ui32(v46)>>(uint(v47)%32))
	if base.Ui32(v33) < base.Ui32(v51&int32(65535)) {
		v77 = v45
		v78 = v36
		v81 = v39
		goto L8
	} else {
		goto L14
	}
L14:
	;
	if v51&int32(63488) == int32(55296) {
		v77 = v45
		v78 = v36
		v81 = v39
		goto L8
	} else {
		goto L15
	}
L15:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))) = uint16(v51)
	v60 = int32(2)
	v61 = v39 + v60
	v63 = v36 + v60
	if base.Ui32(v63) < base.Ui32(v31) {
		v36 = v63
		v39 = v61
		goto L11
	} else {
		goto L16
	}
L16:
	;
	goto L12
}
func F__ZNKSt3__215__codecvt_utf16IwLb0EE13do_max_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = int32(4)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v4&v3 != 0 {
		v7 = int32(6)
	} else {
		v7 = v3
	}
	return v7
}
func F__ZNKSt3__215__codecvt_utf16IwLb1EE5do_inER11__mbstate_tPKcS5_RS5_PwS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	if v22 != int32(255) {
		v32 = l2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v27 == int32(254) {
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
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))))
	v53 = v51 << (uint(int32(8)) % 32)
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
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
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 3, 1))))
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
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 1))))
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
func F__ZNKSt3__215time_get_bynameIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE7__weeksEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(16)
}
func F__ZNKSt3__217moneypunct_bynameIwLb0EE16do_negative_signEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int64
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 63, 1))))
	if int32(0) <= v3 {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(52))), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v8
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(60))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = v14
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm(m, l0, v16, v17)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZNKSt3__217moneypunct_bynameIwLb0EE16do_positive_signEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int64
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 51, 1))))
	if int32(0) <= v3 {
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v8
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(48))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = v14
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm(m, l0, v16, v17)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZNKSt3__219__iostream_category4nameEv(m *base.Module, l0 int32) int32 {
	return int32(8573077)
}
func F__ZNKSt3__220__time_get_c_storageIcE7__weeksEv(m *base.Module, l0 int32) int32 {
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
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	v4 = base.AtomicLoad32_8u(m, int32(27462612), int32(0))
	if v4&int32(1) != 0 {
		v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462608, 0, 4)))
		return v362
	} else {
		v8 = F___cxa_guard_acquire(m, int32(27462612))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462608, 0, 4)))
				return v362
			} else {
				v16 = base.AtomicLoad32_8u(m, int32(27462936), int32(0))
				if v16&int32(1) != 0 {
					v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462779, 0, 1))))
					if v31 < int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462772, 0, 4))) = int32(6)
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462768, 0, 4)))
						v43 = v38
					} else {
						v40 = int32(6)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462779, 0, 1))) = uint8(v40)
						v43 = int32(27462768)
					}
					v44 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 1))) = uint8(v44)
					v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8418650, 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(4))), 0, 2))) = uint16(v49)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418646, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v52
					v55 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462791, 0, 1))))
					if v55 < v44 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462784, 0, 4))) = int32(6)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462780, 0, 4)))
						v67 = v62
					} else {
						v64 = int32(6)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462791, 0, 1))) = uint8(v64)
						v67 = int32(27462780)
					}
					v68 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 6, 1))) = uint8(v68)
					v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8418657, 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(4))), 0, 2))) = uint16(v73)
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418653, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v76
					v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462803, 0, 1))))
					if v79 < v68 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462796, 0, 4))) = int32(7)
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462792, 0, 4)))
						v91 = v86
					} else {
						v88 = int32(7)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462803, 0, 1))) = uint8(v88)
						v91 = int32(27462792)
					}
					v92 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 7, 1))) = uint8(v92)
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418622, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(3))), 0, 4))) = v97
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418619, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = v100
					v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462815, 0, 1))))
					if v103 < v92 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462808, 0, 4))) = int32(9)
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462804, 0, 4)))
						v115 = v110
					} else {
						v112 = int32(9)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462815, 0, 1))) = uint8(v112)
						v115 = int32(27462804)
					}
					v116 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 9, 1))) = uint8(v116)
					v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8418635, 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+int32(8))), 0, 1))) = uint8(v121)
					v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8418627, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8))) = v124
					v127 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462827, 0, 1))))
					if v127 < v116 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462820, 0, 4))) = int32(8)
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462816, 0, 4)))
						v139 = v134
					} else {
						v136 = int32(8)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462827, 0, 1))) = uint8(v136)
						v139 = int32(27462816)
					}
					v140 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 1))) = uint8(v140)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8))) = int64(8746382398334527572)
					v145 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462839, 0, 1))))
					if v145 < v140 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462832, 0, 4))) = int32(6)
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462828, 0, 4)))
						v157 = v152
					} else {
						v154 = int32(6)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462839, 0, 1))) = uint8(v154)
						v157 = int32(27462828)
					}
					v158 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 6, 1))) = uint8(v158)
					v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8418672, 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(4))), 0, 2))) = uint16(v163)
					v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418668, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = v166
					v169 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462851, 0, 1))))
					if v169 < v158 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462844, 0, 4))) = int32(8)
						v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462840, 0, 4)))
						v181 = v176
					} else {
						v178 = int32(8)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462851, 0, 1))) = uint8(v178)
						v181 = int32(27462840)
					}
					v182 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 8, 1))) = uint8(v182)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 8))) = int64(8746382394089824595)
					v187 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462863, 0, 1))))
					if v187 < v182 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462856, 0, 4))) = int32(3)
						v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462852, 0, 4)))
						v199 = v194
					} else {
						v196 = int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462863, 0, 1))) = uint8(v196)
						v199 = int32(27462852)
					}
					v200 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 3, 1))) = uint8(v200)
					v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8545214, 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+int32(2))), 0, 1))) = uint8(v205)
					v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8545212, 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 2))) = uint16(v208)
					v211 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462875, 0, 1))))
					if v211 < v200 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462868, 0, 4))) = int32(3)
						v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462864, 0, 4)))
						v223 = v218
					} else {
						v220 = int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462875, 0, 1))) = uint8(v220)
						v223 = int32(27462864)
					}
					v224 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 3, 1))) = uint8(v224)
					v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8561909, 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+int32(2))), 0, 1))) = uint8(v229)
					v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8561907, 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 2))) = uint16(v232)
					v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462887, 0, 1))))
					if v235 < v224 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462880, 0, 4))) = int32(3)
						v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462876, 0, 4)))
						v247 = v242
					} else {
						v244 = int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462887, 0, 1))) = uint8(v244)
						v247 = int32(27462876)
					}
					v248 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 3, 1))) = uint8(v248)
					v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8618971, 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+int32(2))), 0, 1))) = uint8(v253)
					v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8618969, 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 2))) = uint16(v256)
					v259 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462899, 0, 1))))
					if v259 < v248 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462892, 0, 4))) = int32(3)
						v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462888, 0, 4)))
						v271 = v266
					} else {
						v268 = int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462899, 0, 1))) = uint8(v268)
						v271 = int32(27462888)
					}
					v272 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 3, 1))) = uint8(v272)
					v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8692918, 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(2))), 0, 1))) = uint8(v277)
					v280 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8692916, 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 2))) = uint16(v280)
					v283 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462911, 0, 1))))
					if v283 < v272 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462904, 0, 4))) = int32(3)
						v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462900, 0, 4)))
						v295 = v290
					} else {
						v292 = int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462911, 0, 1))) = uint8(v292)
						v295 = int32(27462900)
					}
					v296 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 3, 1))) = uint8(v296)
					v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8428488, 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(2))), 0, 1))) = uint8(v301)
					v304 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8428486, 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 2))) = uint16(v304)
					v307 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462923, 0, 1))))
					if v307 < v296 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462916, 0, 4))) = int32(3)
						v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462912, 0, 4)))
						v319 = v314
					} else {
						v316 = int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462923, 0, 1))) = uint8(v316)
						v319 = int32(27462912)
					}
					v320 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 3, 1))) = uint8(v320)
					v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8583891, 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319+int32(2))), 0, 1))) = uint8(v325)
					v328 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8583889, 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 2))) = uint16(v328)
					v331 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462935, 0, 1))))
					if v331 < v320 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462928, 0, 4))) = int32(3)
						v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462924, 0, 4)))
						v343 = v338
					} else {
						v340 = int32(3)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462935, 0, 1))) = uint8(v340)
						v343 = int32(27462924)
					}
					v344 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 3, 1))) = uint8(v344)
					v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8457119, 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+int32(2))), 0, 1))) = uint8(v349)
					v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8457117, 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 2))) = uint16(v352)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462608, 0, 4))) = int32(27462768)
					F___cxa_guard_release(m, int32(27462612))
					mBase = m.M
					v359 = m.ExcPending
					if v359 != 0 {
						return int32(0)
					} else {
						v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462608, 0, 4)))
						return v362
					}
				} else {
					v20 = F___cxa_guard_acquire(m, int32(27462936))
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return int32(0)
					} else {
						if v20 == int32(0) {
							v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462779, 0, 1))))
							if v31 < int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462772, 0, 4))) = int32(6)
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462768, 0, 4)))
								v43 = v38
							} else {
								v40 = int32(6)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462779, 0, 1))) = uint8(v40)
								v43 = int32(27462768)
							}
							v44 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 1))) = uint8(v44)
							v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8418650, 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(4))), 0, 2))) = uint16(v49)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418646, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v52
							v55 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462791, 0, 1))))
							if v55 < v44 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462784, 0, 4))) = int32(6)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462780, 0, 4)))
								v67 = v62
							} else {
								v64 = int32(6)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462791, 0, 1))) = uint8(v64)
								v67 = int32(27462780)
							}
							v68 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 6, 1))) = uint8(v68)
							v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8418657, 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(4))), 0, 2))) = uint16(v73)
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418653, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v76
							v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462803, 0, 1))))
							if v79 < v68 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462796, 0, 4))) = int32(7)
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462792, 0, 4)))
								v91 = v86
							} else {
								v88 = int32(7)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462803, 0, 1))) = uint8(v88)
								v91 = int32(27462792)
							}
							v92 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 7, 1))) = uint8(v92)
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418622, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(3))), 0, 4))) = v97
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418619, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = v100
							v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462815, 0, 1))))
							if v103 < v92 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462808, 0, 4))) = int32(9)
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462804, 0, 4)))
								v115 = v110
							} else {
								v112 = int32(9)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462815, 0, 1))) = uint8(v112)
								v115 = int32(27462804)
							}
							v116 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 9, 1))) = uint8(v116)
							v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8418635, 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+int32(8))), 0, 1))) = uint8(v121)
							v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8418627, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8))) = v124
							v127 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462827, 0, 1))))
							if v127 < v116 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462820, 0, 4))) = int32(8)
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462816, 0, 4)))
								v139 = v134
							} else {
								v136 = int32(8)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462827, 0, 1))) = uint8(v136)
								v139 = int32(27462816)
							}
							v140 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 1))) = uint8(v140)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8))) = int64(8746382398334527572)
							v145 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462839, 0, 1))))
							if v145 < v140 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462832, 0, 4))) = int32(6)
								v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462828, 0, 4)))
								v157 = v152
							} else {
								v154 = int32(6)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462839, 0, 1))) = uint8(v154)
								v157 = int32(27462828)
							}
							v158 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 6, 1))) = uint8(v158)
							v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8418672, 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(4))), 0, 2))) = uint16(v163)
							v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418668, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = v166
							v169 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462851, 0, 1))))
							if v169 < v158 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462844, 0, 4))) = int32(8)
								v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462840, 0, 4)))
								v181 = v176
							} else {
								v178 = int32(8)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462851, 0, 1))) = uint8(v178)
								v181 = int32(27462840)
							}
							v182 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 8, 1))) = uint8(v182)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 8))) = int64(8746382394089824595)
							v187 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462863, 0, 1))))
							if v187 < v182 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462856, 0, 4))) = int32(3)
								v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462852, 0, 4)))
								v199 = v194
							} else {
								v196 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462863, 0, 1))) = uint8(v196)
								v199 = int32(27462852)
							}
							v200 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 3, 1))) = uint8(v200)
							v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8545214, 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+int32(2))), 0, 1))) = uint8(v205)
							v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8545212, 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 2))) = uint16(v208)
							v211 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462875, 0, 1))))
							if v211 < v200 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462868, 0, 4))) = int32(3)
								v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462864, 0, 4)))
								v223 = v218
							} else {
								v220 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462875, 0, 1))) = uint8(v220)
								v223 = int32(27462864)
							}
							v224 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 3, 1))) = uint8(v224)
							v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8561909, 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+int32(2))), 0, 1))) = uint8(v229)
							v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8561907, 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 2))) = uint16(v232)
							v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462887, 0, 1))))
							if v235 < v224 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462880, 0, 4))) = int32(3)
								v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462876, 0, 4)))
								v247 = v242
							} else {
								v244 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462887, 0, 1))) = uint8(v244)
								v247 = int32(27462876)
							}
							v248 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 3, 1))) = uint8(v248)
							v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8618971, 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+int32(2))), 0, 1))) = uint8(v253)
							v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8618969, 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 2))) = uint16(v256)
							v259 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462899, 0, 1))))
							if v259 < v248 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462892, 0, 4))) = int32(3)
								v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462888, 0, 4)))
								v271 = v266
							} else {
								v268 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462899, 0, 1))) = uint8(v268)
								v271 = int32(27462888)
							}
							v272 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 3, 1))) = uint8(v272)
							v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8692918, 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(2))), 0, 1))) = uint8(v277)
							v280 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8692916, 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 2))) = uint16(v280)
							v283 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462911, 0, 1))))
							if v283 < v272 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462904, 0, 4))) = int32(3)
								v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462900, 0, 4)))
								v295 = v290
							} else {
								v292 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462911, 0, 1))) = uint8(v292)
								v295 = int32(27462900)
							}
							v296 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 3, 1))) = uint8(v296)
							v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8428488, 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(2))), 0, 1))) = uint8(v301)
							v304 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8428486, 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 2))) = uint16(v304)
							v307 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462923, 0, 1))))
							if v307 < v296 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462916, 0, 4))) = int32(3)
								v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462912, 0, 4)))
								v319 = v314
							} else {
								v316 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462923, 0, 1))) = uint8(v316)
								v319 = int32(27462912)
							}
							v320 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 3, 1))) = uint8(v320)
							v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8583891, 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319+int32(2))), 0, 1))) = uint8(v325)
							v328 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8583889, 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 2))) = uint16(v328)
							v331 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462935, 0, 1))))
							if v331 < v320 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462928, 0, 4))) = int32(3)
								v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462924, 0, 4)))
								v343 = v338
							} else {
								v340 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462935, 0, 1))) = uint8(v340)
								v343 = int32(27462924)
							}
							v344 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 3, 1))) = uint8(v344)
							v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8457119, 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+int32(2))), 0, 1))) = uint8(v349)
							v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8457117, 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 2))) = uint16(v352)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462608, 0, 4))) = int32(27462768)
							F___cxa_guard_release(m, int32(27462612))
							mBase = m.M
							v359 = m.ExcPending
							if v359 != 0 {
								return int32(0)
							} else {
								v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462608, 0, 4)))
								return v362
							}
						} else {
							F___cxa_atexit(m, int32(6970))
							mBase = m.M
							v26 = m.ExcPending
							if v26 != 0 {
								return int32(0)
							} else {
								F___cxa_guard_release(m, int32(27462936))
								mBase = m.M
								v29 = m.ExcPending
								if v29 != 0 {
									return int32(0)
								} else {
									v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462779, 0, 1))))
									if v31 < int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462772, 0, 4))) = int32(6)
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462768, 0, 4)))
										v43 = v38
									} else {
										v40 = int32(6)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462779, 0, 1))) = uint8(v40)
										v43 = int32(27462768)
									}
									v44 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 1))) = uint8(v44)
									v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8418650, 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(4))), 0, 2))) = uint16(v49)
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418646, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v52
									v55 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462791, 0, 1))))
									if v55 < v44 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462784, 0, 4))) = int32(6)
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462780, 0, 4)))
										v67 = v62
									} else {
										v64 = int32(6)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462791, 0, 1))) = uint8(v64)
										v67 = int32(27462780)
									}
									v68 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 6, 1))) = uint8(v68)
									v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8418657, 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(4))), 0, 2))) = uint16(v73)
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418653, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v76
									v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462803, 0, 1))))
									if v79 < v68 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462796, 0, 4))) = int32(7)
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462792, 0, 4)))
										v91 = v86
									} else {
										v88 = int32(7)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462803, 0, 1))) = uint8(v88)
										v91 = int32(27462792)
									}
									v92 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 7, 1))) = uint8(v92)
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418622, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(3))), 0, 4))) = v97
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418619, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = v100
									v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462815, 0, 1))))
									if v103 < v92 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462808, 0, 4))) = int32(9)
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462804, 0, 4)))
										v115 = v110
									} else {
										v112 = int32(9)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462815, 0, 1))) = uint8(v112)
										v115 = int32(27462804)
									}
									v116 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 9, 1))) = uint8(v116)
									v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8418635, 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+int32(8))), 0, 1))) = uint8(v121)
									v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8418627, 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8))) = v124
									v127 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462827, 0, 1))))
									if v127 < v116 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462820, 0, 4))) = int32(8)
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462816, 0, 4)))
										v139 = v134
									} else {
										v136 = int32(8)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462827, 0, 1))) = uint8(v136)
										v139 = int32(27462816)
									}
									v140 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 1))) = uint8(v140)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8))) = int64(8746382398334527572)
									v145 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462839, 0, 1))))
									if v145 < v140 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462832, 0, 4))) = int32(6)
										v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462828, 0, 4)))
										v157 = v152
									} else {
										v154 = int32(6)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462839, 0, 1))) = uint8(v154)
										v157 = int32(27462828)
									}
									v158 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 6, 1))) = uint8(v158)
									v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8418672, 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157+int32(4))), 0, 2))) = uint16(v163)
									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8418668, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = v166
									v169 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462851, 0, 1))))
									if v169 < v158 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462844, 0, 4))) = int32(8)
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462840, 0, 4)))
										v181 = v176
									} else {
										v178 = int32(8)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462851, 0, 1))) = uint8(v178)
										v181 = int32(27462840)
									}
									v182 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 8, 1))) = uint8(v182)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 8))) = int64(8746382394089824595)
									v187 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462863, 0, 1))))
									if v187 < v182 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462856, 0, 4))) = int32(3)
										v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462852, 0, 4)))
										v199 = v194
									} else {
										v196 = int32(3)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462863, 0, 1))) = uint8(v196)
										v199 = int32(27462852)
									}
									v200 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 3, 1))) = uint8(v200)
									v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8545214, 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+int32(2))), 0, 1))) = uint8(v205)
									v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8545212, 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 2))) = uint16(v208)
									v211 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462875, 0, 1))))
									if v211 < v200 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462868, 0, 4))) = int32(3)
										v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462864, 0, 4)))
										v223 = v218
									} else {
										v220 = int32(3)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462875, 0, 1))) = uint8(v220)
										v223 = int32(27462864)
									}
									v224 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 3, 1))) = uint8(v224)
									v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8561909, 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+int32(2))), 0, 1))) = uint8(v229)
									v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8561907, 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 2))) = uint16(v232)
									v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462887, 0, 1))))
									if v235 < v224 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462880, 0, 4))) = int32(3)
										v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462876, 0, 4)))
										v247 = v242
									} else {
										v244 = int32(3)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462887, 0, 1))) = uint8(v244)
										v247 = int32(27462876)
									}
									v248 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 3, 1))) = uint8(v248)
									v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8618971, 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+int32(2))), 0, 1))) = uint8(v253)
									v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8618969, 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 2))) = uint16(v256)
									v259 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462899, 0, 1))))
									if v259 < v248 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462892, 0, 4))) = int32(3)
										v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462888, 0, 4)))
										v271 = v266
									} else {
										v268 = int32(3)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462899, 0, 1))) = uint8(v268)
										v271 = int32(27462888)
									}
									v272 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 3, 1))) = uint8(v272)
									v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8692918, 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(2))), 0, 1))) = uint8(v277)
									v280 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8692916, 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 2))) = uint16(v280)
									v283 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462911, 0, 1))))
									if v283 < v272 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462904, 0, 4))) = int32(3)
										v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462900, 0, 4)))
										v295 = v290
									} else {
										v292 = int32(3)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462911, 0, 1))) = uint8(v292)
										v295 = int32(27462900)
									}
									v296 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 3, 1))) = uint8(v296)
									v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8428488, 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(2))), 0, 1))) = uint8(v301)
									v304 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8428486, 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 2))) = uint16(v304)
									v307 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462923, 0, 1))))
									if v307 < v296 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462916, 0, 4))) = int32(3)
										v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462912, 0, 4)))
										v319 = v314
									} else {
										v316 = int32(3)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462923, 0, 1))) = uint8(v316)
										v319 = int32(27462912)
									}
									v320 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 3, 1))) = uint8(v320)
									v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8583891, 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319+int32(2))), 0, 1))) = uint8(v325)
									v328 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8583889, 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 2))) = uint16(v328)
									v331 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 27462935, 0, 1))))
									if v331 < v320 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462928, 0, 4))) = int32(3)
										v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462924, 0, 4)))
										v343 = v338
									} else {
										v340 = int32(3)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27462935, 0, 1))) = uint8(v340)
										v343 = int32(27462924)
									}
									v344 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 3, 1))) = uint8(v344)
									v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8457119, 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+int32(2))), 0, 1))) = uint8(v349)
									v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8457117, 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 2))) = uint16(v352)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462608, 0, 4))) = int32(27462768)
									F___cxa_guard_release(m, int32(27462612))
									mBase = m.M
									v359 = m.ExcPending
									if v359 != 0 {
										return int32(0)
									} else {
										v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462608, 0, 4)))
										return v362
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
func F__ZNKSt3__220__time_get_c_storageIwE8__monthsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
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
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int64
	_ = v152
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	v2 = m.G0
	v5 = base.AtomicLoad32_8u(m, int32(27462636), int32(0))
	if v5&int32(1) != 0 {
		v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462632, 0, 4)))
		return v166
	} else {
		v9 = F___cxa_guard_acquire(m, int32(27462636))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462632, 0, 4)))
				return v166
			} else {
				v17 = base.AtomicLoad32_8u(m, int32(27463712), int32(0))
				if v17&int32(1) != 0 {
					v34 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463424), int32(16510084), int32(7))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						v151 = int32(m.ExcTag)
						v152 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v2
						F___cxa_guard_abort(m, int32(27462636))
						mBase = m.M
						v157 = m.ExcPending
						if v157 != 0 {
						} else {
							{
								m.ExcTag = uint32(v151)
								m.ExcVals[0] = uint64(v152)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v39 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463436), int32(16510116), int32(8))
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							v151 = int32(m.ExcTag)
							v152 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v2
							F___cxa_guard_abort(m, int32(27462636))
							mBase = m.M
							v157 = m.ExcPending
							if v157 != 0 {
							} else {
								{
									m.ExcTag = uint32(v151)
									m.ExcVals[0] = uint64(v152)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v44 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463448), int32(16510152), int32(5))
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								v151 = int32(m.ExcTag)
								v152 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v2
								F___cxa_guard_abort(m, int32(27462636))
								mBase = m.M
								v157 = m.ExcPending
								if v157 != 0 {
								} else {
									{
										m.ExcTag = uint32(v151)
										m.ExcVals[0] = uint64(v152)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v49 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463460), int32(16510176), int32(5))
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									v151 = int32(m.ExcTag)
									v152 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v2
									F___cxa_guard_abort(m, int32(27462636))
									mBase = m.M
									v157 = m.ExcPending
									if v157 != 0 {
									} else {
										{
											m.ExcTag = uint32(v151)
											m.ExcVals[0] = uint64(v152)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v54 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463472), int32(16510200), int32(3))
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										v151 = int32(m.ExcTag)
										v152 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v2
										F___cxa_guard_abort(m, int32(27462636))
										mBase = m.M
										v157 = m.ExcPending
										if v157 != 0 {
										} else {
											{
												m.ExcTag = uint32(v151)
												m.ExcVals[0] = uint64(v152)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v59 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463484), int32(16510216), int32(4))
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											v151 = int32(m.ExcTag)
											v152 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v2
											F___cxa_guard_abort(m, int32(27462636))
											mBase = m.M
											v157 = m.ExcPending
											if v157 != 0 {
											} else {
												{
													m.ExcTag = uint32(v151)
													m.ExcVals[0] = uint64(v152)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v64 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463496), int32(16510236), int32(4))
											mBase = m.M
											v65 = m.ExcPending
											if v65 != 0 {
												v151 = int32(m.ExcTag)
												v152 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v2
												F___cxa_guard_abort(m, int32(27462636))
												mBase = m.M
												v157 = m.ExcPending
												if v157 != 0 {
												} else {
													{
														m.ExcTag = uint32(v151)
														m.ExcVals[0] = uint64(v152)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v69 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463508), int32(16510256), int32(6))
												mBase = m.M
												v70 = m.ExcPending
												if v70 != 0 {
													v151 = int32(m.ExcTag)
													v152 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v2
													F___cxa_guard_abort(m, int32(27462636))
													mBase = m.M
													v157 = m.ExcPending
													if v157 != 0 {
													} else {
														{
															m.ExcTag = uint32(v151)
															m.ExcVals[0] = uint64(v152)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v74 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463520), int32(16510284), int32(9))
													mBase = m.M
													v75 = m.ExcPending
													if v75 != 0 {
														v151 = int32(m.ExcTag)
														v152 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v2
														F___cxa_guard_abort(m, int32(27462636))
														mBase = m.M
														v157 = m.ExcPending
														if v157 != 0 {
														} else {
															{
																m.ExcTag = uint32(v151)
																m.ExcVals[0] = uint64(v152)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v79 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463532), int32(16510324), int32(7))
														mBase = m.M
														v80 = m.ExcPending
														if v80 != 0 {
															v151 = int32(m.ExcTag)
															v152 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v2
															F___cxa_guard_abort(m, int32(27462636))
															mBase = m.M
															v157 = m.ExcPending
															if v157 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v151)
																	m.ExcVals[0] = uint64(v152)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v84 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463544), int32(16510356), int32(8))
															mBase = m.M
															v85 = m.ExcPending
															if v85 != 0 {
																v151 = int32(m.ExcTag)
																v152 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v2
																F___cxa_guard_abort(m, int32(27462636))
																mBase = m.M
																v157 = m.ExcPending
																if v157 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v151)
																		m.ExcVals[0] = uint64(v152)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v89 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463556), int32(16510392), int32(8))
																mBase = m.M
																v90 = m.ExcPending
																if v90 != 0 {
																	v151 = int32(m.ExcTag)
																	v152 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v2
																	F___cxa_guard_abort(m, int32(27462636))
																	mBase = m.M
																	v157 = m.ExcPending
																	if v157 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v151)
																			m.ExcVals[0] = uint64(v152)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	v94 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463568), int32(16510428), int32(3))
																	mBase = m.M
																	v95 = m.ExcPending
																	if v95 != 0 {
																		v151 = int32(m.ExcTag)
																		v152 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v2
																		F___cxa_guard_abort(m, int32(27462636))
																		mBase = m.M
																		v157 = m.ExcPending
																		if v157 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v151)
																				m.ExcVals[0] = uint64(v152)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v99 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463580), int32(16510444), int32(3))
																		mBase = m.M
																		v100 = m.ExcPending
																		if v100 != 0 {
																			v151 = int32(m.ExcTag)
																			v152 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v2
																			F___cxa_guard_abort(m, int32(27462636))
																			mBase = m.M
																			v157 = m.ExcPending
																			if v157 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v151)
																					m.ExcVals[0] = uint64(v152)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			v104 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463592), int32(16510460), int32(3))
																			mBase = m.M
																			v105 = m.ExcPending
																			if v105 != 0 {
																				v151 = int32(m.ExcTag)
																				v152 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v2
																				F___cxa_guard_abort(m, int32(27462636))
																				mBase = m.M
																				v157 = m.ExcPending
																				if v157 != 0 {
																				} else {
																					{
																						m.ExcTag = uint32(v151)
																						m.ExcVals[0] = uint64(v152)
																						m.ExcPending = 1
																					}
																				}
																				return int32(0)
																			} else {
																				v109 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463604), int32(16510476), int32(3))
																				mBase = m.M
																				v110 = m.ExcPending
																				if v110 != 0 {
																					v151 = int32(m.ExcTag)
																					v152 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v2
																					F___cxa_guard_abort(m, int32(27462636))
																					mBase = m.M
																					v157 = m.ExcPending
																					if v157 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v151)
																							m.ExcVals[0] = uint64(v152)
																							m.ExcPending = 1
																						}
																					}
																					return int32(0)
																				} else {
																					v114 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463616), int32(16510200), int32(3))
																					mBase = m.M
																					v115 = m.ExcPending
																					if v115 != 0 {
																						v151 = int32(m.ExcTag)
																						v152 = int64(m.ExcVals[0])
																						m.ExcPending = 0
																						m.G0 = v2
																						F___cxa_guard_abort(m, int32(27462636))
																						mBase = m.M
																						v157 = m.ExcPending
																						if v157 != 0 {
																						} else {
																							{
																								m.ExcTag = uint32(v151)
																								m.ExcVals[0] = uint64(v152)
																								m.ExcPending = 1
																							}
																						}
																						return int32(0)
																					} else {
																						v119 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463628), int32(16510492), int32(3))
																						mBase = m.M
																						v120 = m.ExcPending
																						if v120 != 0 {
																							v151 = int32(m.ExcTag)
																							v152 = int64(m.ExcVals[0])
																							m.ExcPending = 0
																							m.G0 = v2
																							F___cxa_guard_abort(m, int32(27462636))
																							mBase = m.M
																							v157 = m.ExcPending
																							if v157 != 0 {
																							} else {
																								{
																									m.ExcTag = uint32(v151)
																									m.ExcVals[0] = uint64(v152)
																									m.ExcPending = 1
																								}
																							}
																							return int32(0)
																						} else {
																							v124 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463640), int32(16510508), int32(3))
																							mBase = m.M
																							v125 = m.ExcPending
																							if v125 != 0 {
																								v151 = int32(m.ExcTag)
																								v152 = int64(m.ExcVals[0])
																								m.ExcPending = 0
																								m.G0 = v2
																								F___cxa_guard_abort(m, int32(27462636))
																								mBase = m.M
																								v157 = m.ExcPending
																								if v157 != 0 {
																								} else {
																									{
																										m.ExcTag = uint32(v151)
																										m.ExcVals[0] = uint64(v152)
																										m.ExcPending = 1
																									}
																								}
																								return int32(0)
																							} else {
																								v129 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463652), int32(16510524), int32(3))
																								mBase = m.M
																								v130 = m.ExcPending
																								if v130 != 0 {
																									v151 = int32(m.ExcTag)
																									v152 = int64(m.ExcVals[0])
																									m.ExcPending = 0
																									m.G0 = v2
																									F___cxa_guard_abort(m, int32(27462636))
																									mBase = m.M
																									v157 = m.ExcPending
																									if v157 != 0 {
																									} else {
																										{
																											m.ExcTag = uint32(v151)
																											m.ExcVals[0] = uint64(v152)
																											m.ExcPending = 1
																										}
																									}
																									return int32(0)
																								} else {
																									v134 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463664), int32(16510540), int32(3))
																									mBase = m.M
																									v135 = m.ExcPending
																									if v135 != 0 {
																										v151 = int32(m.ExcTag)
																										v152 = int64(m.ExcVals[0])
																										m.ExcPending = 0
																										m.G0 = v2
																										F___cxa_guard_abort(m, int32(27462636))
																										mBase = m.M
																										v157 = m.ExcPending
																										if v157 != 0 {
																										} else {
																											{
																												m.ExcTag = uint32(v151)
																												m.ExcVals[0] = uint64(v152)
																												m.ExcPending = 1
																											}
																										}
																										return int32(0)
																									} else {
																										v139 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463676), int32(16510556), int32(3))
																										mBase = m.M
																										v140 = m.ExcPending
																										if v140 != 0 {
																											v151 = int32(m.ExcTag)
																											v152 = int64(m.ExcVals[0])
																											m.ExcPending = 0
																											m.G0 = v2
																											F___cxa_guard_abort(m, int32(27462636))
																											mBase = m.M
																											v157 = m.ExcPending
																											if v157 != 0 {
																											} else {
																												{
																													m.ExcTag = uint32(v151)
																													m.ExcVals[0] = uint64(v152)
																													m.ExcPending = 1
																												}
																											}
																											return int32(0)
																										} else {
																											v144 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463688), int32(16510572), int32(3))
																											mBase = m.M
																											v145 = m.ExcPending
																											if v145 != 0 {
																												v151 = int32(m.ExcTag)
																												v152 = int64(m.ExcVals[0])
																												m.ExcPending = 0
																												m.G0 = v2
																												F___cxa_guard_abort(m, int32(27462636))
																												mBase = m.M
																												v157 = m.ExcPending
																												if v157 != 0 {
																												} else {
																													{
																														m.ExcTag = uint32(v151)
																														m.ExcVals[0] = uint64(v152)
																														m.ExcPending = 1
																													}
																												}
																												return int32(0)
																											} else {
																												v149 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463700), int32(16510588), int32(3))
																												mBase = m.M
																												v150 = m.ExcPending
																												if v150 != 0 {
																													v151 = int32(m.ExcTag)
																													v152 = int64(m.ExcVals[0])
																													m.ExcPending = 0
																													m.G0 = v2
																													F___cxa_guard_abort(m, int32(27462636))
																													mBase = m.M
																													v157 = m.ExcPending
																													if v157 != 0 {
																													} else {
																														{
																															m.ExcTag = uint32(v151)
																															m.ExcVals[0] = uint64(v152)
																															m.ExcPending = 1
																														}
																													}
																													return int32(0)
																												} else {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462632, 0, 4))) = int32(27463424)
																													F___cxa_guard_release(m, int32(27462636))
																													mBase = m.M
																													v164 = m.ExcPending
																													if v164 != 0 {
																														return int32(0)
																													} else {
																														v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462632, 0, 4)))
																														return v166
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
					}
				} else {
					v21 = F___cxa_guard_acquire(m, int32(27463712))
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						v151 = int32(m.ExcTag)
						v152 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v2
						F___cxa_guard_abort(m, int32(27462636))
						mBase = m.M
						v157 = m.ExcPending
						if v157 != 0 {
						} else {
							{
								m.ExcTag = uint32(v151)
								m.ExcVals[0] = uint64(v152)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						if v21 == int32(0) {
							v34 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463424), int32(16510084), int32(7))
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								v151 = int32(m.ExcTag)
								v152 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v2
								F___cxa_guard_abort(m, int32(27462636))
								mBase = m.M
								v157 = m.ExcPending
								if v157 != 0 {
								} else {
									{
										m.ExcTag = uint32(v151)
										m.ExcVals[0] = uint64(v152)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v39 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463436), int32(16510116), int32(8))
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									v151 = int32(m.ExcTag)
									v152 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v2
									F___cxa_guard_abort(m, int32(27462636))
									mBase = m.M
									v157 = m.ExcPending
									if v157 != 0 {
									} else {
										{
											m.ExcTag = uint32(v151)
											m.ExcVals[0] = uint64(v152)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v44 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463448), int32(16510152), int32(5))
									mBase = m.M
									v45 = m.ExcPending
									if v45 != 0 {
										v151 = int32(m.ExcTag)
										v152 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v2
										F___cxa_guard_abort(m, int32(27462636))
										mBase = m.M
										v157 = m.ExcPending
										if v157 != 0 {
										} else {
											{
												m.ExcTag = uint32(v151)
												m.ExcVals[0] = uint64(v152)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v49 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463460), int32(16510176), int32(5))
										mBase = m.M
										v50 = m.ExcPending
										if v50 != 0 {
											v151 = int32(m.ExcTag)
											v152 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v2
											F___cxa_guard_abort(m, int32(27462636))
											mBase = m.M
											v157 = m.ExcPending
											if v157 != 0 {
											} else {
												{
													m.ExcTag = uint32(v151)
													m.ExcVals[0] = uint64(v152)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v54 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463472), int32(16510200), int32(3))
											mBase = m.M
											v55 = m.ExcPending
											if v55 != 0 {
												v151 = int32(m.ExcTag)
												v152 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v2
												F___cxa_guard_abort(m, int32(27462636))
												mBase = m.M
												v157 = m.ExcPending
												if v157 != 0 {
												} else {
													{
														m.ExcTag = uint32(v151)
														m.ExcVals[0] = uint64(v152)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v59 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463484), int32(16510216), int32(4))
												mBase = m.M
												v60 = m.ExcPending
												if v60 != 0 {
													v151 = int32(m.ExcTag)
													v152 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v2
													F___cxa_guard_abort(m, int32(27462636))
													mBase = m.M
													v157 = m.ExcPending
													if v157 != 0 {
													} else {
														{
															m.ExcTag = uint32(v151)
															m.ExcVals[0] = uint64(v152)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v64 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463496), int32(16510236), int32(4))
													mBase = m.M
													v65 = m.ExcPending
													if v65 != 0 {
														v151 = int32(m.ExcTag)
														v152 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v2
														F___cxa_guard_abort(m, int32(27462636))
														mBase = m.M
														v157 = m.ExcPending
														if v157 != 0 {
														} else {
															{
																m.ExcTag = uint32(v151)
																m.ExcVals[0] = uint64(v152)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v69 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463508), int32(16510256), int32(6))
														mBase = m.M
														v70 = m.ExcPending
														if v70 != 0 {
															v151 = int32(m.ExcTag)
															v152 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v2
															F___cxa_guard_abort(m, int32(27462636))
															mBase = m.M
															v157 = m.ExcPending
															if v157 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v151)
																	m.ExcVals[0] = uint64(v152)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v74 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463520), int32(16510284), int32(9))
															mBase = m.M
															v75 = m.ExcPending
															if v75 != 0 {
																v151 = int32(m.ExcTag)
																v152 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v2
																F___cxa_guard_abort(m, int32(27462636))
																mBase = m.M
																v157 = m.ExcPending
																if v157 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v151)
																		m.ExcVals[0] = uint64(v152)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v79 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463532), int32(16510324), int32(7))
																mBase = m.M
																v80 = m.ExcPending
																if v80 != 0 {
																	v151 = int32(m.ExcTag)
																	v152 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v2
																	F___cxa_guard_abort(m, int32(27462636))
																	mBase = m.M
																	v157 = m.ExcPending
																	if v157 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v151)
																			m.ExcVals[0] = uint64(v152)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	v84 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463544), int32(16510356), int32(8))
																	mBase = m.M
																	v85 = m.ExcPending
																	if v85 != 0 {
																		v151 = int32(m.ExcTag)
																		v152 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v2
																		F___cxa_guard_abort(m, int32(27462636))
																		mBase = m.M
																		v157 = m.ExcPending
																		if v157 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v151)
																				m.ExcVals[0] = uint64(v152)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v89 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463556), int32(16510392), int32(8))
																		mBase = m.M
																		v90 = m.ExcPending
																		if v90 != 0 {
																			v151 = int32(m.ExcTag)
																			v152 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v2
																			F___cxa_guard_abort(m, int32(27462636))
																			mBase = m.M
																			v157 = m.ExcPending
																			if v157 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v151)
																					m.ExcVals[0] = uint64(v152)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			v94 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463568), int32(16510428), int32(3))
																			mBase = m.M
																			v95 = m.ExcPending
																			if v95 != 0 {
																				v151 = int32(m.ExcTag)
																				v152 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v2
																				F___cxa_guard_abort(m, int32(27462636))
																				mBase = m.M
																				v157 = m.ExcPending
																				if v157 != 0 {
																				} else {
																					{
																						m.ExcTag = uint32(v151)
																						m.ExcVals[0] = uint64(v152)
																						m.ExcPending = 1
																					}
																				}
																				return int32(0)
																			} else {
																				v99 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463580), int32(16510444), int32(3))
																				mBase = m.M
																				v100 = m.ExcPending
																				if v100 != 0 {
																					v151 = int32(m.ExcTag)
																					v152 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v2
																					F___cxa_guard_abort(m, int32(27462636))
																					mBase = m.M
																					v157 = m.ExcPending
																					if v157 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v151)
																							m.ExcVals[0] = uint64(v152)
																							m.ExcPending = 1
																						}
																					}
																					return int32(0)
																				} else {
																					v104 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463592), int32(16510460), int32(3))
																					mBase = m.M
																					v105 = m.ExcPending
																					if v105 != 0 {
																						v151 = int32(m.ExcTag)
																						v152 = int64(m.ExcVals[0])
																						m.ExcPending = 0
																						m.G0 = v2
																						F___cxa_guard_abort(m, int32(27462636))
																						mBase = m.M
																						v157 = m.ExcPending
																						if v157 != 0 {
																						} else {
																							{
																								m.ExcTag = uint32(v151)
																								m.ExcVals[0] = uint64(v152)
																								m.ExcPending = 1
																							}
																						}
																						return int32(0)
																					} else {
																						v109 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463604), int32(16510476), int32(3))
																						mBase = m.M
																						v110 = m.ExcPending
																						if v110 != 0 {
																							v151 = int32(m.ExcTag)
																							v152 = int64(m.ExcVals[0])
																							m.ExcPending = 0
																							m.G0 = v2
																							F___cxa_guard_abort(m, int32(27462636))
																							mBase = m.M
																							v157 = m.ExcPending
																							if v157 != 0 {
																							} else {
																								{
																									m.ExcTag = uint32(v151)
																									m.ExcVals[0] = uint64(v152)
																									m.ExcPending = 1
																								}
																							}
																							return int32(0)
																						} else {
																							v114 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463616), int32(16510200), int32(3))
																							mBase = m.M
																							v115 = m.ExcPending
																							if v115 != 0 {
																								v151 = int32(m.ExcTag)
																								v152 = int64(m.ExcVals[0])
																								m.ExcPending = 0
																								m.G0 = v2
																								F___cxa_guard_abort(m, int32(27462636))
																								mBase = m.M
																								v157 = m.ExcPending
																								if v157 != 0 {
																								} else {
																									{
																										m.ExcTag = uint32(v151)
																										m.ExcVals[0] = uint64(v152)
																										m.ExcPending = 1
																									}
																								}
																								return int32(0)
																							} else {
																								v119 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463628), int32(16510492), int32(3))
																								mBase = m.M
																								v120 = m.ExcPending
																								if v120 != 0 {
																									v151 = int32(m.ExcTag)
																									v152 = int64(m.ExcVals[0])
																									m.ExcPending = 0
																									m.G0 = v2
																									F___cxa_guard_abort(m, int32(27462636))
																									mBase = m.M
																									v157 = m.ExcPending
																									if v157 != 0 {
																									} else {
																										{
																											m.ExcTag = uint32(v151)
																											m.ExcVals[0] = uint64(v152)
																											m.ExcPending = 1
																										}
																									}
																									return int32(0)
																								} else {
																									v124 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463640), int32(16510508), int32(3))
																									mBase = m.M
																									v125 = m.ExcPending
																									if v125 != 0 {
																										v151 = int32(m.ExcTag)
																										v152 = int64(m.ExcVals[0])
																										m.ExcPending = 0
																										m.G0 = v2
																										F___cxa_guard_abort(m, int32(27462636))
																										mBase = m.M
																										v157 = m.ExcPending
																										if v157 != 0 {
																										} else {
																											{
																												m.ExcTag = uint32(v151)
																												m.ExcVals[0] = uint64(v152)
																												m.ExcPending = 1
																											}
																										}
																										return int32(0)
																									} else {
																										v129 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463652), int32(16510524), int32(3))
																										mBase = m.M
																										v130 = m.ExcPending
																										if v130 != 0 {
																											v151 = int32(m.ExcTag)
																											v152 = int64(m.ExcVals[0])
																											m.ExcPending = 0
																											m.G0 = v2
																											F___cxa_guard_abort(m, int32(27462636))
																											mBase = m.M
																											v157 = m.ExcPending
																											if v157 != 0 {
																											} else {
																												{
																													m.ExcTag = uint32(v151)
																													m.ExcVals[0] = uint64(v152)
																													m.ExcPending = 1
																												}
																											}
																											return int32(0)
																										} else {
																											v134 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463664), int32(16510540), int32(3))
																											mBase = m.M
																											v135 = m.ExcPending
																											if v135 != 0 {
																												v151 = int32(m.ExcTag)
																												v152 = int64(m.ExcVals[0])
																												m.ExcPending = 0
																												m.G0 = v2
																												F___cxa_guard_abort(m, int32(27462636))
																												mBase = m.M
																												v157 = m.ExcPending
																												if v157 != 0 {
																												} else {
																													{
																														m.ExcTag = uint32(v151)
																														m.ExcVals[0] = uint64(v152)
																														m.ExcPending = 1
																													}
																												}
																												return int32(0)
																											} else {
																												v139 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463676), int32(16510556), int32(3))
																												mBase = m.M
																												v140 = m.ExcPending
																												if v140 != 0 {
																													v151 = int32(m.ExcTag)
																													v152 = int64(m.ExcVals[0])
																													m.ExcPending = 0
																													m.G0 = v2
																													F___cxa_guard_abort(m, int32(27462636))
																													mBase = m.M
																													v157 = m.ExcPending
																													if v157 != 0 {
																													} else {
																														{
																															m.ExcTag = uint32(v151)
																															m.ExcVals[0] = uint64(v152)
																															m.ExcPending = 1
																														}
																													}
																													return int32(0)
																												} else {
																													v144 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463688), int32(16510572), int32(3))
																													mBase = m.M
																													v145 = m.ExcPending
																													if v145 != 0 {
																														v151 = int32(m.ExcTag)
																														v152 = int64(m.ExcVals[0])
																														m.ExcPending = 0
																														m.G0 = v2
																														F___cxa_guard_abort(m, int32(27462636))
																														mBase = m.M
																														v157 = m.ExcPending
																														if v157 != 0 {
																														} else {
																															{
																																m.ExcTag = uint32(v151)
																																m.ExcVals[0] = uint64(v152)
																																m.ExcPending = 1
																															}
																														}
																														return int32(0)
																													} else {
																														v149 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463700), int32(16510588), int32(3))
																														mBase = m.M
																														v150 = m.ExcPending
																														if v150 != 0 {
																															v151 = int32(m.ExcTag)
																															v152 = int64(m.ExcVals[0])
																															m.ExcPending = 0
																															m.G0 = v2
																															F___cxa_guard_abort(m, int32(27462636))
																															mBase = m.M
																															v157 = m.ExcPending
																															if v157 != 0 {
																															} else {
																																{
																																	m.ExcTag = uint32(v151)
																																	m.ExcVals[0] = uint64(v152)
																																	m.ExcPending = 1
																																}
																															}
																															return int32(0)
																														} else {
																															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462632, 0, 4))) = int32(27463424)
																															F___cxa_guard_release(m, int32(27462636))
																															mBase = m.M
																															v164 = m.ExcPending
																															if v164 != 0 {
																																return int32(0)
																															} else {
																																v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462632, 0, 4)))
																																return v166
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
							}
						} else {
							F___cxa_atexit(m, int32(6973))
							mBase = m.M
							v27 = m.ExcPending
							if v27 != 0 {
								v151 = int32(m.ExcTag)
								v152 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v2
								F___cxa_guard_abort(m, int32(27462636))
								mBase = m.M
								v157 = m.ExcPending
								if v157 != 0 {
								} else {
									{
										m.ExcTag = uint32(v151)
										m.ExcVals[0] = uint64(v152)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								F___cxa_guard_release(m, int32(27463712))
								mBase = m.M
								v30 = m.ExcPending
								if v30 != 0 {
									v151 = int32(m.ExcTag)
									v152 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v2
									F___cxa_guard_abort(m, int32(27462636))
									mBase = m.M
									v157 = m.ExcPending
									if v157 != 0 {
									} else {
										{
											m.ExcTag = uint32(v151)
											m.ExcVals[0] = uint64(v152)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v34 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463424), int32(16510084), int32(7))
									mBase = m.M
									v35 = m.ExcPending
									if v35 != 0 {
										v151 = int32(m.ExcTag)
										v152 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v2
										F___cxa_guard_abort(m, int32(27462636))
										mBase = m.M
										v157 = m.ExcPending
										if v157 != 0 {
										} else {
											{
												m.ExcTag = uint32(v151)
												m.ExcVals[0] = uint64(v152)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v39 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463436), int32(16510116), int32(8))
										mBase = m.M
										v40 = m.ExcPending
										if v40 != 0 {
											v151 = int32(m.ExcTag)
											v152 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v2
											F___cxa_guard_abort(m, int32(27462636))
											mBase = m.M
											v157 = m.ExcPending
											if v157 != 0 {
											} else {
												{
													m.ExcTag = uint32(v151)
													m.ExcVals[0] = uint64(v152)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v44 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463448), int32(16510152), int32(5))
											mBase = m.M
											v45 = m.ExcPending
											if v45 != 0 {
												v151 = int32(m.ExcTag)
												v152 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v2
												F___cxa_guard_abort(m, int32(27462636))
												mBase = m.M
												v157 = m.ExcPending
												if v157 != 0 {
												} else {
													{
														m.ExcTag = uint32(v151)
														m.ExcVals[0] = uint64(v152)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v49 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463460), int32(16510176), int32(5))
												mBase = m.M
												v50 = m.ExcPending
												if v50 != 0 {
													v151 = int32(m.ExcTag)
													v152 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v2
													F___cxa_guard_abort(m, int32(27462636))
													mBase = m.M
													v157 = m.ExcPending
													if v157 != 0 {
													} else {
														{
															m.ExcTag = uint32(v151)
															m.ExcVals[0] = uint64(v152)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v54 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463472), int32(16510200), int32(3))
													mBase = m.M
													v55 = m.ExcPending
													if v55 != 0 {
														v151 = int32(m.ExcTag)
														v152 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v2
														F___cxa_guard_abort(m, int32(27462636))
														mBase = m.M
														v157 = m.ExcPending
														if v157 != 0 {
														} else {
															{
																m.ExcTag = uint32(v151)
																m.ExcVals[0] = uint64(v152)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v59 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463484), int32(16510216), int32(4))
														mBase = m.M
														v60 = m.ExcPending
														if v60 != 0 {
															v151 = int32(m.ExcTag)
															v152 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v2
															F___cxa_guard_abort(m, int32(27462636))
															mBase = m.M
															v157 = m.ExcPending
															if v157 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v151)
																	m.ExcVals[0] = uint64(v152)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v64 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463496), int32(16510236), int32(4))
															mBase = m.M
															v65 = m.ExcPending
															if v65 != 0 {
																v151 = int32(m.ExcTag)
																v152 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v2
																F___cxa_guard_abort(m, int32(27462636))
																mBase = m.M
																v157 = m.ExcPending
																if v157 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v151)
																		m.ExcVals[0] = uint64(v152)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v69 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463508), int32(16510256), int32(6))
																mBase = m.M
																v70 = m.ExcPending
																if v70 != 0 {
																	v151 = int32(m.ExcTag)
																	v152 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v2
																	F___cxa_guard_abort(m, int32(27462636))
																	mBase = m.M
																	v157 = m.ExcPending
																	if v157 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v151)
																			m.ExcVals[0] = uint64(v152)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	v74 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463520), int32(16510284), int32(9))
																	mBase = m.M
																	v75 = m.ExcPending
																	if v75 != 0 {
																		v151 = int32(m.ExcTag)
																		v152 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v2
																		F___cxa_guard_abort(m, int32(27462636))
																		mBase = m.M
																		v157 = m.ExcPending
																		if v157 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v151)
																				m.ExcVals[0] = uint64(v152)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v79 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463532), int32(16510324), int32(7))
																		mBase = m.M
																		v80 = m.ExcPending
																		if v80 != 0 {
																			v151 = int32(m.ExcTag)
																			v152 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v2
																			F___cxa_guard_abort(m, int32(27462636))
																			mBase = m.M
																			v157 = m.ExcPending
																			if v157 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v151)
																					m.ExcVals[0] = uint64(v152)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			v84 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463544), int32(16510356), int32(8))
																			mBase = m.M
																			v85 = m.ExcPending
																			if v85 != 0 {
																				v151 = int32(m.ExcTag)
																				v152 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v2
																				F___cxa_guard_abort(m, int32(27462636))
																				mBase = m.M
																				v157 = m.ExcPending
																				if v157 != 0 {
																				} else {
																					{
																						m.ExcTag = uint32(v151)
																						m.ExcVals[0] = uint64(v152)
																						m.ExcPending = 1
																					}
																				}
																				return int32(0)
																			} else {
																				v89 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463556), int32(16510392), int32(8))
																				mBase = m.M
																				v90 = m.ExcPending
																				if v90 != 0 {
																					v151 = int32(m.ExcTag)
																					v152 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v2
																					F___cxa_guard_abort(m, int32(27462636))
																					mBase = m.M
																					v157 = m.ExcPending
																					if v157 != 0 {
																					} else {
																						{
																							m.ExcTag = uint32(v151)
																							m.ExcVals[0] = uint64(v152)
																							m.ExcPending = 1
																						}
																					}
																					return int32(0)
																				} else {
																					v94 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463568), int32(16510428), int32(3))
																					mBase = m.M
																					v95 = m.ExcPending
																					if v95 != 0 {
																						v151 = int32(m.ExcTag)
																						v152 = int64(m.ExcVals[0])
																						m.ExcPending = 0
																						m.G0 = v2
																						F___cxa_guard_abort(m, int32(27462636))
																						mBase = m.M
																						v157 = m.ExcPending
																						if v157 != 0 {
																						} else {
																							{
																								m.ExcTag = uint32(v151)
																								m.ExcVals[0] = uint64(v152)
																								m.ExcPending = 1
																							}
																						}
																						return int32(0)
																					} else {
																						v99 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463580), int32(16510444), int32(3))
																						mBase = m.M
																						v100 = m.ExcPending
																						if v100 != 0 {
																							v151 = int32(m.ExcTag)
																							v152 = int64(m.ExcVals[0])
																							m.ExcPending = 0
																							m.G0 = v2
																							F___cxa_guard_abort(m, int32(27462636))
																							mBase = m.M
																							v157 = m.ExcPending
																							if v157 != 0 {
																							} else {
																								{
																									m.ExcTag = uint32(v151)
																									m.ExcVals[0] = uint64(v152)
																									m.ExcPending = 1
																								}
																							}
																							return int32(0)
																						} else {
																							v104 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463592), int32(16510460), int32(3))
																							mBase = m.M
																							v105 = m.ExcPending
																							if v105 != 0 {
																								v151 = int32(m.ExcTag)
																								v152 = int64(m.ExcVals[0])
																								m.ExcPending = 0
																								m.G0 = v2
																								F___cxa_guard_abort(m, int32(27462636))
																								mBase = m.M
																								v157 = m.ExcPending
																								if v157 != 0 {
																								} else {
																									{
																										m.ExcTag = uint32(v151)
																										m.ExcVals[0] = uint64(v152)
																										m.ExcPending = 1
																									}
																								}
																								return int32(0)
																							} else {
																								v109 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463604), int32(16510476), int32(3))
																								mBase = m.M
																								v110 = m.ExcPending
																								if v110 != 0 {
																									v151 = int32(m.ExcTag)
																									v152 = int64(m.ExcVals[0])
																									m.ExcPending = 0
																									m.G0 = v2
																									F___cxa_guard_abort(m, int32(27462636))
																									mBase = m.M
																									v157 = m.ExcPending
																									if v157 != 0 {
																									} else {
																										{
																											m.ExcTag = uint32(v151)
																											m.ExcVals[0] = uint64(v152)
																											m.ExcPending = 1
																										}
																									}
																									return int32(0)
																								} else {
																									v114 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463616), int32(16510200), int32(3))
																									mBase = m.M
																									v115 = m.ExcPending
																									if v115 != 0 {
																										v151 = int32(m.ExcTag)
																										v152 = int64(m.ExcVals[0])
																										m.ExcPending = 0
																										m.G0 = v2
																										F___cxa_guard_abort(m, int32(27462636))
																										mBase = m.M
																										v157 = m.ExcPending
																										if v157 != 0 {
																										} else {
																											{
																												m.ExcTag = uint32(v151)
																												m.ExcVals[0] = uint64(v152)
																												m.ExcPending = 1
																											}
																										}
																										return int32(0)
																									} else {
																										v119 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463628), int32(16510492), int32(3))
																										mBase = m.M
																										v120 = m.ExcPending
																										if v120 != 0 {
																											v151 = int32(m.ExcTag)
																											v152 = int64(m.ExcVals[0])
																											m.ExcPending = 0
																											m.G0 = v2
																											F___cxa_guard_abort(m, int32(27462636))
																											mBase = m.M
																											v157 = m.ExcPending
																											if v157 != 0 {
																											} else {
																												{
																													m.ExcTag = uint32(v151)
																													m.ExcVals[0] = uint64(v152)
																													m.ExcPending = 1
																												}
																											}
																											return int32(0)
																										} else {
																											v124 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463640), int32(16510508), int32(3))
																											mBase = m.M
																											v125 = m.ExcPending
																											if v125 != 0 {
																												v151 = int32(m.ExcTag)
																												v152 = int64(m.ExcVals[0])
																												m.ExcPending = 0
																												m.G0 = v2
																												F___cxa_guard_abort(m, int32(27462636))
																												mBase = m.M
																												v157 = m.ExcPending
																												if v157 != 0 {
																												} else {
																													{
																														m.ExcTag = uint32(v151)
																														m.ExcVals[0] = uint64(v152)
																														m.ExcPending = 1
																													}
																												}
																												return int32(0)
																											} else {
																												v129 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463652), int32(16510524), int32(3))
																												mBase = m.M
																												v130 = m.ExcPending
																												if v130 != 0 {
																													v151 = int32(m.ExcTag)
																													v152 = int64(m.ExcVals[0])
																													m.ExcPending = 0
																													m.G0 = v2
																													F___cxa_guard_abort(m, int32(27462636))
																													mBase = m.M
																													v157 = m.ExcPending
																													if v157 != 0 {
																													} else {
																														{
																															m.ExcTag = uint32(v151)
																															m.ExcVals[0] = uint64(v152)
																															m.ExcPending = 1
																														}
																													}
																													return int32(0)
																												} else {
																													v134 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463664), int32(16510540), int32(3))
																													mBase = m.M
																													v135 = m.ExcPending
																													if v135 != 0 {
																														v151 = int32(m.ExcTag)
																														v152 = int64(m.ExcVals[0])
																														m.ExcPending = 0
																														m.G0 = v2
																														F___cxa_guard_abort(m, int32(27462636))
																														mBase = m.M
																														v157 = m.ExcPending
																														if v157 != 0 {
																														} else {
																															{
																																m.ExcTag = uint32(v151)
																																m.ExcVals[0] = uint64(v152)
																																m.ExcPending = 1
																															}
																														}
																														return int32(0)
																													} else {
																														v139 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463676), int32(16510556), int32(3))
																														mBase = m.M
																														v140 = m.ExcPending
																														if v140 != 0 {
																															v151 = int32(m.ExcTag)
																															v152 = int64(m.ExcVals[0])
																															m.ExcPending = 0
																															m.G0 = v2
																															F___cxa_guard_abort(m, int32(27462636))
																															mBase = m.M
																															v157 = m.ExcPending
																															if v157 != 0 {
																															} else {
																																{
																																	m.ExcTag = uint32(v151)
																																	m.ExcVals[0] = uint64(v152)
																																	m.ExcPending = 1
																																}
																															}
																															return int32(0)
																														} else {
																															v144 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463688), int32(16510572), int32(3))
																															mBase = m.M
																															v145 = m.ExcPending
																															if v145 != 0 {
																																v151 = int32(m.ExcTag)
																																v152 = int64(m.ExcVals[0])
																																m.ExcPending = 0
																																m.G0 = v2
																																F___cxa_guard_abort(m, int32(27462636))
																																mBase = m.M
																																v157 = m.ExcPending
																																if v157 != 0 {
																																} else {
																																	{
																																		m.ExcTag = uint32(v151)
																																		m.ExcVals[0] = uint64(v152)
																																		m.ExcPending = 1
																																	}
																																}
																																return int32(0)
																															} else {
																																v149 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463700), int32(16510588), int32(3))
																																mBase = m.M
																																v150 = m.ExcPending
																																if v150 != 0 {
																																	v151 = int32(m.ExcTag)
																																	v152 = int64(m.ExcVals[0])
																																	m.ExcPending = 0
																																	m.G0 = v2
																																	F___cxa_guard_abort(m, int32(27462636))
																																	mBase = m.M
																																	v157 = m.ExcPending
																																	if v157 != 0 {
																																	} else {
																																		{
																																			m.ExcTag = uint32(v151)
																																			m.ExcVals[0] = uint64(v152)
																																			m.ExcPending = 1
																																		}
																																	}
																																	return int32(0)
																																} else {
																																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462632, 0, 4))) = int32(27463424)
																																	F___cxa_guard_release(m, int32(27462636))
																																	mBase = m.M
																																	v164 = m.ExcPending
																																	if v164 != 0 {
																																		return int32(0)
																																	} else {
																																		v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462632, 0, 4)))
																																		return v166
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
func F__ZNKSt3__26localeeqERKS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v6 == v7 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(1)
L2:
	;
	goto L3
L3:
	;
	v12 = v6 + int32(144)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 148, 4)))
	v14 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 155, 1))))
	if v14 < int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v75
L5:
	;
	v17 = v13
	goto L7
L6:
	;
	v17 = v14
	goto L7
L7:
	;
	if v17 == int32(1) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v20 = int32(0)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v14 < v20 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v28 = int32(0)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 148, 4)))
	v30 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 155, 1))))
	if v30 < v28 {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v24 = v21
	goto L13
L12:
	;
	v24 = v12
	goto L13
L13:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v25 == int32(42) {
		v75 = v20
		goto L4
	} else {
		goto L14
	}
L14:
	;
	goto L10
L15:
	;
	v33 = v29
	goto L17
L16:
	;
	v33 = v30
	goto L17
L17:
	;
	if v17 != v33 {
		v75 = v28
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v14 < int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v38 = v35
	goto L21
L20:
	;
	v38 = v12
	goto L21
L21:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 144, 4)))
	if v30 < int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v44 = v39
	goto L24
L23:
	;
	v44 = v7 + int32(144)
	goto L24
L24:
	;
	v45 = int32(0)
	if v17 == v45 {
		v69 = v45
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v75 = base.B2i32(v69 == int32(0))
	goto L4
L26:
	;
	goto L25
L27:
	;
	v50 = v38
	v51 = v44
	v52 = v17
	goto L28
L28:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if v56 == v57 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v69 = v56 - v57
	goto L26
L30:
	;
	v59 = int32(1)
	v64 = v52 - v59
	if v64 != 0 {
		v50 = v50 + v59
		v51 = v51 + v59
		v52 = v64
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	v69 = v45
	goto L26
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_get_floating_pointIeEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v28 int32
	_ = v28
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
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
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v237 int32
	_ = v237
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int64
	_ = v296
	var v297 int64
	_ = v297
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v387 int32
	_ = v387
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v492 int32
	_ = v492
	var v493 int64
	_ = v493
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v511 int64
	_ = v511
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v528 int64
	_ = v528
	var v535 int32
	_ = v535
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v555 int64
	_ = v555
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v572 int64
	_ = v572
	v13 = m.G0
	v15 = v13 - int32(272)
	m.G0 = v15
	F__ZNSt3__29__num_getIcE19__stage2_float_prepERNS_8ios_baseEPcRcS5_(m, v15+int32(224), l3, v15+int32(240), v15+int32(239), v15+int32(238))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(216))), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 8))) = int64(0)
	goto L5
L3:
	;
	v540 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))))
	if v540 < int32(0) {
		goto L174
	} else {
		goto L175
	}
L4:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v535 | int32(2)
	goto L3
L5:
	;
	v39 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(208), int32(10), int32(0))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v467^base.B2i32(v478 == int32(-1)) != 0 {
		goto L3
	} else {
		goto L173
	}
L7:
	;
	v492 = int32(m.ExcTag)
	v493 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v496 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))))
	if v496 < int32(0) {
		goto L159
	} else {
		goto L160
	}
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4)))
	v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))))
	if v44 < int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v47 = v41
	goto L11
L10:
	;
	v47 = v15 + int32(208)
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v15 + int32(32)
	v52 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v52
	v54 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 23, 1))) = uint8(v54)
	v56 = int32(69)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 22, 1))) = uint8(v56)
	v59 = v52
	v60 = l1
	v61 = l2
	v62 = v47
	goto L12
L12:
	;
	if v60 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 228, 4)))
	v270 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 235, 1))))
	if v270 < int32(0) {
		goto L101
	} else {
		goto L102
	}
L14:
	;
	if v61 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L15:
	;
	v87 = int32(0)
	v88 = int32(1)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
	if v75 != v76 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v87 = v60
	v88 = int32(0)
	goto L14
L19:
	;
	goto L20
L20:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 36, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, v60)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L7
	} else {
		goto L21
	}
L21:
	;
	v85 = base.B2i32(v82 == int32(-1))
	if v82 == int32(-1) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v86 = int32(0)
	goto L24
L23:
	;
	v86 = v60
	goto L24
L24:
	;
	v87 = v86
	v88 = v85
	goto L14
L25:
	;
	goto L13
L26:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 212, 4)))
	v112 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))))
	if v112 < int32(0) {
		goto L40
	} else {
		goto L41
	}
L27:
	;
	v91 = int32(0)
	if v88 == v91 {
		v108 = v91
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
	if v94 != v95 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v263 = v91
	v264 = v62
	goto L25
L31:
	;
	if v88 == int32(0) {
		v263 = v61
		v264 = v62
		goto L25
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 36, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v61)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L7
	} else {
		goto L35
	}
L34:
	;
	v108 = v61
	goto L26
L35:
	;
	v105 = base.B2i32(v102 == int32(-1))
	if v102 == int32(-1) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v106 = int32(0)
	goto L38
L37:
	;
	v106 = v61
	goto L38
L38:
	;
	if v88 == v105 {
		v263 = v106
		v264 = v62
		goto L25
	} else {
		goto L39
	}
L39:
	;
	v108 = v106
	goto L26
L40:
	;
	v115 = v111
	goto L42
L41:
	;
	v115 = v112
	goto L42
L42:
	;
	if v110 == v62+v115 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	if int32(0) < v115 {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v181 = v62
	goto L45
L45:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v185 == v186 {
		goto L74
	} else {
		goto L75
	}
L46:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4)))
	v145 = v141&int32(2147483647) - int32(1)
	v147 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))))
	v149 = base.B2i32(v147 < int32(0))
	if v147 < int32(0) {
		goto L56
	} else {
		goto L57
	}
L47:
	;
	v123 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(208), v115, int32(0))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L7
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v126 = v115 << (uint(int32(1)) % 32)
	if v112 < int32(0) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L46
L51:
	;
	v138 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v136)), 0, 1))) = uint8(v138)
	goto L46
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 212, 4))) = v126
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4)))
	v136 = v130
	goto L51
L53:
	;
	goto L54
L54:
	;
	v132 = v126 & int32(126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))) = uint8(v132)
	v136 = v15 + int32(208)
	goto L51
L55:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4)))
	v175 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))))
	if v175 < int32(0) {
		goto L70
	} else {
		goto L71
	}
L56:
	;
	v150 = v145
	goto L58
L57:
	;
	v150 = int32(10)
	goto L58
L58:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 212, 4)))
	if v147 < int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v152 = v151
	goto L61
L60:
	;
	v152 = v147
	goto L61
L61:
	;
	if base.Ui32(v152) < base.Ui32(v150) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v158 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v15+int32(208), v150-v152, int32(0))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L7
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	if v147 < int32(0) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L55
L66:
	;
	v170 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v150)), 0, 1))) = uint8(v170)
	goto L55
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 212, 4))) = v145
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4)))
	v168 = v163
	goto L66
L68:
	;
	goto L69
L69:
	;
	v164 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 219, 1))) = uint8(v164)
	v168 = v15 + int32(208)
	goto L66
L70:
	;
	v178 = v172
	goto L72
L71:
	;
	v178 = v15 + int32(208)
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4))) = v178 + v115
	v181 = v178
	goto L45
L73:
	;
	v201 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 239, 1))))
	v202 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 238, 1))))
	v213 = F__ZNSt3__29__num_getIcE19__stage2_float_loopEcRbRcPcRS4_ccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjS4_(m, base.I32_extend8_s(v193), v15+int32(23), v15+int32(22), v181, v15+int32(204), v201, v202, v15+int32(224), v15+int32(32), v15+int32(28), v15+int32(24), v15+int32(240))
	mBase = m.M
	if v213 != 0 {
		v263 = v108
		v264 = v181
		goto L25
	} else {
		goto L78
	}
L74:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 36, 4)))
	v190 = m.T0[v189].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L7
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	v193 = v192
	goto L73
L77:
	;
	v193 = v190
	goto L73
L78:
	;
	if v59&int32(1) != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v252 == v253 {
		goto L96
	} else {
		goto L97
	}
L80:
	;
	v248 = int32(1)
	goto L79
L81:
	;
	goto L82
L82:
	;
	v217 = int32(0)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4)))
	v219 = v218 - v181
	if v219 <= v217 {
		v248 = v217
		goto L79
	} else {
		goto L83
	}
L83:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	v224 = v222 - int32(43)
	switch v224 {
	case 0, 2:
		goto L84
	default:
		goto L85
	}
L84:
	;
	if v219 == int32(1) {
		v248 = v217
		goto L79
	} else {
		goto L90
	}
L85:
	;
	if v222 == int32(46) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v248 = int32(1)
	goto L79
L87:
	;
	goto L88
L88:
	;
	if base.Ui32(int32(10)) <= base.Ui32((v222-int32(48))&int32(255)) {
		v263 = v108
		v264 = v181
		goto L25
	} else {
		goto L89
	}
L89:
	;
	v248 = int32(1)
	goto L79
L90:
	;
	switch v224 {
	case 0, 2:
		goto L91
	default:
		v248 = v217
		goto L79
	}
L91:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 1, 1))))
	if v237 == int32(46) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v248 = int32(1)
	goto L79
L93:
	;
	goto L94
L94:
	;
	if base.Ui32(int32(9)) < base.Ui32((v237-int32(48))&int32(255)) {
		v263 = v108
		v264 = v181
		goto L25
	} else {
		goto L95
	}
L95:
	;
	v248 = int32(1)
	goto L79
L96:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 40, 4)))
	v257 = m.T0[v256].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L7
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))) = v252 + int32(1)
	v59 = v248
	v60 = v87
	v61 = v108
	v62 = v181
	goto L12
L99:
	;
	v59 = v248
	v60 = v87
	v61 = v108
	v62 = v181
	goto L12
L100:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 204, 4)))
	F__ZNSt3__215__num_get_floatB8ne200100IeEET_PKcS3_Rj(m, v15, v264, v293, l4)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L7
	} else {
		goto L107
	}
L101:
	;
	v273 = v269
	goto L103
L102:
	;
	v273 = v270
	goto L103
L103:
	;
	if v273 == int32(0) {
		goto L100
	} else {
		goto L104
	}
L104:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 23, 1))))
	if v276&int32(1) == int32(0) {
		goto L100
	} else {
		goto L105
	}
L105:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	if int32(159) < v281-(v15+int32(32)) {
		goto L100
	} else {
		goto L106
	}
L106:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = v281 + int32(4)
	goto L100
L107:
	;
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8)))
	v297 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v297
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 8))) = v296
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	if v301-(v15+int32(32)) < int32(5) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	if v87 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L109:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 228, 4)))
	v308 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 235, 1))))
	if v308 < int32(0) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v311 = v307
	goto L112
L111:
	;
	v311 = v308
	goto L112
L112:
	;
	if v311 == int32(0) {
		goto L108
	} else {
		goto L113
	}
L113:
	;
	v315 = v301 - int32(4)
	if v15+int32(32) == v301 {
		v346 = v308
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
	v363 = base.B2i32(base.I32_extend8_s(v346) < int32(0))
	if base.I32_extend8_s(v346) < int32(0) {
		goto L120
	} else {
		goto L121
	}
L115:
	;
	if base.Ui32(v315) <= base.Ui32(v15+int32(32)) {
		v346 = v308
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v324 = v315
	v327 = v15 + int32(32)
	goto L117
L117:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4))) = v337
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4))) = v336
	v340 = int32(4)
	v341 = v327 + v340
	v343 = v324 - v340
	if base.Ui32(v341) < base.Ui32(v343) {
		v324 = v343
		v327 = v341
		goto L117
	} else {
		goto L119
	}
L118:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 235, 1))))
	v346 = v345
	goto L114
L119:
	;
	goto L118
L120:
	;
	v364 = v358
	goto L122
L121:
	;
	v364 = v15 + int32(224)
	goto L122
L122:
	;
	if base.Ui32(v15+int32(32)) < base.Ui32(v315) {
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
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 228, 4)))
	if base.I32_extend8_s(v346) < int32(0) {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	v406 = v364
	goto L126
L126:
	;
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))))
	if base.Ui32(int32(125)) < base.Ui32((v415-int32(1))&int32(255)) {
		goto L108
	} else {
		goto L137
	}
L127:
	;
	v371 = v368
	goto L129
L128:
	;
	v371 = v346 & int32(255)
	goto L129
L129:
	;
	v375 = v15 + int32(32)
	v378 = v364
	goto L130
L130:
	;
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	if base.Ui32((v387-int32(1))&int32(255)) <= base.Ui32(int32(125)) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v406 = v399
	goto L126
L132:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
	if v394 != v387 {
		goto L123
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v399 = v378 + base.B2i32(int32(1) < v364+v371-v378)
	v401 = v375 + int32(4)
	if base.Ui32(v401) < base.Ui32(v315) {
		v375 = v401
		v378 = v399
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
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	if base.Ui32(v422-int32(1)) < base.Ui32(v415) {
		goto L108
	} else {
		goto L138
	}
L138:
	;
	goto L123
L139:
	;
	if v263 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L140:
	;
	v467 = int32(1)
	v468 = int32(0)
	goto L139
L141:
	;
	goto L142
L142:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v455 != v456 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v467 = int32(0)
	v468 = v87
	goto L139
L144:
	;
	goto L145
L145:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 36, 4)))
	v462 = m.T0[v461].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v463 = m.ExcPending
	if v463 != 0 {
		goto L7
	} else {
		goto L146
	}
L146:
	;
	v465 = base.B2i32(v462 == int32(-1))
	if v462 == int32(-1) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v466 = int32(0)
	goto L149
L148:
	;
	v466 = v87
	goto L149
L149:
	;
	v467 = v465
	v468 = v466
	goto L139
L150:
	;
	if v467 != 0 {
		goto L4
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 12, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 16, 4)))
	if v471 != v472 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	goto L3
L154:
	;
	if v467 == int32(0) {
		goto L4
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 36, 4)))
	v478 = m.T0[v477].(func(*base.Module, int32) int32)(m, v263)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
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
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4)))
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4)))
	if v500 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L160:
	;
	goto L161
L161:
	;
	v513 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 235, 1))))
	if v513 < int32(0) {
		goto L166
	} else {
		goto L167
	}
L162:
	;
	goto L161
L163:
	;
	F_dlfree(m, v500)
	mBase = m.M
	goto L162
L164:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v504 == int32(0) {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v508 = F_malloc_usable_size(m, v500)
	mBase = m.M
	v511 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v508))
	goto L163
L166:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 232, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
	if v517 == int32(0) {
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
		m.ExcTag = uint32(v492)
		m.ExcVals[0] = uint64(v493)
		m.ExcPending = 1
	}
	goto L1
L169:
	;
	goto L168
L170:
	;
	F_dlfree(m, v517)
	mBase = m.M
	goto L169
L171:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v521 == int32(0) {
		goto L170
	} else {
		goto L172
	}
L172:
	;
	v525 = F_malloc_usable_size(m, v517)
	mBase = m.M
	v528 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v525))
	goto L170
L173:
	;
	goto L4
L174:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 208, 4)))
	if v544 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L175:
	;
	goto L176
L176:
	;
	v557 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 235, 1))))
	if v557 < int32(0) {
		goto L181
	} else {
		goto L182
	}
L177:
	;
	goto L176
L178:
	;
	F_dlfree(m, v544)
	mBase = m.M
	goto L177
L179:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v548 == int32(0) {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v552 = F_malloc_usable_size(m, v544)
	mBase = m.M
	v555 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v552))
	goto L178
L181:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 232, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
	if v561 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L182:
	;
	goto L183
L183:
	;
	m.G0 = v15 + int32(272)
	return v468
L184:
	;
	goto L183
L185:
	;
	F_dlfree(m, v561)
	mBase = m.M
	goto L184
L186:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v565 == int32(0) {
		goto L185
	} else {
		goto L187
	}
L187:
	;
	v569 = F_malloc_usable_size(m, v561)
	mBase = m.M
	v572 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v569))
	goto L185
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_get_floating_pointIfEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v292 float32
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
	v292 = F__ZNSt3__215__num_get_floatB8ne200100IfEET_PKcS3_Rj(m, v262, v291, l4)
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
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v292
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
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_getES4_S4_RNS_8ios_baseERjRe(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_get_floating_pointIeEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_getES4_S4_RNS_8ios_baseERjRx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE15__do_get_signedIxEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_getES4_S4_RNS_8ios_baseERjRt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedItEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_putES4_RNS_8ios_baseEcy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IyEES4_S4_RNS_8ios_baseEcT_PKc(m, l0, l1, l2, l3, l4, int32(8576338))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IxEES4_S4_RNS_8ios_baseEwT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v146 int32
	_ = v146
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	v10 = m.G0
	v12 = v10 - int32(256)
	m.G0 = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 248, 8))) = int64(37)
	v19 = v12 + int32(248) | int32(1)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v20&int32(2048) == int32(0) {
		v37 = v19
	} else {
		v26 = v20 & int32(74)
		if v26 == int32(8) {
			v37 = v19
		} else {
			if v26 == int32(64) {
				v37 = v19
			} else {
				v31 = int32(43)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 249, 1))) = uint8(v31)
				v37 = v12 + int32(248) | int32(2)
			}
		}
	}
	if v20&int32(512) != 0 {
		v41 = int32(35)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v41)
		v45 = v37 + int32(1)
	} else {
		v45 = v37
	}
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	if v46 != 0 {
		v54 = l5 + int32(1)
		v55 = v45
		v56 = v46
		for {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v56)
			v59 = int32(1)
			v60 = v55 + v59
			v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
			if v61 != 0 {
				v54 = v54 + v59
				v55 = v60
				v56 = v61
				continue
			} else {
				break
			}
			break
		}
		v70 = v60
	} else {
		v70 = v45
	}
	v75 = v20 & int32(74)
	if v75 == int32(64) {
		v86 = int32(111)
	} else {
		if v20&int32(16384) != 0 {
			v82 = int32(88)
		} else {
			v82 = int32(120)
		}
		if v75 == int32(8) {
			v86 = v82
		} else {
			v86 = int32(100)
		}
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v86)
	v90 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v90&int32(1) != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = l4
		v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
		v125 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(224), int32(24), v122, v12+int32(248), v12)
		mBase = m.M
		v126 = m.ExcPending
		if v126 != 0 {
			return int32(0)
		} else {
			v129 = v125 + (v12 + int32(224))
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			switch v130&int32(176) - int32(16) {
			case 0:
				v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 224, 1))))
				switch v135 - int32(43) {
				case 0, 2:
					v158 = v12 + int32(224) | int32(1)
				default:
					if v125 < int32(2) {
						v158 = v12 + int32(224)
					} else {
						if v135 != int32(48) {
							v158 = v12 + int32(224)
						} else {
							v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 225, 1))))
							if v146|int32(32) != int32(120) {
								v158 = v12 + int32(224)
							} else {
								v158 = v12 + int32(224) | int32(2)
							}
						}
					}
				}
			default:
				v158 = v12 + int32(224)
			case 16:
				v158 = v129
			}
			v163 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(20), l2+int32(28))
			mBase = m.M
			F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v12+int32(224), v158, v129, v12+int32(32), v12+int32(28), v12+int32(24), v12+int32(20))
			mBase = m.M
			v175 = m.ExcPending
			if v175 != 0 {
				v176 = int32(m.ExcTag)
				v177 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v182 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
				mBase = m.M
				v183 = m.ExcPending
				if v183 != 0 {
				} else {
					{
						m.ExcTag = uint32(v176)
						m.ExcVals[0] = uint64(v177)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v187 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
				mBase = m.M
				v188 = m.ExcPending
				if v188 != 0 {
					return int32(0)
				} else {
					v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
					v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
					v193 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(32), v191, v192, l2, l3)
					mBase = m.M
					v194 = m.ExcPending
					if v194 != 0 {
						return int32(0)
					} else {
						m.G0 = v12 + int32(256)
						return v193
					}
				}
			}
		}
	} else {
		v94 = F___cxa_guard_acquire(m, int32(27462348))
		mBase = m.M
		v97 = m.ExcPending
		if v97 != 0 {
			return int32(0)
		} else {
			if v94 == int32(0) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = l4
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
				v125 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(224), int32(24), v122, v12+int32(248), v12)
				mBase = m.M
				v126 = m.ExcPending
				if v126 != 0 {
					return int32(0)
				} else {
					v129 = v125 + (v12 + int32(224))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					switch v130&int32(176) - int32(16) {
					case 0:
						v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 224, 1))))
						switch v135 - int32(43) {
						case 0, 2:
							v158 = v12 + int32(224) | int32(1)
						default:
							if v125 < int32(2) {
								v158 = v12 + int32(224)
							} else {
								if v135 != int32(48) {
									v158 = v12 + int32(224)
								} else {
									v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 225, 1))))
									if v146|int32(32) != int32(120) {
										v158 = v12 + int32(224)
									} else {
										v158 = v12 + int32(224) | int32(2)
									}
								}
							}
						}
					default:
						v158 = v12 + int32(224)
					case 16:
						v158 = v129
					}
					v163 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(20), l2+int32(28))
					mBase = m.M
					F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v12+int32(224), v158, v129, v12+int32(32), v12+int32(28), v12+int32(24), v12+int32(20))
					mBase = m.M
					v175 = m.ExcPending
					if v175 != 0 {
						v176 = int32(m.ExcTag)
						v177 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v182 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
						mBase = m.M
						v183 = m.ExcPending
						if v183 != 0 {
						} else {
							{
								m.ExcTag = uint32(v176)
								m.ExcVals[0] = uint64(v177)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v187 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
						mBase = m.M
						v188 = m.ExcPending
						if v188 != 0 {
							return int32(0)
						} else {
							v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
							v193 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(32), v191, v192, l2, l3)
							mBase = m.M
							v194 = m.ExcPending
							if v194 != 0 {
								return int32(0)
							} else {
								m.G0 = v12 + int32(256)
								return v193
							}
						}
					}
				}
			} else {
				v101 = F___newlocale(m, int32(8796173))
				mBase = m.M
				v102 = m.ExcPending
				if v102 != 0 {
					v103 = int32(m.ExcTag)
					v104 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					F___cxa_guard_abort(m, int32(27462348))
					mBase = m.M
					v109 = m.ExcPending
					if v109 != 0 {
					} else {
						{
							m.ExcTag = uint32(v103)
							m.ExcVals[0] = uint64(v104)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v101
					F___cxa_guard_release(m, int32(27462348))
					mBase = m.M
					v115 = m.ExcPending
					if v115 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = l4
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
						v125 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(224), int32(24), v122, v12+int32(248), v12)
						mBase = m.M
						v126 = m.ExcPending
						if v126 != 0 {
							return int32(0)
						} else {
							v129 = v125 + (v12 + int32(224))
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							switch v130&int32(176) - int32(16) {
							case 0:
								v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 224, 1))))
								switch v135 - int32(43) {
								case 0, 2:
									v158 = v12 + int32(224) | int32(1)
								default:
									if v125 < int32(2) {
										v158 = v12 + int32(224)
									} else {
										if v135 != int32(48) {
											v158 = v12 + int32(224)
										} else {
											v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 225, 1))))
											if v146|int32(32) != int32(120) {
												v158 = v12 + int32(224)
											} else {
												v158 = v12 + int32(224) | int32(2)
											}
										}
									}
								}
							default:
								v158 = v12 + int32(224)
							case 16:
								v158 = v129
							}
							v163 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(20), l2+int32(28))
							mBase = m.M
							F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v12+int32(224), v158, v129, v12+int32(32), v12+int32(28), v12+int32(24), v12+int32(20))
							mBase = m.M
							v175 = m.ExcPending
							if v175 != 0 {
								v176 = int32(m.ExcTag)
								v177 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v182 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
								mBase = m.M
								v183 = m.ExcPending
								if v183 != 0 {
								} else {
									{
										m.ExcTag = uint32(v176)
										m.ExcVals[0] = uint64(v177)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v187 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
								mBase = m.M
								v188 = m.ExcPending
								if v188 != 0 {
									return int32(0)
								} else {
									v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
									v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
									v193 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(32), v191, v192, l2, l3)
									mBase = m.M
									v194 = m.ExcPending
									if v194 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(256)
										return v193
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
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_put_floating_pointB8ne200100IdEES4_S4_RNS_8ios_baseEwT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int64
	_ = v145
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int64
	_ = v186
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int64
	_ = v244
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v298 int32
	_ = v298
	var v307 int32
	_ = v307
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int64
	_ = v337
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v356 int64
	_ = v356
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v369 int64
	_ = v369
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int64
	_ = v379
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v392 int64
	_ = v392
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v407 int64
	_ = v407
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v419 int64
	_ = v419
	v12 = m.G0
	v14 = v12 - int32(368)
	m.G0 = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 360, 8))) = int64(37)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v18&int32(2048) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = int32(43)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 361, 1))) = uint8(v21)
	v31 = v14 + int32(360) | int32(2)
	goto L3
L2:
	;
	v31 = v14 + int32(360) | int32(1)
	goto L3
L3:
	;
	if v18&int32(1024) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v34 = int32(35)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v34)
	v38 = v31 + int32(1)
	goto L6
L5:
	;
	v38 = v31
	goto L6
L6:
	;
	v39 = int32(260)
	v40 = v18 & v39
	if v40 != v39 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v43 = int32(10798)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v43)
	v47 = v38 + int32(2)
	goto L9
L8:
	;
	v47 = v38
	goto L9
L9:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	if v48 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v51 = v48
	v56 = l5 + int32(1)
	v58 = v47
	goto L13
L11:
	;
	v75 = v47
	goto L12
L12:
	;
	v80 = v18 & int32(16384)
	goto L17
L13:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v51)
	v63 = int32(1)
	v64 = v58 + v63
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if v65 != 0 {
		v51 = v65
		v56 = v56 + v63
		v58 = v64
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v75 = v64
	goto L12
L15:
	;
	goto L14
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	if v40 != int32(256) {
		goto L27
	} else {
		goto L28
	}
L18:
	;
	if v321 != 0 {
		goto L152
	} else {
		goto L153
	}
L19:
	;
	v378 = int32(m.ExcTag)
	v379 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	if v373 != 0 {
		goto L144
	} else {
		goto L145
	}
L20:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 316, 4)))
	v283 = v282 + v279
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	switch v284&int32(176) - int32(16) {
	case 0:
		goto L107
	default:
		goto L106
	case 16:
		v307 = v283
		goto L105
	}
L21:
	;
	if v273 == int32(-1) {
		goto L101
	} else {
		goto L102
	}
L22:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = v214
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 8))) = l4
	goto L85
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v113
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		v373 = v101
		goto L19
	} else {
		goto L84
	}
L24:
	;
	if v80 != 0 {
		goto L52
	} else {
		goto L53
	}
L25:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v96)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 316, 4))) = v14 + int32(320)
	v101 = int32(0)
	v104 = base.AtomicLoad32_8u(m, int32(27462348), v101)
	if v104&int32(1) != 0 {
		goto L22
	} else {
		goto L41
	}
L26:
	;
	if v40 == int32(260) {
		goto L24
	} else {
		goto L37
	}
L27:
	;
	if v40 != int32(4) {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	if v80 != 0 {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	if v80 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v87 = int32(70)
	goto L33
L32:
	;
	v87 = int32(102)
	goto L33
L33:
	;
	v96 = v87
	goto L25
L34:
	;
	v90 = int32(69)
	goto L36
L35:
	;
	v90 = int32(101)
	goto L36
L36:
	;
	v96 = v90
	goto L25
L37:
	;
	if v80 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v95 = int32(71)
	goto L40
L39:
	;
	v95 = int32(103)
	goto L40
L40:
	;
	v96 = v95
	goto L25
L41:
	;
	v108 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		v373 = v101
		goto L19
	} else {
		goto L42
	}
L42:
	;
	if v108 == int32(0) {
		goto L22
	} else {
		goto L43
	}
L43:
	;
	goto L44
L44:
	;
	v113 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v115 = int32(m.ExcTag)
	v116 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		v373 = v101
		goto L19
	} else {
		goto L48
	}
L47:
	;
	goto L23
L48:
	;
	goto L49
L49:
	;
	{
		m.ExcTag = uint32(v115)
		m.ExcVals[0] = uint64(v116)
		m.ExcPending = 1
	}
	goto L51
L51:
	;
	v373 = v101
	goto L19
L52:
	;
	v125 = int32(65)
	goto L54
L53:
	;
	v125 = int32(97)
	goto L54
L54:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v125)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 316, 4))) = v14 + int32(320)
	v130 = int32(0)
	v133 = base.AtomicLoad32_8u(m, int32(27462348), v130)
	if v133&int32(1) != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = l4
	goto L68
L56:
	;
	v137 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		v373 = v130
		goto L19
	} else {
		goto L57
	}
L57:
	;
	if v137 == int32(0) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L59
L59:
	;
	v142 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v142
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		v373 = v130
		goto L19
	} else {
		goto L67
	}
L61:
	;
	v144 = int32(m.ExcTag)
	v145 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		v373 = v130
		goto L19
	} else {
		goto L63
	}
L62:
	;
	goto L60
L63:
	;
	goto L64
L64:
	;
	{
		m.ExcTag = uint32(v144)
		m.ExcVals[0] = uint64(v145)
		m.ExcPending = 1
	}
	goto L66
L66:
	;
	v373 = v130
	goto L19
L67:
	;
	goto L55
L68:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	v168 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v14+int32(320), int32(30), v163, v14+int32(360), v14+int32(16))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	if v168 <= int32(29) {
		v279 = v168
		v280 = v130
		goto L20
	} else {
		goto L72
	}
L70:
	;
	v373 = v130
	goto L19
L71:
	;
	goto L69
L72:
	;
	v174 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v174&int32(1) != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = l4
	v206 = F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m, v14+int32(316), v200, v14+int32(360), v14)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		v373 = v130
		goto L19
	} else {
		goto L83
	}
L74:
	;
	v178 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		v373 = v130
		goto L19
	} else {
		goto L75
	}
L75:
	;
	if v178 == int32(0) {
		goto L73
	} else {
		goto L76
	}
L76:
	;
	goto L77
L77:
	;
	v183 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v183
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		v373 = v130
		goto L19
	} else {
		goto L82
	}
L79:
	;
	v185 = int32(m.ExcTag)
	v186 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		v373 = v130
		goto L19
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	{
		m.ExcTag = uint32(v185)
		m.ExcVals[0] = uint64(v186)
		m.ExcPending = 1
	}
	v373 = v130
	goto L19
L82:
	;
	goto L73
L83:
	;
	v271 = v130
	v273 = v206
	goto L21
L84:
	;
	goto L22
L85:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	v226 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v14+int32(320), int32(30), v221, v14+int32(360), v14+int32(48))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v226 <= int32(29) {
		v279 = v226
		v280 = v101
		goto L20
	} else {
		goto L89
	}
L87:
	;
	v373 = v101
	goto L19
L88:
	;
	goto L86
L89:
	;
	v232 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v232&int32(1) != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 8))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v259
	v268 = F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m, v14+int32(316), v258, v14+int32(360), v14+int32(32))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		v373 = v101
		goto L19
	} else {
		goto L100
	}
L91:
	;
	v236 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		v373 = v101
		goto L19
	} else {
		goto L92
	}
L92:
	;
	if v236 == int32(0) {
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L94
L94:
	;
	v241 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v241
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		v373 = v101
		goto L19
	} else {
		goto L99
	}
L96:
	;
	v243 = int32(m.ExcTag)
	v244 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		v373 = v101
		goto L19
	} else {
		goto L98
	}
L97:
	;
	goto L95
L98:
	;
	{
		m.ExcTag = uint32(v243)
		m.ExcVals[0] = uint64(v244)
		m.ExcPending = 1
	}
	v373 = v101
	goto L19
L99:
	;
	goto L90
L100:
	;
	v271 = v101
	v273 = v268
	goto L21
L101:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		v373 = v271
		goto L19
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 316, 4)))
	v279 = v273
	v280 = v278
	goto L20
L104:
	;
	goto L16
L105:
	;
	goto L113
L106:
	;
	v307 = v282
	goto L105
L107:
	;
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 1))))
	switch v289 - int32(43) {
	case 0, 2:
		goto L109
	default:
		goto L108
	}
L108:
	;
	if v279 < int32(2) {
		goto L106
	} else {
		goto L110
	}
L109:
	;
	v307 = v282 + int32(1)
	goto L105
L110:
	;
	if v289 != int32(48) {
		goto L106
	} else {
		goto L111
	}
L111:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 1, 1))))
	if v298|int32(32) != int32(120) {
		goto L106
	} else {
		goto L112
	}
L112:
	;
	v307 = v282 + int32(2)
	goto L105
L113:
	;
	if v14+int32(320) == v282 {
		goto L117
	} else {
		goto L118
	}
L114:
	;
	goto L18
L115:
	;
	v355 = int32(m.ExcTag)
	v356 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	if v353 != 0 {
		goto L137
	} else {
		goto L138
	}
L116:
	;
	v327 = F__ZNSt3__26localeC1ERKS0_(m, v14+int32(68), l2+int32(28))
	mBase = m.M
	goto L123
L117:
	;
	v321 = int32(0)
	v322 = v14 + int32(80)
	goto L116
L118:
	;
	goto L119
L119:
	;
	v316 = F___wrap_malloc(m, v279<<(uint(int32(3))%32))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		v353 = v279
		goto L115
	} else {
		goto L120
	}
L120:
	;
	if v316 != 0 {
		v321 = v316
		v322 = v316
		goto L116
	} else {
		goto L121
	}
L121:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		v353 = int32(0)
		goto L115
	} else {
		goto L122
	}
L122:
	;
	goto L16
L123:
	;
	goto L124
L124:
	;
	F__ZNSt3__29__num_putIwE23__widen_and_group_floatEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v282, v307, v283, v322, v14+int32(76), v14+int32(72), v14+int32(68))
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	goto L132
L126:
	;
	v336 = int32(m.ExcTag)
	v337 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	goto L128
L127:
	;
	goto L125
L128:
	;
	v342 = F__ZNSt3__26localeD1Ev(m, v14+int32(68))
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	{
		m.ExcTag = uint32(v336)
		m.ExcVals[0] = uint64(v337)
		m.ExcPending = 1
	}
	v353 = v321
	goto L115
L130:
	;
	v353 = v321
	goto L115
L131:
	;
	goto L129
L132:
	;
	v347 = F__ZNSt3__26localeD1Ev(m, v14+int32(68))
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4)))
	v351 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v322, v349, v350, l2, l3)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		v353 = v321
		goto L115
	} else {
		goto L136
	}
L134:
	;
	v353 = v321
	goto L115
L135:
	;
	goto L133
L136:
	;
	goto L114
L137:
	;
	if v353 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	goto L139
L139:
	;
	{
		m.ExcTag = uint32(v355)
		m.ExcVals[0] = uint64(v356)
		m.ExcPending = 1
	}
	v373 = v280
	goto L19
L140:
	;
	goto L139
L141:
	;
	F_dlfree(m, v353)
	mBase = m.M
	goto L140
L142:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v362 == int32(0) {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v366 = F_malloc_usable_size(m, v353)
	mBase = m.M
	v369 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v366))
	goto L141
L144:
	;
	if v373 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L145:
	;
	goto L146
L146:
	;
	{
		m.ExcTag = uint32(v378)
		m.ExcVals[0] = uint64(v379)
		m.ExcPending = 1
	}
	goto L151
L147:
	;
	goto L146
L148:
	;
	F_dlfree(m, v373)
	mBase = m.M
	goto L147
L149:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v385 == int32(0) {
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v389 = F_malloc_usable_size(m, v373)
	mBase = m.M
	v392 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v389))
	goto L148
L151:
	;
	return int32(0)
L152:
	;
	if v321 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L153:
	;
	goto L154
L154:
	;
	if v280 != 0 {
		goto L159
	} else {
		goto L160
	}
L155:
	;
	goto L154
L156:
	;
	F_dlfree(m, v321)
	mBase = m.M
	goto L155
L157:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v400 == int32(0) {
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v404 = F_malloc_usable_size(m, v321)
	mBase = m.M
	v407 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v404))
	goto L156
L159:
	;
	if v280 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L160:
	;
	goto L161
L161:
	;
	m.G0 = v14 + int32(368)
	return v351
L162:
	;
	goto L161
L163:
	;
	F_dlfree(m, v280)
	mBase = m.M
	goto L162
L164:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v412 == int32(0) {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v416 = F_malloc_usable_size(m, v280)
	mBase = m.M
	v419 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v416))
	goto L163
}
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_putES4_RNS_8ios_baseEwy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IyEES4_S4_RNS_8ios_baseEwT_PKc(m, l0, l1, l2, l3, l4, int32(8576338))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE11do_get_yearES4_S4_RNS_8ios_baseERjP2tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l1
	v16 = F__ZNSt3__26localeC1ERKS0_(m, v9+int32(12), l3+int32(28))
	mBase = m.M
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(27462536)
	v22 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462536), int32(0), 4)))))
	if v22 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v9 + int32(20)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v9 + int32(28)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462536), v9+int32(24), int32(6967))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			v56 = int32(m.ExcTag)
			v57 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			v62 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
			mBase = m.M
			v65 = m.ExcPending
			if v65 != 0 {
			} else {
				{
					m.ExcTag = uint32(v56)
					m.ExcVals[0] = uint64(v57)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
			v40 = v38 - int32(1)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
			if base.Ui32(v40) < base.Ui32((v41-v42)>>(uint(int32(2))%32)) {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v40<<(uint(int32(2))%32))), 0, 4)))
				if v50 != 0 {
					v69 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return int32(0)
					} else {
						v74 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v9+int32(16), l2, l4, v50, int32(4))
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
							if v76&int32(4) == int32(0) {
								if base.Ui32(v74) < base.Ui32(int32(100)) {
									v87 = v74 + int32(1900)
								} else {
									v87 = v74
								}
								if v74 < int32(69) {
									v90 = v74 + int32(2000)
								} else {
									v90 = v87
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v90 - int32(1900)
							} else {
							}
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
							m.G0 = v9 + int32(32)
							return v94
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						v56 = int32(m.ExcTag)
						v57 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v62 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
						} else {
							{
								m.ExcTag = uint32(v56)
								m.ExcVals[0] = uint64(v57)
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
				v53 = m.ExcPending
				if v53 != 0 {
					v56 = int32(m.ExcTag)
					v57 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v62 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
					} else {
						{
							m.ExcTag = uint32(v56)
							m.ExcVals[0] = uint64(v57)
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
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
		v40 = v38 - int32(1)
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
		if base.Ui32(v40) < base.Ui32((v41-v42)>>(uint(int32(2))%32)) {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v40<<(uint(int32(2))%32))), 0, 4)))
			if v50 != 0 {
				v69 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return int32(0)
				} else {
					v74 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v9+int32(16), l2, l4, v50, int32(4))
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return int32(0)
					} else {
						v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
						if v76&int32(4) == int32(0) {
							if base.Ui32(v74) < base.Ui32(int32(100)) {
								v87 = v74 + int32(1900)
							} else {
								v87 = v74
							}
							if v74 < int32(69) {
								v90 = v74 + int32(2000)
							} else {
								v90 = v87
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v90 - int32(1900)
						} else {
						}
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
						m.G0 = v9 + int32(32)
						return v94
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					v56 = int32(m.ExcTag)
					v57 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v62 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
					} else {
						{
							m.ExcTag = uint32(v56)
							m.ExcVals[0] = uint64(v57)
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
			v53 = m.ExcPending
			if v53 != 0 {
				v56 = int32(m.ExcTag)
				v57 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v62 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
				} else {
					{
						m.ExcTag = uint32(v56)
						m.ExcVals[0] = uint64(v57)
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
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE12__get_minuteERiRS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(2))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		if int32(59) < v8 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v10 | int32(4)
			return
		} else {
			if v10&int32(4) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v10 | int32(4)
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v8
				return
			}
		}
	}
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_getES4_S4_RNS_8ios_baseERjP2tmcc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v291 int32
	_ = v291
	var v294 int64
	_ = v294
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v421 int32
	_ = v421
	var v428 int32
	_ = v428
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = l1
	v21 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(16), l3+int32(28))
	mBase = m.M
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(27462536)
	v27 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462536), int32(0), 4)))))
	if v27 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v12 + int32(24)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v12
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462536), v12+int32(28), int32(6967))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			v59 = int32(m.ExcTag)
			v60 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v12
			v65 = F__ZNSt3__26localeD1Ev(m, v12+int32(16))
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
			} else {
				{
					m.ExcTag = uint32(v59)
					m.ExcVals[0] = uint64(v60)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
			v43 = v41 - int32(1)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
			if base.Ui32(v43) < base.Ui32((v44-v45)>>(uint(int32(2))%32)) {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v43<<(uint(int32(2))%32))), 0, 4)))
				if v53 != 0 {
					v72 = F__ZNSt3__26localeD1Ev(m, v12+int32(16))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						switch l6 - int32(37) {
						case 0:
							F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE13__get_percentERS4_S4_RjRKNS_5ctypeIcEE(m, l0, v12+int32(20), l2, l4, v53)
							mBase = m.M
							v410 = m.ExcPending
							if v410 != 0 {
								return int32(0)
							} else {
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						default:
							v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v411 | int32(4)
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						case 28, 60:
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
							v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, l0+int32(8))
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								v87 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v12+int32(20), l2, v82, v82+int32(168), v53, l4, int32(0))
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									v89 = v87 - v82
									if int32(167) < v89 {
									} else {
										v93 = base.I32_div_s(v89, int32(12))
										v95 = base.I32_rem_s(v93, int32(7))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v95
									}
									v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
									v428 = v421
									m.G0 = v12 + int32(32)
									return v428
								}
							}
						case 29, 61, 67:
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
							v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, l0+int32(8))
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								return int32(0)
							} else {
								v108 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v12+int32(20), l2, v103, v103+int32(288), v53, l4, int32(0))
								mBase = m.M
								v109 = m.ExcPending
								if v109 != 0 {
									return int32(0)
								} else {
									v110 = v108 - v103
									if int32(287) < v110 {
									} else {
										v113 = int32(12)
										v114 = base.I32_div_s(v110, v113)
										v116 = base.I32_rem_s(v114, v113)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v116
									}
									v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
									v428 = v421
									m.G0 = v12 + int32(32)
									return v428
								}
							}
						case 31:
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = int64(8729435559894674725)
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v157 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v154, l2, l3, l4, l5, v12, v12+int32(8))
							mBase = m.M
							v158 = m.ExcPending
							if v158 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v157
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 33:
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = int64(7216223924729501989)
							v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v165 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v162, l2, l3, l4, l5, v12, v12+int32(8))
							mBase = m.M
							v166 = m.ExcPending
							if v166 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v165
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 35:
							v171 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(2))
							mBase = m.M
							v172 = m.ExcPending
							if v172 != 0 {
								return int32(0)
							} else {
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if int32(23) < v171 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v173 | int32(4)
								} else {
									if v173&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v173 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v171
									}
								}
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 36:
							v185 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(2))
							mBase = m.M
							v186 = m.ExcPending
							if v186 != 0 {
								return int32(0)
							} else {
								v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if base.Ui32(int32(11)) < base.Ui32(v185-int32(1)) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v187 | int32(4)
								} else {
									if v187&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v187 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v185
									}
								}
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 40:
							v231 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(2))
							mBase = m.M
							v232 = m.ExcPending
							if v232 != 0 {
								return int32(0)
							} else {
								v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if int32(59) < v231 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v233 | int32(4)
								} else {
									if v233&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v233 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v231
									}
								}
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 45:
							v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16499712, 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(4))), 0, 1))) = uint8(v305)
							v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499708, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v308
							v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v313 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v310, l2, l3, l4, l5, v12, v12+int32(5))
							mBase = m.M
							v314 = m.ExcPending
							if v314 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v313
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 46:
							v319 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(2))
							mBase = m.M
							v320 = m.ExcPending
							if v320 != 0 {
								return int32(0)
							} else {
								v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if int32(60) < v319 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v321 | int32(4)
								} else {
									if v321&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v321 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v319
									}
								}
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 47:
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = int64(5991258982297782309)
							v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v335 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v332, l2, l3, l4, l5, v12, v12+int32(8))
							mBase = m.M
							v336 = m.ExcPending
							if v336 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v335
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 51:
							v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 24, 4)))
							v361 = m.T0[v360].(func(*base.Module, int32) int32)(m, l0+int32(8))
							mBase = m.M
							v362 = m.ExcPending
							if v362 != 0 {
								return int32(0)
							} else {
								v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
								v365 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 11, 1))))
								v367 = base.B2i32(v365 < int32(0))
								if v365 < int32(0) {
									v368 = v364
								} else {
									v368 = v361
								}
								v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 4, 4)))
								if v365 < int32(0) {
									v370 = v369
								} else {
									v370 = v365
								}
								v372 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v363, l2, l3, l4, l5, v368, v368+v370)
								mBase = m.M
								v373 = m.ExcPending
								if v373 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v372
									v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
									v428 = v421
									m.G0 = v12 + int32(32)
									return v428
								}
							}
						case 52:
							v399 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(4))
							mBase = m.M
							v400 = m.ExcPending
							if v400 != 0 {
								return int32(0)
							} else {
								v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
								if v401&int32(4) != 0 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v399 - int32(1900)
								}
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 62:
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
							v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, l0+int32(8))
							mBase = m.M
							v123 = m.ExcPending
							if v123 != 0 {
								return int32(0)
							} else {
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
								v126 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 11, 1))))
								v128 = base.B2i32(v126 < int32(0))
								if v126 < int32(0) {
									v129 = v125
								} else {
									v129 = v122
								}
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
								if v126 < int32(0) {
									v131 = v130
								} else {
									v131 = v126
								}
								v133 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v124, l2, l3, l4, l5, v129, v129+v131)
								mBase = m.M
								v134 = m.ExcPending
								if v134 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v133
									v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
									v428 = v421
									m.G0 = v12 + int32(32)
									return v428
								}
							}
						case 63, 64:
							v139 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(2))
							mBase = m.M
							v140 = m.ExcPending
							if v140 != 0 {
								return int32(0)
							} else {
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if base.Ui32(int32(30)) < base.Ui32(v139-int32(1)) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v141 | int32(4)
								} else {
									if v141&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v141 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4))) = v139
									}
								}
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 69:
							v201 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(3))
							mBase = m.M
							v202 = m.ExcPending
							if v202 != 0 {
								return int32(0)
							} else {
								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if int32(365) < v201 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v203 | int32(4)
								} else {
									if v203&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v203 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4))) = v201
									}
								}
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 72:
							v215 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(2))
							mBase = m.M
							v216 = m.ExcPending
							if v216 != 0 {
								return int32(0)
							} else {
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								v219 = v215 - int32(1)
								if base.Ui32(int32(11)) < base.Ui32(v219) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v217 | int32(4)
								} else {
									if v217&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v217 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v219
									}
								}
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 73, 79:
							F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__get_white_spaceERS4_S4_RjRKNS_5ctypeIcEE(m, l0, v12+int32(20), l2, l4, v53)
							mBase = m.M
							v245 = m.ExcPending
							if v245 != 0 {
								return int32(0)
							} else {
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 75:
							v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
							v250 = m.T0[v249].(func(*base.Module, int32) int32)(m, l0+int32(8))
							mBase = m.M
							v251 = m.ExcPending
							if v251 != 0 {
								return int32(0)
							} else {
								v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4)))
								v253 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 11, 1))))
								if v253 < int32(0) {
									v256 = v252
								} else {
									v256 = v253
								}
								v257 = int32(0)
								v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 16, 4)))
								v259 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 23, 1))))
								if v259 < v257 {
									v262 = v258
								} else {
									v262 = v259
								}
								if v256 == v257-v262 {
									v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v265 | int32(4)
									v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
									v428 = v421
									m.G0 = v12 + int32(32)
									return v428
								} else {
									v274 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v12+int32(20), l2, v250, v250+int32(24), v53, l4, int32(0))
									mBase = m.M
									v275 = m.ExcPending
									if v275 != 0 {
										return int32(0)
									} else {
										v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
										if v250 != v274 {
											if v274-v250 != int32(12) {
											} else {
												if int32(11) < v276 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v276 + int32(12)
												}
											}
										} else {
											if v276 != int32(12) {
												if v274-v250 != int32(12) {
												} else {
													if int32(11) < v276 {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v276 + int32(12)
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(0)
											}
										}
										v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
										v428 = v421
										m.G0 = v12 + int32(32)
										return v428
									}
								}
							}
						case 77:
							v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499704, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 7, 4))) = v291
							v294 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499697, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v294
							v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v299 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v296, l2, l3, l4, l5, v12, v12+int32(11))
							mBase = m.M
							v300 = m.ExcPending
							if v300 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v299
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 82:
							v341 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(1))
							mBase = m.M
							v342 = m.ExcPending
							if v342 != 0 {
								return int32(0)
							} else {
								v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if int32(6) < v341 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v343 | int32(4)
								} else {
									if v343&int32(4) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v343 | int32(4)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v341
									}
								}
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						case 83:
							v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 20, 4)))
							v355 = m.T0[v354].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v352, l2, l3, l4, l5)
							mBase = m.M
							v356 = m.ExcPending
							if v356 != 0 {
								return int32(0)
							} else {
								v428 = v355
								m.G0 = v12 + int32(32)
								return v428
							}
						case 84:
							v378 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(4))
							mBase = m.M
							v379 = m.ExcPending
							if v379 != 0 {
								return int32(0)
							} else {
								v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
								if v380&int32(4) != 0 {
								} else {
									if base.Ui32(v378) < base.Ui32(int32(100)) {
										v389 = v378 + int32(1900)
									} else {
										v389 = v378
									}
									if v378 < int32(69) {
										v392 = v378 + int32(2000)
									} else {
										v392 = v389
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v392 - int32(1900)
								}
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						v59 = int32(m.ExcTag)
						v60 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v65 = F__ZNSt3__26localeD1Ev(m, v12+int32(16))
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
						} else {
							{
								m.ExcTag = uint32(v59)
								m.ExcVals[0] = uint64(v60)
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
				v56 = m.ExcPending
				if v56 != 0 {
					v59 = int32(m.ExcTag)
					v60 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v65 = F__ZNSt3__26localeD1Ev(m, v12+int32(16))
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
					} else {
						{
							m.ExcTag = uint32(v59)
							m.ExcVals[0] = uint64(v60)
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
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
		v43 = v41 - int32(1)
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
		if base.Ui32(v43) < base.Ui32((v44-v45)>>(uint(int32(2))%32)) {
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v43<<(uint(int32(2))%32))), 0, 4)))
			if v53 != 0 {
				v72 = F__ZNSt3__26localeD1Ev(m, v12+int32(16))
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					switch l6 - int32(37) {
					case 0:
						F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE13__get_percentERS4_S4_RjRKNS_5ctypeIcEE(m, l0, v12+int32(20), l2, l4, v53)
						mBase = m.M
						v410 = m.ExcPending
						if v410 != 0 {
							return int32(0)
						} else {
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					default:
						v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v411 | int32(4)
						v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
						v428 = v421
						m.G0 = v12 + int32(32)
						return v428
					case 28, 60:
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
						v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, l0+int32(8))
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							v87 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v12+int32(20), l2, v82, v82+int32(168), v53, l4, int32(0))
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								return int32(0)
							} else {
								v89 = v87 - v82
								if int32(167) < v89 {
								} else {
									v93 = base.I32_div_s(v89, int32(12))
									v95 = base.I32_rem_s(v93, int32(7))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v95
								}
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						}
					case 29, 61, 67:
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
						v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, l0+int32(8))
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return int32(0)
						} else {
							v108 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v12+int32(20), l2, v103, v103+int32(288), v53, l4, int32(0))
							mBase = m.M
							v109 = m.ExcPending
							if v109 != 0 {
								return int32(0)
							} else {
								v110 = v108 - v103
								if int32(287) < v110 {
								} else {
									v113 = int32(12)
									v114 = base.I32_div_s(v110, v113)
									v116 = base.I32_rem_s(v114, v113)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v116
								}
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						}
					case 31:
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = int64(8729435559894674725)
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
						v157 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v154, l2, l3, l4, l5, v12, v12+int32(8))
						mBase = m.M
						v158 = m.ExcPending
						if v158 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v157
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 33:
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = int64(7216223924729501989)
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
						v165 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v162, l2, l3, l4, l5, v12, v12+int32(8))
						mBase = m.M
						v166 = m.ExcPending
						if v166 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v165
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 35:
						v171 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(2))
						mBase = m.M
						v172 = m.ExcPending
						if v172 != 0 {
							return int32(0)
						} else {
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if int32(23) < v171 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v173 | int32(4)
							} else {
								if v173&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v173 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v171
								}
							}
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 36:
						v185 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(2))
						mBase = m.M
						v186 = m.ExcPending
						if v186 != 0 {
							return int32(0)
						} else {
							v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if base.Ui32(int32(11)) < base.Ui32(v185-int32(1)) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v187 | int32(4)
							} else {
								if v187&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v187 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v185
								}
							}
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 40:
						v231 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(2))
						mBase = m.M
						v232 = m.ExcPending
						if v232 != 0 {
							return int32(0)
						} else {
							v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if int32(59) < v231 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v233 | int32(4)
							} else {
								if v233&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v233 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v231
								}
							}
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 45:
						v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16499712, 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(4))), 0, 1))) = uint8(v305)
						v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499708, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v308
						v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
						v313 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v310, l2, l3, l4, l5, v12, v12+int32(5))
						mBase = m.M
						v314 = m.ExcPending
						if v314 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v313
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 46:
						v319 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(2))
						mBase = m.M
						v320 = m.ExcPending
						if v320 != 0 {
							return int32(0)
						} else {
							v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if int32(60) < v319 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v321 | int32(4)
							} else {
								if v321&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v321 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v319
								}
							}
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 47:
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = int64(5991258982297782309)
						v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
						v335 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v332, l2, l3, l4, l5, v12, v12+int32(8))
						mBase = m.M
						v336 = m.ExcPending
						if v336 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v335
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 51:
						v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 24, 4)))
						v361 = m.T0[v360].(func(*base.Module, int32) int32)(m, l0+int32(8))
						mBase = m.M
						v362 = m.ExcPending
						if v362 != 0 {
							return int32(0)
						} else {
							v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
							v365 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 11, 1))))
							v367 = base.B2i32(v365 < int32(0))
							if v365 < int32(0) {
								v368 = v364
							} else {
								v368 = v361
							}
							v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 4, 4)))
							if v365 < int32(0) {
								v370 = v369
							} else {
								v370 = v365
							}
							v372 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v363, l2, l3, l4, l5, v368, v368+v370)
							mBase = m.M
							v373 = m.ExcPending
							if v373 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v372
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						}
					case 52:
						v399 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(4))
						mBase = m.M
						v400 = m.ExcPending
						if v400 != 0 {
							return int32(0)
						} else {
							v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
							if v401&int32(4) != 0 {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v399 - int32(1900)
							}
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 62:
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 4)))
						v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, l0+int32(8))
						mBase = m.M
						v123 = m.ExcPending
						if v123 != 0 {
							return int32(0)
						} else {
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
							v126 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 11, 1))))
							v128 = base.B2i32(v126 < int32(0))
							if v126 < int32(0) {
								v129 = v125
							} else {
								v129 = v122
							}
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
							if v126 < int32(0) {
								v131 = v130
							} else {
								v131 = v126
							}
							v133 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v124, l2, l3, l4, l5, v129, v129+v131)
							mBase = m.M
							v134 = m.ExcPending
							if v134 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v133
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							}
						}
					case 63, 64:
						v139 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(2))
						mBase = m.M
						v140 = m.ExcPending
						if v140 != 0 {
							return int32(0)
						} else {
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if base.Ui32(int32(30)) < base.Ui32(v139-int32(1)) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v141 | int32(4)
							} else {
								if v141&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v141 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4))) = v139
								}
							}
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 69:
						v201 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(3))
						mBase = m.M
						v202 = m.ExcPending
						if v202 != 0 {
							return int32(0)
						} else {
							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if int32(365) < v201 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v203 | int32(4)
							} else {
								if v203&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v203 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4))) = v201
								}
							}
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 72:
						v215 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(2))
						mBase = m.M
						v216 = m.ExcPending
						if v216 != 0 {
							return int32(0)
						} else {
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v219 = v215 - int32(1)
							if base.Ui32(int32(11)) < base.Ui32(v219) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v217 | int32(4)
							} else {
								if v217&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v217 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v219
								}
							}
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 73, 79:
						F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__get_white_spaceERS4_S4_RjRKNS_5ctypeIcEE(m, l0, v12+int32(20), l2, l4, v53)
						mBase = m.M
						v245 = m.ExcPending
						if v245 != 0 {
							return int32(0)
						} else {
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 75:
						v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
						v250 = m.T0[v249].(func(*base.Module, int32) int32)(m, l0+int32(8))
						mBase = m.M
						v251 = m.ExcPending
						if v251 != 0 {
							return int32(0)
						} else {
							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4)))
							v253 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 11, 1))))
							if v253 < int32(0) {
								v256 = v252
							} else {
								v256 = v253
							}
							v257 = int32(0)
							v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 16, 4)))
							v259 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 23, 1))))
							if v259 < v257 {
								v262 = v258
							} else {
								v262 = v259
							}
							if v256 == v257-v262 {
								v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v265 | int32(4)
								v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
								v428 = v421
								m.G0 = v12 + int32(32)
								return v428
							} else {
								v274 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v12+int32(20), l2, v250, v250+int32(24), v53, l4, int32(0))
								mBase = m.M
								v275 = m.ExcPending
								if v275 != 0 {
									return int32(0)
								} else {
									v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
									if v250 != v274 {
										if v274-v250 != int32(12) {
										} else {
											if int32(11) < v276 {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v276 + int32(12)
											}
										}
									} else {
										if v276 != int32(12) {
											if v274-v250 != int32(12) {
											} else {
												if int32(11) < v276 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v276 + int32(12)
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(0)
										}
									}
									v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
									v428 = v421
									m.G0 = v12 + int32(32)
									return v428
								}
							}
						}
					case 77:
						v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499704, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 7, 4))) = v291
						v294 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16499697, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v294
						v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
						v299 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, v296, l2, l3, l4, l5, v12, v12+int32(11))
						mBase = m.M
						v300 = m.ExcPending
						if v300 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v299
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 82:
						v341 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(1))
						mBase = m.M
						v342 = m.ExcPending
						if v342 != 0 {
							return int32(0)
						} else {
							v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if int32(6) < v341 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v343 | int32(4)
							} else {
								if v343&int32(4) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v343 | int32(4)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v341
								}
							}
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					case 83:
						v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
						v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 20, 4)))
						v355 = m.T0[v354].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v352, l2, l3, l4, l5)
						mBase = m.M
						v356 = m.ExcPending
						if v356 != 0 {
							return int32(0)
						} else {
							v428 = v355
							m.G0 = v12 + int32(32)
							return v428
						}
					case 84:
						v378 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v12+int32(20), l2, l4, v53, int32(4))
						mBase = m.M
						v379 = m.ExcPending
						if v379 != 0 {
							return int32(0)
						} else {
							v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
							if v380&int32(4) != 0 {
							} else {
								if base.Ui32(v378) < base.Ui32(int32(100)) {
									v389 = v378 + int32(1900)
								} else {
									v389 = v378
								}
								if v378 < int32(69) {
									v392 = v378 + int32(2000)
								} else {
									v392 = v389
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v392 - int32(1900)
							}
							v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
							v428 = v421
							m.G0 = v12 + int32(32)
							return v428
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					v59 = int32(m.ExcTag)
					v60 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v65 = F__ZNSt3__26localeD1Ev(m, v12+int32(16))
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
					} else {
						{
							m.ExcTag = uint32(v59)
							m.ExcVals[0] = uint64(v60)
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
			v56 = m.ExcPending
			if v56 != 0 {
				v59 = int32(m.ExcTag)
				v60 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v65 = F__ZNSt3__26localeD1Ev(m, v12+int32(16))
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
				} else {
					{
						m.ExcTag = uint32(v59)
						m.ExcVals[0] = uint64(v60)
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
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE11do_get_dateES4_S4_RNS_8ios_baseERjP2tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0+int32(8))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 11, 1))))
		v18 = base.B2i32(v16 < int32(0))
		if v16 < int32(0) {
			v19 = v15
		} else {
			v19 = v11
		}
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
		if v16 < int32(0) {
			v21 = v20
		} else {
			v21 = v16
		}
		v25 = F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m, l0, l1, l2, l3, l4, l5, v19, v19+v21<<(uint(int32(2))%32))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			return v25
		}
	}
}
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE11do_get_yearES4_S4_RNS_8ios_baseERjP2tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l1
	v16 = F__ZNSt3__26localeC1ERKS0_(m, v9+int32(12), l3+int32(28))
	mBase = m.M
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(27462528)
	v22 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462528), int32(0), 4)))))
	if v22 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v9 + int32(20)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v9 + int32(28)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462528), v9+int32(24), int32(6967))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			v56 = int32(m.ExcTag)
			v57 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			v62 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
			mBase = m.M
			v65 = m.ExcPending
			if v65 != 0 {
			} else {
				{
					m.ExcTag = uint32(v56)
					m.ExcVals[0] = uint64(v57)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
			v40 = v38 - int32(1)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
			if base.Ui32(v40) < base.Ui32((v41-v42)>>(uint(int32(2))%32)) {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v40<<(uint(int32(2))%32))), 0, 4)))
				if v50 != 0 {
					v69 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						return int32(0)
					} else {
						v74 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v9+int32(16), l2, l4, v50, int32(4))
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
							if v76&int32(4) == int32(0) {
								if base.Ui32(v74) < base.Ui32(int32(100)) {
									v87 = v74 + int32(1900)
								} else {
									v87 = v74
								}
								if v74 < int32(69) {
									v90 = v74 + int32(2000)
								} else {
									v90 = v87
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v90 - int32(1900)
							} else {
							}
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
							m.G0 = v9 + int32(32)
							return v94
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						v56 = int32(m.ExcTag)
						v57 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v62 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
						} else {
							{
								m.ExcTag = uint32(v56)
								m.ExcVals[0] = uint64(v57)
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
				v53 = m.ExcPending
				if v53 != 0 {
					v56 = int32(m.ExcTag)
					v57 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v62 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
					} else {
						{
							m.ExcTag = uint32(v56)
							m.ExcVals[0] = uint64(v57)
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
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
		v40 = v38 - int32(1)
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
		if base.Ui32(v40) < base.Ui32((v41-v42)>>(uint(int32(2))%32)) {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v40<<(uint(int32(2))%32))), 0, 4)))
			if v50 != 0 {
				v69 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return int32(0)
				} else {
					v74 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, v9+int32(16), l2, l4, v50, int32(4))
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return int32(0)
					} else {
						v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
						if v76&int32(4) == int32(0) {
							if base.Ui32(v74) < base.Ui32(int32(100)) {
								v87 = v74 + int32(1900)
							} else {
								v87 = v74
							}
							if v74 < int32(69) {
								v90 = v74 + int32(2000)
							} else {
								v90 = v87
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v90 - int32(1900)
						} else {
						}
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
						m.G0 = v9 + int32(32)
						return v94
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					v56 = int32(m.ExcTag)
					v57 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v62 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
					} else {
						{
							m.ExcTag = uint32(v56)
							m.ExcVals[0] = uint64(v57)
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
			v53 = m.ExcPending
			if v53 != 0 {
				v56 = int32(m.ExcTag)
				v57 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v62 = F__ZNSt3__26localeD1Ev(m, v9+int32(12))
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
				} else {
					{
						m.ExcTag = uint32(v56)
						m.ExcVals[0] = uint64(v57)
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
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE16do_get_monthnameES4_S4_RNS_8ios_baseERjP2tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v88 int32
	_ = v88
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
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
						v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, l0+int32(8))
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return int32(0)
						} else {
							v83 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(16), l2, v78, v78+int32(288), v51, l4, int32(0))
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								v85 = v83 - v78
								if v85 <= int32(287) {
									v88 = int32(12)
									v89 = base.I32_div_s(v85, v88)
									v91 = base.I32_rem_s(v89, v88)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v91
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
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
					v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, l0+int32(8))
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return int32(0)
					} else {
						v83 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(16), l2, v78, v78+int32(288), v51, l4, int32(0))
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return int32(0)
						} else {
							v85 = v83 - v78
							if v85 <= int32(287) {
								v88 = int32(12)
								v89 = base.I32_div_s(v85, v88)
								v91 = base.I32_rem_s(v89, v88)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v91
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
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE18__get_day_year_numERiRS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(3))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		if int32(365) < v8 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v10 | int32(4)
			return
		} else {
			if v10&int32(4) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v10 | int32(4)
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v8
				return
			}
		}
	}
}
func F__ZNKSt3__29money_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_getES4_S4_bRNS_8ios_baseERjRNS_12basic_stringIcS3_NS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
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
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v221 int64
	_ = v221
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int64
	_ = v294
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v312 int64
	_ = v312
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v341 int64
	_ = v341
	var v343 int32
	_ = v343
	var v356 int32
	_ = v356
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v415 int32
	_ = v415
	var v416 int64
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int64
	_ = v425
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	v15 = m.G0
	v17 = v15 - int32(144)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = int32(6968)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v17 + int32(16)
	goto L3
L1:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4)))
	v452 = F__ZNSt3__26localeD1Ev(m, v17)
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L162
	} else {
		goto L165
	}
L2:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v446 | int32(2)
	goto L1
L3:
	;
	v29 = F__ZNSt3__26localeC1ERKS0_(m, v17, l4+int32(28))
	mBase = m.M
	goto L6
L4:
	;
	if v389^base.B2i32(v399 == int32(-1)) != 0 {
		goto L1
	} else {
		goto L164
	}
L5:
	;
	v424 = int32(m.ExcTag)
	v425 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = int32(0)
	if v423 != 0 {
		goto L155
	} else {
		goto L156
	}
L6:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4))) = int32(27462536)
	goto L7
L7:
	;
	v35 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462536), int32(0), 4)))))
	if v35 != int32(-1) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L4
L9:
	;
	v415 = int32(m.ExcTag)
	v416 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	goto L151
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 140, 4))) = v17 + int32(132)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 136, 4))) = v17 + int32(140)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462536), v17+int32(136), int32(6967))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		v402 = v30
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
	v53 = v51 - int32(1)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	if base.Ui32(v53) < base.Ui32((v54-v55)>>(uint(int32(2))%32)) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L12
L14:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 140, 1))) = uint8(v67)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v80 = F__ZNSt3__29money_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIcEERNS_10unique_ptrIcPFvPvEEERPcSM_(m, v17+int32(128), l2, l3, v17, v71, l5, v17+int32(140), v63, v17+int32(8), v17+int32(4), v17+int32(116))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		v402 = v63
		goto L9
	} else {
		goto L20
	}
L15:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v53<<(uint(int32(2))%32))), 0, 4)))
	if v63 != 0 {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	v64 = v55
	goto L17
L17:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		v402 = v64
		goto L9
	} else {
		goto L19
	}
L18:
	;
	v64 = v63
	goto L17
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	if v80 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
	if v82 < int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v356 = v63
	goto L23
L23:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4)))
	if v370 == int32(0) {
		v389 = int32(1)
		goto L135
	} else {
		goto L136
	}
L24:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 140, 1))))
	if v94 == int32(1) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v86 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))) = uint8(v86)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v86
	goto L24
L26:
	;
	goto L27
L27:
	;
	v90 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))) = uint8(v90)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))) = uint8(v90)
	goto L24
L28:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 28, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32, int32) int32)(m, v63, int32(45))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		v402 = v63
		goto L9
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 28, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32, int32) int32)(m, v63, int32(48))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		v402 = v63
		goto L9
	} else {
		goto L33
	}
L31:
	;
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc(m, l6, v100)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		v402 = v63
		goto L9
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v112 = v110 - int32(1)
	if base.Ui32(v112) <= base.Ui32(v109) {
		v136 = v109
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v149 = m.G0
	v151 = v149 - int32(16)
	m.G0 = v151
	if v136 == v110 {
		v343 = v136
		goto L40
	} else {
		goto L41
	}
L35:
	;
	v117 = v109
	goto L36
L36:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	if v130 != v107&int32(255) {
		v136 = v117
		goto L34
	} else {
		goto L38
	}
L37:
	;
	v136 = v112
	goto L34
L38:
	;
	v133 = v117 + int32(1)
	if v133 != v112 {
		v117 = v133
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	m.G0 = v151 + int32(16)
	v356 = v343
	goto L23
L41:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
	v160 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
	v162 = base.B2i32(v160 < int32(0))
	if v160 < int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v163 = v154&int32(2147483647) - int32(1)
	goto L44
L43:
	;
	v163 = int32(10)
	goto L44
L44:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	if v160 < int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v165 = v164
	goto L47
L46:
	;
	v165 = v160
	goto L47
L47:
	;
	v166 = v110 - v136
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	if v160 < int32(0) {
		goto L53
	} else {
		goto L54
	}
L48:
	;
	if int32(0) <= base.I32_extend8_s(v324) {
		v343 = v324
		goto L40
	} else {
		goto L130
	}
L49:
	;
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 15, 1))))
	v324 = v323
	goto L48
L50:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		v402 = v136
		goto L9
	} else {
		goto L129
	}
L51:
	;
	v316 = v175 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))) = uint8(v316)
	v343 = v136
	goto L40
L52:
	;
	if base.Ui32(int32(2147483640)) <= base.Ui32(v166) {
		goto L50
	} else {
		goto L92
	}
L53:
	;
	v168 = v167
	goto L55
L54:
	;
	v168 = l6
	goto L55
L55:
	;
	if base.Ui32(v168) <= base.Ui32(v136) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v170 = v165 + v168
	if base.Ui32(v136) < base.Ui32(v170+int32(1)) {
		goto L52
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v175 = v166 + v165
	if base.Ui32(v166) <= base.Ui32(v163-v165) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L58
L60:
	;
	v230 = v165 + v229
	if v166 != 0 {
		goto L88
	} else {
		goto L89
	}
L61:
	;
	if v154 < int32(0) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	v181 = int32(2147483639)
	if base.Ui32(v181-v163) < base.Ui32(v175-v163) {
		goto L50
	} else {
		goto L67
	}
L64:
	;
	v180 = v167
	goto L66
L65:
	;
	v180 = l6
	goto L66
L66:
	;
	v229 = v180
	goto L60
L67:
	;
	if base.Ui32(v163) <= base.Ui32(int32(1073741810)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v190 = v163 << (uint(int32(1)) % 32)
	if base.Ui32(v190) < base.Ui32(v175) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	v200 = v181
	goto L70
L70:
	;
	v202 = F__Znwm(m, v200)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		v402 = v136
		goto L9
	} else {
		goto L77
	}
L71:
	;
	v192 = v175
	goto L73
L72:
	;
	v192 = v190
	goto L73
L73:
	;
	if base.Ui32(v192) < base.Ui32(int32(11)) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v199 = int32(11)
	goto L76
L75:
	;
	v199 = v192 | int32(7) + int32(1)
	goto L76
L76:
	;
	v200 = v199
	goto L70
L77:
	;
	if v165 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	if v163 != int32(10) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	if v165 == int32(0) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	base.MemoryCopy(m, v202, v168, v165)
	goto L78
L81:
	;
	if v168 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v202
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4))) = v200 | int32(-2147483648)
	v229 = v202
	goto L60
L84:
	;
	goto L83
L85:
	;
	F_dlfree(m, v168)
	mBase = m.M
	goto L84
L86:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v214 == int32(0) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v218 = F_malloc_usable_size(m, v168)
	mBase = m.M
	v221 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v218))
	goto L85
L88:
	;
	base.MemoryCopy(m, v230, v136, v166)
	goto L90
L89:
	;
	goto L90
L90:
	;
	v233 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v230)), 0, 1))) = uint8(v233)
	v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
	if v233 <= v235 {
		goto L51
	} else {
		goto L91
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v175
	v343 = v136
	goto L40
L92:
	;
	if base.Ui32(v166) <= base.Ui32(int32(10)) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if v166 != 0 {
		goto L98
	} else {
		goto L99
	}
L94:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 15, 1))) = uint8(v166)
	v257 = v151 + int32(4)
	goto L93
L95:
	;
	goto L96
L96:
	;
	v247 = v166 | int32(7)
	v250 = F__Znwm(m, v247+int32(1))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		v402 = v136
		goto L9
	} else {
		goto L97
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 4))) = v247 - int32(2147483647)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4))) = v250
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4))) = v166
	v257 = v250
	goto L93
L98:
	;
	base.MemoryCopy(m, v257, v136, v166)
	goto L100
L99:
	;
	goto L100
L100:
	;
	v261 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v257)), 0, 1))) = uint8(v261)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
	v266 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 15, 1))))
	v268 = base.B2i32(v266 < v261)
	if v266 < v261 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v269 = v263
	goto L103
L102:
	;
	v269 = v151 + int32(4)
	goto L103
L103:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4)))
	if v266 < v261 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v271 = v270
	goto L106
L105:
	;
	v271 = v266
	goto L106
L106:
	;
	if base.Ui32(v271) <= base.Ui32(v163-v165) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	if v271 == int32(0) {
		v324 = v266
		goto L48
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	goto L118
L110:
	;
	if v271 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	base.MemoryCopy(m, v170, v269, v271)
	goto L113
L112:
	;
	goto L113
L113:
	;
	v277 = v271 + v165
	v278 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
	if v278 < int32(0) {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	v286 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+v168)), 0, 1))) = uint8(v286)
	v324 = v266
	goto L48
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v277
	goto L114
L116:
	;
	goto L117
L117:
	;
	v283 = v277 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))) = uint8(v283)
	goto L114
L118:
	;
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m, l6, v163, v165-v163+v271, v165, v165, int32(0), v271, v269)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v293 = int32(m.ExcTag)
	v294 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v151
	v297 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 15, 1))))
	if v297 < int32(0) {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	goto L49
L122:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
	if v301 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L123:
	;
	goto L124
L124:
	;
	{
		m.ExcTag = uint32(v293)
		m.ExcVals[0] = uint64(v294)
		m.ExcPending = 1
	}
	v402 = v266
	goto L9
L125:
	;
	goto L124
L126:
	;
	F_dlfree(m, v301)
	mBase = m.M
	goto L125
L127:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v305 == int32(0) {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v309 = F_malloc_usable_size(m, v301)
	mBase = m.M
	v312 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v309))
	goto L126
L129:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L130:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
	if v330 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	v343 = v324
	goto L40
L132:
	;
	F_dlfree(m, v330)
	mBase = m.M
	goto L131
L133:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v334 == int32(0) {
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v338 = F_malloc_usable_size(m, v330)
	mBase = m.M
	v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
	goto L132
L135:
	;
	if l2 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L136:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 12, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 16, 4)))
	if v374 != v375 {
		v389 = int32(0)
		goto L135
	} else {
		goto L137
	}
L137:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 36, 4)))
	v379 = m.T0[v378].(func(*base.Module, int32) int32)(m, v370)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		v402 = v356
		goto L9
	} else {
		goto L138
	}
L138:
	;
	if v379 != int32(-1) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4)))
	v389 = base.B2i32(v383 == int32(0))
	goto L135
L140:
	;
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = int32(0)
	v389 = int32(1)
	goto L135
L142:
	;
	if v389 != 0 {
		goto L2
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v392 != v393 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	goto L1
L146:
	;
	if v389 == int32(0) {
		goto L2
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 36, 4)))
	v399 = m.T0[v398].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		v402 = v389
		goto L9
	} else {
		goto L150
	}
L149:
	;
	goto L1
L150:
	;
	goto L8
L151:
	;
	v419 = F__ZNSt3__26localeD1Ev(m, v17)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	{
		m.ExcTag = uint32(v415)
		m.ExcVals[0] = uint64(v416)
		m.ExcPending = 1
	}
	v423 = v421
	goto L5
L153:
	;
	v423 = v402
	goto L5
L154:
	;
	goto L152
L155:
	;
	goto L158
L156:
	;
	goto L157
L157:
	;
	{
		m.ExcTag = uint32(v424)
		m.ExcVals[0] = uint64(v425)
		m.ExcPending = 1
	}
	goto L162
L158:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	m.T0[v430].(func(*base.Module, int32))(m, v423)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	goto L157
L160:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	goto L159
L162:
	;
	return int32(0)
L163:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L164:
	;
	goto L2
L165:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = int32(0)
	if v454 != 0 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	goto L169
L167:
	;
	goto L168
L168:
	;
	m.G0 = v17 + int32(144)
	return v451
L169:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	m.T0[v457].(func(*base.Module, int32))(m, v454)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	goto L168
L171:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L162
	} else {
		goto L173
	}
L172:
	;
	goto L170
L173:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNKSt3__29money_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_getES4_S4_bRNS_8ios_baseERjRNS_12basic_stringIwS3_NS_9allocatorIwEEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int64
	_ = v309
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v327 int64
	_ = v327
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v354 int64
	_ = v354
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v427 int32
	_ = v427
	var v428 int64
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int64
	_ = v437
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	v15 = m.G0
	v17 = v15 - int32(432)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 416, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = int32(6968)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v17 + int32(16)
	goto L5
L1:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 416, 4)))
	v466 = F__ZNSt3__26localeD1Ev(m, v17)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L151
	} else {
		goto L154
	}
L2:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v460 | int32(2)
	goto L1
L3:
	;
	if base.B2i32(v455 == int32(-1))^v403 != 0 {
		goto L1
	} else {
		goto L153
	}
L4:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 4)))
	v455 = v454
	goto L3
L5:
	;
	v29 = F__ZNSt3__26localeC1ERKS0_(m, v17, l4+int32(28))
	mBase = m.M
	goto L8
L7:
	;
	v436 = int32(m.ExcTag)
	v437 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = int32(0)
	if v435 != 0 {
		goto L144
	} else {
		goto L145
	}
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 420, 4))) = int32(27462528)
	goto L9
L9:
	;
	v35 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462528), int32(0), 4)))))
	if v35 != int32(-1) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v427 = int32(m.ExcTag)
	v428 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	goto L140
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 428, 4))) = v17 + int32(420)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 424, 4))) = v17 + int32(428)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462528), v17+int32(424), int32(6967))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		v414 = v30
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
	v53 = v51 - int32(1)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	if base.Ui32(v53) < base.Ui32((v54-v55)>>(uint(int32(2))%32)) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L14
L16:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 428, 1))) = uint8(v67)
	v70 = v17 + int32(416)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v80 = F__ZNSt3__29money_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIwEERNS_10unique_ptrIwPFvPvEEERPwSM_(m, v70, l2, l3, v17, v71, l5, v17+int32(428), v63, v17+int32(8), v17+int32(4), v70)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		v414 = v63
		goto L11
	} else {
		goto L22
	}
L17:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v53<<(uint(int32(2))%32))), 0, 4)))
	if v63 != 0 {
		goto L16
	} else {
		goto L20
	}
L18:
	;
	v64 = v55
	goto L19
L19:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		v414 = v64
		goto L11
	} else {
		goto L21
	}
L20:
	;
	v64 = v63
	goto L19
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L22:
	;
	if v80 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
	if v82 < int32(0) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	goto L25
L25:
	;
	v382 = int32(1)
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 416, 4)))
	if v383 == int32(0) {
		v403 = v382
		goto L124
	} else {
		goto L125
	}
L26:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 428, 1))))
	if v94 == int32(1) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v86 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v86
	goto L26
L28:
	;
	goto L29
L29:
	;
	v90 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))) = uint8(v90)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v90
	goto L26
L30:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 44, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32, int32) int32)(m, v63, int32(45))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		v414 = v63
		goto L11
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 44, 4)))
	v148 = m.T0[v147].(func(*base.Module, int32, int32) int32)(m, v63, int32(48))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		v414 = v63
		goto L11
	} else {
		goto L43
	}
L33:
	;
	v102 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
	if int32(0) <= v102 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v138 = v135 + v134<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = v100
	goto L32
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v128 + int32(1)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v134 = v128
	v135 = v132
	goto L34
L36:
	;
	v123 = int32(0)
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m, l6, v120, int32(1), v120, v120, v123, v123)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		v414 = v63
		goto L11
	} else {
		goto L42
	}
L37:
	;
	v105 = int32(1)
	if v102 == v105 {
		v120 = v105
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
	v118 = v114&int32(2147483647) - int32(1)
	if v113 != v118 {
		v128 = v113
		goto L35
	} else {
		goto L41
	}
L40:
	;
	v111 = (v102 + int32(1)) & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))) = uint8(v111)
	v134 = v102
	v135 = l6
	goto L34
L41:
	;
	v120 = v118
	goto L36
L42:
	;
	v128 = v120
	goto L35
L43:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v153 = v151 - int32(4)
	if base.Ui32(v153) <= base.Ui32(v150) {
		v175 = v150
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v188 = m.G0
	v190 = v188 - int32(16)
	m.G0 = v190
	if v175 == v151 {
		goto L50
	} else {
		goto L51
	}
L45:
	;
	v156 = v150
	goto L46
L46:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	if v169 != v148 {
		v175 = v156
		goto L44
	} else {
		goto L48
	}
L47:
	;
	v175 = v172
	goto L44
L48:
	;
	v172 = v156 + int32(4)
	if base.Ui32(v172) < base.Ui32(v153) {
		v156 = v172
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
L50:
	;
	m.G0 = v190 + int32(16)
	goto L25
L51:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
	v196 = int32(1)
	v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
	v201 = base.B2i32(v199 < int32(0))
	if v199 < int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v202 = v193&int32(2147483647) - v196
	goto L54
L53:
	;
	v202 = v196
	goto L54
L54:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	if v199 < int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v204 = v203
	goto L57
L56:
	;
	v204 = v199
	goto L57
L57:
	;
	v205 = v151 - v175
	v207 = v205 >> (uint(int32(2)) % 32)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	if v199 < int32(0) {
		goto L63
	} else {
		goto L64
	}
L58:
	;
	if int32(0) <= base.I32_extend8_s(v336) {
		goto L50
	} else {
		goto L119
	}
L59:
	;
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 15, 1))))
	v336 = v335
	goto L58
L60:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		v414 = v175
		goto L11
	} else {
		goto L118
	}
L61:
	;
	v331 = v218 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))) = uint8(v331)
	goto L50
L62:
	;
	if base.Ui32(int32(1073741816)) <= base.Ui32(v207) {
		goto L60
	} else {
		goto L81
	}
L63:
	;
	v209 = v208
	goto L65
L64:
	;
	v209 = l6
	goto L65
L65:
	;
	if base.Ui32(v209) <= base.Ui32(v175) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v213 = v209 + v204<<(uint(int32(2))%32)
	if base.Ui32(v175) < base.Ui32(v213+int32(4)) {
		goto L62
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v218 = v207 + v204
	if base.Ui32(v207) <= base.Ui32(v202-v204) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L68
L70:
	;
	v231 = v208
	v232 = int32(base.Ui32(v193) >> (uint(int32(24)) % 32))
	goto L72
L71:
	;
	v224 = int32(0)
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m, l6, v202, v218-v202, v204, v204, v224, v224)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		v414 = v175
		goto L11
	} else {
		goto L73
	}
L72:
	;
	if base.I32_extend8_s(v232) < int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v204
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
	v231 = v229
	v232 = v230
	goto L72
L74:
	;
	v238 = v231
	goto L76
L75:
	;
	v238 = l6
	goto L76
L76:
	;
	v239 = v204<<(uint(int32(2))%32) + v238
	if v205 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	base.MemoryCopy(m, v239, v175, v205)
	goto L79
L78:
	;
	goto L79
L79:
	;
	v242 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v205)), 0, 4))) = v242
	v244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
	if v242 <= v244 {
		goto L61
	} else {
		goto L80
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v218
	goto L50
L81:
	;
	if base.Ui32(v207) <= base.Ui32(int32(1)) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	if v205 != 0 {
		goto L87
	} else {
		goto L88
	}
L83:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 15, 1))) = uint8(v207)
	v269 = v190 + int32(4)
	goto L82
L84:
	;
	goto L85
L85:
	;
	v256 = v207 | int32(1)
	v261 = F__Znwm(m, v256<<(uint(int32(2))%32)+int32(4))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		v414 = v175
		goto L11
	} else {
		goto L86
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4))) = v256 - int32(2147483647)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 4))) = v261
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 8, 4))) = v207
	v269 = v261
	goto L82
L87:
	;
	base.MemoryCopy(m, v269, v175, v205)
	goto L89
L88:
	;
	goto L89
L89:
	;
	v272 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v269)), 0, 4))) = v272
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 4)))
	v277 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 15, 1))))
	v279 = base.B2i32(v277 < v272)
	if v277 < v272 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v280 = v274
	goto L92
L91:
	;
	v280 = v190 + int32(4)
	goto L92
L92:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 8, 4)))
	if v277 < v272 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v282 = v281
	goto L95
L94:
	;
	v282 = v277
	goto L95
L95:
	;
	if base.Ui32(v282) <= base.Ui32(v202-v204) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	if v282 == int32(0) {
		v336 = v277
		goto L58
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	goto L107
L99:
	;
	v288 = v282 << (uint(int32(2)) % 32)
	if v288 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	base.MemoryCopy(m, v213, v280, v288)
	goto L102
L101:
	;
	goto L102
L102:
	;
	v290 = v282 + v204
	v291 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
	if v291 < int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+v290<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	v336 = v277
	goto L58
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v290
	goto L103
L105:
	;
	goto L106
L106:
	;
	v296 = v290 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))) = uint8(v296)
	goto L103
L107:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw(m, l6, v202, v204-v202+v282, v204, v204, int32(0), v282, v280)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v308 = int32(m.ExcTag)
	v309 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v190
	v312 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 15, 1))))
	if v312 < int32(0) {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	goto L59
L111:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 4)))
	if v316 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	goto L113
L113:
	;
	{
		m.ExcTag = uint32(v308)
		m.ExcVals[0] = uint64(v309)
		m.ExcPending = 1
	}
	v414 = v277
	goto L11
L114:
	;
	goto L113
L115:
	;
	F_dlfree(m, v316)
	mBase = m.M
	goto L114
L116:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v320 == int32(0) {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v324 = F_malloc_usable_size(m, v316)
	mBase = m.M
	v327 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v324))
	goto L115
L118:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L119:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 4)))
	if v343 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	goto L50
L121:
	;
	F_dlfree(m, v343)
	mBase = m.M
	goto L120
L122:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v347 == int32(0) {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v351 = F_malloc_usable_size(m, v343)
	mBase = m.M
	v354 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v351))
	goto L121
L124:
	;
	if l2 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L125:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 12, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 16, 4)))
	if v386 == v387 {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	if v394 != int32(-1) {
		goto L131
	} else {
		goto L132
	}
L127:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 36, 4)))
	v391 = m.T0[v390].(func(*base.Module, int32) int32)(m, v383)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		v414 = v383
		goto L11
	} else {
		goto L130
	}
L128:
	;
	goto L129
L129:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
	v394 = v393
	goto L126
L130:
	;
	v394 = v391
	goto L126
L131:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 416, 4)))
	v403 = base.B2i32(v397 == int32(0))
	goto L124
L132:
	;
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 416, 4))) = int32(0)
	v403 = v382
	goto L124
L134:
	;
	if v403 != 0 {
		goto L2
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v406 != v407 {
		goto L4
	} else {
		goto L138
	}
L137:
	;
	goto L1
L138:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 36, 4)))
	v411 = m.T0[v410].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		v414 = v406
		goto L11
	} else {
		goto L139
	}
L139:
	;
	v455 = v411
	goto L3
L140:
	;
	v431 = F__ZNSt3__26localeD1Ev(m, v17)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	{
		m.ExcTag = uint32(v427)
		m.ExcVals[0] = uint64(v428)
		m.ExcPending = 1
	}
	v435 = v433
	goto L7
L142:
	;
	v435 = v414
	goto L7
L143:
	;
	goto L141
L144:
	;
	goto L147
L145:
	;
	goto L146
L146:
	;
	{
		m.ExcTag = uint32(v436)
		m.ExcVals[0] = uint64(v437)
		m.ExcPending = 1
	}
	goto L151
L147:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	m.T0[v442].(func(*base.Module, int32))(m, v435)
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	goto L146
L149:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	goto L148
L151:
	;
	return int32(0)
L152:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L153:
	;
	goto L2
L154:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = int32(0)
	if v468 != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	goto L158
L156:
	;
	goto L157
L157:
	;
	m.G0 = v17 + int32(432)
	return v465
L158:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	m.T0[v471].(func(*base.Module, int32))(m, v468)
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	goto L157
L160:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L151
	} else {
		goto L162
	}
L161:
	;
	goto L159
L162:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}

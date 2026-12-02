package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNKSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE4findEcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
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
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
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
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v11 = base.B2i32(v9 < int32(0))
	if v9 < int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = v8
	goto L3
L2:
	;
	v12 = v9
	goto L3
L3:
	;
	if base.Ui32(l2) < base.Ui32(v12) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v9 < int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v170 = int32(-1)
	goto L6
L6:
	;
	return v170
L7:
	;
	v15 = v14
	goto L9
L8:
	;
	v15 = l0
	goto L9
L9:
	;
	v16 = v15 + l2
	v17 = v12 - l2
	v18 = int32(0)
	if v16&int32(3) == v18 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	if v164 != 0 {
		goto L44
	} else {
		goto L45
	}
L11:
	;
	v164 = int32(0)
	goto L10
L12:
	;
	v142 = v134
	v143 = v135
	goto L38
L13:
	;
	if v89 == int32(0) {
		goto L11
	} else {
		goto L29
	}
L14:
	;
	v87 = v16
	v88 = v17
	v89 = base.B2i32(v17 != v18)
	goto L13
L15:
	;
	if v17 == int32(0) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v29 == l1&int32(255) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v134 = v16
	v135 = v17
	goto L12
L18:
	;
	goto L19
L19:
	;
	v33 = int32(1)
	v34 = v17 - v33
	v35 = int32(0)
	v36 = base.B2i32(v34 != v35)
	v38 = v16 + v33
	if v38&int32(3) == v35 {
		v87 = v38
		v88 = v34
		v89 = v36
		goto L13
	} else {
		goto L20
	}
L20:
	;
	if v34 == int32(0) {
		v87 = v38
		v88 = v34
		v89 = v36
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v45 == l1&int32(255) {
		v134 = v38
		v135 = v34
		goto L12
	} else {
		goto L22
	}
L22:
	;
	v49 = int32(2)
	v50 = v17 - v49
	v51 = int32(0)
	v52 = base.B2i32(v50 != v51)
	v54 = v16 + v49
	if v54&int32(3) == v51 {
		v87 = v54
		v88 = v50
		v89 = v52
		goto L13
	} else {
		goto L23
	}
L23:
	;
	if v50 == int32(0) {
		v87 = v54
		v88 = v50
		v89 = v52
		goto L13
	} else {
		goto L24
	}
L24:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if v61 == l1&int32(255) {
		v134 = v54
		v135 = v50
		goto L12
	} else {
		goto L25
	}
L25:
	;
	v65 = int32(3)
	v66 = v17 - v65
	v67 = int32(0)
	v68 = base.B2i32(v66 != v67)
	v70 = v16 + v65
	if v70&v65 == v67 {
		v87 = v70
		v88 = v66
		v89 = v68
		goto L13
	} else {
		goto L26
	}
L26:
	;
	if v66 == int32(0) {
		v87 = v70
		v88 = v66
		v89 = v68
		goto L13
	} else {
		goto L27
	}
L27:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	if v77 == l1&int32(255) {
		v134 = v70
		v135 = v66
		goto L12
	} else {
		goto L28
	}
L28:
	;
	v81 = int32(4)
	v84 = v17 - v81
	v87 = v16 + v81
	v88 = v84
	v89 = base.B2i32(v84 != int32(0))
	goto L13
L29:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	if v92 == l1&int32(255) {
		v126 = v87
		v127 = v88
		goto L30
	} else {
		goto L31
	}
L30:
	;
	if v127 == int32(0) {
		goto L11
	} else {
		goto L37
	}
L31:
	;
	if base.Ui32(v88) < base.Ui32(int32(4)) {
		v126 = v87
		v127 = v88
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v105 = v87
	v106 = v88
	goto L33
L33:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v110 = v109 ^ l1&int32(255)*int32(16843009)
	v113 = int32(-2139062144)
	if (int32(16843008)-v110|v110)&v113 != v113 {
		v134 = v105
		v135 = v106
		goto L12
	} else {
		goto L35
	}
L34:
	;
	v126 = v118
	v127 = v120
	goto L30
L35:
	;
	v117 = int32(4)
	v118 = v105 + v117
	v120 = v106 - v117
	if base.Ui32(int32(3)) < base.Ui32(v120) {
		v105 = v118
		v106 = v120
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v134 = v126
	v135 = v127
	goto L12
L38:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	if l1&int32(255) == v145 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L11
L40:
	;
	v164 = v142
	goto L10
L41:
	;
	goto L42
L42:
	;
	v147 = int32(1)
	v150 = v143 - v147
	if v150 != 0 {
		v142 = v142 + v147
		v143 = v150
		goto L38
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	v167 = v164 - v15
	goto L46
L45:
	;
	v167 = int32(-1)
	goto L46
L46:
	;
	v170 = v167
	goto L6
}
func F__ZNKSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7compareEmmPKw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	v11 = int32(0)
	goto L3
L1:
	;
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L34
	} else {
		goto L35
	}
L2:
	;
	if v20 == int32(-1) {
		goto L1
	} else {
		goto L6
	}
L3:
	;
	v15 = v11 + int32(4)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v11)), 0, 4)))
	if v16 != 0 {
		v11 = v15
		goto L3
	} else {
		goto L5
	}
L4:
	;
	v20 = (v15 - int32(4)) >> (uint(int32(2)) % 32)
	goto L2
L5:
	;
	goto L4
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v24 < int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v27 = v23
	goto L9
L8:
	;
	v27 = v24
	goto L9
L9:
	;
	if base.Ui32(v27) < base.Ui32(l1) {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v29 = v27 - l1
	if base.Ui32(v29) < base.Ui32(l2) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	return v72
L12:
	;
	v31 = v29
	goto L14
L13:
	;
	v31 = l2
	goto L14
L14:
	;
	if base.Ui32(v20) < base.Ui32(v31) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v33 = v20
	goto L17
L16:
	;
	v33 = v31
	goto L17
L17:
	;
	if v33 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v24 < int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v72 = base.B2i32(base.Ui32(v20) < base.Ui32(v31)) - base.B2i32(base.Ui32(v31) < base.Ui32(v20))
	goto L11
L21:
	;
	v39 = v36
	goto L23
L22:
	;
	v39 = l0
	goto L23
L23:
	;
	v41 = int32(0)
	if v33 == v41 {
		v65 = v41
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v65 != 0 {
		v72 = v65
		goto L11
	} else {
		goto L33
	}
L25:
	;
	goto L24
L26:
	;
	v46 = l1<<(uint(int32(2))%32) + v39
	v47 = l3
	v48 = v33
	goto L27
L27:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v52 == v53 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v65 = v52 - v53
	goto L25
L29:
	;
	v55 = int32(4)
	v60 = v48 - int32(1)
	if v60 != 0 {
		v46 = v46 + v55
		v47 = v47 + v55
		v48 = v60
		goto L27
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	goto L28
L32:
	;
	v65 = v41
	goto L25
L33:
	;
	goto L20
L34:
	;
	return int32(0)
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNKSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7compareEmmPKwm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	if l4 == int32(-1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L30
	} else {
		goto L31
	}
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v11 < int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v14 = v10
	goto L5
L4:
	;
	v14 = v11
	goto L5
L5:
	;
	if base.Ui32(v14) < base.Ui32(l1) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v16 = v14 - l1
	if base.Ui32(v16) < base.Ui32(l2) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	return v59
L8:
	;
	v18 = v16
	goto L10
L9:
	;
	v18 = l2
	goto L10
L10:
	;
	if base.Ui32(l4) < base.Ui32(v18) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v20 = l4
	goto L13
L12:
	;
	v20 = v18
	goto L13
L13:
	;
	if v20 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v11 < int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v59 = base.B2i32(base.Ui32(l4) < base.Ui32(v18)) - base.B2i32(base.Ui32(v18) < base.Ui32(l4))
	goto L7
L17:
	;
	v26 = v23
	goto L19
L18:
	;
	v26 = l0
	goto L19
L19:
	;
	v28 = int32(0)
	if v20 == v28 {
		v52 = v28
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v52 != 0 {
		v59 = v52
		goto L7
	} else {
		goto L29
	}
L21:
	;
	goto L20
L22:
	;
	v33 = l1<<(uint(int32(2))%32) + v26
	v34 = l3
	v35 = v20
	goto L23
L23:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if v39 == v40 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v52 = v39 - v40
	goto L21
L25:
	;
	v42 = int32(4)
	v47 = v35 - int32(1)
	if v47 != 0 {
		v33 = v33 + v42
		v34 = v34 + v42
		v35 = v47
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
	v52 = v28
	goto L21
L29:
	;
	goto L16
L30:
	;
	return int32(0)
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNKSt3__212ctype_bynameIcE10do_toupperEc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v6 = l1 & int32(255)
	if base.Ui32(v6-int32(97)) < base.Ui32(int32(26)) {
		v13 = v6 & int32(95)
	} else {
		v13 = v6
	}
	return base.I32_extend8_s(v13)
}
func F__ZNKSt3__212ctype_bynameIwE10do_scan_isEmPKwS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v48 int32
	_ = v48
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v207 int32
	_ = v207
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	if l2 == l3 {
		v219 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v219
L2:
	;
	v48 = l2
	goto L3
L3:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if l1&int32(1) != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v219 = v215
	goto L1
L5:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v70 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	if l1&int32(2) != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	if v78 != 0 {
		v219 = v48
		goto L1
	} else {
		goto L12
	}
L9:
	;
	v78 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v75 = F_wcschr(m, v70)
	mBase = m.M
	v78 = base.B2i32(v75 != int32(0))
	goto L8
L12:
	;
	goto L7
L13:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v70) <= base.Ui32(int32(254)) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	goto L15
L15:
	;
	if l1&int32(4) != 0 {
		goto L25
	} else {
		goto L26
	}
L16:
	;
	if v112 != 0 {
		v219 = v48
		goto L1
	} else {
		goto L24
	}
L17:
	;
	v112 = base.B2i32(base.Ui32(int32(32)) < base.Ui32((v70+int32(1))&int32(127)))
	goto L16
L18:
	;
	goto L19
L19:
	;
	v90 = int32(1)
	if base.Ui32(v70-int32(57344)) < base.Ui32(int32(8185)) {
		v110 = v90
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v112 = v110
	goto L16
L21:
	;
	if base.Ui32(v70) < base.Ui32(int32(8232)) {
		v110 = v90
		goto L20
	} else {
		goto L22
	}
L22:
	;
	if base.Ui32(v70-int32(8234)) < base.Ui32(int32(47062)) {
		v110 = v90
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v101 = int32(65534)
	v110 = base.B2i32(v70&v101 != v101) & base.B2i32(base.Ui32(v70-int32(65532)) < base.Ui32(int32(1048580)))
	goto L20
L24:
	;
	goto L15
L25:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L28
L26:
	;
	goto L27
L27:
	;
	if l1&int32(8) != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	if base.B2i32(base.Ui32(v70) < base.Ui32(int32(32)))|base.B2i32(base.Ui32(v70-int32(127)) < base.Ui32(int32(33)))|base.B2i32(v70&int32(-2) == int32(8232))|base.B2i32(base.Ui32(v70-int32(65529)) < base.Ui32(int32(3))) != 0 {
		v219 = v48
		goto L1
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v135 = F_casemap(m, v70, int32(0))
	mBase = m.M
	goto L33
L31:
	;
	goto L32
L32:
	;
	if l1&int32(16) != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	if v135 != v70 {
		v219 = v48
		goto L1
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v140 = F_casemap(m, v70, int32(1))
	mBase = m.M
	goto L38
L36:
	;
	goto L37
L37:
	;
	if l1&int32(32) != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	if v140 != v70 {
		v219 = v48
		goto L1
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v70) <= base.Ui32(int32(131071)) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	goto L42
L42:
	;
	if l1&int32(64) != 0 {
		goto L48
	} else {
		goto L49
	}
L43:
	;
	if v164 != 0 {
		v219 = v48
		goto L1
	} else {
		goto L47
	}
L44:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v70)>>(uint(int32(8))%32)))), 16491696, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v70)>>(uint(int32(3))%32))&int32(31)|v152<<(uint(int32(5))%32))), 16491696, 1))))
	v164 = int32(base.Ui32(v156)>>(uint(v70&int32(7))%32)) & int32(1)
	goto L43
L45:
	;
	goto L46
L46:
	;
	v164 = base.B2i32(base.Ui32(v70) < base.Ui32(int32(196606)))
	goto L43
L47:
	;
	goto L42
L48:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L51
L49:
	;
	goto L50
L50:
	;
	if l1&int32(128) != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	if base.Ui32(v70-int32(48)) < base.Ui32(int32(10)) {
		v219 = v48
		goto L1
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v70) <= base.Ui32(int32(131071)) {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	goto L55
L55:
	;
	if l1&int32(256) != 0 {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	if v192 != 0 {
		v219 = v48
		goto L1
	} else {
		goto L60
	}
L57:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v70)>>(uint(int32(8))%32)))), 16495600, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v70)>>(uint(int32(3))%32))&int32(31)|v181<<(uint(int32(5))%32))), 16495600, 1))))
	v192 = int32(base.Ui32(v185)>>(uint(v70&int32(7))%32)) & int32(1)
	goto L59
L58:
	;
	v192 = int32(0)
	goto L59
L59:
	;
	goto L56
L60:
	;
	goto L55
L61:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L64
L62:
	;
	goto L63
L63:
	;
	if l1&int32(512) != 0 {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	if base.B2i32(base.Ui32(v70-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(v70|int32(32)-int32(97)) < base.Ui32(int32(6))) != 0 {
		v219 = v48
		goto L1
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L69
L67:
	;
	goto L68
L68:
	;
	v215 = v48 + int32(4)
	if v215 != l3 {
		v48 = v215
		goto L3
	} else {
		goto L71
	}
L69:
	;
	if base.B2i32(v70 == int32(32))|base.B2i32(v70 == int32(9)) != 0 {
		v219 = v48
		goto L1
	} else {
		goto L70
	}
L70:
	;
	goto L68
L71:
	;
	goto L4
}
func F__ZNKSt3__212ctype_bynameIwE5do_isEmw(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v216 int32
	_ = v216
	if l1&int32(1) != 0 {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if l2 == int32(0) {
			v24 = int32(0)
		} else {
			v21 = F_wcschr(m, l2)
			mBase = m.M
			v24 = base.B2i32(v21 != int32(0))
		}
		v27 = base.B2i32(v24 != int32(0))
	} else {
		v27 = int32(0)
	}
	if l1&int32(2) != 0 {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if base.Ui32(l2) <= base.Ui32(int32(254)) {
			v63 = base.B2i32(base.Ui32(int32(32)) < base.Ui32((l2+int32(1))&int32(127)))
		} else {
			v41 = int32(1)
			if base.Ui32(l2-int32(57344)) < base.Ui32(int32(8185)) {
				v61 = v41
			} else {
				if base.Ui32(l2) < base.Ui32(int32(8232)) {
					v61 = v41
				} else {
					if base.Ui32(l2-int32(8234)) < base.Ui32(int32(47062)) {
						v61 = v41
					} else {
						v52 = int32(65534)
						v61 = base.B2i32(l2&v52 != v52) & base.B2i32(base.Ui32(l2-int32(65532)) < base.Ui32(int32(1048580)))
					}
				}
			}
			v63 = v61
		}
		v67 = v27 | base.B2i32(v63 != int32(0))
	} else {
		v67 = v27
	}
	if l1&int32(4) != 0 {
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v92 = v67 | base.B2i32(base.B2i32(base.Ui32(l2) < base.Ui32(int32(32)))|base.B2i32(base.Ui32(l2-int32(127)) < base.Ui32(int32(33)))|base.B2i32(l2&int32(-2) == int32(8232))|base.B2i32(base.Ui32(l2-int32(65529)) < base.Ui32(int32(3))) != int32(0))
	} else {
		v92 = v67
	}
	if l1&int32(8) != 0 {
		v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v98 = F_casemap(m, l2, int32(0))
		mBase = m.M
		v103 = v92 | base.B2i32(base.B2i32(v98 != l2) != int32(0))
	} else {
		v103 = v92
	}
	if l1&int32(16) != 0 {
		v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v109 = F_casemap(m, l2, int32(1))
		mBase = m.M
		v114 = v103 | base.B2i32(base.B2i32(v109 != l2) != int32(0))
	} else {
		v114 = v103
	}
	if l1&int32(32) != 0 {
		v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if base.Ui32(l2) <= base.Ui32(int32(131071)) {
			v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l2)>>(uint(int32(8))%32)))), 16491696, 1))))
			v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l2)>>(uint(int32(3))%32))&int32(31)|v127<<(uint(int32(5))%32))), 16491696, 1))))
			v139 = int32(base.Ui32(v131)>>(uint(l2&int32(7))%32)) & int32(1)
		} else {
			v139 = base.B2i32(base.Ui32(l2) < base.Ui32(int32(196606)))
		}
		v143 = v114 | base.B2i32(v139 != int32(0))
	} else {
		v143 = v114
	}
	if l1&int32(64) != 0 {
		v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v155 = v143 | base.B2i32(base.B2i32(base.Ui32(l2-int32(48)) < base.Ui32(int32(10))) != int32(0))
	} else {
		v155 = v143
	}
	if l1&int32(128) != 0 {
		v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if base.Ui32(l2) <= base.Ui32(int32(131071)) {
			v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l2)>>(uint(int32(8))%32)))), 16495600, 1))))
			v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l2)>>(uint(int32(3))%32))&int32(31)|v168<<(uint(int32(5))%32))), 16495600, 1))))
			v179 = int32(base.Ui32(v172)>>(uint(l2&int32(7))%32)) & int32(1)
		} else {
			v179 = int32(0)
		}
		v183 = v155 | base.B2i32(v179 != int32(0))
	} else {
		v183 = v155
	}
	if l1&int32(256) != 0 {
		v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v202 = v183 | base.B2i32(base.B2i32(base.Ui32(l2-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(l2|int32(32)-int32(97)) < base.Ui32(int32(6))) != int32(0))
	} else {
		v202 = v183
	}
	if l1&int32(512) != 0 {
		v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v216 = v202 | base.B2i32(base.B2i32(l2 == int32(32))|base.B2i32(l2 == int32(9)) != int32(0))
	} else {
		v216 = v202
	}
	return v216
}
func F__ZNKSt3__214collate_bynameIwE12do_transformEPKwS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v146 int32
	_ = v146
	var v147 int64
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int64
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v185 int64
	_ = v185
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = l3 - l2
	v16 = v14 >> (uint(int32(2)) % 32)
	if base.Ui32(v16) < base.Ui32(int32(1073741816)) {
		if base.Ui32(v16) <= base.Ui32(int32(1)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))) = uint8(v16)
			v37 = v12 + int32(4)
			if l2 == l3 {
			} else {
				if v14 == int32(0) {
				} else {
					base.MemoryCopy(m, v37, l2, v14)
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v14)), 0, 4))) = int32(0)
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v47 = int32(0)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
			v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
			if v51 < v47 {
				v54 = v48
			} else {
				v54 = v12 + int32(4)
			}
			v57 = F_wcslen(m, v54)
			mBase = m.M
			if base.Ui32(v57) < base.Ui32(int32(0)) {
				F_wmemcpy(m, v47, v54, v57+int32(1))
				mBase = m.M
			} else {
			}
			if base.Ui32(int32(1073741816)) <= base.Ui32(v57) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					v146 = int32(m.ExcTag)
					v147 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v150 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
					if v150 < int32(0) {
						v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
						if v154 == int32(0) {
						} else {
							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v158 == int32(0) {
							} else {
								v162 = F_malloc_usable_size(m, v154)
								mBase = m.M
								v165 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v162))
							}
						}
						F_dlfree(m, v154)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v146)
						m.ExcVals[0] = uint64(v147)
						m.ExcPending = 1
					}
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(int32(2)) <= base.Ui32(v57) {
					v78 = int32(1)
					v81 = v57 | v78 + v78
					v84 = F__Znwm(m, v81<<(uint(int32(2))%32))
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						v146 = int32(m.ExcTag)
						v147 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v150 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
						if v150 < int32(0) {
							v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							if v154 == int32(0) {
							} else {
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v158 == int32(0) {
								} else {
									v162 = F_malloc_usable_size(m, v154)
									mBase = m.M
									v165 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v162))
								}
							}
							F_dlfree(m, v154)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v146)
							m.ExcVals[0] = uint64(v147)
							m.ExcPending = 1
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v84
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v57
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v81 | int32(-2147483648)
						v94 = v84
						v97 = v57 << (uint(int32(2)) % 32)
						if v97 == int32(0) {
							v102 = v94
						} else {
							base.MemoryFill(m, v94, int32(0), v97)
							v102 = v94
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v57<<(uint(int32(2))%32))), 0, 4))) = int32(0)
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
						v113 = base.B2i32(v111 < int32(0))
						if v111 < int32(0) {
							v114 = v110
						} else {
							v114 = l0
						}
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
						v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
						if v118 < int32(0) {
							v121 = v115
						} else {
							v121 = v12 + int32(4)
						}
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v111 < int32(0) {
							v123 = v122
						} else {
							v123 = v111
						}
						v125 = v123 + int32(1)
						v127 = F_wcslen(m, v121)
						mBase = m.M
						if base.Ui32(v127) < base.Ui32(v125) {
							F_wmemcpy(m, v114, v121, v127+int32(1))
							mBase = m.M
						} else {
							if v125 != 0 {
								v133 = v125 - int32(1)
								F_wmemcpy(m, v114, v121, v133)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v133<<(uint(int32(2))%32))), 0, 4))) = int32(0)
							} else {
							}
						}
						v170 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
						if v170 < int32(0) {
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							if v174 == int32(0) {
							} else {
								v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v178 == int32(0) {
								} else {
									v182 = F_malloc_usable_size(m, v174)
									mBase = m.M
									v185 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v182))
								}
							}
							F_dlfree(m, v174)
							mBase = m.M
						} else {
						}
						m.G0 = v12 + int32(16)
						return
					}
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v57)
					if v57 == int32(0) {
						v102 = l0
					} else {
						v94 = l0
						v97 = v57 << (uint(int32(2)) % 32)
						if v97 == int32(0) {
							v102 = v94
						} else {
							base.MemoryFill(m, v94, int32(0), v97)
							v102 = v94
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v57<<(uint(int32(2))%32))), 0, 4))) = int32(0)
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					v113 = base.B2i32(v111 < int32(0))
					if v111 < int32(0) {
						v114 = v110
					} else {
						v114 = l0
					}
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
					v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
					if v118 < int32(0) {
						v121 = v115
					} else {
						v121 = v12 + int32(4)
					}
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v111 < int32(0) {
						v123 = v122
					} else {
						v123 = v111
					}
					v125 = v123 + int32(1)
					v127 = F_wcslen(m, v121)
					mBase = m.M
					if base.Ui32(v127) < base.Ui32(v125) {
						F_wmemcpy(m, v114, v121, v127+int32(1))
						mBase = m.M
					} else {
						if v125 != 0 {
							v133 = v125 - int32(1)
							F_wmemcpy(m, v114, v121, v133)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v133<<(uint(int32(2))%32))), 0, 4))) = int32(0)
						} else {
						}
					}
					v170 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
					if v170 < int32(0) {
						v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
						if v174 == int32(0) {
						} else {
							v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v178 == int32(0) {
							} else {
								v182 = F_malloc_usable_size(m, v174)
								mBase = m.M
								v185 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v182))
							}
						}
						F_dlfree(m, v174)
						mBase = m.M
					} else {
					}
					m.G0 = v12 + int32(16)
					return
				}
			}
		} else {
			v25 = v16 | int32(1)
			v30 = F__Znwm(m, v25<<(uint(int32(2))%32)+int32(4))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v25 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v30
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v16
				v37 = v30
				if l2 == l3 {
				} else {
					if v14 == int32(0) {
					} else {
						base.MemoryCopy(m, v37, l2, v14)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v14)), 0, 4))) = int32(0)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v47 = int32(0)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
				v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
				if v51 < v47 {
					v54 = v48
				} else {
					v54 = v12 + int32(4)
				}
				v57 = F_wcslen(m, v54)
				mBase = m.M
				if base.Ui32(v57) < base.Ui32(int32(0)) {
					F_wmemcpy(m, v47, v54, v57+int32(1))
					mBase = m.M
				} else {
				}
				if base.Ui32(int32(1073741816)) <= base.Ui32(v57) {
					F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						v146 = int32(m.ExcTag)
						v147 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v150 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
						if v150 < int32(0) {
							v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							if v154 == int32(0) {
							} else {
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v158 == int32(0) {
								} else {
									v162 = F_malloc_usable_size(m, v154)
									mBase = m.M
									v165 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v162))
								}
							}
							F_dlfree(m, v154)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v146)
							m.ExcVals[0] = uint64(v147)
							m.ExcPending = 1
						}
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(int32(2)) <= base.Ui32(v57) {
						v78 = int32(1)
						v81 = v57 | v78 + v78
						v84 = F__Znwm(m, v81<<(uint(int32(2))%32))
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							v146 = int32(m.ExcTag)
							v147 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v150 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
							if v150 < int32(0) {
								v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
								if v154 == int32(0) {
								} else {
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v158 == int32(0) {
									} else {
										v162 = F_malloc_usable_size(m, v154)
										mBase = m.M
										v165 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v162))
									}
								}
								F_dlfree(m, v154)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v146)
								m.ExcVals[0] = uint64(v147)
								m.ExcPending = 1
							}
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v84
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v57
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v81 | int32(-2147483648)
							v94 = v84
							v97 = v57 << (uint(int32(2)) % 32)
							if v97 == int32(0) {
								v102 = v94
							} else {
								base.MemoryFill(m, v94, int32(0), v97)
								v102 = v94
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v57<<(uint(int32(2))%32))), 0, 4))) = int32(0)
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
							v113 = base.B2i32(v111 < int32(0))
							if v111 < int32(0) {
								v114 = v110
							} else {
								v114 = l0
							}
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
							if v118 < int32(0) {
								v121 = v115
							} else {
								v121 = v12 + int32(4)
							}
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v111 < int32(0) {
								v123 = v122
							} else {
								v123 = v111
							}
							v125 = v123 + int32(1)
							v127 = F_wcslen(m, v121)
							mBase = m.M
							if base.Ui32(v127) < base.Ui32(v125) {
								F_wmemcpy(m, v114, v121, v127+int32(1))
								mBase = m.M
							} else {
								if v125 != 0 {
									v133 = v125 - int32(1)
									F_wmemcpy(m, v114, v121, v133)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v133<<(uint(int32(2))%32))), 0, 4))) = int32(0)
								} else {
								}
							}
							v170 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
							if v170 < int32(0) {
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
								if v174 == int32(0) {
								} else {
									v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v178 == int32(0) {
									} else {
										v182 = F_malloc_usable_size(m, v174)
										mBase = m.M
										v185 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v182))
									}
								}
								F_dlfree(m, v174)
								mBase = m.M
							} else {
							}
							m.G0 = v12 + int32(16)
							return
						}
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v57)
						if v57 == int32(0) {
							v102 = l0
						} else {
							v94 = l0
							v97 = v57 << (uint(int32(2)) % 32)
							if v97 == int32(0) {
								v102 = v94
							} else {
								base.MemoryFill(m, v94, int32(0), v97)
								v102 = v94
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v57<<(uint(int32(2))%32))), 0, 4))) = int32(0)
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
						v113 = base.B2i32(v111 < int32(0))
						if v111 < int32(0) {
							v114 = v110
						} else {
							v114 = l0
						}
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
						v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
						if v118 < int32(0) {
							v121 = v115
						} else {
							v121 = v12 + int32(4)
						}
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v111 < int32(0) {
							v123 = v122
						} else {
							v123 = v111
						}
						v125 = v123 + int32(1)
						v127 = F_wcslen(m, v121)
						mBase = m.M
						if base.Ui32(v127) < base.Ui32(v125) {
							F_wmemcpy(m, v114, v121, v127+int32(1))
							mBase = m.M
						} else {
							if v125 != 0 {
								v133 = v125 - int32(1)
								F_wmemcpy(m, v114, v121, v133)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v133<<(uint(int32(2))%32))), 0, 4))) = int32(0)
							} else {
							}
						}
						v170 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
						if v170 < int32(0) {
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							if v174 == int32(0) {
							} else {
								v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v178 == int32(0) {
								} else {
									v182 = F_malloc_usable_size(m, v174)
									mBase = m.M
									v185 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v182))
								}
							}
							F_dlfree(m, v174)
							mBase = m.M
						} else {
						}
						m.G0 = v12 + int32(16)
						return
					}
				}
			}
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v169 = m.ExcPending
		if v169 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNKSt3__214error_category10equivalentERKNS_10error_codeEi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	return base.B2i32(l0 == v4) & base.B2i32(v6 == l2)
}
func F__ZNKSt3__215__codecvt_utf16IDiLb0EE6do_outER11__mbstate_tPKDiS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v13&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v95
	return v94
L2:
	;
	if l6-l5 < int32(2) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v24 = l5
	goto L4
L4:
	;
	v25 = int32(0)
	if base.Ui32(l3) <= base.Ui32(l2) {
		v94 = v25
		v95 = l2
		v98 = v24
		goto L1
	} else {
		goto L8
	}
L5:
	;
	v94 = int32(1)
	v95 = l2
	v98 = l5
	goto L1
L6:
	;
	goto L7
L7:
	;
	v20 = int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v20)
	v24 = l5 + int32(2)
	goto L4
L8:
	;
	v29 = l2
	v32 = v24
	goto L9
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if base.Ui32(v12) < base.Ui32(v38) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v94 = v25
	v95 = v91
	v98 = v89
	goto L1
L11:
	;
	v94 = int32(2)
	v95 = v29
	v98 = v32
	goto L1
L12:
	;
	goto L13
L13:
	;
	if v38&int32(-2048) == int32(55296) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v94 = int32(2)
	v95 = v29
	v98 = v32
	goto L1
L15:
	;
	goto L16
L16:
	;
	v46 = l6 - v32
	if base.Ui32(v38) <= base.Ui32(int32(65535)) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v38)
	v89 = v86 + int32(1)
	v91 = v29 + int32(4)
	if base.Ui32(v91) < base.Ui32(l3) {
		v29 = v91
		v32 = v89
		goto L9
	} else {
		goto L27
	}
L18:
	;
	if v46 < int32(2) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	if v46 < int32(4) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v94 = int32(1)
	v95 = v29
	v98 = v32
	goto L1
L22:
	;
	goto L23
L23:
	;
	v53 = int32(base.Ui32(v38) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v53)
	v86 = v32 + int32(1)
	goto L17
L24:
	;
	v94 = int32(1)
	v95 = v29
	v98 = v32
	goto L1
L25:
	;
	goto L26
L26:
	;
	v60 = int32(8)
	v62 = int32(3)
	v65 = int32(base.Ui32(v38)>>(uint(v60)%32))&v62 | int32(220)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 1))) = uint8(v65)
	v68 = int32(base.Ui32(v38) >> (uint(int32(10)) % 32))
	v72 = v68&int32(1984) + int32(16320)
	v75 = v72 | v68&int32(63)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))) = uint8(v75)
	v80 = int32(base.Ui32(v72)>>(uint(v60)%32)) | int32(216)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v80)
	v86 = v32 + v62
	goto L17
L27:
	;
	goto L10
}
func F__ZNKSt3__215__codecvt_utf16IDiLb1EE5do_inER11__mbstate_tPKcS5_RS5_PDiS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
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
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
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
func F__ZNKSt3__215__codecvt_utf16IDiLb1EE9do_lengthER11__mbstate_tPKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v94 int32
	_ = v94
	var v105 int32
	_ = v105
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if l3-l2 < int32(2) {
		v30 = l2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v105 - l2
L2:
	;
	v32 = l3 - int32(1)
	if base.Ui32(v32) <= base.Ui32(v30) {
		v105 = v30
		goto L9
	} else {
		goto L10
	}
L3:
	;
	if v7&int32(4) == int32(0) {
		v30 = l2
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v20 != int32(255) {
		v30 = l2
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v25 == int32(254) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v28 = int32(2)
	goto L8
L7:
	;
	v28 = int32(0)
	goto L8
L8:
	;
	v30 = l2 + v28
	goto L2
L9:
	;
	goto L1
L10:
	;
	if l4 == int32(0) {
		v105 = v30
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v41 = int32(1)
	v42 = v30
	goto L12
L12:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))))
	v49 = v47 << (uint(int32(8)) % 32)
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v51 = v49 | v50
	v53 = v49 & int32(64512)
	if v53 != int32(55296) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v105 = v94
	goto L9
L14:
	;
	if base.Ui32(v32) <= base.Ui32(v94) {
		v105 = v94
		goto L9
	} else {
		goto L26
	}
L15:
	;
	if v53 == int32(56320) {
		v105 = v42
		goto L9
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if l3-v42 < int32(4) {
		v105 = v42
		goto L9
	} else {
		goto L23
	}
L18:
	;
	v60 = base.B2i32(base.Ui32(v6) < base.Ui32(v51))
	if base.Ui32(v6) < base.Ui32(v51) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v61 = int32(0)
	goto L21
L20:
	;
	v61 = int32(2)
	goto L21
L21:
	;
	v62 = v42 + v61
	if v60 == int32(0) {
		v94 = v62
		goto L14
	} else {
		goto L22
	}
L22:
	;
	v105 = v62
	goto L9
L23:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 3, 1))))
	if v68&int32(252) != int32(220) {
		v105 = v42
		goto L9
	} else {
		goto L24
	}
L24:
	;
	v73 = int32(10)
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))))
	if base.Ui32(v6) < base.Ui32(v51<<(uint(v73)%32)&int32(983040)|v50<<(uint(v73)%32)&int32(64512)|(v82|v68<<(uint(int32(8))%32)&int32(768))+int32(65536)) {
		v105 = v42
		goto L9
	} else {
		goto L25
	}
L25:
	;
	v94 = v42 + int32(4)
	goto L14
L26:
	;
	if base.Ui32(v41) < base.Ui32(l4) {
		v41 = v41 + int32(1)
		v42 = v94
		goto L12
	} else {
		goto L27
	}
L27:
	;
	goto L13
}
func F__ZNKSt3__215__codecvt_utf16IDsLb1EE6do_outER11__mbstate_tPKDsS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v11&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v56
	return v55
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
		v55 = v23
		v56 = l2
		v59 = v22
		goto L1
	} else {
		goto L8
	}
L5:
	;
	v55 = int32(1)
	v56 = l2
	v59 = l5
	goto L1
L6:
	;
	goto L7
L7:
	;
	v18 = int32(65279)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v18)
	v22 = l5 + int32(2)
	goto L4
L8:
	;
	v26 = l6 - v22
	v28 = l2
	v31 = v22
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
	v55 = v23
	v56 = v52
	v59 = v50
	goto L1
L11:
	;
	v55 = int32(2)
	v56 = v28
	v59 = v31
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
	v55 = int32(2)
	v56 = v28
	v59 = v31
	goto L1
L15:
	;
	goto L16
L16:
	;
	if v26 < int32(2) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v55 = int32(1)
	v56 = v28
	v59 = v31
	goto L1
L18:
	;
	goto L19
L19:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 2))) = uint16(v35)
	v47 = int32(2)
	v50 = v31 + v47
	v52 = v28 + v47
	if base.Ui32(v52) < base.Ui32(l3) {
		v26 = v26 - v47
		v28 = v52
		v31 = v50
		goto L9
	} else {
		goto L20
	}
L20:
	;
	goto L10
}
func F__ZNKSt3__215time_get_bynameIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3__rEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(508)
}
func F__ZNKSt3__217moneypunct_bynameIcLb0EE13do_pos_formatEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v3
	return
}
func F__ZNKSt3__217moneypunct_bynameIwLb0EE16do_thousands_sepEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	return v2
}
func F__ZNKSt3__220__time_get_c_storageIwE7__am_pmEv(m *base.Module, l0 int32) int32 {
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
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	v2 = m.G0
	v5 = base.AtomicLoad32_8u(m, int32(27462652), int32(0))
	if v5&int32(1) != 0 {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462648, 0, 4)))
		return v56
	} else {
		v9 = F___cxa_guard_acquire(m, int32(27462652))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462648, 0, 4)))
				return v56
			} else {
				v17 = base.AtomicLoad32_8u(m, int32(27463784), int32(0))
				if v17&int32(1) != 0 {
					v34 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463760), int32(16510604), int32(2))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						v41 = int32(m.ExcTag)
						v42 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v2
						F___cxa_guard_abort(m, int32(27462652))
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
						} else {
							{
								m.ExcTag = uint32(v41)
								m.ExcVals[0] = uint64(v42)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v39 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463772), int32(16510616), int32(2))
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							v41 = int32(m.ExcTag)
							v42 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v2
							F___cxa_guard_abort(m, int32(27462652))
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
							} else {
								{
									m.ExcTag = uint32(v41)
									m.ExcVals[0] = uint64(v42)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462648, 0, 4))) = int32(27463760)
							F___cxa_guard_release(m, int32(27462652))
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462648, 0, 4)))
								return v56
							}
						}
					}
				} else {
					v21 = F___cxa_guard_acquire(m, int32(27463784))
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						v41 = int32(m.ExcTag)
						v42 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v2
						F___cxa_guard_abort(m, int32(27462652))
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
						} else {
							{
								m.ExcTag = uint32(v41)
								m.ExcVals[0] = uint64(v42)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						if v21 == int32(0) {
							v34 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463760), int32(16510604), int32(2))
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								v41 = int32(m.ExcTag)
								v42 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v2
								F___cxa_guard_abort(m, int32(27462652))
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
								} else {
									{
										m.ExcTag = uint32(v41)
										m.ExcVals[0] = uint64(v42)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v39 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463772), int32(16510616), int32(2))
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									v41 = int32(m.ExcTag)
									v42 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v2
									F___cxa_guard_abort(m, int32(27462652))
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
									} else {
										{
											m.ExcTag = uint32(v41)
											m.ExcVals[0] = uint64(v42)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462648, 0, 4))) = int32(27463760)
									F___cxa_guard_release(m, int32(27462652))
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										return int32(0)
									} else {
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462648, 0, 4)))
										return v56
									}
								}
							}
						} else {
							F___cxa_atexit(m, int32(6975))
							mBase = m.M
							v27 = m.ExcPending
							if v27 != 0 {
								v41 = int32(m.ExcTag)
								v42 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v2
								F___cxa_guard_abort(m, int32(27462652))
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
								} else {
									{
										m.ExcTag = uint32(v41)
										m.ExcVals[0] = uint64(v42)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								F___cxa_guard_release(m, int32(27463784))
								mBase = m.M
								v30 = m.ExcPending
								if v30 != 0 {
									v41 = int32(m.ExcTag)
									v42 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v2
									F___cxa_guard_abort(m, int32(27462652))
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
									} else {
										{
											m.ExcTag = uint32(v41)
											m.ExcVals[0] = uint64(v42)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v34 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463760), int32(16510604), int32(2))
									mBase = m.M
									v35 = m.ExcPending
									if v35 != 0 {
										v41 = int32(m.ExcTag)
										v42 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v2
										F___cxa_guard_abort(m, int32(27462652))
										mBase = m.M
										v47 = m.ExcPending
										if v47 != 0 {
										} else {
											{
												m.ExcTag = uint32(v41)
												m.ExcVals[0] = uint64(v42)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v39 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, int32(27463772), int32(16510616), int32(2))
										mBase = m.M
										v40 = m.ExcPending
										if v40 != 0 {
											v41 = int32(m.ExcTag)
											v42 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v2
											F___cxa_guard_abort(m, int32(27462652))
											mBase = m.M
											v47 = m.ExcPending
											if v47 != 0 {
											} else {
												{
													m.ExcTag = uint32(v41)
													m.ExcVals[0] = uint64(v42)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462648, 0, 4))) = int32(27463760)
											F___cxa_guard_release(m, int32(27462652))
											mBase = m.M
											v54 = m.ExcPending
											if v54 != 0 {
												return int32(0)
											} else {
												v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462648, 0, 4)))
												return v56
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
func F__ZNKSt3__25ctypeIwE10do_tolowerEPwPKw(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	if l1 != l2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = m.G0
	v10 = l1
	goto L4
L2:
	;
	v66 = l1
	goto L3
L3:
	;
	return v66
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if base.Ui32(v15) <= base.Ui32(int32(127)) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v66 = v63
	goto L3
L6:
	;
	v20 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v20&int32(1) != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v60 = v15
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v60
	v63 = v10 + int32(4)
	if v63 != l2 {
		v10 = v63
		goto L4
	} else {
		goto L24
	}
L9:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	goto L20
L10:
	;
	v24 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v24 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	goto L14
L14:
	;
	v31 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v31
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L11
	} else {
		goto L19
	}
L16:
	;
	v33 = int32(m.ExcTag)
	v34 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L11
	} else {
		goto L18
	}
L17:
	;
	goto L15
L18:
	;
	{
		m.ExcTag = uint32(v33)
		m.ExcVals[0] = uint64(v34)
		m.ExcPending = 1
	}
	goto L11
L19:
	;
	goto L9
L20:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if base.Ui32(v15-int32(65)) < base.Ui32(int32(26)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v56 = v53 + int32(32)
	goto L23
L22:
	;
	v56 = v53
	goto L23
L23:
	;
	v60 = v56
	goto L8
L24:
	;
	goto L5
}
func F__ZNKSt3__25ctypeIwE10do_toupperEPwPKw(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	if l1 != l2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = m.G0
	v10 = l1
	goto L4
L2:
	;
	v66 = l1
	goto L3
L3:
	;
	return v66
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if base.Ui32(v15) <= base.Ui32(int32(127)) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v66 = v63
	goto L3
L6:
	;
	v20 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v20&int32(1) != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v60 = v15
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v60
	v63 = v10 + int32(4)
	if v63 != l2 {
		v10 = v63
		goto L4
	} else {
		goto L24
	}
L9:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	goto L20
L10:
	;
	v24 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v24 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	goto L14
L14:
	;
	v31 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v31
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L11
	} else {
		goto L19
	}
L16:
	;
	v33 = int32(m.ExcTag)
	v34 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L11
	} else {
		goto L18
	}
L17:
	;
	goto L15
L18:
	;
	{
		m.ExcTag = uint32(v33)
		m.ExcVals[0] = uint64(v34)
		m.ExcPending = 1
	}
	goto L11
L19:
	;
	goto L9
L20:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if base.Ui32(v15-int32(97)) < base.Ui32(int32(26)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v56 = v53 - int32(32)
	goto L23
L22:
	;
	v56 = v53
	goto L23
L23:
	;
	v60 = v56
	goto L8
L24:
	;
	goto L5
}
func F__ZNKSt3__26locale4nameEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v9 int64
	_ = v9
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 155, 1))))
	if int32(0) <= v4 {
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(144))), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v9
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(152))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4))) = v15
		return
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 144, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 148, 4)))
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, l0, v17, v18)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZNKSt3__27codecvtIcc11__mbstate_tE9do_lengthERS1_PKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	v6 = l3 - l2
	if base.Ui32(v6) < base.Ui32(l4) {
		v8 = v6
	} else {
		v8 = l4
	}
	return v8
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_getES4_S4_RNS_8ios_baseERjRf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_get_floating_pointIfEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_getES4_S4_RNS_8ios_baseERjRt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedItEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_get_floating_pointIdEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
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
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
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
	var v180 int32
	_ = v180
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
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v479 int32
	_ = v479
	var v480 int64
	_ = v480
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v498 int64
	_ = v498
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v515 int64
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v544 int64
	_ = v544
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v561 int64
	_ = v561
	v12 = m.G0
	v14 = v12 - int32(336)
	m.G0 = v14
	F__ZNSt3__29__num_getIwE19__stage2_float_prepERNS_8ios_baseEPwRwS5_(m, v14+int32(204), l3, v14+int32(224), v14+int32(220), v14+int32(216))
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
	goto L7
L3:
	;
	v529 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v529 < int32(0) {
		goto L175
	} else {
		goto L176
	}
L4:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v524 | int32(2)
	goto L3
L5:
	;
	if base.B2i32(v519 == int32(-1))^v457 != 0 {
		goto L3
	} else {
		goto L174
	}
L6:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4)))
	v519 = v518
	goto L5
L7:
	;
	v38 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), int32(10), int32(0))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v479 = int32(m.ExcTag)
	v480 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v483 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v483 < int32(0) {
		goto L160
	} else {
		goto L161
	}
L10:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v43 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v43 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v46 = v40
	goto L13
L12:
	;
	v46 = v14 + int32(192)
	goto L13
L13:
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
	goto L14
L14:
	;
	if v59 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	v268 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 215, 1))))
	if v268 < int32(0) {
		goto L104
	} else {
		goto L105
	}
L16:
	;
	if v60 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L17:
	;
	v86 = int32(1)
	v87 = int32(0)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4)))
	if v74 == v75 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v84 = base.B2i32(v82 == int32(-1))
	if v82 == int32(-1) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 36, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32) int32)(m, v59)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L9
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v82 = v81
	goto L20
L24:
	;
	v82 = v79
	goto L20
L25:
	;
	v85 = int32(0)
	goto L27
L26:
	;
	v85 = v59
	goto L27
L27:
	;
	v86 = v84
	v87 = v85
	goto L16
L28:
	;
	goto L15
L29:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4)))
	v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v111 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L30:
	;
	v90 = int32(0)
	if v86 == v90 {
		v107 = v90
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
	if v94 == v95 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v261 = v90
	v262 = v61
	goto L28
L34:
	;
	v104 = base.B2i32(v102 == int32(-1))
	if v102 == int32(-1) {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 36, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32) int32)(m, v60)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L9
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v102 = v101
	goto L34
L38:
	;
	v102 = v99
	goto L34
L39:
	;
	v105 = int32(0)
	goto L41
L40:
	;
	v105 = v60
	goto L41
L41:
	;
	if v86 == v104 {
		v261 = v105
		v262 = v61
		goto L28
	} else {
		goto L42
	}
L42:
	;
	v107 = v105
	goto L29
L43:
	;
	v114 = v110
	goto L45
L44:
	;
	v114 = v111
	goto L45
L45:
	;
	if v109 == v61+v114 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if int32(0) < v114 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	v180 = v61
	goto L48
L48:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v184 == v185 {
		goto L77
	} else {
		goto L78
	}
L49:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v144 = v140&int32(2147483647) - int32(1)
	v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	v148 = base.B2i32(v146 < int32(0))
	if v146 < int32(0) {
		goto L59
	} else {
		goto L60
	}
L50:
	;
	v122 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), v114, int32(0))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L9
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v125 = v114 << (uint(int32(1)) % 32)
	if v111 < int32(0) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L49
L54:
	;
	v137 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v135)), 0, 1))) = uint8(v137)
	goto L49
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4))) = v125
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v135 = v129
	goto L54
L56:
	;
	goto L57
L57:
	;
	v131 = v125 & int32(126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))) = uint8(v131)
	v135 = v14 + int32(192)
	goto L54
L58:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v174 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v174 < int32(0) {
		goto L73
	} else {
		goto L74
	}
L59:
	;
	v149 = v144
	goto L61
L60:
	;
	v149 = int32(10)
	goto L61
L61:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4)))
	if v146 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v151 = v150
	goto L64
L63:
	;
	v151 = v146
	goto L64
L64:
	;
	if base.Ui32(v151) < base.Ui32(v149) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v157 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), v149-v151, int32(0))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L9
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	if v146 < int32(0) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L58
L69:
	;
	v169 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v149)), 0, 1))) = uint8(v169)
	goto L58
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4))) = v144
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v167 = v162
	goto L69
L71:
	;
	goto L72
L72:
	;
	v163 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))) = uint8(v163)
	v167 = v14 + int32(192)
	goto L69
L73:
	;
	v177 = v171
	goto L75
L74:
	;
	v177 = v14 + int32(192)
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4))) = v177 + v114
	v180 = v177
	goto L48
L76:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 220, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4)))
	v211 = F__ZNSt3__29__num_getIwE19__stage2_float_loopEwRbRcPcRS4_wwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjPw(m, v192, v14+int32(7), v14+int32(6), v180, v14+int32(188), v199, v200, v14+int32(204), v14+int32(16), v14+int32(12), v14+int32(8), v14+int32(224))
	mBase = m.M
	if v211 != 0 {
		v261 = v107
		v262 = v180
		goto L28
	} else {
		goto L81
	}
L77:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 36, 4)))
	v189 = m.T0[v188].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L9
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v192 = v191
	goto L76
L80:
	;
	v192 = v189
	goto L76
L81:
	;
	if v58&int32(1) != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v250 == v251 {
		goto L99
	} else {
		goto L100
	}
L83:
	;
	v246 = int32(1)
	goto L82
L84:
	;
	goto L85
L85:
	;
	v215 = int32(0)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v217 = v216 - v180
	if v217 <= v215 {
		v246 = v215
		goto L82
	} else {
		goto L86
	}
L86:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	v222 = v220 - int32(43)
	switch v222 {
	case 0, 2:
		goto L87
	default:
		goto L88
	}
L87:
	;
	if v217 == int32(1) {
		v246 = v215
		goto L82
	} else {
		goto L93
	}
L88:
	;
	if v220 == int32(46) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v246 = int32(1)
	goto L82
L90:
	;
	goto L91
L91:
	;
	if base.Ui32(int32(10)) <= base.Ui32((v220-int32(48))&int32(255)) {
		v261 = v107
		v262 = v180
		goto L28
	} else {
		goto L92
	}
L92:
	;
	v246 = int32(1)
	goto L82
L93:
	;
	switch v222 {
	case 0, 2:
		goto L94
	default:
		v246 = v215
		goto L82
	}
L94:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 1, 1))))
	if v235 == int32(46) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v246 = int32(1)
	goto L82
L96:
	;
	goto L97
L97:
	;
	if base.Ui32(int32(9)) < base.Ui32((v235-int32(48))&int32(255)) {
		v261 = v107
		v262 = v180
		goto L28
	} else {
		goto L98
	}
L98:
	;
	v246 = int32(1)
	goto L82
L99:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 40, 4)))
	v255 = m.T0[v254].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L9
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))) = v250 + int32(4)
	v58 = v246
	v59 = v87
	v60 = v107
	v61 = v180
	goto L14
L102:
	;
	v58 = v246
	v59 = v87
	v60 = v107
	v61 = v180
	goto L14
L103:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v292 = F__ZNSt3__215__num_get_floatB8ne200100IdEET_PKcS3_Rj(m, v262, v291, l4)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L9
	} else {
		goto L110
	}
L104:
	;
	v271 = v267
	goto L106
L105:
	;
	v271 = v268
	goto L106
L106:
	;
	if v271 == int32(0) {
		goto L103
	} else {
		goto L107
	}
L107:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 7, 1))))
	if v274&int32(1) == int32(0) {
		goto L103
	} else {
		goto L108
	}
L108:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if int32(159) < v279-(v14+int32(16)) {
		goto L103
	} else {
		goto L109
	}
L109:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v285
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v279 + int32(4)
	goto L103
L110:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v292
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v296-(v14+int32(16)) < int32(5) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	if v87 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L112:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	v303 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 215, 1))))
	if v303 < int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v306 = v302
	goto L115
L114:
	;
	v306 = v303
	goto L115
L115:
	;
	if v306 == int32(0) {
		goto L111
	} else {
		goto L116
	}
L116:
	;
	v310 = v296 - int32(4)
	if v14+int32(16) == v296 {
		v340 = v303
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 204, 4)))
	v356 = base.B2i32(base.I32_extend8_s(v340) < int32(0))
	if base.I32_extend8_s(v340) < int32(0) {
		goto L123
	} else {
		goto L124
	}
L118:
	;
	if base.Ui32(v310) <= base.Ui32(v14+int32(16)) {
		v340 = v303
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v319 = v310
	v322 = v14 + int32(16)
	goto L120
L120:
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
		goto L120
	} else {
		goto L122
	}
L121:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 215, 1))))
	v340 = v339
	goto L117
L122:
	;
	goto L121
L123:
	;
	v357 = v351
	goto L125
L124:
	;
	v357 = v14 + int32(204)
	goto L125
L125:
	;
	if base.Ui32(v14+int32(16)) < base.Ui32(v310) {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	goto L111
L127:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	if base.I32_extend8_s(v340) < int32(0) {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	v398 = v357
	goto L129
L129:
	;
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))))
	if base.Ui32(int32(125)) < base.Ui32((v406-int32(1))&int32(255)) {
		goto L111
	} else {
		goto L140
	}
L130:
	;
	v364 = v361
	goto L132
L131:
	;
	v364 = v340 & int32(255)
	goto L132
L132:
	;
	v368 = v14 + int32(16)
	v371 = v357
	goto L133
L133:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	if base.Ui32((v379-int32(1))&int32(255)) <= base.Ui32(int32(125)) {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v398 = v391
	goto L129
L135:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	if v386 != v379 {
		goto L126
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v391 = v371 + base.B2i32(int32(1) < v357+v364-v371)
	v393 = v368 + int32(4)
	if base.Ui32(v393) < base.Ui32(v310) {
		v368 = v393
		v371 = v391
		goto L133
	} else {
		goto L139
	}
L138:
	;
	goto L137
L139:
	;
	goto L134
L140:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	if base.Ui32(v413-int32(1)) < base.Ui32(v406) {
		goto L111
	} else {
		goto L141
	}
L141:
	;
	goto L126
L142:
	;
	if v261 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L143:
	;
	v457 = int32(1)
	v458 = int32(0)
	goto L142
L144:
	;
	goto L145
L145:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v445 == v446 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v455 = base.B2i32(v453 == int32(-1))
	if v453 == int32(-1) {
		goto L151
	} else {
		goto L152
	}
L147:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 36, 4)))
	v450 = m.T0[v449].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L9
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	v453 = v452
	goto L146
L150:
	;
	v453 = v450
	goto L146
L151:
	;
	v456 = int32(0)
	goto L153
L152:
	;
	v456 = v87
	goto L153
L153:
	;
	v457 = v455
	v458 = v456
	goto L142
L154:
	;
	if v457 != 0 {
		goto L4
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 12, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 4)))
	if v461 != v462 {
		goto L6
	} else {
		goto L158
	}
L157:
	;
	goto L3
L158:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 36, 4)))
	v466 = m.T0[v465].(func(*base.Module, int32) int32)(m, v261)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L9
	} else {
		goto L159
	}
L159:
	;
	v519 = v466
	goto L5
L160:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	if v487 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L161:
	;
	goto L162
L162:
	;
	v500 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 215, 1))))
	if v500 < int32(0) {
		goto L167
	} else {
		goto L168
	}
L163:
	;
	goto L162
L164:
	;
	F_dlfree(m, v487)
	mBase = m.M
	goto L163
L165:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v491 == int32(0) {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v495 = F_malloc_usable_size(m, v487)
	mBase = m.M
	v498 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v495))
	goto L164
L167:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 204, 4)))
	if v504 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	goto L169
L169:
	;
	{
		m.ExcTag = uint32(v479)
		m.ExcVals[0] = uint64(v480)
		m.ExcPending = 1
	}
	goto L1
L170:
	;
	goto L169
L171:
	;
	F_dlfree(m, v504)
	mBase = m.M
	goto L170
L172:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v508 == int32(0) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v512 = F_malloc_usable_size(m, v504)
	mBase = m.M
	v515 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v512))
	goto L171
L174:
	;
	goto L4
L175:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	if v533 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L176:
	;
	goto L177
L177:
	;
	v546 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 215, 1))))
	if v546 < int32(0) {
		goto L182
	} else {
		goto L183
	}
L178:
	;
	goto L177
L179:
	;
	F_dlfree(m, v533)
	mBase = m.M
	goto L178
L180:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v537 == int32(0) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v541 = F_malloc_usable_size(m, v533)
	mBase = m.M
	v544 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v541))
	goto L179
L182:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 204, 4)))
	if v550 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L183:
	;
	goto L184
L184:
	;
	m.G0 = v14 + int32(336)
	return v458
L185:
	;
	goto L184
L186:
	;
	F_dlfree(m, v550)
	mBase = m.M
	goto L185
L187:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v554 == int32(0) {
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v558 = F_malloc_usable_size(m, v550)
	mBase = m.M
	v561 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v558))
	goto L186
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_get_floating_pointIfEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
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
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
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
	var v180 int32
	_ = v180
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
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v479 int32
	_ = v479
	var v480 int64
	_ = v480
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v498 int64
	_ = v498
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v515 int64
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v544 int64
	_ = v544
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v561 int64
	_ = v561
	v12 = m.G0
	v14 = v12 - int32(336)
	m.G0 = v14
	F__ZNSt3__29__num_getIwE19__stage2_float_prepERNS_8ios_baseEPwRwS5_(m, v14+int32(204), l3, v14+int32(224), v14+int32(220), v14+int32(216))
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
	goto L7
L3:
	;
	v529 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v529 < int32(0) {
		goto L175
	} else {
		goto L176
	}
L4:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v524 | int32(2)
	goto L3
L5:
	;
	if base.B2i32(v519 == int32(-1))^v457 != 0 {
		goto L3
	} else {
		goto L174
	}
L6:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4)))
	v519 = v518
	goto L5
L7:
	;
	v38 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), int32(10), int32(0))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v479 = int32(m.ExcTag)
	v480 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v483 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v483 < int32(0) {
		goto L160
	} else {
		goto L161
	}
L10:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v43 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v43 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v46 = v40
	goto L13
L12:
	;
	v46 = v14 + int32(192)
	goto L13
L13:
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
	goto L14
L14:
	;
	if v59 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	v268 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 215, 1))))
	if v268 < int32(0) {
		goto L104
	} else {
		goto L105
	}
L16:
	;
	if v60 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L17:
	;
	v86 = int32(1)
	v87 = int32(0)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4)))
	if v74 == v75 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v84 = base.B2i32(v82 == int32(-1))
	if v82 == int32(-1) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 36, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32) int32)(m, v59)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L9
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v82 = v81
	goto L20
L24:
	;
	v82 = v79
	goto L20
L25:
	;
	v85 = int32(0)
	goto L27
L26:
	;
	v85 = v59
	goto L27
L27:
	;
	v86 = v84
	v87 = v85
	goto L16
L28:
	;
	goto L15
L29:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4)))
	v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v111 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L30:
	;
	v90 = int32(0)
	if v86 == v90 {
		v107 = v90
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4)))
	if v94 == v95 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v261 = v90
	v262 = v61
	goto L28
L34:
	;
	v104 = base.B2i32(v102 == int32(-1))
	if v102 == int32(-1) {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 36, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32) int32)(m, v60)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L9
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v102 = v101
	goto L34
L38:
	;
	v102 = v99
	goto L34
L39:
	;
	v105 = int32(0)
	goto L41
L40:
	;
	v105 = v60
	goto L41
L41:
	;
	if v86 == v104 {
		v261 = v105
		v262 = v61
		goto L28
	} else {
		goto L42
	}
L42:
	;
	v107 = v105
	goto L29
L43:
	;
	v114 = v110
	goto L45
L44:
	;
	v114 = v111
	goto L45
L45:
	;
	if v109 == v61+v114 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if int32(0) < v114 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	v180 = v61
	goto L48
L48:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v184 == v185 {
		goto L77
	} else {
		goto L78
	}
L49:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v144 = v140&int32(2147483647) - int32(1)
	v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	v148 = base.B2i32(v146 < int32(0))
	if v146 < int32(0) {
		goto L59
	} else {
		goto L60
	}
L50:
	;
	v122 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), v114, int32(0))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L9
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v125 = v114 << (uint(int32(1)) % 32)
	if v111 < int32(0) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L49
L54:
	;
	v137 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v135)), 0, 1))) = uint8(v137)
	goto L49
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4))) = v125
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v135 = v129
	goto L54
L56:
	;
	goto L57
L57:
	;
	v131 = v125 & int32(126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))) = uint8(v131)
	v135 = v14 + int32(192)
	goto L54
L58:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v174 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))))
	if v174 < int32(0) {
		goto L73
	} else {
		goto L74
	}
L59:
	;
	v149 = v144
	goto L61
L60:
	;
	v149 = int32(10)
	goto L61
L61:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4)))
	if v146 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v151 = v150
	goto L64
L63:
	;
	v151 = v146
	goto L64
L64:
	;
	if base.Ui32(v151) < base.Ui32(v149) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v157 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(192), v149-v151, int32(0))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L9
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	if v146 < int32(0) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L58
L69:
	;
	v169 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v149)), 0, 1))) = uint8(v169)
	goto L58
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 196, 4))) = v144
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	v167 = v162
	goto L69
L71:
	;
	goto L72
L72:
	;
	v163 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 203, 1))) = uint8(v163)
	v167 = v14 + int32(192)
	goto L69
L73:
	;
	v177 = v171
	goto L75
L74:
	;
	v177 = v14 + int32(192)
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4))) = v177 + v114
	v180 = v177
	goto L48
L76:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 220, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 216, 4)))
	v211 = F__ZNSt3__29__num_getIwE19__stage2_float_loopEwRbRcPcRS4_wwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjPw(m, v192, v14+int32(7), v14+int32(6), v180, v14+int32(188), v199, v200, v14+int32(204), v14+int32(16), v14+int32(12), v14+int32(8), v14+int32(224))
	mBase = m.M
	if v211 != 0 {
		v261 = v107
		v262 = v180
		goto L28
	} else {
		goto L81
	}
L77:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 36, 4)))
	v189 = m.T0[v188].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L9
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v192 = v191
	goto L76
L80:
	;
	v192 = v189
	goto L76
L81:
	;
	if v58&int32(1) != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v250 == v251 {
		goto L99
	} else {
		goto L100
	}
L83:
	;
	v246 = int32(1)
	goto L82
L84:
	;
	goto L85
L85:
	;
	v215 = int32(0)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v217 = v216 - v180
	if v217 <= v215 {
		v246 = v215
		goto L82
	} else {
		goto L86
	}
L86:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	v222 = v220 - int32(43)
	switch v222 {
	case 0, 2:
		goto L87
	default:
		goto L88
	}
L87:
	;
	if v217 == int32(1) {
		v246 = v215
		goto L82
	} else {
		goto L93
	}
L88:
	;
	if v220 == int32(46) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v246 = int32(1)
	goto L82
L90:
	;
	goto L91
L91:
	;
	if base.Ui32(int32(10)) <= base.Ui32((v220-int32(48))&int32(255)) {
		v261 = v107
		v262 = v180
		goto L28
	} else {
		goto L92
	}
L92:
	;
	v246 = int32(1)
	goto L82
L93:
	;
	switch v222 {
	case 0, 2:
		goto L94
	default:
		v246 = v215
		goto L82
	}
L94:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 1, 1))))
	if v235 == int32(46) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v246 = int32(1)
	goto L82
L96:
	;
	goto L97
L97:
	;
	if base.Ui32(int32(9)) < base.Ui32((v235-int32(48))&int32(255)) {
		v261 = v107
		v262 = v180
		goto L28
	} else {
		goto L98
	}
L98:
	;
	v246 = int32(1)
	goto L82
L99:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 40, 4)))
	v255 = m.T0[v254].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L9
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4))) = v250 + int32(4)
	v58 = v246
	v59 = v87
	v60 = v107
	v61 = v180
	goto L14
L102:
	;
	v58 = v246
	v59 = v87
	v60 = v107
	v61 = v180
	goto L14
L103:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4)))
	v292 = F__ZNSt3__215__num_get_floatB8ne200100IfEET_PKcS3_Rj(m, v262, v291, l4)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L9
	} else {
		goto L110
	}
L104:
	;
	v271 = v267
	goto L106
L105:
	;
	v271 = v268
	goto L106
L106:
	;
	if v271 == int32(0) {
		goto L103
	} else {
		goto L107
	}
L107:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 7, 1))))
	if v274&int32(1) == int32(0) {
		goto L103
	} else {
		goto L108
	}
L108:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if int32(159) < v279-(v14+int32(16)) {
		goto L103
	} else {
		goto L109
	}
L109:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v285
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v279 + int32(4)
	goto L103
L110:
	;
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v292
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v296-(v14+int32(16)) < int32(5) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	if v87 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L112:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	v303 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 215, 1))))
	if v303 < int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v306 = v302
	goto L115
L114:
	;
	v306 = v303
	goto L115
L115:
	;
	if v306 == int32(0) {
		goto L111
	} else {
		goto L116
	}
L116:
	;
	v310 = v296 - int32(4)
	if v14+int32(16) == v296 {
		v340 = v303
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 204, 4)))
	v356 = base.B2i32(base.I32_extend8_s(v340) < int32(0))
	if base.I32_extend8_s(v340) < int32(0) {
		goto L123
	} else {
		goto L124
	}
L118:
	;
	if base.Ui32(v310) <= base.Ui32(v14+int32(16)) {
		v340 = v303
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v319 = v310
	v322 = v14 + int32(16)
	goto L120
L120:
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
		goto L120
	} else {
		goto L122
	}
L121:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 215, 1))))
	v340 = v339
	goto L117
L122:
	;
	goto L121
L123:
	;
	v357 = v351
	goto L125
L124:
	;
	v357 = v14 + int32(204)
	goto L125
L125:
	;
	if base.Ui32(v14+int32(16)) < base.Ui32(v310) {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	goto L111
L127:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 208, 4)))
	if base.I32_extend8_s(v340) < int32(0) {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	v398 = v357
	goto L129
L129:
	;
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))))
	if base.Ui32(int32(125)) < base.Ui32((v406-int32(1))&int32(255)) {
		goto L111
	} else {
		goto L140
	}
L130:
	;
	v364 = v361
	goto L132
L131:
	;
	v364 = v340 & int32(255)
	goto L132
L132:
	;
	v368 = v14 + int32(16)
	v371 = v357
	goto L133
L133:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	if base.Ui32((v379-int32(1))&int32(255)) <= base.Ui32(int32(125)) {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v398 = v391
	goto L129
L135:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	if v386 != v379 {
		goto L126
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v391 = v371 + base.B2i32(int32(1) < v357+v364-v371)
	v393 = v368 + int32(4)
	if base.Ui32(v393) < base.Ui32(v310) {
		v368 = v393
		v371 = v391
		goto L133
	} else {
		goto L139
	}
L138:
	;
	goto L137
L139:
	;
	goto L134
L140:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	if base.Ui32(v413-int32(1)) < base.Ui32(v406) {
		goto L111
	} else {
		goto L141
	}
L141:
	;
	goto L126
L142:
	;
	if v261 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L143:
	;
	v457 = int32(1)
	v458 = int32(0)
	goto L142
L144:
	;
	goto L145
L145:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4)))
	if v445 == v446 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v455 = base.B2i32(v453 == int32(-1))
	if v453 == int32(-1) {
		goto L151
	} else {
		goto L152
	}
L147:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 36, 4)))
	v450 = m.T0[v449].(func(*base.Module, int32) int32)(m, v87)
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L9
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	v453 = v452
	goto L146
L150:
	;
	v453 = v450
	goto L146
L151:
	;
	v456 = int32(0)
	goto L153
L152:
	;
	v456 = v87
	goto L153
L153:
	;
	v457 = v455
	v458 = v456
	goto L142
L154:
	;
	if v457 != 0 {
		goto L4
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 12, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 16, 4)))
	if v461 != v462 {
		goto L6
	} else {
		goto L158
	}
L157:
	;
	goto L3
L158:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 36, 4)))
	v466 = m.T0[v465].(func(*base.Module, int32) int32)(m, v261)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L9
	} else {
		goto L159
	}
L159:
	;
	v519 = v466
	goto L5
L160:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	if v487 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L161:
	;
	goto L162
L162:
	;
	v500 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 215, 1))))
	if v500 < int32(0) {
		goto L167
	} else {
		goto L168
	}
L163:
	;
	goto L162
L164:
	;
	F_dlfree(m, v487)
	mBase = m.M
	goto L163
L165:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v491 == int32(0) {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v495 = F_malloc_usable_size(m, v487)
	mBase = m.M
	v498 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v495))
	goto L164
L167:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 204, 4)))
	if v504 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	goto L169
L169:
	;
	{
		m.ExcTag = uint32(v479)
		m.ExcVals[0] = uint64(v480)
		m.ExcPending = 1
	}
	goto L1
L170:
	;
	goto L169
L171:
	;
	F_dlfree(m, v504)
	mBase = m.M
	goto L170
L172:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v508 == int32(0) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v512 = F_malloc_usable_size(m, v504)
	mBase = m.M
	v515 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v512))
	goto L171
L174:
	;
	goto L4
L175:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 192, 4)))
	if v533 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L176:
	;
	goto L177
L177:
	;
	v546 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 215, 1))))
	if v546 < int32(0) {
		goto L182
	} else {
		goto L183
	}
L178:
	;
	goto L177
L179:
	;
	F_dlfree(m, v533)
	mBase = m.M
	goto L178
L180:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v537 == int32(0) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v541 = F_malloc_usable_size(m, v533)
	mBase = m.M
	v544 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v541))
	goto L179
L182:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 212, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 204, 4)))
	if v550 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L183:
	;
	goto L184
L184:
	;
	m.G0 = v14 + int32(336)
	return v458
L185:
	;
	goto L184
L186:
	;
	F_dlfree(m, v550)
	mBase = m.M
	goto L185
L187:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v554 == int32(0) {
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v558 = F_malloc_usable_size(m, v550)
	mBase = m.M
	v561 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v558))
	goto L186
}
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IxEES4_S4_RNS_8ios_baseEcT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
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
	v12 = v10 - int32(112)
	m.G0 = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 8))) = int64(37)
	v19 = v12 + int32(104) | int32(1)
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
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 105, 1))) = uint8(v31)
				v37 = v12 + int32(104) | int32(2)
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
		v125 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(80), int32(24), v122, v12+int32(104), v12)
		mBase = m.M
		v126 = m.ExcPending
		if v126 != 0 {
			return int32(0)
		} else {
			v129 = v125 + (v12 + int32(80))
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			switch v130&int32(176) - int32(16) {
			case 0:
				v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 1))))
				switch v135 - int32(43) {
				case 0, 2:
					v158 = v12 + int32(80) | int32(1)
				default:
					if v125 < int32(2) {
						v158 = v12 + int32(80)
					} else {
						if v135 != int32(48) {
							v158 = v12 + int32(80)
						} else {
							v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 81, 1))))
							if v146|int32(32) != int32(120) {
								v158 = v12 + int32(80)
							} else {
								v158 = v12 + int32(80) | int32(2)
							}
						}
					}
				}
			default:
				v158 = v12 + int32(80)
			case 16:
				v158 = v129
			}
			v163 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(20), l2+int32(28))
			mBase = m.M
			F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m, v12+int32(80), v158, v129, v12+int32(32), v12+int32(28), v12+int32(24), v12+int32(20))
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
					v193 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(32), v191, v192, l2, l3)
					mBase = m.M
					v194 = m.ExcPending
					if v194 != 0 {
						return int32(0)
					} else {
						m.G0 = v12 + int32(112)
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
				v125 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(80), int32(24), v122, v12+int32(104), v12)
				mBase = m.M
				v126 = m.ExcPending
				if v126 != 0 {
					return int32(0)
				} else {
					v129 = v125 + (v12 + int32(80))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					switch v130&int32(176) - int32(16) {
					case 0:
						v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 1))))
						switch v135 - int32(43) {
						case 0, 2:
							v158 = v12 + int32(80) | int32(1)
						default:
							if v125 < int32(2) {
								v158 = v12 + int32(80)
							} else {
								if v135 != int32(48) {
									v158 = v12 + int32(80)
								} else {
									v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 81, 1))))
									if v146|int32(32) != int32(120) {
										v158 = v12 + int32(80)
									} else {
										v158 = v12 + int32(80) | int32(2)
									}
								}
							}
						}
					default:
						v158 = v12 + int32(80)
					case 16:
						v158 = v129
					}
					v163 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(20), l2+int32(28))
					mBase = m.M
					F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m, v12+int32(80), v158, v129, v12+int32(32), v12+int32(28), v12+int32(24), v12+int32(20))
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
							v193 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(32), v191, v192, l2, l3)
							mBase = m.M
							v194 = m.ExcPending
							if v194 != 0 {
								return int32(0)
							} else {
								m.G0 = v12 + int32(112)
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
						v125 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(80), int32(24), v122, v12+int32(104), v12)
						mBase = m.M
						v126 = m.ExcPending
						if v126 != 0 {
							return int32(0)
						} else {
							v129 = v125 + (v12 + int32(80))
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							switch v130&int32(176) - int32(16) {
							case 0:
								v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 1))))
								switch v135 - int32(43) {
								case 0, 2:
									v158 = v12 + int32(80) | int32(1)
								default:
									if v125 < int32(2) {
										v158 = v12 + int32(80)
									} else {
										if v135 != int32(48) {
											v158 = v12 + int32(80)
										} else {
											v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 81, 1))))
											if v146|int32(32) != int32(120) {
												v158 = v12 + int32(80)
											} else {
												v158 = v12 + int32(80) | int32(2)
											}
										}
									}
								}
							default:
								v158 = v12 + int32(80)
							case 16:
								v158 = v129
							}
							v163 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(20), l2+int32(28))
							mBase = m.M
							F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m, v12+int32(80), v158, v129, v12+int32(32), v12+int32(28), v12+int32(24), v12+int32(20))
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
									v193 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(32), v191, v192, l2, l3)
									mBase = m.M
									v194 = m.ExcPending
									if v194 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(112)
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
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_putES4_RNS_8ios_baseEce(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32 {
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v8 = F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_put_floating_pointB8ne200100IeEES4_S4_RNS_8ios_baseEcT_PKc(m, l0, l1, l2, l3, l4, l5, int32(8763089))
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IlEES4_S4_RNS_8ios_baseEwT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int64
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	v10 = m.G0
	v12 = v10 - int32(144)
	m.G0 = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 8))) = int64(37)
	v19 = v12 + int32(136) | int32(1)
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
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 137, 1))) = uint8(v31)
				v37 = v12 + int32(136) | int32(2)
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
		v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
		v125 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(123), int32(13), v122, v12+int32(136), v12)
		mBase = m.M
		v126 = m.ExcPending
		if v126 != 0 {
			return int32(0)
		} else {
			v129 = v125 + (v12 + int32(123))
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			switch v130&int32(176) - int32(16) {
			case 0:
				v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 123, 1))))
				switch v135 - int32(43) {
				case 0, 2:
					v154 = v12 + int32(124)
				default:
					if v125 < int32(2) {
						v154 = v12 + int32(123)
					} else {
						if v135 != int32(48) {
							v154 = v12 + int32(123)
						} else {
							v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 1))))
							if v144|int32(32) != int32(120) {
								v154 = v12 + int32(123)
							} else {
								v154 = v12 + int32(125)
							}
						}
					}
				}
			default:
				v154 = v12 + int32(123)
			case 16:
				v154 = v129
			}
			v159 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(4), l2+int32(28))
			mBase = m.M
			F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v12+int32(123), v154, v129, v12+int32(16), v12+int32(12), v12+int32(8), v12+int32(4))
			mBase = m.M
			v171 = m.ExcPending
			if v171 != 0 {
				v172 = int32(m.ExcTag)
				v173 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v178 = F__ZNSt3__26localeD1Ev(m, v12+int32(4))
				mBase = m.M
				v179 = m.ExcPending
				if v179 != 0 {
				} else {
					{
						m.ExcTag = uint32(v172)
						m.ExcVals[0] = uint64(v173)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v183 = F__ZNSt3__26localeD1Ev(m, v12+int32(4))
				mBase = m.M
				v184 = m.ExcPending
				if v184 != 0 {
					return int32(0)
				} else {
					v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
					v189 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(16), v187, v188, l2, l3)
					mBase = m.M
					v190 = m.ExcPending
					if v190 != 0 {
						return int32(0)
					} else {
						m.G0 = v12 + int32(144)
						return v189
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
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
				v125 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(123), int32(13), v122, v12+int32(136), v12)
				mBase = m.M
				v126 = m.ExcPending
				if v126 != 0 {
					return int32(0)
				} else {
					v129 = v125 + (v12 + int32(123))
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					switch v130&int32(176) - int32(16) {
					case 0:
						v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 123, 1))))
						switch v135 - int32(43) {
						case 0, 2:
							v154 = v12 + int32(124)
						default:
							if v125 < int32(2) {
								v154 = v12 + int32(123)
							} else {
								if v135 != int32(48) {
									v154 = v12 + int32(123)
								} else {
									v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 1))))
									if v144|int32(32) != int32(120) {
										v154 = v12 + int32(123)
									} else {
										v154 = v12 + int32(125)
									}
								}
							}
						}
					default:
						v154 = v12 + int32(123)
					case 16:
						v154 = v129
					}
					v159 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(4), l2+int32(28))
					mBase = m.M
					F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v12+int32(123), v154, v129, v12+int32(16), v12+int32(12), v12+int32(8), v12+int32(4))
					mBase = m.M
					v171 = m.ExcPending
					if v171 != 0 {
						v172 = int32(m.ExcTag)
						v173 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v178 = F__ZNSt3__26localeD1Ev(m, v12+int32(4))
						mBase = m.M
						v179 = m.ExcPending
						if v179 != 0 {
						} else {
							{
								m.ExcTag = uint32(v172)
								m.ExcVals[0] = uint64(v173)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v183 = F__ZNSt3__26localeD1Ev(m, v12+int32(4))
						mBase = m.M
						v184 = m.ExcPending
						if v184 != 0 {
							return int32(0)
						} else {
							v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
							v189 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(16), v187, v188, l2, l3)
							mBase = m.M
							v190 = m.ExcPending
							if v190 != 0 {
								return int32(0)
							} else {
								m.G0 = v12 + int32(144)
								return v189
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
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
						v125 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(123), int32(13), v122, v12+int32(136), v12)
						mBase = m.M
						v126 = m.ExcPending
						if v126 != 0 {
							return int32(0)
						} else {
							v129 = v125 + (v12 + int32(123))
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							switch v130&int32(176) - int32(16) {
							case 0:
								v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 123, 1))))
								switch v135 - int32(43) {
								case 0, 2:
									v154 = v12 + int32(124)
								default:
									if v125 < int32(2) {
										v154 = v12 + int32(123)
									} else {
										if v135 != int32(48) {
											v154 = v12 + int32(123)
										} else {
											v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 1))))
											if v144|int32(32) != int32(120) {
												v154 = v12 + int32(123)
											} else {
												v154 = v12 + int32(125)
											}
										}
									}
								}
							default:
								v154 = v12 + int32(123)
							case 16:
								v154 = v129
							}
							v159 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(4), l2+int32(28))
							mBase = m.M
							F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v12+int32(123), v154, v129, v12+int32(16), v12+int32(12), v12+int32(8), v12+int32(4))
							mBase = m.M
							v171 = m.ExcPending
							if v171 != 0 {
								v172 = int32(m.ExcTag)
								v173 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v178 = F__ZNSt3__26localeD1Ev(m, v12+int32(4))
								mBase = m.M
								v179 = m.ExcPending
								if v179 != 0 {
								} else {
									{
										m.ExcTag = uint32(v172)
										m.ExcVals[0] = uint64(v173)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v183 = F__ZNSt3__26localeD1Ev(m, v12+int32(4))
								mBase = m.M
								v184 = m.ExcPending
								if v184 != 0 {
									return int32(0)
								} else {
									v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
									v189 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(16), v187, v188, l2, l3)
									mBase = m.M
									v190 = m.ExcPending
									if v190 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(144)
										return v189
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
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100ImEES4_S4_RNS_8ios_baseEwT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	v10 = m.G0
	v12 = v10 - int32(144)
	m.G0 = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 8))) = int64(37)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v16&int32(512) != 0 {
		v19 = int32(35)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 137, 1))) = uint8(v19)
		v29 = v12 + int32(136) | int32(2)
	} else {
		v29 = v12 + int32(136) | int32(1)
	}
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	if v30 != 0 {
		v38 = l5 + int32(1)
		v39 = v29
		v40 = v30
		for {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v40)
			v43 = int32(1)
			v44 = v39 + v43
			v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
			if v45 != 0 {
				v38 = v38 + v43
				v39 = v44
				v40 = v45
				continue
			} else {
				break
			}
			break
		}
		v54 = v44
	} else {
		v54 = v29
	}
	v59 = v16 & int32(74)
	if v59 == int32(64) {
		v70 = int32(111)
	} else {
		if v16&int32(16384) != 0 {
			v66 = int32(88)
		} else {
			v66 = int32(120)
		}
		if v59 == int32(8) {
			v70 = v66
		} else {
			v70 = int32(117)
		}
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v70)
	v74 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v74&int32(1) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
		v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
		v109 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(123), int32(13), v106, v12+int32(136), v12)
		mBase = m.M
		v110 = m.ExcPending
		if v110 != 0 {
			return int32(0)
		} else {
			v113 = v109 + (v12 + int32(123))
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			switch v114&int32(176) - int32(16) {
			case 0:
				v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 123, 1))))
				switch v119 - int32(43) {
				case 0, 2:
					v138 = v12 + int32(124)
				default:
					if v109 < int32(2) {
						v138 = v12 + int32(123)
					} else {
						if v119 != int32(48) {
							v138 = v12 + int32(123)
						} else {
							v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 1))))
							if v128|int32(32) != int32(120) {
								v138 = v12 + int32(123)
							} else {
								v138 = v12 + int32(125)
							}
						}
					}
				}
			default:
				v138 = v12 + int32(123)
			case 16:
				v138 = v113
			}
			v143 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(4), l2+int32(28))
			mBase = m.M
			F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v12+int32(123), v138, v113, v12+int32(16), v12+int32(12), v12+int32(8), v12+int32(4))
			mBase = m.M
			v155 = m.ExcPending
			if v155 != 0 {
				v156 = int32(m.ExcTag)
				v157 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v162 = F__ZNSt3__26localeD1Ev(m, v12+int32(4))
				mBase = m.M
				v163 = m.ExcPending
				if v163 != 0 {
				} else {
					{
						m.ExcTag = uint32(v156)
						m.ExcVals[0] = uint64(v157)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v167 = F__ZNSt3__26localeD1Ev(m, v12+int32(4))
				mBase = m.M
				v168 = m.ExcPending
				if v168 != 0 {
					return int32(0)
				} else {
					v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
					v173 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(16), v171, v172, l2, l3)
					mBase = m.M
					v174 = m.ExcPending
					if v174 != 0 {
						return int32(0)
					} else {
						m.G0 = v12 + int32(144)
						return v173
					}
				}
			}
		}
	} else {
		v78 = F___cxa_guard_acquire(m, int32(27462348))
		mBase = m.M
		v81 = m.ExcPending
		if v81 != 0 {
			return int32(0)
		} else {
			if v78 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
				v109 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(123), int32(13), v106, v12+int32(136), v12)
				mBase = m.M
				v110 = m.ExcPending
				if v110 != 0 {
					return int32(0)
				} else {
					v113 = v109 + (v12 + int32(123))
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					switch v114&int32(176) - int32(16) {
					case 0:
						v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 123, 1))))
						switch v119 - int32(43) {
						case 0, 2:
							v138 = v12 + int32(124)
						default:
							if v109 < int32(2) {
								v138 = v12 + int32(123)
							} else {
								if v119 != int32(48) {
									v138 = v12 + int32(123)
								} else {
									v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 1))))
									if v128|int32(32) != int32(120) {
										v138 = v12 + int32(123)
									} else {
										v138 = v12 + int32(125)
									}
								}
							}
						}
					default:
						v138 = v12 + int32(123)
					case 16:
						v138 = v113
					}
					v143 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(4), l2+int32(28))
					mBase = m.M
					F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v12+int32(123), v138, v113, v12+int32(16), v12+int32(12), v12+int32(8), v12+int32(4))
					mBase = m.M
					v155 = m.ExcPending
					if v155 != 0 {
						v156 = int32(m.ExcTag)
						v157 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v162 = F__ZNSt3__26localeD1Ev(m, v12+int32(4))
						mBase = m.M
						v163 = m.ExcPending
						if v163 != 0 {
						} else {
							{
								m.ExcTag = uint32(v156)
								m.ExcVals[0] = uint64(v157)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v167 = F__ZNSt3__26localeD1Ev(m, v12+int32(4))
						mBase = m.M
						v168 = m.ExcPending
						if v168 != 0 {
							return int32(0)
						} else {
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
							v173 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(16), v171, v172, l2, l3)
							mBase = m.M
							v174 = m.ExcPending
							if v174 != 0 {
								return int32(0)
							} else {
								m.G0 = v12 + int32(144)
								return v173
							}
						}
					}
				}
			} else {
				v85 = F___newlocale(m, int32(8796173))
				mBase = m.M
				v86 = m.ExcPending
				if v86 != 0 {
					v87 = int32(m.ExcTag)
					v88 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					F___cxa_guard_abort(m, int32(27462348))
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
					} else {
						{
							m.ExcTag = uint32(v87)
							m.ExcVals[0] = uint64(v88)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v85
					F___cxa_guard_release(m, int32(27462348))
					mBase = m.M
					v99 = m.ExcPending
					if v99 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
						v109 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(123), int32(13), v106, v12+int32(136), v12)
						mBase = m.M
						v110 = m.ExcPending
						if v110 != 0 {
							return int32(0)
						} else {
							v113 = v109 + (v12 + int32(123))
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							switch v114&int32(176) - int32(16) {
							case 0:
								v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 123, 1))))
								switch v119 - int32(43) {
								case 0, 2:
									v138 = v12 + int32(124)
								default:
									if v109 < int32(2) {
										v138 = v12 + int32(123)
									} else {
										if v119 != int32(48) {
											v138 = v12 + int32(123)
										} else {
											v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 1))))
											if v128|int32(32) != int32(120) {
												v138 = v12 + int32(123)
											} else {
												v138 = v12 + int32(125)
											}
										}
									}
								}
							default:
								v138 = v12 + int32(123)
							case 16:
								v138 = v113
							}
							v143 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(4), l2+int32(28))
							mBase = m.M
							F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v12+int32(123), v138, v113, v12+int32(16), v12+int32(12), v12+int32(8), v12+int32(4))
							mBase = m.M
							v155 = m.ExcPending
							if v155 != 0 {
								v156 = int32(m.ExcTag)
								v157 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v162 = F__ZNSt3__26localeD1Ev(m, v12+int32(4))
								mBase = m.M
								v163 = m.ExcPending
								if v163 != 0 {
								} else {
									{
										m.ExcTag = uint32(v156)
										m.ExcVals[0] = uint64(v157)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v167 = F__ZNSt3__26localeD1Ev(m, v12+int32(4))
								mBase = m.M
								v168 = m.ExcPending
								if v168 != 0 {
									return int32(0)
								} else {
									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
									v173 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(16), v171, v172, l2, l3)
									mBase = m.M
									v174 = m.ExcPending
									if v174 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(144)
										return v173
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
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_put_floating_pointB8ne200100IeEES4_S4_RNS_8ios_baseEwT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v313 int32
	_ = v313
	var v322 int32
	_ = v322
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int64
	_ = v352
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int64
	_ = v371
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v384 int64
	_ = v384
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v394 int64
	_ = v394
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v407 int64
	_ = v407
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v422 int64
	_ = v422
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v434 int64
	_ = v434
	v13 = m.G0
	v15 = v13 - int32(400)
	m.G0 = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 392, 8))) = int64(37)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v19&int32(2048) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = int32(43)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 393, 1))) = uint8(v22)
	v32 = v15 + int32(392) | int32(2)
	goto L3
L2:
	;
	v32 = v15 + int32(392) | int32(1)
	goto L3
L3:
	;
	if v19&int32(1024) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v35 = int32(35)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v35)
	v39 = v32 + int32(1)
	goto L6
L5:
	;
	v39 = v32
	goto L6
L6:
	;
	v40 = int32(260)
	v41 = v19 & v40
	if v41 != v40 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v44 = int32(10798)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))) = uint16(v44)
	v48 = v39 + int32(2)
	goto L9
L8:
	;
	v48 = v39
	goto L9
L9:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))))
	if v49 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v52 = v49
	v58 = l6 + int32(1)
	v60 = v48
	goto L13
L11:
	;
	v78 = v48
	goto L12
L12:
	;
	v83 = v19 & int32(16384)
	goto L17
L13:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v52)
	v65 = int32(1)
	v66 = v60 + v65
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	if v67 != 0 {
		v52 = v67
		v58 = v58 + v65
		v60 = v66
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v78 = v66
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
	if v41 != int32(256) {
		goto L27
	} else {
		goto L28
	}
L18:
	;
	if v336 != 0 {
		goto L152
	} else {
		goto L153
	}
L19:
	;
	v393 = int32(m.ExcTag)
	v394 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	if v388 != 0 {
		goto L144
	} else {
		goto L145
	}
L20:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 348, 4)))
	v298 = v297 + v294
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	switch v299&int32(176) - int32(16) {
	case 0:
		goto L107
	default:
		goto L106
	case 16:
		v322 = v298
		goto L105
	}
L21:
	;
	if v288 == int32(-1) {
		goto L101
	} else {
		goto L102
	}
L22:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(80))), 0, 8))) = l4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(88))), 0, 8))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = v219
	goto L85
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v116
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		v388 = v104
		goto L19
	} else {
		goto L84
	}
L24:
	;
	if v83 != 0 {
		goto L52
	} else {
		goto L53
	}
L25:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v99)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 348, 4))) = v15 + int32(352)
	v104 = int32(0)
	v107 = base.AtomicLoad32_8u(m, int32(27462348), v104)
	if v107&int32(1) != 0 {
		goto L22
	} else {
		goto L41
	}
L26:
	;
	if v41 == int32(260) {
		goto L24
	} else {
		goto L37
	}
L27:
	;
	if v41 != int32(4) {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	if v83 != 0 {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	if v83 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v90 = int32(70)
	goto L33
L32:
	;
	v90 = int32(102)
	goto L33
L33:
	;
	v99 = v90
	goto L25
L34:
	;
	v93 = int32(69)
	goto L36
L35:
	;
	v93 = int32(101)
	goto L36
L36:
	;
	v99 = v93
	goto L25
L37:
	;
	if v83 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v98 = int32(71)
	goto L40
L39:
	;
	v98 = int32(103)
	goto L40
L40:
	;
	v99 = v98
	goto L25
L41:
	;
	v111 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		v388 = v104
		goto L19
	} else {
		goto L42
	}
L42:
	;
	if v111 == int32(0) {
		goto L22
	} else {
		goto L43
	}
L43:
	;
	goto L44
L44:
	;
	v116 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v118 = int32(m.ExcTag)
	v119 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		v388 = v104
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
		m.ExcTag = uint32(v118)
		m.ExcVals[0] = uint64(v119)
		m.ExcPending = 1
	}
	goto L51
L51:
	;
	v388 = v104
	goto L19
L52:
	;
	v128 = int32(65)
	goto L54
L53:
	;
	v128 = int32(97)
	goto L54
L54:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 348, 4))) = v15 + int32(352)
	v133 = int32(0)
	v136 = base.AtomicLoad32_8u(m, int32(27462348), v133)
	if v136&int32(1) != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = l4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = l5
	goto L68
L56:
	;
	v140 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		v388 = v133
		goto L19
	} else {
		goto L57
	}
L57:
	;
	if v140 == int32(0) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L59
L59:
	;
	v145 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v145
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		v388 = v133
		goto L19
	} else {
		goto L67
	}
L61:
	;
	v147 = int32(m.ExcTag)
	v148 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		v388 = v133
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
		m.ExcTag = uint32(v147)
		m.ExcVals[0] = uint64(v148)
		m.ExcPending = 1
	}
	goto L66
L66:
	;
	v388 = v133
	goto L19
L67:
	;
	goto L55
L68:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	v172 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v15+int32(352), int32(30), v167, v15+int32(392), v15+int32(16))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	if v172 <= int32(29) {
		v294 = v172
		v295 = v133
		goto L20
	} else {
		goto L72
	}
L70:
	;
	v388 = v133
	goto L19
L71:
	;
	goto L69
L72:
	;
	v178 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v178&int32(1) != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = l5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = l4
	v211 = F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m, v15+int32(348), v204, v15+int32(392), v15)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		v388 = v133
		goto L19
	} else {
		goto L83
	}
L74:
	;
	v182 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		v388 = v133
		goto L19
	} else {
		goto L75
	}
L75:
	;
	if v182 == int32(0) {
		goto L73
	} else {
		goto L76
	}
L76:
	;
	goto L77
L77:
	;
	v187 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v187
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		v388 = v133
		goto L19
	} else {
		goto L82
	}
L79:
	;
	v189 = int32(m.ExcTag)
	v190 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		v388 = v133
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
		m.ExcTag = uint32(v189)
		m.ExcVals[0] = uint64(v190)
		m.ExcPending = 1
	}
	v388 = v133
	goto L19
L82:
	;
	goto L73
L83:
	;
	v286 = v133
	v288 = v211
	goto L21
L84:
	;
	goto L22
L85:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	v236 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v15+int32(352), int32(30), v231, v15+int32(392), v15-int32(-64))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v236 <= int32(29) {
		v294 = v236
		v295 = v104
		goto L20
	} else {
		goto L89
	}
L87:
	;
	v388 = v104
	goto L19
L88:
	;
	goto L86
L89:
	;
	v242 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v242&int32(1) != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(56))), 0, 8))) = l5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(48))), 0, 8))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v269
	v283 = F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m, v15+int32(348), v268, v15+int32(392), v15+int32(32))
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		v388 = v104
		goto L19
	} else {
		goto L100
	}
L91:
	;
	v246 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		v388 = v104
		goto L19
	} else {
		goto L92
	}
L92:
	;
	if v246 == int32(0) {
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L94
L94:
	;
	v251 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v251
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		v388 = v104
		goto L19
	} else {
		goto L99
	}
L96:
	;
	v253 = int32(m.ExcTag)
	v254 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		v388 = v104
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
		m.ExcTag = uint32(v253)
		m.ExcVals[0] = uint64(v254)
		m.ExcPending = 1
	}
	v388 = v104
	goto L19
L99:
	;
	goto L90
L100:
	;
	v286 = v104
	v288 = v283
	goto L21
L101:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		v388 = v286
		goto L19
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 348, 4)))
	v294 = v288
	v295 = v293
	goto L20
L104:
	;
	goto L16
L105:
	;
	goto L113
L106:
	;
	v322 = v297
	goto L105
L107:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))))
	switch v304 - int32(43) {
	case 0, 2:
		goto L109
	default:
		goto L108
	}
L108:
	;
	if v294 < int32(2) {
		goto L106
	} else {
		goto L110
	}
L109:
	;
	v322 = v297 + int32(1)
	goto L105
L110:
	;
	if v304 != int32(48) {
		goto L106
	} else {
		goto L111
	}
L111:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 1, 1))))
	if v313|int32(32) != int32(120) {
		goto L106
	} else {
		goto L112
	}
L112:
	;
	v322 = v297 + int32(2)
	goto L105
L113:
	;
	if v15+int32(352) == v297 {
		goto L117
	} else {
		goto L118
	}
L114:
	;
	goto L18
L115:
	;
	v370 = int32(m.ExcTag)
	v371 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	if v368 != 0 {
		goto L137
	} else {
		goto L138
	}
L116:
	;
	v342 = F__ZNSt3__26localeC1ERKS0_(m, v15+int32(100), l2+int32(28))
	mBase = m.M
	goto L123
L117:
	;
	v336 = int32(0)
	v337 = v15 + int32(112)
	goto L116
L118:
	;
	goto L119
L119:
	;
	v331 = F___wrap_malloc(m, v294<<(uint(int32(3))%32))
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		v368 = v294
		goto L115
	} else {
		goto L120
	}
L120:
	;
	if v331 != 0 {
		v336 = v331
		v337 = v331
		goto L116
	} else {
		goto L121
	}
L121:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		v368 = int32(0)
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
	F__ZNSt3__29__num_putIwE23__widen_and_group_floatEPcS2_S2_PwRS3_S4_RKNS_6localeE(m, v297, v322, v298, v337, v15+int32(108), v15+int32(104), v15+int32(100))
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	goto L132
L126:
	;
	v351 = int32(m.ExcTag)
	v352 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	goto L128
L127:
	;
	goto L125
L128:
	;
	v357 = F__ZNSt3__26localeD1Ev(m, v15+int32(100))
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	{
		m.ExcTag = uint32(v351)
		m.ExcVals[0] = uint64(v352)
		m.ExcPending = 1
	}
	v368 = v336
	goto L115
L130:
	;
	v368 = v336
	goto L115
L131:
	;
	goto L129
L132:
	;
	v362 = F__ZNSt3__26localeD1Ev(m, v15+int32(100))
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 108, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4)))
	v366 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v337, v364, v365, l2, l3)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		v368 = v336
		goto L115
	} else {
		goto L136
	}
L134:
	;
	v368 = v336
	goto L115
L135:
	;
	goto L133
L136:
	;
	goto L114
L137:
	;
	if v368 == int32(0) {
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
		m.ExcTag = uint32(v370)
		m.ExcVals[0] = uint64(v371)
		m.ExcPending = 1
	}
	v388 = v295
	goto L19
L140:
	;
	goto L139
L141:
	;
	F_dlfree(m, v368)
	mBase = m.M
	goto L140
L142:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v377 == int32(0) {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v381 = F_malloc_usable_size(m, v368)
	mBase = m.M
	v384 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v381))
	goto L141
L144:
	;
	if v388 == int32(0) {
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
		m.ExcTag = uint32(v393)
		m.ExcVals[0] = uint64(v394)
		m.ExcPending = 1
	}
	goto L151
L147:
	;
	goto L146
L148:
	;
	F_dlfree(m, v388)
	mBase = m.M
	goto L147
L149:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v400 == int32(0) {
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v404 = F_malloc_usable_size(m, v388)
	mBase = m.M
	v407 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v404))
	goto L148
L151:
	;
	return int32(0)
L152:
	;
	if v336 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L153:
	;
	goto L154
L154:
	;
	if v295 != 0 {
		goto L159
	} else {
		goto L160
	}
L155:
	;
	goto L154
L156:
	;
	F_dlfree(m, v336)
	mBase = m.M
	goto L155
L157:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v415 == int32(0) {
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v419 = F_malloc_usable_size(m, v336)
	mBase = m.M
	v422 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v419))
	goto L156
L159:
	;
	if v295 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L160:
	;
	goto L161
L161:
	;
	m.G0 = v15 + int32(400)
	return v366
L162:
	;
	goto L161
L163:
	;
	F_dlfree(m, v295)
	mBase = m.M
	goto L162
L164:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v427 == int32(0) {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	v431 = F_malloc_usable_size(m, v295)
	mBase = m.M
	v434 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v431))
	goto L163
}
func F__ZNKSt3__28messagesIcE6do_getEliiRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int64
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	v7 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 11, 1))))
	if int32(0) <= v7 {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v10
		v12 = int32(8)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v12)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v12)), 0, 4))) = v16
		return
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, l0, v18, v19)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZNKSt3__28numpunctIcE11do_truenameEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v3 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1702195828)
	v7 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v7)
	return
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE11do_get_dateES4_S4_RNS_8ios_baseERjP2tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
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
		v23 = F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m, l0, l1, l2, l3, l4, l5, v19, v19+v21)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			return v23
		}
	}
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE16do_get_monthnameES4_S4_RNS_8ios_baseERjP2tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = int32(27462536)
	v23 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462536), int32(0), 4)))))
	if v23 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v10 + int32(20)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v10 + int32(28)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462536), v10+int32(24), int32(6967))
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
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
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
							v83 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(16), l2, v78, v78+int32(288), v51, l4, int32(0))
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
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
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
						v83 = F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m, v10+int32(16), l2, v78, v78+int32(288), v51, l4, int32(0))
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
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE18__get_day_year_numERiRS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(3))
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
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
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
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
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
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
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
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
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
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v22 = F__ZNSt3__26localeC1ERKS0_(m, v18, l3+int32(28))
	mBase = m.M
	goto L1
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = int32(27462536)
	goto L4
L2:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L3:
	;
	v71 = F__ZNSt3__26localeD1Ev(m, v18)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L16
	} else {
		goto L18
	}
L4:
	;
	v28 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462536), int32(0), 4)))))
	if v28 != int32(-1) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v62 = int32(m.ExcTag)
	v63 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v66 = F__ZNSt3__26localeD1Ev(m, v18)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L16
	} else {
		goto L17
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v18 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v18 + int32(12)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462536), v18+int32(8), int32(6967))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462540, 0, 4)))
	v46 = v44 - int32(1)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	if base.Ui32(v46) < base.Ui32((v47-v48)>>(uint(int32(2))%32)) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L9
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v46<<(uint(int32(2))%32))), 0, 4)))
	if v56 != 0 {
		goto L3
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L6
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	goto L2
L16:
	;
	return int32(0)
L17:
	;
	{
		m.ExcTag = uint32(v62)
		m.ExcVals[0] = uint64(v63)
		m.ExcPending = 1
	}
	goto L16
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	if l6 == l7 {
		v372 = l1
		v373 = l2
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if v372 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L20:
	;
	v77 = l1
	v78 = l2
	v82 = l6
	goto L21
L21:
	;
	if v77 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	v372 = v107
	v373 = v365
	goto L19
L23:
	;
	if v78 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L24:
	;
	v107 = int32(0)
	v108 = int32(1)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 4)))
	if v95 != v96 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v107 = v77
	v108 = int32(0)
	goto L23
L28:
	;
	goto L29
L29:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 36, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v77)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L16
	} else {
		goto L30
	}
L30:
	;
	v105 = base.B2i32(v102 == int32(-1))
	if v102 == int32(-1) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v106 = int32(0)
	goto L33
L32:
	;
	v106 = v77
	goto L33
L33:
	;
	v107 = v106
	v108 = v105
	goto L23
L34:
	;
	goto L22
L35:
	;
	v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 36, 4)))
	v136 = m.T0[v135].(func(*base.Module, int32, int32, int32) int32)(m, v56, v132, int32(0))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L16
	} else {
		goto L50
	}
L36:
	;
	v111 = int32(0)
	if v108 == v111 {
		v130 = v111
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
	if v114 != v115 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v365 = v111
	goto L34
L40:
	;
	if v108 == int32(0) {
		v365 = v78
		goto L34
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 36, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v78)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L16
	} else {
		goto L44
	}
L43:
	;
	v130 = v78
	goto L35
L44:
	;
	v125 = base.B2i32(v122 == int32(-1))
	if v122 == int32(-1) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v126 = int32(0)
	goto L47
L46:
	;
	v126 = v78
	goto L47
L47:
	;
	if v108^v125 == int32(0) {
		v365 = v126
		goto L34
	} else {
		goto L48
	}
L48:
	;
	v130 = v126
	goto L35
L49:
	;
	if v352 == l7 {
		v372 = v347
		v373 = v348
		goto L19
	} else {
		goto L128
	}
L50:
	;
	if v136 == int32(37) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v141 = v82 + int32(1)
	if v141 == l7 {
		v365 = v130
		goto L34
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v178 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	if v178 < int32(0) {
		goto L63
	} else {
		goto L64
	}
L54:
	;
	v143 = int32(0)
	v144 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 36, 4)))
	v148 = m.T0[v147].(func(*base.Module, int32, int32, int32) int32)(m, v56, v144, v143)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L16
	} else {
		goto L57
	}
L55:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 36, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, v107, v130, l3, l4, l5, v170, v168)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L16
	} else {
		goto L62
	}
L56:
	;
	v159 = v82 + int32(2)
	if v159 == l7 {
		v365 = v130
		goto L34
	} else {
		goto L60
	}
L57:
	;
	if v148 == int32(69) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	if v148&int32(255) == int32(48) {
		goto L56
	} else {
		goto L59
	}
L59:
	;
	v168 = v143
	v169 = int32(1)
	v170 = v148
	goto L55
L60:
	;
	v162 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 36, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32, int32, int32) int32)(m, v56, v162, int32(0))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L16
	} else {
		goto L61
	}
L61:
	;
	v168 = v148
	v169 = int32(2)
	v170 = v166
	goto L55
L62:
	;
	v347 = v176
	v348 = v130
	v352 = v82 + v169 + int32(1)
	goto L49
L63:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 16, 4)))
	if v310 == v311 {
		goto L115
	} else {
		goto L116
	}
L64:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+v178<<(uint(int32(2))%32))), 0, 1))))
	if v185&int32(1) == int32(0) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v198 = v82
	v200 = v82 + int32(1)
	goto L66
L66:
	;
	if l7 == v200 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	v225 = v107
	v226 = v130
	goto L76
L68:
	;
	goto L67
L69:
	;
	v221 = l7
	goto L68
L70:
	;
	goto L71
L71:
	;
	v208 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
	if v208 < int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v221 = v200
	goto L68
L73:
	;
	goto L74
L74:
	;
	v211 = int32(1)
	v212 = v198 + v211
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+v208<<(uint(int32(2))%32))), 0, 1))))
	if v218&v211 != 0 {
		v198 = v212
		v200 = v200 + v211
		goto L66
	} else {
		goto L75
	}
L75:
	;
	v221 = v212
	goto L68
L76:
	;
	if v225 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v226 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L79:
	;
	v255 = int32(0)
	v256 = int32(1)
	goto L78
L80:
	;
	goto L81
L81:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 12, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 16, 4)))
	if v243 != v244 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v255 = v225
	v256 = int32(0)
	goto L78
L83:
	;
	goto L84
L84:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 36, 4)))
	v250 = m.T0[v249].(func(*base.Module, int32) int32)(m, v225)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L16
	} else {
		goto L85
	}
L85:
	;
	v253 = base.B2i32(v250 == int32(-1))
	if v250 == int32(-1) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v254 = int32(0)
	goto L88
L87:
	;
	v254 = v225
	goto L88
L88:
	;
	v255 = v254
	v256 = v253
	goto L78
L89:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 12, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 16, 4)))
	if v276 == v277 {
		goto L104
	} else {
		goto L105
	}
L90:
	;
	v259 = int32(0)
	if v256 == v259 {
		v274 = v259
		goto L89
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 16, 4)))
	if v262 != v263 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v347 = v255
	v348 = v259
	v352 = v221
	goto L49
L94:
	;
	if v256 != 0 {
		v274 = v226
		goto L89
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 36, 4)))
	v268 = m.T0[v267].(func(*base.Module, int32) int32)(m, v226)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L16
	} else {
		goto L98
	}
L97:
	;
	v347 = v255
	v348 = v226
	v352 = v221
	goto L49
L98:
	;
	v271 = base.B2i32(v268 == int32(-1))
	if v268 == int32(-1) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v272 = int32(0)
	goto L101
L100:
	;
	v272 = v226
	goto L101
L101:
	;
	if v256 == v271 {
		v347 = v255
		v348 = v272
		v352 = v221
		goto L49
	} else {
		goto L102
	}
L102:
	;
	v274 = v272
	goto L89
L103:
	;
	if base.I32_extend8_s(v284) < int32(0) {
		v347 = v255
		v348 = v274
		v352 = v221
		goto L49
	} else {
		goto L108
	}
L104:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 36, 4)))
	v281 = m.T0[v280].(func(*base.Module, int32) int32)(m, v255)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L16
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))))
	v284 = v283
	goto L103
L107:
	;
	v284 = v281
	goto L103
L108:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+v284&int32(255)<<(uint(int32(2))%32))), 0, 1))))
	if v294&int32(1) == int32(0) {
		v347 = v255
		v348 = v274
		v352 = v221
		goto L49
	} else {
		goto L109
	}
L109:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 12, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 16, 4)))
	if v299 == v300 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 40, 4)))
	v304 = m.T0[v303].(func(*base.Module, int32) int32)(m, v255)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L16
	} else {
		goto L113
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 12, 4))) = v299 + int32(1)
	v225 = v255
	v226 = v274
	goto L76
L113:
	;
	v225 = v255
	v226 = v274
	goto L76
L114:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 12, 4)))
	v322 = m.T0[v321].(func(*base.Module, int32, int32) int32)(m, v56, base.I32_extend8_s(v318))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L16
	} else {
		goto L119
	}
L115:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 36, 4)))
	v315 = m.T0[v314].(func(*base.Module, int32) int32)(m, v107)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L16
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 1))))
	v318 = v317
	goto L114
L118:
	;
	v318 = v315
	goto L114
L119:
	;
	v324 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 12, 4)))
	v327 = m.T0[v326].(func(*base.Module, int32, int32) int32)(m, v56, v324)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L16
	} else {
		goto L120
	}
L120:
	;
	if v322 == v327 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 16, 4)))
	if v330 == v331 {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	goto L123
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	v347 = v107
	v348 = v130
	v352 = v82
	goto L49
L124:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 40, 4)))
	v335 = m.T0[v334].(func(*base.Module, int32) int32)(m, v107)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L16
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v339 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4))) = v330 + v339
	v347 = v107
	v348 = v130
	v352 = v82 + v339
	goto L49
L127:
	;
	v347 = v107
	v348 = v130
	v352 = v82 + int32(1)
	goto L49
L128:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v362 == int32(0) {
		v77 = v347
		v78 = v348
		v82 = v352
		goto L21
	} else {
		goto L129
	}
L129:
	;
	v372 = v347
	v373 = v348
	goto L19
L130:
	;
	if v373 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L131:
	;
	v401 = int32(1)
	v402 = int32(0)
	goto L130
L132:
	;
	goto L133
L133:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 12, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 16, 4)))
	if v389 != v390 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v401 = int32(0)
	v402 = v372
	goto L130
L135:
	;
	goto L136
L136:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 36, 4)))
	v396 = m.T0[v395].(func(*base.Module, int32) int32)(m, v372)
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L16
	} else {
		goto L137
	}
L137:
	;
	v399 = base.B2i32(v396 == int32(-1))
	if v396 == int32(-1) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v400 = int32(0)
	goto L140
L139:
	;
	v400 = v372
	goto L140
L140:
	;
	v401 = v399
	v402 = v400
	goto L130
L141:
	;
	m.G0 = v18 + int32(16)
	return v402
L142:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v417 | int32(2)
	goto L141
L143:
	;
	if v401 != 0 {
		goto L142
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 12, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 16, 4)))
	if v405 != v406 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	goto L141
L147:
	;
	if v401 == int32(0) {
		goto L142
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 36, 4)))
	v412 = m.T0[v411].(func(*base.Module, int32) int32)(m, v373)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L16
	} else {
		goto L151
	}
L150:
	;
	goto L141
L151:
	;
	if v401^base.B2i32(v412 == int32(-1)) != 0 {
		goto L141
	} else {
		goto L152
	}
L152:
	;
	goto L142
}
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE10__get_hourERiRS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(2))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		if int32(23) < v8 {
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
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE13__get_12_hourERiRS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(2))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		if base.Ui32(int32(11)) < base.Ui32(v8-int32(1)) {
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
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__get_white_spaceERS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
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
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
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
	var v130 int32
	_ = v130
	v10 = l2
	goto L1
L1:
	;
	v15 = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v17 == v15 {
		v38 = v15
		v39 = int32(1)
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v94 = int32(1)
	if v91 == int32(0) {
		v113 = v94
		goto L40
	} else {
		goto L41
	}
L3:
	;
	if v10 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	if v20 == v21 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v28 != int32(-1) {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v28 = v27
	goto L5
L9:
	;
	return
L10:
	;
	v28 = v25
	goto L5
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v38 = v31
	v39 = base.B2i32(v31 == int32(0))
	goto L3
L12:
	;
	goto L13
L13:
	;
	v34 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v34
	v38 = v34
	v39 = int32(1)
	goto L3
L14:
	;
	goto L2
L15:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
	if v65 == v66 {
		goto L30
	} else {
		goto L31
	}
L16:
	;
	v42 = int32(0)
	if v39 == v42 {
		v61 = v38
		v62 = v42
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	if v45 == v46 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v91 = v38
	v92 = v42
	goto L14
L20:
	;
	v58 = base.B2i32(v55 == int32(-1))
	if v55 == int32(-1) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 36, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v10)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L9
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v54 = v38
	v55 = v53
	goto L20
L24:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v54 = v52
	v55 = v50
	goto L20
L25:
	;
	v59 = int32(0)
	goto L27
L26:
	;
	v59 = v10
	goto L27
L27:
	;
	if v58 == v39 {
		v91 = v54
		v92 = v59
		goto L14
	} else {
		goto L28
	}
L28:
	;
	v61 = v54
	v62 = v59
	goto L15
L29:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32, int32, int32) int32)(m, l4, int32(1), v73)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L9
	} else {
		goto L34
	}
L30:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 36, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32) int32)(m, v61)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L9
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v73 = v72
	goto L29
L33:
	;
	v73 = v70
	goto L29
L34:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v76 == int32(0) {
		v91 = v78
		v92 = v62
		goto L14
	} else {
		goto L35
	}
L35:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
	if v81 == v82 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 40, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32) int32)(m, v78)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L9
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 4))) = v81 + int32(4)
	v10 = v62
	goto L1
L39:
	;
	v10 = v62
	goto L1
L40:
	;
	if v92 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L41:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 4)))
	if v97 == v98 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v105 != int32(-1) {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 36, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v91)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L9
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v105 = v104
	goto L42
L46:
	;
	v105 = v102
	goto L42
L47:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v113 = base.B2i32(v108 == int32(0))
	goto L40
L48:
	;
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v113 = v94
	goto L40
L50:
	;
	return
L51:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v130 | int32(2)
	goto L50
L52:
	;
	if v113 != 0 {
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 16, 4)))
	if v117 == v118 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L50
L56:
	;
	if v113^base.B2i32(v125 == int32(-1)) != 0 {
		goto L50
	} else {
		goto L61
	}
L57:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 36, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v92)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L9
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v125 = v124
	goto L56
L60:
	;
	v125 = v122
	goto L56
L61:
	;
	goto L51
}
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE9__get_dayERiRS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(2))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		if base.Ui32(int32(30)) < base.Ui32(v8-int32(1)) {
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
func F__ZNKSt3__29__num_getIwE10__do_widenERNS_8ios_baseEPw(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_(m, l0, l1, l2)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZNKSt3__29money_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_getES4_S4_bRNS_8ios_baseERjRe(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int64
	_ = v87
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int64
	_ = v207
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v220 int64
	_ = v220
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v235 int64
	_ = v235
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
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
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v286 int32
	_ = v286
	var v287 int64
	_ = v287
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int64
	_ = v298
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	v8 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(624)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 620, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 204, 4))) = int32(6968)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 200, 4))) = v12 + int32(208)
	goto L6
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 620, 4)))
	v329 = F__ZNSt3__26localeD1Ev(m, v12+int32(192))
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L100
	} else {
		goto L103
	}
L3:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v321 | int32(2)
	goto L2
L4:
	;
	if base.B2i32(v316 == int32(-1))^v266 != 0 {
		goto L2
	} else {
		goto L102
	}
L5:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v316 = v315
	goto L4
L6:
	;
	v26 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(192), l4+int32(28))
	mBase = m.M
	goto L9
L8:
	;
	v297 = int32(m.ExcTag)
	v298 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 200, 4))) = int32(0)
	if v296 != 0 {
		goto L93
	} else {
		goto L94
	}
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 176, 4))) = int32(27462528)
	goto L10
L10:
	;
	v32 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462528), int32(0), 4)))))
	if v32 != int32(-1) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v286 = int32(m.ExcTag)
	v287 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	goto L89
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v12 + int32(176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = v12 + int32(16)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462528), v12+int32(128), int32(6967))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		v278 = v27
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
	v50 = v48 - int32(1)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if base.Ui32(v50) < base.Ui32((v51-v52)>>(uint(int32(2))%32)) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L15
L17:
	;
	v64 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 191, 1))) = uint8(v64)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v79 = F__ZNSt3__29money_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIwEERNS_10unique_ptrIwPFvPvEEERPwSM_(m, v12+int32(620), l2, l3, v12+int32(192), v70, l5, v12+int32(191), v60, v12+int32(200), v12+int32(196), v12+int32(608))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		v278 = v60
		goto L12
	} else {
		goto L24
	}
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v50<<(uint(int32(2))%32))), 0, 4)))
	if v60 != 0 {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	v61 = v52
	goto L20
L20:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		v278 = v61
		goto L12
	} else {
		goto L22
	}
L21:
	;
	v61 = v60
	goto L20
L22:
	;
	goto L1
L23:
	;
	v246 = int32(1)
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 620, 4)))
	if v247 == int32(0) {
		v266 = v246
		goto L73
	} else {
		goto L74
	}
L24:
	;
	if v79 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8807825, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 183, 4))) = v84
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8807818, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 176, 8))) = v87
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 48, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32, int32, int32, int32) int32)(m, v60, v12+int32(176), v12+int32(186), v12+int32(128))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		v278 = v60
		goto L12
	} else {
		goto L26
	}
L26:
	;
	goto L28
L27:
	;
	if v116 == int32(0) {
		goto L23
	} else {
		goto L68
	}
L28:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 200, 4)))
	v103 = v101 - v102
	if v103 < int32(393) {
		v115 = v12 + int32(16)
		v116 = v8
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v206 = int32(m.ExcTag)
	v207 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	if v204 != 0 {
		goto L61
	} else {
		goto L62
	}
L31:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 191, 1))))
	if v117 == int32(1) {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	v106 = int32(2)
	v110 = F___wrap_malloc(m, int32(base.Ui32(v103)>>(uint(v106)%32))+v106)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		v198 = v102
		v204 = v8
		goto L30
	} else {
		goto L33
	}
L33:
	;
	if v110 != 0 {
		v115 = v110
		v116 = v110
		goto L31
	} else {
		goto L34
	}
L34:
	;
	F__ZSt17__throw_bad_allocv(m)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		v198 = v102
		v204 = int32(0)
		goto L30
	} else {
		goto L35
	}
L35:
	;
	goto L1
L36:
	;
	v120 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v120)
	v124 = v115 + int32(1)
	goto L38
L37:
	;
	v124 = v115
	goto L38
L38:
	;
	if base.Ui32(v102) < base.Ui32(v101) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v129 = v102
	v132 = v124
	goto L42
L40:
	;
	v176 = v102
	v179 = v124
	goto L41
L41:
	;
	v184 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l6
	v190 = F_sscanf(m, v12+int32(16), int32(8610049), v12)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		v198 = v176
		v204 = v116
		goto L30
	} else {
		goto L58
	}
L42:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	goto L45
L43:
	;
	v176 = v172
	v179 = v170
	goto L41
L44:
	;
	if v159 != 0 {
		goto L54
	} else {
		goto L55
	}
L45:
	;
	v143 = v12 + int32(128)
	v145 = int32(10)
	goto L48
L47:
	;
	v159 = int32(0)
	goto L44
L48:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	if v141 == v146 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L47
L50:
	;
	v159 = v143
	goto L44
L51:
	;
	goto L52
L52:
	;
	v151 = v145 - int32(1)
	if v151 != 0 {
		v143 = v143 + int32(4)
		v145 = v151
		goto L48
	} else {
		goto L53
	}
L53:
	;
	goto L49
L54:
	;
	v160 = v159
	goto L56
L55:
	;
	v160 = v12 + int32(168)
	goto L56
L56:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(176)+(v160-(v12+int32(128)))>>(uint(int32(2))%32))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))) = uint8(v167)
	v170 = v132 + int32(1)
	v172 = v129 + int32(4)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 4)))
	if base.Ui32(v172) < base.Ui32(v173) {
		v129 = v172
		v132 = v170
		goto L42
	} else {
		goto L57
	}
L57:
	;
	goto L43
L58:
	;
	if v190 == int32(1) {
		goto L27
	} else {
		goto L59
	}
L59:
	;
	F__ZNSt3__221__throw_runtime_errorEPKc(m, int32(8520855))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		v198 = v176
		v204 = v116
		goto L30
	} else {
		goto L60
	}
L60:
	;
	goto L1
L61:
	;
	if v204 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	goto L63
L63:
	;
	{
		m.ExcTag = uint32(v206)
		m.ExcVals[0] = uint64(v207)
		m.ExcPending = 1
	}
	v278 = v198
	goto L12
L64:
	;
	goto L63
L65:
	;
	F_dlfree(m, v204)
	mBase = m.M
	goto L64
L66:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v213 == int32(0) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v217 = F_malloc_usable_size(m, v204)
	mBase = m.M
	v220 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v217))
	goto L65
L68:
	;
	if v116 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L23
L70:
	;
	F_dlfree(m, v116)
	mBase = m.M
	goto L69
L71:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v228 == int32(0) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v232 = F_malloc_usable_size(m, v116)
	mBase = m.M
	v235 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v232))
	goto L70
L73:
	;
	if l2 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L74:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 12, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 16, 4)))
	if v250 == v251 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v258 != int32(-1) {
		goto L80
	} else {
		goto L81
	}
L76:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 36, 4)))
	v255 = m.T0[v254].(func(*base.Module, int32) int32)(m, v247)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		v278 = v246
		goto L12
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v258 = v257
	goto L75
L79:
	;
	v258 = v255
	goto L75
L80:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 620, 4)))
	v266 = base.B2i32(v261 == int32(0))
	goto L73
L81:
	;
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 620, 4))) = int32(0)
	v266 = v246
	goto L73
L83:
	;
	if v266 != 0 {
		goto L3
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v270 != v271 {
		goto L5
	} else {
		goto L87
	}
L86:
	;
	goto L2
L87:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 36, 4)))
	v275 = m.T0[v274].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		v278 = v266
		goto L12
	} else {
		goto L88
	}
L88:
	;
	v316 = v275
	goto L4
L89:
	;
	v292 = F__ZNSt3__26localeD1Ev(m, v12+int32(192))
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 200, 4)))
	{
		m.ExcTag = uint32(v286)
		m.ExcVals[0] = uint64(v287)
		m.ExcPending = 1
	}
	v296 = v294
	goto L8
L91:
	;
	v296 = v278
	goto L8
L92:
	;
	goto L90
L93:
	;
	goto L96
L94:
	;
	goto L95
L95:
	;
	{
		m.ExcTag = uint32(v297)
		m.ExcVals[0] = uint64(v298)
		m.ExcPending = 1
	}
	goto L100
L96:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 204, 4)))
	m.T0[v303].(func(*base.Module, int32))(m, v296)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	goto L95
L98:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	goto L97
L100:
	;
	return int32(0)
L101:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L102:
	;
	goto L3
L103:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 200, 4))) = int32(0)
	if v331 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	goto L107
L105:
	;
	goto L106
L106:
	;
	m.G0 = v12 + int32(624)
	return v326
L107:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 204, 4)))
	m.T0[v334].(func(*base.Module, int32))(m, v331)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L106
L109:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L100
	} else {
		goto L111
	}
L110:
	;
	goto L108
L111:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}

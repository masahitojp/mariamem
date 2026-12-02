package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNKSt3__210moneypunctIcLb0EE16do_decimal_pointEv(m *base.Module, l0 int32) int32 {
	return int32(127)
}
func F__ZNKSt3__210moneypunctIwLb0EE16do_decimal_pointEv(m *base.Module, l0 int32) int32 {
	return int32(2147483647)
}
func F__ZNKSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE16find_last_not_ofEPKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v180 int32
	_ = v180
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v12 = base.B2i32(v10 < int32(0))
	if v10 < int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = v9
	goto L3
L2:
	;
	v13 = v10
	goto L3
L3:
	;
	if base.Ui32(l2) < base.Ui32(v13) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v15 = l2 + int32(1)
	goto L6
L5:
	;
	v15 = v13
	goto L6
L6:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v10 < int32(0) {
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
	v22 = v15 - int32(1)
	goto L10
L10:
	;
	if v22 == int32(-1) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	return v22
L12:
	;
	return int32(-1)
L13:
	;
	goto L14
L14:
	;
	if l3 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v33 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v19)), 0, 1))))
	v34 = int32(0)
	if l1&int32(3) == v34 {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	goto L17
L17:
	;
	goto L11
L18:
	;
	if v180 != 0 {
		v22 = v22 - int32(1)
		goto L10
	} else {
		goto L52
	}
L19:
	;
	v180 = int32(0)
	goto L18
L20:
	;
	v158 = v150
	v159 = v151
	goto L46
L21:
	;
	if v105 == int32(0) {
		goto L19
	} else {
		goto L37
	}
L22:
	;
	v103 = l1
	v104 = l3
	v105 = base.B2i32(l3 != v34)
	goto L21
L23:
	;
	if l3 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v45 == v33&int32(255) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v150 = l1
	v151 = l3
	goto L20
L26:
	;
	goto L27
L27:
	;
	v49 = int32(1)
	v50 = l3 - v49
	v51 = int32(0)
	v52 = base.B2i32(v50 != v51)
	v54 = l1 + v49
	if v54&int32(3) == v51 {
		v103 = v54
		v104 = v50
		v105 = v52
		goto L21
	} else {
		goto L28
	}
L28:
	;
	if v50 == int32(0) {
		v103 = v54
		v104 = v50
		v105 = v52
		goto L21
	} else {
		goto L29
	}
L29:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if v61 == v33&int32(255) {
		v150 = v54
		v151 = v50
		goto L20
	} else {
		goto L30
	}
L30:
	;
	v65 = int32(2)
	v66 = l3 - v65
	v67 = int32(0)
	v68 = base.B2i32(v66 != v67)
	v70 = l1 + v65
	if v70&int32(3) == v67 {
		v103 = v70
		v104 = v66
		v105 = v68
		goto L21
	} else {
		goto L31
	}
L31:
	;
	if v66 == int32(0) {
		v103 = v70
		v104 = v66
		v105 = v68
		goto L21
	} else {
		goto L32
	}
L32:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	if v77 == v33&int32(255) {
		v150 = v70
		v151 = v66
		goto L20
	} else {
		goto L33
	}
L33:
	;
	v81 = int32(3)
	v82 = l3 - v81
	v83 = int32(0)
	v84 = base.B2i32(v82 != v83)
	v86 = l1 + v81
	if v86&v81 == v83 {
		v103 = v86
		v104 = v82
		v105 = v84
		goto L21
	} else {
		goto L34
	}
L34:
	;
	if v82 == int32(0) {
		v103 = v86
		v104 = v82
		v105 = v84
		goto L21
	} else {
		goto L35
	}
L35:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v93 == v33&int32(255) {
		v150 = v86
		v151 = v82
		goto L20
	} else {
		goto L36
	}
L36:
	;
	v97 = int32(4)
	v100 = l3 - v97
	v103 = l1 + v97
	v104 = v100
	v105 = base.B2i32(v100 != int32(0))
	goto L21
L37:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
	if v108 == v33&int32(255) {
		v142 = v103
		v143 = v104
		goto L38
	} else {
		goto L39
	}
L38:
	;
	if v143 == int32(0) {
		goto L19
	} else {
		goto L45
	}
L39:
	;
	if base.Ui32(v104) < base.Ui32(int32(4)) {
		v142 = v103
		v143 = v104
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v121 = v103
	v122 = v104
	goto L41
L41:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v126 = v125 ^ v33&int32(255)*int32(16843009)
	v129 = int32(-2139062144)
	if (int32(16843008)-v126|v126)&v129 != v129 {
		v150 = v121
		v151 = v122
		goto L20
	} else {
		goto L43
	}
L42:
	;
	v142 = v134
	v143 = v136
	goto L38
L43:
	;
	v133 = int32(4)
	v134 = v121 + v133
	v136 = v122 - v133
	if base.Ui32(int32(3)) < base.Ui32(v136) {
		v121 = v134
		v122 = v136
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v150 = v142
	v151 = v143
	goto L20
L46:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	if v33&int32(255) == v161 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L19
L48:
	;
	v180 = v158
	goto L18
L49:
	;
	goto L50
L50:
	;
	v163 = int32(1)
	v166 = v159 - v163
	if v166 != 0 {
		v158 = v158 + v163
		v159 = v166
		goto L46
	} else {
		goto L51
	}
L51:
	;
	goto L47
L52:
	;
	goto L17
}
func F__ZNKSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE2atEm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v7 = base.B2i32(v5 < int32(0))
	if v5 < int32(0) {
		v8 = v4
	} else {
		v8 = v5
	}
	if base.Ui32(v8) <= base.Ui32(l1) {
		F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v5 < int32(0) {
			v15 = v14
		} else {
			v15 = l0
		}
		return v15 + l1
	}
}
func F__ZNKSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7compareEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	v6 = m.G0
	v7 = F_strlen(m, l1)
	mBase = m.M
	if v7 == int32(-1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	goto L5
L3:
	;
	goto L4
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v23 = base.B2i32(v21 < int32(0))
	if v21 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L1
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
	v24 = v20
	goto L13
L12:
	;
	v24 = l0
	goto L13
L13:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v21 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v26 = v25
	goto L16
L15:
	;
	v26 = v21
	goto L16
L16:
	;
	if base.Ui32(v7) < base.Ui32(v26) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v28 = v7
	goto L19
L18:
	;
	v28 = v26
	goto L19
L19:
	;
	v29 = int32(0)
	if v28 == v29 {
		v53 = v29
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v53 != 0 {
		goto L29
	} else {
		goto L30
	}
L21:
	;
	goto L20
L22:
	;
	v34 = v24
	v35 = l1
	v36 = v28
	goto L23
L23:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v40 == v41 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v53 = v40 - v41
	goto L21
L25:
	;
	v43 = int32(1)
	v48 = v36 - v43
	if v48 != 0 {
		v34 = v34 + v43
		v35 = v35 + v43
		v36 = v48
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
	v53 = v29
	goto L21
L29:
	;
	v59 = v53
	goto L31
L30:
	;
	v59 = base.B2i32(base.Ui32(v7) < base.Ui32(v26)) - base.B2i32(base.Ui32(v26) < base.Ui32(v7))
	goto L31
L31:
	;
	return v59
}
func F__ZNKSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17find_first_not_ofEPKwmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v71 int32
	_ = v71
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
	return v71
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
		v71 = v8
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
	v18 = l2 << (uint(int32(2)) % 32)
	v19 = v16 + v18
	if l3 == int32(0) {
		v56 = v19
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v71 = (v56 - v16) >> (uint(int32(2)) % 32)
	goto L1
L10:
	;
	v25 = v19
	v27 = v13<<(uint(int32(2))%32) - v18
	goto L11
L11:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if l3 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v71 = v8
	goto L1
L13:
	;
	if v49 == int32(0) {
		v56 = v25
		goto L9
	} else {
		goto L23
	}
L14:
	;
	v33 = l1
	v35 = l3
	goto L17
L15:
	;
	goto L16
L16:
	;
	v49 = int32(0)
	goto L13
L17:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v32 == v36 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	v49 = v33
	goto L13
L20:
	;
	goto L21
L21:
	;
	v41 = v35 - int32(1)
	if v41 != 0 {
		v33 = v33 + int32(4)
		v35 = v41
		goto L17
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	v52 = int32(4)
	v55 = v27 - v52
	if v55 != 0 {
		v25 = v25 + v52
		v27 = v55
		goto L11
	} else {
		goto L24
	}
L24:
	;
	goto L12
}
func F__ZNKSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE4findEwm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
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
	v44 = int32(-1)
	goto L6
L6:
	;
	return v44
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
	v19 = v12 - l2
	if v19 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v36 != 0 {
		goto L20
	} else {
		goto L21
	}
L11:
	;
	v20 = v15 + l2<<(uint(int32(2))%32)
	v22 = v19
	goto L14
L12:
	;
	goto L13
L13:
	;
	v36 = int32(0)
	goto L10
L14:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if l1 == v23 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	v36 = v20
	goto L10
L17:
	;
	goto L18
L18:
	;
	v28 = v22 - int32(1)
	if v28 != 0 {
		v20 = v20 + int32(4)
		v22 = v28
		goto L14
	} else {
		goto L19
	}
L19:
	;
	goto L15
L20:
	;
	v41 = (v36 - v15) >> (uint(int32(2)) % 32)
	goto L22
L21:
	;
	v41 = int32(-1)
	goto L22
L22:
	;
	v44 = v41
	goto L6
}
func F__ZNKSt3__212ctype_bynameIwE10do_toupperEw(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v6 = F_casemap(m, l1, int32(1))
	mBase = m.M
	return v6
}
func F__ZNKSt3__212ctype_bynameIwE9do_narrowEPKwS3_cPc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l1 != l2 {
		v15 = l1
		v18 = l4
		for {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
			if v23 != 0 {
				if v23 == int32(-1) {
					v31 = int32(18769992)
				} else {
					v31 = v23
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v31
			} else {
			}
			v33 = int32(-1)
			if v26 != 0 {
				v35 = v26
			} else {
				v35 = v33
			}
			if v35 == int32(18769992) {
				v38 = v33
			} else {
				v38 = v35
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v38
			if base.Ui32(int32(128)) <= base.Ui32(v22) {
				v42 = int32(-1)
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
				if v47 != 0 {
					v48 = v42
				} else {
					v48 = v22 & int32(255)
				}
				if v22&int32(-128) != int32(57216) {
					v53 = v42
				} else {
					v53 = v48
				}
				v54 = v53
			} else {
				v54 = v22
			}
			if v38 != 0 {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
				if v38 != 0 {
					if v38 == int32(-1) {
						v65 = int32(18769992)
					} else {
						v65 = v38
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v65
				} else {
				}
			} else {
			}
			if v54 == int32(-1) {
				v78 = l3
			} else {
				v78 = v54
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v78)
			v83 = v15 + int32(4)
			if v83 != l2 {
				v15 = v83
				v18 = v18 + int32(1)
				continue
			} else {
				break
			}
			break
		}
		v86 = v83
	} else {
		v86 = l1
	}
	m.G0 = v11 + int32(16)
	return v86
}
func F__ZNKSt3__214collate_bynameIwE10do_compareEPKwS3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v157 int64
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v177 int64
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v194 int64
	_ = v194
	var v199 int32
	_ = v199
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = l2 - l1
	v17 = v15 >> (uint(int32(2)) % 32)
	if base.Ui32(v17) < base.Ui32(int32(1073741816)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v162 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 19, 1))))
	if v162 < int32(0) {
		goto L50
	} else {
		goto L51
	}
L2:
	;
	if base.Ui32(v17) <= base.Ui32(int32(1)) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L9
	} else {
		goto L49
	}
L5:
	;
	if l1 == l2 {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 31, 1))) = uint8(v17)
	v40 = v13 + int32(20)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v26 = v17 | int32(1)
	v31 = F__Znwm(m, v26<<(uint(int32(2))%32)+int32(4))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v26 - int32(2147483647)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v17
	v40 = v31
	goto L5
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v40)), 0, 4))) = int32(0)
	goto L14
L12:
	;
	if v15 == int32(0) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	base.MemoryCopy(m, v40, l1, v15)
	goto L11
L14:
	;
	v49 = l4 - l3
	v51 = v49 >> (uint(int32(2)) % 32)
	if base.Ui32(int32(1073741816)) <= base.Ui32(v51) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v138 = int32(m.ExcTag)
	v139 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 31, 1))))
	if v142 < int32(0) {
		goto L42
	} else {
		goto L43
	}
L17:
	;
	F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if base.Ui32(v51) <= base.Ui32(int32(1)) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	if l3 == l4 {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 19, 1))) = uint8(v51)
	v74 = v13 + int32(8)
	goto L21
L23:
	;
	goto L24
L24:
	;
	v61 = int32(1)
	v64 = v51 | v61 + v61
	v67 = F__Znwm(m, v64<<(uint(int32(2))%32))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v64 | int32(-2147483648)
	v74 = v67
	goto L21
L26:
	;
	v81 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v74)), 0, 4))) = v81
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 19, 1))))
	if v87 < v81 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	if v49 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	base.MemoryCopy(m, v74, l3, v49)
	goto L26
L29:
	;
	v90 = v84
	goto L31
L30:
	;
	v90 = v13 + int32(8)
	goto L31
L31:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	v95 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 31, 1))))
	if v95 < int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v136 = v129 - v128
	goto L1
L33:
	;
	v98 = v92
	goto L35
L34:
	;
	v98 = v13 + int32(20)
	goto L35
L35:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v99 == int32(0) {
		v128 = v91
		v129 = v99
		goto L32
	} else {
		goto L36
	}
L36:
	;
	if v91 != v99 {
		v128 = v91
		v129 = v99
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v103 = int32(4)
	v107 = v90 + v103
	v108 = v98 + v103
	goto L38
L38:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	if v118 == int32(0) {
		v128 = v117
		v129 = v118
		goto L32
	} else {
		goto L40
	}
L39:
	;
	v128 = v117
	v129 = v118
	goto L32
L40:
	;
	v121 = int32(4)
	if v117 == v118 {
		v107 = v107 + v121
		v108 = v108 + v121
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	if v146 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	goto L44
L44:
	;
	{
		m.ExcTag = uint32(v138)
		m.ExcVals[0] = uint64(v139)
		m.ExcPending = 1
	}
	goto L9
L45:
	;
	goto L44
L46:
	;
	F_dlfree(m, v146)
	mBase = m.M
	goto L45
L47:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v150 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v154 = F_malloc_usable_size(m, v146)
	mBase = m.M
	v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
	goto L46
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L50:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	if v166 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	goto L52
L52:
	;
	v179 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 31, 1))))
	if v179 < int32(0) {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	goto L52
L54:
	;
	F_dlfree(m, v166)
	mBase = m.M
	goto L53
L55:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v170 == int32(0) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v174 = F_malloc_usable_size(m, v166)
	mBase = m.M
	v177 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v174))
	goto L54
L57:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	if v183 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	goto L59
L59:
	;
	m.G0 = v13 + int32(32)
	v199 = int32(0)
	return base.B2i32(v199 < v136) - base.B2i32(v136 < v199)
L60:
	;
	goto L59
L61:
	;
	F_dlfree(m, v183)
	mBase = m.M
	goto L60
L62:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v187 == int32(0) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v191 = F_malloc_usable_size(m, v183)
	mBase = m.M
	v194 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v191))
	goto L61
}
func F__ZNKSt3__214error_category10equivalentEiRKNS_15error_conditionE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	m.T0[v13].(func(*base.Module, int32, int32, int32))(m, v8+int32(8), l0, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
		m.G0 = v8 + int32(16)
		return base.B2i32(v18 == v19) & base.B2i32(v20 == v21)
	}
}
func F__ZNKSt3__215__codecvt_utf16IDsLb1EE9do_lengthER11__mbstate_tPKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	if l3-l2 < int32(2) {
		v26 = l2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l4 == int32(0) {
		v63 = v26
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v11&int32(4) == int32(0) {
		v26 = l2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v16 != int32(255) {
		v26 = l2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v21 == int32(254) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v24 = int32(2)
	goto L7
L6:
	;
	v24 = int32(0)
	goto L7
L7:
	;
	v26 = l2 + v24
	goto L1
L8:
	;
	return v63 - l2
L9:
	;
	v30 = l3 - int32(1)
	if base.Ui32(v30) <= base.Ui32(v26) {
		v63 = v26
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v35 = v26
	v37 = int32(1)
	goto L11
L11:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 1, 1))))
	if v41&int32(248) == int32(216) {
		v63 = v35
		goto L8
	} else {
		goto L13
	}
L12:
	;
	v63 = v54
	goto L8
L13:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v51 = v48 | v41<<(uint(int32(8))%32)
	if base.Ui32(v51) <= base.Ui32(v32) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v53 = int32(2)
	goto L16
L15:
	;
	v53 = int32(0)
	goto L16
L16:
	;
	v54 = v35 + v53
	if base.Ui32(v32) < base.Ui32(v51) {
		v63 = v54
		goto L8
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v30) <= base.Ui32(v54) {
		v63 = v54
		goto L8
	} else {
		goto L18
	}
L18:
	;
	if base.B2i32(base.Ui32(l4) <= base.Ui32(v37)) == int32(0) {
		v35 = v54
		v37 = v37 + int32(1)
		goto L11
	} else {
		goto L19
	}
L19:
	;
	goto L12
}
func F__ZNKSt3__215__codecvt_utf16IwLb1EE9do_lengthER11__mbstate_tPKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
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
func F__ZNKSt3__215time_get_bynameIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3__cEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(496)
}
func F__ZNKSt3__223__future_error_category7messageEi(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v40 int64
	_ = v40
	var v45 int64
	_ = v45
	var v50 int64
	_ = v50
	var v55 int64
	_ = v55
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v87 int64
	_ = v87
	var v92 int64
	_ = v92
	var v97 int64
	_ = v97
	switch l2 {
	case 0, 4:
		v5 = F__Znwm(m, int32(96))
		mBase = m.M
		v6 = m.ExcPending
		if v6 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v5
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(-9223371624537915304)
			base.MemoryCopy(m, v5, int32(8827391), int32(88))
			v13 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 1))) = uint8(v13)
			return
		}
	case 1:
		v16 = F__Znwm(m, int32(80))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v16
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(-9223371693257392056)
			base.MemoryCopy(m, v16, int32(8842493), int32(72))
			v24 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 1))) = uint8(v24)
			return
		}
	case 2:
		v27 = F__Znwm(m, int32(48))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v27
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(-9223371830696345554)
			v32 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 46, 1))) = uint8(v32)
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8830952, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v35
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8830960, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(8))), 0, 8))) = v40
			v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8830968, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(16))), 0, 8))) = v45
			v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8830976, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(24))), 0, 8))) = v50
			v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8830984, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(32))), 0, 8))) = v55
			v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8830990, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(38))), 0, 8))) = v60
			return
		}
	case 3:
		v63 = F__Znwm(m, int32(72))
		mBase = m.M
		v64 = m.ExcPending
		if v64 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v63
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(-9223371727617130431)
			base.MemoryCopy(m, v63, int32(8845747), int32(65))
			v71 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 65, 1))) = uint8(v71)
			return
		}
	default:
		v74 = F__Znwm(m, int32(32))
		mBase = m.M
		v75 = m.ExcPending
		if v75 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v74
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(-9223371899415822306)
			v79 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 30, 1))) = uint8(v79)
			v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8935844, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = v82
			v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8935852, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(8))), 0, 8))) = v87
			v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8935860, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(16))), 0, 8))) = v92
			v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8935866, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(22))), 0, 8))) = v97
			return
		}
	}
}
func F__ZNKSt3__25ctypeIcE10do_tolowerEPcPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v15 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	if int32(0) <= v15 {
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
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))) = uint8(v60)
	v63 = v10 + int32(1)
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
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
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
func F__ZNKSt3__25ctypeIcE8do_widenEPKcS3_Pc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	if l1 == l2 {
		return l1
	} else {
		v10 = (l2 - l1) & int32(7)
		if v10 == int32(0) {
			v26 = l1
			v29 = l3
		} else {
			v13 = l1
			v16 = l3
			v17 = v10
			for {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v18)
				v20 = int32(1)
				v21 = v16 + v20
				v23 = v13 + v20
				v25 = v17 - v20
				if v25 != 0 {
					v13 = v23
					v16 = v21
					v17 = v25
					continue
				} else {
					break
				}
				break
			}
			v26 = v23
			v29 = v21
		}
		if base.Ui32(l1-l2) <= base.Ui32(int32(-8)) {
			v34 = v26
			v37 = v29
			for {
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v39)
				v41 = int32(1)
				v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v41)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v41)), 0, 1))) = uint8(v45)
				v47 = int32(2)
				v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v47)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v47)), 0, 1))) = uint8(v51)
				v53 = int32(3)
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v53)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v53)), 0, 1))) = uint8(v57)
				v59 = int32(4)
				v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v59)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v59)), 0, 1))) = uint8(v63)
				v65 = int32(5)
				v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v65)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v65)), 0, 1))) = uint8(v69)
				v71 = int32(6)
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v71)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v71)), 0, 1))) = uint8(v75)
				v77 = int32(7)
				v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v77)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v77)), 0, 1))) = uint8(v81)
				v83 = int32(8)
				v86 = v34 + v83
				if v86 != l2 {
					v34 = v86
					v37 = v37 + v83
					continue
				} else {
					break
				}
				break
			}
			v88 = v86
		} else {
			v88 = v26
		}
		return v88
	}
}
func F__ZNKSt3__27codecvtIDic11__mbstate_tE6do_outERS1_PKDiS5_RS5_PcS7_RS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v9 = int32(0)
	if base.Ui32(l3) <= base.Ui32(l2) {
		v117 = v9
		v118 = l2
		v121 = l5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v118
	return v117
L2:
	;
	v14 = l2
	v17 = l5
	goto L3
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if base.Ui32(int32(1114111)) < base.Ui32(v21) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v117 = v9
	v118 = v114
	v121 = v112
	goto L1
L5:
	;
	v117 = int32(2)
	v118 = v14
	v121 = v17
	goto L1
L6:
	;
	goto L7
L7:
	;
	if v21&int32(-2048) == int32(55296) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v117 = int32(2)
	v118 = v14
	v121 = v17
	goto L1
L9:
	;
	goto L10
L10:
	;
	if base.Ui32(v21) <= base.Ui32(int32(127)) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v114 = v14 + int32(4)
	if base.Ui32(v114) < base.Ui32(l3) {
		v14 = v114
		v17 = v112
		goto L3
	} else {
		goto L33
	}
L12:
	;
	if l6-v17 <= int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	if base.Ui32(v21) <= base.Ui32(int32(2047)) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v117 = int32(1)
	v118 = v14
	v121 = v17
	goto L1
L16:
	;
	goto L17
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))) = uint8(v21)
	v112 = v17 + int32(1)
	goto L11
L18:
	;
	if l6-v17 < int32(2) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v57 = l6 - v17
	if base.Ui32(v21) <= base.Ui32(int32(65535)) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v117 = int32(1)
	v118 = v14
	v121 = v17
	goto L1
L22:
	;
	goto L23
L23:
	;
	v48 = v21&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))) = uint8(v48)
	v53 = int32(base.Ui32(v21)>>(uint(int32(6))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))) = uint8(v53)
	v112 = v17 + int32(2)
	goto L11
L24:
	;
	if v57 < int32(3) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	if v57 < int32(4) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v117 = int32(1)
	v118 = v14
	v121 = v17
	goto L1
L28:
	;
	goto L29
L29:
	;
	v63 = int32(63)
	v65 = int32(128)
	v66 = v21&v63 | v65
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 1))) = uint8(v66)
	v71 = int32(base.Ui32(v21)>>(uint(int32(12))%32)) | int32(224)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))) = uint8(v71)
	v78 = int32(base.Ui32(v21)>>(uint(int32(6))%32))&v63 | v65
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))) = uint8(v78)
	v112 = v17 + int32(3)
	goto L11
L30:
	;
	v117 = int32(1)
	v118 = v14
	v121 = v17
	goto L1
L31:
	;
	goto L32
L32:
	;
	v85 = int32(63)
	v87 = int32(128)
	v88 = v21&v85 | v87
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 3, 1))) = uint8(v88)
	v93 = int32(base.Ui32(v21)>>(uint(int32(18))%32)) | int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))) = uint8(v93)
	v100 = int32(base.Ui32(v21)>>(uint(int32(6))%32))&v85 | v87
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2, 1))) = uint8(v100)
	v107 = int32(base.Ui32(v21)>>(uint(int32(12))%32))&v85 | v87
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))) = uint8(v107)
	v112 = v17 + int32(4)
	goto L11
L33:
	;
	goto L4
}
func F__ZNKSt3__27codecvtIDic11__mbstate_tE9do_lengthERS1_PKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v62 int32
	_ = v62
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v97 int32
	_ = v97
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v139 int32
	_ = v139
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	v6 = int32(1114111)
	if l3-l2 < int32(3) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v172 - l2
L2:
	;
	if base.Ui32(l3) <= base.Ui32(l2) {
		v172 = l2
		goto L10
	} else {
		goto L11
	}
L3:
	;
	goto L2
L10:
	;
	goto L1
L11:
	;
	if l4 == int32(0) {
		v172 = l2
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v43 = l2
	v46 = int32(1)
	goto L13
L13:
	;
	v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	v50 = v48 & int32(255)
	if int32(0) <= v48 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v172 = v162
	goto L10
L15:
	;
	v162 = v161 + v43
	if base.Ui32(l3) <= base.Ui32(v162) {
		v172 = v162
		goto L10
	} else {
		goto L52
	}
L16:
	;
	if base.Ui32(v6) < base.Ui32(v50) {
		v172 = v43
		goto L10
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if base.Ui32(v48) < base.Ui32(int32(-62)) {
		v172 = v43
		goto L10
	} else {
		goto L20
	}
L19:
	;
	v161 = int32(1)
	goto L15
L20:
	;
	if base.Ui32(v48) <= base.Ui32(int32(-33)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if l3-v43 < int32(2) {
		v172 = v43
		goto L10
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v48) <= base.Ui32(int32(-17)) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))))
	if v62&int32(192) != int32(128) {
		v172 = v43
		goto L10
	} else {
		goto L25
	}
L25:
	;
	if base.Ui32(v6) < base.Ui32(v62&int32(63)|v50<<(uint(int32(6))%32)&int32(1984)) {
		v172 = v43
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v161 = int32(2)
	goto L15
L27:
	;
	if l3-v43 < int32(3) {
		v172 = v43
		goto L10
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v48) {
		v172 = v43
		goto L10
	} else {
		goto L40
	}
L30:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))))
	v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))))
	switch v50 - int32(224) {
	case 0:
		goto L34
	default:
		goto L32
	case 13:
		goto L33
	}
L31:
	;
	if v81&int32(192) != int32(128) {
		v172 = v43
		goto L10
	} else {
		goto L38
	}
L32:
	;
	if int32(-65) < v82 {
		v172 = v43
		goto L10
	} else {
		goto L37
	}
L33:
	;
	if v82 < int32(-96) {
		goto L31
	} else {
		goto L36
	}
L34:
	;
	if v82&int32(-32) == int32(-96) {
		goto L31
	} else {
		goto L35
	}
L35:
	;
	v172 = v43
	goto L10
L36:
	;
	v172 = v43
	goto L10
L37:
	;
	goto L31
L38:
	;
	v97 = int32(63)
	if base.Ui32(v6) < base.Ui32(v81&v97|(v50<<(uint(int32(12))%32)&int32(61440)|v82&v97<<(uint(int32(6))%32))) {
		v172 = v43
		goto L10
	} else {
		goto L39
	}
L39:
	;
	v161 = int32(3)
	goto L15
L40:
	;
	if l3-v43 < int32(4) {
		v172 = v43
		goto L10
	} else {
		goto L41
	}
L41:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 3, 1))))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))))
	v118 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))))
	switch v50 - int32(240) {
	case 0:
		goto L45
	default:
		goto L43
	case 4:
		goto L44
	}
L42:
	;
	if v117&int32(192) != int32(128) {
		v172 = v43
		goto L10
	} else {
		goto L49
	}
L43:
	;
	if int32(-65) < v118 {
		v172 = v43
		goto L10
	} else {
		goto L48
	}
L44:
	;
	if v118 < int32(-112) {
		goto L42
	} else {
		goto L47
	}
L45:
	;
	if base.Ui32((v118+int32(112))&int32(255)) < base.Ui32(int32(48)) {
		goto L42
	} else {
		goto L46
	}
L46:
	;
	v172 = v43
	goto L10
L47:
	;
	v172 = v43
	goto L10
L48:
	;
	goto L42
L49:
	;
	if v116&int32(192) != int32(128) {
		v172 = v43
		goto L10
	} else {
		goto L50
	}
L50:
	;
	v139 = int32(63)
	if base.Ui32(v6) < base.Ui32(v116&v139|(v117<<(uint(int32(6))%32)&int32(4032)|(v50<<(uint(int32(18))%32)&int32(1835008)|v118&v139<<(uint(int32(12))%32)))) {
		v172 = v43
		goto L10
	} else {
		goto L51
	}
L51:
	;
	v161 = int32(4)
	goto L15
L52:
	;
	if base.Ui32(v46) < base.Ui32(l4) {
		v43 = v162
		v46 = v46 + int32(1)
		goto L13
	} else {
		goto L53
	}
L53:
	;
	goto L14
}
func F__ZNKSt3__27codecvtIwc11__mbstate_tE13do_max_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v60 int32
	_ = v60
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v8 == int32(0) {
		v60 = int32(1)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
		if v8 != 0 {
			if v8 == int32(-1) {
				v19 = int32(18769992)
			} else {
				v19 = v8
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v19
		} else {
		}
		v21 = int32(-1)
		if v14 != 0 {
			v23 = v14
		} else {
			v23 = v21
		}
		if v23 == int32(18769992) {
			v26 = v21
		} else {
			v26 = v23
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v26
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
		if v31 != 0 {
			v32 = int32(4)
		} else {
			v32 = int32(1)
		}
		if v26 == int32(0) {
			v60 = v32
		} else {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
			if v26 != 0 {
				if v26 == int32(-1) {
					v48 = int32(18769992)
				} else {
					v48 = v26
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v48
			} else {
			}
			v60 = v32
		}
	}
	m.G0 = v6 + int32(16)
	return v60
}
func F__ZNKSt3__27codecvtIwc11__mbstate_tE9do_lengthERS1_PKcS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v153 int32
	_ = v153
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v225 int32
	_ = v225
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if l4 == v6 {
		v225 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v225
L2:
	;
	if l2 == l3 {
		v225 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v21 = l2
	v26 = int32(1)
	v28 = v6
	goto L4
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v29 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v225 = v210
	goto L1
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v44
	goto L19
L7:
	;
	if v29 == int32(-1) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v39 = int32(-1)
	if v32 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v37 = int32(18769992)
	goto L12
L11:
	;
	v37 = v29
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v37
	goto L9
L13:
	;
	v41 = v32
	goto L15
L14:
	;
	v41 = v39
	goto L15
L15:
	;
	if v41 == int32(18769992) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v44 = v39
	goto L18
L17:
	;
	v44 = v41
	goto L18
L18:
	;
	goto L6
L19:
	;
	v47 = l3 - v21
	if l1 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	if v44 != 0 {
		goto L64
	} else {
		goto L65
	}
L22:
	;
	v49 = l1
	goto L24
L23:
	;
	v49 = int32(27462180)
	goto L24
L24:
	;
	if v49 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L20
L26:
	;
	v55 = v49
	goto L28
L27:
	;
	v55 = int32(18966972)
	goto L28
L28:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	if v21 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v169
	v184 = int32(-2)
	goto L25
L30:
	;
	v184 = v165
	goto L25
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(0)
	v153 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4))) = int32(25)
	v165 = int32(-1)
	goto L30
L32:
	;
	if v56 != 0 {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	if v47 == int32(0) {
		v165 = int32(-2)
		goto L30
	} else {
		goto L36
	}
L35:
	;
	v184 = int32(0)
	goto L25
L36:
	;
	if v56 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	v100 = int32(base.Ui32(v98) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v100-int32(16)|(v95>>(uint(int32(26))%32)+v100)) {
		goto L31
	} else {
		goto L53
	}
L38:
	;
	v94 = v21
	v95 = v56
	v97 = v47
	goto L37
L39:
	;
	goto L40
L40:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v64 = base.I32_extend8_s(v63)
	if int32(0) <= v64 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	goto L45
L42:
	;
	goto L43
L43:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v71 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L46
L46:
	;
	v184 = base.B2i32(v64 != int32(0))
	goto L25
L47:
	;
	v165 = int32(1)
	goto L30
L48:
	;
	goto L49
L49:
	;
	v82 = v63 - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v82) {
		goto L31
	} else {
		goto L51
	}
L51:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82<<(uint(int32(2))%32))), 8960560, 4)))
	v89 = v47 - int32(1)
	if v89 == int32(0) {
		v169 = v87
		goto L29
	} else {
		goto L52
	}
L52:
	;
	v94 = v21 + int32(1)
	v95 = v87
	v97 = v89
	goto L37
L53:
	;
	v109 = int32(1)
	v114 = v97 - v109
	v116 = v95
	v117 = v98
	v118 = v94 + v109
	goto L54
L54:
	;
	v127 = v117&int32(255) - int32(128) | v116<<(uint(int32(6))%32)
	if int32(0) <= v127 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L31
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(0)
	goto L60
L57:
	;
	goto L58
L58:
	;
	if v114 == int32(0) {
		v169 = v127
		goto L29
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v184 = v47 - v114
	goto L25
L62:
	;
	v136 = int32(1)
	v138 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	if v138 < int32(-64) {
		v114 = v114 - v136
		v116 = v127
		v117 = v138
		v118 = v118 + v136
		goto L54
	} else {
		goto L63
	}
L63:
	;
	goto L55
L64:
	;
	goto L67
L65:
	;
	goto L66
L66:
	;
	switch v184 + int32(2) {
	case 0, 1:
		v225 = v28
		goto L1
	case 2:
		v209 = int32(1)
		goto L83
	default:
		goto L84
	}
L67:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v44 != 0 {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	goto L66
L70:
	;
	goto L68
L71:
	;
	if v44 == int32(-1) {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L73
L73:
	;
	goto L77
L74:
	;
	v195 = int32(18769992)
	goto L76
L75:
	;
	v195 = v44
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v195
	goto L73
L77:
	;
	goto L79
L79:
	;
	goto L80
L80:
	;
	goto L82
L82:
	;
	goto L70
L83:
	;
	v210 = v209 + v28
	if base.Ui32(l4) <= base.Ui32(v26) {
		v225 = v210
		goto L1
	} else {
		goto L85
	}
L84:
	;
	v209 = v184
	goto L83
L85:
	;
	v214 = v21 + v209
	if v214 != l3 {
		v21 = v214
		v26 = v26 + int32(1)
		v28 = v210
		goto L4
	} else {
		goto L86
	}
L86:
	;
	goto L5
}
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedIjEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v336 = F__ZNSt3__227__num_get_unsigned_integralB8ne200100IjEET_PKcS3_Rji(m, v312, v335, l4, v25)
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
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedIyEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var v336 int64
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
	v336 = F__ZNSt3__227__num_get_unsigned_integralB8ne200100IyEET_PKcS3_Rji(m, v312, v335, l4, v25)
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
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v336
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
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedItEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v339 = F__ZNSt3__227__num_get_unsigned_integralB8ne200100ItEET_PKcS3_Rji(m, v315, v338, l4, v26)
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
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))) = uint16(v339)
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
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_getES4_S4_RNS_8ios_baseERjRPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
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
	var v69 int64
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int64
	_ = v349
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v413 int32
	_ = v413
	var v414 int64
	_ = v414
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v432 int64
	_ = v432
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v461 int64
	_ = v461
	v12 = m.G0
	v14 = v12 - int32(144)
	m.G0 = v14
	v16 = int32(28)
	v20 = F__ZNSt3__26localeC1ERKS0_(m, v14+v16, l3+v16)
	mBase = m.M
	goto L1
L1:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 140, 4))) = int32(27462528)
	goto L2
L2:
	;
	v26 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462528), int32(0), 4)))))
	if v26 != int32(-1) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v81 = F__ZNSt3__26localeD1Ev(m, v14+int32(28))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L16
	} else {
		goto L18
	}
L4:
	;
	v68 = int32(m.ExcTag)
	v69 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v74 = F__ZNSt3__26localeD1Ev(m, v14+int32(28))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L16
	} else {
		goto L17
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v14 + int32(140)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v14 + int32(32)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462528), v14+int32(16), int32(6967))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
	v44 = v42 - int32(1)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if base.Ui32(v44) < base.Ui32((v45-v46)>>(uint(int32(2))%32)) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L7
L9:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 48, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32) int32)(m, v54, int32(16499664), int32(16499690), v14+int32(32))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L4
	} else {
		goto L15
	}
L10:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v44<<(uint(int32(2))%32))), 0, 4)))
	if v54 != 0 {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L4
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	goto L3
L16:
	;
	return int32(0)
L17:
	;
	{
		m.ExcTag = uint32(v68)
		m.ExcVals[0] = uint64(v69)
		m.ExcPending = 1
	}
	goto L16
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(24))), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(0)
	goto L23
L19:
	;
	v446 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	if v446 < int32(0) {
		goto L180
	} else {
		goto L181
	}
L20:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v441 | int32(2)
	goto L19
L21:
	;
	if base.B2i32(v436 == int32(-1))^v391 != 0 {
		goto L19
	} else {
		goto L179
	}
L22:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v436 = v435
	goto L21
L23:
	;
	v93 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(16), int32(10), int32(0))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v413 = int32(m.ExcTag)
	v414 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v417 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	if v417 < int32(0) {
		goto L172
	} else {
		goto L173
	}
L26:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v100 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	if v100 < int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v103 = v97
	goto L29
L28:
	;
	v103 = v14 + int32(16)
	goto L29
L29:
	;
	v105 = l1
	v106 = l2
	v107 = v103
	v111 = v103
	goto L30
L30:
	;
	if v105 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v307 = v302 - v304
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v309 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	if v309 < int32(0) {
		goto L127
	} else {
		goto L128
	}
L32:
	;
	if v106 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L33:
	;
	v132 = int32(1)
	v133 = int32(0)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4)))
	if v120 == v121 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v130 = base.B2i32(v128 == int32(-1))
	if v128 == int32(-1) {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 36, 4)))
	v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, v105)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L25
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v128 = v127
	goto L36
L40:
	;
	v128 = v125
	goto L36
L41:
	;
	v131 = int32(0)
	goto L43
L42:
	;
	v131 = v105
	goto L43
L43:
	;
	v132 = v130
	v133 = v131
	goto L32
L44:
	;
	goto L31
L45:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v156 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	if v156 < int32(0) {
		goto L59
	} else {
		goto L60
	}
L46:
	;
	v136 = int32(0)
	if v132 == v136 {
		v153 = v136
		goto L45
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 4)))
	if v140 == v141 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v301 = v136
	v302 = v107
	v304 = v111
	goto L44
L50:
	;
	v150 = base.B2i32(v148 == int32(-1))
	if v148 == int32(-1) {
		goto L55
	} else {
		goto L56
	}
L51:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 36, 4)))
	v145 = m.T0[v144].(func(*base.Module, int32) int32)(m, v106)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L25
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v148 = v147
	goto L50
L54:
	;
	v148 = v145
	goto L50
L55:
	;
	v151 = int32(0)
	goto L57
L56:
	;
	v151 = v106
	goto L57
L57:
	;
	if v132 == v150 {
		v301 = v151
		v302 = v107
		v304 = v111
		goto L44
	} else {
		goto L58
	}
L58:
	;
	v153 = v151
	goto L45
L59:
	;
	v159 = v155
	goto L61
L60:
	;
	v159 = v156
	goto L61
L61:
	;
	if v111+v159 == v107 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	if int32(0) < v159 {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	v224 = v107
	v226 = v111
	goto L64
L64:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 16, 4)))
	if v228 == v229 {
		goto L93
	} else {
		goto L94
	}
L65:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v189 = v185&int32(2147483647) - int32(1)
	v191 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	v193 = base.B2i32(v191 < int32(0))
	if v191 < int32(0) {
		goto L75
	} else {
		goto L76
	}
L66:
	;
	v167 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(16), v159, int32(0))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L25
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v170 = v159 << (uint(int32(1)) % 32)
	if v156 < int32(0) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L65
L70:
	;
	v182 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v180)), 0, 1))) = uint8(v182)
	goto L65
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v170
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v180 = v174
	goto L70
L72:
	;
	goto L73
L73:
	;
	v176 = v170 & int32(126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))) = uint8(v176)
	v180 = v14 + int32(16)
	goto L70
L74:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v219 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	if v219 < int32(0) {
		goto L89
	} else {
		goto L90
	}
L75:
	;
	v194 = v189
	goto L77
L76:
	;
	v194 = int32(10)
	goto L77
L77:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	if v191 < int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v196 = v195
	goto L80
L79:
	;
	v196 = v191
	goto L80
L80:
	;
	if base.Ui32(v196) < base.Ui32(v194) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v202 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(16), v194-v196, int32(0))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L25
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	if v191 < int32(0) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	goto L74
L85:
	;
	v214 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+v194)), 0, 1))) = uint8(v214)
	goto L74
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v189
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v212 = v207
	goto L85
L87:
	;
	goto L88
L88:
	;
	v208 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))) = uint8(v208)
	v212 = v14 + int32(16)
	goto L85
L89:
	;
	v222 = v216
	goto L91
L90:
	;
	v222 = v14 + int32(16)
	goto L91
L91:
	;
	v224 = v222 + v159
	v226 = v222
	goto L64
L92:
	;
	if v224 != v226 {
		goto L98
	} else {
		goto L99
	}
L93:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 36, 4)))
	v233 = m.T0[v232].(func(*base.Module, int32) int32)(m, v133)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L25
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	v236 = v235
	goto L92
L96:
	;
	v236 = v233
	goto L92
L97:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))) = uint8(v287)
	v290 = v224 + int32(1)
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 16, 4)))
	if v291 == v292 {
		goto L122
	} else {
		goto L123
	}
L98:
	;
	goto L103
L99:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 4)))
	if v239 == v236 {
		v287 = int32(43)
		goto L97
	} else {
		goto L100
	}
L100:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 132, 4)))
	if v236 != v241 {
		goto L98
	} else {
		goto L101
	}
L101:
	;
	v287 = int32(45)
	goto L97
L102:
	;
	if v263 != 0 {
		goto L112
	} else {
		goto L113
	}
L103:
	;
	v247 = v14 + int32(32)
	v249 = int32(26)
	goto L106
L105:
	;
	v263 = int32(0)
	goto L102
L106:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	if v236 == v250 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	goto L105
L108:
	;
	v263 = v247
	goto L102
L109:
	;
	goto L110
L110:
	;
	v255 = v249 - int32(1)
	if v255 != 0 {
		v247 = v247 + int32(4)
		v249 = v255
		goto L106
	} else {
		goto L111
	}
L111:
	;
	goto L107
L112:
	;
	v264 = v263
	goto L114
L113:
	;
	v264 = v14 + int32(136)
	goto L114
L114:
	;
	v269 = (v264 - (v14 + int32(32))) >> (uint(int32(2)) % 32)
	if int32(23) < v269 {
		v301 = v153
		v302 = v224
		v304 = v226
		goto L44
	} else {
		goto L115
	}
L115:
	;
	if int32(22) <= v269 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	if v224 == v226 {
		v301 = v153
		v302 = v224
		v304 = v226
		goto L44
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(16499664))), 0, 1))))
	v287 = v285
	goto L97
L119:
	;
	if int32(2) < v224-v226 {
		v301 = v153
		v302 = v224
		v304 = v226
		goto L44
	} else {
		goto L120
	}
L120:
	;
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224-int32(1))), 0, 1))))
	if v280 != int32(48) {
		v301 = v153
		v302 = v224
		v304 = v226
		goto L44
	} else {
		goto L121
	}
L121:
	;
	goto L118
L122:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 40, 4)))
	v296 = m.T0[v295].(func(*base.Module, int32) int32)(m, v133)
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L25
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4))) = v291 + int32(4)
	v105 = v133
	v106 = v153
	v107 = v290
	v111 = v226
	goto L30
L125:
	;
	v105 = v133
	v106 = v153
	v107 = v290
	v111 = v226
	goto L30
L126:
	;
	v333 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v337 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v337&int32(1) != 0 {
		goto L138
	} else {
		goto L139
	}
L127:
	;
	v312 = v308
	goto L129
L128:
	;
	v312 = v309
	goto L129
L129:
	;
	if base.Ui32(v312) < base.Ui32(v307) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v318 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v14+int32(16), v307-v312, int32(0))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L25
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	if v309 < int32(0) {
		goto L135
	} else {
		goto L136
	}
L133:
	;
	goto L126
L134:
	;
	v331 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+v307)), 0, 1))) = uint8(v331)
	goto L126
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v307
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v329 = v323
	goto L134
L136:
	;
	goto L137
L137:
	;
	v325 = v307 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 27, 1))) = uint8(v325)
	v329 = v14 + int32(16)
	goto L134
L138:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l5
	if v333 < int32(0) {
		goto L148
	} else {
		goto L149
	}
L139:
	;
	v341 = F___cxa_guard_acquire(m, int32(27462348))
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L25
	} else {
		goto L140
	}
L140:
	;
	if v341 == int32(0) {
		goto L138
	} else {
		goto L141
	}
L141:
	;
	goto L142
L142:
	;
	v346 = F___newlocale(m, int32(8796173))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v346
	F___cxa_guard_release(m, int32(27462348))
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L25
	} else {
		goto L147
	}
L144:
	;
	v348 = int32(m.ExcTag)
	v349 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F___cxa_guard_abort(m, int32(27462348))
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L25
	} else {
		goto L146
	}
L145:
	;
	goto L143
L146:
	;
	{
		m.ExcTag = uint32(v348)
		m.ExcVals[0] = uint64(v349)
		m.ExcPending = 1
	}
	goto L25
L147:
	;
	goto L138
L148:
	;
	v369 = v334
	goto L150
L149:
	;
	v369 = v14 + int32(16)
	goto L150
L150:
	;
	v370 = F__ZNSt3__217__libcpp_sscanf_lEPKcP15__locale_structS1_z(m, v369, v363, v14)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L25
	} else {
		goto L151
	}
L151:
	;
	v372 = int32(1)
	if v370 != v372 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(4)
	goto L154
L153:
	;
	goto L154
L154:
	;
	if v133 != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 16, 4)))
	if v378 == v379 {
		goto L159
	} else {
		goto L160
	}
L156:
	;
	v391 = v372
	v392 = int32(0)
	goto L157
L157:
	;
	if v301 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L158:
	;
	v388 = base.B2i32(v386 == int32(-1))
	if v386 == int32(-1) {
		goto L163
	} else {
		goto L164
	}
L159:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 36, 4)))
	v383 = m.T0[v382].(func(*base.Module, int32) int32)(m, v133)
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L25
	} else {
		goto L162
	}
L160:
	;
	goto L161
L161:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4)))
	v386 = v385
	goto L158
L162:
	;
	v386 = v383
	goto L158
L163:
	;
	v389 = int32(0)
	goto L165
L164:
	;
	v389 = v133
	goto L165
L165:
	;
	v391 = v388
	v392 = v389
	goto L157
L166:
	;
	if v391 != 0 {
		goto L20
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 12, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 16, 4)))
	if v395 != v396 {
		goto L22
	} else {
		goto L170
	}
L169:
	;
	goto L19
L170:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 36, 4)))
	v400 = m.T0[v399].(func(*base.Module, int32) int32)(m, v301)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L25
	} else {
		goto L171
	}
L171:
	;
	v436 = v400
	goto L21
L172:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v421 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L173:
	;
	goto L174
L174:
	;
	{
		m.ExcTag = uint32(v413)
		m.ExcVals[0] = uint64(v414)
		m.ExcPending = 1
	}
	goto L16
L175:
	;
	goto L174
L176:
	;
	F_dlfree(m, v421)
	mBase = m.M
	goto L175
L177:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v425 == int32(0) {
		goto L176
	} else {
		goto L178
	}
L178:
	;
	v429 = F_malloc_usable_size(m, v421)
	mBase = m.M
	v432 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v429))
	goto L176
L179:
	;
	goto L20
L180:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v450 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L181:
	;
	goto L182
L182:
	;
	m.G0 = v14 + int32(144)
	return v392
L183:
	;
	goto L182
L184:
	;
	F_dlfree(m, v450)
	mBase = m.M
	goto L183
L185:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v454 == int32(0) {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	v458 = F_malloc_usable_size(m, v450)
	mBase = m.M
	v461 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v458))
	goto L184
}
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_getES4_S4_RNS_8ios_baseERjRx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE15__do_get_signedIxEES4_S4_S4_RNS_8ios_baseERjRT_(m, l0, l1, l2, l3, l4, l5)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IyEES4_S4_RNS_8ios_baseEcT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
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
	var v130 int32
	_ = v130
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int64
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	v10 = m.G0
	v12 = v10 - int32(112)
	m.G0 = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 8))) = int64(37)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v16&int32(512) != 0 {
		v19 = int32(35)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 105, 1))) = uint8(v19)
		v29 = v12 + int32(104) | int32(2)
	} else {
		v29 = v12 + int32(104) | int32(1)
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
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = l4
		v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
		v109 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(80), int32(24), v106, v12+int32(104), v12)
		mBase = m.M
		v110 = m.ExcPending
		if v110 != 0 {
			return int32(0)
		} else {
			v113 = v109 + (v12 + int32(80))
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			switch v114&int32(176) - int32(16) {
			case 0:
				v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 1))))
				switch v119 - int32(43) {
				case 0, 2:
					v142 = v12 + int32(80) | int32(1)
				default:
					if v109 < int32(2) {
						v142 = v12 + int32(80)
					} else {
						if v119 != int32(48) {
							v142 = v12 + int32(80)
						} else {
							v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 81, 1))))
							if v130|int32(32) != int32(120) {
								v142 = v12 + int32(80)
							} else {
								v142 = v12 + int32(80) | int32(2)
							}
						}
					}
				}
			default:
				v142 = v12 + int32(80)
			case 16:
				v142 = v113
			}
			v147 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(20), l2+int32(28))
			mBase = m.M
			F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m, v12+int32(80), v142, v113, v12+int32(32), v12+int32(28), v12+int32(24), v12+int32(20))
			mBase = m.M
			v159 = m.ExcPending
			if v159 != 0 {
				v160 = int32(m.ExcTag)
				v161 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v166 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
				mBase = m.M
				v167 = m.ExcPending
				if v167 != 0 {
				} else {
					{
						m.ExcTag = uint32(v160)
						m.ExcVals[0] = uint64(v161)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v171 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
				mBase = m.M
				v172 = m.ExcPending
				if v172 != 0 {
					return int32(0)
				} else {
					v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
					v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
					v177 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(32), v175, v176, l2, l3)
					mBase = m.M
					v178 = m.ExcPending
					if v178 != 0 {
						return int32(0)
					} else {
						m.G0 = v12 + int32(112)
						return v177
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
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = l4
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
				v109 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(80), int32(24), v106, v12+int32(104), v12)
				mBase = m.M
				v110 = m.ExcPending
				if v110 != 0 {
					return int32(0)
				} else {
					v113 = v109 + (v12 + int32(80))
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					switch v114&int32(176) - int32(16) {
					case 0:
						v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 1))))
						switch v119 - int32(43) {
						case 0, 2:
							v142 = v12 + int32(80) | int32(1)
						default:
							if v109 < int32(2) {
								v142 = v12 + int32(80)
							} else {
								if v119 != int32(48) {
									v142 = v12 + int32(80)
								} else {
									v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 81, 1))))
									if v130|int32(32) != int32(120) {
										v142 = v12 + int32(80)
									} else {
										v142 = v12 + int32(80) | int32(2)
									}
								}
							}
						}
					default:
						v142 = v12 + int32(80)
					case 16:
						v142 = v113
					}
					v147 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(20), l2+int32(28))
					mBase = m.M
					F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m, v12+int32(80), v142, v113, v12+int32(32), v12+int32(28), v12+int32(24), v12+int32(20))
					mBase = m.M
					v159 = m.ExcPending
					if v159 != 0 {
						v160 = int32(m.ExcTag)
						v161 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v166 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
						mBase = m.M
						v167 = m.ExcPending
						if v167 != 0 {
						} else {
							{
								m.ExcTag = uint32(v160)
								m.ExcVals[0] = uint64(v161)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v171 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
						mBase = m.M
						v172 = m.ExcPending
						if v172 != 0 {
							return int32(0)
						} else {
							v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
							v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
							v177 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(32), v175, v176, l2, l3)
							mBase = m.M
							v178 = m.ExcPending
							if v178 != 0 {
								return int32(0)
							} else {
								m.G0 = v12 + int32(112)
								return v177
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
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = l4
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
						v109 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(80), int32(24), v106, v12+int32(104), v12)
						mBase = m.M
						v110 = m.ExcPending
						if v110 != 0 {
							return int32(0)
						} else {
							v113 = v109 + (v12 + int32(80))
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							switch v114&int32(176) - int32(16) {
							case 0:
								v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 1))))
								switch v119 - int32(43) {
								case 0, 2:
									v142 = v12 + int32(80) | int32(1)
								default:
									if v109 < int32(2) {
										v142 = v12 + int32(80)
									} else {
										if v119 != int32(48) {
											v142 = v12 + int32(80)
										} else {
											v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 81, 1))))
											if v130|int32(32) != int32(120) {
												v142 = v12 + int32(80)
											} else {
												v142 = v12 + int32(80) | int32(2)
											}
										}
									}
								}
							default:
								v142 = v12 + int32(80)
							case 16:
								v142 = v113
							}
							v147 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(20), l2+int32(28))
							mBase = m.M
							F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m, v12+int32(80), v142, v113, v12+int32(32), v12+int32(28), v12+int32(24), v12+int32(20))
							mBase = m.M
							v159 = m.ExcPending
							if v159 != 0 {
								v160 = int32(m.ExcTag)
								v161 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v166 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
								mBase = m.M
								v167 = m.ExcPending
								if v167 != 0 {
								} else {
									{
										m.ExcTag = uint32(v160)
										m.ExcVals[0] = uint64(v161)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v171 = F__ZNSt3__26localeD1Ev(m, v12+int32(20))
								mBase = m.M
								v172 = m.ExcPending
								if v172 != 0 {
									return int32(0)
								} else {
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
									v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
									v177 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v12+int32(32), v175, v176, l2, l3)
									mBase = m.M
									v178 = m.ExcPending
									if v178 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(112)
										return v177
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
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_put_floating_pointB8ne200100IdEES4_S4_RNS_8ios_baseEcT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32) int32 {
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
	v14 = v12 - int32(192)
	m.G0 = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 184, 8))) = int64(37)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v18&int32(2048) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = int32(43)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 185, 1))) = uint8(v21)
	v31 = v14 + int32(184) | int32(2)
	goto L3
L2:
	;
	v31 = v14 + int32(184) | int32(1)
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
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 140, 4)))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 140, 4))) = v14 + int32(144)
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 140, 4))) = v14 + int32(144)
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
	v168 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v14+int32(144), int32(30), v163, v14+int32(184), v14+int32(16))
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
	v206 = F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m, v14+int32(140), v200, v14+int32(184), v14)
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
	v226 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v14+int32(144), int32(30), v221, v14+int32(184), v14+int32(48))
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
	v268 = F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m, v14+int32(140), v258, v14+int32(184), v14+int32(32))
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
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 140, 4)))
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
	if v14+int32(144) == v282 {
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
	v316 = F___wrap_malloc(m, v279<<(uint(int32(1))%32))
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
	F__ZNSt3__29__num_putIcE23__widen_and_group_floatEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m, v282, v307, v283, v322, v14+int32(76), v14+int32(72), v14+int32(68))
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
	v351 = F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v322, v349, v350, l2, l3)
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
	m.G0 = v14 + int32(192)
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
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE6do_putES4_RNS_8ios_baseEcb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int64
	_ = v142
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v187 int64
	_ = v187
	var v190 int32
	_ = v190
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if v11&int32(1) == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(32)
	return v190
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v26 = F__ZNSt3__26localeC1ERKS0_(m, v9+int32(20), l2+int32(28))
	mBase = m.M
	goto L7
L5:
	;
	return int32(0)
L6:
	;
	v190 = v18
	goto L1
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = int32(27462592)
	goto L10
L8:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L9:
	;
	v77 = F__ZNSt3__26localeD1Ev(m, v9+int32(20))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L5
	} else {
		goto L23
	}
L10:
	;
	v32 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462592), int32(0), 4)))))
	if v32 != int32(-1) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v66 = int32(m.ExcTag)
	v67 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v72 = F__ZNSt3__26localeD1Ev(m, v9+int32(20))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L5
	} else {
		goto L22
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v9 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v9 + int32(8)
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462592), v9+int32(28), int32(6967))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462596, 0, 4)))
	v50 = v48 - int32(1)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if base.Ui32(v50) < base.Ui32((v51-v52)>>(uint(int32(2))%32)) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L15
L17:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v50<<(uint(int32(2))%32))), 0, 4)))
	if v60 != 0 {
		goto L9
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L12
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	goto L8
L22:
	;
	{
		m.ExcTag = uint32(v66)
		m.ExcVals[0] = uint64(v67)
		m.ExcPending = 1
	}
	goto L5
L23:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if l4 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v84 = int32(24)
	goto L26
L25:
	;
	v84 = int32(28)
	goto L26
L26:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v84)), 0, 4)))
	m.T0[v86].(func(*base.Module, int32, int32))(m, v9+int32(8), v60)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v91 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 19, 1))))
	v93 = base.B2i32(v91 < int32(0))
	if v91 < int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v173 == int32(0) {
		v190 = v168
		goto L1
	} else {
		goto L68
	}
L29:
	;
	v94 = v90
	goto L31
L30:
	;
	v94 = v91
	goto L31
L31:
	;
	if v94 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v168 = l1
	v170 = v89
	v173 = int32(base.Ui32(v91) >> (uint(int32(31)) % 32))
	goto L28
L33:
	;
	goto L34
L34:
	;
	if v91 < int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v101 = v89
	goto L37
L36:
	;
	v101 = v9 + int32(8)
	goto L37
L37:
	;
	v103 = l1
	v104 = v101
	goto L38
L38:
	;
	if v103 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v168 = v150
	v170 = v154
	v173 = int32(base.Ui32(v157) >> (uint(int32(31)) % 32))
	goto L28
L40:
	;
	v153 = v104 + int32(1)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v157 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 19, 1))))
	v159 = base.B2i32(v157 < int32(0))
	if v157 < int32(0) {
		goto L61
	} else {
		goto L62
	}
L41:
	;
	v150 = int32(0)
	goto L40
L42:
	;
	goto L43
L43:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 24, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 28, 4)))
	if v112 != v113 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 24, 4))) = v112 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))) = uint8(v111)
	v150 = v103
	goto L40
L45:
	;
	goto L46
L46:
	;
	goto L47
L47:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 52, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32, int32) int32)(m, v103, v111)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v121 != int32(-1) {
		goto L58
	} else {
		goto L59
	}
L49:
	;
	v123 = int32(m.ExcTag)
	v124 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	v127 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 19, 1))))
	if v127 < int32(0) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L48
L51:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v131 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	goto L53
L53:
	;
	{
		m.ExcTag = uint32(v123)
		m.ExcVals[0] = uint64(v124)
		m.ExcPending = 1
	}
	goto L5
L54:
	;
	goto L53
L55:
	;
	F_dlfree(m, v131)
	mBase = m.M
	goto L54
L56:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v135 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v139 = F_malloc_usable_size(m, v131)
	mBase = m.M
	v142 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v139))
	goto L55
L58:
	;
	v148 = v103
	goto L60
L59:
	;
	v148 = int32(0)
	goto L60
L60:
	;
	v150 = v148
	goto L40
L61:
	;
	v160 = v154
	goto L63
L62:
	;
	v160 = v9 + int32(8)
	goto L63
L63:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	if v157 < int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v162 = v161
	goto L66
L65:
	;
	v162 = v157
	goto L66
L66:
	;
	if v153 != v160+v162 {
		v103 = v150
		v104 = v153
		goto L38
	} else {
		goto L67
	}
L67:
	;
	goto L39
L68:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	if v170 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v190 = v168
	goto L1
L70:
	;
	F_dlfree(m, v170)
	mBase = m.M
	goto L69
L71:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v180 == int32(0) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v184 = F_malloc_usable_size(m, v170)
	mBase = m.M
	v187 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v184))
	goto L70
}
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_putES4_RNS_8ios_baseEwPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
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
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	v10 = m.G0
	v12 = v10 - int32(208)
	m.G0 = v12
	v16 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v16&int32(1) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
		v50 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(176), int32(20), v48, int32(8541476), v12)
		mBase = m.M
		v51 = m.ExcPending
		if v51 != 0 {
			return int32(0)
		} else {
			v52 = int32(176)
			v54 = v50 + (v12 + v52)
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			switch v55&v52 - int32(16) {
			case 0:
				v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 176, 1))))
				switch v60 - int32(43) {
				case 0, 2:
					v83 = v12 + int32(176) | int32(1)
				default:
					if v50 < int32(2) {
						v83 = v12 + int32(176)
					} else {
						if v60 != int32(48) {
							v83 = v12 + int32(176)
						} else {
							v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 177, 1))))
							if v71|int32(32) != int32(120) {
								v83 = v12 + int32(176)
							} else {
								v83 = v12 + int32(176) | int32(2)
							}
						}
					}
				}
			default:
				v83 = v12 + int32(176)
			case 16:
				v83 = v54
			}
			v88 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(12), l2+int32(28))
			mBase = m.M
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 4))) = int32(27462528)
			v94 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462528), int32(0), 4)))))
			if v94 != int32(-1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 204, 4))) = v12 + int32(196)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 200, 4))) = v12 + int32(204)
				F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462528), v12+int32(200), int32(6967))
				mBase = m.M
				v108 = m.ExcPending
				if v108 != 0 {
					v128 = int32(m.ExcTag)
					v129 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
					mBase = m.M
					v135 = m.ExcPending
					if v135 != 0 {
					} else {
						{
							m.ExcTag = uint32(v128)
							m.ExcVals[0] = uint64(v129)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
					v112 = v110 - int32(1)
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
					if base.Ui32(v112) < base.Ui32((v113-v114)>>(uint(int32(2))%32)) {
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v112<<(uint(int32(2))%32))), 0, 4)))
						if v122 != 0 {
							v139 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
							mBase = m.M
							v140 = m.ExcPending
							if v140 != 0 {
								return int32(0)
							} else {
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 48, 4)))
								v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32) int32)(m, v122, v12+int32(176), v54, v12+int32(16))
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									return int32(0)
								} else {
									v150 = v12 + int32(16)
									v153 = int32(2)
									v155 = v150 + v50<<(uint(v153)%32)
									if v83 == v54 {
										v163 = v155
									} else {
										v163 = (v83-v12)<<(uint(v153)%32) + v12 - int32(688)
									}
									v164 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v150, v163, v155, l2, l3)
									mBase = m.M
									v165 = m.ExcPending
									if v165 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(208)
										return v164
									}
								}
							}
						} else {
							F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
							mBase = m.M
							v125 = m.ExcPending
							if v125 != 0 {
								v128 = int32(m.ExcTag)
								v129 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
								mBase = m.M
								v135 = m.ExcPending
								if v135 != 0 {
								} else {
									{
										m.ExcTag = uint32(v128)
										m.ExcVals[0] = uint64(v129)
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
						v125 = m.ExcPending
						if v125 != 0 {
							v128 = int32(m.ExcTag)
							v129 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
							mBase = m.M
							v135 = m.ExcPending
							if v135 != 0 {
							} else {
								{
									m.ExcTag = uint32(v128)
									m.ExcVals[0] = uint64(v129)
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
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
				v112 = v110 - int32(1)
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
				if base.Ui32(v112) < base.Ui32((v113-v114)>>(uint(int32(2))%32)) {
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v112<<(uint(int32(2))%32))), 0, 4)))
					if v122 != 0 {
						v139 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
						mBase = m.M
						v140 = m.ExcPending
						if v140 != 0 {
							return int32(0)
						} else {
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 48, 4)))
							v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32) int32)(m, v122, v12+int32(176), v54, v12+int32(16))
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								return int32(0)
							} else {
								v150 = v12 + int32(16)
								v153 = int32(2)
								v155 = v150 + v50<<(uint(v153)%32)
								if v83 == v54 {
									v163 = v155
								} else {
									v163 = (v83-v12)<<(uint(v153)%32) + v12 - int32(688)
								}
								v164 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v150, v163, v155, l2, l3)
								mBase = m.M
								v165 = m.ExcPending
								if v165 != 0 {
									return int32(0)
								} else {
									m.G0 = v12 + int32(208)
									return v164
								}
							}
						}
					} else {
						F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
						mBase = m.M
						v125 = m.ExcPending
						if v125 != 0 {
							v128 = int32(m.ExcTag)
							v129 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
							mBase = m.M
							v135 = m.ExcPending
							if v135 != 0 {
							} else {
								{
									m.ExcTag = uint32(v128)
									m.ExcVals[0] = uint64(v129)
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
					v125 = m.ExcPending
					if v125 != 0 {
						v128 = int32(m.ExcTag)
						v129 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
						mBase = m.M
						v135 = m.ExcPending
						if v135 != 0 {
						} else {
							{
								m.ExcTag = uint32(v128)
								m.ExcVals[0] = uint64(v129)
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
		v20 = F___cxa_guard_acquire(m, int32(27462348))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v20 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
				v50 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(176), int32(20), v48, int32(8541476), v12)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					v52 = int32(176)
					v54 = v50 + (v12 + v52)
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					switch v55&v52 - int32(16) {
					case 0:
						v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 176, 1))))
						switch v60 - int32(43) {
						case 0, 2:
							v83 = v12 + int32(176) | int32(1)
						default:
							if v50 < int32(2) {
								v83 = v12 + int32(176)
							} else {
								if v60 != int32(48) {
									v83 = v12 + int32(176)
								} else {
									v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 177, 1))))
									if v71|int32(32) != int32(120) {
										v83 = v12 + int32(176)
									} else {
										v83 = v12 + int32(176) | int32(2)
									}
								}
							}
						}
					default:
						v83 = v12 + int32(176)
					case 16:
						v83 = v54
					}
					v88 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(12), l2+int32(28))
					mBase = m.M
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 4))) = int32(27462528)
					v94 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462528), int32(0), 4)))))
					if v94 != int32(-1) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 204, 4))) = v12 + int32(196)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 200, 4))) = v12 + int32(204)
						F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462528), v12+int32(200), int32(6967))
						mBase = m.M
						v108 = m.ExcPending
						if v108 != 0 {
							v128 = int32(m.ExcTag)
							v129 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
							mBase = m.M
							v135 = m.ExcPending
							if v135 != 0 {
							} else {
								{
									m.ExcTag = uint32(v128)
									m.ExcVals[0] = uint64(v129)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
							v112 = v110 - int32(1)
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
							if base.Ui32(v112) < base.Ui32((v113-v114)>>(uint(int32(2))%32)) {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v112<<(uint(int32(2))%32))), 0, 4)))
								if v122 != 0 {
									v139 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
									mBase = m.M
									v140 = m.ExcPending
									if v140 != 0 {
										return int32(0)
									} else {
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 48, 4)))
										v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32) int32)(m, v122, v12+int32(176), v54, v12+int32(16))
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
											return int32(0)
										} else {
											v150 = v12 + int32(16)
											v153 = int32(2)
											v155 = v150 + v50<<(uint(v153)%32)
											if v83 == v54 {
												v163 = v155
											} else {
												v163 = (v83-v12)<<(uint(v153)%32) + v12 - int32(688)
											}
											v164 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v150, v163, v155, l2, l3)
											mBase = m.M
											v165 = m.ExcPending
											if v165 != 0 {
												return int32(0)
											} else {
												m.G0 = v12 + int32(208)
												return v164
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v125 = m.ExcPending
									if v125 != 0 {
										v128 = int32(m.ExcTag)
										v129 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
										mBase = m.M
										v135 = m.ExcPending
										if v135 != 0 {
										} else {
											{
												m.ExcTag = uint32(v128)
												m.ExcVals[0] = uint64(v129)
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
								v125 = m.ExcPending
								if v125 != 0 {
									v128 = int32(m.ExcTag)
									v129 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
									mBase = m.M
									v135 = m.ExcPending
									if v135 != 0 {
									} else {
										{
											m.ExcTag = uint32(v128)
											m.ExcVals[0] = uint64(v129)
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
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
						v112 = v110 - int32(1)
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
						if base.Ui32(v112) < base.Ui32((v113-v114)>>(uint(int32(2))%32)) {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v112<<(uint(int32(2))%32))), 0, 4)))
							if v122 != 0 {
								v139 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
								mBase = m.M
								v140 = m.ExcPending
								if v140 != 0 {
									return int32(0)
								} else {
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 48, 4)))
									v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32) int32)(m, v122, v12+int32(176), v54, v12+int32(16))
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										return int32(0)
									} else {
										v150 = v12 + int32(16)
										v153 = int32(2)
										v155 = v150 + v50<<(uint(v153)%32)
										if v83 == v54 {
											v163 = v155
										} else {
											v163 = (v83-v12)<<(uint(v153)%32) + v12 - int32(688)
										}
										v164 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v150, v163, v155, l2, l3)
										mBase = m.M
										v165 = m.ExcPending
										if v165 != 0 {
											return int32(0)
										} else {
											m.G0 = v12 + int32(208)
											return v164
										}
									}
								}
							} else {
								F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
								mBase = m.M
								v125 = m.ExcPending
								if v125 != 0 {
									v128 = int32(m.ExcTag)
									v129 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
									mBase = m.M
									v135 = m.ExcPending
									if v135 != 0 {
									} else {
										{
											m.ExcTag = uint32(v128)
											m.ExcVals[0] = uint64(v129)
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
							v125 = m.ExcPending
							if v125 != 0 {
								v128 = int32(m.ExcTag)
								v129 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
								mBase = m.M
								v135 = m.ExcPending
								if v135 != 0 {
								} else {
									{
										m.ExcTag = uint32(v128)
										m.ExcVals[0] = uint64(v129)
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
				v27 = F___newlocale(m, int32(8796173))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					v29 = int32(m.ExcTag)
					v30 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					F___cxa_guard_abort(m, int32(27462348))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
					} else {
						{
							m.ExcTag = uint32(v29)
							m.ExcVals[0] = uint64(v30)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v27
					F___cxa_guard_release(m, int32(27462348))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l4
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
						v50 = F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m, v12+int32(176), int32(20), v48, int32(8541476), v12)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							v52 = int32(176)
							v54 = v50 + (v12 + v52)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							switch v55&v52 - int32(16) {
							case 0:
								v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 176, 1))))
								switch v60 - int32(43) {
								case 0, 2:
									v83 = v12 + int32(176) | int32(1)
								default:
									if v50 < int32(2) {
										v83 = v12 + int32(176)
									} else {
										if v60 != int32(48) {
											v83 = v12 + int32(176)
										} else {
											v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 177, 1))))
											if v71|int32(32) != int32(120) {
												v83 = v12 + int32(176)
											} else {
												v83 = v12 + int32(176) | int32(2)
											}
										}
									}
								}
							default:
								v83 = v12 + int32(176)
							case 16:
								v83 = v54
							}
							v88 = F__ZNSt3__26localeC1ERKS0_(m, v12+int32(12), l2+int32(28))
							mBase = m.M
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 4))) = int32(27462528)
							v94 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462528), int32(0), 4)))))
							if v94 != int32(-1) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 204, 4))) = v12 + int32(196)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 200, 4))) = v12 + int32(204)
								F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462528), v12+int32(200), int32(6967))
								mBase = m.M
								v108 = m.ExcPending
								if v108 != 0 {
									v128 = int32(m.ExcTag)
									v129 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
									mBase = m.M
									v135 = m.ExcPending
									if v135 != 0 {
									} else {
										{
											m.ExcTag = uint32(v128)
											m.ExcVals[0] = uint64(v129)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
									v112 = v110 - int32(1)
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
									if base.Ui32(v112) < base.Ui32((v113-v114)>>(uint(int32(2))%32)) {
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v112<<(uint(int32(2))%32))), 0, 4)))
										if v122 != 0 {
											v139 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
											mBase = m.M
											v140 = m.ExcPending
											if v140 != 0 {
												return int32(0)
											} else {
												v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
												v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 48, 4)))
												v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32) int32)(m, v122, v12+int32(176), v54, v12+int32(16))
												mBase = m.M
												v148 = m.ExcPending
												if v148 != 0 {
													return int32(0)
												} else {
													v150 = v12 + int32(16)
													v153 = int32(2)
													v155 = v150 + v50<<(uint(v153)%32)
													if v83 == v54 {
														v163 = v155
													} else {
														v163 = (v83-v12)<<(uint(v153)%32) + v12 - int32(688)
													}
													v164 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v150, v163, v155, l2, l3)
													mBase = m.M
													v165 = m.ExcPending
													if v165 != 0 {
														return int32(0)
													} else {
														m.G0 = v12 + int32(208)
														return v164
													}
												}
											}
										} else {
											F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
											mBase = m.M
											v125 = m.ExcPending
											if v125 != 0 {
												v128 = int32(m.ExcTag)
												v129 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v12
												v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
												mBase = m.M
												v135 = m.ExcPending
												if v135 != 0 {
												} else {
													{
														m.ExcTag = uint32(v128)
														m.ExcVals[0] = uint64(v129)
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
										v125 = m.ExcPending
										if v125 != 0 {
											v128 = int32(m.ExcTag)
											v129 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
											mBase = m.M
											v135 = m.ExcPending
											if v135 != 0 {
											} else {
												{
													m.ExcTag = uint32(v128)
													m.ExcVals[0] = uint64(v129)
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
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
								v112 = v110 - int32(1)
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
								if base.Ui32(v112) < base.Ui32((v113-v114)>>(uint(int32(2))%32)) {
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v112<<(uint(int32(2))%32))), 0, 4)))
									if v122 != 0 {
										v139 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
										mBase = m.M
										v140 = m.ExcPending
										if v140 != 0 {
											return int32(0)
										} else {
											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 48, 4)))
											v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32) int32)(m, v122, v12+int32(176), v54, v12+int32(16))
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
												return int32(0)
											} else {
												v150 = v12 + int32(16)
												v153 = int32(2)
												v155 = v150 + v50<<(uint(v153)%32)
												if v83 == v54 {
													v163 = v155
												} else {
													v163 = (v83-v12)<<(uint(v153)%32) + v12 - int32(688)
												}
												v164 = F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m, l1, v150, v163, v155, l2, l3)
												mBase = m.M
												v165 = m.ExcPending
												if v165 != 0 {
													return int32(0)
												} else {
													m.G0 = v12 + int32(208)
													return v164
												}
											}
										}
									} else {
										F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
										mBase = m.M
										v125 = m.ExcPending
										if v125 != 0 {
											v128 = int32(m.ExcTag)
											v129 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
											mBase = m.M
											v135 = m.ExcPending
											if v135 != 0 {
											} else {
												{
													m.ExcTag = uint32(v128)
													m.ExcVals[0] = uint64(v129)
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
									v125 = m.ExcPending
									if v125 != 0 {
										v128 = int32(m.ExcTag)
										v129 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										v134 = F__ZNSt3__26localeD1Ev(m, v12+int32(12))
										mBase = m.M
										v135 = m.ExcPending
										if v135 != 0 {
										} else {
											{
												m.ExcTag = uint32(v128)
												m.ExcVals[0] = uint64(v129)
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
				}
			}
		}
	}
}
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_putES4_RNS_8ios_baseEwe(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32 {
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v8 = F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_put_floating_pointB8ne200100IeEES4_S4_RNS_8ios_baseEwT_PKc(m, l0, l1, l2, l3, l4, l5, int32(8763089))
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE6do_putES4_RNS_8ios_baseEwl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IlEES4_S4_RNS_8ios_baseEwT_PKc(m, l0, l1, l2, l3, l4, int32(8578850))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNKSt3__28messagesIwE6do_getEliiRKNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm(m, l0, v18, v19)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE13__get_weekdayERiRS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v8 = F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m, l2, l3, l4, l5, int32(1))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		if int32(6) < v8 {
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
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE9__get_dayERiRS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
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
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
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
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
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
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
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
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v195 int32
	_ = v195
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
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
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v22 = F__ZNSt3__26localeC1ERKS0_(m, v18, l3+int32(28))
	mBase = m.M
	goto L1
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = int32(27462528)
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
	v28 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27462528), int32(0), 4)))))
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
	F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462528), v18+int32(8), int32(6967))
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
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462532, 0, 4)))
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
		v354 = l1
		v355 = l2
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if v354 == int32(0) {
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
	v354 = v109
	v355 = v347
	goto L19
L23:
	;
	if v78 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L24:
	;
	v108 = int32(1)
	v109 = int32(0)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 4)))
	if v96 == v97 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v106 = base.B2i32(v104 == int32(-1))
	if v104 == int32(-1) {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 36, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32) int32)(m, v77)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L16
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v104 = v103
	goto L27
L31:
	;
	v104 = v101
	goto L27
L32:
	;
	v107 = int32(0)
	goto L34
L33:
	;
	v107 = v77
	goto L34
L34:
	;
	v108 = v106
	v109 = v107
	goto L23
L35:
	;
	goto L22
L36:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 52, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32, int32, int32) int32)(m, v56, v133, int32(0))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L16
	} else {
		goto L51
	}
L37:
	;
	v112 = int32(0)
	if v108 == v112 {
		v131 = v112
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
	if v116 == v117 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v347 = v112
	goto L35
L41:
	;
	v126 = base.B2i32(v124 == int32(-1))
	if v124 == int32(-1) {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 36, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32) int32)(m, v78)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L16
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v124 = v123
	goto L41
L45:
	;
	v124 = v121
	goto L41
L46:
	;
	v127 = int32(0)
	goto L48
L47:
	;
	v127 = v78
	goto L48
L48:
	;
	if v108^v126 == int32(0) {
		v347 = v127
		goto L35
	} else {
		goto L49
	}
L49:
	;
	v131 = v127
	goto L36
L50:
	;
	if v334 == l7 {
		v354 = v329
		v355 = v330
		goto L19
	} else {
		goto L128
	}
L51:
	;
	if v137 == int32(37) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v142 = v82 + int32(4)
	if v142 == l7 {
		v347 = v131
		goto L35
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 12, 4)))
	v183 = m.T0[v182].(func(*base.Module, int32, int32, int32) int32)(m, v56, int32(1), v180)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L16
	} else {
		goto L64
	}
L55:
	;
	v144 = int32(0)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 52, 4)))
	v149 = m.T0[v148].(func(*base.Module, int32, int32, int32) int32)(m, v56, v145, v144)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L16
	} else {
		goto L58
	}
L56:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 36, 4)))
	v177 = m.T0[v176].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, v109, v131, l3, l4, l5, v171, v169)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L16
	} else {
		goto L63
	}
L57:
	;
	v160 = v82 + int32(8)
	if v160 == l7 {
		v347 = v131
		goto L35
	} else {
		goto L61
	}
L58:
	;
	if v149 == int32(69) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	if v149&int32(255) == int32(48) {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v169 = v144
	v170 = int32(4)
	v171 = v149
	goto L56
L61:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 52, 4)))
	v167 = m.T0[v166].(func(*base.Module, int32, int32, int32) int32)(m, v56, v163, int32(0))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L16
	} else {
		goto L62
	}
L62:
	;
	v169 = v149
	v170 = int32(8)
	v171 = v167
	goto L56
L63:
	;
	v329 = v177
	v330 = v131
	v334 = v82 + v170 + int32(4)
	goto L50
L64:
	;
	if v183 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v195 = v82 + int32(4)
	goto L68
L66:
	;
	goto L67
L67:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 4)))
	if v293 == v294 {
		goto L115
	} else {
		goto L116
	}
L68:
	;
	if l7 != v195 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v213 = v109
	v214 = v131
	goto L75
L70:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 12, 4)))
	v209 = m.T0[v208].(func(*base.Module, int32, int32, int32) int32)(m, v56, int32(1), v206)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L16
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	goto L69
L73:
	;
	if v209 != 0 {
		v195 = v195 + int32(4)
		goto L68
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	if v213 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	if v214 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L78:
	;
	v244 = int32(1)
	v245 = int32(0)
	goto L77
L79:
	;
	goto L80
L80:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 16, 4)))
	if v232 == v233 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v242 = base.B2i32(v240 == int32(-1))
	if v240 == int32(-1) {
		goto L86
	} else {
		goto L87
	}
L82:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 36, 4)))
	v237 = m.T0[v236].(func(*base.Module, int32) int32)(m, v213)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L16
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v240 = v239
	goto L81
L85:
	;
	v240 = v237
	goto L81
L86:
	;
	v243 = int32(0)
	goto L88
L87:
	;
	v243 = v213
	goto L88
L88:
	;
	v244 = v242
	v245 = v243
	goto L77
L89:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 16, 4)))
	if v268 == v269 {
		goto L104
	} else {
		goto L105
	}
L90:
	;
	v248 = int32(0)
	if v244 == v248 {
		v265 = v248
		goto L89
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 4)))
	if v252 == v253 {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	v329 = v245
	v330 = v248
	v334 = v195
	goto L50
L94:
	;
	v262 = base.B2i32(v260 == int32(-1))
	if v260 == int32(-1) {
		goto L99
	} else {
		goto L100
	}
L95:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 36, 4)))
	v257 = m.T0[v256].(func(*base.Module, int32) int32)(m, v214)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L16
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	v260 = v259
	goto L94
L98:
	;
	v260 = v257
	goto L94
L99:
	;
	v263 = int32(0)
	goto L101
L100:
	;
	v263 = v214
	goto L101
L101:
	;
	if v244 == v262 {
		v329 = v245
		v330 = v263
		v334 = v195
		goto L50
	} else {
		goto L102
	}
L102:
	;
	v265 = v263
	goto L89
L103:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 12, 4)))
	v279 = m.T0[v278].(func(*base.Module, int32, int32, int32) int32)(m, v56, int32(1), v276)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L16
	} else {
		goto L108
	}
L104:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 36, 4)))
	v273 = m.T0[v272].(func(*base.Module, int32) int32)(m, v245)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L16
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4)))
	v276 = v275
	goto L103
L107:
	;
	v276 = v273
	goto L103
L108:
	;
	if v279 == int32(0) {
		v329 = v245
		v330 = v265
		v334 = v195
		goto L50
	} else {
		goto L109
	}
L109:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 16, 4)))
	if v283 == v284 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 40, 4)))
	v288 = m.T0[v287].(func(*base.Module, int32) int32)(m, v245)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L16
	} else {
		goto L113
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4))) = v283 + int32(4)
	v213 = v245
	v214 = v265
	goto L75
L113:
	;
	v213 = v245
	v214 = v265
	goto L75
L114:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 28, 4)))
	v304 = m.T0[v303].(func(*base.Module, int32, int32) int32)(m, v56, v301)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L16
	} else {
		goto L119
	}
L115:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 36, 4)))
	v298 = m.T0[v297].(func(*base.Module, int32) int32)(m, v109)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L16
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	v301 = v300
	goto L114
L118:
	;
	v301 = v298
	goto L114
L119:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 28, 4)))
	v309 = m.T0[v308].(func(*base.Module, int32, int32) int32)(m, v56, v306)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L16
	} else {
		goto L120
	}
L120:
	;
	if v304 == v309 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 4)))
	if v312 == v313 {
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
	v329 = v109
	v330 = v131
	v334 = v82
	goto L50
L124:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 40, 4)))
	v317 = m.T0[v316].(func(*base.Module, int32) int32)(m, v109)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L16
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v321 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4))) = v312 + v321
	v329 = v109
	v330 = v131
	v334 = v82 + v321
	goto L50
L127:
	;
	v329 = v109
	v330 = v131
	v334 = v82 + int32(4)
	goto L50
L128:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v344 == int32(0) {
		v77 = v329
		v78 = v330
		v82 = v334
		goto L21
	} else {
		goto L129
	}
L129:
	;
	v354 = v329
	v355 = v330
	goto L19
L130:
	;
	if v355 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L131:
	;
	v384 = int32(1)
	v385 = int32(0)
	goto L130
L132:
	;
	goto L133
L133:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 12, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 16, 4)))
	if v372 == v373 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v382 = base.B2i32(v380 == int32(-1))
	if v380 == int32(-1) {
		goto L139
	} else {
		goto L140
	}
L135:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 36, 4)))
	v377 = m.T0[v376].(func(*base.Module, int32) int32)(m, v354)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L16
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
	v380 = v379
	goto L134
L138:
	;
	v380 = v377
	goto L134
L139:
	;
	v383 = int32(0)
	goto L141
L140:
	;
	v383 = v354
	goto L141
L141:
	;
	v384 = v382
	v385 = v383
	goto L130
L142:
	;
	m.G0 = v18 + int32(16)
	return v385
L143:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v401 | int32(2)
	goto L142
L144:
	;
	if v384 != 0 {
		goto L143
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 12, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 16, 4)))
	if v388 == v389 {
		goto L149
	} else {
		goto L150
	}
L147:
	;
	goto L142
L148:
	;
	if v384^base.B2i32(v396 == int32(-1)) != 0 {
		goto L142
	} else {
		goto L153
	}
L149:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 36, 4)))
	v393 = m.T0[v392].(func(*base.Module, int32) int32)(m, v355)
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L16
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
	v396 = v395
	goto L148
L152:
	;
	v396 = v393
	goto L148
L153:
	;
	goto L143
}

package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z40grouping_fields_in_the_in_subq_left_partP3THDP13st_select_lexP4ListI10Field_pairEP8st_order(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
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
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 444, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 452, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 448, 4))) = l1 + int32(444)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v23 == v5 {
		v112 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v112
L2:
	;
	v32 = v23
	v33 = v22
	goto L3
L3:
	;
	if l3 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v112 = int32(0)
	goto L1
L5:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	if v101 != 0 {
		v32 = v101
		v33 = v100
		goto L3
	} else {
		goto L22
	}
L6:
	;
	v42 = l3
	goto L7
L7:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v49 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))) = uint8(v49)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 13, 2))) = uint16(v49)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 88, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32, int32, int32) int32)(m, v48, v46, v12+int32(13))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 448, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = int32(0)
	v112 = int32(1)
	goto L1
L9:
	;
	goto L8
L10:
	;
	return int32(0)
L11:
	;
	if v57 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	goto L15
L13:
	;
	goto L14
L14:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v86 != 0 {
		v42 = v86
		goto L7
	} else {
		goto L21
	}
L15:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v63 = F_alloc_root(m, v61, int32(8))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v63 == int32(0) {
		goto L9
	} else {
		goto L20
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L10
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(18586424)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 448, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v63
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 448, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 448, 4))) = v79
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 452, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 452, 4))) = v81 + int32(1)
	goto L14
L21:
	;
	goto L5
L22:
	;
	goto L4
}
func F__Z42multi_delete_set_locks_and_link_aux_tablesP3LEX(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v55 int64
	_ = v55
	var v58 int64
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v115 int64
	_ = v115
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
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v163 int64
	_ = v163
	var v165 int64
	_ = v165
	var v168 int64
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int64
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v237 int32
	_ = v237
	v2 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4156, 4))) = v2
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3084, 4)))
	if v18 == v2 {
		v237 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(32)
	return v237
L2:
	;
	if v14 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(8773733)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v220
	F_my_error(m, int32(1109), int32(0), v11)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L23
	} else {
		goto L71
	}
L4:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v203
	F_my_error(m, int32(1066), int32(0), v11+int32(16))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L23
	} else {
		goto L70
	}
L5:
	;
	v24 = v18
	goto L8
L6:
	;
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4156, 4))) = int32(1)
	v215 = v18
	goto L3
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4156, 4))) = v29 + int32(1)
	v35 = int32(0)
	v36 = v14
	goto L10
L9:
	;
	v237 = int32(0)
	goto L1
L10:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 660, 1))))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 661, 1))))
	if v43 == int32(1) {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	if v182 == int32(0) {
		v215 = v24
		goto L3
	} else {
		goto L65
	}
L12:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v184 != 0 {
		v35 = v182
		v36 = v184
		goto L10
	} else {
		goto L64
	}
L13:
	;
	if v35 != 0 {
		goto L4
	} else {
		goto L63
	}
L14:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 8)))
	v165 = int64(32)
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 44, 8)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 108, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
	v176 = m.T0[v175].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v162, base.I32_wrap_i64(v163), base.I32_wrap_i64(int64(base.Ui64(v163)>>(uint(v165)%64))), base.I32_wrap_i64(v168), base.I32_wrap_i64(int64(base.Ui64(v168)>>(uint(v165)%64))), int32(0))
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L23
	} else {
		goto L61
	}
L15:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 8)))
	v112 = int64(32)
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 8)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 108, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v109, base.I32_wrap_i64(v110), base.I32_wrap_i64(int64(base.Ui64(v110)>>(uint(v112)%64))), base.I32_wrap_i64(v115), base.I32_wrap_i64(int64(base.Ui64(v115)>>(uint(v112)%64))), int32(0))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L23
	} else {
		goto L43
	}
L16:
	;
	if v42&int32(1) != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	if v42&int32(1) != 0 {
		goto L14
	} else {
		goto L42
	}
L19:
	;
	v182 = v35
	goto L12
L20:
	;
	goto L21
L21:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 661, 1))))
	if v48 != int32(1) {
		goto L15
	} else {
		goto L22
	}
L22:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 8)))
	v55 = int64(32)
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 8)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 108, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v52, base.I32_wrap_i64(v53), base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(v55)%64))), base.I32_wrap_i64(v58), base.I32_wrap_i64(int64(base.Ui64(v58)>>(uint(v55)%64))), int32(0))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return int32(0)
L24:
	;
	if v66 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v182 = v35
	goto L12
L26:
	;
	goto L27
L27:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4)))
	if v70 != v71 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v182 = v35
	goto L12
L29:
	;
	goto L30
L30:
	;
	if v70 == int32(0) {
		goto L13
	} else {
		goto L31
	}
L31:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
	v77 = int32(0)
	if v70 == v77 {
		v101 = v77
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v101 == int32(0) {
		goto L13
	} else {
		goto L41
	}
L33:
	;
	goto L32
L34:
	;
	v82 = v75
	v83 = v76
	v84 = v70
	goto L35
L35:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	if v88 == v89 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v101 = v88 - v89
	goto L33
L37:
	;
	v91 = int32(1)
	v96 = v84 - v91
	if v96 != 0 {
		v82 = v82 + v91
		v83 = v83 + v91
		v84 = v96
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	v101 = v77
	goto L33
L41:
	;
	v182 = v35
	goto L12
L42:
	;
	goto L15
L43:
	;
	if v123 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v182 = v35
	goto L12
L45:
	;
	goto L46
L46:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4)))
	if v125 != v126 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v182 = v35
	goto L12
L48:
	;
	goto L49
L49:
	;
	if v125 == int32(0) {
		goto L13
	} else {
		goto L50
	}
L50:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
	v132 = int32(0)
	if v125 == v132 {
		v156 = v132
		goto L52
	} else {
		goto L53
	}
L51:
	;
	if v156 == int32(0) {
		goto L13
	} else {
		goto L60
	}
L52:
	;
	goto L51
L53:
	;
	v137 = v130
	v138 = v131
	v139 = v125
	goto L54
L54:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))))
	if v143 == v144 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v156 = v143 - v144
	goto L52
L56:
	;
	v146 = int32(1)
	v151 = v139 - v146
	if v151 != 0 {
		v137 = v137 + v146
		v138 = v138 + v146
		v139 = v151
		goto L54
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	goto L55
L59:
	;
	v156 = v132
	goto L52
L60:
	;
	v182 = v35
	goto L12
L61:
	;
	if v176 == int32(0) {
		goto L13
	} else {
		goto L62
	}
L62:
	;
	v182 = v35
	goto L12
L63:
	;
	v182 = v36
	goto L12
L64:
	;
	goto L11
L65:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 180, 4)))
	if v187 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 28, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 8))) = v190
	goto L68
L67:
	;
	goto L68
L68:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 578, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 578, 1))) = uint8(v192)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 756, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 556, 4))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 4))) = v182
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v199 != 0 {
		v24 = v199
		goto L8
	} else {
		goto L69
	}
L69:
	;
	goto L9
L70:
	;
	v237 = int32(1)
	goto L1
L71:
	;
	v237 = int32(1)
	goto L1
}

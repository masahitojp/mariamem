package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11sp_pcontext26retrieve_field_definitionsEP3THDP4ListI16Spvar_definitionE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	v4 = int32(0)
	v9 = m.G0
	v11 = F__Z19check_stack_overrunP3THDlPh(m, l1, int32(16000))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(1)
L4:
	;
	goto L5
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v17 != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	return v184
L7:
	;
	v163 = v142
	v164 = v142 << (uint(int32(2)) % 32)
	goto L50
L8:
	;
	v184 = int32(0)
	goto L6
L9:
	;
	v21 = v4
	v22 = v4
	goto L12
L10:
	;
	v142 = v4
	goto L11
L11:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	if base.Ui32(v142) < base.Ui32(v147) {
		goto L7
	} else {
		goto L49
	}
L12:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	if base.Ui32(v26) <= base.Ui32(v21) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v142 = v134
	goto L11
L14:
	;
	v34 = v22
	v35 = v22 << (uint(int32(2)) % 32)
	goto L17
L15:
	;
	goto L16
L16:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v80 = int32(2)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v22<<(uint(v80)%32))), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v21<<(uint(v80)%32))), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 44, 4)))
	if base.Ui32(v84) < base.Ui32(v90) {
		goto L32
	} else {
		goto L33
	}
L17:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v35)), 0, 4)))
	goto L19
L18:
	;
	goto L8
L19:
	;
	v41 = m.G1
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(372))), 0, 4)))
	goto L22
L20:
	;
	if v46 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L1
	} else {
		goto L24
	}
L22:
	;
	v46 = F_thd_alloc(m, v44, int32(8))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	goto L20
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	v76 = v34 + int32(1)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(v76) < base.Ui32(v77) {
		v34 = v76
		v35 = v35 + int32(4)
		goto L17
	} else {
		goto L29
	}
L26:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(0)
	goto L25
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v40 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(18584248)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v46
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v67
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v69 + int32(1)
	goto L25
L29:
	;
	goto L18
L30:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(v135) < base.Ui32(v137) {
		v21 = v134
		v22 = v135
		goto L12
	} else {
		goto L48
	}
L31:
	;
	if v97 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L32:
	;
	goto L35
L33:
	;
	goto L34
L34:
	;
	v105 = F__ZNK11sp_pcontext26retrieve_field_definitionsEP3THDP4ListI16Spvar_definitionE(m, v89, l1, l2)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L1
	} else {
		goto L41
	}
L35:
	;
	v92 = m.G1
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(372))), 0, 4)))
	goto L38
L37:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L1
	} else {
		goto L40
	}
L38:
	;
	v97 = F_thd_alloc(m, v95, int32(8))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	goto L31
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	if v105 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	return int32(1)
L43:
	;
	goto L44
L44:
	;
	v134 = v21 + int32(1)
	v135 = v22
	goto L30
L45:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = int32(0)
	v134 = v21
	v135 = v22 + int32(1)
	goto L30
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v83 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = int32(18584248)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = v97
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v126
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v129 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v128 + v129
	v134 = v21
	v135 = v22 + v129
	goto L30
L48:
	;
	goto L13
L49:
	;
	goto L8
L50:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v164)), 0, 4)))
	v171 = F__ZNK11sp_pcontext26retrieve_field_definitionsEP3THDP4ListI16Spvar_definitionE(m, v170, l1, l2)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L1
	} else {
		goto L52
	}
L51:
	;
	v184 = v171
	goto L6
L52:
	;
	if v171 != 0 {
		v184 = v171
		goto L6
	} else {
		goto L53
	}
L53:
	;
	v176 = v163 + int32(1)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	if base.Ui32(v176) < base.Ui32(v177) {
		v163 = v176
		v164 = v164 + int32(4)
		goto L50
	} else {
		goto L54
	}
L54:
	;
	goto L51
}
func F__ZNK11sp_pcontext37find_declared_or_predefined_conditionEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v86 int64
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int64
	_ = v102
	var v104 int64
	_ = v104
	var v107 int64
	_ = v107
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
	var v123 int64
	_ = v123
	var v125 int64
	_ = v125
	var v128 int64
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int64
	_ = v144
	var v146 int64
	_ = v146
	var v149 int64
	_ = v149
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int64
	_ = v164
	var v166 int64
	_ = v166
	var v169 int64
	_ = v169
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	v8 = l0
	goto L2
L1:
	;
	return v190
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 120, 4)))
	if v15 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v71 = int32(0)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1881, 1))))
	if v72&int32(2) == v71 {
		v190 = v71
		goto L1
	} else {
		goto L17
	}
L4:
	;
	goto L3
L5:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
	if v63 != 0 {
		v8 = v63
		goto L2
	} else {
		goto L16
	}
L6:
	;
	v26 = v15<<(uint(int32(2))%32) - int32(4)
	v27 = v15
	goto L7
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v26)), 0, 4)))
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
	v35 = int64(32)
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v33), base.I32_wrap_i64(int64(base.Ui64(v33)>>(uint(v35)%64))), base.I32_wrap_i64(v38), base.I32_wrap_i64(int64(base.Ui64(v38)>>(uint(v35)%64))), int32(0))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	if v55 != 0 {
		v190 = v55
		goto L1
	} else {
		goto L15
	}
L9:
	;
	return int32(0)
L10:
	;
	if v47 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v54 = v27 - int32(1)
	if v54 != 0 {
		v26 = v26 - int32(4)
		v27 = v54
		goto L7
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	goto L8
L14:
	;
	goto L5
L15:
	;
	goto L4
L16:
	;
	goto L4
L17:
	;
	v77 = int32(0)
	v78 = int32(27471248)
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471248, 0, 8)))
	v83 = int64(32)
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	v95 = m.T0[v94].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v81), base.I32_wrap_i64(int64(base.Ui64(v81)>>(uint(v83)%64))), base.I32_wrap_i64(v86), base.I32_wrap_i64(int64(base.Ui64(v86)>>(uint(v83)%64))), v77)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L9
	} else {
		goto L20
	}
L18:
	;
	v190 = v184
	goto L1
L19:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 8, 4)))
	v184 = v183
	goto L18
L20:
	;
	if v95 == int32(0) {
		v182 = v78
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v99 = int32(27471260)
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471260, 0, 8)))
	v104 = int64(32)
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v102), base.I32_wrap_i64(int64(base.Ui64(v102)>>(uint(v104)%64))), base.I32_wrap_i64(v107), base.I32_wrap_i64(int64(base.Ui64(v107)>>(uint(v104)%64))), int32(0))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L9
	} else {
		goto L22
	}
L22:
	;
	if v116 == int32(0) {
		v182 = v99
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v120 = int32(27471272)
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471272, 0, 8)))
	v125 = int64(32)
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v123), base.I32_wrap_i64(int64(base.Ui64(v123)>>(uint(v125)%64))), base.I32_wrap_i64(v128), base.I32_wrap_i64(int64(base.Ui64(v128)>>(uint(v125)%64))), int32(0))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L9
	} else {
		goto L24
	}
L24:
	;
	if v137 == int32(0) {
		v182 = v120
		goto L19
	} else {
		goto L25
	}
L25:
	;
	v141 = int32(27471284)
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471284, 0, 8)))
	v146 = int64(32)
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	v158 = m.T0[v157].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v144), base.I32_wrap_i64(int64(base.Ui64(v144)>>(uint(v146)%64))), base.I32_wrap_i64(v149), base.I32_wrap_i64(int64(base.Ui64(v149)>>(uint(v146)%64))), int32(0))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L9
	} else {
		goto L26
	}
L26:
	;
	if v158 == int32(0) {
		v182 = v141
		goto L19
	} else {
		goto L27
	}
L27:
	;
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471296, 0, 8)))
	v166 = int64(32)
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4)))
	v178 = m.T0[v177].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v164), base.I32_wrap_i64(int64(base.Ui64(v164)>>(uint(v166)%64))), base.I32_wrap_i64(v169), base.I32_wrap_i64(int64(base.Ui64(v169)>>(uint(v166)%64))), int32(0))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L9
	} else {
		goto L28
	}
L28:
	;
	if v178 != 0 {
		v184 = v77
		goto L18
	} else {
		goto L29
	}
L29:
	;
	v182 = int32(27471296)
	goto L19
}

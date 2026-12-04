package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10Sp_handler22empty_body_lex_cstringEy(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18561464, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v5
	return
}
func F__ZNK10Sp_handler30sp_load_for_information_schemaEP3THDP5TABLERK25st_mysql_const_lex_stringS6_S6_S6_yPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v65 int32
	_ = v65
	var v67 int64
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v106 int32
	_ = v106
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
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	v10 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(4912)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4888, 4))) = int32(18521900)
	v20, v20__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(4892), v20, v20__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4908, 2))) = uint16(v10)
	base.Simd_p_fx953(m, v16)
	goto L3
L1:
	;
	m.G0 = v16 + int32(4912)
	return v196
L2:
	;
	v178 = F__ZN3LEXD2Ev(m, v89)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L44
	} else {
		goto L46
	}
L3:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 52, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		v153 = v10
		goto L5
	} else {
		goto L6
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v86
	v177 = v131
	goto L2
L5:
	;
	v156 = int32(m.ExcTag)
	v157 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	if v153&int32(1) != 0 {
		goto L37
	} else {
		goto L38
	}
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v50 == int32(0) {
		v196 = v10
		goto L1
	} else {
		goto L12
	}
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	F_lex_string_casedn_root(m, v16+int32(48), v38, v39, v40)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		v153 = v10
		goto L5
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4864, 8))) = v47
	v50 = base.I32_wrap_i64(v47)
	goto L7
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4864, 4))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4868, 4))) = v45
	v50 = v43
	goto L7
L12:
	;
	v56 = F__ZN12Lex_ident_db10check_nameERK25st_mysql_const_lex_string(m, v16+int32(4864))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		v153 = v10
		goto L5
	} else {
		goto L13
	}
L13:
	;
	if v56 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4864, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v58
	F_my_error(m, int32(1458), int32(0), v16)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		v153 = v10
		goto L5
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 1))) = uint8(v65)
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4864, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4844, 8))) = v67
	v69 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4860, 1))) = uint8(v69)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4852, 8))) = v64
	v74 = F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m, v32, v16+int32(4844))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		v153 = v10
		goto L5
	} else {
		goto L19
	}
L17:
	;
	v196 = v10
	goto L1
L18:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v89 = F__ZN3LEXC2Ev(m, v16+int32(48))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		v153 = v10
		goto L5
	} else {
		goto L26
	}
L19:
	;
	if v74 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v79 = v74
	goto L22
L21:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561400, 0, 4)))
	if base.Ui32(v82) < base.Ui32(v84) {
		goto L18
	} else {
		goto L25
	}
L22:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 72, 4)))
	if v81 != 0 {
		v79 = v81
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 452, 4)))
	goto L21
L24:
	;
	goto L23
L25:
	;
	v196 = v74
	goto L1
L26:
	;
	goto L27
L27:
	;
	v93 = F__ZN27Stored_routine_creation_ctx12load_from_dbEP3THDPK23Database_qualified_nameP5TABLE(m, l1, v16+int32(4844), l2)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		v142 = v10
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L4
L29:
	;
	v143 = int32(m.ExcTag)
	v144 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v147 = F__ZN3LEXD2Ev(m, v89)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		v153 = v142
		goto L5
	} else {
		goto L36
	}
L30:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4888, 4))) = v95
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 40, 4)))
	m.T0[v100].(func(*base.Module, int32, int32, int64))(m, v16+int32(40), l0, l7)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		v142 = v10
		goto L29
	} else {
		goto L31
	}
L31:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8))) = int64(0)
	v105, v105__h = 0x0, 0x0
	v106 = int32(16)
	base.Simd_p_v128_store(m, v16, v106, v105, v105__h)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 80, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int64) int32)(m, l0, l1, v16+int32(4888), v16+int32(4844), v16+int32(4852), l5, l6, v16+int32(40), v16+v106, v16+int32(4872), int32(0), l7)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		v142 = v10
		goto L29
	} else {
		goto L32
	}
L32:
	;
	if v123 != 0 {
		v177 = v10
		goto L2
	} else {
		goto L33
	}
L33:
	;
	v125 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 2320, 4))) = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v89
	v131 = F__ZL10sp_compileP3THDP6StringyP10sp_packageP27Stored_program_creation_ctx(m, l1, v16+int32(4888), l7, v125, v93)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		v142 = v10
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v133 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 1))) = uint8(v133)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4396, 4))) = int32(0)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	F__Z7lex_endP3LEX(m, v138)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		v142 = v131
		goto L29
	} else {
		goto L35
	}
L35:
	;
	goto L28
L36:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4908, 1))))
	{
		m.ExcTag = uint32(v143)
		m.ExcVals[0] = uint64(v144)
		m.ExcPending = 1
	}
	v153 = v149
	goto L5
L37:
	;
	v162 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4908, 1))) = uint8(v162)
	goto L40
L38:
	;
	goto L39
L39:
	;
	{
		m.ExcTag = uint32(v156)
		m.ExcVals[0] = uint64(v157)
		m.ExcPending = 1
	}
	goto L44
L40:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4892, 4)))
	F_my_free(m, v164)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L39
L42:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	return int32(0)
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L46:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4908, 1))))
	if v180 != int32(1) {
		v196 = v177
		goto L1
	} else {
		goto L47
	}
L47:
	;
	v183 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4908, 1))) = uint8(v183)
	goto L48
L48:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4892, 4)))
	F_my_free(m, v185)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v196 = v177
	goto L1
L50:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L44
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}

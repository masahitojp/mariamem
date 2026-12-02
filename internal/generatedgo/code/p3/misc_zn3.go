package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN30Create_func_geometry_from_text13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v88 int64
	_ = v88
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int64
	_ = v118
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l3 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v201
L2:
	;
	if v30 != 0 {
		goto L30
	} else {
		goto L31
	}
L3:
	;
	v47 = int32(0)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v48 == int32(18584248) {
		goto L18
	} else {
		goto L19
	}
L4:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v40
	v42 = int32(0)
	F_my_error(m, int32(1582), v42, v9)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L14
	} else {
		goto L16
	}
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	switch v13 - int32(1) {
	case 0:
		goto L6
	case 1:
		goto L3
	default:
		goto L4
	}
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v16 == int32(18584248) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v27 = int32(0)
	goto L9
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v27 = v25
	goto L9
L9:
	;
	goto L10
L10:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v30 = F_alloc_root(m, v28, int32(128))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L2
L14:
	;
	return int32(0)
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	v201 = v42
	goto L1
L17:
	;
	goto L22
L18:
	;
	v65 = v47
	v67 = int32(0)
	goto L17
L19:
	;
	goto L20
L20:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	if v52 == int32(18584248) {
		v65 = v47
		v67 = v56
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	v65 = v64
	v67 = v56
	goto L17
L22:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v70 = F_alloc_root(m, v68, int32(128))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v70 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L14
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	v201 = int32(0)
	goto L1
L28:
	;
	goto L29
L29:
	;
	v81 = F__ZN4ItemC2EP3THD(m, v70, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 80, 4))) = int32(0)
	v86 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 112, 1))) = uint8(v86)
	v88 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 104, 8))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 92, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 88, 4))) = v67
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 120, 8))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 84, 4))) = v81 + int32(88)
	v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 2))))
	v101 = v99 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 2))) = uint16(v101)
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 70, 2))))
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
	v105 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 2))) = uint16(v105)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(16438188)
	v109 = v104 | v103
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 70, 2))) = uint16(v109)
	v201 = v81
	goto L1
L30:
	;
	v111 = F__ZN4ItemC2EP3THD(m, v30, l1)
	mBase = m.M
	v112 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 96, 4))) = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 112, 1))) = uint8(v112)
	v118 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 104, 8))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 88, 4))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 120, 8))) = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 84, 4))) = v111 + int32(88)
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 68, 2))))
	v130 = v128 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 68, 2))) = uint16(v130)
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
	v133 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 2))) = uint16(v133)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 70, 2))) = uint16(v132)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = int32(16438188)
	goto L32
L31:
	;
	goto L32
L32:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4058, 4))) = v141 & int32(-2049)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 2320, 4)))
	if v145 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 132, 4)))
	if v192 == int32(0) {
		v201 = v30
		goto L1
	} else {
		goto L44
	}
L34:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4)))
	if v148 == int32(0) {
		v179 = v145
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 40, 1))))
	v184 = v182 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 40, 1))) = uint8(v184)
	goto L33
L36:
	;
	v152 = v140 + int32(120)
	if v148 == v152 {
		v179 = v145
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v155 = v148
	v157 = v145
	goto L38
L38:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 40, 1))))
	v161 = int32(2)
	v162 = v160 | v161
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 40, 1))) = uint8(v162)
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 40, 1))))
	v166 = v164 | v161
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 40, 1))) = uint8(v166)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4)))
	goto L40
L39:
	;
	v179 = v169
	goto L35
L40:
	;
	if v169 == int32(0) {
		goto L33
	} else {
		goto L41
	}
L41:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 4)))
	if v172 == int32(0) {
		v179 = v169
		goto L35
	} else {
		goto L42
	}
L42:
	;
	if v152 != v172 {
		v155 = v172
		v157 = v169
		goto L38
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 40, 1))))
	v197 = v195 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 40, 1))) = uint8(v197)
	v201 = v30
	goto L1
}
func F__ZN30Json_schema_pattern_propertiesD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16746600)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v9 == int32(18584248) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = v12
	v16 = v9
	goto L4
L4:
	;
	goto L6
L5:
	;
	goto L1
L6:
	;
	F__ZN21Regexp_processor_pcre7cleanupEv(m, v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 124, 4))) = int32(0)
	F__ZN21Regexp_processor_pcreD2Ev(m, v15)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L12
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	if v31 != 0 {
		v15 = v31
		v16 = v30
		goto L4
	} else {
		goto L13
	}
L13:
	;
	goto L5
}
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v43 int32
	_ = v43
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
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
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	v5 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	if l3 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v154
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(18767492)
	v154 = int32(1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v22)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v25
	if l3 == int32(1) {
		v154 = v5
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v43 = l2 + int32(4)
	v46 = v5
	v47 = l3 - int32(1)
	goto L10
L8:
	;
	v95 = int32(0)
	if v76&int32(1) == v95 {
		v154 = v95
		goto L1
	} else {
		goto L23
	}
L9:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v84
	F_my_error(m, int32(4078), int32(0), v15)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L5
	} else {
		goto L22
	}
L10:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 92, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v49)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L5
	} else {
		goto L12
	}
L11:
	;
	goto L8
L12:
	;
	v54 = int32(18767492)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v60 = int32(18767684)
	v65 = base.B2i32(v52 != v54) & base.B2i32(v56 != v54) & (base.B2i32(v52 == v60) ^ base.B2i32(v56 == v60))
	if v65 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v66 = int32(18767576)
	goto L15
L14:
	;
	v66 = v52
	goto L15
L15:
	;
	v67 = v65 | v46
	if v56 != int32(18767684) {
		v75 = v66
		v76 = v67
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v77 = F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler(m, l0, v75)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L5
	} else {
		goto L19
	}
L17:
	;
	if v65 == int32(0) {
		v75 = v66
		v76 = v67
		goto L16
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(18767576)
	v75 = v52
	v76 = int32(1)
	goto L16
L19:
	;
	if v77 != 0 {
		goto L9
	} else {
		goto L20
	}
L20:
	;
	v82 = v47 - int32(1)
	if v82 != 0 {
		v43 = v43 + int32(4)
		v46 = v76
		v47 = v82
		goto L10
	} else {
		goto L21
	}
L21:
	;
	goto L11
L22:
	;
	v154 = int32(1)
	goto L1
L23:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v100 != int32(18767576) {
		v154 = v95
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 104, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, v107)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v116 = l2 + int32(4)
	v117 = l3 - int32(1)
	v120 = v110
	goto L26
L26:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 104, 4)))
	v127 = m.T0[v126].(func(*base.Module, int32) int32)(m, v124)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L5
	} else {
		goto L28
	}
L27:
	;
	if base.Ui32(v136) < base.Ui32(int32(12)) {
		goto L34
	} else {
		goto L35
	}
L28:
	;
	if base.Ui32(v120) < base.Ui32(v127) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 104, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32) int32)(m, v130)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L5
	} else {
		goto L32
	}
L30:
	;
	v136 = v120
	goto L31
L31:
	;
	v140 = v117 - int32(1)
	if v140 != 0 {
		v116 = v116 + int32(4)
		v117 = v140
		v120 = v136
		goto L26
	} else {
		goto L33
	}
L32:
	;
	v136 = v133
	goto L31
L33:
	;
	goto L27
L34:
	;
	v145 = int32(18767540)
	goto L36
L35:
	;
	v145 = int32(18767576)
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v145
	v154 = v95
	goto L1
}
func F__ZN31Multiupdate_prelocking_strategy10handle_endEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int64
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v59 int32
	_ = v59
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
	var v82 int64
	_ = v82
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v105 int32
	_ = v105
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192, v192__h uint64
	_, _ = v192, v192__h
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v209 int64
	_ = v209
	var v211 int64
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v244 int64
	_ = v244
	var v246 int64
	_ = v246
	var v248 int64
	_ = v248
	var v250 int32
	_ = v250
	var v252 int64
	_ = v252
	var v254 int64
	_ = v254
	var v256 int64
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int64
	_ = v276
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v343 int32
	_ = v343
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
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
	var v368 int32
	_ = v368
	var v369 int64
	_ = v369
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v392 int32
	_ = v392
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v417 int64
	_ = v417
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v488 int32
	_ = v488
	var v515 int32
	_ = v515
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v559 int64
	_ = v559
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int64
	_ = v566
	var v567 int32
	_ = v567
	var v568 int64
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v589 int64
	_ = v589
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v621 int32
	_ = v621
	var v631 int32
	_ = v631
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int64
	_ = v640
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v671 int32
	_ = v671
	var v682 int32
	_ = v682
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v695 int64
	_ = v695
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v752 int64
	_ = v752
	var v756 int32
	_ = v756
	var v758 int64
	_ = v758
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v765 int64
	_ = v765
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v813 int32
	_ = v813
	var v819 int32
	_ = v819
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v826 int64
	_ = v826
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v880 int32
	_ = v880
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v901 int32
	_ = v901
	var v914 int32
	_ = v914
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v939 int32
	_ = v939
	var v950 int32
	_ = v950
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v960 int64
	_ = v960
	var v964 int32
	_ = v964
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v982 int32
	_ = v982
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1018 int32
	_ = v1018
	var v1021 int32
	_ = v1021
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1032 int32
	_ = v1032
	var v1034 int32
	_ = v1034
	var v1038 int32
	_ = v1038
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1063 int32
	_ = v1063
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1077 int32
	_ = v1077
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1085 int32
	_ = v1085
	var v1088 int32
	_ = v1088
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1119 int32
	_ = v1119
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1149 int32
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1156 int32
	_ = v1156
	var v1160 int32
	_ = v1160
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1175 int64
	_ = v1175
	var v1181 int32
	_ = v1181
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1186 int64
	_ = v1186
	var v1190 int32
	_ = v1190
	var v1192 int32
	_ = v1192
	var v1193 int64
	_ = v1193
	var v1194 int64
	_ = v1194
	var v1196 int64
	_ = v1196
	var v1199 int32
	_ = v1199
	var v1200 int64
	_ = v1200
	var v1218 int32
	_ = v1218
	var v1226 int32
	_ = v1226
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1251 int32
	_ = v1251
	var v1253 int32
	_ = v1253
	var v1256 int32
	_ = v1256
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1265 int32
	_ = v1265
	var v1270 int32
	_ = v1270
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1278 int64
	_ = v1278
	var v1282 int32
	_ = v1282
	var v1286 int32
	_ = v1286
	var v1291 int32
	_ = v1291
	var v1293 int32
	_ = v1293
	var v1305 int32
	_ = v1305
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1315 int32
	_ = v1315
	var v1318 int32
	_ = v1318
	var v1323 int32
	_ = v1323
	v19 = int64(0)
	v24 = m.G0
	v26 = v24 + int32(-64)
	m.G0 = v26
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v28 != 0 {
		v1323 = int32(0)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v26 - int32(-64)
	return v1323
L2:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4)))
	v32 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v32)
	v36 = F__Z20mysql_handle_derivedP3LEXj(m, v29, v32)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v36 != 0 {
		v1323 = v32
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v41 = F__Z20mysql_handle_derivedP3LEXj(m, v29, int32(16))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v41 != 0 {
		v1323 = v32
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v44 = F__Z20mysql_handle_derivedP3LEXj(m, v29, int32(2))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	if v44 != 0 {
		v1323 = v32
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1240, 4)))
	if v46 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v68 = F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb(m, l1, v31+int32(44), v31+int32(232), v30, v31+int32(280), int32(0), int32(1))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L3
	} else {
		goto L14
	}
L11:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 481, 1))))
	if v49 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4))) = v52
	F_my_error(m, int32(1965), int32(0), v24+int32(-32))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v1323 = v32
	goto L1
L14:
	;
	if v68 != 0 {
		v1323 = v32
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1240, 4)))
	if v70 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v71 = F__ZN13st_select_lex18period_setup_condsEP3THDP10TABLE_LIST(m, v31, l1, v30)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L3
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 132, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 496, 4))) = v76 | int32(131072)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 8))) = int64(0)
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 8))) = v82
	v87 = v73 + int32(360)
	v89 = int32(0)
	v93 = F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m, l1, v24+int32(-40), v87, int32(3), v89, v89, v89, int32(10))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L3
	} else {
		goto L21
	}
L19:
	;
	if v71 != 0 {
		v1323 = v32
		goto L1
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 496, 4))) = v95 & int32(-131073)
	if v93 != 0 {
		v1323 = v32
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v105 = v30
	goto L23
L23:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 244, 4)))
	if v122 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v127 = m.G0
	v129 = v127 + int32(-64)
	m.G0 = v129
	if v122 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L25:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if v125 != 0 {
		v105 = v125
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
	goto L27
L29:
	;
	m.G0 = v129 - int32(-64)
	if v515 != 0 {
		v1323 = v32
		goto L1
	} else {
		goto L77
	}
L30:
	;
	v515 = int32(1)
	goto L29
L31:
	;
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v324&int32(2) == int32(0) {
		goto L56
	} else {
		goto L57
	}
L32:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
	if v134 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v143 = v134
	v151 = v133
	v152 = v133 + int32(4)
	goto L34
L34:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 712, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v143)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L3
	} else {
		goto L36
	}
L35:
	;
	goto L31
L36:
	;
	if v166 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 48, 4))) = v170
	F_my_error(m, int32(1348), int32(0), v127+int32(-16))
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L3
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L41
L40:
	;
	goto L30
L41:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v180 = F_alloc_root(m, v178, int32(176))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v180 != 0 {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	m.ExcPending = 0
	m.G0 = v129
	F__ZSt9terminatev(m)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L3
	} else {
		goto L45
	}
L44:
	;
	goto L42
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L46:
	;
	v188 = int32(0)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 20, 4))) = v189
	v191 = int32(4)
	base.Simd_p_fx113(m, v166, v180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))) = int32(16258368)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 28, 4))) = v197
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 32, 4))) = v199
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 36, 4))) = v201
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 44, 4))) = v188
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 40, 4))) = v203
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 48, 2))) = uint16(v188)
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 52, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 52, 8))) = v209
	v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 60, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 60, 8))) = v211
	v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 68, 2))))
	v215 = v213 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 68, 2))) = uint16(v215)
	v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 70, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 70, 2))) = uint16(v217)
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 72, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 72, 2))) = uint16(v219)
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 74, 1))))
	v222 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 75, 1))) = uint8(v222)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 74, 1))) = uint8(v221)
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 76, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 76, 1))) = uint8(v225)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 24, 4))) = v227
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))) = int32(16254416)
	v232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 68, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))) = int32(16277044)
	v235 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 68, 2))))
	v238 = v235 | v232&v191
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 68, 2))) = uint16(v238)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))) = int32(16259232)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 80, 4))) = v240
	v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 84, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 84, 8))) = v244
	v246 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 92, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 92, 8))) = v246
	v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 100, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 100, 8))) = v248
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 108, 4))) = v250
	v252 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 112, 8))) = v252
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 120, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 120, 8))) = v254
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 128, 8))) = v256
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 136, 4))) = v258
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 140, 4))) = v260
	v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 144, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 144, 2))) = uint16(v262)
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 146, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 146, 1))) = uint8(v264)
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 147, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 148, 4))) = int32(16264684)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))) = int32(16263796)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 147, 1))) = uint8(v266)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 152, 4))) = v272
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 156, 4))) = v274
	v276 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 160, 8))) = v276
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 168, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 172, 4))) = v188
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 168, 1))) = uint8(v278)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 16, 4))) = int32(2)
	v284 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 70, 2))))
	v286 = v284 | v191
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 70, 2))) = uint16(v286)
	goto L49
L47:
	;
	goto L48
L48:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 12, 4)))
	if v289 != int32(3) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L48
L50:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), v152, v292, v293)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L3
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = v180
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 4, 4)))
	if v300 != 0 {
		v143 = v300
		v151 = v297
		v152 = v297 + int32(4)
		goto L34
	} else {
		goto L54
	}
L53:
	;
	goto L52
L54:
	;
	goto L35
L55:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 20, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 36, 4))) = v480
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 32, 4))) = v479
	F_my_error(m, int32(4140), int32(0), v127+int32(-32))
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L3
	} else {
		goto L76
	}
L56:
	;
	v455 = int32(0)
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1240, 4)))
	if v456 == v455 {
		v515 = v455
		goto L29
	} else {
		goto L69
	}
L57:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 4, 4)))
	if v330 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v335 = v330
	v343 = v329
	goto L59
L59:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 712, 4)))
	v358 = m.T0[v357].(func(*base.Module, int32) int32)(m, v335)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L3
	} else {
		goto L61
	}
L60:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 4, 4)))
	if v378 == int32(0) {
		goto L56
	} else {
		goto L63
	}
L61:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 152, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 12, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 352, 4)))
	v363 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 100, 2))))
	v368 = v362 + int32(base.Ui32(v363)>>(uint(int32(3))%32))&int32(8184)
	v369 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 8))) = v369 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(v363))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 4, 4)))
	if v376 != 0 {
		v335 = v376
		v343 = v375
		goto L59
	} else {
		goto L62
	}
L62:
	;
	goto L60
L63:
	;
	v383 = v378
	v392 = v377
	goto L64
L64:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 712, 4)))
	v406 = m.T0[v405].(func(*base.Module, int32) int32)(m, v383)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L3
	} else {
		goto L66
	}
L65:
	;
	goto L56
L66:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 152, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 12, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 352, 4)))
	v411 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 100, 2))))
	v416 = v410 + int32(base.Ui32(v411)>>(uint(int32(3))%32))&int32(8184)
	v417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v417)>>(uint(base.I64_extend_i32_u(v411))%64)))&int32(1) != 0 {
		goto L55
	} else {
		goto L67
	}
L67:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8))) = int64(1)<<(uint(base.I64_extend_i32_u(v411&int32(63)))%64) | v417
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 4, 4)))
	if v431 != 0 {
		v383 = v431
		v392 = v430
		goto L64
	} else {
		goto L68
	}
L68:
	;
	goto L65
L69:
	;
	v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 481, 1))))
	if v459 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 16, 4))) = v460
	F_my_error(m, int32(1965), int32(0), v127+int32(-48))
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L3
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 4, 4)))
	if v469 != int32(72) {
		v515 = v455
		goto L29
	} else {
		goto L74
	}
L73:
	;
	goto L30
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(8643676)
	F_my_error(m, int32(1235), int32(0), v129)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L3
	} else {
		goto L75
	}
L75:
	;
	goto L30
L76:
	;
	goto L30
L77:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 4, 4)))
	if v540 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v547 = v540
	v549 = v539
	v559 = v19
	goto L81
L79:
	;
	v589 = v19
	goto L80
L80:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9976, 8))) = v589
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4))) = v595
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 4))) = v597
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 284, 4)))
	if v595 != 0 {
		goto L85
	} else {
		goto L86
	}
L81:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 240, 4)))
	v566 = m.T0[v565].(func(*base.Module, int32) int64)(m, v547)
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L3
	} else {
		goto L83
	}
L82:
	;
	v589 = v568
	goto L80
L83:
	;
	v568 = v566 | v559
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 4)))
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 4, 4)))
	if v570 != 0 {
		v547 = v570
		v549 = v569
		v559 = v568
		goto L81
	} else {
		goto L84
	}
L84:
	;
	goto L82
L85:
	;
	v602 = v599
	goto L87
L86:
	;
	v602 = v24 + int32(-20)
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = v602
	v604 = int32(0)
	v605 = m.G0
	v607 = v605 - int32(16)
	m.G0 = v607
	v610 = v24 + int32(-20)
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 4, 4)))
	if v612 == v604 {
		v914 = v604
		goto L88
	} else {
		goto L89
	}
L88:
	;
	m.G0 = v607 + int32(16)
	if v914 != 0 {
		v1323 = v32
		goto L1
	} else {
		goto L146
	}
L89:
	;
	v621 = v611
	v631 = v612
	goto L90
L90:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 96, 4)))
	if v638 != 0 {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 268, 4)))
	if v890 != 0 {
		goto L139
	} else {
		goto L140
	}
L92:
	;
	goto L91
L93:
	;
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 4)))
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 4, 4)))
	if v866 != 0 {
		v621 = v865
		v631 = v866
		goto L90
	} else {
		goto L138
	}
L94:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 148, 4)))
	v640 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 440, 8)))
	if v640&v589 == int64(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4)))
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 684, 4)))
	if v646 != int32(64) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 4, 4)))
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 8, 4)))
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 112, 4)))
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v646*int32(120))), 8, 4)))
	v660 = int32(base.Ui32(v655&int32(512)) >> (uint(int32(9)) % 32))
	goto L98
L97:
	;
	v660 = int32(0)
	goto L98
L98:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 660, 4)))
	if v660|v661 == int32(0) {
		goto L93
	} else {
		goto L99
	}
L99:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 4, 4)))
	if v666 == int32(0) {
		goto L93
	} else {
		goto L100
	}
L100:
	;
	if v660 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v671 = v645
	v682 = v666
	v688 = v665
	goto L104
L102:
	;
	goto L103
L103:
	;
	if v661 == int32(0) {
		goto L93
	} else {
		goto L125
	}
L104:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 96, 4)))
	if v692 != 0 {
		v775 = v671
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 4, 4)))
	if v797 != 0 {
		v671 = v775
		v682 = v797
		v688 = v796
		goto L104
	} else {
		goto L124
	}
L107:
	;
	if v682 == v631 {
		v775 = v671
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 148, 4)))
	v695 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 440, 8)))
	if v695&v589 == int64(0) {
		v775 = v671
		goto L106
	} else {
		goto L109
	}
L109:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 4)))
	if v671 != v699 {
		v775 = v671
		goto L106
	} else {
		goto L110
	}
L110:
	;
	if v661 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 340, 4)))
	v702 = F__Z22partition_key_modifiedP5TABLEPK9st_bitmap(m, v639, v701)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L3
	} else {
		goto L114
	}
L112:
	;
	v708 = v671
	goto L113
L113:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 112, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 684, 4)))
	v713 = v709 + v710*int32(120)
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 16, 4)))
	if v714 == int32(0) {
		v775 = v708
		goto L106
	} else {
		goto L118
	}
L114:
	;
	if v702 != 0 {
		v880 = v682
		goto L92
	} else {
		goto L115
	}
L115:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 340, 4)))
	v705 = F__Z22partition_key_modifiedP5TABLEPK9st_bitmap(m, v694, v704)
	mBase = m.M
	v706 = m.ExcPending
	if v706 != 0 {
		goto L3
	} else {
		goto L116
	}
L116:
	;
	if v705 != 0 {
		v880 = v682
		goto L92
	} else {
		goto L117
	}
L117:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4)))
	v708 = v707
	goto L113
L118:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 72, 4)))
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 340, 4)))
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4)))
	v733 = v714 * int32(28)
	v736 = v719 + int32(22)
	goto L119
L119:
	;
	v748 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 2))))
	v750 = v748 - int32(1)
	v752 = int64(1) << (uint(base.I64_extend_i32_u(v750)) % 64)
	v756 = int32(base.Ui32(v750)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v758 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723+v756)), 0, 8)))
	if v752&v758 != int64(0) {
		v880 = v682
		goto L92
	} else {
		goto L121
	}
L120:
	;
	v775 = v708
	goto L106
L121:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 340, 4)))
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 0, 4)))
	v765 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763+v756)), 0, 8)))
	if v765&v752 != int64(0) {
		v880 = v682
		goto L92
	} else {
		goto L122
	}
L122:
	;
	v769 = int32(28)
	v772 = v733 - v769
	if v772 != 0 {
		v733 = v772
		v736 = v736 + v769
		goto L119
	} else {
		goto L123
	}
L123:
	;
	goto L120
L124:
	;
	goto L93
L125:
	;
	v813 = v666
	v819 = v665
	goto L126
L126:
	;
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 96, 4)))
	if v823 != 0 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	goto L93
L128:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 4)))
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 4, 4)))
	if v841 != 0 {
		v813 = v841
		v819 = v840
		goto L126
	} else {
		goto L137
	}
L129:
	;
	if v813 == v631 {
		goto L128
	} else {
		goto L130
	}
L130:
	;
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 148, 4)))
	v826 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 440, 8)))
	if v826&v589 == int64(0) {
		goto L128
	} else {
		goto L131
	}
L131:
	;
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4)))
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 0, 4)))
	if v830 != v831 {
		goto L128
	} else {
		goto L132
	}
L132:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 340, 4)))
	v834 = F__Z22partition_key_modifiedP5TABLEPK9st_bitmap(m, v639, v833)
	mBase = m.M
	v835 = m.ExcPending
	if v835 != 0 {
		goto L3
	} else {
		goto L133
	}
L133:
	;
	if v834 != 0 {
		v880 = v813
		goto L92
	} else {
		goto L134
	}
L134:
	;
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 340, 4)))
	v837 = F__Z22partition_key_modifiedP5TABLEPK9st_bitmap(m, v825, v836)
	mBase = m.M
	v838 = m.ExcPending
	if v838 != 0 {
		goto L3
	} else {
		goto L135
	}
L135:
	;
	if v837 != 0 {
		v880 = v813
		goto L92
	} else {
		goto L136
	}
L136:
	;
	goto L128
L137:
	;
	goto L127
L138:
	;
	v914 = v604
	goto L88
L139:
	;
	v891 = v890
	goto L141
L140:
	;
	v891 = v631
	goto L141
L141:
	;
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 44, 4)))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 268, 4)))
	if v893 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v894 = v893
	goto L144
L143:
	;
	v894 = v880
	goto L144
L144:
	;
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 4, 4))) = v895
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 4))) = v892
	F_my_error(m, int32(1706), int32(0), v607)
	mBase = m.M
	v901 = m.ExcPending
	if v901 != 0 {
		goto L3
	} else {
		goto L145
	}
L145:
	;
	v914 = int32(1)
	goto L88
L146:
	;
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4)))
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v931)), 280, 4)))
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v932)), 4, 4)))
	if v933 != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	v939 = v933
	v950 = v932
	goto L150
L148:
	;
	goto L149
L149:
	;
	v1119 = v30
	goto L213
L150:
	;
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 96, 4)))
	if v958 != 0 {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	goto L149
L152:
	;
	v1094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 0, 4)))
	v1095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 4, 4)))
	if v1095 != 0 {
		v939 = v1095
		v950 = v1094
		goto L150
	} else {
		goto L212
	}
L153:
	;
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 148, 4)))
	v960 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 440, 8)))
	if v960&v589 != int64(0) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v964 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 576, 1))))
	if v964 == int32(1) {
		goto L160
	} else {
		goto L161
	}
L155:
	;
	goto L156
L156:
	;
	v1058 = int32(3)
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v1060 == int32(1) {
		v1085 = v1058
		goto L198
	} else {
		goto L199
	}
L157:
	;
	v1002 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 578, 1))) = uint8(v1002)
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 268, 4)))
	if v1004 != 0 {
		goto L179
	} else {
		goto L180
	}
L158:
	;
	if v984 != 0 {
		goto L170
	} else {
		goto L171
	}
L159:
	;
	v984 = v982
	goto L158
L160:
	;
	v967 = v939
	goto L163
L161:
	;
	goto L162
L162:
	;
	v982 = int32(0)
	goto L159
L163:
	;
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 244, 4)))
	if v968 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	goto L162
L165:
	;
	v984 = int32(1)
	goto L158
L166:
	;
	goto L167
L167:
	;
	v972 = int32(1)
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v968)), 132, 4)))
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 320, 4)))
	if v974 != v972 {
		v982 = v972
		goto L159
	} else {
		goto L168
	}
L168:
	;
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 324, 4)))
	v978 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v977)), 576, 1))))
	if v978 != 0 {
		v967 = v977
		goto L163
	} else {
		goto L169
	}
L169:
	;
	goto L164
L170:
	;
	v985 = F__Z17check_key_in_viewP3THDP10TABLE_LIST(m, l1, v939)
	mBase = m.M
	v986 = m.ExcPending
	if v986 != 0 {
		goto L3
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 268, 4)))
	if v989 != 0 {
		goto L175
	} else {
		goto L176
	}
L173:
	;
	if v985 == int32(0) {
		goto L157
	} else {
		goto L174
	}
L174:
	;
	goto L172
L175:
	;
	v990 = v989
	goto L177
L176:
	;
	v990 = v939
	goto L177
L177:
	;
	v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = int32(8774241)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = v991
	F_my_error(m, int32(1288), int32(0), v24+int32(-48))
	mBase = m.M
	v1000 = m.ExcPending
	if v1000 != 0 {
		goto L3
	} else {
		goto L178
	}
L178:
	;
	v1323 = int32(1)
	goto L1
L179:
	;
	v1005 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 578, 1))) = uint8(v1005)
	goto L181
L180:
	;
	goto L181
L181:
	;
	v1007 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
	v1008 = int32(0)
	v1009 = m.G0
	v1011 = v1009 - int32(16)
	m.G0 = v1011
	v1013 = int32(1)
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v1015 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 578, 1))))
	if v1015 == v1013 {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	if v1007 != 0 {
		v1051 = v1008
		goto L187
	} else {
		goto L188
	}
L183:
	;
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 556, 4)))
	if int32(6) < v1018 {
		v1026 = v1013
		goto L182
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	v1021 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 4060, 1))))
	v1026 = int32(base.Ui32(v1021&int32(4)) >> (uint(int32(2)) % 32))
	goto L182
L186:
	;
	goto L185
L187:
	;
	m.G0 = v1011 + int32(16)
	if v1051 == int32(0) {
		goto L152
	} else {
		goto L197
	}
L188:
	;
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if int32(1) < v1027 {
		v1051 = v1008
		goto L187
	} else {
		goto L189
	}
L189:
	;
	if v1026 == int32(0) {
		v1051 = v1008
		goto L187
	} else {
		goto L190
	}
L190:
	;
	v1032 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 15, 1))) = uint8(v1032)
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 12, 4)))
	if v1014 != 0 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v1038 = v1014 + int32(4)
	goto L193
L192:
	;
	v1038 = v1032
	goto L193
L193:
	;
	v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 16, 4)))
	v1043 = m.T0[v1042].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, v1038, v939, v1011+int32(15))
	mBase = m.M
	v1044 = m.ExcPending
	if v1044 != 0 {
		goto L3
	} else {
		goto L194
	}
L194:
	;
	v1045 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 15, 1))))
	if v1045 != int32(1) {
		v1051 = v1043
		goto L187
	} else {
		goto L195
	}
L195:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 16, 4)))
	if v1048 != 0 {
		v1051 = v1043
		goto L187
	} else {
		goto L196
	}
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 16, 4))) = v1034
	v1051 = v1043
	goto L187
L197:
	;
	v1323 = int32(1)
	goto L1
L198:
	;
	if v934 != 0 {
		goto L208
	} else {
		goto L209
	}
L199:
	;
	v1063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2453, 1))))
	if v1063 == int32(0) {
		v1085 = v1058
		goto L198
	} else {
		goto L200
	}
L200:
	;
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
	if v1066 == int32(2) {
		v1085 = v1058
		goto L198
	} else {
		goto L201
	}
L201:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 148, 4)))
	v1070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1069)), 0, 4)))
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 0, 4)))
	switch v1071 - int32(5) {
	case 0, 3:
		v1085 = v1058
		goto L198
	default:
		goto L202
	}
L202:
	;
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4)))
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074<<(uint(int32(2))%32))), 27473744, 4)))
	goto L204
L203:
	;
	v1085 = int32(6)
	goto L198
L204:
	;
	if v1077&int32(1) != 0 {
		goto L203
	} else {
		goto L205
	}
L205:
	;
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 652, 4)))
	if v1080 != 0 {
		goto L203
	} else {
		goto L206
	}
L206:
	;
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v1081 < int32(2) {
		v1085 = v1058
		goto L198
	} else {
		goto L207
	}
L207:
	;
	goto L203
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 556, 4))) = v1085
	goto L152
L209:
	;
	goto L210
L210:
	;
	F__ZN10TABLE_LIST13set_lock_typeEP3THD13thr_lock_type(m, v939, l1, v1085)
	mBase = m.M
	v1088 = m.ExcPending
	if v1088 != 0 {
		goto L3
	} else {
		goto L211
	}
L211:
	;
	goto L152
L212:
	;
	goto L151
L213:
	;
	v1142 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 1))) = uint8(v1142)
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 96, 4)))
	if v1144 != 0 {
		goto L215
	} else {
		goto L216
	}
L214:
	;
	v1226 = v30
	goto L232
L215:
	;
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 0, 4)))
	if v1218 != 0 {
		v1119 = v1218
		goto L213
	} else {
		goto L231
	}
L216:
	;
	v1146 = v24 + int32(-8)
	v1149 = m.G0
	v1151 = v1149 - int32(16)
	m.G0 = v1151
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 244, 4)))
	if v1153 != 0 {
		goto L219
	} else {
		goto L220
	}
L217:
	;
	goto L215
L218:
	;
	m.G0 = v1151 + int32(16)
	goto L217
L219:
	;
	v1154 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 15, 1))) = uint8(v1154)
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 260, 4)))
	if v1156 != 0 {
		goto L222
	} else {
		goto L223
	}
L220:
	;
	goto L221
L221:
	;
	v1181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 481, 1))))
	if v1181&int32(2) != 0 {
		goto L218
	} else {
		goto L228
	}
L222:
	;
	v1160 = v1156
	goto L225
L223:
	;
	goto L224
L224:
	;
	v1171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 0, 1))))
	v1172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1151)), 15, 1))))
	v1173 = v1171 | v1172
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 0, 1))) = uint8(v1173)
	v1175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 504, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 512, 8))) = (v1175 ^ int64(-1)) & int64(1)
	goto L218
L225:
	;
	v1164 = F__ZL31multi_update_check_table_accessP3THDP10TABLE_LISTyPb(m, v1160, v589, v1151+int32(15))
	mBase = m.M
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 0, 4)))
	if v1165 != 0 {
		v1160 = v1165
		goto L225
	} else {
		goto L227
	}
L226:
	;
	goto L224
L227:
	;
	goto L226
L228:
	;
	v1184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 0, 1))))
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 148, 4)))
	v1186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185)), 440, 8)))
	v1190 = v1184 | base.B2i32(v1186&v589 != int64(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 0, 1))) = uint8(v1190)
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 180, 4)))
	if v1192 != 0 {
		goto L218
	} else {
		goto L229
	}
L229:
	;
	v1193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 504, 8)))
	v1194 = int64(-1)
	v1196 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 512, 8))) = (v1193 ^ v1194) & v1196
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1119)), 148, 4)))
	v1200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1199)), 616, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1199)), 624, 8))) = (v1200 ^ v1194) & v1196
	goto L218
L231:
	;
	goto L214
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4))) = int32(0)
	v1244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 96, 4)))
	if v1244 != 0 {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	v1323 = int32(0)
	goto L1
L234:
	;
	v1318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 0, 4)))
	if v1318 != 0 {
		v1226 = v1318
		goto L232
	} else {
		goto L257
	}
L235:
	;
	v1245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 481, 1))))
	if v1245&int32(4) == int32(0) {
		goto L234
	} else {
		goto L236
	}
L236:
	;
	v1251 = v24 + int32(-8)
	v1253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 240, 4)))
	if v1253 == int32(0) {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	if v1305 == int32(0) {
		goto L234
	} else {
		goto L255
	}
L238:
	;
	v1305 = int32(0)
	goto L237
L239:
	;
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 244, 4)))
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 180, 4)))
	if v1256 != 0 {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	v1260 = v1256 + int32(120)
	goto L242
L241:
	;
	v1260 = v1259
	goto L242
L242:
	;
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 12, 4)))
	v1262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1261)), 324, 4)))
	if v1262 == int32(0) {
		goto L238
	} else {
		goto L243
	}
L243:
	;
	v1265 = v1262
	goto L244
L244:
	;
	v1270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 148, 4)))
	if v1270 == int32(0) {
		goto L248
	} else {
		goto L249
	}
L245:
	;
	goto L238
L246:
	;
	v1293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 0, 4)))
	if v1293 != 0 {
		v1265 = v1293
		goto L244
	} else {
		goto L254
	}
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 0, 4))) = v1265
	v1291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 352, 4))) = v1291
	goto L246
L248:
	;
	v1286 = F__ZN10TABLE_LIST18check_single_tableEPPS_yS0_(m, v1265, v1251, v589, v1226)
	mBase = m.M
	if v1286 == int32(0) {
		goto L246
	} else {
		goto L253
	}
L249:
	;
	v1273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 481, 1))))
	v1274 = int32(5)
	if v1273&v1274 == v1274 {
		goto L248
	} else {
		goto L250
	}
L250:
	;
	v1278 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1270)), 440, 8)))
	if v1278&v589 == int64(0) {
		goto L246
	} else {
		goto L251
	}
L251:
	;
	v1282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1251)), 0, 4)))
	if v1282 == int32(0) {
		goto L247
	} else {
		goto L252
	}
L252:
	;
	v1305 = int32(1)
	goto L237
L253:
	;
	v1305 = int32(1)
	goto L237
L254:
	;
	goto L245
L255:
	;
	v1308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 380, 4)))
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1226)), 388, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v1309
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v1308
	F_my_error(m, int32(1393), int32(0), v26)
	mBase = m.M
	v1315 = m.ExcPending
	if v1315 != 0 {
		goto L3
	} else {
		goto L256
	}
L256:
	;
	v1323 = int32(1)
	goto L1
L257:
	;
	goto L233
}
func F__ZN33Deprecated_trigger_syntax_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	if l2 == int32(5) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(32)
	return base.B2i32(l2 != int32(5)) & base.B2i32(l2 != int32(1041))
L2:
	;
	if l2 == int32(1041) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4400, 4)))
	if v21 != 0 {
		v68 = v21
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v91 = l0 + int32(8)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4)))
	if v94 != 0 {
		goto L16
	} else {
		goto L17
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4))) = v68 + int32(8)
	goto L4
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4396, 4)))
	if v22 == int32(0) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2344, 4)))
	if v25 == int32(0) {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v39 = int32(0)
	goto L9
L9:
	;
	v48 = v22 + int32(2336)
	v51 = int32(0)
	goto L11
L10:
	;
	goto L4
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v58 = v51 + int32(1)
	if base.Ui32(v58) <= base.Ui32(v25+(v39^int32(-1))) {
		v48 = v56
		v51 = v58
		goto L11
	} else {
		goto L13
	}
L12:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4400, 4)))
	if v61 != 0 {
		v68 = v61
		goto L5
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	v63 = v39 + int32(1)
	if v25 != v63 {
		v39 = v63
		goto L9
	} else {
		goto L15
	}
L15:
	;
	goto L10
L16:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 2840, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v96
	v102 = F_my_snprintf(m, v91, int32(512), v95, v14+int32(16))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 2844, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l5
	v109 = F_my_snprintf(m, v91, int32(512), v106, v14)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L19
	} else {
		goto L21
	}
L19:
	;
	return int32(0)
L20:
	;
	goto L1
L21:
	;
	goto L1
}
func F__ZN33Json_schema_additional_properties8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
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
	var v54 int32
	_ = v54
	var v67 int32
	_ = v67
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	base.MemoryCopy(m, v9+int32(8), l1, int32(104))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v15 != int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(112)
	return v67
L2:
	;
	v67 = int32(0)
	goto L1
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
	v21 = F_json_scan_next(m, v9+int32(8))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v21 != 0 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
	if v25 < v18 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	goto L8
L8:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
	if v35 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L2
L10:
	;
	v38 = int32(1)
	v41 = F_json_read_value(m, v9+int32(8))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v52 = F_json_scan_next(m, v9+int32(8))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L4
	} else {
		goto L17
	}
L13:
	;
	if v41 != 0 {
		v67 = v38
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v9+int32(8), l2, l0+int32(32))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	if v47 != 0 {
		v67 = v38
		goto L1
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	if v52 != 0 {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
	if v18 <= v54 {
		goto L8
	} else {
		goto L19
	}
L19:
	;
	goto L9
}
func F__ZN34Json_schema_unevaluated_properties8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	v9 = m.G0
	v11 = v9 - int32(112)
	m.G0 = v11
	base.MemoryCopy(m, v11+int32(8), l1, int32(104))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v18 != int32(1) {
		v66 = int32(0)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(112)
	return v66
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	v29 = int32(0)
	goto L3
L3:
	;
	v38 = F_json_scan_next(m, v11+int32(8))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v66 = (v24 ^ int32(1)) & base.B2i32(v29 != int32(0))
	goto L1
L5:
	;
	goto L4
L6:
	;
	return int32(0)
L7:
	;
	if v38 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4)))
	if v42 < v21 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v44 = int32(1)
	v47 = F_json_read_value(m, v11+int32(8))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	if v47 != 0 {
		v66 = v44
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 28, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v11+int32(8), l2, l0+int32(32))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	if v55 == int32(0) {
		v29 = v29 - int32(1)
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v66 = v44
	goto L1
}
func F__ZN35Sql_cmd_alter_table_check_partition7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4280, 4))) = v5 | int32(64)
	v9 = F__ZN19Sql_cmd_check_table7executeEP3THD(m, l0, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F__ZN35sp_instr_set_composite_field_by_key5printEP6String(m *base.Module, l0 int32, l1 int32) {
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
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
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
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
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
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
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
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
	var v131 int32
	_ = v131
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v15 = v10
	goto L2
L1:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	if base.Ui32(v11) < base.Ui32(v20) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v58 = int32(0)
	goto L1
L4:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	if v51 != 0 {
		v15 = v51
		goto L2
	} else {
		goto L14
	}
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4)))
	if v22 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v22<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	if base.Ui32(v32) < base.Ui32(v11) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v36 = v22
	v37 = v25
	goto L8
L8:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	if v11 != v40 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v58 = v39
	goto L1
L10:
	;
	v45 = v36 - int32(1)
	if v45 != 0 {
		v36 = v45
		v37 = v37 + int32(4)
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	goto L4
L14:
	;
	goto L3
L15:
	;
	return
L16:
	;
	v66 = F__ZN6String6appendEPKcm(m, l1, int32(8916581), int32(4))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v70 = F__ZN6String6appendEPKcm(m, l1, v68, v69)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v74 = F__ZN6String6appendEPKcm(m, l1, v72, v73)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v76 = int32(64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))) = uint8(v76)
	v81 = F__ZN6String6appendEPKcm(m, l1, v8+int32(11), int32(1))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))))
	v86 = F__ZN13Binary_string16append_ulonglongEy(m, l1+int32(4), v85)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v88 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))) = uint8(v88)
	v93 = F__ZN6String6appendEPKcm(m, l1, v8+int32(12), int32(1))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L15
	} else {
		goto L22
	}
L22:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 296, 4)))
	m.T0[v98].(func(*base.Module, int32, int32, int32))(m, v95, l1, int32(128))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	v101 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 13, 1))) = uint8(v101)
	v106 = F__ZN6String6appendEPKcm(m, l1, v8+int32(13), int32(1))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v108 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 1))) = uint8(v108)
	v113 = F__ZN6String6appendEPKcm(m, l1, v8+int32(14), int32(1))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L15
	} else {
		goto L25
	}
L25:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v117 = F__ZN6String6appendEPKcm(m, l1, v115, v116)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L15
	} else {
		goto L26
	}
L26:
	;
	v119 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v119)
	v124 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L15
	} else {
		goto L27
	}
L27:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 296, 4)))
	m.T0[v129].(func(*base.Module, int32, int32, int32))(m, v126, l1, int32(128))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L15
	} else {
		goto L28
	}
L28:
	;
	m.G0 = v8 + int32(16)
	return
}
func F__ZN38Item_splocal_assoc_array_element_field14this_item_addrEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(112)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v7 + int32(30)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 10476, 4)))
	v23 = F__ZNK12Item_splocal12get_variableEP11sp_rcontext(m, l0, v22)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		v53 = int32(m.ExcTag)
		v54 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
		if v57 == int32(1) {
			v60 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			F_my_free(m, v62)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v53)
					m.ExcVals[0] = uint64(v54)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v53)
				m.ExcVals[0] = uint64(v54)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v23 != 0 {
			v28 = F___dynamic_cast(m, v23, int32(16277932), int32(16771908), int32(-2))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				v53 = int32(m.ExcTag)
				v54 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
				if v57 == int32(1) {
					v60 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					F_my_free(m, v62)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v53)
						m.ExcVals[0] = uint64(v54)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v30 = v28
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 148, 4)))
				v37 = m.T0[v36].(func(*base.Module, int32, int32) int32)(m, v32, v7+int32(8))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					v53 = int32(m.ExcTag)
					v54 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
					if v57 == int32(1) {
						v60 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						F_my_free(m, v62)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v53)
								m.ExcVals[0] = uint64(v54)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
					v41 = m.T0[v40].(func(*base.Module, int32, int32, int32) int32)(m, v30, v31, v37)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						v53 = int32(m.ExcTag)
						v54 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
						if v57 == int32(1) {
							v60 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
							F_my_free(m, v62)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v72 = m.ExcPending
								if v72 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v53)
									m.ExcVals[0] = uint64(v54)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v53)
								m.ExcVals[0] = uint64(v54)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v41 == int32(0) {
							v74 = int32(0)
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
							if v75 == int32(1) {
								v78 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v78)
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
								F_my_free(m, v80)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v7 + int32(112)
									return v74
								}
							} else {
								m.G0 = v7 + int32(112)
								return v74
							}
						} else {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 692, 4)))
							v49 = m.T0[v48].(func(*base.Module, int32, int32) int32)(m, v41, v46)
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								v53 = int32(m.ExcTag)
								v54 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
								if v57 == int32(1) {
									v60 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
									F_my_free(m, v62)
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v53)
											m.ExcVals[0] = uint64(v54)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v53)
										m.ExcVals[0] = uint64(v54)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v74 = v49
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
								if v75 == int32(1) {
									v78 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v78)
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
									F_my_free(m, v80)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v7 + int32(112)
										return v74
									}
								} else {
									m.G0 = v7 + int32(112)
									return v74
								}
							}
						}
					}
				}
			}
		} else {
			v30 = v4
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 148, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32, int32) int32)(m, v32, v7+int32(8))
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				v53 = int32(m.ExcTag)
				v54 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
				if v57 == int32(1) {
					v60 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					F_my_free(m, v62)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v53)
						m.ExcVals[0] = uint64(v54)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
				v41 = m.T0[v40].(func(*base.Module, int32, int32, int32) int32)(m, v30, v31, v37)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					v53 = int32(m.ExcTag)
					v54 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
					if v57 == int32(1) {
						v60 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						F_my_free(m, v62)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v53)
								m.ExcVals[0] = uint64(v54)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v53)
							m.ExcVals[0] = uint64(v54)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v41 == int32(0) {
						v74 = int32(0)
						v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
						if v75 == int32(1) {
							v78 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v78)
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
							F_my_free(m, v80)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v7 + int32(112)
								return v74
							}
						} else {
							m.G0 = v7 + int32(112)
							return v74
						}
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 692, 4)))
						v49 = m.T0[v48].(func(*base.Module, int32, int32) int32)(m, v41, v46)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							v53 = int32(m.ExcTag)
							v54 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
							if v57 == int32(1) {
								v60 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v60)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
								F_my_free(m, v62)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v72 = m.ExcPending
									if v72 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v53)
										m.ExcVals[0] = uint64(v54)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v53)
									m.ExcVals[0] = uint64(v54)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v74 = v49
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
							if v75 == int32(1) {
								v78 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v78)
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
								F_my_free(m, v80)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v7 + int32(112)
									return v74
								}
							} else {
								m.G0 = v7 + int32(112)
								return v74
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN38Item_splocal_assoc_array_element_field9this_itemEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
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
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(112)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 2))) = uint16(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v7 + int32(30)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10476, 4)))
	v22 = F__ZNK12Item_splocal12get_variableEP11sp_rcontext(m, l0, v21)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		v52 = int32(m.ExcTag)
		v53 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
		if v56 == int32(1) {
			v59 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v59)
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			F_my_free(m, v61)
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v52)
					m.ExcVals[0] = uint64(v53)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v52)
				m.ExcVals[0] = uint64(v53)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v22 != 0 {
			v27 = F___dynamic_cast(m, v22, int32(16277932), int32(16771908), int32(-2))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
				if v56 == int32(1) {
					v59 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v59)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					F_my_free(m, v61)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v29 = v27
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4)))
				v36 = m.T0[v35].(func(*base.Module, int32, int32) int32)(m, v31, v7+int32(8))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
					if v56 == int32(1) {
						v59 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v59)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						F_my_free(m, v61)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v52)
								m.ExcVals[0] = uint64(v53)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
					v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v29, v30, v36)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						v52 = int32(m.ExcTag)
						v53 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
						if v56 == int32(1) {
							v59 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v59)
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
							F_my_free(m, v61)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v52)
									m.ExcVals[0] = uint64(v53)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v52)
								m.ExcVals[0] = uint64(v53)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v40 == int32(0) {
							v73 = int32(0)
							v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
							if v74 == int32(1) {
								v77 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v77)
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
								F_my_free(m, v79)
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v87 = m.ExcPending
									if v87 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v7 + int32(112)
									return v73
								}
							} else {
								m.G0 = v7 + int32(112)
								return v73
							}
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 688, 4)))
							v48 = m.T0[v47].(func(*base.Module, int32, int32) int32)(m, v40, v45)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								v52 = int32(m.ExcTag)
								v53 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
								if v56 == int32(1) {
									v59 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v59)
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
									F_my_free(m, v61)
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v71 = m.ExcPending
										if v71 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v52)
											m.ExcVals[0] = uint64(v53)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v52)
										m.ExcVals[0] = uint64(v53)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v73 = v48
								v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
								if v74 == int32(1) {
									v77 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v77)
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
									F_my_free(m, v79)
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v87 = m.ExcPending
										if v87 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v7 + int32(112)
										return v73
									}
								} else {
									m.G0 = v7 + int32(112)
									return v73
								}
							}
						}
					}
				}
			}
		} else {
			v29 = v2
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 148, 4)))
			v36 = m.T0[v35].(func(*base.Module, int32, int32) int32)(m, v31, v7+int32(8))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
				if v56 == int32(1) {
					v59 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v59)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
					F_my_free(m, v61)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
				v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v29, v30, v36)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
					if v56 == int32(1) {
						v59 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v59)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						F_my_free(m, v61)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v52)
								m.ExcVals[0] = uint64(v53)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					if v40 == int32(0) {
						v73 = int32(0)
						v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
						if v74 == int32(1) {
							v77 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v77)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
							F_my_free(m, v79)
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v87 = m.ExcPending
								if v87 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v7 + int32(112)
								return v73
							}
						} else {
							m.G0 = v7 + int32(112)
							return v73
						}
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 688, 4)))
						v48 = m.T0[v47].(func(*base.Module, int32, int32) int32)(m, v40, v45)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							v52 = int32(m.ExcTag)
							v53 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
							if v56 == int32(1) {
								v59 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v59)
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
								F_my_free(m, v61)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v52)
										m.ExcVals[0] = uint64(v53)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v52)
									m.ExcVals[0] = uint64(v53)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v73 = v48
							v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))))
							if v74 == int32(1) {
								v77 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v77)
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
								F_my_free(m, v79)
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v87 = m.ExcPending
									if v87 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v7 + int32(112)
									return v73
								}
							} else {
								m.G0 = v7 + int32(112)
								return v73
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX10alloc_unitEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v21 int32
	_ = v21
	var v39 int32
	_ = v39
	var v43 int64
	_ = v43
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(1488))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v18
			v20, v20__h = 0x0, 0x0
			v21 = int32(0)
			base.Simd_p_v128_store(m, v8, v21, v20, v20__h)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 8))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4))) = v21
			base.Simd_p_v128_store(m, v8, int32(560), v3, v3__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 736, 4))) = v21
			base.Simd_p_v128_store(m, v8, int32(68), v3, v3__h)
			base.Simd_p_v128_store(m, v8, int32(84), v3, v3__h)
			base.Simd_p_v128_store(m, v8, int32(428), v3, v3__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 748, 4))) = v21
			v39 = int32(18584248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 728, 4))) = v39
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1316, 8))) = v18
			v43 = int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1308, 8))) = v43
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1300, 8))) = v43
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1268, 8))) = v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1260, 8))) = v43
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1252, 8))) = v43
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1468, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1372, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 820, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 804, 4))) = int32(-1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 740, 4))) = v39
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 732, 4))) = v8 + int32(728)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 744, 4))) = v8 + int32(740)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1476, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1464, 4))) = v8 + int32(1460)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1460, 4))) = v39
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 8))) = v18
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v21)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(4)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1384, 8))) = int64(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1392, 8))) = v18
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1400, 1))) = uint8(v21)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1352, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1368, 4))) = v21
			base.Simd_p_v128_store(m, v8, int32(1432), v20, v20__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1456, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1448, 4))) = v39
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1452, 4))) = v8 + int32(1448)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1472, 1))) = uint8(v21)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1360, 8))) = v18
			base.Simd_p_v128_store(m, v8, int32(1408), v3, v3__h)
			v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 41, 1))))
			v110 = v108 & int32(252)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 41, 1))) = uint8(v110)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1424, 4))) = v21
			v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1480, 1))))
			v116 = v114 & int32(240)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1480, 1))) = uint8(v116)
			v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1380, 4))) = v21
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1428, 4))) = v118
		} else {
		}
		return v8
	}
}
func F__ZN3LEX11parse_errorEj(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	v9 = m.G0
	v11 = v9 - int32(544)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2516, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(596))), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10560, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v22 < int32(0) {
		v25 = int32(16)
	} else {
		v25 = int32(28)
	}
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v25)), 0, 4)))
	if v27 != 0 {
		v29 = v27
	} else {
		v29 = int32(8951523)
	}
	v30 = F_strlen(m, v29)
	mBase = m.M
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2484, 4)))
	v33 = v11 + int32(20)
	v35 = int32(512)
	base.MemoryFill(m, v33, int32(0), v35)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 532, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16058220)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 256, 4)))
	v45 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v33, v35, v29, v30, v31)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		return
	} else {
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v47
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v33
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v18
		F_my_printf_error(m, int32(1064), v43, int32(0), v11)
		mBase = m.M
		v54 = m.ExcPending
		if v54 != 0 {
			return
		} else {
			m.G0 = v11 + int32(544)
			return
		}
	}
}
func F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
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
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v100 int64
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, l2)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v107 = v5
			m.G0 = v11 + int32(16)
			return v107
		} else {
			if l3 != 0 {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				if v20 == int32(0) {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 100, 4)))
					if v40 == int32(0) {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4058, 1))))
						if v44&int32(32) != 0 {
							v107 = v5
							m.G0 = v11 + int32(16)
							return v107
						} else {
							v48 = m.G1
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2516, 4)))
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 184, 4)))
							F_my_message(m, int32(1046), v54, int32(0))
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								v107 = v5
								m.G0 = v11 + int32(16)
								return v107
							}
						}
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 104, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
						if v61 != int32(2) {
							v74 = F_strmake_root(m, v59, v40, v58)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return int32(0)
							} else {
								if v74 != 0 {
									v76 = v58
								} else {
									v76 = int32(0)
								}
								v78 = v74
								v80 = v76
								if v78 == int32(0) {
									v107 = v5
									m.G0 = v11 + int32(16)
									return v107
								} else {
									v84 = v78
									v85 = v80
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
									v88 = F_alloc_root(m, v86, int32(20))
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v88 == int32(0) {
											v107 = v5
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v85
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v84
											v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
											v101 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 1))) = uint8(v101)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8))) = v100
											v107 = v88
										}
										m.G0 = v11 + int32(16)
										return v107
									}
								}
							}
						} else {
							F_lex_string_casedn_root(m, v11+int32(8), v59, v40, v58)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
								v78 = v71
								v80 = v72
								if v78 == int32(0) {
									v107 = v5
									m.G0 = v11 + int32(16)
									return v107
								} else {
									v84 = v78
									v85 = v80
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
									v88 = F_alloc_root(m, v86, int32(20))
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v88 == int32(0) {
											v107 = v5
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v85
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v84
											v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
											v101 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 1))) = uint8(v101)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8))) = v100
											v107 = v88
										}
										m.G0 = v11 + int32(16)
										return v107
									}
								}
							}
						}
					}
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
					if v23 == int32(0) {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 100, 4)))
						if v40 == int32(0) {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4058, 1))))
							if v44&int32(32) != 0 {
								v107 = v5
								m.G0 = v11 + int32(16)
								return v107
							} else {
								v48 = m.G1
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2516, 4)))
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 184, 4)))
								F_my_message(m, int32(1046), v54, int32(0))
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									return int32(0)
								} else {
									v107 = v5
									m.G0 = v11 + int32(16)
									return v107
								}
							}
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 104, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
							if v61 != int32(2) {
								v74 = F_strmake_root(m, v59, v40, v58)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									if v74 != 0 {
										v76 = v58
									} else {
										v76 = int32(0)
									}
									v78 = v74
									v80 = v76
									if v78 == int32(0) {
										v107 = v5
										m.G0 = v11 + int32(16)
										return v107
									} else {
										v84 = v78
										v85 = v80
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v88 = F_alloc_root(m, v86, int32(20))
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v88 == int32(0) {
												v107 = v5
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v85
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v84
												v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
												v101 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 1))) = uint8(v101)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8))) = v100
												v107 = v88
											}
											m.G0 = v11 + int32(16)
											return v107
										}
									}
								}
							} else {
								F_lex_string_casedn_root(m, v11+int32(8), v59, v40, v58)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									v78 = v71
									v80 = v72
									if v78 == int32(0) {
										v107 = v5
										m.G0 = v11 + int32(16)
										return v107
									} else {
										v84 = v78
										v85 = v80
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v88 = F_alloc_root(m, v86, int32(20))
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v88 == int32(0) {
												v107 = v5
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v85
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v84
												v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
												v101 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 1))) = uint8(v101)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8))) = v100
												v107 = v88
											}
											m.G0 = v11 + int32(16)
											return v107
										}
									}
								}
							}
						}
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
						F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v11+int32(8), v28+int32(12), v20+int32(20), base.B2i32(v34 != int32(0)))
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							v78 = v71
							v80 = v72
							if v78 == int32(0) {
								v107 = v5
								m.G0 = v11 + int32(16)
								return v107
							} else {
								v84 = v78
								v85 = v80
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								v88 = F_alloc_root(m, v86, int32(20))
								mBase = m.M
								v89 = m.ExcPending
								if v89 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v95 = m.ExcPending
									if v95 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v88 == int32(0) {
										v107 = v5
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v85
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v84
										v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
										v101 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 1))) = uint8(v101)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8))) = v100
										v107 = v88
									}
									m.G0 = v11 + int32(16)
									return v107
								}
							}
						}
					}
				}
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4396, 4)))
				if v18 != 0 {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					if v20 == int32(0) {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 100, 4)))
						if v40 == int32(0) {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4058, 1))))
							if v44&int32(32) != 0 {
								v107 = v5
								m.G0 = v11 + int32(16)
								return v107
							} else {
								v48 = m.G1
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2516, 4)))
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 184, 4)))
								F_my_message(m, int32(1046), v54, int32(0))
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									return int32(0)
								} else {
									v107 = v5
									m.G0 = v11 + int32(16)
									return v107
								}
							}
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 104, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
							if v61 != int32(2) {
								v74 = F_strmake_root(m, v59, v40, v58)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									if v74 != 0 {
										v76 = v58
									} else {
										v76 = int32(0)
									}
									v78 = v74
									v80 = v76
									if v78 == int32(0) {
										v107 = v5
										m.G0 = v11 + int32(16)
										return v107
									} else {
										v84 = v78
										v85 = v80
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v88 = F_alloc_root(m, v86, int32(20))
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v88 == int32(0) {
												v107 = v5
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v85
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v84
												v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
												v101 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 1))) = uint8(v101)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8))) = v100
												v107 = v88
											}
											m.G0 = v11 + int32(16)
											return v107
										}
									}
								}
							} else {
								F_lex_string_casedn_root(m, v11+int32(8), v59, v40, v58)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									v78 = v71
									v80 = v72
									if v78 == int32(0) {
										v107 = v5
										m.G0 = v11 + int32(16)
										return v107
									} else {
										v84 = v78
										v85 = v80
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v88 = F_alloc_root(m, v86, int32(20))
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v88 == int32(0) {
												v107 = v5
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v85
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v84
												v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
												v101 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 1))) = uint8(v101)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8))) = v100
												v107 = v88
											}
											m.G0 = v11 + int32(16)
											return v107
										}
									}
								}
							}
						}
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
						if v23 == int32(0) {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 100, 4)))
							if v40 == int32(0) {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
								v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4058, 1))))
								if v44&int32(32) != 0 {
									v107 = v5
									m.G0 = v11 + int32(16)
									return v107
								} else {
									v48 = m.G1
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(372))), 0, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2516, 4)))
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 184, 4)))
									F_my_message(m, int32(1046), v54, int32(0))
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										v107 = v5
										m.G0 = v11 + int32(16)
										return v107
									}
								}
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 104, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
								if v61 != int32(2) {
									v74 = F_strmake_root(m, v59, v40, v58)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										if v74 != 0 {
											v76 = v58
										} else {
											v76 = int32(0)
										}
										v78 = v74
										v80 = v76
										if v78 == int32(0) {
											v107 = v5
											m.G0 = v11 + int32(16)
											return v107
										} else {
											v84 = v78
											v85 = v80
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											v88 = F_alloc_root(m, v86, int32(20))
											mBase = m.M
											v89 = m.ExcPending
											if v89 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v95 = m.ExcPending
												if v95 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v88 == int32(0) {
													v107 = v5
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v85
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v84
													v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
													v101 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 1))) = uint8(v101)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8))) = v100
													v107 = v88
												}
												m.G0 = v11 + int32(16)
												return v107
											}
										}
									}
								} else {
									F_lex_string_casedn_root(m, v11+int32(8), v59, v40, v58)
									mBase = m.M
									v67 = m.ExcPending
									if v67 != 0 {
										return int32(0)
									} else {
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
										v78 = v71
										v80 = v72
										if v78 == int32(0) {
											v107 = v5
											m.G0 = v11 + int32(16)
											return v107
										} else {
											v84 = v78
											v85 = v80
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											v88 = F_alloc_root(m, v86, int32(20))
											mBase = m.M
											v89 = m.ExcPending
											if v89 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v95 = m.ExcPending
												if v95 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v88 == int32(0) {
													v107 = v5
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v85
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v84
													v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
													v101 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 1))) = uint8(v101)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8))) = v100
													v107 = v88
												}
												m.G0 = v11 + int32(16)
												return v107
											}
										}
									}
								}
							}
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
							F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v11+int32(8), v28+int32(12), v20+int32(20), base.B2i32(v34 != int32(0)))
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								return int32(0)
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
								v78 = v71
								v80 = v72
								if v78 == int32(0) {
									v107 = v5
									m.G0 = v11 + int32(16)
									return v107
								} else {
									v84 = v78
									v85 = v80
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
									v88 = F_alloc_root(m, v86, int32(20))
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v88 == int32(0) {
											v107 = v5
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v85
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v84
											v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
											v101 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 1))) = uint8(v101)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8))) = v100
											v107 = v88
										}
										m.G0 = v11 + int32(16)
										return v107
									}
								}
							}
						}
					}
				} else {
					v84 = int32(0)
					v85 = v5
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v88 = F_alloc_root(m, v86, int32(20))
					mBase = m.M
					v89 = m.ExcPending
					if v89 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v95 = m.ExcPending
						if v95 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v88 == int32(0) {
							v107 = v5
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v85
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v84
							v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
							v101 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 1))) = uint8(v101)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8))) = v100
							v107 = v88
						}
						m.G0 = v11 + int32(16)
						return v107
					}
				}
			}
		}
	}
}
func F__ZN3LEX12stmt_executeERK16Lex_ident_sys_stP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(97)
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4376, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4368, 8))) = v7
	if l2 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4388, 4))) = v11
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4380, 4))) = v13
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		if v11 != 0 {
			v18 = v15
		} else {
			v18 = l0 + int32(4380)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4384, 4))) = v18
	} else {
	}
	v22 = F__ZN3LEX21stmt_prepare_validateEPKc(m, l0, int32(8767277))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		return v22
	}
}
func F__ZN3LEX15select_finalizeEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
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
	var v80 int32
	_ = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4))) = v8 | int32(2)
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v12
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))) = uint8(v14)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v16
	v19 = l0 + int32(132)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v19
	v22 = l0 + int32(120)
	v25 = v16
	goto L1
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v22
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 1))))
	v31 = v29 | v30
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))) = uint8(v31)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v33 != 0 {
		v25 = v33
		goto L1
	} else {
		goto L3
	}
L2:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 8)))
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1640, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 8))) = v35 | v36
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1552, 4))) = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1560, 4))) = v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1416, 4))) = v43
	if v43 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L2
L4:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1628, 4)))
	if v46 != 0 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v22
	goto L7
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1624, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v47
	if v47 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v54 = int32(1)
	v56 = F__ZN18st_select_lex_unit14set_nest_levelEi(m, v22, int32(0))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1628, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = v49
	goto L13
L12:
	;
	goto L13
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1624, 8))) = int64(0)
	goto L10
L14:
	;
	return v80
L15:
	;
	return int32(0)
L16:
	;
	if v56 != 0 {
		v80 = v54
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v60 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v63 = v60
	goto L21
L19:
	;
	goto L20
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1552, 4)))
	if v74 != 0 {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	v66 = F__ZN13st_select_lex16check_parametersEPS_(m, v63, v60)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	if v66 != 0 {
		v80 = v54
		goto L14
	} else {
		goto L24
	}
L24:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if v68 != 0 {
		v63 = v68
		goto L21
	} else {
		goto L25
	}
L25:
	;
	goto L22
L26:
	;
	v75 = F__ZN13st_select_lex16check_parametersEPS_(m, v74, v60)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L15
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v77 = F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv(m, l0)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L15
	} else {
		goto L31
	}
L29:
	;
	if v75 != 0 {
		v80 = v54
		goto L14
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v80 = v77
	goto L14
}
func F__ZN3LEX16stmt_alter_tableEP11Table_ident(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int64
	_ = v81
	var v84 int32
	_ = v84
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v11 != 0 {
		v12 = int32(1)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
		F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v9+int32(8), v15+int32(12), l1, base.B2i32(v19 == v12))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
			if v26 == int32(0) {
				v84 = v12
				m.G0 = v9 + int32(16)
				return v84
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 88, 8))) = v30
				v68 = int32(0)
				v70 = l1 + int32(8)
				v72 = F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb(m, v70, v68)
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					if v72 != 0 {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v74
						F_my_error(m, int32(1103), int32(0), v9)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return int32(0)
						} else {
							v84 = int32(1)
							m.G0 = v9 + int32(16)
							return v84
						}
					} else {
						v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2364, 8))) = v81
						v84 = v68
						m.G0 = v9 + int32(16)
						return v84
					}
				}
			}
		}
	} else {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
		if v33 != 0 {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 28, 4)))
			if v34 != 0 {
				v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 8))) = v63
				v68 = int32(0)
				v70 = l1 + int32(8)
				v72 = F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb(m, v70, v68)
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					if v72 != 0 {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v74
						F_my_error(m, int32(1103), int32(0), v9)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return int32(0)
						} else {
							v84 = int32(1)
							m.G0 = v9 + int32(16)
							return v84
						}
					} else {
						v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2364, 8))) = v81
						v84 = v68
						m.G0 = v9 + int32(16)
						return v84
					}
				}
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 100, 4)))
				if v36 == int32(0) {
					v39 = int32(1)
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4)))
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4058, 1))))
					if v41&int32(32) != 0 {
						v84 = v39
						m.G0 = v9 + int32(16)
						return v84
					} else {
						v45 = m.G1
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(372))), 0, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2516, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 184, 4)))
						F_my_message(m, int32(1046), v51, int32(0))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							v84 = v39
							m.G0 = v9 + int32(16)
							return v84
						}
					}
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 104, 4)))
					v57 = F_strmake_root(m, v55, v36, v56)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 4))) = v57
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 104, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4))) = v60
						if v57 != 0 {
							v68 = int32(0)
							v70 = l1 + int32(8)
							v72 = F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb(m, v70, v68)
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								if v72 != 0 {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v74
									F_my_error(m, int32(1103), int32(0), v9)
									mBase = m.M
									v79 = m.ExcPending
									if v79 != 0 {
										return int32(0)
									} else {
										v84 = int32(1)
										m.G0 = v9 + int32(16)
										return v84
									}
								} else {
									v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2364, 8))) = v81
									v84 = v68
									m.G0 = v9 + int32(16)
									return v84
								}
							}
						} else {
							v84 = int32(1)
							m.G0 = v9 + int32(16)
							return v84
						}
					}
				}
			}
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 100, 4)))
			if v36 == int32(0) {
				v39 = int32(1)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4)))
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4058, 1))))
				if v41&int32(32) != 0 {
					v84 = v39
					m.G0 = v9 + int32(16)
					return v84
				} else {
					v45 = m.G1
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(372))), 0, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2516, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 184, 4)))
					F_my_message(m, int32(1046), v51, int32(0))
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						v84 = v39
						m.G0 = v9 + int32(16)
						return v84
					}
				}
			} else {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 104, 4)))
				v57 = F_strmake_root(m, v55, v36, v56)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 4))) = v57
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 104, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4))) = v60
					if v57 != 0 {
						v68 = int32(0)
						v70 = l1 + int32(8)
						v72 = F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb(m, v70, v68)
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return int32(0)
						} else {
							if v72 != 0 {
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v74
								F_my_error(m, int32(1103), int32(0), v9)
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
									return int32(0)
								} else {
									v84 = int32(1)
									m.G0 = v9 + int32(16)
									return v84
								}
							} else {
								v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2364, 8))) = v81
								v84 = v68
								m.G0 = v9 + int32(16)
								return v84
							}
						}
					} else {
						v84 = int32(1)
						m.G0 = v9 + int32(16)
						return v84
					}
				}
			}
		}
	}
}
func F__ZN3LEX17stmt_drop_routineEPK10Sp_handlerRK14DDL_options_stRK16Lex_ident_sys_stS8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int64
	_ = v141
	var v152 int32
	_ = v152
	v6 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	if v17 != 0 {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
		m.T0[v21].(func(*base.Module, int32, int32))(m, v15+int32(8), l1)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v26
			F_my_error(m, int32(1357), int32(0), v15)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v152 = int32(1)
				m.G0 = v15 + int32(16)
				return v152
			}
		}
	} else {
		v33 = int32(1)
		v34 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, l4)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			if v34 != 0 {
				v152 = v33
				m.G0 = v15 + int32(16)
				return v152
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 4)))
				v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, l1)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					if v41 != 0 {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
						F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v15+int32(8), v40+int32(12), l3, base.B2i32(v47 != int32(0)))
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
							if v52 == int32(0) {
								v152 = v33
								m.G0 = v15 + int32(16)
								return v152
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
								v121 = v52
								v122 = v55
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v124
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
								v130 = F_alloc_root(m, v128, int32(20))
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									m.ExcPending = 0
									m.G0 = v15
									F__ZSt9terminatev(m)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v130 != 0 {
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v122
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v121
										v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 1))) = uint8(base.B2i32(v138 != int32(0)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8))) = v141
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = v130
									v152 = int32(0)
									m.G0 = v15 + int32(16)
									return v152
								}
							}
						}
					} else {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 100, 4)))
						if v38 == int32(43) {
							if v56 == int32(0) {
								v121 = v6
								v122 = v6
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v124
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
								v130 = F_alloc_root(m, v128, int32(20))
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									m.ExcPending = 0
									m.G0 = v15
									F__ZSt9terminatev(m)
									mBase = m.M
									v137 = m.ExcPending
									if v137 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v130 != 0 {
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v122
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v121
										v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 1))) = uint8(base.B2i32(v138 != int32(0)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8))) = v141
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = v130
									v152 = int32(0)
									m.G0 = v15 + int32(16)
									return v152
								}
							} else {
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
								if v61 == int32(0) {
									if v56 == int32(0) {
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4)))
										v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4058, 1))))
										if v82&int32(32) != 0 {
											v152 = v33
											m.G0 = v15 + int32(16)
											return v152
										} else {
											v86 = m.G1
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(372))), 0, 4)))
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 2516, 4)))
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 184, 4)))
											F_my_message(m, int32(1046), v92, int32(0))
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												return int32(0)
											} else {
												v152 = v33
												m.G0 = v15 + int32(16)
												return v152
											}
										}
									} else {
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 104, 4)))
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4)))
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
										if v99 != int32(2) {
											v111 = F_strmake_root(m, v97, v56, v96)
											mBase = m.M
											v112 = m.ExcPending
											if v112 != 0 {
												return int32(0)
											} else {
												if v111 != 0 {
													v113 = v96
												} else {
													v113 = int32(0)
												}
												v115 = v111
												v117 = v113
												if v115 == int32(0) {
													v152 = v33
													m.G0 = v15 + int32(16)
													return v152
												} else {
													v121 = v115
													v122 = v117
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v124
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
													v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
													v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
													v130 = F_alloc_root(m, v128, int32(20))
													mBase = m.M
													v131 = m.ExcPending
													if v131 != 0 {
														m.ExcPending = 0
														m.G0 = v15
														F__ZSt9terminatev(m)
														mBase = m.M
														v137 = m.ExcPending
														if v137 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v130 != 0 {
															v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v122
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v121
															v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 1))) = uint8(base.B2i32(v138 != int32(0)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8))) = v141
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = v130
														v152 = int32(0)
														m.G0 = v15 + int32(16)
														return v152
													}
												}
											}
										} else {
											F_lex_string_casedn_root(m, v15+int32(8), v97, v56, v96)
											mBase = m.M
											v105 = m.ExcPending
											if v105 != 0 {
												return int32(0)
											} else {
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
												v115 = v108
												v117 = v109
												if v115 == int32(0) {
													v152 = v33
													m.G0 = v15 + int32(16)
													return v152
												} else {
													v121 = v115
													v122 = v117
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v124
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
													v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
													v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
													v130 = F_alloc_root(m, v128, int32(20))
													mBase = m.M
													v131 = m.ExcPending
													if v131 != 0 {
														m.ExcPending = 0
														m.G0 = v15
														F__ZSt9terminatev(m)
														mBase = m.M
														v137 = m.ExcPending
														if v137 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v130 != 0 {
															v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v122
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v121
															v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 1))) = uint8(base.B2i32(v138 != int32(0)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8))) = v141
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = v130
														v152 = int32(0)
														m.G0 = v15 + int32(16)
														return v152
													}
												}
											}
										}
									}
								} else {
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
									if v64 == int32(0) {
										if v56 == int32(0) {
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4)))
											v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4058, 1))))
											if v82&int32(32) != 0 {
												v152 = v33
												m.G0 = v15 + int32(16)
												return v152
											} else {
												v86 = m.G1
												v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(372))), 0, 4)))
												v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 2516, 4)))
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 184, 4)))
												F_my_message(m, int32(1046), v92, int32(0))
												mBase = m.M
												v95 = m.ExcPending
												if v95 != 0 {
													return int32(0)
												} else {
													v152 = v33
													m.G0 = v15 + int32(16)
													return v152
												}
											}
										} else {
											v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 104, 4)))
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4)))
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
											if v99 != int32(2) {
												v111 = F_strmake_root(m, v97, v56, v96)
												mBase = m.M
												v112 = m.ExcPending
												if v112 != 0 {
													return int32(0)
												} else {
													if v111 != 0 {
														v113 = v96
													} else {
														v113 = int32(0)
													}
													v115 = v111
													v117 = v113
													if v115 == int32(0) {
														v152 = v33
														m.G0 = v15 + int32(16)
														return v152
													} else {
														v121 = v115
														v122 = v117
														v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v124
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
														v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
														v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
														v130 = F_alloc_root(m, v128, int32(20))
														mBase = m.M
														v131 = m.ExcPending
														if v131 != 0 {
															m.ExcPending = 0
															m.G0 = v15
															F__ZSt9terminatev(m)
															mBase = m.M
															v137 = m.ExcPending
															if v137 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v130 != 0 {
																v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v122
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v121
																v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 1))) = uint8(base.B2i32(v138 != int32(0)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8))) = v141
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = v130
															v152 = int32(0)
															m.G0 = v15 + int32(16)
															return v152
														}
													}
												}
											} else {
												F_lex_string_casedn_root(m, v15+int32(8), v97, v56, v96)
												mBase = m.M
												v105 = m.ExcPending
												if v105 != 0 {
													return int32(0)
												} else {
													v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
													v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
													v115 = v108
													v117 = v109
													if v115 == int32(0) {
														v152 = v33
														m.G0 = v15 + int32(16)
														return v152
													} else {
														v121 = v115
														v122 = v117
														v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v124
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
														v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
														v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
														v130 = F_alloc_root(m, v128, int32(20))
														mBase = m.M
														v131 = m.ExcPending
														if v131 != 0 {
															m.ExcPending = 0
															m.G0 = v15
															F__ZSt9terminatev(m)
															mBase = m.M
															v137 = m.ExcPending
															if v137 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v130 != 0 {
																v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v122
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v121
																v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 1))) = uint8(base.B2i32(v138 != int32(0)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8))) = v141
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = v130
															v152 = int32(0)
															m.G0 = v15 + int32(16)
															return v152
														}
													}
												}
											}
										}
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
										F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v15+int32(8), v40+int32(12), v61+int32(20), base.B2i32(v74 != int32(0)))
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
											v115 = v108
											v117 = v109
											if v115 == int32(0) {
												v152 = v33
												m.G0 = v15 + int32(16)
												return v152
											} else {
												v121 = v115
												v122 = v117
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v124
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
												v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
												v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
												v130 = F_alloc_root(m, v128, int32(20))
												mBase = m.M
												v131 = m.ExcPending
												if v131 != 0 {
													m.ExcPending = 0
													m.G0 = v15
													F__ZSt9terminatev(m)
													mBase = m.M
													v137 = m.ExcPending
													if v137 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v130 != 0 {
														v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v122
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v121
														v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 1))) = uint8(base.B2i32(v138 != int32(0)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8))) = v141
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = v130
													v152 = int32(0)
													m.G0 = v15 + int32(16)
													return v152
												}
											}
										}
									}
								}
							}
						} else {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							if v61 == int32(0) {
								if v56 == int32(0) {
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4)))
									v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4058, 1))))
									if v82&int32(32) != 0 {
										v152 = v33
										m.G0 = v15 + int32(16)
										return v152
									} else {
										v86 = m.G1
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(372))), 0, 4)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 2516, 4)))
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 184, 4)))
										F_my_message(m, int32(1046), v92, int32(0))
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
											return int32(0)
										} else {
											v152 = v33
											m.G0 = v15 + int32(16)
											return v152
										}
									}
								} else {
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 104, 4)))
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4)))
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
									if v99 != int32(2) {
										v111 = F_strmake_root(m, v97, v56, v96)
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											return int32(0)
										} else {
											if v111 != 0 {
												v113 = v96
											} else {
												v113 = int32(0)
											}
											v115 = v111
											v117 = v113
											if v115 == int32(0) {
												v152 = v33
												m.G0 = v15 + int32(16)
												return v152
											} else {
												v121 = v115
												v122 = v117
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v124
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
												v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
												v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
												v130 = F_alloc_root(m, v128, int32(20))
												mBase = m.M
												v131 = m.ExcPending
												if v131 != 0 {
													m.ExcPending = 0
													m.G0 = v15
													F__ZSt9terminatev(m)
													mBase = m.M
													v137 = m.ExcPending
													if v137 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v130 != 0 {
														v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v122
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v121
														v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 1))) = uint8(base.B2i32(v138 != int32(0)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8))) = v141
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = v130
													v152 = int32(0)
													m.G0 = v15 + int32(16)
													return v152
												}
											}
										}
									} else {
										F_lex_string_casedn_root(m, v15+int32(8), v97, v56, v96)
										mBase = m.M
										v105 = m.ExcPending
										if v105 != 0 {
											return int32(0)
										} else {
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
											v115 = v108
											v117 = v109
											if v115 == int32(0) {
												v152 = v33
												m.G0 = v15 + int32(16)
												return v152
											} else {
												v121 = v115
												v122 = v117
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v124
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
												v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
												v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
												v130 = F_alloc_root(m, v128, int32(20))
												mBase = m.M
												v131 = m.ExcPending
												if v131 != 0 {
													m.ExcPending = 0
													m.G0 = v15
													F__ZSt9terminatev(m)
													mBase = m.M
													v137 = m.ExcPending
													if v137 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v130 != 0 {
														v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v122
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v121
														v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 1))) = uint8(base.B2i32(v138 != int32(0)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8))) = v141
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = v130
													v152 = int32(0)
													m.G0 = v15 + int32(16)
													return v152
												}
											}
										}
									}
								}
							} else {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
								if v64 == int32(0) {
									if v56 == int32(0) {
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4)))
										v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4058, 1))))
										if v82&int32(32) != 0 {
											v152 = v33
											m.G0 = v15 + int32(16)
											return v152
										} else {
											v86 = m.G1
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(372))), 0, 4)))
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 2516, 4)))
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 184, 4)))
											F_my_message(m, int32(1046), v92, int32(0))
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												return int32(0)
											} else {
												v152 = v33
												m.G0 = v15 + int32(16)
												return v152
											}
										}
									} else {
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 104, 4)))
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4)))
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
										if v99 != int32(2) {
											v111 = F_strmake_root(m, v97, v56, v96)
											mBase = m.M
											v112 = m.ExcPending
											if v112 != 0 {
												return int32(0)
											} else {
												if v111 != 0 {
													v113 = v96
												} else {
													v113 = int32(0)
												}
												v115 = v111
												v117 = v113
												if v115 == int32(0) {
													v152 = v33
													m.G0 = v15 + int32(16)
													return v152
												} else {
													v121 = v115
													v122 = v117
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v124
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
													v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
													v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
													v130 = F_alloc_root(m, v128, int32(20))
													mBase = m.M
													v131 = m.ExcPending
													if v131 != 0 {
														m.ExcPending = 0
														m.G0 = v15
														F__ZSt9terminatev(m)
														mBase = m.M
														v137 = m.ExcPending
														if v137 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v130 != 0 {
															v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v122
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v121
															v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 1))) = uint8(base.B2i32(v138 != int32(0)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8))) = v141
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = v130
														v152 = int32(0)
														m.G0 = v15 + int32(16)
														return v152
													}
												}
											}
										} else {
											F_lex_string_casedn_root(m, v15+int32(8), v97, v56, v96)
											mBase = m.M
											v105 = m.ExcPending
											if v105 != 0 {
												return int32(0)
											} else {
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
												v115 = v108
												v117 = v109
												if v115 == int32(0) {
													v152 = v33
													m.G0 = v15 + int32(16)
													return v152
												} else {
													v121 = v115
													v122 = v117
													v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v124
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
													v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
													v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
													v130 = F_alloc_root(m, v128, int32(20))
													mBase = m.M
													v131 = m.ExcPending
													if v131 != 0 {
														m.ExcPending = 0
														m.G0 = v15
														F__ZSt9terminatev(m)
														mBase = m.M
														v137 = m.ExcPending
														if v137 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v130 != 0 {
															v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v122
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v121
															v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 1))) = uint8(base.B2i32(v138 != int32(0)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8))) = v141
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = v130
														v152 = int32(0)
														m.G0 = v15 + int32(16)
														return v152
													}
												}
											}
										}
									}
								} else {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
									F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v15+int32(8), v40+int32(12), v61+int32(20), base.B2i32(v74 != int32(0)))
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
										v115 = v108
										v117 = v109
										if v115 == int32(0) {
											v152 = v33
											m.G0 = v15 + int32(16)
											return v152
										} else {
											v121 = v115
											v122 = v117
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v124
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v38
											v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
											v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 20, 4)))
											v130 = F_alloc_root(m, v128, int32(20))
											mBase = m.M
											v131 = m.ExcPending
											if v131 != 0 {
												m.ExcPending = 0
												m.G0 = v15
												F__ZSt9terminatev(m)
												mBase = m.M
												v137 = m.ExcPending
												if v137 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v130 != 0 {
													v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v122
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v121
													v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 1))) = uint8(base.B2i32(v138 != int32(0)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 8))) = v141
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4400, 4))) = v130
												v152 = int32(0)
												m.G0 = v15 + int32(16)
												return v152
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
func F__ZN3LEX19set_system_variableE13enum_var_typePK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v10 = F__Z12find_sys_varP3THDPKcmbb(m, v6, v7, v8, int32(0))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = int32(1)
		v17 = base.AtomicLoad32_8u(m, int32(27471920), int32(0))
		if v17&v14 != 0 {
			if v10 != 0 {
				v32 = F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item(m, l0, l1, v10, int32(27471912), l3)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v34 = v32
					return v34
				}
			} else {
				v34 = v14
				return v34
			}
		} else {
			v21 = F___cxa_guard_acquire(m, int32(27471920))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				if v21 == int32(0) {
					if v10 != 0 {
						v32 = F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item(m, l0, l1, v10, int32(27471912), l3)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int32(0)
						} else {
							v34 = v32
							return v34
						}
					} else {
						v34 = v14
						return v34
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471912, 0, 8))) = int64(0)
					F___cxa_guard_release(m, int32(27471920))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						if v10 != 0 {
							v32 = F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item(m, l0, l1, v10, int32(27471912), l3)
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return int32(0)
							} else {
								v34 = v32
								return v34
							}
						} else {
							v34 = v14
							return v34
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX19stmt_install_pluginERK14DDL_options_stRK16Lex_ident_sys_stRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v25 int64
	_ = v25
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	v5 = int32(0)
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	base.MemoryFill(m, l0+int32(3200), v5, int32(216))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3420, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3416, 4))) = int32(8777238)
	base.Simd_p_v128_store(m, l0, int32(3424), v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3440, 1))) = uint8(v5)
	v25 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3444, 8))) = v25
	base.Simd_p_v128_store(m, l0, int32(3452), v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3468, 1))) = uint8(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3476, 8))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3472, 4))) = int32(-1)
	base.Simd_p_v128_store(m, l0, int32(3484), v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3500, 1))) = uint8(v5)
	base.Simd_p_v128_store(m, l0, int32(3504), v6, v6__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3517, 8))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3532, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3560, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3552, 8))) = v25
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3541, 8))) = v25
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3536, 8))) = v25
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v55
	v57 = int32(18)
	v58 = v55 & v57
	if v58 == v57 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(8732010)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8784662)
		F_my_error(m, int32(1221), int32(0), v9)
		mBase = m.M
		v70 = m.ExcPending
		if v70 != 0 {
			return int32(0)
		} else {
			m.G0 = v9 + int32(16)
			return base.B2i32(v58 == int32(18))
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(111)
		v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2396, 8))) = v73
		v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2404, 8))) = v75
		m.G0 = v9 + int32(16)
		return base.B2i32(v58 == int32(18))
	}
}
func F__ZN3LEX21case_stmt_action_thenEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v47 int32
	_ = v47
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
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2352, 4)))
	goto L1
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(56))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v12 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	return int32(1)
L8:
	;
	goto L9
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v27 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v27
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 2))) = uint16(v27)
	v35 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v35
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 8))) = int64(0)
	v40, v40__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(40), v40, v40__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = int32(17030632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(17030564)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v48 = F__ZN7sp_head9add_instrEP8sp_instr(m, v47, v12)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	if v48 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v92 = v35
	goto L13
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 200, 4)))
	if v52 != int32(18584248) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	return v92
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 200, 4))) = v55
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 208, 4)))
	v59 = v57 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 208, 4))) = v59
	if v59 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v68 = int32(0)
	goto L16
L16:
	;
	F__ZN7sp_head9backpatchEP8sp_label(m, v50, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L5
	} else {
		goto L20
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 204, 4))) = v51 + int32(200)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	v68 = v66
	goto L16
L20:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v75 = v71
	goto L21
L21:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 200, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if v80 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v85 = F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label(m, v73, v72, v12, v80)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L5
	} else {
		goto L27
	}
L23:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 36, 4)))
	if v83 != 0 {
		v75 = v83
		goto L21
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	goto L22
L26:
	;
	goto L25
L27:
	;
	v92 = v85
	goto L13
}
func F__ZN3LEX22make_item_func_replaceEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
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
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v12 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l0, v8+int32(32), l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 8))) = int64(0)
		} else {
		}
		v18 = int32(0)
		v21 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l0, v8+int32(24), l2)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v81 = v18
				m.G0 = v8 + int32(48)
				return v81
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4)))
				if v23 == int32(0) {
					v81 = v18
					m.G0 = v8 + int32(48)
					return v81
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
					if v26 == int32(0) {
						v81 = v18
						m.G0 = v8 + int32(48)
						return v81
					} else {
						if l3 == int32(0) {
							v53 = int32(0)
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
							F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v8+int32(8), l0+int32(12), v8+int32(32), base.B2i32(v61 == int32(1)))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
								if v66 == int32(0) {
									v81 = v53
									m.G0 = v8 + int32(48)
									return v81
								} else {
									v71 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, v8+int32(24))
									mBase = m.M
									v72 = m.ExcPending
									if v72 != 0 {
										return int32(0)
									} else {
										if v71 != 0 {
											v81 = v53
											m.G0 = v8 + int32(48)
											return v81
										} else {
											v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 8))) = v73
											v79 = F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m, l0, v8+int32(8), v8+int32(40), l3)
											mBase = m.M
											v80 = m.ExcPending
											if v80 != 0 {
												return int32(0)
											} else {
												v81 = v79
												m.G0 = v8 + int32(48)
												return v81
											}
										}
									}
								}
							}
						} else {
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
							if v31 != int32(3) {
								v53 = int32(0)
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
								F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v8+int32(8), l0+int32(12), v8+int32(32), base.B2i32(v61 == int32(1)))
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return int32(0)
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
									if v66 == int32(0) {
										v81 = v53
										m.G0 = v8 + int32(48)
										return v81
									} else {
										v71 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, v8+int32(24))
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											return int32(0)
										} else {
											if v71 != 0 {
												v81 = v53
												m.G0 = v8 + int32(48)
												return v81
											} else {
												v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 8))) = v73
												v79 = F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m, l0, v8+int32(8), v8+int32(40), l3)
												mBase = m.M
												v80 = m.ExcPending
												if v80 != 0 {
													return int32(0)
												} else {
													v81 = v79
													m.G0 = v8 + int32(48)
													return v81
												}
											}
										}
									}
								}
							} else {
								v36 = F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string(m, v8+int32(32))
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									if v36 == int32(0) {
										v53 = int32(0)
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
										F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v8+int32(8), l0+int32(12), v8+int32(32), base.B2i32(v61 == int32(1)))
										mBase = m.M
										v65 = m.ExcPending
										if v65 != 0 {
											return int32(0)
										} else {
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
											if v66 == int32(0) {
												v81 = v53
												m.G0 = v8 + int32(48)
												return v81
											} else {
												v71 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, v8+int32(24))
												mBase = m.M
												v72 = m.ExcPending
												if v72 != 0 {
													return int32(0)
												} else {
													if v71 != 0 {
														v81 = v53
														m.G0 = v8 + int32(48)
														return v81
													} else {
														v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 8))) = v73
														v79 = F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m, l0, v8+int32(8), v8+int32(40), l3)
														mBase = m.M
														v80 = m.ExcPending
														if v80 != 0 {
															return int32(0)
														} else {
															v81 = v79
															m.G0 = v8 + int32(48)
															return v81
														}
													}
												}
											}
										}
									} else {
										F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE(m, v8+int32(8), l0, l3)
										mBase = m.M
										v43 = m.ExcPending
										if v43 != 0 {
											return int32(0)
										} else {
											v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
											v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
											v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
											v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
											v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
											v50 = m.T0[v49].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v36, l0, v45, v46, v47)
											mBase = m.M
											v51 = m.ExcPending
											if v51 != 0 {
												return int32(0)
											} else {
												v81 = v50
												m.G0 = v8 + int32(48)
												return v81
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
func F__ZN3LEX22sp_if_after_statementsEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2352, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(56))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v12 == int32(0) {
			return int32(1)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
			v27 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v9
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v27
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 2))) = uint16(v27)
			v36 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v36
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 8))) = int64(0)
			v41, v41__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v12, int32(40), v41, v41__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = int32(17030632)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(17030564)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			v49 = F__ZN7sp_head9add_instrEP8sp_instr(m, v48, v12)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				if v49 == int32(0) {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 200, 4)))
					if v55 != int32(18584248) {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 200, 4))) = v58
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 208, 4)))
						v62 = v60 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 208, 4))) = v62
						if v62 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 204, 4))) = v54 + int32(200)
						} else {
						}
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
						v71 = v69
					} else {
						v71 = v27
					}
					F__ZN7sp_head9backpatchEP8sp_label(m, v53, v71)
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v74 = int32(0)
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
						v82 = F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E(m, v76, l1, int32(16784352), v74, v74, v76+int32(200))
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							v84 = F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label(m, v75, l1, v12, v82)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return int32(0)
							} else {
								v87 = v74
								return v87
							}
						}
					}
				} else {
					v87 = v36
					return v87
				}
			}
		}
	}
}
func F__ZN3LEX22sp_while_loop_finalizeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int64
	_ = v41
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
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
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v10 = v7
	goto L1
L1:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 200, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if v14 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	goto L7
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	if v17 != 0 {
		v10 = v17
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	goto L5
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v21 = F_alloc_root(m, v19, int32(56))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v21 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	return int32(0)
L12:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L13:
	;
	return int32(1)
L14:
	;
	goto L15
L15:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2352, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4))) = v39
	v41 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 8))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = v39
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 2))) = uint16(v39)
	v52 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v52
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 8))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4))) = int32(17030632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(17030564)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v62 = F__ZN7sp_head9add_instrEP8sp_instr(m, v61, v21)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	if v62 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v111 = v52
	goto L19
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2412, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2412, 4))) = v70 - int32(1)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2400, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	if v75 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	return v111
L20:
	;
	v111 = int32(0)
	goto L19
L21:
	;
	goto L20
L22:
	;
	v79 = v64 + int32(2400)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2352, 4)))
	v82 = v75
	goto L23
L23:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4)))
	if v87 != v70 {
		goto L21
	} else {
		goto L25
	}
L24:
	;
	goto L21
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4))) = v80
	v90 = int32(18584248)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	if v91 == v90 {
		v101 = v90
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	if v103 != 0 {
		v82 = v103
		goto L23
	} else {
		goto L29
	}
L27:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2400, 4))) = v94
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2408, 4)))
	v98 = v96 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2408, 4))) = v98
	if v98 != 0 {
		v101 = v94
		goto L26
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 2404, 4))) = v79
	v101 = v94
	goto L26
L29:
	;
	goto L24
}
func F__ZN3LEX23create_item_func_setvalEP3THDP11Table_ident15Longlong_hybridyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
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
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v80 int64
	_ = v80
	var v85 int64
	_ = v85
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	v6 = l5
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4076, 4)))
	if v14 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v14
		v16 = int32(0)
		F_my_error(m, int32(1970), v16, v12)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v96 = v16
			m.G0 = v12 + int32(16)
			return v96
		}
	} else {
		v23 = int32(0)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
		v31 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v24, l1, l2, v23, int32(16), int32(7), int32(4), v23, v23)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			if v31 == int32(0) {
				v96 = v23
				m.G0 = v12 + int32(16)
				return v96
			} else {
				v35 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 578, 1))) = uint8(v35)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v39 = F_alloc_root(m, v37, int32(168))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					m.ExcPending = 0
					m.G0 = v12
					F__ZSt9terminatev(m)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v39 == int32(0) {
						v96 = v23
					} else {
						v49 = F__ZN4ItemC2EP3THD(m, v39, l1)
						mBase = m.M
						v50 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 80, 8))) = v50
						v52 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 70, 2))) = uint16(v52)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = int32(18519836)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = int32(16361128)
						v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 68, 2))))
						v62 = v60 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 68, 2))) = uint16(v62)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 120, 8))) = v50
						v66 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 112, 1))) = uint8(v66)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 8))) = v50
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 96, 4))) = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 132, 4))) = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 128, 4))) = v31
						base.Simd_p_fx579(m, l3, v49)
						v80 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = int32(16430236)
						v85 = v80 * int64(21)
						if base.I32_wrap_i64(int64(base.Ui64(v85)>>(uint(int64(32))%64))) != 0 {
							v90 = int32(-1)
						} else {
							v90 = base.I32_wrap_i64(v85)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v90
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 160, 1))) = uint8(v6)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 152, 8))) = l4
						v96 = v49
					}
					m.G0 = v12 + int32(16)
					return v96
				}
			}
		}
	}
}
func F__ZN3LEX24create_item_func_lastvalEP3THDP11Table_ident(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v76 int64
	_ = v76
	var v81 int64
	_ = v81
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4076, 4)))
	if v11 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v11
		v13 = int32(0)
		F_my_error(m, int32(1970), v13, v9)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v90 = v13
			m.G0 = v9 + int32(16)
			return v90
		}
	} else {
		v20 = int32(0)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
		v24 = int32(3)
		v28 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v21, l1, l2, v20, int32(16), v24, v24, v20, v20)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			if v28 == int32(0) {
				v90 = v20
				m.G0 = v9 + int32(16)
				return v90
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4))) = v33 | int32(64)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v39 = F_alloc_root(m, v37, int32(136))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v39 == int32(0) {
						v90 = v20
					} else {
						v49 = F__ZN4ItemC2EP3THD(m, v39, l1)
						mBase = m.M
						v50 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 80, 8))) = v50
						v52 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 70, 2))) = uint16(v52)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = int32(18519836)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = int32(16361128)
						v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 68, 2))))
						v62 = v60 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 68, 2))) = uint16(v62)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 120, 8))) = v50
						v66 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 112, 1))) = uint8(v66)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 8))) = v50
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 96, 4))) = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 132, 4))) = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 128, 4))) = v28
						v76 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = int32(16429316)
						v81 = v76 * int64(21)
						if base.I32_wrap_i64(int64(base.Ui64(v81)>>(uint(int64(32))%64))) != 0 {
							v86 = int32(-1)
						} else {
							v86 = base.I32_wrap_i64(v81)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v86
						v90 = v49
					}
					m.G0 = v9 + int32(16)
					return v90
				}
			}
		}
	}
}
func F__ZN3LEX25make_sp_head_no_recursiveEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4396, 4)))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, v13)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 != 0 {
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2557, 1))))
				if v20 == int32(1) {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
					v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l3)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						v27 = v25
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
						if v28 == int32(0) {
							v56 = v27
							v58 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, l1, l2, v56, l4)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								v60 = v58
								m.G0 = v10 + int32(16)
								return v60
							}
						} else {
							if v27 == int32(18559248) {
								v56 = v27
								v58 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, l1, l2, v56, l4)
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									return int32(0)
								} else {
									v60 = v58
									m.G0 = v10 + int32(16)
									return v60
								}
							} else {
								if v27 != int32(18559252) {
									v41 = v27
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
									m.T0[v46].(func(*base.Module, int32, int32))(m, v10+int32(8), v41)
									mBase = m.M
									v48 = m.ExcPending
									if v48 != 0 {
										return int32(0)
									} else {
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v49
										v51 = int32(0)
										F_my_error(m, int32(1303), v51, v10)
										mBase = m.M
										v55 = m.ExcPending
										if v55 != 0 {
											return int32(0)
										} else {
											v60 = v51
											m.G0 = v10 + int32(16)
											return v60
										}
									}
								} else {
									v56 = v27
									v58 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, l1, l2, v56, l4)
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										return int32(0)
									} else {
										v60 = v58
										m.G0 = v10 + int32(16)
										return v60
									}
								}
							}
						}
					}
				} else {
					v27 = l3
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					if v28 == int32(0) {
						v56 = v27
						v58 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, l1, l2, v56, l4)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							v60 = v58
							m.G0 = v10 + int32(16)
							return v60
						}
					} else {
						if v27 == int32(18559248) {
							v56 = v27
							v58 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, l1, l2, v56, l4)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return int32(0)
							} else {
								v60 = v58
								m.G0 = v10 + int32(16)
								return v60
							}
						} else {
							if v27 != int32(18559252) {
								v41 = v27
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
								m.T0[v46].(func(*base.Module, int32, int32))(m, v10+int32(8), v41)
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									return int32(0)
								} else {
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v49
									v51 = int32(0)
									F_my_error(m, int32(1303), v51, v10)
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return int32(0)
									} else {
										v60 = v51
										m.G0 = v10 + int32(16)
										return v60
									}
								}
							} else {
								v56 = v27
								v58 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, l1, l2, v56, l4)
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									return int32(0)
								} else {
									v60 = v58
									m.G0 = v10 + int32(16)
									return v60
								}
							}
						}
					}
				}
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				if v35 == int32(0) {
					v56 = l3
					v58 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, l1, l2, v56, l4)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return int32(0)
					} else {
						v60 = v58
						m.G0 = v10 + int32(16)
						return v60
					}
				} else {
					v41 = l3
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
					m.T0[v46].(func(*base.Module, int32, int32))(m, v10+int32(8), v41)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v49
						v51 = int32(0)
						F_my_error(m, int32(1303), v51, v10)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							v60 = v51
							m.G0 = v10 + int32(16)
							return v60
						}
					}
				}
			}
		}
	} else {
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
		if v38 == int32(0) {
			v56 = l3
			v58 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, l1, l2, v56, l4)
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int32(0)
			} else {
				v60 = v58
				m.G0 = v10 + int32(16)
				return v60
			}
		} else {
			v41 = l3
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
			m.T0[v46].(func(*base.Module, int32, int32))(m, v10+int32(8), v41)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v49
				v51 = int32(0)
				F_my_error(m, int32(1303), v51, v10)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int32(0)
				} else {
					v60 = v51
					m.G0 = v10 + int32(16)
					return v60
				}
			}
		}
	}
}
func F__ZN3LEX25sf_return_fill_definitionERK17Lex_field_type_st(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v13 int32
	_ = v13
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	v6 = int32(1)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v10 = F__ZN17Column_definition14set_attributesEP3THDRK17Lex_field_type_st24column_definition_type_t(m, v7, v8, l1, int32(3))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		if v10 != 0 {
			v27 = v6
			return v27
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 324, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32, int32) int32)(m, v17, v16)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				if v20 != 0 {
					v27 = v6
					return v27
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
					v23 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v16, v14, v22)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						v27 = v23
						return v27
					}
				}
			}
		}
	}
}
func F__ZN3LEX27create_item_spvar_row_fieldEP3THDPK19Sp_rcontext_handlerPK13Lex_ident_sysS7_P11sp_variablePKcSB_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v102 int32
	_ = v102
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v125 int64
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int64
	_ = v152
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v175 int32
	_ = v175
	var v183 int64
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v203 int32
	_ = v203
	var v210, v210__h uint64
	_, _ = v210, v210__h
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v226 int64
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int64
	_ = v253
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v276 int32
	_ = v276
	var v284 int64
	_ = v284
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4128, 1))))
	if v17 == int32(0) {
		v20 = int32(0)
		F_my_error(m, int32(1351), v20, v20)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v306 = v20
			m.G0 = v15 + int32(16)
			return v306
		}
	} else {
		v29 = v15 + int32(8)
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2340, 4)))
		if v32 != 0 {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4)))
			v48 = l7 - l6
			v49 = l6 - v35
		} else {
			if v30 != 0 {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 224, 4)))
				if v37 == int32(0) {
					v40 = int32(0)
					v48 = v40
					v49 = v40
				} else {
					v48 = l7 - l6
					v49 = l6 - v37
				}
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
				v48 = l7 - l6
				v49 = l6 - v45
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v48
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v49
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 144, 4)))
		if v52 == int32(0) {
			v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 148, 1))))
			if v55 != int32(1) {
				v70 = F__ZN11sp_variable14find_row_fieldEPK25st_mysql_const_lex_stringS2_Pj(m, l5, l3, l4, v15+int32(4))
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					if v70 == int32(0) {
						v306 = int32(0)
						m.G0 = v15 + int32(16)
						return v306
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v76 = F_alloc_root(m, v74, int32(140))
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							m.ExcPending = 0
							m.G0 = v15
							F__ZSt9terminatev(m)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v76 == int32(0) {
								v306 = int32(0)
							} else {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
								v92 = int32(0)
								v93 = int32(18519724)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4))) = v93
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 10, 1))) = uint8(v92)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 2))) = uint16(v92)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = v92
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(16258368)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4))) = int32(6)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 28, 4))) = v93
								v109, v109__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v76, int32(32), v109, v109__h)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 48, 2))) = uint16(v92)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 68, 8))) = int64(-72057594037927932)
								v116 = int32(61)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 76, 1))) = uint8(v116)
								if v102&int32(4096) != 0 {
									v122 = int32(223)
								} else {
									v122 = int32(255)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 20, 4))) = v122
								v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 60, 8))) = v125
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 52, 8))) = v125
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 24, 4))) = v128
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v76
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 2320, 4)))
								if v132 == int32(0) {
								} else {
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 560, 4)))
									v136 = int32(1)
									if base.Ui32(v136) < base.Ui32(v135-v136) {
									} else {
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 512, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 512, 4))) = v140 + int32(1)
									}
								}
								v144 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 80, 4))) = v144
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(16260096)
								v148 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 68, 2))))
								v150 = v148 & int32(-5)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 68, 2))) = uint16(v150)
								v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 112, 4))) = v88
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 108, 1))) = uint8(v144)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 104, 4))) = v90
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 100, 4))) = v89
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 84, 8))) = v152
								v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16992796, 0, 4)))
								if v88 == v162 {
									v164 = int32(17)
								} else {
									v164 = int32(4)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 124, 4))) = v164
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 120, 4))) = v87
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 116, 4))) = l2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 96, 4))) = int32(16261872)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 92, 4))) = int32(16261836)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(16260960)
								v175 = v150 | int32(1)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 68, 2))) = uint16(v175)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 96, 4))) = int32(16275916)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 92, 4))) = int32(16275880)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(16275004)
								v183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 136, 4))) = v86
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 128, 8))) = v183
								v294 = v76
								v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4))) = v299 & int32(-2049)
								v306 = v294
							}
							m.G0 = v15 + int32(16)
							return v306
						}
					}
				}
			} else {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v60 = F_alloc_root(m, v58, int32(140))
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					m.ExcPending = 0
					m.G0 = v15
					F__ZSt9terminatev(m)
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v60 == int32(0) {
						v306 = int32(0)
					} else {
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
						v189 = int32(18767492)
						v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
						v193 = int32(0)
						v194 = int32(18519724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = v194
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 10, 1))) = uint8(v193)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 2))) = uint16(v193)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v193
						v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16258368)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))) = int32(6)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 28, 4))) = v194
						v210, v210__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v60, int32(32), v210, v210__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 48, 2))) = uint16(v193)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 8))) = int64(-72057594037927932)
						v217 = int32(61)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 76, 1))) = uint8(v217)
						if v203&int32(4096) != 0 {
							v223 = int32(223)
						} else {
							v223 = int32(255)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4))) = v223
						v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 60, 8))) = v226
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 52, 8))) = v226
						v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4))) = v229
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v60
						v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
						v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 2320, 4)))
						if v233 == int32(0) {
						} else {
							v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 560, 4)))
							v237 = int32(1)
							if base.Ui32(v237) < base.Ui32(v236-v237) {
							} else {
								v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 512, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 512, 4))) = v241 + int32(1)
							}
						}
						v245 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4))) = v245
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16260096)
						v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))))
						v251 = v249 & int32(-5)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))) = uint16(v251)
						v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 112, 4))) = v189
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 108, 1))) = uint8(v245)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 104, 4))) = v191
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 100, 4))) = v190
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 84, 8))) = v253
						v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16992796, 0, 4)))
						if v189 == v263 {
							v265 = int32(17)
						} else {
							v265 = int32(4)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 124, 4))) = v265
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 120, 4))) = v188
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 116, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 4))) = int32(16261872)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 92, 4))) = int32(16261836)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16260960)
						v276 = v251 | int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))) = uint16(v276)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 4))) = int32(16275916)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 92, 4))) = int32(16275880)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16275004)
						v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 136, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 128, 8))) = v284
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 4))) = int32(16276888)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 92, 4))) = int32(16276852)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16275976)
						v294 = v60
						v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4))) = v299 & int32(-2049)
						v306 = v294
					}
					m.G0 = v15 + int32(16)
					return v306
				}
			}
		} else {
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v60 = F_alloc_root(m, v58, int32(140))
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
				m.ExcPending = 0
				m.G0 = v15
				F__ZSt9terminatev(m)
				mBase = m.M
				v67 = m.ExcPending
				if v67 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v60 == int32(0) {
					v306 = int32(0)
				} else {
					v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
					v189 = int32(18767492)
					v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
					v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
					v193 = int32(0)
					v194 = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = v194
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 10, 1))) = uint8(v193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 2))) = uint16(v193)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v193
					v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16258368)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))) = int32(6)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 28, 4))) = v194
					v210, v210__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v60, int32(32), v210, v210__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 48, 2))) = uint16(v193)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 8))) = int64(-72057594037927932)
					v217 = int32(61)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 76, 1))) = uint8(v217)
					if v203&int32(4096) != 0 {
						v223 = int32(223)
					} else {
						v223 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4))) = v223
					v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 60, 8))) = v226
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 52, 8))) = v226
					v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4))) = v229
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v60
					v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
					v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 2320, 4)))
					if v233 == int32(0) {
					} else {
						v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 560, 4)))
						v237 = int32(1)
						if base.Ui32(v237) < base.Ui32(v236-v237) {
						} else {
							v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 512, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 512, 4))) = v241 + int32(1)
						}
					}
					v245 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4))) = v245
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16260096)
					v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))))
					v251 = v249 & int32(-5)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))) = uint16(v251)
					v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 112, 4))) = v189
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 108, 1))) = uint8(v245)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 104, 4))) = v191
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 100, 4))) = v190
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 84, 8))) = v253
					v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16992796, 0, 4)))
					if v189 == v263 {
						v265 = int32(17)
					} else {
						v265 = int32(4)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 124, 4))) = v265
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 120, 4))) = v188
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 116, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 4))) = int32(16261872)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 92, 4))) = int32(16261836)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16260960)
					v276 = v251 | int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))) = uint16(v276)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 4))) = int32(16275916)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 92, 4))) = int32(16275880)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16275004)
					v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 136, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 128, 8))) = v284
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 96, 4))) = int32(16276888)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 92, 4))) = int32(16276852)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16275976)
					v294 = v60
					v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4))) = v299 & int32(-2049)
					v306 = v294
				}
				m.G0 = v15 + int32(16)
				return v306
			}
		}
	}
}
func F__ZN3LEX28mark_item_ident_for_ora_joinEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	v9 = m.G0
	v11 = v9 - int32(544)
	m.G0 = v11
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1881, 1))))
	if v13&int32(2) == int32(0) {
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 596, 4)))
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
		if v48 < int32(0) {
			v51 = int32(16)
		} else {
			v51 = int32(28)
		}
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v51)), 0, 4)))
		if v53 != 0 {
			v55 = v53
		} else {
			v55 = int32(8951523)
		}
		v56 = F_strlen(m, v55)
		mBase = m.M
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
		v59 = v11 + int32(20)
		v61 = int32(512)
		base.MemoryFill(m, v59, int32(0), v61)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v57
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = v56
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 532, 4))) = v55
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16058220)
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 256, 4)))
		v70 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v59, v61, v55, v56, v57)
		mBase = m.M
		v71 = m.ExcPending
		if v71 != 0 {
			return int32(0)
		} else {
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 88, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v72
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v44
			F_my_printf_error(m, int32(1064), v68, int32(0), v11)
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				return int32(0)
			} else {
				v81 = int32(1)
				m.G0 = v11 + int32(544)
				return v81
			}
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
		if v18 == int32(0) {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 596, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
			if v48 < int32(0) {
				v51 = int32(16)
			} else {
				v51 = int32(28)
			}
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v51)), 0, 4)))
			if v53 != 0 {
				v55 = v53
			} else {
				v55 = int32(8951523)
			}
			v56 = F_strlen(m, v55)
			mBase = m.M
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
			v59 = v11 + int32(20)
			v61 = int32(512)
			base.MemoryFill(m, v59, int32(0), v61)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v57
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = v56
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 532, 4))) = v55
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16058220)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 256, 4)))
			v70 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v59, v61, v55, v56, v57)
			mBase = m.M
			v71 = m.ExcPending
			if v71 != 0 {
				return int32(0)
			} else {
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 88, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v72
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v59
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v44
				F_my_printf_error(m, int32(1064), v68, int32(0), v11)
				mBase = m.M
				v79 = m.ExcPending
				if v79 != 0 {
					return int32(0)
				} else {
					v81 = int32(1)
					m.G0 = v11 + int32(544)
					return v81
				}
			}
		} else {
			if l2 == int32(0) {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 596, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				if v48 < int32(0) {
					v51 = int32(16)
				} else {
					v51 = int32(28)
				}
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v51)), 0, 4)))
				if v53 != 0 {
					v55 = v53
				} else {
					v55 = int32(8951523)
				}
				v56 = F_strlen(m, v55)
				mBase = m.M
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
				v59 = v11 + int32(20)
				v61 = int32(512)
				base.MemoryFill(m, v59, int32(0), v61)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v57
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = v56
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 532, 4))) = v55
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16058220)
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 256, 4)))
				v70 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v59, v61, v55, v56, v57)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 88, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v72
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v59
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v44
					F_my_printf_error(m, int32(1064), v68, int32(0), v11)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return int32(0)
					} else {
						v81 = int32(1)
						m.G0 = v11 + int32(544)
						return v81
					}
				}
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 560, 4)))
				if v23 != int32(3) {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 596, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					if v48 < int32(0) {
						v51 = int32(16)
					} else {
						v51 = int32(28)
					}
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v51)), 0, 4)))
					if v53 != 0 {
						v55 = v53
					} else {
						v55 = int32(8951523)
					}
					v56 = F_strlen(m, v55)
					mBase = m.M
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
					v59 = v11 + int32(20)
					v61 = int32(512)
					base.MemoryFill(m, v59, int32(0), v61)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v57
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = v56
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 532, 4))) = v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16058220)
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 256, 4)))
					v70 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v59, v61, v55, v56, v57)
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						return int32(0)
					} else {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 88, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v72
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v59
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v44
						F_my_printf_error(m, int32(1064), v68, int32(0), v11)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							return int32(0)
						} else {
							v81 = int32(1)
							m.G0 = v11 + int32(544)
							return v81
						}
					}
				} else {
					v26 = int32(0)
					v30 = F___dynamic_cast(m, l2, int32(16263628), int32(16277932), v26)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						if v30 == int32(0) {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 596, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
							if v48 < int32(0) {
								v51 = int32(16)
							} else {
								v51 = int32(28)
							}
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v51)), 0, 4)))
							if v53 != 0 {
								v55 = v53
							} else {
								v55 = int32(8951523)
							}
							v56 = F_strlen(m, v55)
							mBase = m.M
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
							v59 = v11 + int32(20)
							v61 = int32(512)
							base.MemoryFill(m, v59, int32(0), v61)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v57
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 536, 4))) = v56
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 532, 4))) = v55
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16058220)
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 256, 4)))
							v70 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v59, v61, v55, v56, v57)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								return int32(0)
							} else {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 88, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v72
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v59
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v44
								F_my_printf_error(m, int32(1064), v68, int32(0), v11)
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
									return int32(0)
								} else {
									v81 = int32(1)
									m.G0 = v11 + int32(544)
									return v81
								}
							}
						} else {
							v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 70, 2))))
							v38 = v36 | int32(256)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 70, 2))) = uint16(v38)
							v81 = v26
							m.G0 = v11 + int32(544)
							return v81
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX29set_trg_event_type_for_tablesEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	v2 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v4 - int32(1) {
	case 0, 4, 5, 29, 39, 40:
		v13 = int32(1)
	case 1, 2, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 33, 34, 35, 36, 37, 38, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69:
		v13 = v2
	case 3, 71:
		v13 = int32(2)
	case 6, 70:
		v13 = int32(4)
	case 31:
		v13 = int32(7)
	default:
		if v4 != int32(147) {
			v13 = v2
		} else {
			v13 = int32(1)
		}
	}
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4080, 4)))
	switch v14 - int32(1) {
	case 0:
		v21 = v13 | int32(4)
	case 1:
		v21 = v13 | int32(2)
	default:
		v21 = v13
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4732, 4)))
	if v22 == int32(0) {
		v31 = v21
	} else {
		switch v4 - int32(4) {
		case 0, 3:
			v31 = v21 | int32(1)
		case 1, 2:
			v31 = v21
		default:
			if v4 != int32(40) {
				v31 = v21
			} else {
				v31 = v21 | int32(1)
			}
		}
	}
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 324, 4)))
	if v33 != 0 {
		v34 = v33
		for {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 556, 4)))
			if int32(7) <= v37 {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 732, 1))) = uint8(v31)
			} else {
			}
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
			if v41 != 0 {
				v34 = v41
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	return
}
func F__ZN3LEX33add_tail_to_query_expression_bodyEP18st_select_lex_unitP20Lex_order_limit_lock(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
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
	var v50 int32
	_ = v50
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	if v6 == int32(0) {
		v13 = int32(0)
	} else {
		v11 = v6 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v11
		v13 = v11
	}
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
	if v14 == int32(18584248) {
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v17
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
		v21 = v19 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v21
		if v21 != 0 {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = l0 + int32(2792)
		}
	}
	if v13 == int32(0) {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v29 & int32(-16777217)
		v41 = l0 + int32(1608)
	} else {
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v13<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
		v41 = v40
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v44 != 0 {
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1432, 4)))
		v46 = v45
	} else {
		v46 = v43
	}
	F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex(m, l2, v46)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		return int32(0)
	} else {
		return l1
	}
}
func F__ZN3LEX33stmt_create_stored_function_startERK14DDL_options_st22enum_sp_aggregate_typePK7sp_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(87)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3528, 4))) = v15
	v17 = int32(1)
	v19 = F__ZN3LEX16main_select_pushEb(m, l0, int32(0))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		if v19 != 0 {
			v92 = v17
			m.G0 = v11 + int32(32)
			return v92
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v24 = int32(18)
			if v23&v24 == v24 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(8732010)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8784662)
				F_my_error(m, int32(1221), int32(0), v11)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v92 = v17
					m.G0 = v11 + int32(32)
					return v92
				}
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4396, 4)))
				if v38 != 0 {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
					v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v38)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						if v41 != 0 {
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2557, 1))))
							if v44 == int32(1) {
								v47 = int32(18559232)
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559232, 0, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4)))
								v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v47)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									v53 = v51
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
									if v54 == int32(0) {
										v85 = v53
										v87 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, v36, l3, v85, l2)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											v92 = base.B2i32(v87 == int32(0))
											m.G0 = v11 + int32(32)
											return v92
										}
									} else {
										if v53 == int32(18559248) {
											v85 = v53
											v87 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, v36, l3, v85, l2)
											mBase = m.M
											v88 = m.ExcPending
											if v88 != 0 {
												return int32(0)
											} else {
												v92 = base.B2i32(v87 == int32(0))
												m.G0 = v11 + int32(32)
												return v92
											}
										} else {
											if v53 != int32(18559252) {
												v69 = v53
												v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
												v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 28, 4)))
												m.T0[v74].(func(*base.Module, int32, int32))(m, v11+int32(24), v69)
												mBase = m.M
												v76 = m.ExcPending
												if v76 != 0 {
													return int32(0)
												} else {
													v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v77
													F_my_error(m, int32(1303), int32(0), v11+int32(16))
													mBase = m.M
													v84 = m.ExcPending
													if v84 != 0 {
														return int32(0)
													} else {
														v92 = v17
														m.G0 = v11 + int32(32)
														return v92
													}
												}
											} else {
												v85 = v53
												v87 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, v36, l3, v85, l2)
												mBase = m.M
												v88 = m.ExcPending
												if v88 != 0 {
													return int32(0)
												} else {
													v92 = base.B2i32(v87 == int32(0))
													m.G0 = v11 + int32(32)
													return v92
												}
											}
										}
									}
								}
							} else {
								v53 = int32(18559232)
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
								if v54 == int32(0) {
									v85 = v53
									v87 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, v36, l3, v85, l2)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										return int32(0)
									} else {
										v92 = base.B2i32(v87 == int32(0))
										m.G0 = v11 + int32(32)
										return v92
									}
								} else {
									if v53 == int32(18559248) {
										v85 = v53
										v87 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, v36, l3, v85, l2)
										mBase = m.M
										v88 = m.ExcPending
										if v88 != 0 {
											return int32(0)
										} else {
											v92 = base.B2i32(v87 == int32(0))
											m.G0 = v11 + int32(32)
											return v92
										}
									} else {
										if v53 != int32(18559252) {
											v69 = v53
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 28, 4)))
											m.T0[v74].(func(*base.Module, int32, int32))(m, v11+int32(24), v69)
											mBase = m.M
											v76 = m.ExcPending
											if v76 != 0 {
												return int32(0)
											} else {
												v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v77
												F_my_error(m, int32(1303), int32(0), v11+int32(16))
												mBase = m.M
												v84 = m.ExcPending
												if v84 != 0 {
													return int32(0)
												} else {
													v92 = v17
													m.G0 = v11 + int32(32)
													return v92
												}
											}
										} else {
											v85 = v53
											v87 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, v36, l3, v85, l2)
											mBase = m.M
											v88 = m.ExcPending
											if v88 != 0 {
												return int32(0)
											} else {
												v92 = base.B2i32(v87 == int32(0))
												m.G0 = v11 + int32(32)
												return v92
											}
										}
									}
								}
							}
						} else {
							v61 = int32(18559232)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							if v62 == int32(0) {
								v85 = v61
								v87 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, v36, l3, v85, l2)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									v92 = base.B2i32(v87 == int32(0))
									m.G0 = v11 + int32(32)
									return v92
								}
							} else {
								v69 = v61
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 28, 4)))
								m.T0[v74].(func(*base.Module, int32, int32))(m, v11+int32(24), v69)
								mBase = m.M
								v76 = m.ExcPending
								if v76 != 0 {
									return int32(0)
								} else {
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v77
									F_my_error(m, int32(1303), int32(0), v11+int32(16))
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										return int32(0)
									} else {
										v92 = v17
										m.G0 = v11 + int32(32)
										return v92
									}
								}
							}
						}
					}
				} else {
					v65 = int32(18559232)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
					if v66 == int32(0) {
						v85 = v65
						v87 = F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m, l0, v36, l3, v85, l2)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int32(0)
						} else {
							v92 = base.B2i32(v87 == int32(0))
							m.G0 = v11 + int32(32)
							return v92
						}
					} else {
						v69 = v65
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 28, 4)))
						m.T0[v74].(func(*base.Module, int32, int32))(m, v11+int32(24), v69)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return int32(0)
						} else {
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v77
							F_my_error(m, int32(1303), int32(0), v11+int32(16))
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								v92 = v17
								m.G0 = v11 + int32(32)
								return v92
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX36sf_return_fill_definition_rowtype_ofERK22Qualified_column_ident(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = v9 | int32(8192)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	v16 = F_alloc_root(m, v14, int32(20))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v26 = int32(1)
		if v16 == int32(0) {
			v66 = v26
			return v66
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v30
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 7192, 1))))
			if v35&int32(16) != 0 {
				v39 = int64(0)
			} else {
				v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
				v39 = v38
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v39
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 208, 4))) = v16
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16992796, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 4))) = v44
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 88, 4)))
			v50 = v47 + int32(88)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 324, 4)))
			v53 = m.T0[v52].(func(*base.Module, int32, int32) int32)(m, v48, v50)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				return int32(0)
			} else {
				if v53 != 0 {
					v66 = v26
					return v66
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
					v56 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v50, v46, v55)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						if v56 != 0 {
							v66 = v26
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 116, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 116, 4))) = v58 | int32(32768)
							v66 = int32(0)
						}
						return v66
					}
				}
			}
		}
	}
}
func F__ZN3LEX38add_alter_list_item_convert_to_charsetEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v38 int64
	_ = v38
	var v43 int32
	_ = v43
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3304, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3304, 4))) = v11 | int32(768)
	v16 = l0 + int32(3548)
	if l3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l3
		v20 = F__ZN48Lex_extended_charset_extended_collation_attrs_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset(m, v16, l1, l2, v9+int32(12))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v20 == int32(0) {
				v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8))) = v38 | int64(2048)
				v43 = int32(0)
			} else {
				v43 = int32(1)
			}
			m.G0 = v9 + int32(16)
			return v43
		}
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
		if v27 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = int32(1)
		} else {
		}
		v32 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v32)
		v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4272, 8))) = v38 | int64(2048)
		v43 = int32(0)
		m.G0 = v9 + int32(16)
		return v43
	}
}
func F__ZN3LEX40last_field_generated_always_as_row_startEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3452, 4)))
	if v10 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v11
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8724908)
		F_my_error(m, int32(4134), int32(0), v7)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(16)
			return base.B2i32(v10 != int32(0))
		}
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v21 | int32(134221825)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4)))
		v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3452, 8))) = v26
		m.G0 = v7 + int32(16)
		return base.B2i32(v10 != int32(0))
	}
}
func F__ZN3LEX46sp_block_with_exceptions_finalize_declarationsEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v14 = F_alloc_root(m, v12, int32(56))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		m.ExcPending = 0
		m.G0 = v10
		F__ZSt9terminatev(m)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v14 != 0 {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2352, 4)))
			v25 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v7
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v25
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 2))) = uint16(v25)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 8))) = int64(0)
			v37, v37__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v14, int32(40), v37, v37__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = int32(17030632)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(17030564)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2324, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v45
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2324, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v6 + int32(36)
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2324, 4)))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 10560, 4)))
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 88, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v55
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v14
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 76, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 24, 4)))
			v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v58)
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				return int32(0)
			} else {
				if v61 != int32(5) {
					v106 = F_insert_dynamic(m, v6+int32(2348), v10+int32(12))
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						return int32(0)
					} else {
						v114 = base.B2i32(v106 != int32(0))
						m.G0 = v10 + int32(16)
						return v114
					}
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2504, 4)))
					if v65 == int32(0) {
						v106 = F_insert_dynamic(m, v6+int32(2348), v10+int32(12))
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							return int32(0)
						} else {
							v114 = base.B2i32(v106 != int32(0))
							m.G0 = v10 + int32(16)
							return v114
						}
					} else {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 52, 4)))
						v70 = m.T0[v69].(func(*base.Module, int32) int32)(m, v14)
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							return int32(0)
						} else {
							if v70 == int32(0) {
							} else {
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2504, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v74
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2508, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v76
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2512, 4)))
								if v74 != 0 {
									v81 = v78
								} else {
									v81 = v70 + int32(4)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v81
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2512, 4))) = v6 + int32(2508)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2504, 8))) = int64(0)
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2488, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2488, 4))) = v89 + int32(1)
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2496, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = v70
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2496, 4))) = v88 + int32(188)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 188, 4))) = int32(0)
							}
							v106 = F_insert_dynamic(m, v6+int32(2348), v10+int32(12))
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
								return int32(0)
							} else {
								v114 = base.B2i32(v106 != int32(0))
								m.G0 = v10 + int32(16)
								return v114
							}
						}
					}
				}
			}
		} else {
			v114 = int32(1)
			m.G0 = v10 + int32(16)
			return v114
		}
	}
}
func F__ZN3THD11get_definerEP8LEX_USERb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	if l2 != 0 {
		v6 = int32(2)
	} else {
		v6 = int32(1)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16252, 4))) = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	if l2 != 0 {
		v10 = v8 + int32(1297)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v10
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784352, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v13
		v23 = v10
	} else {
		v16 = v8 + int32(1041)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v16
		v19 = v8 + int32(12)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v19
		v21 = F_strlen(m, v16)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v21
		v23 = v19
	}
	v25 = F_strlen(m, v23)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v25
	return
}
func F__ZN3THD12sp_eval_exprEP5FieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v16 int64
	_ = v16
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
	var v29 int64
	_ = v29
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	v4 = int32(0)
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = int32(3)
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(base.B2i32(v16&int64(6291456) != int64(0)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v4)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 576, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, l2)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v28 = int32(m.ExcTag)
		v29 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v15)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v10
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 1))) = uint8(v12)
		{
			m.ExcTag = uint32(v28)
			m.ExcVals[0] = uint64(v29)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v15)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v10
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 1))) = uint8(v12)
		return v26
	}
}
func F__ZN3THD20drop_temporary_tableEP5TABLEPbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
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
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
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
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v176 int32
	_ = v176
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v15 = F__ZN7handler8ha_resetEv(m, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 856, 4)))
	if v20 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v12 + int32(16)
	return v176
L4:
	;
	v26 = v20
	goto L7
L5:
	;
	goto L6
L6:
	;
	if l2 != 0 {
		goto L28
	} else {
		goto L29
	}
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4)))
	if l1 == v26 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	if v30 != 0 {
		v26 = v30
		goto L7
	} else {
		goto L27
	}
L10:
	;
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 376, 8)))
	if v32 == int64(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v35 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v62
	F_my_error(m, int32(1137), int32(0), v12)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L1
	} else {
		goto L26
	}
L13:
	;
	v62 = int32(8951523)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 1))))
	if v40 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v35)), 0, 1))))
	if v44 == int32(0) {
		v62 = v35
		goto L12
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v48 = l1 + int32(168)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if base.Ui32(v49) <= base.Ui32(v39) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L18
L20:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v62 = v60
	goto L12
L21:
	;
	v53 = F__ZN13Binary_string11realloc_rawEm(m, v48, v39+int32(1))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L1
	} else {
		goto L24
	}
L22:
	;
	v56 = v35
	goto L23
L23:
	;
	v58 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v39)), 0, 1))) = uint8(v58)
	goto L20
L24:
	;
	if v53 != 0 {
		goto L20
	} else {
		goto L25
	}
L25:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v56 = v55
	goto L23
L26:
	;
	v176 = int32(1)
	goto L3
L27:
	;
	goto L8
L28:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(base.B2i32(v80&int64(281474976710657) == int64(0)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 856, 4)))
	v87 = v86
	goto L30
L29:
	;
	v87 = v20
	goto L30
L30:
	;
	if v87 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 852, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 848, 4)))
	if v162 != 0 {
		goto L61
	} else {
		goto L62
	}
L32:
	;
	if l3 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v96 = v87
	goto L36
L34:
	;
	goto L35
L35:
	;
	v123 = v87
	goto L48
L36:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
	if v102 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 20, 4))) = v101
	goto L40
L39:
	;
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 32, 4))) = l0
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v107 = F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m, l0, v106, v96)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L1
	} else {
		goto L41
	}
L41:
	;
	F__Z8closefrmP5TABLE(m, v96)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	F_my_free(m, v96)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v113 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v117 = base.AtomicRmwSub32(m, int32(0), int32(27395816), int32(1))
	goto L46
L45:
	;
	goto L46
L46:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 856, 4)))
	if v118 != 0 {
		v96 = v118
		goto L36
	} else {
		goto L47
	}
L47:
	;
	goto L31
L48:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 20, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16, 4)))
	if v129 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L31
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 20, 4))) = v128
	goto L52
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 32, 4))) = l0
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 340, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32, int32) int32)(m, v133, int32(27))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v140 = F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m, l0, v139, v123)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L1
	} else {
		goto L54
	}
L54:
	;
	F__Z8closefrmP5TABLE(m, v123)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L1
	} else {
		goto L55
	}
L55:
	;
	F_my_free(m, v123)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v146 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v150 = base.AtomicRmwSub32(m, int32(0), int32(27395816), int32(1))
	goto L59
L58:
	;
	goto L59
L59:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 856, 4)))
	if v151 != 0 {
		v123 = v151
		goto L48
	} else {
		goto L60
	}
L60:
	;
	goto L49
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 852, 4))) = v161
	goto L63
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = v162
	v165 = F__ZN3THD20free_tmp_table_shareEP15TMP_TABLE_SHAREb(m, v19, l3)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L1
	} else {
		goto L64
	}
L64:
	;
	v176 = v165
	goto L3
}
func F__ZN3THD21binlog_setup_trx_dataEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int64
	_ = v75
	var v77 int64
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v94 int32
	_ = v94
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int64
	_ = v127
	var v131, v131__h uint64
	_, _ = v131, v131__h
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v8<<(uint(int32(5))%32))), 7552, 4)))
	if v12 == int32(0) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412604, 0, 4)))
		v20 = F_my_malloc(m, int32(1248), int32(32))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v20 == int32(0) {
				v169 = int32(0)
				F_thd_set_ha_data(m, l0, int32(27468872), v169)
				mBase = m.M
				v175 = m.ExcPending
				if v175 != 0 {
					return int32(0)
				} else {
					v177 = v169
					return v177
				}
			} else {
				v27 = v20 + int32(8)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395928, 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
				if v31 != 0 {
					v37 = F_init_io_cache_ext(m, v27, int32(-2147483648), v29, int32(2), int64(0), int32(0), int32(20))
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 108, 4))) = int32(9368)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = v20
						v47 = v37
						if v47&int32(255) != 0 {
							F_my_free(m, v20)
							mBase = m.M
							v167 = m.ExcPending
							if v167 != 0 {
								return int32(0)
							} else {
								v169 = int32(0)
								F_thd_set_ha_data(m, l0, int32(27468872), v169)
								mBase = m.M
								v175 = m.ExcPending
								if v175 != 0 {
									return int32(0)
								} else {
									v177 = v169
									return v177
								}
							}
						} else {
							v51 = v20 + int32(272)
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395880, 0, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
							if v55 != 0 {
								v61 = F_init_io_cache_ext(m, v51, int32(-2147483648), v53, int32(2), int64(0), int32(0), int32(20))
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 372, 4))) = int32(9368)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 308, 4))) = v20
									v71 = v61
									if v71&int32(255) != 0 {
										F_my_free(m, v20)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int32(0)
										} else {
											v169 = int32(0)
											F_thd_set_ha_data(m, l0, int32(27468872), v169)
											mBase = m.M
											v175 = m.ExcPending
											if v175 != 0 {
												return int32(0)
											} else {
												v177 = v169
												return v177
											}
										}
									} else {
										v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395896, 0, 8)))
										v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395936, 0, 8)))
										v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27400588, 0, 1))))
										v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405096, 0, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l0
										v83 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 168, 8))) = v83
										v85, v85__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v20, int32(176), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(192), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(208), v85, v85__h)
										v94 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 264, 4))) = v94
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 244, 2))) = uint16(v94)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 232, 8))) = v83
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 224, 8))) = int64(-1)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 480, 8))) = v83
										base.Simd_p_v128_store(m, v20, int32(432), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(448), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(464), v85, v85__h)
										v113 = v79 | v81
										v115 = base.B2i32(v113 == v94)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 246, 1))) = uint8(v115)
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
										if v113 != 0 {
											v120 = v94
										} else {
											v120 = v119
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 240, 4))) = v120
										v122 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 528, 4))) = v122
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 510, 1))) = uint8(v115)
										v125 = int32(1)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 508, 2))) = uint16(v125)
										v127 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 496, 8))) = v127
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 488, 8))) = int64(-1)
										v131, v131__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v20, int32(1192), v131, v131__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 504, 4))) = v120
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1225, 2))) = uint16(v122)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1216, 8))) = v127
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1214, 1))) = uint8(v122)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1212, 2))) = uint16(v122)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1208, 4))) = v20 + int32(1204)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4))) = int32(27396040)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 256, 4))) = int32(27396036)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 248, 8))) = v77
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 524, 4))) = int32(27396032)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 520, 4))) = int32(27396028)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 512, 8))) = v75
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v77
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 280, 8))) = v75
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
										if v159 != 0 {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 680, 8))) = int64(-1)
										} else {
											v162 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 680, 1))) = uint8(v162)
										}
										v169 = v20
										F_thd_set_ha_data(m, l0, int32(27468872), v169)
										mBase = m.M
										v175 = m.ExcPending
										if v175 != 0 {
											return int32(0)
										} else {
											v177 = v169
											return v177
										}
									}
								}
							} else {
								v69 = F_open_cached_file(m, v51, int32(27470448), int32(8758808), v53, int32(2097168))
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									v71 = v69
									if v71&int32(255) != 0 {
										F_my_free(m, v20)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int32(0)
										} else {
											v169 = int32(0)
											F_thd_set_ha_data(m, l0, int32(27468872), v169)
											mBase = m.M
											v175 = m.ExcPending
											if v175 != 0 {
												return int32(0)
											} else {
												v177 = v169
												return v177
											}
										}
									} else {
										v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395896, 0, 8)))
										v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395936, 0, 8)))
										v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27400588, 0, 1))))
										v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405096, 0, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l0
										v83 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 168, 8))) = v83
										v85, v85__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v20, int32(176), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(192), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(208), v85, v85__h)
										v94 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 264, 4))) = v94
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 244, 2))) = uint16(v94)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 232, 8))) = v83
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 224, 8))) = int64(-1)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 480, 8))) = v83
										base.Simd_p_v128_store(m, v20, int32(432), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(448), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(464), v85, v85__h)
										v113 = v79 | v81
										v115 = base.B2i32(v113 == v94)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 246, 1))) = uint8(v115)
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
										if v113 != 0 {
											v120 = v94
										} else {
											v120 = v119
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 240, 4))) = v120
										v122 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 528, 4))) = v122
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 510, 1))) = uint8(v115)
										v125 = int32(1)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 508, 2))) = uint16(v125)
										v127 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 496, 8))) = v127
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 488, 8))) = int64(-1)
										v131, v131__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v20, int32(1192), v131, v131__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 504, 4))) = v120
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1225, 2))) = uint16(v122)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1216, 8))) = v127
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1214, 1))) = uint8(v122)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1212, 2))) = uint16(v122)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1208, 4))) = v20 + int32(1204)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4))) = int32(27396040)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 256, 4))) = int32(27396036)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 248, 8))) = v77
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 524, 4))) = int32(27396032)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 520, 4))) = int32(27396028)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 512, 8))) = v75
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v77
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 280, 8))) = v75
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
										if v159 != 0 {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 680, 8))) = int64(-1)
										} else {
											v162 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 680, 1))) = uint8(v162)
										}
										v169 = v20
										F_thd_set_ha_data(m, l0, int32(27468872), v169)
										mBase = m.M
										v175 = m.ExcPending
										if v175 != 0 {
											return int32(0)
										} else {
											v177 = v169
											return v177
										}
									}
								}
							}
						}
					}
				} else {
					v45 = F_open_cached_file(m, v27, int32(27470448), int32(8758808), v29, int32(2097168))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						v47 = v45
						if v47&int32(255) != 0 {
							F_my_free(m, v20)
							mBase = m.M
							v167 = m.ExcPending
							if v167 != 0 {
								return int32(0)
							} else {
								v169 = int32(0)
								F_thd_set_ha_data(m, l0, int32(27468872), v169)
								mBase = m.M
								v175 = m.ExcPending
								if v175 != 0 {
									return int32(0)
								} else {
									v177 = v169
									return v177
								}
							}
						} else {
							v51 = v20 + int32(272)
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395880, 0, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
							if v55 != 0 {
								v61 = F_init_io_cache_ext(m, v51, int32(-2147483648), v53, int32(2), int64(0), int32(0), int32(20))
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 372, 4))) = int32(9368)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 308, 4))) = v20
									v71 = v61
									if v71&int32(255) != 0 {
										F_my_free(m, v20)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int32(0)
										} else {
											v169 = int32(0)
											F_thd_set_ha_data(m, l0, int32(27468872), v169)
											mBase = m.M
											v175 = m.ExcPending
											if v175 != 0 {
												return int32(0)
											} else {
												v177 = v169
												return v177
											}
										}
									} else {
										v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395896, 0, 8)))
										v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395936, 0, 8)))
										v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27400588, 0, 1))))
										v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405096, 0, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l0
										v83 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 168, 8))) = v83
										v85, v85__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v20, int32(176), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(192), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(208), v85, v85__h)
										v94 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 264, 4))) = v94
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 244, 2))) = uint16(v94)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 232, 8))) = v83
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 224, 8))) = int64(-1)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 480, 8))) = v83
										base.Simd_p_v128_store(m, v20, int32(432), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(448), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(464), v85, v85__h)
										v113 = v79 | v81
										v115 = base.B2i32(v113 == v94)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 246, 1))) = uint8(v115)
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
										if v113 != 0 {
											v120 = v94
										} else {
											v120 = v119
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 240, 4))) = v120
										v122 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 528, 4))) = v122
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 510, 1))) = uint8(v115)
										v125 = int32(1)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 508, 2))) = uint16(v125)
										v127 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 496, 8))) = v127
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 488, 8))) = int64(-1)
										v131, v131__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v20, int32(1192), v131, v131__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 504, 4))) = v120
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1225, 2))) = uint16(v122)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1216, 8))) = v127
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1214, 1))) = uint8(v122)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1212, 2))) = uint16(v122)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1208, 4))) = v20 + int32(1204)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4))) = int32(27396040)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 256, 4))) = int32(27396036)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 248, 8))) = v77
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 524, 4))) = int32(27396032)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 520, 4))) = int32(27396028)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 512, 8))) = v75
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v77
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 280, 8))) = v75
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
										if v159 != 0 {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 680, 8))) = int64(-1)
										} else {
											v162 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 680, 1))) = uint8(v162)
										}
										v169 = v20
										F_thd_set_ha_data(m, l0, int32(27468872), v169)
										mBase = m.M
										v175 = m.ExcPending
										if v175 != 0 {
											return int32(0)
										} else {
											v177 = v169
											return v177
										}
									}
								}
							} else {
								v69 = F_open_cached_file(m, v51, int32(27470448), int32(8758808), v53, int32(2097168))
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									v71 = v69
									if v71&int32(255) != 0 {
										F_my_free(m, v20)
										mBase = m.M
										v167 = m.ExcPending
										if v167 != 0 {
											return int32(0)
										} else {
											v169 = int32(0)
											F_thd_set_ha_data(m, l0, int32(27468872), v169)
											mBase = m.M
											v175 = m.ExcPending
											if v175 != 0 {
												return int32(0)
											} else {
												v177 = v169
												return v177
											}
										}
									} else {
										v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395896, 0, 8)))
										v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395936, 0, 8)))
										v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27400588, 0, 1))))
										v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405096, 0, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l0
										v83 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 168, 8))) = v83
										v85, v85__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v20, int32(176), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(192), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(208), v85, v85__h)
										v94 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 264, 4))) = v94
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 244, 2))) = uint16(v94)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 232, 8))) = v83
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 224, 8))) = int64(-1)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 480, 8))) = v83
										base.Simd_p_v128_store(m, v20, int32(432), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(448), v85, v85__h)
										base.Simd_p_v128_store(m, v20, int32(464), v85, v85__h)
										v113 = v79 | v81
										v115 = base.B2i32(v113 == v94)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 246, 1))) = uint8(v115)
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
										if v113 != 0 {
											v120 = v94
										} else {
											v120 = v119
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 240, 4))) = v120
										v122 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 528, 4))) = v122
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 510, 1))) = uint8(v115)
										v125 = int32(1)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 508, 2))) = uint16(v125)
										v127 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 496, 8))) = v127
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 488, 8))) = int64(-1)
										v131, v131__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v20, int32(1192), v131, v131__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 504, 4))) = v120
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1225, 2))) = uint16(v122)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1216, 8))) = v127
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1214, 1))) = uint8(v122)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1212, 2))) = uint16(v122)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1208, 4))) = v20 + int32(1204)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4))) = int32(27396040)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 256, 4))) = int32(27396036)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 248, 8))) = v77
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 524, 4))) = int32(27396032)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 520, 4))) = int32(27396028)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 512, 8))) = v75
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v77
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 280, 8))) = v75
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
										if v159 != 0 {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 680, 8))) = int64(-1)
										} else {
											v162 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 680, 1))) = uint8(v162)
										}
										v169 = v20
										F_thd_set_ha_data(m, l0, int32(27468872), v169)
										mBase = m.M
										v175 = m.ExcPending
										if v175 != 0 {
											return int32(0)
										} else {
											v177 = v169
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
	} else {
		v177 = v12
		return v177
	}
}
func F__ZN3THD21issue_unsafe_warningsEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int64
	_ = v96
	var v98 int64
	_ = v98
	var v104 int32
	_ = v104
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v119 int64
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v167 int32
	_ = v167
	var v177, v177__h uint64
	_, _ = v177, v177__h
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v232 int32
	_ = v232
	v2 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(1104)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9600, 4)))
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = v2
	v26 = v2
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v15 + int32(1104)
	return
L4:
	;
	if int32(base.Ui32(v17)>>(uint(v23)%32))&int32(1) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v232 = v23 + int32(1)
	if v232 != int32(22) {
		v23 = v232
		v26 = v26 + int32(4)
		goto L4
	} else {
		goto L31
	}
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2368, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(16784416))), 0, 4)))
	v41 = int32(1000)
	v44 = base.I32_div_s(v40-v41, v41)
	v45 = int32(2)
	v46 = v44 << (uint(v45) % 32)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v46)), 0, 4)))
	v50 = base.I32_rem_s(v40, v41)
	v52 = v50 << (uint(v45) % 32)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v52)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = v54
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(0), int32(1592), v37, v15-int32(-64))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return
L9:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401184, 0, 4)))
	if v63 == int32(0) {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v69 = m.G0
	v70 = int32(16)
	v71 = v69 - v70
	m.G0 = v71
	v74 = F___clock_gettime(m, int32(1), v71)
	mBase = m.M
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 8)))
	v76 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 4))))
	m.G0 = v71 + v70
	goto L11
L11:
	;
	v83 = int32(27471592)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471592, 0, 4)))
	v86 = int32(1)
	v87 = v85 + v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471592, 0, 4))) = v87
	v90 = v26 + int32(27471504)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v93 = v91 + v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v93
	v96 = base.I64_div_u_s(v76+v75*int64(1000000000), int64(1000000000))
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471600, 0, 8)))
	if v98 == int64(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 2368, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v46)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+v52)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v201
	v208 = F_snprintf(m, v15+int32(80), int32(1024), v197, v15+int32(16))
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L8
	} else {
		goto L29
	}
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471600, 0, 8))) = v96
	v104 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471592, 0, 4))) = v104
	base.MemoryFill(m, int32(27471504), v104, int32(88))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471630, 0, 8))) = int64(0)
	v114, v114__h = 0x0, 0x0
	base.Simd_p_v128_store(m, int32(27471616), v104, v114, v114__h)
	goto L12
L14:
	;
	goto L15
L15:
	;
	if base.Ui32(v93) < base.Ui32(int32(10)) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(27471616))), 0, 1))))
	if v191 != 0 {
		goto L6
	} else {
		goto L28
	}
L17:
	;
	v119 = v96 - v98
	v121 = v23 + int32(27471616)
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v122 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	if base.Ui64(v119) <= base.Ui64(int64(300)) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	if base.Ui64(v119) < base.Ui64(int64(301)) {
		goto L16
	} else {
		goto L26
	}
L21:
	;
	v127 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))) = uint8(v127)
	v129 = m.G1
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(372))), 0, 4)))
	goto L24
L22:
	;
	goto L23
L23:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471600, 0, 8))) = v96
	v149 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471592, 0, 4))) = v149
	base.MemoryFill(m, int32(27471504), v149, int32(88))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471630, 0, 8))) = int64(0)
	v159, v159__h = 0x0, 0x0
	base.Simd_p_v128_store(m, int32(27471616), v149, v159, v159__h)
	goto L16
L24:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 2516, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v46)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v52)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4))) = int32(300)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v137
	F__Z21sql_print_informationPKcz(m, int32(8607015), v15+int32(48))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L8
	} else {
		goto L25
	}
L25:
	;
	goto L16
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471600, 0, 8))) = v96
	v167 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471592, 0, 4))) = v167
	base.MemoryFill(m, int32(27471504), v167, int32(88))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27471630, 0, 8))) = int64(0)
	v177, v177__h = 0x0, 0x0
	base.Simd_p_v128_store(m, int32(27471616), v167, v177, v177__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v87
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = uint32(v119)
	F__Z21sql_print_informationPKcz(m, int32(8500082), v15+int32(32))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L8
	} else {
		goto L27
	}
L27:
	;
	goto L16
L28:
	;
	goto L12
L29:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403956, 0, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 60, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 2704, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v15 + int32(80)
	F__Z17sql_print_warningPKcz(m, v215, v15)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	goto L6
L31:
	;
	goto L5
}
func F__ZN3THD25create_and_open_tmp_tableEP34st_mysql_const_unsigned_lex_stringPKcRK12Lex_ident_dbRK15Lex_ident_tableb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v103 int64
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	v12 = m.G0
	v14 = v12 - int32(400)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v16 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(400)
	if v293 != 0 {
		goto L95
	} else {
		goto L96
	}
L2:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L17
L3:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1448, 1))))
	if v19 != int32(1) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10676, 4)))
	if v22 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v26 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v22, int32(88), 4)))))
	if v26 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v37 != 0 {
		v293 = int32(0)
		goto L1
	} else {
		goto L14
	}
L7:
	;
	v27 = F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m, v22, l0)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4)))
	if v31 == int32(0) {
		goto L2
	} else {
		goto L12
	}
L10:
	;
	return int32(0)
L11:
	;
	v37 = v27
	goto L6
L12:
	;
	F__ZN15wait_for_commit18prior_commit_errorEP3THD(m, l0)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4)))
	v37 = v36
	goto L6
L14:
	;
	goto L2
L15:
	;
	goto L26
L16:
	;
	goto L15
L17:
	;
	v45 = v14
	v46 = v42
	v47 = int32(192)
	goto L20
L19:
	;
	v63 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v63)
	v65 = v54
	goto L16
L20:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v49)
	if v49 == int32(0) {
		v65 = v45
		goto L16
	} else {
		goto L22
	}
L21:
	;
	goto L19
L22:
	;
	v53 = int32(1)
	v54 = v45 + v53
	v58 = v47 - v53
	if v58 != 0 {
		v45 = v54
		v46 = v46 + v53
		v47 = v58
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(1))), 0, 4))) = v99
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(5))), 0, 4))) = uint32(v103)
	v105 = int32(0)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412704, 0, 4)))
	v108 = v93 - v14
	v109 = F_strlen(m, l2)
	mBase = m.M
	v114 = F_my_malloc(m, v108+v109+int32(874), int32(16))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L10
	} else {
		goto L33
	}
L25:
	;
	goto L24
L26:
	;
	v73 = v65 + int32(1)
	v74 = v41
	v75 = int32(192)
	goto L29
L28:
	;
	v91 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))) = uint8(v91)
	v93 = v82
	goto L25
L29:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v77)
	if v77 == int32(0) {
		v93 = v73
		goto L25
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	v81 = int32(1)
	v82 = v73 + v81
	v86 = v75 - v81
	if v86 != 0 {
		v73 = v82
		v74 = v74 + v81
		v75 = v86
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	if v114 == int32(0) {
		v293 = v105
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v119 = v114 + int32(864)
	if (v119^l2)&int32(3) != 0 {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	v234 = v232 + int32(1)
	v236 = v108 + int32(9)
	if v236 != 0 {
		goto L68
	} else {
		goto L69
	}
L36:
	;
	v232 = v227
	goto L35
L37:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))) = uint8(v205)
	if v205&int32(255) == int32(0) {
		goto L62
	} else {
		goto L63
	}
L38:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v203 = v119
	v204 = l2
	v205 = v125
	goto L37
L39:
	;
	goto L40
L40:
	;
	if l2&int32(3) == int32(0) {
		v174 = v119
		v175 = l2
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	v182 = int32(-2139062144)
	if (int32(16843008)-v179|v179)&v182 != v182 {
		v203 = v174
		v204 = v175
		v205 = v179
		goto L37
	} else {
		goto L58
	}
L42:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))) = uint8(v130)
	if v130 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v232 = v119
	goto L35
L44:
	;
	goto L45
L45:
	;
	v135 = v114 + int32(865)
	v137 = l2 + int32(1)
	if v137&int32(3) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v174 = v135
	v175 = v137
	goto L41
L47:
	;
	goto L48
L48:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v142)
	if v142 == int32(0) {
		v227 = v135
		goto L36
	} else {
		goto L49
	}
L49:
	;
	v147 = v114 + int32(866)
	v149 = l2 + int32(2)
	if v149&int32(3) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v174 = v147
	v175 = v149
	goto L41
L51:
	;
	goto L52
L52:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v154)
	if v154 == int32(0) {
		v227 = v147
		goto L36
	} else {
		goto L53
	}
L53:
	;
	v158 = int32(3)
	v159 = v114 + int32(867)
	v161 = l2 + v158
	if v161&v158 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v174 = v159
	v175 = v161
	goto L41
L55:
	;
	goto L56
L56:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))) = uint8(v166)
	if v166 == int32(0) {
		v227 = v159
		goto L36
	} else {
		goto L57
	}
L57:
	;
	v174 = v114 + int32(868)
	v175 = l2 + int32(4)
	goto L41
L58:
	;
	v186 = v174
	v187 = v175
	v188 = v179
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))) = v188
	v191 = int32(4)
	v192 = v186 + v191
	v195 = v187 + v191
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v199 = int32(-2139062144)
	if (int32(16843008)-v196|v196)&v199 == v199 {
		v186 = v192
		v187 = v195
		v188 = v196
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v203 = v192
	v204 = v195
	v205 = v196
	goto L37
L61:
	;
	goto L60
L62:
	;
	v232 = v203
	goto L35
L63:
	;
	goto L64
L64:
	;
	v216 = v204 + int32(1)
	v217 = v203
	goto L65
L65:
	;
	v218 = int32(1)
	v219 = v217 + v218
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))) = uint8(v220)
	if v220 != 0 {
		v216 = v216 + v218
		v217 = v219
		goto L65
	} else {
		goto L67
	}
L66:
	;
	v227 = v219
	goto L36
L67:
	;
	goto L66
L68:
	;
	base.MemoryCopy(m, v234, v14, v236)
	goto L70
L69:
	;
	goto L70
L70:
	;
	v238 = F_strlen(m, v234)
	mBase = m.M
	goto L71
L71:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v242 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 1592, 1))))
	v245 = v243
	goto L74
L73:
	;
	v245 = int32(1)
	goto L74
L74:
	;
	F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m, l0, v114, v234, v236, v238+v234+int32(1), v119, v245&int32(1))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L10
	} else {
		goto L75
	}
L75:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v250 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v258 != 0 {
		goto L82
	} else {
		goto L83
	}
L77:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v253 = F__ZN11TABLE_SHARE26init_from_binary_frm_imageEP3THDbPKhmS3_m(m, v114, l0, int32(0), v250, v252)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L10
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v256 = F__Z14open_table_defP3THDP11TABLE_SHAREj(m, l0, v114, int32(9))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L10
	} else {
		goto L81
	}
L80:
	;
	v258 = v253
	goto L76
L81:
	;
	v258 = v256
	goto L76
L82:
	;
	F__ZN11TABLE_SHARE7destroyEv(m, v114)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L10
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v263 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 856, 4))) = v263
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 840, 4))) = v263
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v267 == v263 {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	F_my_free(m, v114)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L10
	} else {
		goto L86
	}
L86:
	;
	v293 = v105
	goto L1
L87:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412704, 0, 4)))
	v274 = F_my_malloc(m, int32(4), int32(16))
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L10
	} else {
		goto L90
	}
L88:
	;
	v282 = v267
	goto L89
L89:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 848, 4))) = v283
	if v283 != 0 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v274
	if v274 == int32(0) {
		v293 = v105
		goto L1
	} else {
		goto L91
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4))) = int32(0)
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	v282 = v281
	goto L89
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 852, 4))) = v114 + int32(848)
	goto L94
L93:
	;
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 852, 4))) = v282
	v293 = v114
	goto L1
L95:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10344, 4))) = v299 | int32(4096)
	v303 = F__ZN3THD20open_temporary_tableEP15TMP_TABLE_SHARERK15Lex_ident_table(m, l0, v293, l4)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L10
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	return int32(0)
L98:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10344, 4))) = v305 & int32(-4097)
	if v303 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 852, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 848, 4)))
	if v312 != 0 {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	goto L101
L101:
	;
	if l5 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 852, 4))) = v311
	goto L104
L103:
	;
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))) = v312
	F__ZN11TABLE_SHARE7destroyEv(m, v293)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L10
	} else {
		goto L105
	}
L105:
	;
	F_my_free(m, v293)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L10
	} else {
		goto L106
	}
L106:
	;
	return int32(0)
L107:
	;
	return v303
L108:
	;
	goto L109
L109:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 152, 4)))
	if v324 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	return v303
L111:
	;
	goto L112
L112:
	;
	v329 = F__Z29open_and_lock_internal_tablesP5TABLEb(m, v303, int32(1))
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L10
	} else {
		goto L113
	}
L113:
	;
	if v329 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	return v303
L115:
	;
	goto L116
L116:
	;
	v334 = int32(0)
	v336 = F__ZN3THD20drop_temporary_tableEP5TABLEPbb(m, l0, v303, v334, v334)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L10
	} else {
		goto L117
	}
L117:
	;
	goto L97
}
func F__ZN3THD27make_string_literal_charsetERK27Lex_string_with_metadata_stPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v6 != 0 {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v26 = F_alloc_root(m, v24, int32(84))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v26 == int32(0) {
				return int32(0)
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v40 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v26, l0, v38, v39, l2)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 4))) = int32(16782880)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(16782000)
					return v40
				}
			}
		}
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1884, 1))))
		if v7&int32(1) == int32(0) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v26 = F_alloc_root(m, v24, int32(84))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v26 == int32(0) {
					return int32(0)
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v40 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v26, l0, v38, v39, l2)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 4))) = int32(16782880)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(16782000)
						return v40
					}
				}
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v14 = F_alloc_root(m, v12, int32(84))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v14 == int32(0) {
					return int32(0)
				} else {
					v51 = F__ZN4ItemC2EP3THD(m, v14, l0)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 4))) = int32(16278920)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(16278044)
					v56 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 74, 1))) = uint8(v56)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 56, 4))) = int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 52, 4))) = int32(8760815)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 8))) = int64(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))) = l2
					v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 68, 2))))
					v69 = v67 | v56
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 68, 2))) = uint16(v69)
					return v51
				}
			}
		}
	}
}
func F__ZN3THD29report_collected_unit_resultsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int64
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v192 int64
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int64
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int64
	_ = v205
	var v206 int32
	_ = v206
	var v207 int64
	_ = v207
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	v2 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(48)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16548, 4)))
	if v16 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(48)
	return base.B2i32(v16 != int32(0))
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = int32(18584248)
	v21 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v14 + int32(36)
	F_init_alloc_root(m, v21, v14, int32(2048), int32(4096), v21)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v35 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v35
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v35
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v14
	goto L5
L5:
	;
	v43 = F_alloc_root(m, v14, int32(96))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v43 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L3
	} else {
		goto L9
	}
L8:
	;
	goto L6
L9:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L10:
	;
	v51 = F__ZN4ItemC2EP3THD(m, v43, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 88, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 4))) = int32(16265600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(16264724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 56, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 52, 4))) = int32(8695533)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = int32(21)
	goto L12
L11:
	;
	goto L12
L12:
	;
	goto L13
L13:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v71 = F_alloc_root(m, v69, int32(8))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v71 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L3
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
	goto L22
L19:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(0)
	goto L18
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(18584248)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v71
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v90
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4))) = v92 + int32(1)
	goto L18
L22:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v98 = F_alloc_root(m, v96, int32(96))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v98 != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L3
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	v106 = F__ZN4ItemC2EP3THD(m, v98, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 88, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 80, 4))) = int32(16265600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(16264724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 56, 4))) = int32(13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 52, 4))) = int32(8458458)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4))) = int32(21)
	goto L29
L28:
	;
	goto L29
L29:
	;
	goto L30
L30:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v126 = F_alloc_root(m, v124, int32(8))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v126 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L3
	} else {
		goto L34
	}
L33:
	;
	goto L31
L34:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L35:
	;
	v152 = l0 + int32(1624)
	v156 = F__ZN8Protocol24send_result_set_metadataEP4ListI4ItemEj(m, v152, v14+int32(36), int32(3))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L3
	} else {
		goto L40
	}
L36:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = int32(0)
	goto L35
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = int32(18584248)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v126
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v145
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4))) = v147 + int32(1)
	goto L35
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v37
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v40
	F_free_root(m, v222, int32(0))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L3
	} else {
		goto L54
	}
L40:
	;
	if v156 != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16548, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
	if v159 == int32(0) {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	v165 = v158
	v166 = v2
	v167 = int64(0)
	goto L43
L43:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 16, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 36, 4)))
	v178 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 4))) = v177 + v178
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 36, 4)))
	v183 = v181 + v178
	if v183 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L39
L45:
	;
	v191 = v173 + v174*v166
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8)))
	v194 = F__ZN15Protocol_binary14store_longlongExb(m, v152, v192, int32(1))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L3
	} else {
		goto L49
	}
L46:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 4, 4)))
	base.MemoryFill(m, v185, int32(0), v183)
	goto L48
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 4))) = int32(0)
	goto L45
L49:
	;
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 8)))
	v198 = F__ZN15Protocol_binary14store_longlongExb(m, v152, v196, int32(1))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L3
	} else {
		goto L50
	}
L50:
	;
	v200 = F__ZN15Protocol_binary5writeEv(m, v152)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L3
	} else {
		goto L51
	}
L51:
	;
	if v200 != 0 {
		goto L39
	} else {
		goto L52
	}
L52:
	;
	v205 = v167 + int64(1)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16548, 4)))
	v207 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4))))
	if base.Ui64(v205) < base.Ui64(v207) {
		v165 = v206
		v166 = v166 + int32(1)
		v167 = v205
		goto L43
	} else {
		goto L53
	}
L53:
	;
	goto L44
L54:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16548, 4)))
	if v227 == int32(0) {
		goto L1
	} else {
		goto L55
	}
L55:
	;
	F_delete_dynamic(m, v227)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L3
	} else {
		goto L56
	}
L56:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16548, 4)))
	F_my_free(m, v232)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L3
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16548, 4))) = int32(0)
	goto L1
}
func F__ZN3fmt3v1212report_errorEPKc(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	v4 = m.G0
	v6 = F___cxa_allocate_exception(m, int32(8))
	v7 = m.ExcPending
	if v7 != 0 {
		v10 = int32(0)
		v11 = int32(m.ExcTag)
		v12 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v4
		F___cxa_free_exception(m, v10)
		v16 = m.ExcPending
		if v16 != 0 {
		} else {
			{
				m.ExcTag = uint32(v11)
				m.ExcVals[0] = uint64(v12)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v8 = F__ZN3fmt3v1212format_errorCI2St13runtime_errorEPKc(m, v6, l0)
		v9 = m.ExcPending
		if v9 != 0 {
			v10 = v6
			v11 = int32(m.ExcTag)
			v12 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v4
			F___cxa_free_exception(m, v10)
			v16 = m.ExcPending
			if v16 != 0 {
			} else {
				{
					m.ExcTag = uint32(v11)
					m.ExcVals[0] = uint64(v12)
					m.ExcPending = 1
				}
			}
			return
		} else {
			F___cxa_throw(m, v8, int32(16523752), int32(70))
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZN3fmt3v126detail14digit_groupingIcED2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	v2 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	if v2 < int32(0) {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v6 == int32(0) {
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v10 == int32(0) {
			} else {
				v14 = F_malloc_usable_size(m, v6)
				mBase = m.M
				v17 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v14))
			}
		}
		F_dlfree(m, v6)
		mBase = m.M
	} else {
	}
	v19 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v19 < int32(0) {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v23 == int32(0) {
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v27 == int32(0) {
			} else {
				v31 = F_malloc_usable_size(m, v23)
				mBase = m.M
				v34 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v31))
			}
		}
		F_dlfree(m, v23)
		mBase = m.M
	} else {
	}
	return
}
func F__ZN3fmt3v126detail14format_decimalIcoNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v53 int64
	_ = v53
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v76 int64
	_ = v76
	var v83 int64
	_ = v83
	var v84 int64
	_ = v84
	var v85 int64
	_ = v85
	var v86 int64
	_ = v86
	var v87 int64
	_ = v87
	var v90 int64
	_ = v90
	var v91 int64
	_ = v91
	var v94 int64
	_ = v94
	var v96 int64
	_ = v96
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v118 int64
	_ = v118
	var v119 int64
	_ = v119
	var v123 int64
	_ = v123
	var v128 int64
	_ = v128
	var v129 int64
	_ = v129
	var v133 int64
	_ = v133
	var v135 int64
	_ = v135
	var v153 int64
	_ = v153
	var v154 int64
	_ = v154
	var v158 int64
	_ = v158
	var v160 int64
	_ = v160
	var v163 int64
	_ = v163
	var v170 int64
	_ = v170
	var v171 int64
	_ = v171
	var v172 int64
	_ = v172
	var v173 int64
	_ = v173
	var v174 int64
	_ = v174
	var v177 int64
	_ = v177
	var v178 int64
	_ = v178
	var v181 int64
	_ = v181
	var v183 int64
	_ = v183
	var v187 int64
	_ = v187
	var v188 int64
	_ = v188
	var v205 int64
	_ = v205
	var v206 int64
	_ = v206
	var v210 int64
	_ = v210
	var v215 int64
	_ = v215
	var v216 int64
	_ = v216
	var v220 int64
	_ = v220
	var v222 int64
	_ = v222
	var v240 int64
	_ = v240
	var v241 int64
	_ = v241
	var v245 int64
	_ = v245
	var v249 int64
	_ = v249
	var v250 int64
	_ = v250
	var v255 int64
	_ = v255
	var v271 int64
	_ = v271
	var v275 int64
	_ = v275
	var v278 int32
	_ = v278
	var v281 int64
	_ = v281
	var v282 int64
	_ = v282
	var v289 int32
	_ = v289
	var v290 int64
	_ = v290
	var v291 int64
	_ = v291
	var v292 int64
	_ = v292
	var v293 int64
	_ = v293
	var v298 int64
	_ = v298
	var v301 int64
	_ = v301
	var v304 int64
	_ = v304
	var v307 int64
	_ = v307
	var v308 int64
	_ = v308
	var v312 int64
	_ = v312
	var v319 int64
	_ = v319
	var v331 int64
	_ = v331
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v342 int64
	_ = v342
	var v346 int32
	_ = v346
	var v348 int64
	_ = v348
	var v349 int64
	_ = v349
	var v350 int32
	_ = v350
	var v371 int32
	_ = v371
	var v378 int32
	_ = v378
	var v390 int64
	_ = v390
	var v391 int64
	_ = v391
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int64
	_ = v400
	var v401 int64
	_ = v401
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v424 int64
	_ = v424
	var v431 int64
	_ = v431
	var v432 int64
	_ = v432
	var v433 int64
	_ = v433
	var v434 int64
	_ = v434
	var v435 int64
	_ = v435
	var v438 int64
	_ = v438
	var v439 int64
	_ = v439
	var v442 int64
	_ = v442
	var v444 int64
	_ = v444
	var v448 int64
	_ = v448
	var v449 int64
	_ = v449
	var v466 int64
	_ = v466
	var v467 int64
	_ = v467
	var v471 int64
	_ = v471
	var v476 int64
	_ = v476
	var v477 int64
	_ = v477
	var v481 int64
	_ = v481
	var v483 int64
	_ = v483
	var v501 int64
	_ = v501
	var v502 int64
	_ = v502
	var v506 int64
	_ = v506
	var v508 int64
	_ = v508
	var v511 int64
	_ = v511
	var v518 int64
	_ = v518
	var v519 int64
	_ = v519
	var v520 int64
	_ = v520
	var v521 int64
	_ = v521
	var v522 int64
	_ = v522
	var v525 int64
	_ = v525
	var v526 int64
	_ = v526
	var v529 int64
	_ = v529
	var v531 int64
	_ = v531
	var v535 int64
	_ = v535
	var v536 int64
	_ = v536
	var v553 int64
	_ = v553
	var v554 int64
	_ = v554
	var v558 int64
	_ = v558
	var v563 int64
	_ = v563
	var v564 int64
	_ = v564
	var v568 int64
	_ = v568
	var v570 int64
	_ = v570
	var v588 int64
	_ = v588
	var v589 int64
	_ = v589
	var v593 int64
	_ = v593
	var v597 int64
	_ = v597
	var v598 int64
	_ = v598
	var v603 int64
	_ = v603
	var v619 int64
	_ = v619
	var v623 int64
	_ = v623
	var v626 int32
	_ = v626
	var v629 int64
	_ = v629
	var v630 int64
	_ = v630
	var v636 int64
	_ = v636
	var v637 int64
	_ = v637
	var v638 int64
	_ = v638
	var v639 int64
	_ = v639
	var v644 int64
	_ = v644
	var v647 int64
	_ = v647
	var v650 int64
	_ = v650
	var v653 int64
	_ = v653
	var v654 int64
	_ = v654
	var v658 int64
	_ = v658
	var v665 int64
	_ = v665
	var v677 int64
	_ = v677
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v688 int64
	_ = v688
	var v692 int32
	_ = v692
	var v694 int64
	_ = v694
	var v695 int64
	_ = v695
	var v698 int32
	_ = v698
	var v717 int32
	_ = v717
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	v10 = m.G0
	v12 = v10 - int32(112)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = v14 + l3
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v16) < base.Ui32(v15) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v12 + int32(112)
	return
L2:
	;
	if base.B2i32(l2 == int64(0))&base.B2i32(base.Ui64(l1) < base.Ui64(int64(100))) != 0 {
		goto L67
	} else {
		goto L68
	}
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v18].(func(*base.Module, int32, int32))(m, l0, v15)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v25 = v15
	v26 = v14
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v28 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L6:
	;
	return
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v22 = v21 + l3
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v23) < base.Ui32(v22) {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v25 = v22
	v26 = v21
	goto L5
L9:
	;
	v31 = v28 + v26
	if base.B2i32(l2 == int64(0))&base.B2i32(base.Ui64(l1) < base.Ui64(int64(100))) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v42 = l1
	v43 = l2
	v44 = l3
	goto L13
L11:
	;
	v348 = l1
	v349 = l2
	v350 = l3
	goto L12
L12:
	;
	if base.B2i32(v349 == int64(0))&base.B2i32(base.Ui64(v348) < base.Ui64(int64(10))) == int32(0) {
		goto L63
	} else {
		goto L64
	}
L13:
	;
	v51 = v12 + int32(48)
	v52 = int64(100)
	v53 = int64(0)
	v62 = m.G0
	v63 = int32(16)
	v64 = v62 - v63
	m.G0 = v64
	v66 = m.G0
	v68 = v66 - v63
	m.G0 = v68
	if v43 == v53 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v348 = v290
	v349 = v291
	v350 = v339
	goto L12
L15:
	;
	v289 = v12 + int32(32)
	v290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 8)))
	v291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8)))
	v292 = int64(100)
	v293 = int64(0)
	v298 = int64(32)
	v301 = int64(base.Ui64(v290) >> (uint(v298) % 64))
	v304 = int64(4294967295)
	v307 = v290 & v304
	v308 = v292 * v307
	v312 = int64(base.Ui64(v308)>>(uint(v298)%64)) + v292*v301
	v319 = v307*v293 + v312&v304
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 8, 8))) = v290*v293 + v291*v292 + v293*v301 + int64(base.Ui64(v312)>>(uint(v298)%64)) + int64(base.Ui64(v319)>>(uint(v298)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 8))) = v308&v304 | v319<<(uint(v298)%64)
	goto L58
L16:
	;
	v74 = base.B2i32(base.Ui64(v52) <= base.Ui64(v42))
	goto L18
L17:
	;
	v74 = int32(1)
	goto L18
L18:
	;
	if v74 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if base.Ui64(v43) < base.Ui64(v52) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v271 = v53
	v275 = v53
	goto L21
L21:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8))) = v275
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 8))) = v271
	v278 = int32(16)
	m.G0 = v68 + v278
	v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 8)))
	v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8))) = v282
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 8))) = v281
	m.G0 = v64 + v278
	goto L15
L22:
	;
	v271 = v255
	v275 = v249 + v250<<(uint(int64(32))%64)
	goto L21
L23:
	;
	v76 = base.I64_clz(v52)
	v83 = v43<<(uint(v76)%64) | int64(base.Ui64(int64(base.Ui64(v42)>>(uint(int64(1))%64)))>>(uint(v76^int64(-1))%64))
	v84 = v52 << (uint(v76) % 64)
	v85 = int64(32)
	v86 = int64(base.Ui64(v84) >> (uint(v85) % 64))
	v87 = base.I64_div_u_s(v83, v86)
	v90 = v42 << (uint(v76) % 64)
	v91 = int64(4294967295)
	v94 = int64(base.Ui64(v90) >> (uint(v85) % 64))
	v96 = v84 & v91
	v100 = v83 - v87*v86
	v101 = v87
	goto L26
L24:
	;
	goto L25
L25:
	;
	v160 = base.I64_div_u_s(v43, v52)
	v163 = base.I64_clz(v52)
	v170 = (v43-v160*v52)<<(uint(v163)%64) | int64(base.Ui64(int64(base.Ui64(v42)>>(uint(int64(1))%64)))>>(uint(v163^int64(-1))%64))
	v171 = v52 << (uint(v163) % 64)
	v172 = int64(32)
	v173 = int64(base.Ui64(v171) >> (uint(v172) % 64))
	v174 = base.I64_div_u_s(v170, v173)
	v177 = v42 << (uint(v163) % 64)
	v178 = int64(4294967295)
	v181 = int64(base.Ui64(v177) >> (uint(v172) % 64))
	v183 = v171 & v178
	v187 = v170 - v174*v173
	v188 = v174
	goto L42
L26:
	;
	if base.Ui64(v101) <= base.Ui64(int64(4294967295)) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v128 = v94 | v83<<(uint(int64(32))%64) - v123*v84
	v129 = base.I64_div_u_s(v128, v86)
	v133 = v128 - v129*v86
	v135 = v129
	goto L34
L28:
	;
	goto L27
L29:
	;
	if base.Ui64(v101*v96) <= base.Ui64(v100<<(uint(int64(32))%64)|v94) {
		v123 = v101
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v118 = v101 - int64(1)
	v119 = v86 + v100
	if base.Ui64(v119) < base.Ui64(int64(4294967296)) {
		v100 = v119
		v101 = v118
		goto L26
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	v123 = v118
	goto L28
L34:
	;
	if base.Ui64(v135) <= base.Ui64(int64(4294967295)) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v249 = v158
	v250 = v123
	v255 = int64(0)
	goto L22
L36:
	;
	goto L35
L37:
	;
	if base.Ui64(v135*v96) <= base.Ui64(v133<<(uint(int64(32))%64)|v90&v91) {
		v158 = v135
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v153 = v135 - int64(1)
	v154 = v133 + v86
	if base.Ui64(v154) < base.Ui64(int64(4294967296)) {
		v133 = v154
		v135 = v153
		goto L34
	} else {
		goto L41
	}
L40:
	;
	goto L39
L41:
	;
	v158 = v153
	goto L36
L42:
	;
	if base.Ui64(v188) <= base.Ui64(int64(4294967295)) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v215 = v170<<(uint(int64(32))%64) | v181 - v210*v171
	v216 = base.I64_div_u_s(v215, v173)
	v220 = v215 - v216*v173
	v222 = v216
	goto L50
L44:
	;
	goto L43
L45:
	;
	if base.Ui64(v188*v183) <= base.Ui64(v187<<(uint(int64(32))%64)|v181) {
		v210 = v188
		goto L44
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v205 = v188 - int64(1)
	v206 = v173 + v187
	if base.Ui64(v206) < base.Ui64(int64(4294967296)) {
		v187 = v206
		v188 = v205
		goto L42
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	v210 = v205
	goto L44
L50:
	;
	if base.Ui64(v222) <= base.Ui64(int64(4294967295)) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	v249 = v245
	v250 = v210
	v255 = v160
	goto L22
L52:
	;
	goto L51
L53:
	;
	if base.Ui64(v222*v183) <= base.Ui64(v220<<(uint(int64(32))%64)|v177&v178) {
		v245 = v222
		goto L52
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v240 = v222 - int64(1)
	v241 = v220 + v173
	if base.Ui64(v241) < base.Ui64(int64(4294967296)) {
		v220 = v241
		v222 = v240
		goto L50
	} else {
		goto L57
	}
L56:
	;
	goto L55
L57:
	;
	v245 = v240
	goto L52
L58:
	;
	v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8)))
	v336 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v42-v331)<<(uint(int32(1))%32))), 16599538, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+(v31-int32(2)))), 0, 2))) = uint16(v336)
	v339 = v44 - int32(2)
	v342 = int64(0)
	if v43 == v342 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v346 = base.B2i32(base.Ui64(int64(9999)) < base.Ui64(v42))
	goto L61
L60:
	;
	v346 = base.B2i32(v43 != v342)
	goto L61
L61:
	;
	if v346 != 0 {
		v42 = v290
		v43 = v291
		v44 = v339
		goto L13
	} else {
		goto L62
	}
L62:
	;
	goto L14
L63:
	;
	v371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v348)<<(uint(int32(1))%32)+int32(16599538))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+v31-int32(2))), 0, 2))) = uint16(v371)
	goto L1
L64:
	;
	goto L65
L65:
	;
	v378 = base.I32_wrap_i64(v348) | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+v31-int32(1))), 0, 1))) = uint8(v378)
	goto L1
L66:
	;
	if base.B2i32(v695 == int64(0))&base.B2i32(base.Ui64(v694) < base.Ui64(int64(10))) == int32(0) {
		goto L121
	} else {
		goto L122
	}
L67:
	;
	v694 = l1
	v695 = l2
	v698 = l3
	goto L66
L68:
	;
	goto L69
L69:
	;
	v390 = l1
	v391 = l2
	v394 = l3
	goto L70
L70:
	;
	v398 = int32(16)
	v399 = v12 + v398
	v400 = int64(100)
	v401 = int64(0)
	v410 = m.G0
	v412 = v410 - v398
	m.G0 = v412
	v414 = m.G0
	v416 = v414 - v398
	m.G0 = v416
	if v391 == v401 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	v694 = v636
	v695 = v637
	v698 = v685
	goto L66
L72:
	;
	v636 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8)))
	v637 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8)))
	v638 = int64(100)
	v639 = int64(0)
	v644 = int64(32)
	v647 = int64(base.Ui64(v636) >> (uint(v644) % 64))
	v650 = int64(4294967295)
	v653 = v636 & v650
	v654 = v638 * v653
	v658 = int64(base.Ui64(v654)>>(uint(v644)%64)) + v638*v647
	v665 = v653*v639 + v658&v650
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v636*v639 + v637*v638 + v639*v647 + int64(base.Ui64(v658)>>(uint(v644)%64)) + int64(base.Ui64(v665)>>(uint(v644)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v654&v650 | v665<<(uint(v644)%64)
	goto L115
L73:
	;
	v422 = base.B2i32(base.Ui64(v400) <= base.Ui64(v390))
	goto L75
L74:
	;
	v422 = int32(1)
	goto L75
L75:
	;
	if v422 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	if base.Ui64(v391) < base.Ui64(v400) {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	v619 = v401
	v623 = v401
	goto L78
L78:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 8))) = v623
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 8, 8))) = v619
	v626 = int32(16)
	m.G0 = v416 + v626
	v629 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 8, 8)))
	v630 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 8))) = v630
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 8, 8))) = v629
	m.G0 = v412 + v626
	goto L72
L79:
	;
	v619 = v603
	v623 = v597 + v598<<(uint(int64(32))%64)
	goto L78
L80:
	;
	v424 = base.I64_clz(v400)
	v431 = v391<<(uint(v424)%64) | int64(base.Ui64(int64(base.Ui64(v390)>>(uint(int64(1))%64)))>>(uint(v424^int64(-1))%64))
	v432 = v400 << (uint(v424) % 64)
	v433 = int64(32)
	v434 = int64(base.Ui64(v432) >> (uint(v433) % 64))
	v435 = base.I64_div_u_s(v431, v434)
	v438 = v390 << (uint(v424) % 64)
	v439 = int64(4294967295)
	v442 = int64(base.Ui64(v438) >> (uint(v433) % 64))
	v444 = v432 & v439
	v448 = v431 - v435*v434
	v449 = v435
	goto L83
L81:
	;
	goto L82
L82:
	;
	v508 = base.I64_div_u_s(v391, v400)
	v511 = base.I64_clz(v400)
	v518 = (v391-v508*v400)<<(uint(v511)%64) | int64(base.Ui64(int64(base.Ui64(v390)>>(uint(int64(1))%64)))>>(uint(v511^int64(-1))%64))
	v519 = v400 << (uint(v511) % 64)
	v520 = int64(32)
	v521 = int64(base.Ui64(v519) >> (uint(v520) % 64))
	v522 = base.I64_div_u_s(v518, v521)
	v525 = v390 << (uint(v511) % 64)
	v526 = int64(4294967295)
	v529 = int64(base.Ui64(v525) >> (uint(v520) % 64))
	v531 = v519 & v526
	v535 = v518 - v522*v521
	v536 = v522
	goto L99
L83:
	;
	if base.Ui64(v449) <= base.Ui64(int64(4294967295)) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	v476 = v442 | v431<<(uint(int64(32))%64) - v471*v432
	v477 = base.I64_div_u_s(v476, v434)
	v481 = v476 - v477*v434
	v483 = v477
	goto L91
L85:
	;
	goto L84
L86:
	;
	if base.Ui64(v449*v444) <= base.Ui64(v448<<(uint(int64(32))%64)|v442) {
		v471 = v449
		goto L85
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v466 = v449 - int64(1)
	v467 = v434 + v448
	if base.Ui64(v467) < base.Ui64(int64(4294967296)) {
		v448 = v467
		v449 = v466
		goto L83
	} else {
		goto L90
	}
L89:
	;
	goto L88
L90:
	;
	v471 = v466
	goto L85
L91:
	;
	if base.Ui64(v483) <= base.Ui64(int64(4294967295)) {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	v597 = v506
	v598 = v471
	v603 = int64(0)
	goto L79
L93:
	;
	goto L92
L94:
	;
	if base.Ui64(v483*v444) <= base.Ui64(v481<<(uint(int64(32))%64)|v438&v439) {
		v506 = v483
		goto L93
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v501 = v483 - int64(1)
	v502 = v481 + v434
	if base.Ui64(v502) < base.Ui64(int64(4294967296)) {
		v481 = v502
		v483 = v501
		goto L91
	} else {
		goto L98
	}
L97:
	;
	goto L96
L98:
	;
	v506 = v501
	goto L93
L99:
	;
	if base.Ui64(v536) <= base.Ui64(int64(4294967295)) {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	v563 = v518<<(uint(int64(32))%64) | v529 - v558*v519
	v564 = base.I64_div_u_s(v563, v521)
	v568 = v563 - v564*v521
	v570 = v564
	goto L107
L101:
	;
	goto L100
L102:
	;
	if base.Ui64(v536*v531) <= base.Ui64(v535<<(uint(int64(32))%64)|v529) {
		v558 = v536
		goto L101
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v553 = v536 - int64(1)
	v554 = v521 + v535
	if base.Ui64(v554) < base.Ui64(int64(4294967296)) {
		v535 = v554
		v536 = v553
		goto L99
	} else {
		goto L106
	}
L105:
	;
	goto L104
L106:
	;
	v558 = v553
	goto L101
L107:
	;
	if base.Ui64(v570) <= base.Ui64(int64(4294967295)) {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	v597 = v593
	v598 = v558
	v603 = v508
	goto L79
L109:
	;
	goto L108
L110:
	;
	if base.Ui64(v570*v531) <= base.Ui64(v568<<(uint(int64(32))%64)|v525&v526) {
		v593 = v570
		goto L109
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v588 = v570 - int64(1)
	v589 = v568 + v521
	if base.Ui64(v589) < base.Ui64(int64(4294967296)) {
		v568 = v589
		v570 = v588
		goto L107
	} else {
		goto L114
	}
L113:
	;
	goto L112
L114:
	;
	v593 = v588
	goto L109
L115:
	;
	v677 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	v682 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v390-v677)<<(uint(int32(1))%32))), 16599538, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394+(v12+int32(62)))), 0, 2))) = uint16(v682)
	v685 = v394 - int32(2)
	v688 = int64(0)
	if v391 == v688 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v692 = base.B2i32(base.Ui64(int64(9999)) < base.Ui64(v390))
	goto L118
L117:
	;
	v692 = base.B2i32(v391 != v688)
	goto L118
L118:
	;
	if v692 != 0 {
		v390 = v636
		v391 = v637
		v394 = v685
		goto L70
	} else {
		goto L119
	}
L119:
	;
	goto L71
L120:
	;
	v727 = v12 - int32(-64)
	v731 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v727, v727+l3, l0)
	mBase = m.M
	v732 = m.ExcPending
	if v732 != 0 {
		goto L6
	} else {
		goto L124
	}
L121:
	;
	v717 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v694)<<(uint(int32(1))%32)+int32(16599538))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v698+int32(62))), 0, 2))) = uint16(v717)
	goto L120
L122:
	;
	goto L123
L123:
	;
	v724 = base.I32_wrap_i64(v694) | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v698+int32(63))), 0, 1))) = uint8(v724)
	goto L120
L124:
	;
	goto L1
}
func F__ZN3fmt3v126detail15format_hexfloatIdTnNSt3__29enable_ifIXntsr16is_double_doubleIT_EE5valueEiE4typeELi0EEEvS5_NS0_12format_specsERNS1_6bufferIcEE(m *base.Module, l0 float64, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v58 int64
	_ = v58
	var v63 int64
	_ = v63
	var v66 int64
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v89 int64
	_ = v89
	var v107 int32
	_ = v107
	var v112 int64
	_ = v112
	var v121 int32
	_ = v121
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v152 int32
	_ = v152
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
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
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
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
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v319 int32
	_ = v319
	var v320, v320__h uint64
	_, _ = v320, v320__h
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v344 int32
	_ = v344
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v406 int32
	_ = v406
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v472 int32
	_ = v472
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v524 int32
	_ = v524
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v645 int64
	_ = v645
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	v4 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v25 = base.I64_reinterpret_f64(l0)
	v27 = v25 & int64(4503599627370495)
	v31 = v25 & int64(9218868437227405312)
	v33 = base.B2i32(v31 == int64(0))
	if v31 == int64(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v34 = v27
	goto L3
L2:
	;
	v34 = v27 | int64(4503599627370496)
	goto L3
L3:
	;
	v39 = base.I32_wrap_i64(int64(base.Ui64(v31)>>(uint(int64(52))%64))) - int32(1023)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(int32(12)) < base.Ui32(v40) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v66 = v34
	v68 = int32(13)
	goto L6
L5:
	;
	v46 = v40 << (uint(int32(2)) % 32)
	if int64(base.Ui64(v34)>>(uint(base.I64_extend_i32_u(int32(48)-v46))%64))&int64(8) != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v31 == int64(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v58 = int64(1) << (uint(base.I64_extend_i32_u(int32(52)-v46)) % 64)
	v63 = (v58 + v34) & (int64(0) - v58)
	goto L9
L8:
	;
	v63 = v34
	goto L9
L9:
	;
	v66 = v63
	v68 = v40
	goto L6
L10:
	;
	v70 = int32(-1022)
	goto L12
L11:
	;
	v70 = v39
	goto L12
L12:
	;
	v71 = int64(3472328296227680304)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8))) = v71
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v71
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v79 = v77 & int32(4096)
	if v79 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v80 = int32(8769798)
	goto L15
L14:
	;
	v80 = int32(8609820)
	goto L15
L15:
	;
	v84 = v23 | int32(13)
	v89 = v66
	goto L16
L16:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+base.I32_wrap_i64(v89)&int32(15))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))) = uint8(v107)
	v112 = int64(base.Ui64(v89) >> (uint(int64(4)) % 64))
	if v112 != int64(0) {
		v84 = v84 - int32(1)
		v89 = v112
		goto L16
	} else {
		goto L18
	}
L17:
	;
	if v68 == int32(0) {
		v152 = v4
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L17
L19:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v165 = v163 + int32(1)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v166) < base.Ui32(v165) {
		goto L27
	} else {
		goto L28
	}
L20:
	;
	v121 = v68
	goto L21
L21:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v23)), 0, 1))))
	if v138 != int32(48) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v152 = v4
	goto L19
L23:
	;
	v152 = v121
	goto L19
L24:
	;
	goto L25
L25:
	;
	v142 = v121 - int32(1)
	if v142 != 0 {
		v121 = v142
		goto L21
	} else {
		goto L26
	}
L26:
	;
	goto L22
L27:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	m.T0[v168].(func(*base.Module, int32, int32))(m, l2, v165)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v174 = v163
	v175 = v165
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v175
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v179 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+v174)), 0, 1))) = uint8(v179)
	if v79 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	return
L31:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v174 = v171
	v175 = v171 + int32(1)
	goto L29
L32:
	;
	v183 = int32(88)
	goto L34
L33:
	;
	v183 = int32(120)
	goto L34
L34:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v186 = v184 + int32(1)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v187) < base.Ui32(v186) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	m.T0[v189].(func(*base.Module, int32, int32))(m, l2, v186)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L30
	} else {
		goto L38
	}
L36:
	;
	v195 = v184
	v196 = v186
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v196
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v195)), 0, 1))) = uint8(v183)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v203 = v201 + int32(1)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v204) < base.Ui32(v203) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v195 = v192
	v196 = v192 + int32(1)
	goto L37
L39:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	m.T0[v206].(func(*base.Module, int32, int32))(m, l2, v203)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L30
	} else {
		goto L42
	}
L40:
	;
	v212 = v201
	v213 = v203
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v213
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v212)), 0, 1))) = uint8(v217)
	v222 = int32(0)
	if base.B2i32(v152|v77&int32(8192) == v222)&base.B2i32(v40 <= v152) == v222 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v212 = v209
	v213 = v209 + int32(1)
	goto L41
L43:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v230 = v228 + int32(1)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v231) < base.Ui32(v230) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	if v152 != 0 {
		goto L50
	} else {
		goto L51
	}
L46:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	m.T0[v233].(func(*base.Module, int32, int32))(m, l2, v230)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L30
	} else {
		goto L49
	}
L47:
	;
	v239 = v228
	v240 = v230
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v240
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v244 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v239)), 0, 1))) = uint8(v244)
	goto L45
L49:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v239 = v236
	v240 = v236 + int32(1)
	goto L48
L50:
	;
	v249 = v23 | int32(1)
	v250 = v249 + v152
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v253 = v251
	v262 = v249
	goto L53
L51:
	;
	goto L52
L52:
	;
	if v152 < v40 {
		goto L84
	} else {
		goto L85
	}
L53:
	;
	v272 = v250 - v262
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v273-v253) < base.Ui32(v272) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	m.T0[v277].(func(*base.Module, int32, int32))(m, l2, v253+v272)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L30
	} else {
		goto L58
	}
L56:
	;
	v285 = v253
	v287 = v272
	goto L57
L57:
	;
	if v287 != 0 {
		goto L62
	} else {
		goto L63
	}
L58:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v282 = v280 - v281
	if base.Ui32(v272) < base.Ui32(v282) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v284 = v272
	goto L61
L60:
	;
	v284 = v282
	goto L61
L61:
	;
	v285 = v281
	v287 = v284
	goto L57
L62:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v289 = v288 + v285
	v290 = int32(0)
	if base.Ui32(v287) < base.Ui32(int32(16)) {
		v344 = v290
		goto L66
	} else {
		goto L67
	}
L63:
	;
	v493 = v285
	goto L64
L64:
	;
	v494 = v493 + v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v494
	v496 = v287 + v262
	if v496 != v250 {
		v253 = v494
		v262 = v496
		goto L53
	} else {
		goto L83
	}
L65:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v493 = v472
	goto L64
L66:
	;
	v351 = v287 & int32(3)
	if v351 != 0 {
		goto L73
	} else {
		goto L74
	}
L67:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v262-(v285+v288)) {
		v344 = v290
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v298 = v287 & int32(-16)
	v300 = v262
	v303 = v289
	v306 = v298
	goto L69
L69:
	;
	v319 = int32(0)
	base.Simd_p_fx0(m, v300, v303)
	v323 = int32(16)
	v328 = v306 - v323
	if v328 != 0 {
		v300 = v300 + v323
		v303 = v303 + v323
		v306 = v328
		goto L69
	} else {
		goto L71
	}
L70:
	;
	if v287 == v298 {
		goto L65
	} else {
		goto L72
	}
L71:
	;
	goto L70
L72:
	;
	v344 = v298
	goto L66
L73:
	;
	v353 = v344
	v356 = v351
	goto L76
L74:
	;
	v381 = v344
	goto L75
L75:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v344-v287) {
		goto L65
	} else {
		goto L79
	}
L76:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+v262)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+v289)), 0, 1))) = uint8(v374)
	v376 = int32(1)
	v377 = v353 + v376
	v379 = v356 - v376
	if v379 != 0 {
		v353 = v377
		v356 = v379
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v381 = v377
	goto L75
L78:
	;
	goto L77
L79:
	;
	v406 = v289
	v418 = v262
	v422 = v287
	goto L80
L80:
	;
	v423 = v381 + v406
	v424 = v381 + v418
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 1))) = uint8(v425)
	v427 = int32(1)
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+v427)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423+v427)), 0, 1))) = uint8(v431)
	v433 = int32(2)
	v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+v433)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423+v433)), 0, 1))) = uint8(v437)
	v439 = int32(3)
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+v439)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423+v439)), 0, 1))) = uint8(v443)
	v445 = int32(4)
	v450 = v422 - v445
	if v381 != v450 {
		v406 = v406 + v445
		v418 = v418 + v445
		v422 = v450
		goto L80
	} else {
		goto L82
	}
L81:
	;
	goto L65
L82:
	;
	goto L81
L83:
	;
	goto L54
L84:
	;
	v524 = v40 - v152
	goto L87
L85:
	;
	goto L86
L86:
	;
	if v79 != 0 {
		goto L94
	} else {
		goto L95
	}
L87:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v542 = v540 + int32(1)
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v543) < base.Ui32(v542) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	goto L86
L89:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	m.T0[v545].(func(*base.Module, int32, int32))(m, l2, v542)
	mBase = m.M
	v547 = m.ExcPending
	if v547 != 0 {
		goto L30
	} else {
		goto L92
	}
L90:
	;
	v551 = v540
	v552 = v542
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v552
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v556 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554+v551)), 0, 1))) = uint8(v556)
	v559 = v524 - int32(1)
	if v559 != 0 {
		v524 = v559
		goto L87
	} else {
		goto L93
	}
L92:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v551 = v548
	v552 = v548 + int32(1)
	goto L91
L93:
	;
	goto L88
L94:
	;
	v582 = int32(80)
	goto L96
L95:
	;
	v582 = int32(112)
	goto L96
L96:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v585 = v583 + int32(1)
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v586) < base.Ui32(v585) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	m.T0[v588].(func(*base.Module, int32, int32))(m, l2, v585)
	mBase = m.M
	v590 = m.ExcPending
	if v590 != 0 {
		goto L30
	} else {
		goto L100
	}
L98:
	;
	v594 = v583
	v595 = v585
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v595
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597+v594)), 0, 1))) = uint8(v582)
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v602 = v600 + int32(1)
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v70 < int32(0) {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v594 = v591
	v595 = v591 + int32(1)
	goto L99
L101:
	;
	v645 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((base.I32_clz(v637|int32(1))^int32(31))<<(uint(int32(3))%32))), 16599024, 8)))
	v651 = F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l2, v637, base.I32_wrap_i64(int64(base.Ui64(v645+base.I64_extend_i32_u(v637))>>(uint(int64(32))%64))))
	mBase = m.M
	v652 = m.ExcPending
	if v652 != 0 {
		goto L30
	} else {
		goto L113
	}
L102:
	;
	if base.Ui32(v603) < base.Ui32(v602) {
		goto L105
	} else {
		goto L106
	}
L103:
	;
	goto L104
L104:
	;
	if base.Ui32(v603) < base.Ui32(v602) {
		goto L109
	} else {
		goto L110
	}
L105:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	m.T0[v607].(func(*base.Module, int32, int32))(m, l2, v602)
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L30
	} else {
		goto L108
	}
L106:
	;
	v613 = v600
	v614 = v602
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v614
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v618 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616+v613)), 0, 1))) = uint8(v618)
	v637 = int32(0) - v70
	goto L101
L108:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v613 = v610
	v614 = v610 + int32(1)
	goto L107
L109:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	m.T0[v623].(func(*base.Module, int32, int32))(m, l2, v602)
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L30
	} else {
		goto L112
	}
L110:
	;
	v629 = v600
	v630 = v602
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v630
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v634 = int32(43)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632+v629)), 0, 1))) = uint8(v634)
	v637 = v39
	goto L101
L112:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v629 = v626
	v630 = v626 + int32(1)
	goto L111
L113:
	;
	m.G0 = v23 + int32(16)
	return
}
func F__ZN3fmt3v126detail4nodeIvED2Ev(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16599004)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	if v5 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
		m.T0[v9].(func(*base.Module, int32))(m, v5)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return l0
		}
	} else {
		return l0
	}
}
func F__ZN3fmt3v126detail9write_locENS0_14basic_appenderIcEENS0_9loc_valueERKNS0_12format_specsENS0_10locale_refE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66, v66__h uint64
	_, _ = v66, v66__h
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
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v102 int64
	_ = v102
	var v104 int32
	_ = v104
	var v106 int64
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int64
	_ = v140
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
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int64
	_ = v174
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
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206, v206__h uint64
	_, _ = v206, v206__h
	var v210, v210__h uint64
	_, _ = v210, v210__h
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int64
	_ = v218
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v247 int64
	_ = v247
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v272 int64
	_ = v272
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v289 int64
	_ = v289
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v306 int64
	_ = v306
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	v9 = m.G0
	v11 = v9 - int32(112)
	m.G0 = v11
	if l3 != 0 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(108))), 0, 4))) = v15
		if v15 != int32(27462352) {
			v21 = base.AtomicRmwAdd32(m, v15, int32(4), int32(1))
		} else {
		}
		v31 = F__ZNKSt3__26locale9has_facetERNS0_2idE(m, v11+int32(108), int32(27464280))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v31 != 0 {
				v42 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v11+int32(108), int32(27464280))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					v246 = int32(m.ExcTag)
					v247 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
					mBase = m.M
					v253 = m.ExcPending
					if v253 != 0 {
					} else {
						{
							m.ExcTag = uint32(v246)
							m.ExcVals[0] = uint64(v247)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
					v46 = int32(16)
					v50 = int32(0)
					v47, v47__h, v51, v51__h = base.Simd_p_fx51(m, l1, v46, v11, v50)
					v54 = m.T0[v45].(func(*base.Module, int32, int32, int32, int32) int32)(m, v42, l0, v11, l2)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						v246 = int32(m.ExcTag)
						v247 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
						mBase = m.M
						v253 = m.ExcPending
						if v253 != 0 {
						} else {
							{
								m.ExcTag = uint32(v246)
								m.ExcVals[0] = uint64(v247)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v308 = v54
						v315 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
						mBase = m.M
						v316 = m.ExcPending
						if v316 != 0 {
							return int32(0)
						} else {
							m.G0 = v11 + int32(112)
							return v308
						}
					}
				}
			} else {
				v56 = m.G0
				v58 = v56 - int32(16)
				m.G0 = v58
				v61 = v11 - int32(-64)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16599984)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = int32(-1)
				v66, v66__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v61, int32(8), v66, v66__h)
				base.Simd_p_v128_store(m, v61, int32(24), v66, v66__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4))) = int32(0)
				v79 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v11+int32(108), int32(27462592))
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					v121 = int32(m.ExcTag)
					v122 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v58
					v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
					if v125 < int32(0) {
						v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
						if v129 == int32(0) {
						} else {
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v133 == int32(0) {
							} else {
								v137 = F_malloc_usable_size(m, v129)
								mBase = m.M
								v140 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v137))
							}
						}
						F_dlfree(m, v129)
						mBase = m.M
					} else {
					}
					v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
					if v142 < int32(0) {
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
						if v146 == int32(0) {
						} else {
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v150 == int32(0) {
							} else {
								v154 = F_malloc_usable_size(m, v146)
								mBase = m.M
								v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
							}
						}
						F_dlfree(m, v146)
						mBase = m.M
					} else {
					}
					v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
					if v159 < int32(0) {
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
						v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
						if v163 == int32(0) {
						} else {
							v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v167 == int32(0) {
							} else {
								v171 = F_malloc_usable_size(m, v163)
								mBase = m.M
								v174 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v171))
							}
						}
						F_dlfree(m, v163)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v121)
						m.ExcVals[0] = uint64(v122)
						m.ExcPending = 1
					}
					v246 = int32(m.ExcTag)
					v247 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
					mBase = m.M
					v253 = m.ExcPending
					if v253 != 0 {
					} else {
						{
							m.ExcTag = uint32(v246)
							m.ExcVals[0] = uint64(v247)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 20, 4)))
					m.T0[v82].(func(*base.Module, int32, int32))(m, v58+int32(4), v79)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						v121 = int32(m.ExcTag)
						v122 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v58
						v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
						if v125 < int32(0) {
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
							if v129 == int32(0) {
							} else {
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v133 == int32(0) {
								} else {
									v137 = F_malloc_usable_size(m, v129)
									mBase = m.M
									v140 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v137))
								}
							}
							F_dlfree(m, v129)
							mBase = m.M
						} else {
						}
						v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
						if v142 < int32(0) {
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
							if v146 == int32(0) {
							} else {
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v150 == int32(0) {
								} else {
									v154 = F_malloc_usable_size(m, v146)
									mBase = m.M
									v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
								}
							}
							F_dlfree(m, v146)
							mBase = m.M
						} else {
						}
						v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
						if v159 < int32(0) {
							v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
							if v163 == int32(0) {
							} else {
								v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v167 == int32(0) {
								} else {
									v171 = F_malloc_usable_size(m, v163)
									mBase = m.M
									v174 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v171))
								}
							}
							F_dlfree(m, v163)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v121)
							m.ExcVals[0] = uint64(v122)
							m.ExcPending = 1
						}
						v246 = int32(m.ExcTag)
						v247 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
						mBase = m.M
						v253 = m.ExcPending
						if v253 != 0 {
						} else {
							{
								m.ExcTag = uint32(v246)
								m.ExcVals[0] = uint64(v247)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v86 = v61 + int32(20)
						v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
						if v87 < int32(0) {
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
							if v91 == int32(0) {
							} else {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v95 == int32(0) {
								} else {
									v99 = F_malloc_usable_size(m, v91)
									mBase = m.M
									v102 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v99))
								}
							}
							F_dlfree(m, v91)
							mBase = m.M
						} else {
						}
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v104
						v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8))) = v106
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4)))
						v109 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
						if v109 < int32(0) {
							v112 = v108
						} else {
							v112 = v109
						}
						if v112 == int32(0) {
							v200 = int32(16)
							m.G0 = v58 + v200
							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
							v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4)))
							v206, v206__h, v210, v210__h = base.Simd_p_fx559(m, l1, v200, v11)
							v215 = m.T0[v204].(func(*base.Module, int32, int32, int32, int32) int32)(m, v61, l0, v11+int32(32), l2)
							mBase = m.M
							v216 = m.ExcPending
							if v216 != 0 {
								v217 = int32(m.ExcTag)
								v218 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16599984)
								v223 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
								if v223 < int32(0) {
									v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
									v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
									F___wrap_free(m, v227)
									mBase = m.M
								} else {
								}
								v229 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
								if v229 < int32(0) {
									v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
									v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
									F___wrap_free(m, v233)
									mBase = m.M
								} else {
								}
								v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
								if v235 < int32(0) {
									v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
									v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
									F___wrap_free(m, v239)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v217)
									m.ExcVals[0] = uint64(v218)
									m.ExcPending = 1
								}
								v246 = int32(m.ExcTag)
								v247 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
								mBase = m.M
								v253 = m.ExcPending
								if v253 != 0 {
								} else {
									{
										m.ExcTag = uint32(v246)
										m.ExcVals[0] = uint64(v247)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16599984)
								v257 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
								if v257 < int32(0) {
									v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
									v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
									if v261 == int32(0) {
									} else {
										v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v265 == int32(0) {
										} else {
											v269 = F_malloc_usable_size(m, v261)
											mBase = m.M
											v272 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v269))
										}
									}
									F_dlfree(m, v261)
									mBase = m.M
								} else {
								}
								v274 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
								if v274 < int32(0) {
									v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
									v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
									if v278 == int32(0) {
									} else {
										v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v282 == int32(0) {
										} else {
											v286 = F_malloc_usable_size(m, v278)
											mBase = m.M
											v289 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v286))
										}
									}
									F_dlfree(m, v278)
									mBase = m.M
								} else {
								}
								v291 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
								if v291 < int32(0) {
									v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
									v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
									if v295 == int32(0) {
									} else {
										v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v299 == int32(0) {
										} else {
											v303 = F_malloc_usable_size(m, v295)
											mBase = m.M
											v306 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v303))
										}
									}
									F_dlfree(m, v295)
									mBase = m.M
								} else {
								}
								v308 = v215
								v315 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
								mBase = m.M
								v316 = m.ExcPending
								if v316 != 0 {
									return int32(0)
								} else {
									m.G0 = v11 + int32(112)
									return v308
								}
							}
						} else {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
							v117 = m.T0[v116].(func(*base.Module, int32) int32)(m, v79)
							mBase = m.M
							v118 = m.ExcPending
							if v118 != 0 {
								v121 = int32(m.ExcTag)
								v122 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v58
								v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
								if v125 < int32(0) {
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
									if v129 == int32(0) {
									} else {
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v133 == int32(0) {
										} else {
											v137 = F_malloc_usable_size(m, v129)
											mBase = m.M
											v140 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v137))
										}
									}
									F_dlfree(m, v129)
									mBase = m.M
								} else {
								}
								v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
								if v142 < int32(0) {
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
									if v146 == int32(0) {
									} else {
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v150 == int32(0) {
										} else {
											v154 = F_malloc_usable_size(m, v146)
											mBase = m.M
											v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
										}
									}
									F_dlfree(m, v146)
									mBase = m.M
								} else {
								}
								v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
								if v159 < int32(0) {
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
									v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
									if v163 == int32(0) {
									} else {
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v167 == int32(0) {
										} else {
											v171 = F_malloc_usable_size(m, v163)
											mBase = m.M
											v174 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v171))
										}
									}
									F_dlfree(m, v163)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v121)
									m.ExcVals[0] = uint64(v122)
									m.ExcPending = 1
								}
								v246 = int32(m.ExcTag)
								v247 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
								mBase = m.M
								v253 = m.ExcPending
								if v253 != 0 {
								} else {
									{
										m.ExcTag = uint32(v246)
										m.ExcVals[0] = uint64(v247)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v179 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
								if v179 < int32(0) {
									v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
									v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
									if v183 == int32(0) {
									} else {
										v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v187 == int32(0) {
										} else {
											v191 = F_malloc_usable_size(m, v183)
											mBase = m.M
											v194 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v191))
										}
									}
									F_dlfree(m, v183)
									mBase = m.M
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4))) = int32(16777216)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4))) = v117 & int32(255)
								v200 = int32(16)
								m.G0 = v58 + v200
								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
								v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4)))
								v206, v206__h, v210, v210__h = base.Simd_p_fx559(m, l1, v200, v11)
								v215 = m.T0[v204].(func(*base.Module, int32, int32, int32, int32) int32)(m, v61, l0, v11+int32(32), l2)
								mBase = m.M
								v216 = m.ExcPending
								if v216 != 0 {
									v217 = int32(m.ExcTag)
									v218 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16599984)
									v223 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
									if v223 < int32(0) {
										v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
										v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
										F___wrap_free(m, v227)
										mBase = m.M
									} else {
									}
									v229 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
									if v229 < int32(0) {
										v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
										v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
										F___wrap_free(m, v233)
										mBase = m.M
									} else {
									}
									v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
									if v235 < int32(0) {
										v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
										v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
										F___wrap_free(m, v239)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v217)
										m.ExcVals[0] = uint64(v218)
										m.ExcPending = 1
									}
									v246 = int32(m.ExcTag)
									v247 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
									mBase = m.M
									v253 = m.ExcPending
									if v253 != 0 {
									} else {
										{
											m.ExcTag = uint32(v246)
											m.ExcVals[0] = uint64(v247)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16599984)
									v257 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
									if v257 < int32(0) {
										v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
										v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
										if v261 == int32(0) {
										} else {
											v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v265 == int32(0) {
											} else {
												v269 = F_malloc_usable_size(m, v261)
												mBase = m.M
												v272 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v269))
											}
										}
										F_dlfree(m, v261)
										mBase = m.M
									} else {
									}
									v274 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
									if v274 < int32(0) {
										v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
										v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
										if v278 == int32(0) {
										} else {
											v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v282 == int32(0) {
											} else {
												v286 = F_malloc_usable_size(m, v278)
												mBase = m.M
												v289 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v286))
											}
										}
										F_dlfree(m, v278)
										mBase = m.M
									} else {
									}
									v291 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
									if v291 < int32(0) {
										v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
										v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
										if v295 == int32(0) {
										} else {
											v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v299 == int32(0) {
											} else {
												v303 = F_malloc_usable_size(m, v295)
												mBase = m.M
												v306 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v303))
											}
										}
										F_dlfree(m, v295)
										mBase = m.M
									} else {
									}
									v308 = v215
									v315 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
									mBase = m.M
									v316 = m.ExcPending
									if v316 != 0 {
										return int32(0)
									} else {
										m.G0 = v11 + int32(112)
										return v308
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v24 = F__ZNSt3__26localeC2Ev(m, v11+int32(108))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v31 = F__ZNKSt3__26locale9has_facetERNS0_2idE(m, v11+int32(108), int32(27464280))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				m.ExcPending = 0
				m.G0 = v11
				F__ZSt9terminatev(m)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v31 != 0 {
					v42 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v11+int32(108), int32(27464280))
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						v246 = int32(m.ExcTag)
						v247 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
						mBase = m.M
						v253 = m.ExcPending
						if v253 != 0 {
						} else {
							{
								m.ExcTag = uint32(v246)
								m.ExcVals[0] = uint64(v247)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
						v46 = int32(16)
						v50 = int32(0)
						v47, v47__h, v51, v51__h = base.Simd_p_fx51(m, l1, v46, v11, v50)
						v54 = m.T0[v45].(func(*base.Module, int32, int32, int32, int32) int32)(m, v42, l0, v11, l2)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							v246 = int32(m.ExcTag)
							v247 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
							mBase = m.M
							v253 = m.ExcPending
							if v253 != 0 {
							} else {
								{
									m.ExcTag = uint32(v246)
									m.ExcVals[0] = uint64(v247)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v308 = v54
							v315 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
							mBase = m.M
							v316 = m.ExcPending
							if v316 != 0 {
								return int32(0)
							} else {
								m.G0 = v11 + int32(112)
								return v308
							}
						}
					}
				} else {
					v56 = m.G0
					v58 = v56 - int32(16)
					m.G0 = v58
					v61 = v11 - int32(-64)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16599984)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = int32(-1)
					v66, v66__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v61, int32(8), v66, v66__h)
					base.Simd_p_v128_store(m, v61, int32(24), v66, v66__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4))) = int32(0)
					v79 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v11+int32(108), int32(27462592))
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						v121 = int32(m.ExcTag)
						v122 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v58
						v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
						if v125 < int32(0) {
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
							if v129 == int32(0) {
							} else {
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v133 == int32(0) {
								} else {
									v137 = F_malloc_usable_size(m, v129)
									mBase = m.M
									v140 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v137))
								}
							}
							F_dlfree(m, v129)
							mBase = m.M
						} else {
						}
						v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
						if v142 < int32(0) {
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
							if v146 == int32(0) {
							} else {
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v150 == int32(0) {
								} else {
									v154 = F_malloc_usable_size(m, v146)
									mBase = m.M
									v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
								}
							}
							F_dlfree(m, v146)
							mBase = m.M
						} else {
						}
						v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
						if v159 < int32(0) {
							v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
							if v163 == int32(0) {
							} else {
								v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v167 == int32(0) {
								} else {
									v171 = F_malloc_usable_size(m, v163)
									mBase = m.M
									v174 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v171))
								}
							}
							F_dlfree(m, v163)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v121)
							m.ExcVals[0] = uint64(v122)
							m.ExcPending = 1
						}
						v246 = int32(m.ExcTag)
						v247 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
						mBase = m.M
						v253 = m.ExcPending
						if v253 != 0 {
						} else {
							{
								m.ExcTag = uint32(v246)
								m.ExcVals[0] = uint64(v247)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 20, 4)))
						m.T0[v82].(func(*base.Module, int32, int32))(m, v58+int32(4), v79)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							v121 = int32(m.ExcTag)
							v122 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v58
							v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
							if v125 < int32(0) {
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
								if v129 == int32(0) {
								} else {
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v133 == int32(0) {
									} else {
										v137 = F_malloc_usable_size(m, v129)
										mBase = m.M
										v140 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v137))
									}
								}
								F_dlfree(m, v129)
								mBase = m.M
							} else {
							}
							v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
							if v142 < int32(0) {
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
								if v146 == int32(0) {
								} else {
									v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v150 == int32(0) {
									} else {
										v154 = F_malloc_usable_size(m, v146)
										mBase = m.M
										v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
									}
								}
								F_dlfree(m, v146)
								mBase = m.M
							} else {
							}
							v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
							if v159 < int32(0) {
								v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
								v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
								if v163 == int32(0) {
								} else {
									v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v167 == int32(0) {
									} else {
										v171 = F_malloc_usable_size(m, v163)
										mBase = m.M
										v174 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v171))
									}
								}
								F_dlfree(m, v163)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v121)
								m.ExcVals[0] = uint64(v122)
								m.ExcPending = 1
							}
							v246 = int32(m.ExcTag)
							v247 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
							mBase = m.M
							v253 = m.ExcPending
							if v253 != 0 {
							} else {
								{
									m.ExcTag = uint32(v246)
									m.ExcVals[0] = uint64(v247)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v86 = v61 + int32(20)
							v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
							if v87 < int32(0) {
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
								if v91 == int32(0) {
								} else {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v95 == int32(0) {
									} else {
										v99 = F_malloc_usable_size(m, v91)
										mBase = m.M
										v102 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v99))
									}
								}
								F_dlfree(m, v91)
								mBase = m.M
							} else {
							}
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v104
							v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8))) = v106
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 24, 4)))
							v109 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
							if v109 < int32(0) {
								v112 = v108
							} else {
								v112 = v109
							}
							if v112 == int32(0) {
								v200 = int32(16)
								m.G0 = v58 + v200
								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
								v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4)))
								v206, v206__h, v210, v210__h = base.Simd_p_fx559(m, l1, v200, v11)
								v215 = m.T0[v204].(func(*base.Module, int32, int32, int32, int32) int32)(m, v61, l0, v11+int32(32), l2)
								mBase = m.M
								v216 = m.ExcPending
								if v216 != 0 {
									v217 = int32(m.ExcTag)
									v218 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16599984)
									v223 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
									if v223 < int32(0) {
										v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
										v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
										F___wrap_free(m, v227)
										mBase = m.M
									} else {
									}
									v229 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
									if v229 < int32(0) {
										v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
										v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
										F___wrap_free(m, v233)
										mBase = m.M
									} else {
									}
									v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
									if v235 < int32(0) {
										v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
										v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
										F___wrap_free(m, v239)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v217)
										m.ExcVals[0] = uint64(v218)
										m.ExcPending = 1
									}
									v246 = int32(m.ExcTag)
									v247 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
									mBase = m.M
									v253 = m.ExcPending
									if v253 != 0 {
									} else {
										{
											m.ExcTag = uint32(v246)
											m.ExcVals[0] = uint64(v247)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16599984)
									v257 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
									if v257 < int32(0) {
										v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
										v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
										if v261 == int32(0) {
										} else {
											v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v265 == int32(0) {
											} else {
												v269 = F_malloc_usable_size(m, v261)
												mBase = m.M
												v272 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v269))
											}
										}
										F_dlfree(m, v261)
										mBase = m.M
									} else {
									}
									v274 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
									if v274 < int32(0) {
										v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
										v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
										if v278 == int32(0) {
										} else {
											v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v282 == int32(0) {
											} else {
												v286 = F_malloc_usable_size(m, v278)
												mBase = m.M
												v289 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v286))
											}
										}
										F_dlfree(m, v278)
										mBase = m.M
									} else {
									}
									v291 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
									if v291 < int32(0) {
										v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
										v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
										if v295 == int32(0) {
										} else {
											v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v299 == int32(0) {
											} else {
												v303 = F_malloc_usable_size(m, v295)
												mBase = m.M
												v306 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v303))
											}
										}
										F_dlfree(m, v295)
										mBase = m.M
									} else {
									}
									v308 = v215
									v315 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
									mBase = m.M
									v316 = m.ExcPending
									if v316 != 0 {
										return int32(0)
									} else {
										m.G0 = v11 + int32(112)
										return v308
									}
								}
							} else {
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4)))
								v117 = m.T0[v116].(func(*base.Module, int32) int32)(m, v79)
								mBase = m.M
								v118 = m.ExcPending
								if v118 != 0 {
									v121 = int32(m.ExcTag)
									v122 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v58
									v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
									if v125 < int32(0) {
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
										if v129 == int32(0) {
										} else {
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v133 == int32(0) {
											} else {
												v137 = F_malloc_usable_size(m, v129)
												mBase = m.M
												v140 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v137))
											}
										}
										F_dlfree(m, v129)
										mBase = m.M
									} else {
									}
									v142 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
									if v142 < int32(0) {
										v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
										if v146 == int32(0) {
										} else {
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v150 == int32(0) {
											} else {
												v154 = F_malloc_usable_size(m, v146)
												mBase = m.M
												v157 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v154))
											}
										}
										F_dlfree(m, v146)
										mBase = m.M
									} else {
									}
									v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
									if v159 < int32(0) {
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
										v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
										if v163 == int32(0) {
										} else {
											v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v167 == int32(0) {
											} else {
												v171 = F_malloc_usable_size(m, v163)
												mBase = m.M
												v174 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v171))
											}
										}
										F_dlfree(m, v163)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v121)
										m.ExcVals[0] = uint64(v122)
										m.ExcPending = 1
									}
									v246 = int32(m.ExcTag)
									v247 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
									mBase = m.M
									v253 = m.ExcPending
									if v253 != 0 {
									} else {
										{
											m.ExcTag = uint32(v246)
											m.ExcVals[0] = uint64(v247)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v179 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
									if v179 < int32(0) {
										v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
										v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
										if v183 == int32(0) {
										} else {
											v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v187 == int32(0) {
											} else {
												v191 = F_malloc_usable_size(m, v183)
												mBase = m.M
												v194 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v191))
											}
										}
										F_dlfree(m, v183)
										mBase = m.M
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4))) = int32(16777216)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4))) = v117 & int32(255)
									v200 = int32(16)
									m.G0 = v58 + v200
									v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4)))
									v206, v206__h, v210, v210__h = base.Simd_p_fx559(m, l1, v200, v11)
									v215 = m.T0[v204].(func(*base.Module, int32, int32, int32, int32) int32)(m, v61, l0, v11+int32(32), l2)
									mBase = m.M
									v216 = m.ExcPending
									if v216 != 0 {
										v217 = int32(m.ExcTag)
										v218 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16599984)
										v223 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
										if v223 < int32(0) {
											v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
											v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
											F___wrap_free(m, v227)
											mBase = m.M
										} else {
										}
										v229 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
										if v229 < int32(0) {
											v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
											v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
											F___wrap_free(m, v233)
											mBase = m.M
										} else {
										}
										v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
										if v235 < int32(0) {
											v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
											v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
											F___wrap_free(m, v239)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v217)
											m.ExcVals[0] = uint64(v218)
											m.ExcPending = 1
										}
										v246 = int32(m.ExcTag)
										v247 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										v252 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
										mBase = m.M
										v253 = m.ExcPending
										if v253 != 0 {
										} else {
											{
												m.ExcTag = uint32(v246)
												m.ExcVals[0] = uint64(v247)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16599984)
										v257 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 43, 1))))
										if v257 < int32(0) {
											v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
											v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
											if v261 == int32(0) {
											} else {
												v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v265 == int32(0) {
												} else {
													v269 = F_malloc_usable_size(m, v261)
													mBase = m.M
													v272 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v269))
												}
											}
											F_dlfree(m, v261)
											mBase = m.M
										} else {
										}
										v274 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 31, 1))))
										if v274 < int32(0) {
											v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
											v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 4)))
											if v278 == int32(0) {
											} else {
												v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v282 == int32(0) {
												} else {
													v286 = F_malloc_usable_size(m, v278)
													mBase = m.M
													v289 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v286))
												}
											}
											F_dlfree(m, v278)
											mBase = m.M
										} else {
										}
										v291 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))))
										if v291 < int32(0) {
											v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
											v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
											if v295 == int32(0) {
											} else {
												v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v299 == int32(0) {
												} else {
													v303 = F_malloc_usable_size(m, v295)
													mBase = m.M
													v306 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v303))
												}
											}
											F_dlfree(m, v295)
											mBase = m.M
										} else {
										}
										v308 = v215
										v315 = F__ZNSt3__26localeD1Ev(m, v11+int32(108))
										mBase = m.M
										v316 = m.ExcPending
										if v316 != 0 {
											return int32(0)
										} else {
											m.G0 = v11 + int32(112)
											return v308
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
func F__ZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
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
	var v57 int32
	_ = v57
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
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l1
	v18 = int32(base.Ui32(base.I32_clz(l1|int32(1))) >> (uint(int32(2)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(8) - v18
	v22 = int32(10) - v18
	if l2 != 0 {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		v24 = v23 - v22
		if base.Ui32(v24) <= base.Ui32(v23) {
			v27 = v24
		} else {
			v27 = int32(0)
		}
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v31 = int32(7)
		v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v28)>>(uint(int32(3))%32))&v31)), 16600054, 1))))
		v34 = int32(base.Ui32(v27) >> (uint(v33) % 32))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v42 = v35 + v22 + int32(base.Ui32(v28)>>(uint(int32(15))%32))&v31*v27
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if base.Ui32(v43) < base.Ui32(v42) {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			m.T0[v45].(func(*base.Module, int32, int32))(m, l0, v42)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return
			} else {
				if v34 != 0 {
					v50 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, l0, v34, l2)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return
					} else {
						v52 = v50
						v53 = F__ZZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsEENKUlS4_E_clES4_(m, v10+int32(8), v52)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return
						} else {
							if v34 == v27 {
								m.G0 = v10 + int32(16)
								return
							} else {
								v57 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v53, v27-v34, l2)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return
								} else {
									m.G0 = v10 + int32(16)
									return
								}
							}
						}
					}
				} else {
					v52 = l0
					v53 = F__ZZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsEENKUlS4_E_clES4_(m, v10+int32(8), v52)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return
					} else {
						if v34 == v27 {
							m.G0 = v10 + int32(16)
							return
						} else {
							v57 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v53, v27-v34, l2)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return
							} else {
								m.G0 = v10 + int32(16)
								return
							}
						}
					}
				}
			}
		} else {
			if v34 != 0 {
				v50 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, l0, v34, l2)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return
				} else {
					v52 = v50
					v53 = F__ZZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsEENKUlS4_E_clES4_(m, v10+int32(8), v52)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return
					} else {
						if v34 == v27 {
							m.G0 = v10 + int32(16)
							return
						} else {
							v57 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v53, v27-v34, l2)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return
							} else {
								m.G0 = v10 + int32(16)
								return
							}
						}
					}
				}
			} else {
				v52 = l0
				v53 = F__ZZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsEENKUlS4_E_clES4_(m, v10+int32(8), v52)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return
				} else {
					if v34 == v27 {
						m.G0 = v10 + int32(16)
						return
					} else {
						v57 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v53, v27-v34, l2)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return
						} else {
							m.G0 = v10 + int32(16)
							return
						}
					}
				}
			}
		}
	} else {
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v60 = v59 + v22
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if base.Ui32(v61) < base.Ui32(v60) {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			m.T0[v63].(func(*base.Module, int32, int32))(m, l0, v60)
			mBase = m.M
			v65 = m.ExcPending
			if v65 != 0 {
				return
			} else {
				v68 = F__ZZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsEENKUlS4_E_clES4_(m, v10+int32(8), l0)
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					return
				} else {
					m.G0 = v10 + int32(16)
					return
				}
			}
		} else {
			v68 = F__ZZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsEENKUlS4_E_clES4_(m, v10+int32(8), l0)
			mBase = m.M
			v69 = m.ExcPending
			if v69 != 0 {
				return
			} else {
				m.G0 = v10 + int32(16)
				return
			}
		}
	}
}

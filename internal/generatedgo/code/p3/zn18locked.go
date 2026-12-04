package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18Locked_tables_list18init_locked_tablesEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v38 int32
	_ = v38
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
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
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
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
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int64
	_ = v148
	var v150 int64
	_ = v150
	var v152 int64
	_ = v152
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v362 int32
	_ = v362
	v17 = m.G0
	v19 = v17 + int32(-64)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 208, 4)))
	if v21 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v19 - int32(-64)
	return v362
L2:
	;
	F_free_root(m, l0, int32(0))
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L9
	} else {
		goto L78
	}
L3:
	;
	if v189 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v189 = v24
	goto L3
L5:
	;
	goto L6
L6:
	;
	v38 = v21
	goto L7
L7:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 144, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 348, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 4))) = v53
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 356, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 172, 4)))
	v58 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(-36))), 0, 4))) = v57 + v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(-32))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(-44))), 0, 4))) = v56 + v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = int32(1304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v53 + v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(-48))), 0, 4))) = v17 + int32(-16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(-40))), 0, 4))) = v17 + int32(-24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v17 + int32(-28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v17 + int32(-8)
	v85 = F_multi_alloc_root(m, l0, v19)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v189 = v185
	goto L3
L9:
	;
	return int32(0)
L10:
	;
	if v85 == int32(0) {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 4)))
	v93 = v91 + int32(1)
	if v93 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 344, 4)))
	base.MemoryCopy(m, v94, v96, v93)
	goto L14
L13:
	;
	goto L14
L14:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4)))
	v100 = v98 + int32(1)
	if v100 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 352, 4)))
	base.MemoryCopy(m, v101, v103, v100)
	goto L17
L16:
	;
	goto L17
L17:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 168, 4)))
	if v106 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	v137 = v135 + int32(1)
	if v137 != 0 {
		goto L32
	} else {
		goto L33
	}
L19:
	;
	v132 = int32(8953159)
	goto L18
L20:
	;
	goto L21
L21:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 172, 4)))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 184, 1))))
	if v111 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v110)), 0, 1))))
	if v115 == int32(0) {
		v132 = v106
		goto L18
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v119 = v38 + int32(168)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 176, 4)))
	if base.Ui32(v120) <= base.Ui32(v110) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L24
L26:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v132 = v131
	goto L18
L27:
	;
	v124 = F__ZN13Binary_string11realloc_rawEm(m, v119, v110+int32(1))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L9
	} else {
		goto L30
	}
L28:
	;
	v127 = v106
	goto L29
L29:
	;
	v129 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v110)), 0, 1))) = uint8(v129)
	goto L26
L30:
	;
	if v124 != 0 {
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v127 = v126
	goto L29
L32:
	;
	base.MemoryCopy(m, v105, v132, v137)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 552, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	base.MemoryFill(m, v140, int32(0), int32(1304))
	v144 = int32(6)
	v145 = base.B2i32(v144 < v139)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 578, 1))) = uint8(v145)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 556, 4))) = v139
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 20, 8))) = v148
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 28, 8))) = v150
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 44, 8))) = v152
	if v139 == v144 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v164 = int32(7)
	goto L37
L36:
	;
	v164 = int32(3)
	goto L37
L37:
	;
	if v144 < v139 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v165 = int32(4)
	goto L40
L39:
	;
	v165 = v164
	goto L40
L40:
	;
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v140+int32(756), int32(2), base.I32_wrap_i64(v148), base.I32_wrap_i64(v150), v165, int32(1), int32(8595252), int32(2687))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L9
	} else {
		goto L41
	}
L41:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 148, 4))) = v38
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 772, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 772, 4))) = v173
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4))) = v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v171
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v171 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 148, 4))) = v171
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v185 = v183 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v185
	if v182 != 0 {
		v38 = v182
		goto L7
	} else {
		goto L42
	}
L42:
	;
	goto L8
L43:
	;
	v229 = l1 + int32(296)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 92, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 92, 4))) = v231
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 88, 4))) = v230
	v235 = l1 + int32(384)
	v237 = l1 + int32(388)
	if v231 != 0 {
		goto L48
	} else {
		goto L49
	}
L44:
	;
	v209 = F_alloc_root(m, l0, v189<<(uint(int32(2))%32)+int32(4))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L9
	} else {
		goto L45
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v209
	if v209 != 0 {
		goto L43
	} else {
		goto L46
	}
L46:
	;
	F_free_root(m, l0, int32(0))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L9
	} else {
		goto L47
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l0 + int32(36)
	v218 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v218
	v221 = l0 + int32(44)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 8, 1))) = uint8(v218)
	v362 = int32(1)
	goto L1
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 16, 4))) = v237
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v240 = v239
	goto L50
L49:
	;
	v240 = v230
	goto L50
L50:
	;
	if v240 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4))) = v235
	goto L53
L52:
	;
	goto L53
L53:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 84, 4)))
	if v242 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v243 = v242
	goto L57
L55:
	;
	goto L56
L56:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 88, 4)))
	if v286 != 0 {
		goto L66
	} else {
		goto L67
	}
L57:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 16, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4)))
	if v260 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L56
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 4))) = v259
	goto L61
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = v260
	v264 = v243 + int32(12)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4))) = v265
	if v265 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 16, 4))) = v264
	goto L64
L63:
	;
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4))) = v243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 16, 4))) = v237
	if v260 != 0 {
		v243 = v260
		goto L57
	} else {
		goto L65
	}
L65:
	;
	goto L58
L66:
	;
	v287 = v286
	goto L69
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4))) = int32(1)
	v362 = int32(0)
	goto L1
L69:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 16, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 12, 4)))
	if v304 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L68
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 16, 4))) = v303
	goto L73
L72:
	;
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4))) = v304
	v308 = v287 + int32(12)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4))) = v309
	if v309 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 16, 4))) = v308
	goto L76
L75:
	;
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 16, 4))) = v237
	if v304 != 0 {
		v287 = v304
		goto L69
	} else {
		goto L77
	}
L77:
	;
	goto L70
L78:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l0 + int32(36)
	v341 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v341
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v341)
	v362 = int32(1)
	goto L1
}
func F__ZN18Locked_tables_list20unlock_locked_tablesEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v5 == int32(1) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		if v8 != 0 {
			v11 = v8
			for {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 148, 4)))
				if v13 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4))) = int32(0)
				} else {
				}
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				if v16 != 0 {
					v11 = v16
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
		if v28 != int32(1) {
		} else {
			v32 = l1 + int32(296)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 4))) = v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 4))) = v33
			v38 = l1 + int32(388)
			v40 = l1 + int32(384)
			if v33 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4))) = v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				v43 = v42
			} else {
				v43 = v34
			}
			if v43 == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4))) = v38
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				if v47 == int32(0) {
				} else {
					v51 = v47
					for {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4)))
						if v57 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4))) = v56
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v57
						v61 = v51 + int32(12)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v62
						if v62 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4))) = v61
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v51
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4))) = v40
						if v57 != 0 {
							v51 = v57
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(9940))), 4, 4)))
			if v75 != 0 {
				F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l1+int32(296), v75)
				mBase = m.M
			} else {
			}
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7216, 4)))
			if v79 != 0 {
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7216, 4)))
				if v81 != 0 {
					v89 = int32(0)
					for {
						v92 = F_my_hash_element(m, l1+int32(7204), v89)
						mBase = m.M
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
						if v93 == int32(0) {
						} else {
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 664, 4)))
							if v96 == int32(0) {
							} else {
								F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l1+int32(296), v96)
								mBase = m.M
							}
						}
						v102 = v89 + int32(1)
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7216, 4)))
						if base.Ui32(v102) < base.Ui32(v103) {
							v89 = v102
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
			} else {
			}
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7280, 4)))
			if v117 == int32(0) {
			} else {
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7280, 4)))
				if v121 != 0 {
					v129 = int32(0)
					for {
						v132 = F_my_hash_element(m, l1+int32(7268), v129)
						mBase = m.M
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
						F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m, l1+int32(296), v133)
						mBase = m.M
						v136 = v129 + int32(1)
						v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7280, 4)))
						if base.Ui32(v136) < base.Ui32(v137) {
							v129 = v136
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4))) = int32(0)
		v153 = F__Z19close_thread_tablesP3THD(m, l1)
		mBase = m.M
		v156 = m.ExcPending
		if v156 != 0 {
			return int32(0)
		} else {
			F_free_root(m, l0, int32(0))
			mBase = m.M
			v159 = m.ExcPending
			if v159 != 0 {
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l0 + int32(36)
				v163 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v163
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v163)
				v169 = v153
				return v169
			}
		}
	} else {
		v169 = int32(0)
		return v169
	}
}
func F__ZN18Locked_tables_list5resetEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	F_free_root(m, l0, int32(0))
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l0 + int32(36)
		v10 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v10
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v10)
		return
	}
}

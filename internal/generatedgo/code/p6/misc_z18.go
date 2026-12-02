package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z18ddl_log_drop_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F__ZL12ddl_log_dropP16st_ddl_log_state19ddl_log_action_codejP10handlertonPK25st_mysql_const_lex_stringS6_S6_(m, l0, int32(8), l1, l2, l3, l4)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__Z18dict_index_add_colP12dict_index_tPK12dict_table_tP10dict_col_tmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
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
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v312 int32
	_ = v312
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v16&int32(32) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = (v173-int32(-1048576))&int32(1072693248) | v173&int32(-1072693249)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v183 = int32(20)
	v185 = int32(1023)
	v187 = int32(12)
	v189 = v182 + int32(base.Ui32(v173)>>(uint(v183)%32))&v185*v187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 4, 4))) = v167
	v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 8, 2))))
	v193 = v189 + int32(10)
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))))
	v195 = int32(16)
	v199 = (v191 | v194<<(uint(v195)%32)) & int32(12578816)
	v202 = v199 | l3&int32(4095)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 8, 2))) = uint16(v202)
	v205 = int32(base.Ui32(v199) >> (uint(v195) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))) = uint8(v205)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v215 = v207 + int32(base.Ui32(v208)>>(uint(v183)%32))&v185*v187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215-v187)), 0, 4))) = l2
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v223 = v221 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v223) {
		goto L38
	} else {
		goto L39
	}
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v21 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v21
	v24 = F__ZN12ut_allocatorINSt3__219__forward_list_nodeI12dict_v_idx_tPvEELb1EE8allocateEmPKS4_jbb(m, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(8))), 0, 4)))
	v104 = v102 & int32(1023)
	v107 = v99 + v104*int32(20)
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 1, 1))))
	if v108&int32(32) != 0 {
		goto L21
	} else {
		goto L22
	}
L5:
	;
	return
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v20
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v31 = int32(1023)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = int32(base.Ui32(v19)>>(uint(int32(20))%32)) & v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = l0
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4))) = v35
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v41 = int32(base.Ui32(v37)>>(uint(int32(10))%32)) & v31
	if v41 == int32(0) {
		v167 = int32(0)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v44 = int32(8)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v44)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v56 = v47 + v44
	v57 = int32(0)
	goto L9
L8:
	;
	v74 = int32(0)
	if base.Ui32(v41) <= base.Ui32(v57) {
		v167 = v74
		goto L1
	} else {
		goto L13
	}
L9:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	if (v62^v46)&int32(1023) == int32(0) {
		goto L8
	} else {
		goto L11
	}
L10:
	;
	v167 = int32(0)
	goto L1
L11:
	;
	v71 = v57 + int32(1)
	if v41 != v71 {
		v56 = v56 + int32(32)
		v57 = v71
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v76 == int32(0) {
		v167 = v74
		goto L1
	} else {
		goto L14
	}
L14:
	;
	if v57 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v167 = v76
	goto L1
L16:
	;
	goto L17
L17:
	;
	v81 = F_strlen(m, v76)
	mBase = m.M
	v87 = v76
	v88 = v57
	v89 = v81
	goto L18
L18:
	;
	v94 = int32(1)
	v95 = v87 + v89 + v94
	v96 = F_strlen(m, v95)
	mBase = m.M
	v98 = v88 - v94
	if v98 != 0 {
		v87 = v95
		v88 = v98
		v89 = v96
		goto L18
	} else {
		goto L20
	}
L19:
	;
	v167 = v95
	goto L1
L20:
	;
	goto L19
L21:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v111 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	if v138 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L24:
	;
	v167 = int32(0)
	goto L1
L25:
	;
	goto L26
L26:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v107 == v115 {
		v167 = v111
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v120 = F_strlen(m, v111)
	mBase = m.M
	v126 = v111
	v127 = (v107 - v115) >> (uint(int32(5)) % 32)
	v128 = v120
	goto L28
L28:
	;
	v133 = int32(1)
	v134 = v126 + v128 + v133
	v135 = F_strlen(m, v134)
	mBase = m.M
	v137 = v127 - v133
	if v137 != 0 {
		v126 = v134
		v127 = v137
		v128 = v135
		goto L28
	} else {
		goto L30
	}
L29:
	;
	v167 = v134
	goto L1
L30:
	;
	goto L29
L31:
	;
	v167 = int32(0)
	goto L1
L32:
	;
	goto L33
L33:
	;
	if v104 == int32(0) {
		v167 = v138
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v144 = F_strlen(m, v138)
	mBase = m.M
	v150 = v138
	v151 = v104
	v152 = v144
	goto L35
L35:
	;
	v157 = int32(1)
	v158 = v150 + v152 + v157
	v159 = F_strlen(m, v158)
	mBase = m.M
	v161 = v151 - v157
	if v161 != 0 {
		v150 = v158
		v151 = v161
		v152 = v159
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v167 = v158
	goto L1
L37:
	;
	goto L36
L38:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574677), int32(222))
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L5
	} else {
		goto L64
	}
L39:
	;
	v227 = int32(base.Ui32(v221) >> (uint(int32(8)) % 32))
	v229 = int32(1) << (uint(v223) % 32)
	if v229&int32(1868) != 0 {
		v256 = v227
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v258 = v215 - int32(4)
	v259 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 2))))
	v261 = v258 + int32(2)
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))))
	v269 = v256 & int32(1023)
	if base.Ui32(v269) < base.Ui32(l3) {
		goto L49
	} else {
		goto L50
	}
L41:
	;
	if v229&int32(22578) == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	if v223 != int32(13) {
		goto L38
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v256 = int32(0)
	goto L40
L45:
	;
	if (int32(base.Ui32(v221)>>(uint(int32(24))%32))^int32(base.Ui32(v221)>>(uint(int32(27))%32)))&int32(7) == int32(0) {
		v256 = v227
		goto L40
	} else {
		goto L46
	}
L46:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v247&int32(1024) != 0 {
		v256 = v227
		goto L40
	} else {
		goto L47
	}
L47:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v250&int32(1) == int32(0) {
		v256 = v227
		goto L40
	} else {
		goto L48
	}
L48:
	;
	goto L44
L49:
	;
	v271 = v269
	goto L51
L50:
	;
	v271 = l3
	goto L51
L51:
	;
	if l3 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v272 = v271
	goto L54
L53:
	;
	v272 = v269
	goto L54
L54:
	;
	if base.Ui32(v272) <= base.Ui32(int32(768)) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v278 = v272 << (uint(int32(12)) % 32)
	goto L57
L56:
	;
	v278 = int32(0)
	goto L57
L57:
	;
	v279 = (v259|v262<<(uint(int32(16))%32))&int32(8392703) | v278
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 2))) = uint16(v279)
	if l4 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v283 = int32(4194304)
	goto L60
L59:
	;
	v283 = int32(0)
	goto L60
L60:
	;
	v286 = int32(base.Ui32(v279|v283) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))) = uint8(v286)
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v288&int32(1) == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = (v293+int32(1024))&int32(1047552) | v293&int32(-1047553)
	goto L63
L62:
	;
	goto L63
L63:
	;
	m.G0 = v14 + int32(16)
	return
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z18extend_option_listP3THDP13st_plugin_intbPP19engine_option_valueP25st_ha_create_table_option(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
	var __phi40 int32
	_ = __phi40
	var v44 int32
	_ = v44
	var __phi44 int32
	_ = __phi44
	var v45 int32
	_ = v45
	var __phi45 int32
	_ = __phi45
	var v54 int32
	_ = v54
	var __phi54 int32
	_ = __phi54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v82 int64
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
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
	var v100 int32
	_ = v100
	var v111 int32
	_ = v111
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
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
	var v172 int32
	_ = v172
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v225 int32
	_ = v225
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
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v293 int32
	_ = v293
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v312 int64
	_ = v312
	var v314 int64
	_ = v314
	var v317 int64
	_ = v317
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v384 int32
	_ = v384
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v439 int32
	_ = v439
	var v440 int64
	_ = v440
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	v6 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(288)
	m.G0 = v22
	if l4 == v6 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v22 + int32(288)
	return
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if v26 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	__phi40 = l4
	__phi44 = l4 + int32(4)
	__phi45 = v6
	__phi54 = v6
	v40 = __phi40
	v44 = __phi44
	v45 = __phi45
	v54 = __phi54
	goto L4
L4:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 52, 4)))
	if v55 == int32(0) {
		v476 = v54
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 60, 4)))
	if v479 != 0 {
		__phi40 = v40 + int32(56)
		__phi44 = v40 + int32(60)
		__phi45 = v479
		__phi54 = v476
		v40 = __phi40
		v44 = __phi44
		v45 = __phi45
		v54 = __phi54
		goto L4
	} else {
		goto L88
	}
L7:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v58 == int32(0) {
		v111 = v45
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 52, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	if v146 != 0 {
		goto L23
	} else {
		goto L24
	}
L9:
	;
	if l2 == int32(0) {
		v476 = v54
		goto L6
	} else {
		goto L21
	}
L10:
	;
	v67 = v58
	v69 = int32(0)
	goto L11
L11:
	;
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v82), base.I32_wrap_i64(int64(base.Ui64(v82)>>(uint(int64(32))%64))), v87, v88, int32(0))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 284, 4))) = v67
	if v95 == int32(0) {
		v111 = v67
		goto L9
	} else {
		goto L19
	}
L13:
	;
	return
L14:
	;
	if v93 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v95 = v69
	goto L17
L16:
	;
	v95 = v67
	goto L17
L17:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
	if v96 != 0 {
		v67 = v96
		v69 = v95
		goto L11
	} else {
		goto L18
	}
L18:
	;
	goto L12
L19:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
	if v100 != 0 {
		v476 = v54
		goto L6
	} else {
		goto L20
	}
L20:
	;
	v132 = v95
	v134 = v67
	v144 = int32(0)
	goto L8
L21:
	;
	v132 = int32(0)
	v134 = v111
	v144 = int32(1)
	goto L8
L22:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 20, 4)))
	v215 = m.T0[v214].(func(*base.Module, int32, int32) int32)(m, v212, l0)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L13
	} else {
		goto L31
	}
L23:
	;
	v152 = v146
	goto L26
L24:
	;
	goto L25
L25:
	;
	v212 = int32(0)
	goto L22
L26:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 12, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32) int32)(m, v152)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L13
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 132, 4)))
	if v145 == v170 {
		v212 = v152
		goto L22
	} else {
		goto L29
	}
L29:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	if v172 != 0 {
		v152 = v172
		goto L26
	} else {
		goto L30
	}
L30:
	;
	goto L27
L31:
	;
	if v215 != 0 {
		v476 = v54
		goto L6
	} else {
		goto L32
	}
L32:
	;
	v217 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v22 + int32(26)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 2))) = uint16(v217)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 8))) = int64(1099511627776)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v225
	goto L34
L33:
	;
	v476 = v405
	goto L6
L34:
	;
	v231 = F__ZN7sys_var7val_strEP6StringP3THD13enum_var_typePK25st_mysql_const_lex_string(m, v212, v22+int32(4), l0, int32(1), int32(16784344))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L33
L36:
	;
	v439 = int32(m.ExcTag)
	v440 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 1))))
	if v443 == int32(1) {
		goto L80
	} else {
		goto L81
	}
L37:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4)))
	v237 = F_strmake_root(m, v29, v235, v236)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4)))
	if v144 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 1))))
	if v406 != int32(1) {
		goto L33
	} else {
		goto L74
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4))) = v237
	v405 = v54
	goto L39
L41:
	;
	goto L42
L42:
	;
	goto L43
L43:
	;
	v245 = F_alloc_root(m, v29, int32(24))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v245 != 0 {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L36
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v254 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 20, 1))) = uint8(v254)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 16, 4))) = v254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 8, 4))) = v237
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4))) = v233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = v234
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 21, 1))) = uint8(base.B2i32(v253 != v254))
	goto L50
L49:
	;
	goto L50
L50:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v54 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4))) = v245
	v405 = int32(1)
	goto L39
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 284, 4))) = v245
	v384 = l3
	goto L51
L53:
	;
	v293 = v285
	goto L62
L54:
	;
	if v266 == int32(0) {
		goto L52
	} else {
		goto L57
	}
L55:
	;
	v282 = v266
	goto L56
L56:
	;
	if v282 == int32(0) {
		goto L52
	} else {
		goto L60
	}
L57:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 12, 4)))
	if v272 == int32(3) {
		v285 = v266
		goto L53
	} else {
		goto L58
	}
L58:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l0+int32(184), v134+int32(16), v277, v278)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L36
	} else {
		goto L59
	}
L59:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v282 = v281
	goto L56
L60:
	;
	v285 = v282
	goto L53
L61:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v338 == int32(0) {
		goto L52
	} else {
		goto L73
	}
L62:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 20, 1))))
	if v305 == int32(1) {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	v332 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 20, 1))) = uint8(v332)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 8, 8))) = int64(0)
	goto L61
L64:
	;
	goto L63
L65:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 16, 4)))
	if v331 != 0 {
		v293 = v331
		goto L62
	} else {
		goto L72
	}
L66:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 8, 4)))
	if v308 == int32(0) {
		goto L65
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 8)))
	v314 = int64(32)
	v317 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 8)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 4, 4)))
	v326 = m.T0[v325].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v312), base.I32_wrap_i64(int64(base.Ui64(v312)>>(uint(v314)%64))), base.I32_wrap_i64(v317), base.I32_wrap_i64(int64(base.Ui64(v317)>>(uint(v314)%64))), int32(0))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L36
	} else {
		goto L70
	}
L69:
	;
	goto L68
L70:
	;
	if v326 == int32(0) {
		goto L64
	} else {
		goto L71
	}
L71:
	;
	goto L65
L72:
	;
	goto L61
L73:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 16, 4))) = v245
	v384 = v22 + int32(284)
	goto L51
L74:
	;
	v409 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 1))) = uint8(v409)
	goto L75
L75:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	F_my_free(m, v411)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	goto L35
L77:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L36
	} else {
		goto L79
	}
L78:
	;
	goto L76
L79:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L80:
	;
	v446 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 1))) = uint8(v446)
	goto L83
L81:
	;
	goto L82
L82:
	;
	{
		m.ExcTag = uint32(v439)
		m.ExcVals[0] = uint64(v440)
		m.ExcPending = 1
	}
	goto L13
L83:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	F_my_free(m, v448)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L82
L85:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L13
	} else {
		goto L87
	}
L86:
	;
	goto L84
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L88:
	;
	goto L5
}
func F__Z18lock_update_deletePK11buf_block_tPKh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(2))), 0, 2))))
	v16 = int32(8)
	v22 = (v15<<(uint(v16)%32) | int32(base.Ui32(v15)>>(uint(v16)%32))) & int32(65535)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v24 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 42, 1))))
	if v24 < int32(0) {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
		if v15 != 0 {
			v34 = (v28 - int32(1)) & (l1 + v22)
		} else {
			v34 = int32(0)
		}
		v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(4))), 0, 2))))
		v38 = int32(8)
		v54 = v34
		v55 = v37<<(uint(v38)%32) | int32(base.Ui32(v37)>>(uint(v38)%32))
		v56 = int32(-4)
	} else {
		v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(5))), 0, 2))))
		v47 = int32(8)
		v54 = v22
		v55 = v46<<(uint(v47)%32) | int32(base.Ui32(v46)>>(uint(v47)%32))
		v56 = int32(-5)
	}
	v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+(v54+v23))), 0, 2))))
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v64 = F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m, v11+int32(12), int32(27585512), v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		v89 = v15
		v90 = int32(m.ExcTag)
		v91 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v11
		F__ZN9LockGuardD2Ev(m, v89)
		mBase = m.M
		v95 = m.ExcPending
		if v95 != 0 {
		} else {
			{
				m.ExcTag = uint32(v90)
				m.ExcVals[0] = uint64(v91)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		v69 = int32(8)
		v74 = int32(65528)
		v76 = int32(3)
		v81 = int32(base.Ui32(v55&v74) >> (uint(v76) % 32))
		F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m, v66, v63, v67, v63, v68, int32(base.Ui32((v59<<(uint(v69)%32)|int32(base.Ui32(v59)>>(uint(v69)%32)))&v74)>>(uint(v76)%32)), v81)
		mBase = m.M
		v83 = m.ExcPending
		if v83 != 0 {
			v89 = v64
			v90 = int32(m.ExcTag)
			v91 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v11
			F__ZN9LockGuardD2Ev(m, v89)
			mBase = m.M
			v95 = m.ExcPending
			if v95 != 0 {
			} else {
				{
					m.ExcTag = uint32(v90)
					m.ExcVals[0] = uint64(v91)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
			F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm(m, v84, v63, v81)
			mBase = m.M
			v86 = m.ExcPending
			if v86 != 0 {
				v89 = v64
				v90 = int32(m.ExcTag)
				v91 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				F__ZN9LockGuardD2Ev(m, v89)
				mBase = m.M
				v95 = m.ExcPending
				if v95 != 0 {
				} else {
					{
						m.ExcTag = uint32(v90)
						m.ExcVals[0] = uint64(v91)
						m.ExcPending = 1
					}
				}
				return
			} else {
				v98 = F___pthread_mutex_lock(m, int32(27585440))
				mBase = m.M
				v102 = int32(0)
				v103 = base.AtomicRmwSub32(m, v66&int32(-64), v102, int32(-2147483648))
				v104 = int32(27585464)
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 0, 4)))
				if v106 == v102 {
					v110 = F___private_cond_signal(m, v104, int32(1))
					mBase = m.M
				} else {
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 12, 4)))
					if v111 != 0 {
						v113 = int32(27585472)
						for {
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585472, 0, 4)))
							v120 = base.AtomicRmwCmpxchg32(m, v113, int32(0), v116, v116+int32(1))
							if v116 != v120 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v113, int32(1))
						mBase = m.M
					} else {
					}
				}
				v131 = F___pthread_mutex_unlock(m, int32(27585440))
				mBase = m.M
				v135 = int32(27585408)
				for {
					v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
					v147 = int32(1)
					v151 = v146 & int32(2147483647)
					if v151 != v147 {
						v154 = v146 - v147
					} else {
						v154 = int32(0)
					}
					if v151 != int32(2147483647) {
						v158 = v154
					} else {
						v158 = int32(0)
					}
					v160 = base.AtomicRmwCmpxchg32(m, v135, int32(0), v146, v158)
					if v160 != v146 {
						continue
					} else {
						break
					}
					break
				}
				if v158 != 0 {
				} else {
					v162 = int32(0)
					if base.B2i32(v145 == v162)&base.B2i32(v162 <= v146) != 0 {
					} else {
						F___wasilibc_futex_wake_wasix(m, v135, v151)
						mBase = m.M
					}
				}
				m.G0 = v11 + int32(16)
				return
			}
		}
	}
}
func F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	v3 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473024, 0, 4)))
	if v6 == int32(27473028) {
		v29 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v29
L2:
	;
	if v6 == int32(0) {
		v29 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = v3
	v14 = v6
	goto L4
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v17 = m.T0[l0].(func(*base.Module, int32, int32, int32) int32)(m, v15, v16, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v29 = base.B2i32(v21 != int32(0))
	goto L1
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	v21 = v17 | v13
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	if v22 == int32(27473028) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	if v22 != 0 {
		v13 = v21
		v14 = v22
		goto L4
	} else {
		goto L10
	}
L10:
	;
	goto L6
}
func F__Z18setup_keyinfo_hashP6st_key(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 124, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v12 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v4 + v8*int32(-28)
	return
}
func F__Z18sp_process_definerP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v13 = v11 + int32(2540)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2540, 4)))
	if v14 == v2 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(16780264)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v19 == int32(5) {
			v45 = v2
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
			if v23 == int32(3) {
				v45 = v2
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
				if v26 == v27 {
					v45 = v2
				} else {
					v30 = v9 + int32(12)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v31
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v33
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = v35
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v37
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v39
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v41
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
					v45 = v43
				}
			}
		}
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v48 = F_alloc_root(m, v46, int32(20))
		mBase = m.M
		v51 = m.ExcPending
		if v51 != 0 {
			return int32(0)
		} else {
			if v48 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16252, 4))) = int32(1)
				F__Z19get_default_definerP3THDP8LEX_USERb(m, l0, v48, int32(0))
				mBase = m.M
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v48
			if v45 != 0 {
				v60 = v9 + int32(12)
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4))) = v61
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = v63
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4))) = v65
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v67
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v69
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v71
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				v74 = v73
			} else {
				v74 = v48
			}
			if v74 == int32(0) {
				v123 = int32(1)
			} else {
				v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
				if v77 != int32(1) {
				} else {
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4396, 4)))
					if v80 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 236, 4))) = int32(1)
					}
				}
				v123 = int32(0)
			}
			m.G0 = v9 + int32(32)
			return v123
		}
	} else {
		v87 = int32(1)
		v88 = F__Z16get_current_userP3THDP8LEX_USERb(m, l0, v14)
		mBase = m.M
		v89 = m.ExcPending
		if v89 != 0 {
			return int32(0)
		} else {
			if v88 == int32(0) {
				v123 = v87
				m.G0 = v9 + int32(32)
				return v123
			} else {
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559384, 0, 4)))
				if v92 == v94 {
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v97
					F_my_error(m, int32(1959), int32(0), v9)
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						return int32(0)
					} else {
						v123 = v87
						m.G0 = v9 + int32(32)
						return v123
					}
				} else {
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 4)))
					if v104 != int32(3) {
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l0+int32(184), v13, v109, v110)
						mBase = m.M
						v112 = m.ExcPending
						if v112 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v88
							v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
							v117 = F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_(m, v114, v88, v88+int32(8))
							mBase = m.M
							v118 = m.ExcPending
							if v118 != 0 {
								return int32(0)
							} else {
								v123 = int32(0)
								m.G0 = v9 + int32(32)
								return v123
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v88
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
						v117 = F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_(m, v114, v88, v88+int32(8))
						mBase = m.M
						v118 = m.ExcPending
						if v118 != 0 {
							return int32(0)
						} else {
							v123 = int32(0)
							m.G0 = v9 + int32(32)
							return v123
						}
					}
				}
			}
		}
	}
}
func F__Z18trx_is_interruptedPK5trx_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	v2 = int32(0)
	if l0 == v2 {
		v15 = v2
		return v15
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
		if v5 == int32(0) {
			v15 = v2
			return v15
		} else {
			v8 = F_thd_kill_level(m, v5)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return int32(0)
			} else {
				v15 = base.B2i32(v8 != int32(0))
				return v15
			}
		}
	}
}
func F__Z18ut_print_timestampP8_IO_FILE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int64
	_ = v22
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v28 int64
	_ = v28
	var v36 int32
	_ = v36
	var v38 int64
	_ = v38
	var v47 int32
	_ = v47
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int64
	_ = v72
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	v7 = m.G0
	v9 = v7 - int32(96)
	m.G0 = v9
	v12 = v9 + int32(88)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = int64(0)
	v22 = int64(1000000000)
	v25 = F___wasi_clock_time_get(m, int32(0), v22, v17+int32(8))
	mBase = m.M
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
	v28 = base.I64_div_u_s(v26, v22)
	if v12 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v28
	} else {
	}
	m.G0 = v17 + int32(16)
	v36 = v9 + int32(40)
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(88))), 0, 8)))
	if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v38-int64(67908586878892801)) {
		v47 = int32(0)
		F___secs_to_zone(m, v9+int32(72), v9+int32(76), v47, v9+int32(80))
		mBase = m.M
		v51 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 4))))
		v53 = F___secs_to_tm(m, v38+v51, v36)
		mBase = m.M
		if v47 <= v53 {
		} else {
			v56 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(61)
		}
	} else {
		v56 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(61)
	}
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 8)))
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 8)))
	v65 = m.G1
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(24))), 0, 4))) = v68
	v72 = int64(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(16))), 0, 8))) = base.I64_rotl(v62, v72)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = base.I64_rotl(v61, v72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v60 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v59 + int32(1900)
	v85 = F_fprintf(m, l0, int32(8418705), v9)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		return
	} else {
		m.G0 = v9 + int32(96)
		return
	}
}

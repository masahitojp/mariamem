package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11purge_sys_t25rseg_get_next_history_logEP5trx_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v119 int64
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int64
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v149 int32
	_ = v149
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v208 int64
	_ = v208
	var v214 int32
	_ = v214
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v253 int64
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v288 int64
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int64
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v318 int32
	_ = v318
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v340 int64
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v351 int64
	_ = v351
	var v353 int64
	_ = v353
	var v355 int64
	_ = v355
	var v357 int64
	_ = v357
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int64
	_ = v386
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int64
	_ = v421
	var v423 int32
	_ = v423
	var v424 int64
	_ = v424
	var v427 int32
	_ = v427
	var __phi427 int32
	_ = __phi427
	var v429 int32
	_ = v429
	var __phi429 int32
	_ = __phi429
	var v430 int64
	_ = v430
	var __phi430 int64
	_ = __phi430
	var v433 int32
	_ = v433
	var __phi433 int32
	_ = __phi433
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int64
	_ = v445
	var v462 int32
	_ = v462
	var v475 int32
	_ = v475
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	goto L2
L1:
	;
	goto L114
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587268, 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4)))
	if v16 == int32(-1) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L112
	} else {
		goto L113
	}
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759381), int32(8705287), int32(799))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 8)))
	v26 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27587264, 0, 1))) = uint8(v26)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587240, 0, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587232, 0, 8))) = int64(base.Ui64(v24)>>(uint(int64(16))%64)) + int64(1)
	v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4))))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v37 | v39<<(uint(int64(32))%64)
	v45 = v12 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v45
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE25__emplace_unique_key_argsIS2_JRKNS_21piecewise_construct_tENS_5tupleIJRS3_EEENSM_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS6_PvEEEEbEERKT_DpOT0_(m, v12+int32(24), v45, v12+int32(20))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L4
	} else {
		goto L9
	}
L8:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L9:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4)))
	if v56 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v208 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = base.I64_extend_i32_u(v197) | v208<<(uint(int64(32))%64)
	v214 = v12 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v214
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE25__emplace_unique_key_argsIS2_JRKNS_21piecewise_construct_tENS_5tupleIJRS3_EEENSM_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS6_PvEEEEbEERKT_DpOT0_(m, v12+int32(24), v214, v12+int32(20))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L4
	} else {
		goto L58
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 96, 4))) = int32(-1)
	goto L1
L12:
	;
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	v60 = int32(0)
	v62 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, v59, v60, l0, v60)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L4
	} else {
		goto L15
	}
L13:
	;
	v166 = v56
	goto L14
L14:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 168, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587268, 0, 4)))
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 104, 2))))
	v171 = v167 + v170
	v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 38, 2))))
	v173 = int32(8)
	v177 = v172<<(uint(v173)%32) | int32(base.Ui32(v172)>>(uint(v173)%32))
	v179 = v177 & int32(65535)
	if base.Ui32(v179) < base.Ui32(int32(44)) {
		v201 = v169
		goto L11
	} else {
		goto L55
	}
L15:
	;
	if v62 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v74 = m.G0
	v76 = v74 - int32(16)
	m.G0 = v76
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587212, 0, 4)))
	if v79 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4))) = v62
	v166 = v62
	goto L14
L19:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587268, 0, 4)))
	v201 = v164
	goto L11
L20:
	;
	m.G0 = v76 + int32(16)
	goto L19
L21:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587208, 0, 4)))
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 8)))
	v85 = base.I32_wrap_i64(v84)
	v86 = int32(1)
	v89 = base.I32_popcnt(v79)
	if base.Ui32(v89) <= base.Ui32(v86) {
		v94 = v85 & (v79 - v86)
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v94<<(uint(int32(2))%32))), 0, 4)))
	if v98 == int32(0) {
		goto L20
	} else {
		goto L25
	}
L23:
	;
	if base.Ui32(v85) < base.Ui32(v79) {
		v94 = v85
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v93 = base.I32_rem_u_s(v85, v79)
	v94 = v93
	goto L22
L25:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v101 == int32(0) {
		goto L20
	} else {
		goto L26
	}
L26:
	;
	if base.Ui32(v89) < base.Ui32(int32(2)) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE6removeENS_21__hash_const_iteratorIPNS_11__hash_nodeIS6_PvEEEE(m, v76+int32(4), int32(27587208), v138)
	mBase = m.M
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(0)
	if v149 != 0 {
		goto L52
	} else {
		goto L53
	}
L28:
	;
	v108 = v101
	goto L31
L29:
	;
	goto L30
L30:
	;
	v122 = v101
	goto L40
L31:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	if v85 != v115 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L20
L33:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	if v121 != 0 {
		v108 = v121
		goto L31
	} else {
		goto L39
	}
L34:
	;
	if (v79-int32(1))&v115 == v94 {
		goto L33
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 8)))
	if v119 == v84 {
		v138 = v108
		goto L27
	} else {
		goto L38
	}
L37:
	;
	goto L20
L38:
	;
	goto L33
L39:
	;
	goto L32
L40:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	if v85 != v129 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L20
L42:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	if v137 != 0 {
		v122 = v137
		goto L40
	} else {
		goto L51
	}
L43:
	;
	if base.Ui32(v79) <= base.Ui32(v129) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 8)))
	if v135 == v84 {
		v138 = v122
		goto L27
	} else {
		goto L50
	}
L46:
	;
	v132 = base.I32_rem_u_s(v129, v79)
	v133 = v132
	goto L48
L47:
	;
	v133 = v129
	goto L48
L48:
	;
	if v133 == v94 {
		goto L42
	} else {
		goto L49
	}
L49:
	;
	goto L20
L50:
	;
	goto L42
L51:
	;
	goto L41
L52:
	;
	F___wrap_free(m, v149)
	mBase = m.M
	goto L54
L53:
	;
	goto L54
L54:
	;
	goto L20
L55:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.Ui32(v183-int32(46)) <= base.Ui32(v179) {
		v201 = v169
		goto L11
	} else {
		goto L56
	}
L56:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 34, 4)))
	v193 = int32(8)
	v197 = int32(base.Ui32((v187^base.I32_rotr(v187, int32(16)))&int32(-16711936))>>(uint(v193)%32)) ^ base.I32_rotr(v187, v193)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 76, 4)))
	if base.Ui32(v197) < base.Ui32(v199) {
		goto L10
	} else {
		goto L57
	}
L57:
	;
	v201 = v169
	goto L11
L58:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 16, 4)))
	if v225 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	v229 = int32(0)
	v231 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, v228, v229, l0, v229)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L4
	} else {
		goto L62
	}
L60:
	;
	v333 = v225
	goto L61
L61:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 168, 4)))
	v336 = v177 - int32(34)
	v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+v336&int32(65535))), 8, 8)))
	if v340 == int64(0) {
		goto L1
	} else {
		goto L102
	}
L62:
	;
	if v231 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v243 = m.G0
	v245 = v243 - int32(16)
	m.G0 = v245
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587212, 0, 4)))
	if v248 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 16, 4))) = v231
	v333 = v231
	goto L61
L66:
	;
	goto L1
L67:
	;
	m.G0 = v245 + int32(16)
	goto L66
L68:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587208, 0, 4)))
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 8)))
	v254 = base.I32_wrap_i64(v253)
	v255 = int32(1)
	v258 = base.I32_popcnt(v248)
	if base.Ui32(v258) <= base.Ui32(v255) {
		v263 = v254 & (v248 - v255)
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+v263<<(uint(int32(2))%32))), 0, 4)))
	if v267 == int32(0) {
		goto L67
	} else {
		goto L72
	}
L70:
	;
	if base.Ui32(v254) < base.Ui32(v248) {
		v263 = v254
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v262 = base.I32_rem_u_s(v254, v248)
	v263 = v262
	goto L69
L72:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	if v270 == int32(0) {
		goto L67
	} else {
		goto L73
	}
L73:
	;
	if base.Ui32(v258) < base.Ui32(int32(2)) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE6removeENS_21__hash_const_iteratorIPNS_11__hash_nodeIS6_PvEEEE(m, v245+int32(4), int32(27587208), v307)
	mBase = m.M
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4))) = int32(0)
	if v318 != 0 {
		goto L99
	} else {
		goto L100
	}
L75:
	;
	v277 = v270
	goto L78
L76:
	;
	goto L77
L77:
	;
	v291 = v270
	goto L87
L78:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 4, 4)))
	if v254 != v284 {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L67
L80:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	if v290 != 0 {
		v277 = v290
		goto L78
	} else {
		goto L86
	}
L81:
	;
	if (v248-int32(1))&v284 == v263 {
		goto L80
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 8, 8)))
	if v288 == v253 {
		v307 = v277
		goto L74
	} else {
		goto L85
	}
L84:
	;
	goto L67
L85:
	;
	goto L80
L86:
	;
	goto L79
L87:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4)))
	if v254 != v298 {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	goto L67
L89:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4)))
	if v306 != 0 {
		v291 = v306
		goto L87
	} else {
		goto L98
	}
L90:
	;
	if base.Ui32(v248) <= base.Ui32(v298) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	goto L92
L92:
	;
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 8)))
	if v304 == v253 {
		v307 = v291
		goto L74
	} else {
		goto L97
	}
L93:
	;
	v301 = base.I32_rem_u_s(v298, v248)
	v302 = v301
	goto L95
L94:
	;
	v302 = v298
	goto L95
L95:
	;
	if v302 == v263 {
		goto L89
	} else {
		goto L96
	}
L96:
	;
	goto L67
L97:
	;
	goto L89
L98:
	;
	goto L88
L99:
	;
	F___wrap_free(m, v318)
	mBase = m.M
	goto L101
L100:
	;
	goto L101
L101:
	;
	goto L67
L102:
	;
	v343 = int32(27587268)
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587268, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 96, 4))) = v197
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587268, 0, 4)))
	v351 = int64(16711680)
	v353 = int64(24)
	v355 = int64(4278190080)
	v357 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 104, 8))) = base.I64_extend_i32_u(v336)&int64(65535) | (v340&v351<<(uint(v353)%64)|v340&v355<<(uint(v357)%64)|(int64(base.Ui64(v340)>>(uint(v357)%64))&v355|int64(base.Ui64(v340)>>(uint(v353)%64))&v351|(int64(base.Ui64(v340)>>(uint(int64(40))%64))&int64(65280)|int64(base.Ui64(v340)>>(uint(int64(56))%64)))))<<(uint(int64(16))%64)
	v383 = F___pthread_mutex_lock(m, int32(27587300))
	mBase = m.M
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587268, 0, 4)))
	v386 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = int64(base.Ui64(v386)>>(uint(v357)%64))&int64(72057594037927680) | base.I64_extend_i32_u(int32(base.Ui32(v385-int32(18656576))>>(uint(int32(7))%32))&int32(255))
	F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy(m, int32(27587288), v12+int32(24))
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L4
	} else {
		goto L103
	}
L103:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587292, 0, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587288, 0, 4)))
	v411 = (v406 - v408) >> (uint(int32(3)) % 32)
	if v411 < int32(2) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v462 = F___pthread_mutex_unlock(m, int32(27587300))
	mBase = m.M
	goto L3
L105:
	;
	v417 = int32(base.Ui32(v411-int32(2)) >> (uint(int32(1)) % 32))
	v420 = v408 + v417<<(uint(int32(3))%32)
	v421 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 8)))
	v423 = v406 - int32(8)
	v424 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 8)))
	if base.Ui64(v421) <= base.Ui64(v424) {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	__phi427 = v417
	__phi429 = v420
	__phi430 = v421
	__phi433 = v423
	v427 = __phi427
	v429 = __phi429
	v430 = __phi430
	v433 = __phi433
	goto L107
L107:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 8))) = v430
	if v427 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8))) = v424
	goto L104
L109:
	;
	goto L108
L110:
	;
	v438 = int32(1)
	v441 = int32(base.Ui32(v427-v438) >> (uint(v438) % 32))
	v444 = v408 + v441<<(uint(int32(3))%32)
	v445 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 8)))
	if base.Ui64(v424) < base.Ui64(v445) {
		__phi427 = v441
		__phi429 = v444
		__phi430 = v445
		__phi433 = v429
		v427 = __phi427
		v429 = __phi429
		v430 = __phi430
		v433 = __phi433
		goto L107
	} else {
		goto L111
	}
L111:
	;
	goto L109
L112:
	;
	return int32(0)
L113:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L114:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587268, 0, 4)))
	v488 = v486 + int32(4)
	goto L118
L115:
	;
	v524 = F__ZN11purge_sys_t15choose_next_logEP5trx_t(m, l0)
	mBase = m.M
	v525 = m.ExcPending
	if v525 != 0 {
		goto L112
	} else {
		goto L130
	}
L117:
	;
	goto L115
L118:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 4, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 4)))
	v500 = int32(1)
	v504 = v499 & int32(2147483647)
	if v504 != v500 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	if v511 != 0 {
		goto L127
	} else {
		goto L128
	}
L120:
	;
	v507 = v499 - v500
	goto L122
L121:
	;
	v507 = int32(0)
	goto L122
L122:
	;
	if v504 != int32(2147483647) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v511 = v507
	goto L125
L124:
	;
	v511 = int32(0)
	goto L125
L125:
	;
	v513 = base.AtomicRmwCmpxchg32(m, v488, int32(0), v499, v511)
	if v513 != v499 {
		goto L118
	} else {
		goto L126
	}
L126:
	;
	goto L119
L127:
	;
	goto L117
L128:
	;
	v515 = int32(0)
	if base.B2i32(v498 == v515)&base.B2i32(v515 <= v499) != 0 {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	F___wasilibc_futex_wake_wasix(m, v488, v504)
	mBase = m.M
	goto L127
L130:
	;
	m.G0 = v12 + int32(32)
	return v524
}
func F__ZN11purge_sys_t8stop_FTSEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v32 int64
	_ = v32
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v65 int32
	_ = v65
	v2 = m.G0
	v4 = v2 - int32(16)
	m.G0 = v4
	v7 = int32(1)
	v9 = base.AtomicRmwAdd32(m, int32(27587008), int32(80), v7)
	v12 = base.AtomicLoad32_8u(m, int32(27587083), int32(0))
	if v12 == v7 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v4 + int32(16)
	return
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 8))) = int64(1000000000)
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(8))), 0, 8)))
	if v28 <= int64(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v65 = base.AtomicLoad32_8u(m, int32(27587083), int32(0))
	if v65 != 0 {
		goto L4
	} else {
		goto L16
	}
L7:
	;
	m.G0 = v26 + int32(16)
	goto L6
L8:
	;
	v32 = base.I64_div_u_s(v28, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v32
	v36 = v32*int64(3294967296) + v28
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = uint32(v36)
	v38 = m.G1
	goto L9
L9:
	;
	v44 = F_clock_nanosleep(m, v26)
	mBase = m.M
	if v44 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L7
L11:
	;
	v45 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v44
	v49 = int32(-1)
	goto L13
L12:
	;
	v49 = int32(0)
	goto L13
L13:
	;
	if v49 != int32(-1) {
		goto L7
	} else {
		goto L14
	}
L14:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v52 == int32(27) {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	goto L10
L16:
	;
	goto L5
}

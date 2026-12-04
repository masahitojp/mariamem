package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10recv_sys_t10parse_initE9page_id_t(m *base.Module, l0 int64) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v105 int32
	_ = v105
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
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
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v478 int64
	_ = v478
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739384, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = l0
	goto L2
L1:
	;
	m.G0 = v9 + int32(32)
	return
L2:
	;
	F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE21__emplace_unique_implIJNS_4pairIS3_yEEEEENSD_INS_15__tree_iteratorIS4_PNS_11__tree_nodeIS4_PvEElEEbEEDpOT_(m, v9+int32(24), v9+int32(8))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	if v118 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L4:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L39
	} else {
		goto L40
	}
L5:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
	if v21 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739428, 0, 4)))
	if v30 != int32(18739420) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 8)))
	if base.Ui64(v12) <= base.Ui64(v23) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618844, 0, 4))) = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 8))) = v12
	goto L6
L9:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	if v75 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L10:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 8)))
	if v33 == l0 {
		v71 = v30
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739420, 0, 4)))
	if v36 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L12
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739428, 0, 4))) = v48
	v71 = v48
	goto L9
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739428, 0, 4))) = int32(18739420)
	goto L1
L16:
	;
	v41 = v36
	v42 = int32(18739420)
	goto L17
L17:
	;
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 8)))
	v47 = base.B2i32(base.Ui64(v46) < base.Ui64(l0))
	if base.Ui64(v46) < base.Ui64(l0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	if v48 == int32(18739420) {
		goto L15
	} else {
		goto L26
	}
L19:
	;
	v48 = v42
	goto L21
L20:
	;
	v48 = v41
	goto L21
L21:
	;
	if base.Ui64(v46) < base.Ui64(l0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v51 = int32(4)
	goto L24
L23:
	;
	v51 = int32(0)
	goto L24
L24:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v51)), 0, 4)))
	if v53 != 0 {
		v41 = v53
		v42 = v48
		goto L17
	} else {
		goto L25
	}
L25:
	;
	goto L18
L26:
	;
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 8)))
	if base.Ui64(v56) <= base.Ui64(l0) {
		goto L14
	} else {
		goto L27
	}
L27:
	;
	goto L15
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739428, 0, 4))) = v95
	F__ZN11page_recv_t6recs_t5clearEv(m, v71+int32(28))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L4
	} else {
		goto L38
	}
L29:
	;
	v79 = v71
	goto L32
L30:
	;
	goto L31
L31:
	;
	v91 = v75
	goto L35
L32:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if v79 != v85 {
		v79 = v84
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v95 = v84
	goto L28
L34:
	;
	goto L33
L35:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	if v93 != 0 {
		v91 = v93
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v95 = v91
	goto L28
L37:
	;
	goto L36
L38:
	;
	goto L3
L39:
	;
	return
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739416, 0, 4)))
	if v71 == v144 {
		goto L51
	} else {
		goto L52
	}
L42:
	;
	v122 = v71
	goto L45
L43:
	;
	goto L44
L44:
	;
	v134 = v118
	goto L48
L45:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	if v122 != v128 {
		v122 = v127
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v138 = v127
	goto L41
L47:
	;
	goto L46
L48:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	if v136 != 0 {
		v134 = v136
		goto L48
	} else {
		goto L50
	}
L49:
	;
	v138 = v134
	goto L41
L50:
	;
	goto L49
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739416, 0, 4))) = v138
	goto L53
L52:
	;
	goto L53
L53:
	;
	v148 = int32(18739424)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4))) = v150 - int32(1)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739420, 0, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	if v162 != 0 {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	if v71 == int32(0) {
		goto L189
	} else {
		goto L190
	}
L55:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	if v207 == v200 {
		goto L66
	} else {
		goto L67
	}
L56:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 4))) = v195
	v200 = v189
	v201 = v195
	v202 = v191
	v206 = int32(0)
	goto L55
L57:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	if v163 == int32(0) {
		v189 = v71
		v191 = v162
		goto L56
	} else {
		goto L60
	}
L58:
	;
	v177 = v71
	goto L59
L59:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4)))
	if v183 != 0 {
		v189 = v177
		v191 = v183
		goto L56
	} else {
		goto L64
	}
L60:
	;
	v169 = v163
	goto L61
L61:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	if v174 != 0 {
		v169 = v174
		goto L61
	} else {
		goto L63
	}
L62:
	;
	v177 = v169
	goto L59
L63:
	;
	goto L62
L64:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 4)))
	v200 = v177
	v201 = v184
	v202 = int32(0)
	v206 = int32(1)
	goto L55
L65:
	;
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 12, 1))))
	if v71 != v200 {
		goto L72
	} else {
		goto L73
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v202
	if v155 == v200 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4))) = v202
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 8, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v217 = v155
	v218 = v216
	goto L65
L69:
	;
	v217 = v202
	v218 = int32(0)
	goto L65
L70:
	;
	goto L71
L71:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 8, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
	v217 = v155
	v218 = v213
	goto L65
L72:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 8, 4))) = v221
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	if v223 == v71 {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	v237 = v217
	goto L74
L74:
	;
	if v237 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L75:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4))) = v227
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 8, 4))) = v200
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4))) = v230
	if v230 != 0 {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v200
	goto L75
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 4, 4))) = v200
	goto L75
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 4))) = v200
	goto L81
L80:
	;
	goto L81
L81:
	;
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 12, 1))) = uint8(v233)
	if v217 == v71 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v236 = v200
	goto L84
L83:
	;
	v236 = v217
	goto L84
L84:
	;
	v237 = v236
	goto L74
L85:
	;
	goto L54
L86:
	;
	if v219&int32(1) == int32(0) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	if v206 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v245 = v237
	v248 = v218
	goto L91
L89:
	;
	goto L90
L90:
	;
	v458 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 12, 1))) = uint8(v458)
	goto L85
L91:
	;
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 12, 1))))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	if v255 != v248 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 8, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4)))
	if v448 == v453 {
		goto L185
	} else {
		goto L186
	}
L94:
	;
	if v253&int32(1) == int32(0) {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L96
L96:
	;
	if v253&int32(1) == int32(0) {
		goto L142
	} else {
		goto L143
	}
L97:
	;
	v261 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 12, 1))) = uint8(v261)
	v263 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 12, 1))) = uint8(v263)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 4, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 4, 4))) = v267
	if v267 != 0 {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	v282 = v245
	v285 = v248
	goto L99
L99:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	if v287 != 0 {
		goto L114
	} else {
		goto L115
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 8, 4))) = v265
	goto L102
L101:
	;
	goto L102
L102:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 8, 4))) = v270
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	if v272 == v265 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 8, 4))) = v266
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	if v245 == v278 {
		goto L107
	} else {
		goto L108
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4))) = v266
	goto L103
L105:
	;
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 4))) = v266
	goto L103
L107:
	;
	v280 = v248
	goto L109
L108:
	;
	v280 = v245
	goto L109
L109:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 4)))
	v282 = v280
	v285 = v281
	goto L99
L110:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 8, 4)))
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 12, 1))) = uint8(v330)
	v332 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 12, 1))) = uint8(v332)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 12, 1))) = uint8(v332)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 8, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4))) = v339
	if v339 != 0 {
		goto L135
	} else {
		goto L136
	}
L111:
	;
	v310 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 12, 1))) = uint8(v310)
	v312 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 12, 1))) = uint8(v312)
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4))) = v315
	if v315 != 0 {
		goto L128
	} else {
		goto L129
	}
L112:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 12, 1))))
	if v306 == int32(1) {
		goto L111
	} else {
		goto L127
	}
L113:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 4, 4)))
	if v302 == int32(0) {
		goto L111
	} else {
		goto L126
	}
L114:
	;
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 12, 1))))
	if v288 != int32(1) {
		goto L113
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 4, 4)))
	if v291 != 0 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	goto L116
L118:
	;
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 12, 1))))
	if v292 != int32(1) {
		v305 = v291
		goto L112
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	v295 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 12, 1))) = uint8(v295)
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4)))
	if v282 != v297 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	goto L120
L122:
	;
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 12, 1))))
	if v299 != 0 {
		v445 = v282
		v448 = v297
		goto L93
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	v300 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 12, 1))) = uint8(v300)
	goto L54
L125:
	;
	goto L124
L126:
	;
	v305 = v302
	goto L112
L127:
	;
	v328 = v285
	goto L110
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 8, 4))) = v285
	goto L130
L129:
	;
	goto L130
L130:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 8, 4))) = v318
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	if v320 == v285 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 4, 4))) = v285
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4))) = v314
	v328 = v314
	goto L110
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4))) = v314
	goto L131
L133:
	;
	goto L134
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4))) = v314
	goto L131
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 4))) = v337
	goto L137
L136:
	;
	goto L137
L137:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 8, 4))) = v342
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4)))
	if v344 == v337 {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4))) = v337
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 8, 4))) = v338
	goto L54
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4))) = v338
	goto L138
L140:
	;
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 4, 4))) = v338
	goto L138
L142:
	;
	v354 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 12, 1))) = uint8(v354)
	v356 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 12, 1))) = uint8(v356)
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4))) = v360
	if v360 != 0 {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	v375 = v245
	v378 = v248
	goto L144
L144:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4)))
	if v380 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 8, 4))) = v358
	goto L147
L146:
	;
	goto L147
L147:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 8, 4))) = v363
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4)))
	if v365 == v358 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4))) = v358
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 8, 4))) = v359
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	if v245 == v371 {
		goto L152
	} else {
		goto L153
	}
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4))) = v359
	goto L148
L150:
	;
	goto L151
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4))) = v359
	goto L148
L152:
	;
	v373 = v248
	goto L154
L153:
	;
	v373 = v245
	goto L154
L154:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	v375 = v373
	v378 = v374
	goto L144
L155:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 8, 4)))
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 12, 1))) = uint8(v425)
	v427 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 12, 1))) = uint8(v427)
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 12, 1))) = uint8(v427)
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 8, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4))) = v434
	if v434 != 0 {
		goto L178
	} else {
		goto L179
	}
L156:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 4)))
	if v386 != 0 {
		goto L160
	} else {
		goto L161
	}
L157:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 12, 1))))
	if v383 == int32(1) {
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v423 = v378
	goto L155
L159:
	;
	if v380 != 0 {
		goto L165
	} else {
		goto L166
	}
L160:
	;
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 12, 1))))
	if v387 != int32(1) {
		goto L159
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	v390 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 12, 1))) = uint8(v390)
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4)))
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 12, 1))))
	if base.B2i32(v393 == int32(1))&base.B2i32(v375 != v392) != 0 {
		v445 = v375
		v448 = v392
		goto L93
	} else {
		goto L164
	}
L163:
	;
	goto L162
L164:
	;
	v398 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 12, 1))) = uint8(v398)
	goto L54
L165:
	;
	v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 12, 1))))
	if v400 != int32(1) {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	v404 = v386
	goto L167
L167:
	;
	v405 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 12, 1))) = uint8(v405)
	v407 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 12, 1))) = uint8(v407)
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 4))) = v410
	if v410 != 0 {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	v423 = v378
	goto L155
L169:
	;
	goto L170
L170:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 4, 4)))
	v404 = v403
	goto L167
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v378
	goto L173
L172:
	;
	goto L173
L173:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 8, 4))) = v413
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	if v415 == v378 {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 4))) = v378
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4))) = v409
	v423 = v409
	goto L155
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4))) = v409
	goto L174
L176:
	;
	goto L177
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 4, 4))) = v409
	goto L174
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 8, 4))) = v432
	goto L180
L179:
	;
	goto L180
L180:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 8, 4))) = v437
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	if v439 == v432 {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 4, 4))) = v432
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 8, 4))) = v433
	goto L54
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4))) = v433
	goto L181
L183:
	;
	goto L184
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 4, 4))) = v433
	goto L181
L185:
	;
	v455 = int32(4)
	goto L187
L186:
	;
	v455 = int32(0)
	goto L187
L187:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450+v455)), 0, 4)))
	v245 = v445
	v248 = v457
	goto L91
L188:
	;
	goto L1
L189:
	;
	F_dlfree(m, v71)
	mBase = m.M
	goto L188
L190:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v471 == int32(0) {
		goto L189
	} else {
		goto L191
	}
L191:
	;
	v475 = F_malloc_usable_size(m, v71)
	mBase = m.M
	v478 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v475))
	goto L189
}
func F__ZN10recv_sys_t11recover_lowERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEER5mtr_tP11buf_block_ty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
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
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v124 int32
	_ = v124
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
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
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v200 int32
	_ = v200
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	v12 = F__ZN11fil_space_t3getEj(m, v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 688, 4))) = v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = v16
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v16
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 696, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 712, 4))) = v16
		v33 = l1 + int32(164)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4))) = v33
		v36 = l1 + int32(172)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4))) = v36
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = v36
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = v33
		v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
		v42 = v40 & int32(192)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v42)
		v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
		v46 = v44 | int32(3)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v46)
		v49 = v10 + int32(24)
		if v12 != 0 {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 192, 4)))
			if v52&int32(16) != 0 {
				v65 = int32(0)
			} else {
				v60 = int32(base.Ui32(v52)>>(uint(int32(1))%32)) & int32(7)
				if v60 != 0 {
					v63 = int32(512) << (uint(v60) % 32)
				} else {
					v63 = int32(0)
				}
				v65 = v63
			}
			v66 = F__Z15buf_page_createP11fil_space_tjmP5mtr_tP11buf_block_t(m, v12, v51, v65, l1, l2)
			mBase = m.M
			v67 = m.ExcPending
			if v67 != 0 {
				return int32(0)
			} else {
				if v66 == l2 {
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 160, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 160, 4))) = v159 + int32(1)
					v163 = F__ZL17recv_recover_pageP11buf_block_tR5mtr_tR11page_recv_tP11fil_space_ty(m, v66, l1, v49, v12, l3)
					mBase = m.M
					v164 = m.ExcPending
					if v164 != 0 {
						return int32(0)
					} else {
						v167 = base.AtomicRmwSub32(m, v12, int32(92), int32(1))
						if v163 == int32(0) {
							v190 = int32(0)
							if v190 != 0 {
								v200 = v190
							} else {
								v200 = int32(-1)
							}
							return v200
						} else {
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 160, 4)))
							v173 = v171 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 160, 4))) = v173
							if v173 != 0 {
								v190 = v163
								if v190 != 0 {
									v200 = v190
								} else {
									v200 = int32(-1)
								}
								return v200
							} else {
								v175 = int32(0)
								atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v163, int32(164), 4))), uint32(v175))
								atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v163, int32(156), 4))), uint32(v175))
								v181 = int32(3)
								v183 = base.AtomicRmwSub32(m, v163, int32(32), v181)
								if v183 == v181 {
									v190 = v163
									if v190 != 0 {
										v200 = v190
									} else {
										v200 = int32(-1)
									}
									return v200
								} else {
									F__ZN14srw_mutex_implILb1EE4wakeEv(m, v163+int32(32))
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return int32(0)
									} else {
										v190 = v163
										if v190 != 0 {
											v200 = v190
										} else {
											v200 = int32(-1)
										}
										return v200
									}
								}
							}
						}
					}
				} else {
					v71 = base.AtomicRmwSub32(m, v12, int32(92), int32(1))
					F__ZN5mtr_t6commitEv(m, l1)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				}
			}
		} else {
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 8)))
			if base.I32_wrap_i64(v73) == int32(0) {
				v87 = base.I32_wrap_i64(int64(base.Ui64(v73) >> (uint(int64(32)) % 64)))
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618796, 0, 4)))
				if v89 == int32(0) {
					v124 = int32(27618796)
				} else {
					v93 = int32(27618796)
					v97 = v89
					for {
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4)))
						v103 = base.B2i32(base.Ui32(v102) < base.Ui32(v87))
						if base.Ui32(v102) < base.Ui32(v87) {
							v104 = v93
						} else {
							v104 = v97
						}
						if base.Ui32(v102) < base.Ui32(v87) {
							v107 = int32(4)
						} else {
							v107 = int32(0)
						}
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v107)), 0, 4)))
						if v109 != 0 {
							v93 = v104
							v97 = v109
							continue
						} else {
							break
						}
						break
					}
					if v104 == int32(27618796) {
						v124 = int32(27618796)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4)))
						if base.Ui32(v112) <= base.Ui32(v87) {
							v124 = v104
						} else {
							v124 = int32(27618796)
						}
					}
				}
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 80, 4)))
				if v136&int32(16) != 0 {
					v149 = int32(0)
				} else {
					v144 = int32(base.Ui32(v136)>>(uint(int32(1))%32)) & int32(7)
					if v144 != 0 {
						v147 = int32(512) << (uint(v144) % 32)
					} else {
						v147 = int32(0)
					}
					v149 = v147
				}
				v150 = F__ZL19buf_page_create_low9page_id_tmP5mtr_tP11buf_block_t(m, base.I64_extend_i32_u(v87)<<(uint(int64(32))%64), v149, l1, l2)
				mBase = m.M
				v151 = m.ExcPending
				if v151 != 0 {
					return int32(0)
				} else {
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 160, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 160, 4))) = v152 + int32(1)
					v157 = F__ZL17recv_recover_pageP11buf_block_tR5mtr_tR11page_recv_tP11fil_space_ty(m, v150, l1, v49, int32(0), l3)
					mBase = m.M
					v158 = m.ExcPending
					if v158 != 0 {
						return int32(0)
					} else {
						v190 = v157
						if v190 != 0 {
							v200 = v190
						} else {
							v200 = int32(-1)
						}
						return v200
					}
				}
			} else {
				F__ZN5mtr_t6commitEv(m, l1)
				mBase = m.M
				v82 = m.ExcPending
				if v82 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			}
		}
	}
}
func F__ZN10recv_sys_t14set_corrupt_fsEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
	if v3 == int32(0) {
		v6 = m.G0
		F__Z21sql_print_informationPKcz(m, int32(8836152), int32(0))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v19 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739357, 0, 1))) = uint8(v19)
			return
		}
	} else {
		v19 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739357, 0, 1))) = uint8(v19)
		return
	}
}

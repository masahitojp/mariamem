package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL17check_init_stringP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v4 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = int32(8951523)
	} else {
	}
	return int32(0)
}
func F__ZL17check_sql_log_binP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v9 == int32(2) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(8753585)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v12
		F_my_error(m, int32(1238), int32(0), v7)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v39 = int32(1)
			m.G0 = v7 + int32(16)
			return v39
		}
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
		if v22 != 0 {
			v31 = int32(1695)
			v32 = int32(0)
			F_my_error(m, v31, v32, v32)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v39 = int32(1)
				m.G0 = v7 + int32(16)
				return v39
			}
		} else {
			v24 = int32(0)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
			if v25&int32(1) == v24 {
				v39 = v24
				m.G0 = v7 + int32(16)
				return v39
			} else {
				v31 = int32(1694)
				v32 = int32(0)
				F_my_error(m, v31, v32, v32)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v39 = int32(1)
					m.G0 = v7 + int32(16)
					return v39
				}
			}
		}
	}
}
func F__ZL17client_stats_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v6 = F__ZL15send_user_statsP3THDP7st_hashP5TABLE(m, l0, int32(27499216), v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZL17end_unique_updateP4JOINP13st_join_tableb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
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
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v134 int64
	_ = v134
	var v135 int64
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v150 int64
	_ = v150
	var v152 int32
	_ = v152
	var v153 int64
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int64
	_ = v176
	var v177 int64
	_ = v177
	var v182 int64
	_ = v182
	var v185 int64
	_ = v185
	var v192 int32
	_ = v192
	var v193 int64
	_ = v193
	var v194 int64
	_ = v194
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int64
	_ = v208
	var v212 int64
	_ = v212
	var v213 int64
	_ = v213
	var v215 int64
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v226 int64
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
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
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int64
	_ = v327
	var v329 int64
	_ = v329
	var v331 int32
	_ = v331
	var v332 int64
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v355 int64
	_ = v355
	var v356 int64
	_ = v356
	var v361 int64
	_ = v361
	var v364 int64
	_ = v364
	var v371 int32
	_ = v371
	var v372 int64
	_ = v372
	var v373 int64
	_ = v373
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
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
	var v387 int64
	_ = v387
	var v391 int64
	_ = v391
	var v392 int64
	_ = v392
	var v394 int64
	_ = v394
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v464 int32
	_ = v464
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v485 int64
	_ = v485
	var v492 int32
	_ = v492
	if l2 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 10404, 4)))
	if v476 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L2:
	;
	v464 = int32(0)
	goto L4
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v13 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v464
L5:
	;
	v18 = v13
	v19 = v12 + int32(4)
	goto L8
L6:
	;
	goto L7
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 736, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4)))
	if v44 != v45 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 872, 4)))
	m.T0[v26].(func(*base.Module, int32))(m, v18)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v31 != 0 {
		v18 = v31
		v19 = v19 + int32(4)
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	v49 = v44
	goto L16
L14:
	;
	goto L15
L15:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v76 = v73
	goto L20
L16:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(68))), 0, 4)))
	m.T0[v58].(func(*base.Module, int32))(m, v49)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L10
	} else {
		goto L18
	}
L17:
	;
	goto L15
L18:
	;
	v62 = v49 + int32(76)
	if v62 != v45 {
		v49 = v62
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	if v83 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 736, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 32, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	if v91 != 0 {
		goto L27
	} else {
		goto L28
	}
L22:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 856, 4)))
	m.T0[v85].(func(*base.Module, int32))(m, v83)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L10
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	goto L21
L25:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v76 = v88
	goto L20
L26:
	;
	v464 = int32(-1)
	goto L4
L27:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v97 = v91
	v98 = v90 + int32(4)
	goto L30
L28:
	;
	goto L29
L29:
	;
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	v135 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v134 + v135
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 32, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 3568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 3568, 4))) = v142 + int32(1)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 32, 4)))
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 10112, 8)))
	v150 = v148 + v135
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 10112, 8))) = v150
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 48, 4)))
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4544, 8)))
	if base.Ui64(v153) < base.Ui64(v150) {
		goto L41
	} else {
		goto L42
	}
L30:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 112, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v97)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L10
	} else {
		goto L33
	}
L31:
	;
	goto L29
L32:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v122 != 0 {
		v97 = v122
		v98 = v98 + int32(4)
		goto L30
	} else {
		goto L40
	}
L33:
	;
	if v106 == int32(1) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 70, 1))))
	if v110&int32(2) != 0 {
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 372, 4)))
	m.T0[v115].(func(*base.Module, int32, int32))(m, v97, int32(1))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L10
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 16248, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 556, 4)))
	if v119 == int32(5) {
		goto L26
	} else {
		goto L39
	}
L39:
	;
	goto L32
L40:
	;
	goto L31
L41:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v147)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L10
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 1064, 4)))
	if v157 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L43
L45:
	;
	if v221 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L46:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 648, 4)))
	v162 = m.T0[v161].(func(*base.Module, int32, int32) int32)(m, v139, v138)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L10
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 32, 4)))
	v168 = m.G0
	v170 = v168 - int32(16)
	m.G0 = v170
	v173 = F_gettimeofday(m, v170)
	mBase = m.M
	if v173 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v221 = v162
	goto L45
L50:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 16, 8))) = v185
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 10640, 4)))
	if v192 != 0 {
		goto L56
	} else {
		goto L57
	}
L51:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v185
	m.G0 = v170 + int32(16)
	goto L50
L52:
	;
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 8, 8)))
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8)))
	v185 = v176 + v177*int64(1000000)
	goto L51
L53:
	;
	goto L54
L54:
	;
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v185 = v182 + int64(1)
	goto L51
L55:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 648, 4)))
	v202 = m.T0[v201].(func(*base.Module, int32, int32) int32)(m, v139, v138)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L10
	} else {
		goto L59
	}
L56:
	;
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 8)))
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 8))) = v193 + (v185 - v194)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 10640, 4))) = int32(0)
	goto L58
L57:
	;
	goto L58
L58:
	;
	goto L55
L59:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 1064, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 32, 4)))
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 8))) = v208 + int64(1)
	v212 = F_my_timer_microseconds(m)
	mBase = m.M
	v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 16, 8)))
	v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 8))) = v212 - v213 + v215
	F__Z24process_gap_time_trackerP3THDy(m, v206, v212)
	mBase = m.M
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 24, 4)))
	if v219 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v221 = v202
	goto L45
L61:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v206, v219, v212)
	mBase = m.M
	goto L63
L62:
	;
	goto L63
L63:
	;
	goto L60
L64:
	;
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 768, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 768, 8))) = v226 + int64(1)
	goto L1
L65:
	;
	goto L66
L66:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v231 = F__ZN7handler11get_dup_keyEi(m, v230, v221)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L10
	} else {
		goto L67
	}
L67:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v231 < int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 40, 4)))
	m.T0[v238].(func(*base.Module, int32, int32, int32))(m, v233, v221, int32(0))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L10
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 404, 4)))
	if v241 != int32(2) {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L26
L72:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 40, 4)))
	m.T0[v442].(func(*base.Module, int32, int32, int32))(m, v439, v437, int32(0))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L10
	} else {
		goto L133
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 388, 4))) = int32(64)
	v246 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 404, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 352, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 332, 4))) = v246
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 636, 4)))
	v254 = m.T0[v253].(func(*base.Module, int32) int32)(m, v233)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L10
	} else {
		goto L76
	}
L74:
	;
	v270 = v233
	v271 = v221
	goto L75
L75:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 128, 4)))
	v274 = F__ZN7handler10ha_rnd_posEPhS0_(m, v270, v272, v273)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L10
	} else {
		goto L83
	}
L76:
	;
	if v254 != 0 {
		v437 = v254
		goto L72
	} else {
		goto L77
	}
L77:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 640, 4)))
	v260 = m.T0[v259].(func(*base.Module, int32, int32) int32)(m, v256, int32(0))
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L10
	} else {
		goto L78
	}
L78:
	;
	v262 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 352, 4))) = v262
	if v260 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v266 = v262
	goto L81
L80:
	;
	v266 = int32(2)
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 404, 4))) = v266
	if v260 != 0 {
		v437 = v260
		goto L72
	} else {
		goto L82
	}
L82:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v270 = v269
	v271 = int32(0)
	goto L75
L83:
	;
	if v274 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 4)))
	m.T0[v279].(func(*base.Module, int32, int32, int32))(m, v276, v271, int32(0))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L10
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 424, 4)))
	if v283 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	goto L26
L88:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
	base.MemoryCopy(m, v284, v285, v283)
	goto L90
L89:
	;
	goto L90
L90:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	if v288 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v293 = v288
	v294 = v287 + int32(4)
	goto L94
L92:
	;
	goto L93
L93:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 32, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 3564, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 3564, 4))) = v321 + int32(1)
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 32, 4)))
	v327 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 10112, 8)))
	v329 = v327 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 10112, 8))) = v329
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 48, 4)))
	v332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4544, 8)))
	if base.Ui64(v332) < base.Ui64(v329) {
		goto L99
	} else {
		goto L100
	}
L94:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 876, 4)))
	m.T0[v301].(func(*base.Module, int32))(m, v293)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L10
	} else {
		goto L96
	}
L95:
	;
	goto L93
L96:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	if v304 != 0 {
		v293 = v304
		v294 = v294 + int32(4)
		goto L94
	} else {
		goto L97
	}
L97:
	;
	goto L95
L98:
	;
	if v403 != 0 {
		goto L121
	} else {
		goto L122
	}
L99:
	;
	F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v326)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L10
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 1064, 4)))
	if v336 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	goto L101
L103:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 652, 4)))
	v341 = m.T0[v340].(func(*base.Module, int32, int32, int32) int32)(m, v318, v316, v317)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L10
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 32, 4)))
	v347 = m.G0
	v349 = v347 - int32(16)
	m.G0 = v349
	v352 = F_gettimeofday(m, v349)
	mBase = m.M
	if v352 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	v403 = v341
	goto L98
L107:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 16, 8))) = v364
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 10640, 4)))
	if v371 != 0 {
		goto L113
	} else {
		goto L114
	}
L108:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v364
	m.G0 = v349 + int32(16)
	goto L107
L109:
	;
	v355 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 8)))
	v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 8)))
	v364 = v355 + v356*int64(1000000)
	goto L108
L110:
	;
	goto L111
L111:
	;
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v364 = v361 + int64(1)
	goto L108
L112:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 652, 4)))
	v381 = m.T0[v380].(func(*base.Module, int32, int32, int32) int32)(m, v318, v316, v317)
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L10
	} else {
		goto L116
	}
L113:
	;
	v372 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 8)))
	v373 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 8))) = v372 + (v364 - v373)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 10640, 4))) = int32(0)
	goto L115
L114:
	;
	goto L115
L115:
	;
	goto L112
L116:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 1064, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 32, 4)))
	v387 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 8))) = v387 + int64(1)
	v391 = F_my_timer_microseconds(m)
	mBase = m.M
	v392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 16, 8)))
	v394 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 8, 8))) = v391 - v392 + v394
	F__Z24process_gap_time_trackerP3THDy(m, v385, v391)
	mBase = m.M
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 24, 4)))
	if v398 != 0 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v403 = v381
	goto L98
L118:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v385, v398, v391)
	mBase = m.M
	goto L120
L119:
	;
	goto L120
L120:
	;
	goto L117
L121:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 40, 4)))
	m.T0[v407].(func(*base.Module, int32, int32, int32))(m, v404, v403, int32(0))
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L10
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	if v241 == int32(2) {
		goto L1
	} else {
		goto L125
	}
L124:
	;
	goto L26
L125:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v413 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 352, 4))) = v413
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 404, 4))) = v413
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 644, 4)))
	v419 = m.T0[v418].(func(*base.Module, int32) int32)(m, v412)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L10
	} else {
		goto L126
	}
L126:
	;
	if v419 == int32(0) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v424 = int32(0)
	v426 = F__ZN7handler13ha_index_initEjb(m, v423, v424, v424)
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L10
	} else {
		goto L130
	}
L128:
	;
	v430 = v419
	goto L129
L129:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 40, 4)))
	m.T0[v434].(func(*base.Module, int32, int32, int32))(m, v431, v430, int32(0))
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L10
	} else {
		goto L132
	}
L130:
	;
	if v426 == int32(0) {
		goto L1
	} else {
		goto L131
	}
L131:
	;
	v430 = v426
	goto L129
L132:
	;
	goto L26
L133:
	;
	goto L26
L134:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 10632, 4)))
	if v479 != 0 {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	goto L136
L136:
	;
	F__ZN3THD17send_kill_messageEv(m, v475)
	mBase = m.M
	v492 = m.ExcPending
	if v492 != 0 {
		goto L10
	} else {
		goto L141
	}
L137:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, v475+int32(10624), int32(0))
	mBase = m.M
	v484 = m.ExcPending
	if v484 != 0 {
		goto L10
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v485 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v485 + int64(1)
	return int32(0)
L140:
	;
	goto L139
L141:
	;
	return int32(-2)
}
func F__ZL17fix_slow_log_fileP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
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
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	v4 = m.G0
	v6 = v4 - int32(512)
	m.G0 = v6
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27401332, 0, 1))))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405084, 0, 4)))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v6 + int32(512)
	return v156
L2:
	;
	v22 = int32(27464404)
	v25 = F___pthread_rwlock_trywrlock(m, v22)
	mBase = m.M
	if v25 != int32(10) {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	F__Z21make_default_log_namePPcPKcb(m, int32(27405084), int32(8596499), int32(0))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405084, 0, 4)))
	if v20 != 0 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v156 = int32(1)
	goto L1
L7:
	;
	v92 = F___pthread_mutex_unlock(m, int32(27404240))
	mBase = m.M
	if v9&int32(255) != 0 {
		goto L32
	} else {
		goto L33
	}
L8:
	;
	goto L7
L9:
	;
	v30 = int32(-100)
	goto L10
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 0, 4)))
	if v32 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v45 = F___pthread_rwlock_trywrlock(m, v22)
	mBase = m.M
	if v45 != int32(10) {
		goto L8
	} else {
		goto L18
	}
L12:
	;
	goto L11
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	if v35 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v36 = base.AtomicFence(m)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 0, 4)))
	if v37 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	if v40 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v41 = base.AtomicFence(m)
	v43 = v30 + int32(2)
	if v43 != 0 {
		v30 = v43
		goto L10
	} else {
		goto L17
	}
L17:
	;
	goto L12
L18:
	;
	goto L19
L19:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 0, 4)))
	if v51 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L8
L21:
	;
	v85 = F___pthread_rwlock_trywrlock(m, v22)
	mBase = m.M
	if v85 == int32(10) {
		goto L19
	} else {
		goto L31
	}
L22:
	;
	goto L23
L23:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	v61 = base.AtomicRmwCmpxchg32(m, v22, int32(4), v57, v57+int32(1))
	if v57 != v61 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v64 = v51 | int32(-2147483648)
	v66 = base.AtomicRmwCmpxchg32(m, v22, int32(0), v51, v64)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 8, 4)))
	v68 = F___timedwait(m, v22, v64)
	mBase = m.M
	goto L26
L25:
	;
	goto L24
L26:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	v76 = base.AtomicRmwCmpxchg32(m, v22, int32(4), v72, v72-int32(1))
	if v72 != v76 {
		goto L26
	} else {
		goto L28
	}
L27:
	;
	if v68 == int32(0) {
		goto L21
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	if v68 != int32(27) {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	goto L21
L31:
	;
	goto L20
L32:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405084, 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464448, 0, 4)))
	F__ZN9MYSQL_LOG5closeEj(m, v98+int32(960), int32(0))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L4
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v118 = int32(27464404)
	goto L39
L35:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464448, 0, 4)))
	v110 = F__ZN9MYSQL_LOG13generate_nameEPKcS1_bPc(m, v96, int32(8596499), int32(0), v6)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v114 = F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type(m, v105+int32(960), v110, int32(1), int32(2))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L4
	} else {
		goto L37
	}
L37:
	;
	goto L34
L38:
	;
	v152 = F___pthread_mutex_lock(m, int32(27404240))
	mBase = m.M
	v156 = int32(0)
	goto L1
L39:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 4, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464404, 0, 4)))
	v130 = int32(1)
	v134 = v129 & int32(2147483647)
	if v134 != v130 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v141 != 0 {
		goto L48
	} else {
		goto L49
	}
L41:
	;
	v137 = v129 - v130
	goto L43
L42:
	;
	v137 = int32(0)
	goto L43
L43:
	;
	if v134 != int32(2147483647) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v141 = v137
	goto L46
L45:
	;
	v141 = int32(0)
	goto L46
L46:
	;
	v143 = base.AtomicRmwCmpxchg32(m, v118, int32(0), v129, v141)
	if v143 != v129 {
		goto L39
	} else {
		goto L47
	}
L47:
	;
	goto L40
L48:
	;
	goto L38
L49:
	;
	v145 = int32(0)
	if base.B2i32(v128 == v145)&base.B2i32(v145 <= v129) != 0 {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	F___wasilibc_futex_wake_wasix(m, v118, v134)
	mBase = m.M
	goto L48
}
func F__ZL17fix_type_pointersPPPKcS1_PPjP10st_typelibjPcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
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
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v458 int32
	_ = v458
	var v475 int32
	_ = v475
	v13 = l5 + l6
	if l4 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v475
L2:
	;
	v15 = l1 - int32(4)
	v21 = l3
	v22 = l4
	v23 = l5
	goto L5
L3:
	;
	v458 = l5
	goto L4
L4:
	;
	v475 = base.B2i32(v458 != v13)
	goto L1
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = int32(0)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v32
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v34
	v37 = v22 - int32(1)
	v38 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if l6 != int32(2) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v458 = v426
	goto L4
L7:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = (v433 - v434) >> (uint(int32(2)) % 32)
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v440 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v439 + v440
	v443 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4))) = v443
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v445 + v440
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4))) = v443
	if v37 != 0 {
		v21 = v21 + int32(20)
		v22 = v37
		v23 = v426
		goto L5
	} else {
		goto L102
	}
L8:
	;
	v45 = v23 + int32(1)
	if v38 == int32(0) {
		v426 = v45
		goto L7
	} else {
		goto L12
	}
L9:
	;
	if v38 != int32(-1) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
	if v41 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v426 = v23 + int32(2)
	goto L7
L12:
	;
	if base.Ui32(v13) <= base.Ui32(v45) {
		v426 = v45
		goto L7
	} else {
		goto L13
	}
L13:
	;
	if v37 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v54 = v45
	goto L17
L15:
	;
	goto L16
L16:
	;
	v239 = v45
	goto L59
L17:
	;
	v61 = int32(1)
	v62 = v13 - v54
	v63 = int32(0)
	if v54&int32(3) == v63 {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	if v209 == int32(0) {
		v475 = v61
		goto L1
	} else {
		goto L53
	}
L20:
	;
	v209 = int32(0)
	goto L19
L21:
	;
	v187 = v179
	v188 = v180
	goto L47
L22:
	;
	if v134 == int32(0) {
		goto L20
	} else {
		goto L38
	}
L23:
	;
	v132 = v54
	v133 = v62
	v134 = base.B2i32(v62 != v63)
	goto L22
L24:
	;
	if v62 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	if v74 == v38&int32(255) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v179 = v54
	v180 = v62
	goto L21
L27:
	;
	goto L28
L28:
	;
	v78 = int32(1)
	v79 = v62 - v78
	v80 = int32(0)
	v81 = base.B2i32(v79 != v80)
	v83 = v54 + v78
	if v83&int32(3) == v80 {
		v132 = v83
		v133 = v79
		v134 = v81
		goto L22
	} else {
		goto L29
	}
L29:
	;
	if v79 == int32(0) {
		v132 = v83
		v133 = v79
		v134 = v81
		goto L22
	} else {
		goto L30
	}
L30:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	if v90 == v38&int32(255) {
		v179 = v83
		v180 = v79
		goto L21
	} else {
		goto L31
	}
L31:
	;
	v94 = int32(2)
	v95 = v62 - v94
	v96 = int32(0)
	v97 = base.B2i32(v95 != v96)
	v99 = v54 + v94
	if v99&int32(3) == v96 {
		v132 = v99
		v133 = v95
		v134 = v97
		goto L22
	} else {
		goto L32
	}
L32:
	;
	if v95 == int32(0) {
		v132 = v99
		v133 = v95
		v134 = v97
		goto L22
	} else {
		goto L33
	}
L33:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	if v106 == v38&int32(255) {
		v179 = v99
		v180 = v95
		goto L21
	} else {
		goto L34
	}
L34:
	;
	v110 = int32(3)
	v111 = v62 - v110
	v112 = int32(0)
	v113 = base.B2i32(v111 != v112)
	v115 = v54 + v110
	if v115&v110 == v112 {
		v132 = v115
		v133 = v111
		v134 = v113
		goto L22
	} else {
		goto L35
	}
L35:
	;
	if v111 == int32(0) {
		v132 = v115
		v133 = v111
		v134 = v113
		goto L22
	} else {
		goto L36
	}
L36:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	if v122 == v38&int32(255) {
		v179 = v115
		v180 = v111
		goto L21
	} else {
		goto L37
	}
L37:
	;
	v126 = int32(4)
	v129 = v62 - v126
	v132 = v54 + v126
	v133 = v129
	v134 = base.B2i32(v129 != int32(0))
	goto L22
L38:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	if v137 == v38&int32(255) {
		v171 = v132
		v172 = v133
		goto L39
	} else {
		goto L40
	}
L39:
	;
	if v172 == int32(0) {
		goto L20
	} else {
		goto L46
	}
L40:
	;
	if base.Ui32(v133) < base.Ui32(int32(4)) {
		v171 = v132
		v172 = v133
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v150 = v132
	v151 = v133
	goto L42
L42:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v155 = v154 ^ v38&int32(255)*int32(16843009)
	v158 = int32(-2139062144)
	if (int32(16843008)-v155|v155)&v158 != v158 {
		v179 = v150
		v180 = v151
		goto L21
	} else {
		goto L44
	}
L43:
	;
	v171 = v163
	v172 = v165
	goto L39
L44:
	;
	v162 = int32(4)
	v163 = v150 + v162
	v165 = v151 - v162
	if base.Ui32(int32(3)) < base.Ui32(v165) {
		v150 = v163
		v151 = v165
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v179 = v171
	v180 = v172
	goto L21
L47:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	if v38&int32(255) == v190 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L20
L49:
	;
	v209 = v187
	goto L19
L50:
	;
	goto L51
L51:
	;
	v192 = int32(1)
	v195 = v188 - v192
	if v195 != 0 {
		v187 = v187 + v192
		v188 = v195
		goto L47
	} else {
		goto L52
	}
L52:
	;
	goto L48
L53:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(v15) <= base.Ui32(v212) {
		v475 = v61
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v214 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v212 + v214
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4))) = v54
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v218 + v214
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = v209 - v54
	v224 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))) = uint8(v224)
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 1, 1))))
	if v226 == v224 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v426 = v209 + int32(2)
	goto L7
L56:
	;
	goto L57
L57:
	;
	v232 = v209 + int32(1)
	if base.Ui32(v232) < base.Ui32(v13) {
		v54 = v232
		goto L17
	} else {
		goto L58
	}
L58:
	;
	v426 = v232
	goto L7
L59:
	;
	v246 = int32(1)
	v247 = v13 - v239
	v248 = int32(0)
	if v239&int32(3) == v248 {
		goto L65
	} else {
		goto L66
	}
L60:
	;
	v426 = v419
	goto L7
L61:
	;
	if v394 == int32(0) {
		v475 = v246
		goto L1
	} else {
		goto L95
	}
L62:
	;
	v394 = int32(0)
	goto L61
L63:
	;
	v372 = v364
	v373 = v365
	goto L89
L64:
	;
	if v319 == int32(0) {
		goto L62
	} else {
		goto L80
	}
L65:
	;
	v317 = v239
	v318 = v247
	v319 = base.B2i32(v247 != v248)
	goto L64
L66:
	;
	if v247 == int32(0) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))))
	if v259 == v38&int32(255) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v364 = v239
	v365 = v247
	goto L63
L69:
	;
	goto L70
L70:
	;
	v263 = int32(1)
	v264 = v247 - v263
	v265 = int32(0)
	v266 = base.B2i32(v264 != v265)
	v268 = v239 + v263
	if v268&int32(3) == v265 {
		v317 = v268
		v318 = v264
		v319 = v266
		goto L64
	} else {
		goto L71
	}
L71:
	;
	if v264 == int32(0) {
		v317 = v268
		v318 = v264
		v319 = v266
		goto L64
	} else {
		goto L72
	}
L72:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
	if v275 == v38&int32(255) {
		v364 = v268
		v365 = v264
		goto L63
	} else {
		goto L73
	}
L73:
	;
	v279 = int32(2)
	v280 = v247 - v279
	v281 = int32(0)
	v282 = base.B2i32(v280 != v281)
	v284 = v239 + v279
	if v284&int32(3) == v281 {
		v317 = v284
		v318 = v280
		v319 = v282
		goto L64
	} else {
		goto L74
	}
L74:
	;
	if v280 == int32(0) {
		v317 = v284
		v318 = v280
		v319 = v282
		goto L64
	} else {
		goto L75
	}
L75:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	if v291 == v38&int32(255) {
		v364 = v284
		v365 = v280
		goto L63
	} else {
		goto L76
	}
L76:
	;
	v295 = int32(3)
	v296 = v247 - v295
	v297 = int32(0)
	v298 = base.B2i32(v296 != v297)
	v300 = v239 + v295
	if v300&v295 == v297 {
		v317 = v300
		v318 = v296
		v319 = v298
		goto L64
	} else {
		goto L77
	}
L77:
	;
	if v296 == int32(0) {
		v317 = v300
		v318 = v296
		v319 = v298
		goto L64
	} else {
		goto L78
	}
L78:
	;
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	if v307 == v38&int32(255) {
		v364 = v300
		v365 = v296
		goto L63
	} else {
		goto L79
	}
L79:
	;
	v311 = int32(4)
	v314 = v247 - v311
	v317 = v239 + v311
	v318 = v314
	v319 = base.B2i32(v314 != int32(0))
	goto L64
L80:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 1))))
	if v322 == v38&int32(255) {
		v356 = v317
		v357 = v318
		goto L81
	} else {
		goto L82
	}
L81:
	;
	if v357 == int32(0) {
		goto L62
	} else {
		goto L88
	}
L82:
	;
	if base.Ui32(v318) < base.Ui32(int32(4)) {
		v356 = v317
		v357 = v318
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v335 = v317
	v336 = v318
	goto L84
L84:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v340 = v339 ^ v38&int32(255)*int32(16843009)
	v343 = int32(-2139062144)
	if (int32(16843008)-v340|v340)&v343 != v343 {
		v364 = v335
		v365 = v336
		goto L63
	} else {
		goto L86
	}
L85:
	;
	v356 = v348
	v357 = v350
	goto L81
L86:
	;
	v347 = int32(4)
	v348 = v335 + v347
	v350 = v336 - v347
	if base.Ui32(int32(3)) < base.Ui32(v350) {
		v335 = v348
		v336 = v350
		goto L84
	} else {
		goto L87
	}
L87:
	;
	goto L85
L88:
	;
	v364 = v356
	v365 = v357
	goto L63
L89:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
	if v38&int32(255) == v375 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L62
L91:
	;
	v394 = v372
	goto L61
L92:
	;
	goto L93
L93:
	;
	v377 = int32(1)
	v380 = v373 - v377
	if v380 != 0 {
		v372 = v372 + v377
		v373 = v380
		goto L89
	} else {
		goto L94
	}
L94:
	;
	goto L90
L95:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(v15) <= base.Ui32(v397) {
		v475 = v246
		goto L1
	} else {
		goto L96
	}
L96:
	;
	v399 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v397 + v399
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4))) = v239
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v403 + v399
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4))) = v394 - v239
	v409 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))) = uint8(v409)
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 1, 1))))
	if v411 == v409 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v415 = v394 + int32(2)
	if base.Ui32(v13) <= base.Ui32(v415) {
		v426 = v415
		goto L7
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v419 = v394 + int32(1)
	if base.Ui32(v419) < base.Ui32(v13) {
		v239 = v419
		goto L59
	} else {
		goto L101
	}
L100:
	;
	goto L99
L101:
	;
	goto L60
L102:
	;
	goto L6
}
func F__ZL17innobase_rollbackP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int64
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	if l1 == int32(0) {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
		v14 = base.B2i32(v9&int32(24) == int32(0))
	} else {
		v14 = int32(1)
	}
	v15 = F__ZL16check_trx_existsP3THD(m, l0)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1600, 8))) = int64(0)
		v21 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1560, 4))) = v21
		v25 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(112), 4)))))
		switch v25 {
		case 0:
			v33 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1594, 1))) = uint8(v33)
			if v14 == v33 {
				v115 = v21
				return v115
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1456, 8))) = int64(0)
				v39 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1435, 1))) = uint8(v39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1433, 2))) = uint16(v39)
				return v39
			}
		case 1:
			if v14 == int32(0) {
				v45 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1594, 1))) = uint8(v45)
				return v45
			} else {
				v28 = int32(0)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(112), 4))), uint32(v28))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1594, 1))) = uint8(v28)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1456, 8))) = int64(0)
				v39 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1435, 1))) = uint8(v39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1433, 2))) = uint16(v39)
				return v39
			}
		default:
			F__Z25lock_unlock_table_autoincP5trx_t(m, v15)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				if v14 != 0 {
					v51 = F__Z22trx_rollback_for_mysqlP5trx_t(m, v15)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1456, 8))) = int64(0)
						v55 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1435, 1))) = uint8(v55)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1433, 2))) = uint16(v55)
						v110 = v51
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1464, 4)))
						v113 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v110, int32(0), v112)
						mBase = m.M
						v114 = m.ExcPending
						if v114 != 0 {
							return int32(0)
						} else {
							v115 = v113
							return v115
						}
					}
				} else {
					if v25 != int32(2) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8771571), int32(8706011), int32(4694))
						mBase = m.M
						v125 = m.ExcPending
						if v125 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v63 = F__ZN5trx_t8rollbackEPKy(m, v15, v15+int32(1520))
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1512, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1520, 8))) = v65
							v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1432, 1))))
							v68 = int32(96)
							if v67&v68 == v68 {
								v110 = v63
							} else {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1752, 4)))
								v74 = v15 + int32(1756)
								if v72 == v74 {
									v110 = v63
								} else {
									v76 = v72
									for {
										v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 24, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 24, 8))) = v81 & int64(9223372036854775807)
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
										if v85 != 0 {
											v88 = v85
											for {
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
												if v91 != 0 {
													v88 = v91
													continue
												} else {
													break
												}
												break
											}
											v100 = v88
										} else {
											v92 = v76
											for {
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
												if v92 != v98 {
													v92 = v97
													continue
												} else {
													break
												}
												break
											}
											v100 = v97
										}
										if v100 != v74 {
											v76 = v100
											continue
										} else {
											break
										}
										break
									}
									v110 = v63
								}
							}
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1464, 4)))
							v113 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v110, int32(0), v112)
							mBase = m.M
							v114 = m.ExcPending
							if v114 != 0 {
								return int32(0)
							} else {
								v115 = v113
								return v115
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL17mysql_sys_var_intP3THDi(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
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
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	if l0 == int32(0) {
		v44 = int32(27400684)
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
		return v45 + l1
	} else {
		v8 = l0 + int32(1804)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1804, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1808, 4)))
			if base.Ui32(l1) <= base.Ui32(v10) {
				v44 = v8
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
				return v45 + l1
			} else {
				v12 = int32(27404784)
				v13 = F___pthread_mutex_lock(m, v12)
				mBase = m.M
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v14 + int32(1)
				v18 = F___pthread_mutex_unlock(m, v12)
				mBase = m.M
				F__Z30sync_dynamic_session_variablesP3THDb(m, l0, int32(1))
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					v24 = int32(27404784)
					v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
					if v26 != 0 {
						v27 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v27)
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
						if v29 != 0 {
							v41 = F_pthread_cond_signal(m, int32(27404808))
							mBase = m.M
						} else {
						}
					} else {
						v30 = F___pthread_mutex_lock(m, v24)
						mBase = m.M
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
						v33 = v31 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v33
						if v33 != 0 {
						} else {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
							if v35 == int32(0) {
							} else {
								v41 = F_pthread_cond_signal(m, int32(27404808))
								mBase = m.M
							}
						}
					}
					v43 = F___pthread_mutex_unlock(m, v24)
					mBase = m.M
					v44 = v8
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
					return v45 + l1
				}
			}
		} else {
			v12 = int32(27404784)
			v13 = F___pthread_mutex_lock(m, v12)
			mBase = m.M
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v14 + int32(1)
			v18 = F___pthread_mutex_unlock(m, v12)
			mBase = m.M
			F__Z30sync_dynamic_session_variablesP3THDb(m, l0, int32(1))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v24 = int32(27404784)
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))))
				if v26 != 0 {
					v27 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 80, 1))) = uint8(v27)
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
					if v29 != 0 {
						v41 = F_pthread_cond_signal(m, int32(27404808))
						mBase = m.M
					} else {
					}
				} else {
					v30 = F___pthread_mutex_lock(m, v24)
					mBase = m.M
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4)))
					v33 = v31 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 72, 4))) = v33
					if v33 != 0 {
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27404784, 76, 4)))
						if v35 == int32(0) {
						} else {
							v41 = F_pthread_cond_signal(m, int32(27404808))
							mBase = m.M
						}
					}
				}
				v43 = F___pthread_mutex_unlock(m, v24)
				mBase = m.M
				v44 = v8
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
				return v45 + l1
			}
		}
	}
}
func F__ZL17plugin_end_backupP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 300, 4)))
	if v7 != 0 {
		m.T0[v7].(func(*base.Module))(m)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		return int32(0)
	}
}

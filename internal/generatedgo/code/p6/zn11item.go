package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Item_string17make_odbc_literalEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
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
	var v56 int32
	_ = v56
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v4&int32(-224) != 0 {
		v56 = l0
		return v56
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		if base.Ui32(int32(119)) < base.Ui32(v7) {
			v56 = l0
			return v56
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			switch v10 - int32(1) {
			case 0:
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
				if v17 == int32(116) {
					v20 = int32(18769980)
				} else {
					v20 = int32(0)
				}
				if v17 == int32(100) {
					v23 = int32(18769992)
				} else {
					v23 = v20
				}
				v35 = v23
			case 1:
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
				if v25 != int32(116) {
					v35 = int32(0)
				} else {
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))))
					if v29 == int32(115) {
						v35 = int32(18770004)
					} else {
						v35 = int32(0)
					}
				}
			default:
				v35 = int32(0)
			}
			if v35 == int32(0) {
				v56 = l0
				return v56
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 148, 4)))
				v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, l0, int32(0))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 524, 4)))
					v51 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, l1, v45, v46, v47, int32(0))
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						if v51 != 0 {
							v56 = v51
						} else {
							v56 = l0
						}
						return v56
					}
				}
			}
		}
	}
}
func F__ZN11Item_string22safe_charset_converterEP3THDPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = int64(0)
	v13 = F__ZN4Item23const_charset_converterEP3THDPK15charset_info_stbRK17Lex_ident_routine(m, l0, l1, l2, v7+int32(8))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return v13
	}
}
func F__ZN11Item_string26make_string_literal_concatEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v10 = F__ZN6String6appendEPKcm(m, l0+int32(28), v8, v9)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32, int32, int32) int32)(m, v14, v15, v15+v16)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v20 * v23
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, l0, l1, v26, v27, v28)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v31&int32(-224) == int32(0) {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2500, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v39 = F_my_string_repertoire(m, v36, v37, v38)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v39 | v41
						return l0
					}
				} else {
					return l0
				}
			}
		}
	}
}
func F__ZN11Item_string7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	return l0 + int32(28)
}
func F__ZN11Item_sum_sp10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v26 int32
	_ = v26
	var v30 int64
	_ = v30
	var v36 int64
	_ = v36
	var v38 int64
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int64
	_ = v53
	var v58 int64
	_ = v58
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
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
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v261 int32
	_ = v261
	var v270 int32
	_ = v270
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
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
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v457 int32
	_ = v457
	v13 = m.G0
	v15 = v13 - int32(544)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2320, 4)))
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 + int32(544)
	return v457
L2:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 3112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v84
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 3112, 4))) = l0
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2320, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 608, 4)))
	v91 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))) = uint8(v91)
	v93 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v93
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))) = uint8(v90)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v93
	v99 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 142, 2))) = uint16(v99)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = l0 + int32(148)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = int32(18586424)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v93)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v110 != 0 {
		goto L17
	} else {
		goto L18
	}
L3:
	;
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 656, 8)))
	if v19 == int64(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 444, 4)))
	F_my_message(m, int32(1111), v77, int32(0))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L15
	} else {
		goto L16
	}
L6:
	;
	v26 = v18
	v30 = int64(0)
	goto L9
L7:
	;
	v49 = v17
	v53 = v19
	goto L8
L8:
	;
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4064, 8)))
	if v58&v53 != int64(0) {
		goto L2
	} else {
		goto L14
	}
L9:
	;
	v36 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 608, 4))))
	v38 = int64(1)<<(uint(v36)%64) | v30
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 656, 8))) = v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 4)))
	if v40 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v49 = v45
	v53 = v38
	goto L8
L11:
	;
	goto L10
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4)))
	if v43 != 0 {
		v26 = v43
		v30 = v38
		goto L9
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	goto L5
L15:
	;
	return int32(0)
L16:
	;
	v457 = int32(1)
	goto L1
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = int32(16782440)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v294 == int32(5) {
		v319 = v93
		goto L59
	} else {
		goto L60
	}
L18:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v114 = F__ZNK10Sp_handler15sp_find_routineEP3THDPK23Database_qualified_nameb(m, int32(18561408), l1, v112, int32(1))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v114
	if v114 != 0 {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 540, 4))) = v117
	v119 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v119)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = int32(16437196)
	v124 = v117 + int32(8)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	if v125 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v144 = m.G0
	v146 = v144 - int32(32)
	m.G0 = v146
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	if v148 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L22:
	;
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 8)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(46)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v125
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 8))) = base.I64_rotl(v126, int64(32))
	v136 = v15 + int32(28)
	v139 = F_my_snprintf(m, v136, int32(512), int32(8505069), v15)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L15
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v142 = v141
	goto L21
L25:
	;
	v142 = v136
	goto L21
L26:
	;
	m.G0 = v146 + int32(32)
	v281 = int32(1)
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v282 == int32(0) {
		v457 = v281
		goto L1
	} else {
		goto L57
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = int32(8752381)
	F_my_error(m, int32(1305), int32(0), v146)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L15
	} else {
		goto L56
	}
L28:
	;
	v151 = int32(0)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	if base.Ui32(v157-int32(30)) < base.Ui32(int32(-29)) {
		v250 = v151
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v261 == int32(0) {
		goto L27
	} else {
		goto L54
	}
L30:
	;
	v261 = v250
	goto L29
L31:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157<<(uint(int32(2))%32)+int32(16786748))), 0, 4)))
	v169 = v167 & int32(255)
	if v169 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v208 = v201 >> (uint(int32(16)) % 32)
	if v208 == int32(696) {
		v250 = v151
		goto L30
	} else {
		goto L41
	}
L33:
	;
	v200 = v162
	v201 = v167
	goto L32
L34:
	;
	goto L35
L35:
	;
	v172 = v162
	v173 = v167
	v174 = v169
	goto L36
L36:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16803136, 1))))
	if base.Ui32(v180) < base.Ui32(v174) {
		v250 = v151
		goto L30
	} else {
		goto L38
	}
L37:
	;
	v200 = v188
	v201 = v197
	goto L32
L38:
	;
	if base.Ui32(int32(base.Ui32(v173)>>(uint(int32(8))%32))&int32(255)) < base.Ui32(v180) {
		v250 = v151
		goto L30
	} else {
		goto L39
	}
L39:
	;
	v188 = v172 + int32(1)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(base.Ui32(v173)>>(uint(int32(16))%32))-v174+v180)<<(uint(int32(2))%32)+int32(16786752))), 0, 4)))
	v199 = v197 & int32(255)
	if v199 != 0 {
		v172 = v188
		v173 = v197
		v174 = v199
		goto L36
	} else {
		goto L40
	}
L40:
	;
	goto L37
L41:
	;
	v211 = v200 - v162
	v212 = v157 - v211
	if v212 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v250 = int32(1)
	goto L30
L43:
	;
	goto L44
L44:
	;
	v218 = v208 << (uint(int32(4)) % 32)
	if v208 < int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v224 = int32(18585520) - v218
	goto L47
L46:
	;
	v224 = v218 + int32(18574400)
	goto L47
L47:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	v227 = v200
	v228 = v225 + v211
	v229 = v212
	goto L48
L48:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))))
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 16803136, 1))))
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 16803136, 1))))
	if v235 == v237 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v261 = int32(0)
	goto L29
L50:
	;
	v239 = int32(1)
	v245 = v229 - v239
	if v245 != 0 {
		v227 = v227 + v239
		v228 = v228 + v239
		v229 = v245
		goto L48
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	goto L49
L53:
	;
	v250 = v239
	goto L30
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 16, 4))) = v142
	F_my_error(m, int32(1630), int32(0), v146+int32(16))
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L15
	} else {
		goto L55
	}
L55:
	;
	goto L26
L56:
	;
	goto L26
L57:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 28, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 24, 4)))
	m.T0[v286].(func(*base.Module, int32, int32))(m, l1, v285)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L15
	} else {
		goto L58
	}
L58:
	;
	v457 = v281
	goto L1
L59:
	;
	v321 = int32(1)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v330 = F__ZN7Item_sp17init_result_fieldEP3THDjjPbP25st_mysql_const_lex_string(m, l0+int32(172), l1, v323&v321, l0+int32(74), l0+int32(52))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L15
	} else {
		goto L64
	}
L60:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 12, 4)))
	if v298 == int32(3) {
		v319 = v93
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 8, 4)))
	if v301 == v302 {
		v319 = v93
		goto L59
	} else {
		goto L62
	}
L62:
	;
	v305 = v15 + int32(24)
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 8, 4))) = v306
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 4, 4))) = v308
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 12, 4))) = v310
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v312
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v314
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v316
	goto L63
L63:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v319 = v318
	goto L59
L64:
	;
	if v319 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v333 = v15 + int32(24)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 8, 4))) = v334
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 4, 4))) = v336
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 12, 4))) = v338
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v340
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v342
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v344
	goto L68
L66:
	;
	goto L67
L67:
	;
	if v330 != 0 {
		v457 = v321
		goto L1
	} else {
		goto L69
	}
L68:
	;
	goto L67
L69:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v346 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v416 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v416)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
	v423 = v412 & int32(65535)
	if base.Ui32(int32(31)) <= base.Ui32(v423) {
		goto L86
	} else {
		goto L87
	}
L71:
	;
	v349 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
	v412 = v349
	goto L70
L72:
	;
	goto L73
L73:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v356 = int32(0)
	v357 = v350
	v363 = int32(0)
	goto L74
L74:
	;
	v364 = v356 + v357
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 68, 1))))
	if v366&int32(4) != 0 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v412 = v391
	goto L70
L76:
	;
	v376 = int32(1)
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 696, 4)))
	v380 = m.T0[v379].(func(*base.Module, int32, int32) int32)(m, v365, v376)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L15
	} else {
		goto L80
	}
L77:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 44, 4)))
	v371 = m.T0[v370].(func(*base.Module, int32, int32, int32) int32)(m, v365, l1, v364)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L15
	} else {
		goto L78
	}
L78:
	;
	if v371 == int32(0) {
		goto L76
	} else {
		goto L79
	}
L79:
	;
	v457 = int32(1)
	goto L1
L80:
	;
	if v380 != 0 {
		v457 = v376
		goto L1
	} else {
		goto L81
	}
L81:
	;
	v382 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v384 = v383 + v356
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v386 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 8, 2))))
	if base.Ui32(v382) < base.Ui32(v386) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v386)
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v390 = v389
	v391 = v386
	goto L84
L83:
	;
	v390 = v385
	v391 = v382
	goto L84
L84:
	;
	v392 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
	v393 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 70, 2))))
	v396 = v392 | v393&int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v396)
	v401 = v363 + int32(1)
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v401) < base.Ui32(v402) {
		v356 = v356 + int32(4)
		v357 = v383
		v363 = v401
		goto L74
	} else {
		goto L85
	}
L85:
	;
	goto L75
L86:
	;
	v428 = int32(23)
	goto L88
L87:
	;
	v428 = v423 + int32(17)
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v428
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 864, 4)))
	v432 = m.T0[v431].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L15
	} else {
		goto L89
	}
L89:
	;
	if v432 != 0 {
		v457 = v416
		goto L1
	} else {
		goto L90
	}
L90:
	;
	v434 = F__ZN8Item_sum14check_sum_funcEP3THDPP4Item(m, l0, l1, l2)
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L15
	} else {
		goto L91
	}
L91:
	;
	if v434 != 0 {
		v457 = v416
		goto L1
	} else {
		goto L92
	}
L92:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v436 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v447 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v449 = v447 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v449)
	v457 = int32(0)
	goto L1
L94:
	;
	v440 = v436 << (uint(int32(2)) % 32)
	if v440 == int32(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	base.MemoryCopy(m, v443, v444, v440)
	goto L93
}
func F__ZN11Item_sum_sp12copy_or_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(320))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			v21 = F__ZN8Item_sumC2EP3THDPS_(m, v11, l1, l0)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				v71 = int32(0)
				v72 = int32(m.ExcTag)
				v73 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v76 = F__ZN16Item_basic_valueD2Ev(m, v71)
				mBase = m.M
				v77 = m.ExcPending
				if v77 != 0 {
				} else {
					{
						m.ExcTag = uint32(v72)
						m.ExcVals[0] = uint64(v73)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v23 = int32(172)
				v24 = v21 + v23
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16265748)
				v28 = l0 + v23
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v29
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v31
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
				v34 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 144, 4))) = v34
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 128, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v33
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v43 = F_alloc_root(m, v41, int32(1580))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					v71 = v21
					v72 = int32(m.ExcTag)
					v73 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v76 = F__ZN16Item_basic_valueD2Ev(m, v71)
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
					} else {
						{
							m.ExcTag = uint32(v72)
							m.ExcVals[0] = uint64(v73)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v43 != 0 {
						base.MemoryFill(m, v43+int32(4), int32(0), int32(1576))
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v43
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v43 + int32(712)
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 848, 4))) = int32(16782440)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 124, 4))) = v55 + int32(848)
					v61, v61__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v24, int32(88), v61, v61__h)
					base.Simd_p_v128_store(m, v24, int32(104), v61, v61__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 120, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16614948)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16614008)
					v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
					v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
					v87 = v83 | v84&int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v87)
					v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 1))) = uint8(v89)
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
					v105 = F__ZN7Item_sp17init_result_fieldEP3THDjjPbP25st_mysql_const_lex_string(m, v11+int32(172), l1, v98&int32(1), v11+int32(74), v11+int32(52))
					mBase = m.M
					v106 = m.ExcPending
					if v106 != 0 {
						return int32(0)
					} else {
						return v11
					}
				}
			}
		} else {
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v105 = F__ZN7Item_sp17init_result_fieldEP3THDjjPbP25st_mysql_const_lex_string(m, v11+int32(172), l1, v98&int32(1), v11+int32(74), v11+int32(52))
			mBase = m.M
			v106 = m.ExcPending
			if v106 != 0 {
				return int32(0)
			} else {
				return v11
			}
		}
	}
}
func F__ZN11Item_sum_sp7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8))) = int64(85899345920)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v9
	v20 = m.G1
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10340, 4))) = v24 | int32(128)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v34 = F__ZN7Item_sp7executeEP3THDPbPP4Itemj(m, l0+int32(172), v23, l0+int32(74), v32, v33)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		v57 = int32(m.ExcTag)
		v58 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
		if v61 == int32(1) {
			v64 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v64)
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
			F_my_free(m, v66)
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v57)
					m.ExcVals[0] = uint64(v58)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v57)
				m.ExcVals[0] = uint64(v58)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10340, 4))) = v24
		if v34 != 0 {
			v93 = int32(0)
			m.G0 = v9 + int32(48)
			return v93
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
			v40 = v9 + int32(24)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 132, 4)))
			v45 = m.T0[v44].(func(*base.Module, int32, int32, int32) int32)(m, v38, v40, v40)
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
				if v61 == int32(1) {
					v64 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v64)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
					F_my_free(m, v66)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v57)
						m.ExcVals[0] = uint64(v58)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v47
				v53 = F__ZN13Binary_string4copyERKS_(m, l1+int32(4), v9+int32(28))
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
					if v61 == int32(1) {
						v64 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v64)
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
						F_my_free(m, v66)
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v57)
								m.ExcVals[0] = uint64(v58)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v57)
							m.ExcVals[0] = uint64(v58)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))))
					if v78 != int32(1) {
						v93 = l1
						m.G0 = v9 + int32(48)
						return v93
					} else {
						v81 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 1))) = uint8(v81)
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
						F_my_free(m, v83)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v93 = l1
							m.G0 = v9 + int32(48)
							return v93
						}
					}
				}
			}
		}
	}
}

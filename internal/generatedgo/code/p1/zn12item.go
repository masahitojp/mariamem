package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12Item_decimal8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 float64
	_ = v16
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v12 = F_decimal2double(m, l0+int32(84), v6+int32(8))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return float64(0)
	} else {
		v16 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
		m.G0 = v6 + int32(16)
		return v16
	}
}
func F__ZN12Item_func_eq14check_equalityEP3THDP10COND_EQUALP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 != int32(17) {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 892, 4)))
			v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 888, 4)))
				v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v47
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v43
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(0)
					v55 = F__Z21check_simple_equalityP3THDRKN12Value_source7ContextEP4ItemS6_P10COND_EQUAL(m, l1, v11+int32(4), v15, v14, l2)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						return int32(0)
					} else {
						v57 = v55
						m.G0 = v11 + int32(16)
						return v57
					}
				}
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 4)))
			v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v14)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v26 != int32(17) {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 892, 4)))
					v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 888, 4)))
						v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, l0)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v47
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v43
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(0)
							v55 = F__Z21check_simple_equalityP3THDRKN12Value_source7ContextEP4ItemS6_P10COND_EQUAL(m, l1, v11+int32(4), v15, v14, l2)
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								return int32(0)
							} else {
								v57 = v55
								m.G0 = v11 + int32(16)
								return v57
							}
						}
					}
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 784, 4)))
					v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, v15)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						if v32 != 0 {
							v57 = v5
							m.G0 = v11 + int32(16)
							return v57
						} else {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 784, 4)))
							v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v14)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								if v36 != 0 {
									v57 = v5
									m.G0 = v11 + int32(16)
									return v57
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
									v39 = F__ZL18check_row_equalityP3THDPK14Arg_comparatorP4ItemP8Item_rowP10COND_EQUALP4ListIS4_E(m, l1, v38, v15, v14, l2, l3)
									mBase = m.M
									v40 = m.ExcPending
									if v40 != 0 {
										return int32(0)
									} else {
										v57 = v39
										m.G0 = v11 + int32(16)
										return v57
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
func F__ZN12Item_func_in11get_mm_treeEP15RANGE_OPT_PARAMPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v18 int32
	_ = v18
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
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	var v71 int64
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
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
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int64
	_ = v99
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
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
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v139 int64
	_ = v139
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int64
	_ = v178
	var v179 int64
	_ = v179
	var v184 int32
	_ = v184
	var v201 int32
	_ = v201
	var v202 int64
	_ = v202
	var v203 int32
	_ = v203
	var v204 int64
	_ = v204
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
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
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v247 int32
	_ = v247
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int64
	_ = v327
	var v328 int32
	_ = v328
	var v329 int64
	_ = v329
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int64
	_ = v402
	var v403 int32
	_ = v403
	var v404 int64
	_ = v404
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v452 int32
	_ = v452
	var v459 int32
	_ = v459
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v606 int32
	_ = v606
	var v618 int32
	_ = v618
	var v637 int32
	_ = v637
	var v643 int32
	_ = v643
	var v661 int32
	_ = v661
	var v662 int64
	_ = v662
	var v668 int32
	_ = v668
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v698 int32
	_ = v698
	v4 = int32(0)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 284, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v24 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 876, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L10
	}
L6:
	;
	return v24
L7:
	;
	return v698
L8:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 876, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L1
	} else {
		goto L16
	}
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 876, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L1
	} else {
		goto L13
	}
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 396, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v30)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 112, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, v34)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	switch v38 {
	case 0:
		goto L9
	default:
		v698 = int32(0)
		goto L7
	case 17:
		goto L8
	}
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 396, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v42)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v49 = F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m, l0, l1, v46, int32(0))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	return v49
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 396, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32) int32)(m, v54)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v60 = int32(0)
	v62 = m.G0
	v64 = v62 - int32(48)
	m.G0 = v64
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v66 == v60 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v72 = int32(0)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 684, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32) int32)(m, v58)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	v677 = v60
	goto L20
L20:
	;
	m.G0 = v64 + int32(48)
	v698 = v677
	goto L7
L21:
	;
	v83 = F_init_dynamic_array2(m, v72, v64+int32(20), int32(8), v72, v79, int32(16), int32(0))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v85 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L27
L24:
	;
	v90 = v85 + int32(28)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	v90 = v89
	goto L23
L27:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 692, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32, int32) int32)(m, v58, int32(0))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v677 = v618
	goto L20
L29:
	;
	v661 = int32(m.ExcTag)
	v662 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v64
	goto L139
L30:
	;
	v99 = v70 | v71 | v69 ^ int64(-1)
	v102 = v60
	v106 = v4
	v108 = v94
	v112 = v4
	goto L32
L31:
	;
	goto L134
L32:
	;
	if base.Ui32(v79) <= base.Ui32(v106) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v263 = int32(4)
	v264 = v262 + v263
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v273 = int32(0)
	v281 = v264
	v285 = v4
	goto L65
L34:
	;
	goto L33
L35:
	;
	if v102 != 0 {
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 8))) = int64(0)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 396, 4)))
	v124 = m.T0[v123].(func(*base.Module, int32) int32)(m, v121)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L29
	} else {
		goto L39
	}
L38:
	;
	v618 = int32(0)
	goto L31
L39:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 112, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32) int32)(m, v124)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L29
	} else {
		goto L40
	}
L40:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	if v128 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v256 = F_insert_dynamic(m, v64+int32(20), v64+int32(8))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L29
	} else {
		goto L64
	}
L42:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 396, 4)))
	v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, v121)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L29
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 236, 4)))
	v202 = m.T0[v201].(func(*base.Module, int32) int64)(m, v121)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L29
	} else {
		goto L58
	}
L45:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 152, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 12, 4)))
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 440, 8)))
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	if v138 != v139 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 156, 4)))
	if v141 == int32(0) {
		v237 = v102
		v247 = v112
		goto L41
	} else {
		goto L49
	}
L47:
	;
	v184 = v136
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v184
	v237 = v102 + int32(1)
	v247 = v112
	goto L41
L49:
	;
	v145 = v141 + int32(132)
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 144, 1))))
	if v146 == int32(1) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v150 = v149
	goto L52
L51:
	;
	v150 = v145
	goto L52
L52:
	;
	v156 = v150
	goto L53
L53:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4)))
	if v169 == int32(0) {
		v237 = v102
		v247 = v112
		goto L41
	} else {
		goto L55
	}
L54:
	;
	v184 = v176
	goto L48
L55:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 396, 4)))
	v174 = m.T0[v173].(func(*base.Module, int32) int32)(m, v169)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L29
	} else {
		goto L56
	}
L56:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 152, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 12, 4)))
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 440, 8)))
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	if v178 != v179 {
		v156 = v168
		goto L53
	} else {
		goto L57
	}
L57:
	;
	goto L54
L58:
	;
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	if v202&(v204|v99) != int64(0) {
		v237 = v102
		v247 = v112
		goto L41
	} else {
		goto L59
	}
L59:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 800, 4)))
	v211 = m.T0[v210].(func(*base.Module, int32) int32)(m, v121)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L29
	} else {
		goto L60
	}
L60:
	;
	if v211 != 0 {
		v237 = v102
		v247 = v112
		goto L41
	} else {
		goto L61
	}
L61:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 20, 4))) = v215
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 704, 4)))
	m.T0[v218].(func(*base.Module, int32))(m, v121)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L29
	} else {
		goto L62
	}
L62:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+v106<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = v225
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 8, 4)))
	m.T0[v228].(func(*base.Module, int32, int32))(m, v225, v121)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L29
	} else {
		goto L63
	}
L63:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 20, 4))) = v213
	v237 = v102
	v247 = v112 + int32(1)
	goto L41
L64:
	;
	v102 = v237
	v106 = v106 + int32(1)
	v108 = v108 + int32(4)
	v112 = v247
	goto L32
L65:
	;
	if base.Ui32(v264+v265<<(uint(int32(2))%32)-v263) <= base.Ui32(v281) {
		v459 = v273
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v285 != v475-int32(1) {
		v618 = v459
		goto L31
	} else {
		goto L109
	}
L67:
	;
	goto L66
L68:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
	if v112 != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	v273 = v440
	v281 = v281 + int32(4)
	v285 = v452
	goto L65
L70:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 20, 4))) = v291
	v440 = v273
	v452 = v285 + int32(1)
	goto L69
L71:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 20, 4))) = v293
	v299 = int32(0)
	goto L74
L72:
	;
	goto L73
L73:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 692, 4)))
	v369 = m.T0[v368].(func(*base.Module, int32, int32) int32)(m, v290, int32(0))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L29
	} else {
		goto L88
	}
L74:
	;
	if base.Ui32(v299) < base.Ui32(v79) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 20, 4))) = v291
	goto L73
L76:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4)))
	v317 = v314 + v299<<(uint(int32(3))%32)
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 4, 4)))
	if v318 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	goto L75
L79:
	;
	v299 = v299 + int32(1)
	goto L74
L80:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 688, 4)))
	v323 = m.T0[v322].(func(*base.Module, int32, int32) int32)(m, v290, v299)
	mBase = m.M
	v324 = m.ExcPending
	if v324 != 0 {
		goto L29
	} else {
		goto L81
	}
L81:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 236, 4)))
	v327 = m.T0[v326].(func(*base.Module, int32) int64)(m, v323)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L29
	} else {
		goto L82
	}
L82:
	;
	v329 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	if v327&(v329|v99) != int64(0) {
		goto L79
	} else {
		goto L83
	}
L83:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 800, 4)))
	v336 = m.T0[v335].(func(*base.Module, int32) int32)(m, v323)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L29
	} else {
		goto L84
	}
L84:
	;
	if v336 != 0 {
		goto L79
	} else {
		goto L85
	}
L85:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 4, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 12, 4)))
	v341 = m.T0[v340].(func(*base.Module, int32, int32) int32)(m, v338, v323)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L29
	} else {
		goto L86
	}
L86:
	;
	if v341 != 0 {
		goto L70
	} else {
		goto L87
	}
L87:
	;
	goto L79
L88:
	;
	v371 = int32(0)
	v375 = v371
	v376 = v371
	v378 = v369
	goto L89
L89:
	;
	if base.Ui32(v79) <= base.Ui32(v376) {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	if v273 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L91:
	;
	goto L90
L92:
	;
	if v375 != 0 {
		goto L91
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4)))
	v395 = v392 + v376<<(uint(int32(3))%32)
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	if v396 == int32(0) {
		v423 = v375
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v459 = int32(0)
	goto L67
L96:
	;
	v375 = v423
	v376 = v376 + int32(1)
	v378 = v378 + int32(4)
	goto L89
L97:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 236, 4)))
	v402 = m.T0[v401].(func(*base.Module, int32) int64)(m, v399)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L29
	} else {
		goto L98
	}
L98:
	;
	v404 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	if v402&(v404|v99) != int64(0) {
		v423 = v375
		goto L96
	} else {
		goto L99
	}
L99:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 800, 4)))
	v411 = m.T0[v410].(func(*base.Module, int32) int32)(m, v399)
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L29
	} else {
		goto L100
	}
L100:
	;
	if v411 != 0 {
		v423 = v375
		goto L96
	} else {
		goto L101
	}
L101:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 396, 4)))
	v417 = m.T0[v416].(func(*base.Module, int32) int32)(m, v399)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L29
	} else {
		goto L102
	}
L102:
	;
	v419 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, v413, int32(1), v417)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L29
	} else {
		goto L103
	}
L103:
	;
	v421 = F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v375, v419)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L29
	} else {
		goto L104
	}
L104:
	;
	v423 = v421
	goto L96
L105:
	;
	v273 = v375
	v281 = v281 + int32(4)
	goto L65
L106:
	;
	goto L107
L107:
	;
	v433 = F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v273, v375)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L29
	} else {
		goto L108
	}
L108:
	;
	v440 = v433
	v452 = v285
	goto L69
L109:
	;
	goto L110
L110:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v481 = F_alloc_root(m, v479, int32(80))
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	if v481 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	m.ExcPending = 0
	m.G0 = v64
	F__ZSt9terminatev(m)
	mBase = m.M
	v488 = m.ExcPending
	if v488 != 0 {
		goto L29
	} else {
		goto L114
	}
L113:
	;
	goto L111
L114:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L115:
	;
	v618 = int32(0)
	goto L31
L116:
	;
	goto L117
L117:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v494 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4))) = v494
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 16, 4))) = v494
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 4, 4))) = v493
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v494
	if v492 == v494 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v606 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 56, 4))) = v606
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 32, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 40, 4))) = v606
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 24, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 36, 4))) = v481 + int32(32)
	v618 = v481
	goto L31
L119:
	;
	v507 = F_alloc_root(m, v493, v492<<(uint(int32(2))%32))
	mBase = m.M
	v508 = m.ExcPending
	if v508 != 0 {
		goto L29
	} else {
		goto L120
	}
L120:
	;
	if v507 == int32(0) {
		goto L118
	} else {
		goto L121
	}
L121:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 12, 4)))
	if v511 != 0 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	goto L130
L123:
	;
	v512 = int32(0)
	v517 = v512
	v519 = v512
	goto L126
L124:
	;
	goto L125
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 16, 4))) = v492
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 8, 4))) = v507
	goto L122
L126:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 8, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532+v517)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517+v507)), 0, 4))) = v534
	v539 = v519 + int32(1)
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 12, 4)))
	if base.Ui32(v539) < base.Ui32(v540) {
		v517 = v517 + int32(4)
		v519 = v539
		goto L126
	} else {
		goto L128
	}
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 16, 4))) = v492
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 8, 4))) = v507
	if v540 == v492 {
		goto L118
	} else {
		goto L129
	}
L128:
	;
	goto L127
L129:
	;
	goto L122
L130:
	;
	v585 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, v481+int32(4), v64+int32(8))
	mBase = m.M
	v586 = m.ExcPending
	if v586 != 0 {
		goto L29
	} else {
		goto L132
	}
L131:
	;
	goto L118
L132:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 12, 4)))
	if v492 != v587 {
		goto L130
	} else {
		goto L133
	}
L133:
	;
	goto L131
L134:
	;
	F_delete_dynamic(m, v64+int32(20))
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	goto L28
L136:
	;
	m.ExcPending = 0
	m.G0 = v64
	F__ZSt9terminatev(m)
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L29
	} else {
		goto L138
	}
L137:
	;
	goto L135
L138:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L139:
	;
	F_delete_dynamic(m, v64+int32(20))
	mBase = m.M
	v668 = m.ExcPending
	if v668 != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	{
		m.ExcTag = uint32(v661)
		m.ExcVals[0] = uint64(v662)
		m.ExcPending = 1
	}
	goto L1
L141:
	;
	m.ExcPending = 0
	m.G0 = v64
	F__ZSt9terminatev(m)
	mBase = m.M
	v674 = m.ExcPending
	if v674 != 0 {
		goto L1
	} else {
		goto L143
	}
L142:
	;
	goto L140
L143:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN12Item_func_in18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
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
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v256 int32
	_ = v256
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v396 int32
	_ = v396
	var v409 int32
	_ = v409
	v3 = int32(0)
	v15 = m.G0
	v16 = int32(32)
	v17 = v15 - v16
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v17 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(18770124)
	v33 = v17 + int32(12)
	v34 = m.G0
	v36 = v34 - v16
	m.G0 = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))) = uint8(v3)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v42) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v36 + int32(32)
	if v274 != 0 {
		v409 = v21
		goto L35
	} else {
		goto L36
	}
L2:
	;
	v274 = int32(1)
	goto L1
L3:
	;
	v49 = int32(4)
	v51 = int32(1)
	goto L6
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(0)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v144 != 0 {
		goto L19
	} else {
		goto L20
	}
L6:
	;
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18551872, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 8))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v49)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 396, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32) int32)(m, v66)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L5
L8:
	;
	v125 = v51 + int32(1)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v125) < base.Ui32(v126) {
		v49 = v49 + int32(4)
		v51 = v125
		goto L6
	} else {
		goto L18
	}
L9:
	;
	return int32(0)
L10:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 112, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v69)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if v75 == int32(5) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v79 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))) = uint8(v79)
	goto L8
L13:
	;
	goto L14
L14:
	;
	v82 = v36 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(18769848)
	goto L15
L15:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v49)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4))) = v87
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v90 = int32(2)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v89<<(uint(v90)%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4))) = v93
	v101 = F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb(m, v82, v36+int32(8), v36+int32(20), v90, int32(1))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	if v101 != 0 {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v105 = int32(4)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v104<<(uint(v105)%32))), 0, 4))) = v108
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v111<<(uint(v105)%32))), 8, 4))) = v51
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v116 + int32(1)
	goto L8
L18:
	;
	goto L7
L19:
	;
	v149 = int32(0)
	v154 = v3
	goto L22
L20:
	;
	v256 = int32(1)
	goto L21
L21:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 173, 1))) = uint8(v256)
	v274 = int32(0)
	goto L1
L22:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v162 = v149 << (uint(int32(4)) % 32)
	v163 = v160 + v162
	if v149 != 0 {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v256 = base.B2i32(base.Ui32(v229) < base.Ui32(int32(2)))
	goto L21
L24:
	;
	v236 = v149 + int32(1)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if base.Ui32(v236) < base.Ui32(v237) {
		v149 = v236
		v154 = v229
		goto L22
	} else {
		goto L34
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 12, 4))) = v170
	v229 = v154
	goto L24
L26:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v168 = v160
	v170 = int32(0)
	goto L29
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 12, 4))) = v149
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v162)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 56, 4)))
	v207 = m.T0[v206].(func(*base.Module, int32) int32)(m, v204)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L9
	} else {
		goto L33
	}
L29:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	if v180 == v164 {
		goto L25
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	v185 = v170 + int32(1)
	if v149 != v185 {
		v168 = v168 + int32(16)
		v170 = v185
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v210 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = v209 | v210<<(uint(v207)%32)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+v162)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v216
	v229 = v154 + v210
	goto L24
L34:
	;
	goto L23
L35:
	;
	m.G0 = v17 + int32(32)
	return v409
L36:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 173, 1))))
	if v278 != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	F__ZN14Item_bool_func31raise_note_if_key_become_unusedEP3THDRK9Item_args(m, l0, l1, v17+int32(16))
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L9
	} else {
		goto L59
	}
L38:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v377 = F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj(m, l0, l1, v376)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L9
	} else {
		goto L57
	}
L39:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 680, 4)))
	v358 = m.T0[v357].(func(*base.Module, int32, int32, int32) int32)(m, v355, l1, l0)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L9
	} else {
		goto L55
	}
L40:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v279 != int32(2) {
		goto L38
	} else {
		goto L41
	}
L41:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v282 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 173, 1))))
	if v338 != int32(1) {
		goto L38
	} else {
		goto L54
	}
L43:
	;
	v286 = int32(0)
	v297 = v3
	goto L46
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(18769752)
	v336 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 173, 1))) = uint8(v336)
	goto L39
L46:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v286)), 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 92, 4)))
	v303 = m.T0[v302].(func(*base.Module, int32) int32)(m, v300)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L9
	} else {
		goto L49
	}
L47:
	;
	if v309 != v318 {
		goto L42
	} else {
		goto L53
	}
L48:
	;
	goto L47
L49:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 116, 4)))
	v307 = m.T0[v306].(func(*base.Module, int32) int32)(m, v303)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L9
	} else {
		goto L50
	}
L50:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v307 != int32(18769752) {
		v318 = v297
		goto L48
	} else {
		goto L51
	}
L51:
	;
	v315 = v297 + int32(1)
	if base.Ui32(v315) < base.Ui32(v309) {
		v286 = v286 + int32(4)
		v297 = v315
		goto L46
	} else {
		goto L52
	}
L52:
	;
	v318 = v315
	goto L48
L53:
	;
	goto L45
L54:
	;
	goto L39
L55:
	;
	if v358 == int32(0) {
		goto L37
	} else {
		goto L56
	}
L56:
	;
	v409 = v21
	goto L35
L57:
	;
	if v377 != 0 {
		v409 = v21
		goto L35
	} else {
		goto L58
	}
L58:
	;
	goto L37
L59:
	;
	v409 = int32(0)
	goto L35
}
func F__ZN12Item_func_in20find_not_null_fieldsEy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v3 = int32(0)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v4 != 0 {
		v28 = v3
		return v28
	} else {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
		if v5&int32(64) == int32(0) {
			v28 = v3
			return v28
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4)))
			v12 = m.T0[v11].(func(*base.Module, int32) int64)(m, l0)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				if v12&(l1^int64(-1)) != int64(0) {
					v28 = v3
					return v28
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 656, 4)))
					v25 = m.T0[v24].(func(*base.Module, int32, int64) int32)(m, v22, l1)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						v28 = v25
						return v28
					}
				}
			}
		}
	}
}
func F__ZN12Item_func_in36in_predicate_to_equality_transformerEP3THDPh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11, v11__h uint64
	_, _ = v11, v11__h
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int64
	_ = v155
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v180 int64
	_ = v180
	var v212 int64
	_ = v212
	var v214 int64
	_ = v214
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v229, v229__h uint64
	_, _ = v229, v229__h
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int64
	_ = v256
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v281 int64
	_ = v281
	var v313 int64
	_ = v313
	var v315 int64
	_ = v315
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v330, v330__h uint64
	_, _ = v330, v330__h
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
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
	var v363 int32
	_ = v363
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v389 int32
	_ = v389
	var v390 int64
	_ = v390
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	v11, v11__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v16 == int32(0) {
		v407 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(32)
	return v407
L2:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))))
	if v19&int32(1) != 0 {
		v407 = l0
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v24 = v22 - int32(1)
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v33 = v25 + int32(4)
	v35 = v24
	goto L7
L5:
	;
	v59 = v16
	goto L6
L6:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 24, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32, int32, int32) int32)(m, v68, v69, v69+v70*(v71-int32(1)))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L9
	} else {
		goto L15
	}
L7:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 284, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v39)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v59 = v56
	goto L6
L9:
	;
	return int32(0)
L10:
	;
	if v42 == int32(0) {
		v407 = l0
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 800, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v39)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	if v50 != 0 {
		v407 = l0
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v55 = v35 - int32(1)
	if v55 != 0 {
		v33 = v33 + int32(4)
		v35 = v55
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L8
L15:
	;
	if v77 != 0 {
		v407 = l0
		goto L1
	} else {
		goto L16
	}
L16:
	;
	goto L17
L17:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	if v79 != 0 {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	goto L68
L19:
	;
	v389 = int32(m.ExcTag)
	v390 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v395 = F__ZN18Json_writer_objectD2Ev(m, v14+int32(16))
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L9
	} else {
		goto L67
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(0)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v122 == int32(1) {
		goto L40
	} else {
		goto L41
	}
L21:
	;
	v91 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v91)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(16259480)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v96
	if v96 == v91 {
		v117 = v91
		v118 = int32(1)
		goto L20
	} else {
		goto L26
	}
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 36, 4)))
	if v80 == int32(0) {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v83 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v83)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(16259480)
	v117 = v83
	v118 = int32(1)
	goto L20
L25:
	;
	goto L24
L26:
	;
	goto L27
L27:
	;
	F__ZN11Json_writer12start_objectEv(m, v96)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v105 = F__ZN11Json_writer10add_memberEPKc(m, v96, int32(8556207))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L19
	} else {
		goto L31
	}
L29:
	;
	goto L19
L30:
	;
	goto L28
L31:
	;
	F__ZN11Json_writer7add_strEPKc(m, v96, int32(8408722))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L19
	} else {
		goto L32
	}
L32:
	;
	v111 = F__ZN11Json_writer10add_memberEPKc(m, v96, int32(8630001))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L19
	} else {
		goto L33
	}
L33:
	;
	F__ZN11Json_writer7add_strEP4Item(m, v96, l0)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L19
	} else {
		goto L34
	}
L34:
	;
	v117 = v96
	v118 = int32(0)
	goto L20
L35:
	;
	if v118 != 0 {
		v407 = v370
		goto L1
	} else {
		goto L64
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v363
	v370 = v363
	goto L35
L37:
	;
	v363 = int32(0)
	goto L36
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v343
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v343, l1, v349, v350, int32(18485312))
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L19
	} else {
		goto L61
	}
L39:
	;
	if v126 == int32(0) {
		goto L37
	} else {
		goto L57
	}
L40:
	;
	goto L43
L41:
	;
	goto L42
L42:
	;
	goto L48
L43:
	;
	v126 = F_alloc_root(m, v121, int32(440))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L19
	} else {
		goto L47
	}
L46:
	;
	goto L39
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	v135 = F_alloc_root(m, v121, int32(448))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if v135 == int32(0) {
		goto L37
	} else {
		goto L53
	}
L50:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L19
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
L53:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v148 = F__ZN4ItemC2EP3THD(m, v135, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 96, 4))) = int32(2)
	v151 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 80, 4))) = v151
	v153 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 112, 1))) = uint8(v153)
	v155 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 104, 8))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 92, 4))) = v146
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 88, 4))) = v147
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 120, 8))) = v155
	v162 = v148 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 84, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = int32(16362360)
	v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 68, 2))))
	v168 = v166 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 68, 2))) = uint16(v168)
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 70, 2))))
	v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = int32(16363304)
	v178 = v171 | v170
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 70, 2))) = uint16(v178)
	v180 = int64(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 200, 8))) = v180
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 192, 4))) = v148 + int32(210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 184, 8))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 168, 4))) = v151
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 164, 1))) = uint8(v153)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 148, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 144, 4))) = int32(18769668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 140, 4))) = v148 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 136, 4))) = v162
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 208, 2))) = uint16(v151)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 300, 8))) = v180
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 309, 1))) = uint8(v151)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 292, 4))) = v148 + int32(310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 196, 4))) = v151
	v212 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	v214 = v212 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v214)>>(uint(int64(32))%64))) != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v219 = int32(-1)
	goto L56
L55:
	;
	v219 = base.I32_wrap_i64(v214)
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4))) = v219
	v221 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 308, 1))) = uint8(v221)
	v223 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 392, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 296, 4))) = v221
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 412, 2))) = uint16(v221)
	v229, v229__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v148, int32(396), v229, v229__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 416, 4))) = v223
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 436, 2))) = uint16(v221)
	base.Simd_p_v128_store(m, v148, int32(420), v11, v11__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 440, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 128, 4))) = int32(16230468)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = int32(16229556)
	v343 = v148
	goto L38
L57:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v249 = F__ZN4ItemC2EP3THD(m, v126, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 96, 4))) = int32(2)
	v252 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 80, 4))) = v252
	v254 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 112, 1))) = uint8(v254)
	v256 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 104, 8))) = v256
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 92, 4))) = v247
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 88, 4))) = v248
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 120, 8))) = v256
	v263 = v249 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 84, 4))) = v263
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = int32(16362360)
	v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 68, 2))))
	v269 = v267 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 68, 2))) = uint16(v269)
	v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 70, 2))))
	v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = int32(16363304)
	v279 = v272 | v271
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 70, 2))) = uint16(v279)
	v281 = int64(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 200, 8))) = v281
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 192, 4))) = v249 + int32(210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 184, 8))) = v256
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 168, 4))) = v252
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 164, 1))) = uint8(v254)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 148, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 144, 4))) = int32(18769668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 140, 4))) = v249 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 136, 4))) = v263
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 208, 2))) = uint16(v252)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 300, 8))) = v281
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 309, 1))) = uint8(v252)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 292, 4))) = v249 + int32(310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 196, 4))) = v252
	v313 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	v315 = v313 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v315)>>(uint(int64(32))%64))) != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v320 = int32(-1)
	goto L60
L59:
	;
	v320 = base.I32_wrap_i64(v315)
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4))) = v320
	v322 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 308, 1))) = uint8(v322)
	v324 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 392, 4))) = v324
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 296, 4))) = v322
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 412, 2))) = uint16(v322)
	v330, v330__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v249, int32(396), v330, v330__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 416, 4))) = v324
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 436, 2))) = uint16(v322)
	base.Simd_p_v128_store(m, v249, int32(420), v11, v11__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 128, 4))) = int32(16760772)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = int32(16759860)
	v343 = v249
	goto L38
L61:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 44, 4)))
	v358 = m.T0[v357].(func(*base.Module, int32, int32, int32) int32)(m, v343, l1, v14+int32(12))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L19
	} else {
		goto L62
	}
L62:
	;
	if v358 != 0 {
		v363 = l0
		goto L36
	} else {
		goto L63
	}
L63:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v370 = v360
	goto L35
L64:
	;
	v377 = F__ZN11Json_writer10add_memberEPKc(m, v117, int32(8530069))
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L19
	} else {
		goto L65
	}
L65:
	;
	F__ZN11Json_writer7add_strEP4Item(m, v117, v370)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L19
	} else {
		goto L66
	}
L66:
	;
	goto L18
L67:
	;
	{
		m.ExcTag = uint32(v389)
		m.ExcVals[0] = uint64(v390)
		m.ExcPending = 1
	}
	goto L9
L68:
	;
	F__ZN11Json_writer10end_objectEv(m, v117)
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v407 = v398
	goto L1
L70:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L9
	} else {
		goto L72
	}
L71:
	;
	goto L69
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v111 int32
	_ = v111
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	if l2&int32(1) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v111
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 860, 4)))
	m.T0[v23].(func(*base.Module, int32, int32))(m, v14+int32(8), l0)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v53 != 0 {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	return int32(0)
L6:
	;
	v31 = l0 + int32(136)
	v36 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v31, v14+int32(8), v19, v18, int32(23), int32(1))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v36 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v111 = int32(1)
	goto L1
L9:
	;
	goto L10
L10:
	;
	v39 = int32(1)
	v44 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v31, v14+int32(8), v19, v18, v39, int32(0))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	if v44 != 0 {
		v111 = v39
		goto L1
	} else {
		goto L12
	}
L12:
	;
	goto L4
L13:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v55 = int32(0)
	v59 = v55
	v61 = v55
	v64 = v53
	goto L16
L14:
	;
	goto L15
L15:
	;
	v111 = int32(0)
	goto L1
L16:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v69 = v68 + v59
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v70 == int32(0) {
		v91 = v64
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L15
L18:
	;
	v95 = v61 + int32(1)
	if base.Ui32(v95) < base.Ui32(v91) {
		v59 = v59 + int32(16)
		v61 = v95
		v64 = v91
		goto L16
	} else {
		goto L25
	}
L19:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(12))), 0, 4)))
	if v61 != v75 {
		v91 = v64
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 672, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32, int32, int32) int32)(m, v70, l1, v54)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v59+int32(4))), 0, 4))) = v79
	if v79 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v111 = int32(1)
	goto L1
L23:
	;
	goto L24
L24:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v91 = v89
	goto L18
L25:
	;
	goto L17
}
func F__ZN12Item_func_lt12negated_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v56 int64
	_ = v56
	var v88 int64
	_ = v88
	var v90 int64
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105, v105__h uint64
	_, _ = v105, v105__h
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(440))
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
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
			v24 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4))) = int32(2)
			v27 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4))) = v27
			v29 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 1))) = uint8(v29)
			v31 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 104, 8))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4))) = v22
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 120, 8))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16362360)
			v40 = v24 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v40
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 2))))
			v44 = v42 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 2))) = uint16(v44)
			v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 70, 2))))
			v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = int32(18522012)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16363304)
			v54 = v47 | v46
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 70, 2))) = uint16(v54)
			v56 = int64(80)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 200, 8))) = v56
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4))) = v24 + int32(210)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 8))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4))) = v27
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 164, 1))) = uint8(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 148, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 144, 4))) = int32(18769668)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 140, 4))) = v24 + int32(92)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 136, 4))) = v40
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 208, 2))) = uint16(v27)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 300, 8))) = v56
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 309, 1))) = uint8(v27)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 292, 4))) = v24 + int32(310)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 196, 4))) = v27
			v88 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
			v90 = v88 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(int64(32))%64))) != 0 {
				v95 = int32(-1)
			} else {
				v95 = base.I32_wrap_i64(v90)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v95
			v97 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 308, 1))) = uint8(v97)
			v99 = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 392, 4))) = v99
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 296, 4))) = v97
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 412, 2))) = uint16(v97)
			v105, v105__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v24, int32(396), v105, v105__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 416, 4))) = v99
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 436, 2))) = uint16(v97)
			base.Simd_p_v128_store(m, v24, int32(420), v7, v7__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 128, 4))) = int32(16232392)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16231480)
		} else {
		}
		return v11
	}
}
func F__ZN12Item_func_ne8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v7 = int32(1)
	v11 = l0 + v6>>(uint(v7)%32) + int32(136)
	if v6&v7 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v5)), 0, 4)))
		v17 = v16
	} else {
		v17 = v5
	}
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 != 0 {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
			v26 = v22 ^ int32(1)
		} else {
			v26 = int32(0)
		}
		return v26 & int32(1)
	}
}
func F__ZN12Item_func_sp11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v24 int32
	_ = v24
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v14 = F__ZN7Item_sp7executeEP3THDPbPP4Itemj(m, l0+int32(128), v9, l0+int32(74), v12, v13)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 != 0 {
			v24 = int32(0)
			return v24
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 128, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, v18, l1)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v24 = v21
				return v24
			}
		}
	}
}
func F__ZN12Item_func_sp7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	F__ZN7Item_sp7cleanupEv(m, l0+int32(128))
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		v6 = int32(61)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v6)
		v8 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v8)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		if v10 != 0 {
			v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v11
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
		v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		v17 = v15 & int32(65531)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v17)
		v19 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v19)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
		return
	}
}
func F__ZN12Item_func_sp7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	v3 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 40, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 8))) = int64(85899345920)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4))) = v6
	v19 = m.G1
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v27 = F__ZN7Item_sp7executeEP3THDPbPP4Itemj(m, l0+int32(128), v22, l0+int32(74), v25, v26)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		v48 = int32(m.ExcTag)
		v49 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 1))))
		if v52 == int32(1) {
			v55 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 1))) = uint8(v55)
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
			F_my_free(m, v57)
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				m.ExcPending = 0
				m.G0 = v6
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
				{
					m.ExcTag = uint32(v48)
					m.ExcVals[0] = uint64(v49)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v48)
				m.ExcVals[0] = uint64(v49)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v27 != 0 {
			v84 = int32(0)
			m.G0 = v6 + int32(48)
			return v84
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
			v32 = v6 + int32(24)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 132, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32, int32, int32) int32)(m, v30, v32, v32)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				v48 = int32(m.ExcTag)
				v49 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v6
				v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 1))))
				if v52 == int32(1) {
					v55 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 1))) = uint8(v55)
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
					F_my_free(m, v57)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						m.ExcPending = 0
						m.G0 = v6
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
						{
							m.ExcTag = uint32(v48)
							m.ExcVals[0] = uint64(v49)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v48)
						m.ExcVals[0] = uint64(v49)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v39
				v45 = F__ZN13Binary_string4copyERKS_(m, l1+int32(4), v6+int32(28))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					v48 = int32(m.ExcTag)
					v49 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 1))))
					if v52 == int32(1) {
						v55 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 1))) = uint8(v55)
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
						F_my_free(m, v57)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							m.ExcPending = 0
							m.G0 = v6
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
							{
								m.ExcTag = uint32(v48)
								m.ExcVals[0] = uint64(v49)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v48)
							m.ExcVals[0] = uint64(v49)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 1))))
					if v69 != int32(1) {
						v84 = l1
						m.G0 = v6 + int32(48)
						return v84
					} else {
						v72 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 1))) = uint8(v72)
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
						F_my_free(m, v74)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							m.ExcPending = 0
							m.G0 = v6
							F__ZSt9terminatev(m)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v84 = l1
							m.G0 = v6 + int32(48)
							return v84
						}
					}
				}
			}
		}
	}
}
func F__ZN12Item_func_spD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(16265748)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v7 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		m.T0[v9].(func(*base.Module, int32))(m, v7)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v16 == int32(1) {
				v19 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v19)
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v21)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v16 == int32(1) {
			v19 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v19)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v21)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN12Item_splocal14append_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v10&int32(4) == int32(0) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4)))
		v19 = m.T0[v18].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, int32(0))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v19 != 0 {
				v66 = int32(1)
				m.G0 = v8 + int32(16)
				return v66
			} else {
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))))
				if v24 == int32(1) {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4)))
					v31 = m.T0[v30].(func(*base.Module, int32) int64)(m, l0)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						v33 = F__ZN13Binary_string16append_ulonglongEy(m, l2+int32(4), v31)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							v66 = v33
							m.G0 = v8 + int32(16)
							return v66
						}
					}
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 92, 4)))
					v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
						if v37 == v40 {
							v42 = F__ZN12Item_splocal20append_value_for_logEP3THDP6String(m, l0, l1, l2)
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return int32(0)
							} else {
								v66 = v42
								m.G0 = v8 + int32(16)
								return v66
							}
						} else {
							v44 = int32(1)
							v47 = F__ZN6String6appendEPKcm(m, l2, int32(8911483), int32(13))
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return int32(0)
							} else {
								if v47 != 0 {
									v66 = v44
									m.G0 = v8 + int32(16)
									return v66
								} else {
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
									v51 = F__ZN6String6appendEPKcm(m, l2, v49, v50)
									mBase = m.M
									v52 = m.ExcPending
									if v52 != 0 {
										return int32(0)
									} else {
										if v51 != 0 {
											v66 = v44
											m.G0 = v8 + int32(16)
											return v66
										} else {
											v55 = F__ZN6String6appendEPKcm(m, l2, int32(8864756), int32(2))
											mBase = m.M
											v56 = m.ExcPending
											if v56 != 0 {
												return int32(0)
											} else {
												if v55 != 0 {
													v66 = v44
													m.G0 = v8 + int32(16)
													return v66
												} else {
													v57 = F__ZN12Item_splocal20append_value_for_logEP3THDP6String(m, l0, l1, l2)
													mBase = m.M
													v58 = m.ExcPending
													if v58 != 0 {
														return int32(0)
													} else {
														if v57 != 0 {
															v66 = v44
															m.G0 = v8 + int32(16)
															return v66
														} else {
															v59 = int32(41)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v59)
															v64 = F__ZN6String6appendEPKcm(m, l2, v8+int32(15), int32(1))
															mBase = m.M
															v65 = m.ExcPending
															if v65 != 0 {
																return int32(0)
															} else {
																v66 = v64
																m.G0 = v8 + int32(16)
																return v66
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
			}
		}
	} else {
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))))
		if v24 == int32(1) {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32) int64)(m, l0)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v33 = F__ZN13Binary_string16append_ulonglongEy(m, l2+int32(4), v31)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					v66 = v33
					m.G0 = v8 + int32(16)
					return v66
				}
			}
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 92, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
				if v37 == v40 {
					v42 = F__ZN12Item_splocal20append_value_for_logEP3THDP6String(m, l0, l1, l2)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						v66 = v42
						m.G0 = v8 + int32(16)
						return v66
					}
				} else {
					v44 = int32(1)
					v47 = F__ZN6String6appendEPKcm(m, l2, int32(8911483), int32(13))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						if v47 != 0 {
							v66 = v44
							m.G0 = v8 + int32(16)
							return v66
						} else {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
							v51 = F__ZN6String6appendEPKcm(m, l2, v49, v50)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								if v51 != 0 {
									v66 = v44
									m.G0 = v8 + int32(16)
									return v66
								} else {
									v55 = F__ZN6String6appendEPKcm(m, l2, int32(8864756), int32(2))
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return int32(0)
									} else {
										if v55 != 0 {
											v66 = v44
											m.G0 = v8 + int32(16)
											return v66
										} else {
											v57 = F__ZN12Item_splocal20append_value_for_logEP3THDP6String(m, l0, l1, l2)
											mBase = m.M
											v58 = m.ExcPending
											if v58 != 0 {
												return int32(0)
											} else {
												if v57 != 0 {
													v66 = v44
													m.G0 = v8 + int32(16)
													return v66
												} else {
													v59 = int32(41)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v59)
													v64 = F__ZN6String6appendEPKcm(m, l2, v8+int32(15), int32(1))
													mBase = m.M
													v65 = m.ExcPending
													if v65 != 0 {
														return int32(0)
													} else {
														v66 = v64
														m.G0 = v8 + int32(16)
														return v66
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
	}
}
func F__ZN12Item_splocal14this_item_addrEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, v4, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		return v12 + v13<<(uint(int32(2))%32)
	}
}
func F__ZN12Item_splocal30create_field_for_create_selectEP11st_mem_rootP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))) = uint8(v16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v16
		v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		if v22&int32(1) != 0 {
			v25 = int32(8953159)
		} else {
			v25 = v16
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v25
		v31 = F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE(m, v12, l1, l0+int32(52), v8+int32(4), l0, l2)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			m.G0 = v8 + int32(16)
			return v31
		}
	}
}
func F__ZN12Item_splocal30get_rewritable_query_parameterEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(96)
}
func F__ZN12Item_sum_avg11result_itemEP3THDP5Field(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int64
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v9)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			if v15 == int32(4) {
				v21 = F_alloc_root(m, v17, int32(100))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v21 == int32(0) {
						return int32(0)
					} else {
						v70 = F__ZN4ItemC2EP3THD(m, v21, l1)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(16634580)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 80, 4))) = v73
						v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 52, 8))) = v75
						v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 68, 2))))
						v79 = v77 | int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 68, 2))) = uint16(v79)
						v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 2))) = uint16(v81)
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v83
						v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(16635444)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 10, 1))) = uint8(v85)
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(16631732)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4))) = v89
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 88, 4))) = v93
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 92, 4))) = v95
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 96, 4))) = v97
						return v70
					}
				}
			} else {
				v30 = F_alloc_root(m, v17, int32(88))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v30 == int32(0) {
						return int32(0)
					} else {
						v42 = F__ZN4ItemC2EP3THD(m, v30, l1)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(16634580)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 80, 4))) = v45
						v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 52, 8))) = v47
						v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 2))))
						v51 = v49 | int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 68, 2))) = uint16(v51)
						v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 2))) = uint16(v53)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v55
						v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(16635444)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 10, 1))) = uint8(v57)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(16630768)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 84, 4))) = v61
						return v42
					}
				}
			}
		}
	}
}
func F__ZN12Item_sum_avg7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v2 = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = int64(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v2)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v7 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
		m.T0[v9].(func(*base.Module, int32))(m, v7)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = int32(0)
			v14 = int32(61)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v14)
			v16 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v16)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			if v18 != 0 {
				v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v19
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
			v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v25 = v23 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v25)
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v27)
			return
		}
	} else {
		v14 = int32(61)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v14)
		v16 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v16)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		if v18 != 0 {
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v19
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
		v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		v25 = v23 & int32(65531)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v25)
		v27 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v27)
		return
	}
}
func F__ZN12Item_sum_maxC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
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
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	v4 = int32(0)
	v6 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v7 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 80, 4))) = v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 1))) = uint8(v7)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 156, 4))) = v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16613068)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 148, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 4))) = v6 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 160, 4))) = v6 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 152, 4))) = v6 + int32(148)
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))))
	v35 = v33 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))) = uint16(v35)
	v37 = int32(0)
	v38 = F__current_thd(m)
	mBase = m.M
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2320, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 596, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 596, 4))) = v41 + int32(1)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 496, 4)))
	v46 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 496, 4))) = v45 | v46
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 1))) = uint8(v37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 122, 1))) = uint8(v37)
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 70, 2))))
	v57 = v53&int32(65523) | v46
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 70, 2))) = uint16(v57)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16623920)
	v66 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 116, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 172, 4))) = int32(18769752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 120, 2))) = uint16(v66)
	v72 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 200, 1))) = uint8(v72)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 192, 8))) = int64(-4294967296)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 184, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 176, 1))) = uint8(v66)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16625912)
	if v81&int32(4096) != 0 {
		v88 = int32(223)
	} else {
		v88 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v88
	return v6
}
func F__ZN12Item_sum_num10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v51 int64
	_ = v51
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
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
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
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
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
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
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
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
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v227 int32
	_ = v227
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2320, 4)))
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 3112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v77
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 3112, 4))) = l0
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2320, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 608, 4)))
	v84 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))) = uint8(v84)
	v86 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v86
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))) = uint8(v83)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v86
	v92 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 142, 2))) = uint16(v92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = l0 + int32(148)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = int32(18586424)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18522012)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v86)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 868, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L14
	} else {
		goto L16
	}
L2:
	;
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 656, 8)))
	if v14 == int64(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 444, 4)))
	F_my_message(m, int32(1111), v69, int32(0))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L14
	} else {
		goto L15
	}
L5:
	;
	v21 = v13
	v24 = int64(0)
	goto L8
L6:
	;
	v43 = v12
	v46 = v14
	goto L7
L7:
	;
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4064, 8)))
	if v51&v46 != int64(0) {
		goto L1
	} else {
		goto L13
	}
L8:
	;
	v30 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 608, 4))))
	v32 = int64(1)<<(uint(v30)%64) | v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 656, 8))) = v32
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
	if v34 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v43 = v39
	v46 = v32
	goto L7
L10:
	;
	goto L9
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
	if v37 != 0 {
		v21 = v37
		v24 = v32
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	goto L4
L14:
	;
	return int32(0)
L15:
	;
	return int32(1)
L16:
	;
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v114 = int32(0)
	v116 = v111&int32(65534) | base.B2i32(v109 != v114)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v116)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v118 == v114 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	return v227
L18:
	;
	v186 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v186)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
	v193 = v182 & int32(65535)
	if base.Ui32(int32(31)) <= base.Ui32(v193) {
		goto L34
	} else {
		goto L35
	}
L19:
	;
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
	v182 = v121
	goto L18
L20:
	;
	goto L21
L21:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v126 = v86
	v128 = v122
	v131 = int32(0)
	goto L22
L22:
	;
	v134 = v126 + v128
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 68, 1))))
	if v136&int32(4) != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v182 = v162
	goto L18
L24:
	;
	v147 = int32(1)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 696, 4)))
	v151 = m.T0[v150].(func(*base.Module, int32, int32) int32)(m, v135, v147)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L14
	} else {
		goto L28
	}
L25:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 44, 4)))
	v141 = m.T0[v140].(func(*base.Module, int32, int32, int32) int32)(m, v135, l1, v134)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L14
	} else {
		goto L26
	}
L26:
	;
	if v141 == int32(0) {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	return int32(1)
L28:
	;
	if v151 != 0 {
		v227 = v147
		goto L17
	} else {
		goto L29
	}
L29:
	;
	v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v155 = v154 + v126
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 2))))
	if base.Ui32(v153) < base.Ui32(v157) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v157)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v161 = v160
	v162 = v157
	goto L32
L31:
	;
	v161 = v156
	v162 = v153
	goto L32
L32:
	;
	v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
	v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 70, 2))))
	v167 = v163 | v164&int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v167)
	v172 = v131 + int32(1)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v172) < base.Ui32(v173) {
		v126 = v126 + int32(4)
		v128 = v154
		v131 = v172
		goto L22
	} else {
		goto L33
	}
L33:
	;
	goto L23
L34:
	;
	v198 = int32(23)
	goto L36
L35:
	;
	v198 = v193 + int32(17)
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v198
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 864, 4)))
	v202 = m.T0[v201].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L14
	} else {
		goto L37
	}
L37:
	;
	if v202 != 0 {
		v227 = v186
		goto L17
	} else {
		goto L38
	}
L38:
	;
	v204 = F__ZN8Item_sum14check_sum_funcEP3THDPP4Item(m, l0, l1, l2)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L14
	} else {
		goto L39
	}
L39:
	;
	if v204 != 0 {
		v227 = v186
		goto L17
	} else {
		goto L40
	}
L40:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v206 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v219 = v217 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v219)
	v227 = int32(0)
	goto L17
L42:
	;
	v210 = v206 << (uint(int32(2)) % 32)
	if v210 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	base.MemoryCopy(m, v213, v214, v210)
	goto L41
}
func F__ZN12Item_sum_stdC2EP3THDP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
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
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v69, v69__h uint64
	_, _ = v69, v69__h
	v5 = int32(0)
	v7 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v8 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 144, 1))) = uint8(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16613068)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 148, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4))) = v7 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 160, 4))) = v7 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4))) = v7 + int32(148)
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))))
	v36 = v34 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))) = uint16(v36)
	v38 = int32(0)
	v39 = F__current_thd(m)
	mBase = m.M
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2320, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 596, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 596, 4))) = v42 + int32(1)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 496, 4)))
	v47 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 496, 4))) = v46 | v47
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v38)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 122, 1))) = uint8(v38)
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))))
	v58 = v54&int32(65523) | v47
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))) = uint16(v58)
	v63 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 116, 4))) = v63
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 176, 8))) = int64(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 120, 2))) = uint16(v63)
	v69, v69__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v7, int32(184), v69, v69__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 200, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16622952)
	return v7
}
func F__ZN12Item_sum_sum12copy_or_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(384))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN12Item_sum_sumC2EP3THDPS_(m, v7, l1, l0)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				return v7
			}
		} else {
			return v7
		}
	}
}
func F__ZN12Item_sum_xor22set_bits_from_countersEv(m *base.Module, l0 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	v2, v2__h = 0x0, 0x0
	v11, v11__h = 0x100000000, 0x0
	v12, v12__h = v2, v2__h
	v13 = int32(0)
	for {
		v17 = int32(0)
		v22 = int32(1)
		v34 = int32(2)
		v40 = int32(3)
		__sv4, __sv4__h = base.Simd_p_i32x4_splat(v22 << (uint(base.Simd_p_i32x4_extract_lane(v11, v11__h, v17)) % 32))
		__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v22, v22<<(uint(base.Simd_p_i32x4_extract_lane(v11, v11__h, v22))%32))
		__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v34, v22<<(uint(base.Simd_p_i32x4_extract_lane(v11, v11__h, v34))%32))
		__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v40, v22<<(uint(base.Simd_p_i32x4_extract_lane(v11, v11__h, v40))%32))
		v47, v47__h, v49, v49__h = base.Simd_p_fx294(m, v13, l0, 0x1, 0x1, v2, v2__h, __sv1, __sv1__h, v12, v12__h, v11, v11__h, 0x200000002, 0x200000002)
		v51 = v13 + int32(16)
		if v51 != int32(512) {
			v11, v11__h = v49, v49__h
			v12, v12__h = v47, v47__h
			v13 = v51
			continue
		} else {
			break
		}
		break
	}
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	__sv5, __sv5__h = base.Simd_p_fx295(m, v47, v47__h, v49, v49__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v54 ^ base.Simd_p_i64x2_extract_lane(__sv5, __sv5__h, int32(0))
	return
}

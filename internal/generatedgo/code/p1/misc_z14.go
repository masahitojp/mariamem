package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z14append_definerP3THDP6StringPK25st_mysql_const_lex_stringS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(1)
	v14 = F__ZN6String6appendEPKcm(m, l1, int32(8801911), int32(8))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 != 0 {
			v52 = v11
			m.G0 = v9 + int32(16)
			return v52
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
			v22 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l1, v18, v21)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				if v22 != 0 {
					v52 = v11
					m.G0 = v9 + int32(16)
					return v52
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					if v24 == int32(0) {
						v45 = int32(32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v45)
						v50 = F__ZN6String6appendEPKcm(m, l1, v9+int32(15), int32(1))
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							v52 = v50
							m.G0 = v9 + int32(16)
							return v52
						}
					} else {
						v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
						if v27 == int32(0) {
							v45 = int32(32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v45)
							v50 = F__ZN6String6appendEPKcm(m, l1, v9+int32(15), int32(1))
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								v52 = v50
								m.G0 = v9 + int32(16)
								return v52
							}
						} else {
							v30 = int32(64)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v30)
							v32 = int32(1)
							v36 = F__ZN6String6appendEPKcm(m, l1, v9+int32(14), v32)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								if v36 != 0 {
									v52 = v32
									m.G0 = v9 + int32(16)
									return v52
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(4))), 0, 4)))
									v42 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l1, v38, v41)
									mBase = m.M
									v43 = m.ExcPending
									if v43 != 0 {
										return int32(0)
									} else {
										if v42 != 0 {
											v52 = v32
											m.G0 = v9 + int32(16)
											return v52
										} else {
											v45 = int32(32)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v45)
											v50 = F__ZN6String6appendEPKcm(m, l1, v9+int32(15), int32(1))
											mBase = m.M
											v51 = m.ExcPending
											if v51 != 0 {
												return int32(0)
											} else {
												v52 = v50
												m.G0 = v9 + int32(16)
												return v52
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
func F__Z14buf_dump_startv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	v3 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617156, 0, 1))) = uint8(v3)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617388, 0, 1))))
	if v6 == int32(0) {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617376, 0, 4)))
		if int32(0) < v10 {
			return
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
			m.T0[v17].(func(*base.Module, int32, int32))(m, v14, int32(27617288))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__Z14collect_stringPvjS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v29 int32
	_ = v29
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v10 == int32(1) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v14 = int32(44)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 13, 1))) = uint8(v14)
		v19 = F__ZN6String6appendEPKcm(m, v13, v8+int32(13), int32(1))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v27 = int32(39)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 1))) = uint8(v27)
			v29 = int32(1)
			v33 = F__ZN6String6appendEPKcm(m, v26, v8+int32(14), v29)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v38 = F__ZN6String23append_for_single_quoteEPKcm(m, v35, v36, v37)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					if v38 == int32(0) {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v43 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v43)
						v48 = F__ZN6String6appendEPKcm(m, v42, v8+int32(15), int32(1))
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return int32(0)
						} else {
							v52 = int32(0)
							m.G0 = v8 + int32(16)
							return v52
						}
					} else {
						v52 = v29
						m.G0 = v8 + int32(16)
						return v52
					}
				}
			}
		}
	} else {
		v23 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v23)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v27 = int32(39)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 1))) = uint8(v27)
		v29 = int32(1)
		v33 = F__ZN6String6appendEPKcm(m, v26, v8+int32(14), v29)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v38 = F__ZN6String23append_for_single_quoteEPKcm(m, v35, v36, v37)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				if v38 == int32(0) {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v43 = int32(39)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v43)
					v48 = F__ZN6String6appendEPKcm(m, v42, v8+int32(15), int32(1))
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return int32(0)
					} else {
						v52 = int32(0)
						m.G0 = v8 + int32(16)
						return v52
					}
				} else {
					v52 = v29
					m.G0 = v8 + int32(16)
					return v52
				}
			}
		}
	}
}
func F__Z14fk_option_name14enum_fk_option(m *base.Module, l0 int32) int32 {
	return l0<<(uint(int32(3))%32) + int32(18630496)
}
func F__Z14get_quick_keysP5PARAMP18QUICK_RANGE_SELECTP8KEY_PARTP7SEL_ARGPhjS7_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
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
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v294 int32
	_ = v294
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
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
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v469 int32
	_ = v469
	var v483 int32
	_ = v483
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v601 int32
	_ = v601
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v625 int64
	_ = v625
	var v626 int32
	_ = v626
	var v627 int64
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v649 int32
	_ = v649
	var v656 int32
	_ = v656
	var v663 int32
	_ = v663
	var v670 int32
	_ = v670
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v743 int32
	_ = v743
	v20 = m.G0
	v21 = int32(32)
	v22 = v20 - v21
	m.G0 = v22
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 1))))
	v26 = v24 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v26
	v34 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v24*int32(20))), 9, 1))))
	if int32(0) <= v34 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v22 + int32(32)
	return v743
L2:
	;
	v37 = int32(28)
	goto L4
L3:
	;
	v37 = v21
	goto L4
L4:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v37)), 0, 4)))
	if v39 != int32(18558896) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v43 = F__Z14get_quick_keysP5PARAMP18QUICK_RANGE_SELECTP8KEY_PARTP7SEL_ARGPhjS7_j(m, l0, l1, l2, v39, l4, l5, l6, l7)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v48 = v24
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = l6
	v51 = int32(20)
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v48*v51)), 4, 2))))
	v56 = v22 + int32(16)
	v58 = v22 + int32(12)
	v60 = v22 + int32(24)
	v62 = v22 + v51
	v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 1))))
	v69 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v65*v51)), 9, 1))))
	if v69 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	return int32(0)
L9:
	;
	if v43 != 0 {
		v743 = int32(1)
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 1))))
	v48 = v47
	goto L7
L11:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 48, 4)))
	if v230 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L12:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = v227 + v226
	goto L11
L13:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4))) = v217 + v54
	v225 = v215
	v226 = int32(1)
	goto L12
L14:
	;
	v213 = v56
	v215 = v60
	goto L13
L15:
	;
	v72 = int32(0)
	if v72 <= v64 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	v141 = int32(0)
	if v141 <= v64 {
		goto L42
	} else {
		goto L43
	}
L18:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v109 + v107
	v112 = int32(0)
	if l7&int32(10) != 0 {
		goto L30
	} else {
		goto L31
	}
L19:
	;
	if l5&int32(5) != 0 {
		v107 = v72
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if v80 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	if v64&int32(1) != 0 {
		v107 = v72
		goto L18
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v103 + v54
	v107 = int32(1)
	goto L18
L25:
	;
	if v54 == int32(0) {
		goto L24
	} else {
		goto L29
	}
L26:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	if v83 == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v87 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))) = uint8(v87)
	v90 = v54 - v87
	if v90 == int32(0) {
		goto L24
	} else {
		goto L28
	}
L28:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	base.MemoryFill(m, v93+int32(1), int32(0), v90)
	goto L24
L29:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	base.MemoryCopy(m, v100, v79, v54)
	goto L24
L30:
	;
	v225 = v60
	v226 = v112
	goto L12
L31:
	;
	goto L32
L32:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	if v115&int32(2) != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v225 = v60
	v226 = v112
	goto L12
L34:
	;
	goto L35
L35:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if v119 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	if v54 == int32(0) {
		goto L14
	} else {
		goto L40
	}
L37:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	if v122 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v126 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
	v129 = v54 - v126
	if v129 == int32(0) {
		goto L14
	} else {
		goto L39
	}
L39:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	base.MemoryFill(m, v132+int32(1), int32(0), v129)
	goto L14
L40:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	base.MemoryCopy(m, v139, v118, v54)
	goto L14
L41:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v178 + v176
	v181 = int32(0)
	if l7&int32(10) != 0 {
		v225 = v62
		v226 = v181
		goto L12
	} else {
		goto L53
	}
L42:
	;
	if l5&int32(5) != 0 {
		v176 = v141
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if v149 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	if v64&int32(1) != 0 {
		v176 = v141
		goto L41
	} else {
		goto L46
	}
L46:
	;
	goto L44
L47:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v172 + v54
	v176 = int32(1)
	goto L41
L48:
	;
	if v54 == int32(0) {
		goto L47
	} else {
		goto L52
	}
L49:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v152 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v156 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v156)
	v159 = v54 - v156
	if v159 == int32(0) {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	base.MemoryFill(m, v162+int32(1), int32(0), v159)
	goto L47
L52:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	base.MemoryCopy(m, v169, v148, v54)
	goto L47
L53:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	if v184&int32(2) != 0 {
		v225 = v62
		v226 = v181
		goto L12
	} else {
		goto L54
	}
L54:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if v188 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	if v54 == int32(0) {
		v213 = v58
		v215 = v62
		goto L13
	} else {
		goto L59
	}
L56:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	if v191 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v195 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 1))) = uint8(v195)
	v198 = v54 - v195
	if v198 == int32(0) {
		v213 = v58
		v215 = v62
		goto L13
	} else {
		goto L58
	}
L58:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	base.MemoryFill(m, v201+int32(1), int32(0), v198)
	v213 = v58
	v215 = v62
	goto L13
L59:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	base.MemoryCopy(m, v208, v187, v54)
	v213 = v58
	v215 = v62
	goto L13
L60:
	;
	if int32(0) <= v34 {
		goto L169
	} else {
		goto L170
	}
L61:
	;
	goto L142
L62:
	;
	if v483&int32(128) != 0 {
		v601 = v483
		goto L61
	} else {
		goto L112
	}
L63:
	;
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if int32(0) <= v34 {
		goto L106
	} else {
		goto L107
	}
L64:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 56, 4)))
	if v233 != int32(3) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 3, 1))))
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 1))))
	if v236 != v237+int32(1) {
		goto L63
	} else {
		goto L66
	}
L66:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v242 = v241 - l4
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if v242 != v243-l6 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v283 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v237*int32(20))), 9, 1))))
	if v283 < int32(0) {
		goto L84
	} else {
		goto L85
	}
L68:
	;
	v246 = int32(0)
	if v242 == v246 {
		v270 = v246
		goto L70
	} else {
		goto L71
	}
L69:
	;
	if v270 != 0 {
		goto L67
	} else {
		goto L78
	}
L70:
	;
	goto L69
L71:
	;
	v251 = l4
	v252 = l6
	v253 = v242
	goto L72
L72:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))))
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
	if v257 == v258 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v270 = v257 - v258
	goto L70
L74:
	;
	v260 = int32(1)
	v265 = v253 - v260
	if v265 != 0 {
		v251 = v251 + v260
		v252 = v252 + v260
		v253 = v265
		goto L72
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	goto L73
L77:
	;
	v270 = v246
	goto L70
L78:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v273 != 0 {
		goto L67
	} else {
		goto L79
	}
L79:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	if v274 != 0 {
		goto L67
	} else {
		goto L80
	}
L80:
	;
	v275 = F__Z14get_quick_keysP5PARAMP18QUICK_RANGE_SELECTP8KEY_PARTP7SEL_ARGPhjS7_j(m, l0, l1, l2, v230, v241, l5, v243, l7)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L8
	} else {
		goto L81
	}
L81:
	;
	if v275 == int32(0) {
		goto L60
	} else {
		goto L82
	}
L82:
	;
	v743 = int32(1)
	goto L1
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v306
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v304
	v309 = int32(16)
	v310 = v22 + v309
	v312 = v22 + int32(28)
	v314 = v22 + int32(12)
	v316 = v22 + int32(8)
	v318 = v22 + int32(24)
	v319 = int32(20)
	v320 = v22 + v319
	v325 = m.G0
	v327 = v325 - v309
	m.G0 = v327
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 48, 4)))
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 3, 1))))
	v334 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v330*v319)), 9, 1))))
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 1))))
	v339 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v335*v319)), 9, 1))))
	if v339 < int32(0) {
		goto L90
	} else {
		goto L91
	}
L84:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	v287 = int32(1)
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v304 = int32(base.Ui32(v286)>>(uint(v287)%32))&int32(5) | v286&int32(245)
	v306 = v294<<(uint(v287)%32)&int32(10) | v294&int32(250)
	goto L83
L85:
	;
	goto L86
L86:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	v304 = v302
	v306 = v303
	goto L83
L87:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4)))
	v483 = v447 | v448
	goto L62
L88:
	;
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 1))))
	v392 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v388*int32(20))), 9, 1))))
	if v392 < int32(0) {
		goto L99
	} else {
		goto L100
	}
L89:
	;
	if v352 != 0 {
		goto L88
	} else {
		goto L93
	}
L90:
	;
	v342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	v352 = int32(base.Ui32(v342)>>(uint(int32(1))%32))&int32(5) | v342&int32(245)
	goto L89
L91:
	;
	goto L92
L92:
	;
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v352 = v350
	goto L89
L93:
	;
	if int32(0) <= v334 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v357 = F__ZN7SEL_ARG13store_min_keyEP8KEY_PARTPPhPjjb(m, v329, l2, v310, v312, int32(64), int32(1))
	mBase = m.M
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4))) = v357 + v358
	goto L88
L95:
	;
	goto L96
L96:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	v362 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 12, 4))) = v361<<(uint(v362)%32)&int32(10) | v361&int32(-6)
	v374 = F__ZN7SEL_ARG13store_max_keyEP8KEY_PARTPPhPjjb(m, v329, l2, v310, v327+int32(12), int32(64), v362)
	mBase = m.M
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4))) = v374 + v375
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4))) = int32(base.Ui32(v378)>>(uint(v362)%32))&int32(5) | v378&int32(-11)
	goto L88
L97:
	;
	m.G0 = v327 + int32(16)
	goto L87
L98:
	;
	if v405 != 0 {
		goto L97
	} else {
		goto L102
	}
L99:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v405 = v395<<(uint(int32(1))%32)&int32(10) | v395&int32(250)
	goto L98
L100:
	;
	goto L101
L101:
	;
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	v405 = v403
	goto L98
L102:
	;
	if int32(0) <= v334 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 48, 4)))
	v411 = F__ZN7SEL_ARG13store_max_keyEP8KEY_PARTPPhPjjb(m, v408, l2, v314, v316, int32(64), int32(0))
	mBase = m.M
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4))) = v411 + v412
	goto L97
L104:
	;
	goto L105
L105:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	v416 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 8, 4))) = int32(base.Ui32(v415)>>(uint(v416)%32))&int32(5) | v415&int32(-11)
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 48, 4)))
	v429 = F__ZN7SEL_ARG13store_min_keyEP8KEY_PARTPPhPjjb(m, v424, l2, v314, v327+int32(8), int32(64), int32(0))
	mBase = m.M
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4))) = v429 + v430
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = v433<<(uint(v416)%32)&int32(10) | v433&int32(-6)
	goto L97
L106:
	;
	v454 = base.I32_extend8_s(v451)
	if int32(0) <= v454 {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	goto L108
L108:
	;
	v462 = int32(1)
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	v483 = v451<<(uint(v462)%32)&int32(10) | v451&int32(250) | v469&int32(245) | int32(base.Ui32(v469)>>(uint(v462)%32))&int32(5)
	goto L62
L109:
	;
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	v459 = v457 | v454
	goto L111
L110:
	;
	v459 = v454
	goto L111
L111:
	;
	v483 = v459 & int32(255)
	goto L62
L112:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v492 = base.B2i32(v490 == v491)
	if v490 == v491 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v493 = v483 | int32(1)
	goto L115
L114:
	;
	v493 = v483 & int32(-130)
	goto L115
L115:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	if v494 == v495 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v601 = v493 | int32(2)
	goto L61
L117:
	;
	goto L118
L118:
	;
	v500 = v493 & int32(-131)
	if v500 != 0 {
		v601 = v500
		goto L61
	} else {
		goto L119
	}
L119:
	;
	v501 = int32(0)
	v502 = v490 - v491
	if v502 != v494-v495 {
		v601 = v501
		goto L61
	} else {
		goto L120
	}
L120:
	;
	v505 = int32(0)
	if v502 == v505 {
		v529 = v505
		goto L122
	} else {
		goto L123
	}
L121:
	;
	if v529 != 0 {
		v601 = v501
		goto L61
	} else {
		goto L130
	}
L122:
	;
	goto L121
L123:
	;
	v510 = v491
	v511 = v495
	v512 = v502
	goto L124
L124:
	;
	v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))))
	v517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 1))))
	if v516 == v517 {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	v529 = v516 - v517
	goto L122
L126:
	;
	v519 = int32(1)
	v524 = v512 - v519
	if v524 != 0 {
		v510 = v510 + v519
		v511 = v511 + v519
		v512 = v524
		goto L124
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	goto L125
L129:
	;
	v529 = v505
	goto L122
L130:
	;
	v532 = int32(32)
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 112, 4)))
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v538 = v534 + v535*int32(120)
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 0, 4)))
	if v539&int32(1) == int32(0) {
		v601 = v532
		goto L61
	} else {
		goto L131
	}
L131:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
	v545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 1))))
	if v544 != v545 {
		v601 = v532
		goto L61
	} else {
		goto L132
	}
L132:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 16, 4)))
	if v547-int32(1) != v544 {
		v601 = v532
		goto L61
	} else {
		goto L133
	}
L133:
	;
	v551 = int32(48)
	if v490 == v491 {
		v601 = v551
		goto L61
	} else {
		goto L134
	}
L134:
	;
	if v539&int32(64) == int32(0) {
		v601 = v551
		goto L61
	} else {
		goto L135
	}
L135:
	;
	v566 = l2 + int32(4)
	v570 = v491
	goto L136
L136:
	;
	v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566+int32(4))), 0, 1))))
	if v579 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	v601 = v551
	goto L61
L138:
	;
	v586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 2))))
	v589 = v586 + v570
	if base.Ui32(v589) < base.Ui32(v490) {
		v566 = v566 + int32(20)
		v570 = v589
		goto L136
	} else {
		goto L141
	}
L139:
	;
	v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 1))))
	if v582 == int32(0) {
		goto L138
	} else {
		goto L140
	}
L140:
	;
	v601 = int32(96)
	goto L61
L141:
	;
	goto L137
L142:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 20, 4)))
	v613 = F_alloc_root(m, v611, int32(24))
	mBase = m.M
	v614 = m.ExcPending
	if v614 != 0 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	if v613 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L144:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L8
	} else {
		goto L146
	}
L145:
	;
	goto L143
L146:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L147:
	;
	v743 = int32(1)
	goto L1
L148:
	;
	goto L149
L149:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v625 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v627 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))))
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 20, 4)))
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v632 = v631 - v630
	v635 = F_memdup_root(m, v629, v630, v632+int32(1))
	mBase = m.M
	v636 = m.ExcPending
	if v636 != 0 {
		goto L8
	} else {
		goto L150
	}
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 4))) = v635
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 20, 4)))
	v639 = v626 - v624
	v642 = F_memdup_root(m, v638, v624, v639+int32(1))
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L8
	} else {
		goto L151
	}
L151:
	;
	v649 = int32(1)
	if int64(0) <= v627 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v656 = (base.I32_wrap_i64(int64(-1)<<(uint(v627)%64))^int32(-1))<<(uint(v649)%32) | v649
	goto L154
L153:
	;
	v656 = int32(0)
	goto L154
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 20, 4))) = v656
	v663 = int32(1)
	if int64(0) <= v625 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v670 = (base.I32_wrap_i64(int64(-1)<<(uint(v625)%64))^int32(-1))<<(uint(v663)%32) | v663
	goto L157
L156:
	;
	v670 = int32(0)
	goto L157
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 16, 4))) = v670
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 12, 2))) = uint16(v601)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 10, 2))) = uint16(v639)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 8, 2))) = uint16(v632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 4, 4))) = v642
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v613
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v679 = v632 & int32(65535)
	if base.Ui32(v677) < base.Ui32(v679) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v679
	v682 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 10, 2))))
	v683 = v682
	v684 = v679
	goto L160
L159:
	;
	v683 = v639
	v684 = v677
	goto L160
L160:
	;
	v686 = v683 & int32(65535)
	if base.Ui32(v684) < base.Ui32(v686) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v686
	goto L163
L162:
	;
	goto L163
L163:
	;
	v689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 1))))
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if base.Ui32(v690) <= base.Ui32(v689) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v689 + int32(1)
	goto L166
L165:
	;
	goto L166
L166:
	;
	v699 = F_insert_dynamic(m, l1+int32(124), v22+int32(28))
	mBase = m.M
	v700 = m.ExcPending
	if v700 != 0 {
		goto L8
	} else {
		goto L167
	}
L167:
	;
	if v699 == int32(0) {
		goto L60
	} else {
		goto L168
	}
L168:
	;
	v743 = int32(1)
	goto L1
L169:
	;
	v727 = int32(32)
	goto L171
L170:
	;
	v727 = int32(28)
	goto L171
L171:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v727)), 0, 4)))
	if v729 == int32(18558896) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v743 = int32(0)
	goto L1
L173:
	;
	goto L174
L174:
	;
	v733 = F__Z14get_quick_keysP5PARAMP18QUICK_RANGE_SELECTP8KEY_PARTP7SEL_ARGPhjS7_j(m, l0, l1, l2, v729, l4, l5, l6, l7)
	mBase = m.M
	v734 = m.ExcPending
	if v734 != 0 {
		goto L8
	} else {
		goto L175
	}
L175:
	;
	v743 = v733
	goto L1
}
func F__Z14is_eits_usableP5Field(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v104 int32
	_ = v104
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v7 == v2 {
		v104 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v104
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 530, 1))))
	if v11 != int32(1) {
		v104 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v14 == int32(2040) {
		v104 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 240, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v19 == int32(255) {
		v104 = v2
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 660, 4)))
	if v26 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4)))
	if v27 != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	goto L10
L10:
	;
	v104 = int32(1)
	goto L1
L11:
	;
	if v91 != 0 {
		v104 = v2
		goto L1
	} else {
		goto L27
	}
L12:
	;
	v91 = v83
	goto L11
L13:
	;
	v31 = v2
	v32 = v2
	goto L16
L14:
	;
	goto L15
L15:
	;
	v54 = int32(0)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 348, 4)))
	if v55 == v54 {
		v91 = v54
		goto L11
	} else {
		goto L21
	}
L16:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v31)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 144, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32) int32)(m, l0, v37)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L5
	} else {
		goto L18
	}
L17:
	;
	goto L15
L18:
	;
	if v40 != 0 {
		v83 = int32(1)
		goto L12
	} else {
		goto L19
	}
L19:
	;
	v45 = v32 + int32(1)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 344, 4)))
	if base.Ui32(v45) < base.Ui32(v46) {
		v31 = v31 + int32(4)
		v32 = v45
		goto L16
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	v58 = int32(0)
	v62 = v58
	v63 = v58
	goto L22
L22:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v62)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 144, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32, int32) int32)(m, l0, v68)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L5
	} else {
		goto L24
	}
L23:
	;
	v83 = v71
	goto L12
L24:
	;
	if v71 != 0 {
		v83 = v71
		goto L12
	} else {
		goto L25
	}
L25:
	;
	v76 = v63 + int32(1)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 348, 4)))
	if base.Ui32(v76) < base.Ui32(v77) {
		v62 = v62 + int32(4)
		v63 = v76
		goto L22
	} else {
		goto L26
	}
L26:
	;
	goto L23
L27:
	;
	goto L10
}
func F__Z14join_read_key2P3THDP13st_join_tableP5TABLEP12st_table_ref(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v151 int64
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v193 int64
	_ = v193
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 404, 4)))
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l1 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if l1 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 544, 1))))
	v17 = v15
	goto L5
L4:
	;
	v17 = int32(1)
	goto L5
L5:
	;
	v18 = F__ZN7handler13ha_index_initEjb(m, v12, v14, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	if v18 == int32(0) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v24 = F__Z12report_errorP5TABLEi(m, l2, v18)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	return int32(1)
L10:
	;
	v43 = int32(1)
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 1))))
	if v44 != 0 {
		v52 = v43
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v31 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 668, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 264, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 704, 4)))
	m.T0[v39].(func(*base.Module, int32))(m, v37)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	goto L10
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = int32(0)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	if v57 != 0 {
		goto L21
	} else {
		goto L22
	}
L15:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v45 != 0 {
		v52 = v43
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v46 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	base.MemoryCopy(m, v47, v48, v46)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v52 = int32(0)
	goto L14
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v53
	v207 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v207)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 472, 4))) = int32(2)
	return int32(-1)
L21:
	;
	v63 = v56
	v64 = v57
	v68 = int32(1)
	goto L24
L22:
	;
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v53
	v108 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v108)
	if v52 != 0 {
		goto L38
	} else {
		goto L39
	}
L24:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	v80 = v68
	goto L26
L25:
	;
	goto L23
L26:
	;
	v83 = v80 << (uint(int32(1)) % 32)
	if v80&v70 != 0 {
		v80 = v83
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v85 = F__ZN9store_key4copyEP3THD(m, v64, l0)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L6
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	if v85&int32(1) != 0 {
		goto L20
	} else {
		goto L30
	}
L30:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	if v89&v80 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 1))))
	if v92 != 0 {
		goto L20
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	if v95 != 0 {
		v63 = v63 + int32(4)
		v64 = v95
		v68 = v83
		goto L24
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	goto L25
L36:
	;
	v199 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 506, 1))) = uint8(v199)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 472, 4)))
	if v203 != 0 {
		goto L66
	} else {
		goto L67
	}
L37:
	;
	if v140 != 0 {
		goto L36
	} else {
		goto L65
	}
L38:
	;
	if l1 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L39:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v113 = int32(0)
	if v112 == v113 {
		v137 = v113
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v137 != 0 {
		goto L38
	} else {
		goto L49
	}
L41:
	;
	goto L40
L42:
	;
	v118 = v110
	v119 = v111
	v120 = v112
	goto L43
L43:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	if v124 == v125 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v137 = v124 - v125
	goto L41
L45:
	;
	v127 = int32(1)
	v132 = v120 - v127
	if v132 != 0 {
		v118 = v118 + v127
		v119 = v119 + v127
		v120 = v132
		goto L43
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	goto L44
L48:
	;
	v137 = v113
	goto L41
L49:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 472, 4)))
	if v140&int32(37) == int32(0) {
		goto L37
	} else {
		goto L50
	}
L50:
	;
	goto L38
L51:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v167 != 0 {
		goto L56
	} else {
		goto L57
	}
L52:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 561, 1))))
	if v148 != int32(1) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 624, 8)))
	if v151 != int64(0) {
		goto L51
	} else {
		goto L54
	}
L54:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 360, 4)))
	m.T0[v157].(func(*base.Module, int32))(m, v155)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L6
	} else {
		goto L55
	}
L55:
	;
	v160 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))) = uint8(v160)
	goto L51
L56:
	;
	v169 = int32(1)
	v180 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v167-v169))%64))^int32(-1))<<(uint(v169)%32) | v169
	goto L58
L57:
	;
	v180 = int32(0)
	goto L58
L58:
	;
	v182 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v164, v165, v166, v180, int32(0))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L6
	} else {
		goto L59
	}
L59:
	;
	if v182 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	switch v182 - int32(120) {
	case 0, 17:
		goto L36
	default:
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 64, 8))) = int64(1)
	v191 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))) = uint8(v191)
	goto L36
L63:
	;
	v186 = F__Z12report_errorP5TABLEi(m, l2, v182)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L6
	} else {
		goto L64
	}
L64:
	;
	return v186
L65:
	;
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 64, 8))) = v193 + int64(1)
	goto L36
L66:
	;
	v204 = int32(-1)
	goto L68
L67:
	;
	v204 = v199
	goto L68
L68:
	;
	return v204
}
func F__Z14next_thread_idv(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int64
	_ = v6
	var v8 int64
	_ = v8
	var v15 int32
	_ = v15
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	v3 = F___pthread_mutex_lock(m, int32(27404492))
	mBase = m.M
	v4 = int32(27396184)
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396184, 0, 8)))
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18548088, 0, 8)))
	if v6 == v8-int64(1) {
		F__ZL27recalculate_thread_id_rangePyS_(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int64(0)
		} else {
			v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396184, 0, 8)))
			v18 = v17
			v20 = v18 + int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396184, 0, 8))) = v20
			v23 = F___pthread_mutex_unlock(m, int32(27404492))
			mBase = m.M
			return v20
		}
	} else {
		v18 = v6
		v20 = v18 + int64(1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396184, 0, 8))) = v20
		v23 = F___pthread_mutex_unlock(m, int32(27404492))
		mBase = m.M
		return v20
	}
}
func F__Z14os_file_statusPKcPbP14os_file_type_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	v6 = m.G0
	v8 = v6 - int32(144)
	m.G0 = v8
	v10 = F_stat(m, l0, v8)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(base.B2i32(v10 == int32(0)))
		if v10 != 0 {
			v18 = m.G1
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			switch v19 - int32(44) {
			case 0, 10:
				v51 = int32(1)
				m.G0 = v8 + int32(144)
				return v51
			default:
				if v19 == int32(37) {
					v51 = int32(1)
					m.G0 = v8 + int32(144)
					return v51
				} else {
					v24 = int32(0)
					v28 = F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m, l0, int32(8456298), v24, v24)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						v51 = v24
						m.G0 = v8 + int32(144)
						return v51
					}
				}
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
			v32 = v30 & int32(57344)
			if v32 != int32(40960) {
				if v32 == int32(32768) {
					v43 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v43
					v51 = v43
				} else {
					if v32 != int32(16384) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
					}
					v51 = int32(1)
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(3)
				v51 = int32(1)
			}
			m.G0 = v8 + int32(144)
			return v51
		}
	}
}
func F__Z14row_lock_tableP14row_prebuilt_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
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
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1428, 4))) = int32(8581542)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v34 = v14
	goto L3
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v16 = F__Z15sel_node_createP16mem_block_info_t(m, v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(56))), 0, 4)))
	goto L8
L4:
	;
	return int32(0)
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v22 = F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t(m, v16, v20, v21, l0)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v24 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4))) = v24
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 44, 4))) = v24
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v34 = v32
	goto L3
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1428, 4))) = int32(8951523)
	m.G0 = v9 + int32(16)
	return v65
L8:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 52, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 4))) = v37
	F__Z31trx_start_if_not_started_xa_lowP5trx_tb(m, v11, int32(0))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L4
	} else {
		goto L10
	}
L9:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v65 = v64
	goto L7
L10:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v53 = F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t(m, v50, int32(0), v52, v37)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1496, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v53
	if v53 == int32(0) {
		v65 = int32(0)
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v62 = F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy(m, v9+int32(12), v11, v37, int32(0))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	if v62 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	goto L9
}
func F__Z14search_keywordP3THDP5TABLEP13st_find_fieldP10SQL_SELECTPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(96)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v6
	goto L2
L1:
	;
	goto L25
L2:
	;
	v16 = int32(0)
	v20 = F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m, v10, l0, l1, l3, v16, int32(1), v16, v16)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v86 = v28
	goto L1
L4:
	;
	v65 = int32(m.ExcTag)
	v66 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	goto L19
L5:
	;
	if v20 != 0 {
		v86 = v6
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v28 = v6
	goto L7
L7:
	;
	goto L10
L8:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v10)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L4
	} else {
		goto L18
	}
L9:
	;
	goto L8
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v10)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L4
	} else {
		goto L12
	}
L11:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 116, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32) int64)(m, v48)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L4
	} else {
		goto L17
	}
L12:
	;
	if v39 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	if base.Ui32(int32(1)) < base.Ui32(v28) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 172, 4)))
	v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, v41)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	if v44 == int32(0) {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = uint32(v51)
	v28 = v28 + int32(1)
	goto L7
L18:
	;
	goto L3
L19:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v10)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	{
		m.ExcTag = uint32(v65)
		m.ExcVals[0] = uint64(v66)
		m.ExcPending = 1
	}
	goto L23
L21:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	return int32(0)
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	F__Z15end_read_recordP11READ_RECORD(m, v10)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	m.G0 = v10 + int32(96)
	return v86
L27:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L23
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z14set_part_stateP10Alter_infoP14partition_info15partition_state(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int64
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v119 int32
	_ = v119
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	v4 = int32(0)
	v16 = m.G0
	v17 = int32(16)
	v18 = v16 - v17
	m.G0 = v18
	v21 = l1 + v17
	v28 = v4
	v31 = v21
	v32 = v4
	goto L1
L1:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 113, 1))))
	if v39&int32(1) == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v134 = int32(0)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v119 == v135 {
		v168 = v134
		goto L23
	} else {
		goto L24
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 84, 4))) = v128
	v131 = v32 + int32(1)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	if base.Ui32(v131) < base.Ui32(v132) {
		v28 = v119
		v31 = v37
		v32 = v131
		goto L1
	} else {
		goto L22
	}
L4:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v44
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v44 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v119 = v28 + int32(1)
	v128 = l2
	goto L3
L7:
	;
	v51 = v48
	goto L9
L8:
	;
	v51 = v18 + int32(4)
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v51
	v61 = int32(1)
	v68 = v18 + int32(4)
	goto L10
L10:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	if v72 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v86 != 0 {
		v119 = v28
		v128 = int32(0)
		goto L3
	} else {
		goto L21
	}
L12:
	;
	v73 = F_strlen(m, v72)
	mBase = m.M
	v75 = v73
	goto L14
L13:
	;
	v75 = int32(0)
	goto L14
L14:
	;
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 8)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v77), base.I32_wrap_i64(int64(base.Ui64(v77)>>(uint(int64(32))%64))), v72, v75, int32(0))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	if v86 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if base.Ui32(v61) < base.Ui32(v44) {
		v61 = v61 + int32(1)
		v68 = v71
		goto L10
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	goto L11
L20:
	;
	goto L19
L21:
	;
	goto L6
L22:
	;
	goto L2
L23:
	;
	m.G0 = v18 + int32(16)
	return v168
L24:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 113, 1))))
	if v137&int32(1) != 0 {
		v168 = v134
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v146 = int32(0)
	v149 = v21
	goto L26
L26:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 84, 4))) = int32(0)
	v160 = int32(1)
	v162 = v146 + v160
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	if base.Ui32(v162) < base.Ui32(v163) {
		v146 = v162
		v149 = v156
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v168 = v160
	goto L23
L28:
	;
	goto L27
}
func F__Z14thd_attach_thdP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v87 int64
	_ = v87
	var v91 int64
	_ = v91
	var v95 int64
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int64
	_ = v175
	v5 = m.G1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(368))), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v10 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(368))), 0, 4))) = v9
	v14 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(372))), 0, 4))) = l0
	v18 = m.G1
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(368))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4))) = v21
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10320, 8)))
	if v26 == int64(0) {
		v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 128, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10320, 8))) = v29
		v33 = v25
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 128, 8))) = v26
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
		v33 = v32
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10328, 4))) = int32(0)
	v36 = m.G1
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10308, 4))) = v39
	v42 = l0 + int32(5428)
	v44 = v33 + int32(108)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
	v47 = int32(0)
	v55 = m.G0
	v56 = int32(48)
	v57 = v55 - v56
	m.G0 = v57
	v59 = F___pthread_self_internal(m)
	mBase = m.M
	v60 = m.G0
	v62 = v60 - v56
	v64 = v62 + int32(16)
	v65 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8))) = v65
	v68 = v62 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8))) = v65
	v72 = v62 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8))) = v65
	v76 = v62 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v47
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 8))) = v65
	v82 = v57 + int32(4)
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8))) = v83
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(12))), 0, 8))) = v87
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(20))), 0, 8))) = v91
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(28))), 0, 8))) = v95
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(36))), 0, 4))) = v99
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4))) = base.B2i32(int32(2) < v101)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v105
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 48, 4)))
	v110 = base.B2i32(v108 == v47)
	if v108 == v47 {
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4))) = v108
		v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 52, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v112
	}
	if v108 == v47 {
		v147 = v57 + int32(44)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v147
		v150 = v46 + int32(-8192)
		if base.Ui32(v150) <= base.Ui32(v46) {
			v153 = v150
		} else {
			v153 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v147 - v153
	} else {
		v122 = v57 + int32(4)
		v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
		if v123 == int32(0) {
			v132 = int32(28)
		} else {
			v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(40))), 0, 4))) = v126
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(44))), 0, 4))) = v123 - v126
			v132 = int32(0)
		}
		if v132 == int32(0) {
			v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 44, 4)))
			v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v135 + v136
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v135
			if v135 == int32(0) {
				v147 = v57 + int32(44)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v147
				v150 = v46 + int32(-8192)
				if base.Ui32(v150) <= base.Ui32(v46) {
					v153 = v150
				} else {
					v153 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v147 - v153
			} else {
			}
		} else {
			v147 = v57 + int32(44)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v147
			v150 = v46 + int32(-8192)
			if base.Ui32(v150) <= base.Ui32(v46) {
				v153 = v150
			} else {
				v153 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v147 - v153
		}
	}
	m.G0 = v57 + int32(48)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	if v164 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4))) = l0
	} else {
	}
	v167 = l0 + int32(5192)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	if v168 == int32(0) {
		v171 = F__my_thread_var(m)
		mBase = m.M
		v172 = v171
	} else {
		v172 = v168
	}
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = v173
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 120, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 8))) = v175
	return v8
}
func F__Z14ut_fold_binaryPKhm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v225 int32
	_ = v225
	v7 = l1 & int32(-8)
	if v7 == int32(0) {
		v115 = l0
		v117 = int32(0)
	} else {
		v13 = l0
		v15 = int32(0)
		for {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
			v20 = int32(8)
			v22 = int32(-1804972288)
			v25 = int32(1463735687)
			v27 = (v15^v18)<<(uint(v20)%32) ^ v22 + v15 ^ v25 + v18
			v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(1))), 0, 1))))
			v39 = (v27^v30)<<(uint(v20)%32) ^ v22 + v27 ^ v25 + v30
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(2))), 0, 1))))
			v51 = (v39^v42)<<(uint(v20)%32) ^ v22 + v39 ^ v25 + v42
			v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(3))), 0, 1))))
			v63 = (v51^v54)<<(uint(v20)%32) ^ v22 + v51 ^ v25 + v54
			v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(4))), 0, 1))))
			v75 = (v63^v66)<<(uint(v20)%32) ^ v22 + v63 ^ v25 + v66
			v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(5))), 0, 1))))
			v87 = (v75^v78)<<(uint(v20)%32) ^ v22 + v75 ^ v25 + v78
			v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(6))), 0, 1))))
			v99 = (v87^v90)<<(uint(v20)%32) ^ v22 + v87 ^ v25 + v90
			v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(7))), 0, 1))))
			v111 = (v99^v102)<<(uint(v20)%32) ^ v22 + v99 ^ v25 + v102
			v113 = v13 + v20
			if base.Ui32(v113) < base.Ui32(l0+v7) {
				v13 = v113
				v15 = v111
				continue
			} else {
				break
			}
			break
		}
		v115 = v113
		v117 = v111
	}
	switch l1&int32(7) - int32(1) {
	case 0:
		v211 = v115
		v212 = v117
		v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
		v225 = (v212^v214)<<(uint(int32(8))%32) ^ int32(-1804972288) + v212 ^ int32(1463735687) + v214
	case 1:
		v196 = v115
		v197 = v117
		v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
		v211 = v196 + int32(1)
		v212 = (v197^v199)<<(uint(int32(8))%32) ^ int32(-1804972288) + v197 ^ int32(1463735687) + v199
		v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
		v225 = (v212^v214)<<(uint(int32(8))%32) ^ int32(-1804972288) + v212 ^ int32(1463735687) + v214
	case 2:
		v181 = v115
		v182 = v117
		v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
		v196 = v181 + int32(1)
		v197 = (v182^v184)<<(uint(int32(8))%32) ^ int32(-1804972288) + v182 ^ int32(1463735687) + v184
		v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
		v211 = v196 + int32(1)
		v212 = (v197^v199)<<(uint(int32(8))%32) ^ int32(-1804972288) + v197 ^ int32(1463735687) + v199
		v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
		v225 = (v212^v214)<<(uint(int32(8))%32) ^ int32(-1804972288) + v212 ^ int32(1463735687) + v214
	case 3:
		v166 = v115
		v167 = v117
		v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
		v181 = v166 + int32(1)
		v182 = (v167^v169)<<(uint(int32(8))%32) ^ int32(-1804972288) + v167 ^ int32(1463735687) + v169
		v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
		v196 = v181 + int32(1)
		v197 = (v182^v184)<<(uint(int32(8))%32) ^ int32(-1804972288) + v182 ^ int32(1463735687) + v184
		v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
		v211 = v196 + int32(1)
		v212 = (v197^v199)<<(uint(int32(8))%32) ^ int32(-1804972288) + v197 ^ int32(1463735687) + v199
		v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
		v225 = (v212^v214)<<(uint(int32(8))%32) ^ int32(-1804972288) + v212 ^ int32(1463735687) + v214
	case 4:
		v151 = v115
		v152 = v117
		v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
		v166 = v151 + int32(1)
		v167 = (v152^v154)<<(uint(int32(8))%32) ^ int32(-1804972288) + v152 ^ int32(1463735687) + v154
		v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
		v181 = v166 + int32(1)
		v182 = (v167^v169)<<(uint(int32(8))%32) ^ int32(-1804972288) + v167 ^ int32(1463735687) + v169
		v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
		v196 = v181 + int32(1)
		v197 = (v182^v184)<<(uint(int32(8))%32) ^ int32(-1804972288) + v182 ^ int32(1463735687) + v184
		v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
		v211 = v196 + int32(1)
		v212 = (v197^v199)<<(uint(int32(8))%32) ^ int32(-1804972288) + v197 ^ int32(1463735687) + v199
		v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
		v225 = (v212^v214)<<(uint(int32(8))%32) ^ int32(-1804972288) + v212 ^ int32(1463735687) + v214
	case 5:
		v136 = v115
		v137 = v117
		v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
		v151 = v136 + int32(1)
		v152 = (v137^v139)<<(uint(int32(8))%32) ^ int32(-1804972288) + v137 ^ int32(1463735687) + v139
		v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
		v166 = v151 + int32(1)
		v167 = (v152^v154)<<(uint(int32(8))%32) ^ int32(-1804972288) + v152 ^ int32(1463735687) + v154
		v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
		v181 = v166 + int32(1)
		v182 = (v167^v169)<<(uint(int32(8))%32) ^ int32(-1804972288) + v167 ^ int32(1463735687) + v169
		v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
		v196 = v181 + int32(1)
		v197 = (v182^v184)<<(uint(int32(8))%32) ^ int32(-1804972288) + v182 ^ int32(1463735687) + v184
		v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
		v211 = v196 + int32(1)
		v212 = (v197^v199)<<(uint(int32(8))%32) ^ int32(-1804972288) + v197 ^ int32(1463735687) + v199
		v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
		v225 = (v212^v214)<<(uint(int32(8))%32) ^ int32(-1804972288) + v212 ^ int32(1463735687) + v214
	case 6:
		v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
		v136 = v115 + int32(1)
		v137 = (v117^v124)<<(uint(int32(8))%32) ^ int32(-1804972288) + v117 ^ int32(1463735687) + v124
		v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
		v151 = v136 + int32(1)
		v152 = (v137^v139)<<(uint(int32(8))%32) ^ int32(-1804972288) + v137 ^ int32(1463735687) + v139
		v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
		v166 = v151 + int32(1)
		v167 = (v152^v154)<<(uint(int32(8))%32) ^ int32(-1804972288) + v152 ^ int32(1463735687) + v154
		v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
		v181 = v166 + int32(1)
		v182 = (v167^v169)<<(uint(int32(8))%32) ^ int32(-1804972288) + v167 ^ int32(1463735687) + v169
		v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
		v196 = v181 + int32(1)
		v197 = (v182^v184)<<(uint(int32(8))%32) ^ int32(-1804972288) + v182 ^ int32(1463735687) + v184
		v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
		v211 = v196 + int32(1)
		v212 = (v197^v199)<<(uint(int32(8))%32) ^ int32(-1804972288) + v197 ^ int32(1463735687) + v199
		v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
		v225 = (v212^v214)<<(uint(int32(8))%32) ^ int32(-1804972288) + v212 ^ int32(1463735687) + v214
	default:
		v225 = v117
	}
	return v225
}

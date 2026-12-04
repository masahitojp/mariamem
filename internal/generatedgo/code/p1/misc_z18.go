package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z18check_if_log_tablePK10TABLE_LIST(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int64
	_ = v8
	var v10 int64
	_ = v10
	var v13 int64
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int64
	_ = v50
	var v52 int64
	_ = v52
	var v55 int64
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	v3 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
	v10 = int64(32)
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 108, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v6, base.I32_wrap_i64(v8), base.I32_wrap_i64(int64(base.Ui64(v8)>>(uint(v10)%64))), base.I32_wrap_i64(v13), base.I32_wrap_i64(int64(base.Ui64(v13)>>(uint(v10)%64))), v3)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		if v21 != 0 {
			v68 = v3
			return v68
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
			v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632640, 0, 8)))
			v30 = int64(32)
			v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
			v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v26, base.I32_wrap_i64(v28), base.I32_wrap_i64(int64(base.Ui64(v28)>>(uint(v30)%64))), base.I32_wrap_i64(v33), base.I32_wrap_i64(int64(base.Ui64(v33)>>(uint(v30)%64))), int32(0))
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				if v41 == int32(0) {
					return int32(2)
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
					v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632648, 0, 8)))
					v52 = int64(32)
					v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 108, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
					v63 = m.T0[v62].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v48, base.I32_wrap_i64(v50), base.I32_wrap_i64(int64(base.Ui64(v50)>>(uint(v52)%64))), base.I32_wrap_i64(v55), base.I32_wrap_i64(int64(base.Ui64(v55)>>(uint(v52)%64))), int32(0))
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						if v63 != 0 {
							v68 = v3
						} else {
							v68 = int32(1)
						}
						return v68
					}
				}
			}
		}
	}
}
func F__Z18check_if_log_tablePK10TABLE_LISTbPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v55 int64
	_ = v55
	var v58 int64
	_ = v58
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
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632632, 0, 8)))
	v17 = int64(32)
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v13, base.I32_wrap_i64(v15), base.I32_wrap_i64(int64(base.Ui64(v15)>>(uint(v17)%64))), base.I32_wrap_i64(v20), base.I32_wrap_i64(int64(base.Ui64(v20)>>(uint(v17)%64))), v5)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		if v28 != 0 {
			v110 = v5
			m.G0 = v10 + int32(16)
			return v110
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632640, 0, 8)))
			v37 = int64(32)
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 108, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
			v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v33, base.I32_wrap_i64(v35), base.I32_wrap_i64(int64(base.Ui64(v35)>>(uint(v37)%64))), base.I32_wrap_i64(v40), base.I32_wrap_i64(int64(base.Ui64(v40)>>(uint(v37)%64))), int32(0))
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return int32(0)
			} else {
				if v48 != 0 {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
					v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632648, 0, 8)))
					v55 = int64(32)
					v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 108, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
					v66 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v51, base.I32_wrap_i64(v53), base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(v55)%64))), base.I32_wrap_i64(v58), base.I32_wrap_i64(int64(base.Ui64(v58)>>(uint(v55)%64))), int32(0))
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						if v66 != 0 {
							v110 = v5
							m.G0 = v10 + int32(16)
							return v110
						} else {
							v68 = int32(1)
							if l1 == int32(0) {
								v100 = v68
								if l2 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l2
									F_my_error(m, int32(1580), int32(0), v10)
									mBase = m.M
									v107 = m.ExcPending
									if v107 != 0 {
										return int32(0)
									} else {
										v110 = v100
										m.G0 = v10 + int32(16)
										return v110
									}
								} else {
									v110 = v100
									m.G0 = v10 + int32(16)
									return v110
								}
							} else {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466620, 0, 4)))
								if v72 == int32(0) {
									v110 = v5
									m.G0 = v10 + int32(16)
									return v110
								} else {
									v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27403508, 0, 1))))
									if v76 == int32(0) {
										v110 = v5
										m.G0 = v10 + int32(16)
										return v110
									} else {
										v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397824, 0, 1))))
										if v80&int32(4) != 0 {
											v100 = v68
											if l2 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l2
												F_my_error(m, int32(1580), int32(0), v10)
												mBase = m.M
												v107 = m.ExcPending
												if v107 != 0 {
													return int32(0)
												} else {
													v110 = v100
													m.G0 = v10 + int32(16)
													return v110
												}
											} else {
												v110 = v100
												m.G0 = v10 + int32(16)
												return v110
											}
										} else {
											v110 = v5
											m.G0 = v10 + int32(16)
											return v110
										}
									}
								}
							}
						}
					}
				} else {
					v83 = int32(2)
					if l1 == int32(0) {
						v100 = v83
						if l2 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l2
							F_my_error(m, int32(1580), int32(0), v10)
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
								return int32(0)
							} else {
								v110 = v100
								m.G0 = v10 + int32(16)
								return v110
							}
						} else {
							v110 = v100
							m.G0 = v10 + int32(16)
							return v110
						}
					} else {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466620, 0, 4)))
						if v87 == int32(0) {
							v110 = v5
							m.G0 = v10 + int32(16)
							return v110
						} else {
							v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397812, 0, 1))))
							if v91 == int32(0) {
								v110 = v5
								m.G0 = v10 + int32(16)
								return v110
							} else {
								v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397824, 0, 1))))
								if v95&int32(4) == int32(0) {
									v110 = v5
									m.G0 = v10 + int32(16)
									return v110
								} else {
									v100 = v83
									if l2 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l2
										F_my_error(m, int32(1580), int32(0), v10)
										mBase = m.M
										v107 = m.ExcPending
										if v107 != 0 {
											return int32(0)
										} else {
											v110 = v100
											m.G0 = v10 + int32(16)
											return v110
										}
									} else {
										v110 = v100
										m.G0 = v10 + int32(16)
										return v110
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
func F__Z18innodb_binlog_initmPKcP7st_hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int64
	_ = v61
	var v67 int32
	_ = v67
	var v111 int64
	_ = v111
	var v116 int64
	_ = v116
	var v118 int64
	_ = v118
	var v119 int64
	_ = v119
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v167 int64
	_ = v167
	var v170 int32
	_ = v170
	var v172 int64
	_ = v172
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int64
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int64
	_ = v189
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v211 int64
	_ = v211
	var v212 int64
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int64
	_ = v215
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v247 int32
	_ = v247
	var v248 int64
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int64
	_ = v254
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int64
	_ = v267
	var v269 int32
	_ = v269
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	var v295 int64
	_ = v295
	var v296 int64
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v331 int32
	_ = v331
	var v333 int64
	_ = v333
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v361 int32
	_ = v361
	var v363 int64
	_ = v363
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v381 int64
	_ = v381
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v395 int64
	_ = v395
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v408 int64
	_ = v408
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v422 int64
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v457 int64
	_ = v457
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v482 int64
	_ = v482
	var v485 int32
	_ = v485
	var v486 int64
	_ = v486
	var v488 int64
	_ = v488
	var v491 int64
	_ = v491
	var v493 int32
	_ = v493
	var v495 int64
	_ = v495
	var v497 int64
	_ = v497
	var v499, v499__h uint64
	_, _ = v499, v499__h
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v526 int64
	_ = v526
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v546 int64
	_ = v546
	var v550 int32
	_ = v550
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v565 int64
	_ = v565
	var v570 int32
	_ = v570
	var v577 int64
	_ = v577
	var v593 int32
	_ = v593
	var v595 int64
	_ = v595
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v609 int32
	_ = v609
	var v616 int64
	_ = v616
	var v632 int32
	_ = v632
	var v636 int32
	_ = v636
	var v639 int64
	_ = v639
	var v641 int64
	_ = v641
	var v644 int64
	_ = v644
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v661, v661__h uint64
	_, _ = v661, v661__h
	var v664 int32
	_ = v664
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v815 int64
	_ = v815
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v855 int32
	_ = v855
	var v877 int32
	_ = v877
	var v878 int64
	_ = v878
	var v881 int32
	_ = v881
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v894 int32
	_ = v894
	var v911 int32
	_ = v911
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v930 int32
	_ = v930
	var v955 int32
	_ = v955
	var v956 int64
	_ = v956
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v983 int32
	_ = v983
	var v984 int64
	_ = v984
	var v988 int32
	_ = v988
	var v992 int32
	_ = v992
	var v996 int32
	_ = v996
	var v1000 int32
	_ = v1000
	var v1003 int64
	_ = v1003
	var v1005 int32
	_ = v1005
	var v1010 int32
	_ = v1010
	var v1016 int32
	_ = v1016
	var v1020 int32
	_ = v1020
	var v1023 int32
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1040 int32
	_ = v1040
	var v1042 int64
	_ = v1042
	var v1044 int64
	_ = v1044
	var v1046, v1046__h uint64
	_, _ = v1046, v1046__h
	var v1049 int32
	_ = v1049
	var v1062 int32
	_ = v1062
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1080 int32
	_ = v1080
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1113 int32
	_ = v1113
	var v1116 int32
	_ = v1116
	var v1121 int64
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1125 int32
	_ = v1125
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1153 int32
	_ = v1153
	var v1154 int64
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1163 int32
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1172 int64
	_ = v1172
	var v1175 int32
	_ = v1175
	var v1193 int32
	_ = v1193
	var v1203 int64
	_ = v1203
	var v1207 int64
	_ = v1207
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1219 int32
	_ = v1219
	var v1220 int64
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1229 int32
	_ = v1229
	var v1231 int32
	_ = v1231
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1238 int64
	_ = v1238
	var v1241 int32
	_ = v1241
	var v1259 int32
	_ = v1259
	var v1269 int64
	_ = v1269
	var v1273 int64
	_ = v1273
	var v1275 int32
	_ = v1275
	var v1276 int32
	_ = v1276
	var v1285 int32
	_ = v1285
	var v1286 int64
	_ = v1286
	var v1287 int32
	_ = v1287
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1295 int32
	_ = v1295
	var v1297 int32
	_ = v1297
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1304 int64
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1325 int32
	_ = v1325
	var v1335 int64
	_ = v1335
	var v1339 int64
	_ = v1339
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1351 int32
	_ = v1351
	var v1352 int64
	_ = v1352
	var v1353 int32
	_ = v1353
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1361 int32
	_ = v1361
	var v1363 int32
	_ = v1363
	var v1366 int32
	_ = v1366
	var v1367 int32
	_ = v1367
	var v1370 int64
	_ = v1370
	var v1373 int32
	_ = v1373
	var v1391 int32
	_ = v1391
	var v1401 int64
	_ = v1401
	var v1405 int64
	_ = v1405
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1417 int32
	_ = v1417
	var v1418 int64
	_ = v1418
	var v1419 int32
	_ = v1419
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1427 int32
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1432 int32
	_ = v1432
	var v1433 int32
	_ = v1433
	var v1436 int64
	_ = v1436
	var v1439 int32
	_ = v1439
	var v1457 int32
	_ = v1457
	var v1467 int64
	_ = v1467
	var v1471 int32
	_ = v1471
	var v1474 int32
	_ = v1474
	var v1483 int32
	_ = v1483
	var v1484 int64
	_ = v1484
	var v1486 int32
	_ = v1486
	var v1487 int32
	_ = v1487
	var v1523 int32
	_ = v1523
	var v1524 int32
	_ = v1524
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1527 int32
	_ = v1527
	var v1528 int32
	_ = v1528
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1539 int32
	_ = v1539
	var v1540 int64
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1544 int32
	_ = v1544
	var v1559 int32
	_ = v1559
	var v1565 int32
	_ = v1565
	var v1566 int32
	_ = v1566
	var v1568 int32
	_ = v1568
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1581 int32
	_ = v1581
	var v1591 int32
	_ = v1591
	var v1614 int32
	_ = v1614
	var v1615 int32
	_ = v1615
	var v1616 int32
	_ = v1616
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1619 int32
	_ = v1619
	var v1627 int32
	_ = v1627
	var v1628 int32
	_ = v1628
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1643 int32
	_ = v1643
	var v1644 int32
	_ = v1644
	var v1647 int32
	_ = v1647
	var v1670 int32
	_ = v1670
	var v1671 int64
	_ = v1671
	var v1677 int32
	_ = v1677
	var v1681 int32
	_ = v1681
	var v1684 int64
	_ = v1684
	var v1687 int32
	_ = v1687
	var v1704 int32
	_ = v1704
	var v1708 int32
	_ = v1708
	var v1711 int64
	_ = v1711
	var v1714 int32
	_ = v1714
	var v1718 int32
	_ = v1718
	var v1722 int32
	_ = v1722
	var v1725 int64
	_ = v1725
	var v1728 int32
	_ = v1728
	var v1751 int32
	_ = v1751
	var v1752 int32
	_ = v1752
	var v1758 int32
	_ = v1758
	var v1759 int32
	_ = v1759
	var v1761 int32
	_ = v1761
	var v1783 int32
	_ = v1783
	var v1785 int32
	_ = v1785
	var v1789 int32
	_ = v1789
	var v1790 int32
	_ = v1790
	var v1791 int32
	_ = v1791
	var v1794 int64
	_ = v1794
	var v1797 int32
	_ = v1797
	var v1799 int64
	_ = v1799
	var v1802 int32
	_ = v1802
	var v1803 int32
	_ = v1803
	var v1809 int32
	_ = v1809
	var v1812 int32
	_ = v1812
	var v1815 int64
	_ = v1815
	var v1816 int64
	_ = v1816
	var v1817 int64
	_ = v1817
	var v1818 int64
	_ = v1818
	var v1819 int64
	_ = v1819
	var v1820 int32
	_ = v1820
	var v1821 int32
	_ = v1821
	var v1828 int32
	_ = v1828
	var v1829 int32
	_ = v1829
	var v1830 int32
	_ = v1830
	var v1834 int32
	_ = v1834
	var v1835 int32
	_ = v1835
	var v1880 int32
	_ = v1880
	var v1882 int32
	_ = v1882
	var v1884 int32
	_ = v1884
	v22 = m.G0
	v24 = v22 - int32(1792)
	m.G0 = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 264, 8))) = int64(-1)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	v31 = int32(base.Ui32(l0) >> (uint(v30) % 32))
	if base.Ui32(v31) <= base.Ui32(int32(3)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 256, 8))) = int64(4) << (uint(base.I64_extend_i32_u(v30)) % 64)
	F__Z17sql_print_warningPKcz(m, int32(8426077), v24+int32(256))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v46 = v31
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614408, 0, 4))) = v46
	v48 = int32(8863664)
	if l1 == int32(0) {
		v59 = v48
		goto L12
	} else {
		goto L13
	}
L4:
	;
	return int32(0)
L5:
	;
	v46 = int32(4)
	goto L3
L6:
	;
	m.G0 = v24 + int32(1792)
	return v1884
L7:
	;
	if v160 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L8:
	;
	F__ZL28start_binlog_prealloc_threadv(m)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L4
	} else {
		goto L83
	}
L9:
	;
	if v160 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L10:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8870761), int32(8704550), int32(1566))
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L4
	} else {
		goto L78
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4))) = l1
	F__Z15sql_print_errorPKcz(m, int32(8599300), v24+int32(240))
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L4
	} else {
		goto L77
	}
L12:
	;
	v61 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589520, 0, 8))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614412, 0, 4))) = v59
	v67 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589568), int32(0), 8))), uint64(v61))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589536), int32(0), 8))), uint64(v61))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589576), int32(0), 8))), uint64(v61))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589544), int32(0), 8))), uint64(v61))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589584), int32(0), 8))), uint64(v61))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589552), int32(0), 8))), uint64(v61))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589592), int32(0), 8))), uint64(v61))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589560), int32(0), 8))), uint64(v61))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614616, 0, 8))) = v61
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589528, 0, 8))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614600, 0, 4))) = v67
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8))), uint64(v61))
	v111 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589728), int32(0), 8))), uint64(v111))
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614424, 0, 8)))
	v118 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4))))
	v119 = int64(base.Ui64(v116) >> (uint(v118) % 64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589344, 0, 8))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614420, 0, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614416, 0, 4))) = v67
	if v116 != v119<<(uint(v118)%64) {
		goto L10
	} else {
		goto L16
	}
L13:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v51 == int32(0) {
		v59 = v48
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v54 = F_strlen(m, l1)
	mBase = m.M
	if base.Ui32(v54-int32(3967)) <= base.Ui32(int32(-4002)) {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v59 = l1
	goto L12
L16:
	;
	F__ZN21rpl_binlog_state_base12reset_nolockEv(m, int32(27614432))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L4
	} else {
		goto L17
	}
L17:
	;
	F__ZN21rpl_binlog_state_base12reset_nolockEv(m, int32(27614500))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L4
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614608, 0, 4))) = int32(2)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614412, 0, 4)))
	v147 = F__ZL16scan_for_binlogsPKcP13found_binlogsb(m, v143, v24+int32(1688), int32(0))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L4
	} else {
		goto L20
	}
L19:
	;
	v425 = int32(27589428)
	v426 = F___pthread_mutex_lock(m, v425)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = int64(0)
	v431 = F___pthread_mutex_unlock(m, v425)
	mBase = m.M
	goto L8
L20:
	;
	if v147 <= int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if v147 == int32(0) {
		goto L19
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v156 = F___wrap_posix_memalign(m, v24+int32(1776), v139, v139)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L4
	} else {
		goto L26
	}
L24:
	;
	v1884 = int32(1)
	goto L6
L25:
	;
	goto L32
L26:
	;
	if v156 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1776, 4)))
	if v160 != 0 {
		goto L25
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v1884 = int32(1)
	goto L6
L30:
	;
	goto L29
L31:
	;
	if v160 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L32:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1724, 4)))
	if int32(0) < v163 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v394 = int32(m.ExcTag)
	v395 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	if v160 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L35:
	;
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1704, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614616, 0, 8))) = v167
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1720, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614600, 0, 4))) = v170
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1688, 8)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1712, 4)))
	v180 = F__ZL18find_pos_in_binlogymPhPjS0_P18binlog_header_data(m, v172, v173, v160, v24+int32(284), v24+int32(276), v24+int32(288))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L34
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v363 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614616, 0, 8))) = v363
	v367 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589728), int32(0), 8))), uint64(v363))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614600, 0, 4))) = v367
	v372 = int32(27589428)
	v373 = F___pthread_mutex_lock(m, v372)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = v363
	v378 = F___pthread_mutex_unlock(m, v372)
	mBase = m.M
	v381 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614424, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589344, 0, 8))) = v381
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 224, 8))) = v363
	F__Z21sql_print_informationPKcz(m, int32(8830319), v24+int32(224))
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L34
	} else {
		goto L68
	}
L38:
	;
	if v180 < int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v184 = int64(-1)
	v186 = F__Z23ibb_record_in_file_hashyyyP7LF_PINS(m, v172, v184, v184)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L34
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	if v180 != 0 {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	if v186 != 0 {
		goto L31
	} else {
		goto L43
	}
L43:
	;
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614424, 0, 8)))
	v191 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8))), uint64(v172))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589728), int32(0), 8))), uint64(v172))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589344, 0, 8))) = v189
	v198 = int32(27589428)
	v199 = F___pthread_mutex_lock(m, v198)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = v172
	v203 = F___pthread_mutex_unlock(m, v198)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = v172
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8))) = v172 + int64(1)
	F__Z17sql_print_warningPKcz(m, int32(8425642), v24)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L34
	} else {
		goto L44
	}
L44:
	;
	goto L9
L45:
	;
	v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 320, 8)))
	v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 328, 8)))
	v213 = F__Z23ibb_record_in_file_hashyyyP7LF_PINS(m, v172, v211, v212)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L34
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v248 = int64(-1)
	v250 = F__Z23ibb_record_in_file_hashyyyP7LF_PINS(m, v172, v248, v248)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L34
	} else {
		goto L51
	}
L48:
	;
	if v213 != 0 {
		goto L31
	} else {
		goto L49
	}
L49:
	;
	v215 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 312, 8)))
	v217 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8))), uint64(v172))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589728), int32(0), 8))), uint64(v172))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589344, 0, 8))) = v215
	v224 = int32(27589428)
	v225 = F___pthread_mutex_lock(m, v224)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = v172
	v229 = F___pthread_mutex_unlock(m, v224)
	mBase = m.M
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614416, 0, 4))) = v231
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 276, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614420, 0, 4))) = v234
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 208, 8))) = v172
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 216, 8))) = base.I64_extend_i32_u(v234) | base.I64_extend_i32_u(v231)<<(uint(base.I64_extend_i32_u(v141))%64)
	F__Z21sql_print_informationPKcz(m, int32(8830505), v24+int32(208))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L34
	} else {
		goto L50
	}
L50:
	;
	goto L7
L51:
	;
	if v250 != 0 {
		goto L31
	} else {
		goto L52
	}
L52:
	;
	if v163 != int32(1) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1696, 8)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1716, 4)))
	v262 = F__ZL18find_pos_in_binlogymPhPjS0_P18binlog_header_data(m, v254, v255, v160, v24+int32(280), v24+int32(272), v24+int32(288))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L34
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614424, 0, 8)))
	v335 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8))), uint64(v172))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589728), int32(0), 8))), uint64(v172))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589344, 0, 8))) = v333
	v342 = int32(27589428)
	v343 = F___pthread_mutex_lock(m, v342)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = v172
	v347 = F___pthread_mutex_unlock(m, v342)
	mBase = m.M
	goto L66
L56:
	;
	if v262 < int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614424, 0, 8)))
	v269 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8))), uint64(v172))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589728), int32(0), 8))), uint64(v172))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589344, 0, 8))) = v267
	v276 = int32(27589428)
	v277 = F___pthread_mutex_lock(m, v276)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = v172
	v281 = F___pthread_mutex_unlock(m, v276)
	mBase = m.M
	goto L60
L58:
	;
	goto L59
L59:
	;
	v295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 320, 8)))
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 328, 8)))
	v297 = F__Z23ibb_record_in_file_hashyyyP7LF_PINS(m, v254, v295, v296)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L34
	} else {
		goto L62
	}
L60:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614416, 0, 4))) = v283
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 276, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614420, 0, 4))) = v286
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 8))) = v172
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 176, 8))) = v254
	F__Z17sql_print_warningPKcz(m, int32(8693485), v24+int32(176))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L34
	} else {
		goto L61
	}
L61:
	;
	goto L7
L62:
	;
	if v297 != 0 {
		goto L31
	} else {
		goto L63
	}
L63:
	;
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 312, 8)))
	v301 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8))), uint64(v254))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589728), int32(0), 8))), uint64(v254))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589344, 0, 8))) = v299
	v308 = int32(27589428)
	v309 = F___pthread_mutex_lock(m, v308)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = v254
	v313 = F___pthread_mutex_unlock(m, v308)
	mBase = m.M
	goto L64
L64:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614416, 0, 4))) = v315
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 272, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614420, 0, 4))) = v318
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 8))) = v254
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 200, 8))) = base.I64_extend_i32_u(v318) | base.I64_extend_i32_u(v315)<<(uint(base.I64_extend_i32_u(v141))%64)
	F__Z21sql_print_informationPKcz(m, int32(8830505), v24+int32(192))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L34
	} else {
		goto L65
	}
L65:
	;
	goto L7
L66:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614416, 0, 4))) = v349
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 276, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614420, 0, 4))) = v352
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 160, 8))) = v172
	F__Z21sql_print_informationPKcz(m, int32(8830905), v24+int32(160))
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L34
	} else {
		goto L67
	}
L67:
	;
	goto L7
L68:
	;
	goto L9
L69:
	;
	{
		m.ExcTag = uint32(v394)
		m.ExcVals[0] = uint64(v395)
		m.ExcPending = 1
	}
	goto L4
L70:
	;
	F_dlfree(m, v160)
	mBase = m.M
	goto L69
L71:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v401 == int32(0) {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v405 = F_malloc_usable_size(m, v160)
	mBase = m.M
	v408 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v405))
	goto L70
L73:
	;
	v1884 = int32(1)
	goto L6
L74:
	;
	F_dlfree(m, v160)
	mBase = m.M
	goto L73
L75:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v415 == int32(0) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v419 = F_malloc_usable_size(m, v160)
	mBase = m.M
	v422 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v419))
	goto L74
L77:
	;
	v1884 = int32(1)
	goto L6
L78:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L79:
	;
	goto L8
L80:
	;
	F_dlfree(m, v160)
	mBase = m.M
	goto L79
L81:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v450 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v454 = F_malloc_usable_size(m, v160)
	mBase = m.M
	v457 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v454))
	goto L80
L83:
	;
	F__ZL19binlog_sync_initialv(m)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L4
	} else {
		goto L84
	}
L84:
	;
	v1884 = int32(0)
	goto L6
L85:
	;
	v485 = int32(0)
	v486 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	v488 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614616, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 264, 8))) = v488
	v491 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27589344, 0, 8)))
	v493 = v24 + int32(1688)
	v495 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 8, 8))) = v495
	v497 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 8))) = v497
	v499, v499__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v493, int32(16), v499, v499__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 84, 1))) = uint8(v485)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 80, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 76, 4))) = int32(27589568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 72, 4))) = v485
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 64, 8))) = v497
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 56, 8))) = v495
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 34, 1))) = uint8(v485)
	v515 = int32(255)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 32, 2))) = uint16(v515)
	goto L89
L86:
	;
	F_dlfree(m, v160)
	mBase = m.M
	goto L85
L87:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v475 == int32(0) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v479 = F_malloc_usable_size(m, v160)
	mBase = m.M
	v482 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v479))
	goto L86
L89:
	;
	goto L90
L90:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	v519 = F___wrap_malloc(m, v518)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L92
	} else {
		goto L94
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4))) = int32(16875576)
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 1336, 4)))
	if v992 == int32(0) {
		goto L191
	} else {
		goto L192
	}
L92:
	;
	v983 = int32(m.ExcTag)
	v984 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	F__ZN19binlog_chunk_readerD2Ev(m, v493)
	mBase = m.M
	v988 = m.ExcPending
	if v988 != 0 {
		goto L4
	} else {
		goto L189
	}
L93:
	;
	if v491 == int64(0) {
		goto L107
	} else {
		goto L108
	}
L94:
	;
	if v519 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 72, 4))) = v519
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	v526 = base.I64_extend_i32_u(int32(1) << (uint(v524) % 32))
	F__ZN19binlog_chunk_reader4seekEyy(m, v493, v486, v526)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L92
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	F__ZN19binlog_chunk_readerD2Ev(m, v493)
	mBase = m.M
	v550 = m.ExcPending
	if v550 != 0 {
		goto L92
	} else {
		goto L105
	}
L98:
	;
	v532 = F__ZL15read_gtid_stateP19binlog_chunk_readerP21rpl_binlog_state_basePy(m, v493, int32(27614432), v24+int32(264))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L92
	} else {
		goto L99
	}
L99:
	;
	if int32(0) <= v532 {
		goto L93
	} else {
		goto L100
	}
L100:
	;
	if v519 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	goto L97
L102:
	;
	F_dlfree(m, v519)
	mBase = m.M
	goto L101
L103:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v539 == int32(0) {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v543 = F_malloc_usable_size(m, v519)
	mBase = m.M
	v546 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v543))
	goto L102
L105:
	;
	v1884 = int32(1)
	goto L6
L106:
	;
	if v519 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L107:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 144, 8))) = int64(0)
	F__Z17sql_print_warningPKcz(m, int32(8602865), v24+int32(144))
	mBase = m.M
	v561 = m.ExcPending
	if v561 != 0 {
		goto L92
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614416, 0, 4)))
	v565 = base.I64_rem_u_s(base.I64_extend_i32_u(v563), v491)
	v570 = v563 - base.I32_wrap_i64(v565)
	v577 = v526
	goto L111
L110:
	;
	v609 = int32(1)
	v616 = v526
	goto L106
L111:
	;
	if base.Ui32(v570) < base.Ui32(int32(2)) {
		v609 = v570
		v616 = v577
		goto L106
	} else {
		goto L113
	}
L113:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	v595 = base.I64_extend_i32_u(v570 << (uint(v593) % 32))
	F__ZN19binlog_chunk_reader4seekEyy(m, v493, v486, v595)
	mBase = m.M
	v597 = m.ExcPending
	if v597 != 0 {
		goto L92
	} else {
		goto L114
	}
L114:
	;
	v598 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 84, 1))) = uint8(v598)
	v603 = F__ZL15read_gtid_stateP19binlog_chunk_readerP21rpl_binlog_state_basePy(m, v493, int32(27614432), v24+int32(264))
	mBase = m.M
	v604 = m.ExcPending
	if v604 != 0 {
		goto L92
	} else {
		goto L115
	}
L115:
	;
	if int32(0) < v603 {
		v609 = v570
		v616 = v595
		goto L106
	} else {
		goto L116
	}
L116:
	;
	v570 = v570 - base.I32_wrap_i64(v491)
	v577 = v595
	goto L111
L117:
	;
	v641 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 264, 8)))
	if v641 == int64(-1) {
		goto L121
	} else {
		goto L122
	}
L118:
	;
	F_dlfree(m, v519)
	mBase = m.M
	goto L117
L119:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v632 == int32(0) {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	v636 = F_malloc_usable_size(m, v519)
	mBase = m.M
	v639 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v636))
	goto L118
L121:
	;
	v644 = v486
	goto L123
L122:
	;
	v644 = v641
	goto L123
L123:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 264, 8))) = v644
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4)))
	v653 = F__ZN23ha_innodb_binlog_readerC2Ebyy(m, v24+int32(288), int32(0), v486, base.I64_extend_i32_u(v609<<(uint(v650)%32)))
	mBase = m.M
	v654 = m.ExcPending
	if v654 != 0 {
		goto L92
	} else {
		goto L124
	}
L124:
	;
	goto L125
L125:
	;
	v655 = m.G0
	v657 = v655 - int32(48)
	m.G0 = v657
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 24, 4))) = int32(18521900)
	v661, v661__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v657, int32(28), v661, v661__h)
	v664 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 44, 2))) = uint16(v664)
	goto L129
L126:
	;
	goto L91
L127:
	;
	v955 = int32(m.ExcTag)
	v956 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v959 = F__ZN23ha_innodb_binlog_readerD2Ev(m, v653)
	mBase = m.M
	v960 = m.ExcPending
	if v960 != 0 {
		goto L92
	} else {
		goto L188
	}
L128:
	;
	v917 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 44, 1))))
	if v917 == int32(1) {
		goto L180
	} else {
		goto L181
	}
L129:
	;
	if v653 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	v911 = int32(0)
	goto L128
L131:
	;
	v877 = int32(m.ExcTag)
	v878 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v657
	v881 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 44, 1))))
	if v881 == int32(1) {
		goto L172
	} else {
		goto L173
	}
L132:
	;
	F__ZN21rpl_binlog_state_base11load_nolockEPS_(m, int32(27470924), int32(27614432))
	mBase = m.M
	v855 = m.ExcPending
	if v855 != 0 {
		goto L131
	} else {
		goto L171
	}
L133:
	;
	goto L134
L134:
	;
	v695 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 32, 4))) = v695
	v698 = v657 + int32(24)
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 32, 4)))
	if v702 == v695 {
		v797 = int32(-5)
		goto L137
	} else {
		goto L138
	}
L135:
	;
	v911 = int32(1)
	goto L128
L136:
	;
	goto L135
L137:
	;
	if v797 != 0 {
		goto L161
	} else {
		goto L162
	}
L138:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 28, 4)))
	v712 = v702
	v714 = v705
	v716 = int32(13)
	v718 = v695
	v720 = v695
	goto L139
L139:
	;
	if v714 != 0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	v748 = v716 - v718
	if base.Ui32(v745) < base.Ui32(v748) {
		goto L152
	} else {
		goto L153
	}
L142:
	;
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 24, 4)))
	v744 = v712
	v745 = v714
	v746 = v728
	goto L141
L143:
	;
	goto L144
L144:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4)))
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 8, 4)))
	v732 = m.T0[v731].(func(*base.Module, int32, int32, int32) int32)(m, v653, v712, int32(32768))
	mBase = m.M
	v733 = m.ExcPending
	if v733 != 0 {
		goto L131
	} else {
		goto L145
	}
L145:
	;
	if v732 <= int32(0) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	if v732 != 0 {
		goto L149
	} else {
		goto L150
	}
L147:
	;
	goto L148
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 28, 4))) = v732
	v740 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 24, 4))) = v740
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 32, 4)))
	v744 = v742
	v745 = v732
	v746 = v740
	goto L141
L149:
	;
	v738 = int32(-3)
	goto L151
L150:
	;
	v738 = int32(-1)
	goto L151
L151:
	;
	v797 = v738
	goto L137
L152:
	;
	v750 = v745
	goto L154
L153:
	;
	v750 = v748
	goto L154
L154:
	;
	v751 = F__ZN6String6appendEPKcm(m, v698, v744+v746, v750)
	mBase = m.M
	v752 = m.ExcPending
	if v752 != 0 {
		goto L131
	} else {
		goto L155
	}
L155:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 24, 4))) = v753 + v750
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 28, 4)))
	v757 = v756 - v750
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 28, 4))) = v757
	v759 = v750 + v718
	if v716 != v759 {
		v773 = v716
		v774 = v720
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 32, 4)))
	v712 = v775
	v714 = v757
	v716 = v773
	v718 = v759
	v720 = v774
	goto L139
L157:
	;
	if v720 != 0 {
		v797 = int32(0)
		goto L137
	} else {
		goto L158
	}
L158:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 4, 4)))
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763+int32(9))), 0, 4)))
	if base.Ui32(v766) < base.Ui32(int32(19)) {
		v797 = int32(-2)
		goto L137
	} else {
		goto L159
	}
L159:
	;
	if base.Ui32(v766) <= base.Ui32(int32(1073741824)) {
		v773 = v766
		v774 = int32(1)
		goto L156
	} else {
		goto L160
	}
L160:
	;
	v797 = int32(-7)
	goto L137
L161:
	;
	if v797 != int32(-1) {
		goto L136
	} else {
		goto L164
	}
L162:
	;
	goto L163
L163:
	;
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 28, 4)))
	v801 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 4, 1))))
	if v801 != int32(162) {
		goto L134
	} else {
		goto L165
	}
L164:
	;
	goto L132
L165:
	;
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 32, 4)))
	v810 = base.B2i32(base.Ui32(v808) < base.Ui32(int32(38)))
	if v810 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 5, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657+int32(8)|int32(4))), 0, 4))) = v813
	v815 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 19, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657+int32(16))), 0, 8))) = v815
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 27, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657+int32(8))), 0, 4))) = v817
	v819 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 31, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657+int32(7))), 0, 1))) = uint8(v819)
	goto L168
L167:
	;
	goto L168
L168:
	;
	if base.Ui32(v808) < base.Ui32(int32(38)) {
		goto L136
	} else {
		goto L169
	}
L169:
	;
	v824 = F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid(m, int32(27614432), v657+int32(8))
	mBase = m.M
	v825 = m.ExcPending
	if v825 != 0 {
		goto L131
	} else {
		goto L170
	}
L170:
	;
	goto L134
L171:
	;
	goto L130
L172:
	;
	v884 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 44, 1))) = uint8(v884)
	goto L175
L173:
	;
	goto L174
L174:
	;
	{
		m.ExcTag = uint32(v877)
		m.ExcVals[0] = uint64(v878)
		m.ExcPending = 1
	}
	goto L127
L175:
	;
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 28, 4)))
	F_my_free(m, v886)
	mBase = m.M
	v888 = m.ExcPending
	if v888 != 0 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	goto L174
L177:
	;
	m.ExcPending = 0
	m.G0 = v657
	F__ZSt9terminatev(m)
	mBase = m.M
	v894 = m.ExcPending
	if v894 != 0 {
		goto L127
	} else {
		goto L179
	}
L178:
	;
	goto L176
L179:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L180:
	;
	v920 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 44, 1))) = uint8(v920)
	goto L183
L181:
	;
	goto L182
L182:
	;
	m.G0 = v657 + int32(48)
	goto L126
L183:
	;
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 28, 4)))
	F_my_free(m, v922)
	mBase = m.M
	v924 = m.ExcPending
	if v924 != 0 {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	goto L182
L185:
	;
	m.ExcPending = 0
	m.G0 = v657
	F__ZSt9terminatev(m)
	mBase = m.M
	v930 = m.ExcPending
	if v930 != 0 {
		goto L127
	} else {
		goto L187
	}
L186:
	;
	goto L184
L187:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L188:
	;
	{
		m.ExcTag = uint32(v955)
		m.ExcVals[0] = uint64(v956)
		m.ExcPending = 1
	}
	goto L92
L189:
	;
	{
		m.ExcTag = uint32(v983)
		m.ExcVals[0] = uint64(v984)
		m.ExcPending = 1
	}
	goto L4
L190:
	;
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 128, 4)))
	if v1005 != v653+int32(144) {
		goto L194
	} else {
		goto L195
	}
L191:
	;
	F_dlfree(m, v992)
	mBase = m.M
	goto L190
L192:
	;
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v996 == int32(0) {
		goto L191
	} else {
		goto L193
	}
L193:
	;
	v1000 = F_malloc_usable_size(m, v992)
	mBase = m.M
	v1003 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1000))
	goto L191
L194:
	;
	goto L197
L195:
	;
	goto L196
L196:
	;
	F__ZN19binlog_chunk_readerD2Ev(m, v653+int32(40))
	mBase = m.M
	v1020 = m.ExcPending
	if v1020 != 0 {
		goto L4
	} else {
		goto L202
	}
L197:
	;
	F_my_free(m, v1005)
	mBase = m.M
	v1010 = m.ExcPending
	if v1010 != 0 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	goto L196
L199:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v1016 = m.ExcPending
	if v1016 != 0 {
		goto L4
	} else {
		goto L201
	}
L200:
	;
	goto L198
L201:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4))) = int32(16875908)
	goto L203
L203:
	;
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 32, 4)))
	F_my_free(m, v1023)
	mBase = m.M
	v1025 = m.ExcPending
	if v1025 != 0 {
		goto L205
	} else {
		goto L206
	}
L204:
	;
	F__ZN19binlog_chunk_readerD2Ev(m, v493)
	mBase = m.M
	v1033 = m.ExcPending
	if v1033 != 0 {
		goto L4
	} else {
		goto L208
	}
L205:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v1031 = m.ExcPending
	if v1031 != 0 {
		goto L4
	} else {
		goto L207
	}
L206:
	;
	goto L204
L207:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L208:
	;
	v1034 = int32(1)
	if v911 != 0 {
		v1884 = v1034
		goto L6
	} else {
		goto L209
	}
L209:
	;
	F__ZL28start_binlog_prealloc_threadv(m)
	mBase = m.M
	v1036 = m.ExcPending
	if v1036 != 0 {
		goto L4
	} else {
		goto L210
	}
L210:
	;
	if v644 != int64(-1) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v1040 = v24 + int32(1688)
	v1042 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 8, 8))) = v1042
	v1044 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 8))) = v1044
	v1046, v1046__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1040, int32(16), v1046, v1046__h)
	v1049 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 84, 1))) = uint8(v1049)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 80, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 76, 4))) = int32(27589568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 72, 4))) = v1049
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 64, 8))) = v1044
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 56, 8))) = v1042
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 34, 1))) = uint8(v1049)
	v1062 = int32(255)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 32, 2))) = uint16(v1062)
	goto L214
L212:
	;
	goto L213
L213:
	;
	v1751 = F_lf_pinbox_get_pins(m, int32(27589628))
	mBase = m.M
	v1752 = m.ExcPending
	if v1752 != 0 {
		goto L4
	} else {
		goto L335
	}
L214:
	;
	v1065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	v1066 = F___wrap_malloc(m, v1065)
	mBase = m.M
	v1067 = m.ExcPending
	if v1067 != 0 {
		goto L4
	} else {
		goto L215
	}
L215:
	;
	if v1066 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	F__ZN19binlog_chunk_readerD2Ev(m, v1040)
	mBase = m.M
	v1071 = m.ExcPending
	if v1071 != 0 {
		goto L4
	} else {
		goto L219
	}
L217:
	;
	goto L218
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 72, 4))) = v1066
	goto L222
L219:
	;
	v1884 = v1034
	goto L6
L220:
	;
	if v1066 == int32(0) {
		goto L331
	} else {
		goto L332
	}
L221:
	;
	if v1066 == int32(0) {
		goto L326
	} else {
		goto L327
	}
L222:
	;
	F__ZN19binlog_chunk_reader4seekEyy(m, v1040, v644, v616)
	mBase = m.M
	v1074 = m.ExcPending
	if v1074 != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v1670 = int32(m.ExcTag)
	v1671 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	if v1066 == int32(0) {
		goto L321
	} else {
		goto L322
	}
L225:
	;
	v1075 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 84, 1))) = uint8(v1075)
	v1080 = v24 + int32(288) | int32(7)
	goto L226
L226:
	;
	v1106 = F__ZN19binlog_chunk_reader9read_dataEPhib(m, v1040, v24+int32(288), int32(1024), int32(1))
	mBase = m.M
	v1107 = m.ExcPending
	if v1107 != 0 {
		goto L224
	} else {
		goto L228
	}
L228:
	;
	if v1106 < int32(0) {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	F__Z15sql_print_errorPKcz(m, int32(8847362), int32(0))
	mBase = m.M
	v1113 = m.ExcPending
	if v1113 != 0 {
		goto L224
	} else {
		goto L232
	}
L230:
	;
	goto L231
L231:
	;
	if v1106 == int32(0) {
		goto L220
	} else {
		goto L233
	}
L232:
	;
	goto L220
L233:
	;
	v1116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 32, 1))))
	switch v1116&int32(63) - int32(5) {
	case 0:
		goto L237
	case 1:
		goto L236
	default:
		goto L234
	}
L234:
	;
	v1644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 34, 1))))
	if v1644 != int32(1) {
		goto L226
	} else {
		goto L319
	}
L235:
	;
	goto L315
L236:
	;
	v1537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 288, 1))))
	v1539 = v1537 & int32(1)
	v1540 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 8, 8)))
	v1541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 294, 1))))
	v1544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 293, 1))))
	if base.B2i32(base.Ui32(v1541) < base.Ui32(int32(65)))&base.B2i32(base.Ui32(v1544) <= base.Ui32(int32(64))) == int32(0) {
		goto L286
	} else {
		goto L287
	}
L237:
	;
	v1121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 8, 8)))
	v1122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 294, 1))))
	v1125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 293, 1))))
	if base.B2i32(base.Ui32(v1122) < base.Ui32(int32(65)))&base.B2i32(base.Ui32(v1125) <= base.Ui32(int32(64))) == int32(0) {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4))) = v1122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4))) = v1125
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 8))) = v1121
	F__Z15sql_print_errorPKcz(m, int32(8429257), v24+int32(32))
	mBase = m.M
	v1138 = m.ExcPending
	if v1138 != 0 {
		goto L224
	} else {
		goto L241
	}
L239:
	;
	goto L240
L240:
	;
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 289, 4)))
	v1140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 288, 1))))
	v1142 = v24 + int32(1776)
	v1144 = v1125 + v1080 + v1122
	v1153 = v1144 & int32(-8)
	v1154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1153)), 0, 8)))
	v1155 = int32(7)
	v1156 = v1144 & v1155
	v1157 = int32(3)
	v1158 = v1156 << (uint(v1157) % 32)
	v1163 = base.I32_wrap_i64(int64(base.Ui64(v1154)>>(uint(base.I64_extend_i32_u(v1158))%64))) & v1155
	v1165 = v1163 + int32(1)
	v1168 = int32(base.Ui32(v1165)>>(uint(v1157)%32)) + v1165
	v1169 = v1168 + v1156
	if base.Ui32(int32(9)) <= base.Ui32(v1169) {
		goto L244
	} else {
		goto L245
	}
L241:
	;
	goto L221
L242:
	;
	v1207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1776, 8)))
	v1209 = v24 + int32(1776)
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1784, 4)))
	v1219 = v1210 & int32(-8)
	v1220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1219)), 0, 8)))
	v1221 = int32(7)
	v1222 = v1210 & v1221
	v1223 = int32(3)
	v1224 = v1222 << (uint(v1223) % 32)
	v1229 = base.I32_wrap_i64(int64(base.Ui64(v1220)>>(uint(base.I64_extend_i32_u(v1224))%64))) & v1221
	v1231 = v1229 + int32(1)
	v1234 = int32(base.Ui32(v1231)>>(uint(v1223)%32)) + v1231
	v1235 = v1234 + v1222
	if base.Ui32(int32(9)) <= base.Ui32(v1235) {
		goto L249
	} else {
		goto L250
	}
L243:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1142)), 0, 8))) = v1203
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1142)), 8, 4))) = v1144 + v1168
	goto L242
L244:
	;
	v1172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1153)), 8, 8)))
	v1175 = int32(3)
	v1203 = v1172&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v1169<<(uint(v1175)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v1158))%64) | int64(base.Ui64(v1154)>>(uint(base.I64_extend_i32_u(v1158|v1175))%64))
	goto L243
L245:
	;
	goto L246
L246:
	;
	v1193 = int32(3)
	v1203 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v1156+v1163)<<(uint(v1193)%32)))%64))&v1154) >> (uint(base.I64_extend_i32_u(v1158|v1193)) % 64))
	goto L243
L247:
	;
	v1273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1776, 8)))
	v1275 = v24 + int32(1776)
	v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1784, 4)))
	v1285 = v1276 & int32(-8)
	v1286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 0, 8)))
	v1287 = int32(7)
	v1288 = v1276 & v1287
	v1289 = int32(3)
	v1290 = v1288 << (uint(v1289) % 32)
	v1295 = base.I32_wrap_i64(int64(base.Ui64(v1286)>>(uint(base.I64_extend_i32_u(v1290))%64))) & v1287
	v1297 = v1295 + int32(1)
	v1300 = int32(base.Ui32(v1297)>>(uint(v1289)%32)) + v1297
	v1301 = v1300 + v1288
	if base.Ui32(int32(9)) <= base.Ui32(v1301) {
		goto L254
	} else {
		goto L255
	}
L248:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 0, 8))) = v1269
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 8, 4))) = v1210 + v1234
	goto L247
L249:
	;
	v1238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1219)), 8, 8)))
	v1241 = int32(3)
	v1269 = v1238&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v1235<<(uint(v1241)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v1224))%64) | int64(base.Ui64(v1220)>>(uint(base.I64_extend_i32_u(v1224|v1241))%64))
	goto L248
L250:
	;
	goto L251
L251:
	;
	v1259 = int32(3)
	v1269 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v1222+v1229)<<(uint(v1259)%32)))%64))&v1220) >> (uint(base.I64_extend_i32_u(v1224|v1259)) % 64))
	goto L248
L252:
	;
	v1339 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1776, 8)))
	v1341 = v24 + int32(1776)
	v1342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1784, 4)))
	v1351 = v1342 & int32(-8)
	v1352 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 0, 8)))
	v1353 = int32(7)
	v1354 = v1342 & v1353
	v1355 = int32(3)
	v1356 = v1354 << (uint(v1355) % 32)
	v1361 = base.I32_wrap_i64(int64(base.Ui64(v1352)>>(uint(base.I64_extend_i32_u(v1356))%64))) & v1353
	v1363 = v1361 + int32(1)
	v1366 = int32(base.Ui32(v1363)>>(uint(v1355)%32)) + v1363
	v1367 = v1366 + v1354
	if base.Ui32(int32(9)) <= base.Ui32(v1367) {
		goto L259
	} else {
		goto L260
	}
L253:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 0, 8))) = v1335
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 8, 4))) = v1276 + v1300
	goto L252
L254:
	;
	v1304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 8, 8)))
	v1307 = int32(3)
	v1335 = v1304&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v1301<<(uint(v1307)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v1290))%64) | int64(base.Ui64(v1286)>>(uint(base.I64_extend_i32_u(v1290|v1307))%64))
	goto L253
L255:
	;
	goto L256
L256:
	;
	v1325 = int32(3)
	v1335 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v1288+v1295)<<(uint(v1325)%32)))%64))&v1286) >> (uint(base.I64_extend_i32_u(v1290|v1325)) % 64))
	goto L253
L257:
	;
	v1405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1776, 8)))
	v1407 = v24 + int32(1776)
	v1408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1784, 4)))
	v1417 = v1408 & int32(-8)
	v1418 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1417)), 0, 8)))
	v1419 = int32(7)
	v1420 = v1408 & v1419
	v1421 = int32(3)
	v1422 = v1420 << (uint(v1421) % 32)
	v1427 = base.I32_wrap_i64(int64(base.Ui64(v1418)>>(uint(base.I64_extend_i32_u(v1422))%64))) & v1419
	v1429 = v1427 + int32(1)
	v1432 = int32(base.Ui32(v1429)>>(uint(v1421)%32)) + v1429
	v1433 = v1432 + v1420
	if base.Ui32(int32(9)) <= base.Ui32(v1433) {
		goto L264
	} else {
		goto L265
	}
L258:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 0, 8))) = v1401
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 8, 4))) = v1342 + v1366
	goto L257
L259:
	;
	v1370 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 8, 8)))
	v1373 = int32(3)
	v1401 = v1370&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v1367<<(uint(v1373)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v1356))%64) | int64(base.Ui64(v1352)>>(uint(base.I64_extend_i32_u(v1356|v1373))%64))
	goto L258
L260:
	;
	goto L261
L261:
	;
	v1391 = int32(3)
	v1401 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v1354+v1361)<<(uint(v1391)%32)))%64))&v1352) >> (uint(base.I64_extend_i32_u(v1356|v1391)) % 64))
	goto L258
L262:
	;
	v1471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1784, 4)))
	v1474 = v1471 - (v24 + int32(288))
	if v1106 < v1474 {
		goto L267
	} else {
		goto L268
	}
L263:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 0, 8))) = v1467
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1407)), 8, 4))) = v1408 + v1432
	goto L262
L264:
	;
	v1436 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1417)), 8, 8)))
	v1439 = int32(3)
	v1467 = v1436&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(128)-v1433<<(uint(v1439)%32)))%64))<<(uint(base.I64_extend_i32_u(int32(61)-v1422))%64) | int64(base.Ui64(v1418)>>(uint(base.I64_extend_i32_u(v1422|v1439))%64))
	goto L263
L265:
	;
	goto L266
L266:
	;
	v1457 = int32(3)
	v1467 = int64(base.Ui64(int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(int32(56)-(v1420+v1427)<<(uint(v1457)%32)))%64))&v1418) >> (uint(base.I64_extend_i32_u(v1422|v1457)) % 64))
	goto L263
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 60, 4))) = v1474
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4))) = v1106
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 8))) = v1121
	F__Z15sql_print_errorPKcz(m, int32(8431165), v24+int32(48))
	mBase = m.M
	v1483 = m.ExcPending
	if v1483 != 0 {
		goto L224
	} else {
		goto L270
	}
L268:
	;
	goto L269
L269:
	;
	v1484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1776, 8)))
	v1486 = F__Znwm(m, int32(208))
	mBase = m.M
	v1487 = m.ExcPending
	if v1487 != 0 {
		goto L224
	} else {
		goto L271
	}
L270:
	;
	goto L221
L271:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 200, 8))) = v1121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 0, 4))) = int32(16875820)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 148, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 8, 4))) = v1125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 4, 4))) = v1139
	if v1125 == int32(0) {
		goto L272
	} else {
		goto L273
	}
L272:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 12, 4))) = v1122
	if v1122 == int32(0) {
		goto L275
	} else {
		goto L276
	}
L273:
	;
	if v1125 == int32(0) {
		goto L272
	} else {
		goto L274
	}
L274:
	;
	base.MemoryCopy(m, v1486+int32(16), v1080, v1125)
	goto L272
L275:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 192, 8))) = v1484
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 184, 8))) = v1405
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 176, 8))) = v1339
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 168, 8))) = v1273
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 160, 8))) = v1207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 144, 4))) = v1140
	v1523 = F_my_hash_search(m, l2, v1486+int32(8), v1122+v1125+int32(8))
	mBase = m.M
	v1524 = m.ExcPending
	if v1524 != 0 {
		goto L224
	} else {
		goto L278
	}
L276:
	;
	if v1122 == int32(0) {
		goto L275
	} else {
		goto L277
	}
L277:
	;
	base.MemoryCopy(m, v1486+v1125+int32(16), v1122+v1080, v1122)
	goto L275
L278:
	;
	if v1523 != 0 {
		goto L279
	} else {
		goto L280
	}
L279:
	;
	v1525 = F_my_hash_delete(m, l2, v1523)
	mBase = m.M
	v1526 = m.ExcPending
	if v1526 != 0 {
		goto L224
	} else {
		goto L282
	}
L280:
	;
	goto L281
L281:
	;
	v1527 = F_my_hash_insert(m, l2, v1486)
	mBase = m.M
	v1528 = m.ExcPending
	if v1528 != 0 {
		goto L224
	} else {
		goto L283
	}
L282:
	;
	goto L281
L283:
	;
	if v1527 == int32(0) {
		goto L226
	} else {
		goto L284
	}
L284:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 64, 8))) = v1121
	F__Z15sql_print_errorPKcz(m, int32(8425205), v24-int32(-64))
	mBase = m.M
	v1536 = m.ExcPending
	if v1536 != 0 {
		goto L224
	} else {
		goto L285
	}
L285:
	;
	v1628 = v1486
	goto L235
L286:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(100))), 0, 4))) = v1541
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(96))), 0, 4))) = v1544
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 8))) = v1540
	if v1539 != 0 {
		goto L289
	} else {
		goto L290
	}
L287:
	;
	goto L288
L288:
	;
	v1566 = v1541 + v1544
	v1568 = v1566 + int32(7)
	if base.Ui32(v1106) < base.Ui32(v1568) {
		goto L293
	} else {
		goto L294
	}
L289:
	;
	v1559 = int32(8582698)
	goto L291
L290:
	;
	v1559 = int32(8449943)
	goto L291
L291:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4))) = v1559
	F__Z15sql_print_errorPKcz(m, int32(8429182), v24+int32(80))
	mBase = m.M
	v1565 = m.ExcPending
	if v1565 != 0 {
		goto L224
	} else {
		goto L292
	}
L292:
	;
	goto L221
L293:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 124, 4))) = v1568
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 120, 4))) = v1106
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 8))) = v1540
	F__Z15sql_print_errorPKcz(m, int32(8431165), v24+int32(112))
	mBase = m.M
	v1577 = m.ExcPending
	if v1577 != 0 {
		goto L224
	} else {
		goto L296
	}
L294:
	;
	goto L295
L295:
	;
	v1578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 289, 4)))
	v1580 = F__Znwm(m, int32(208))
	mBase = m.M
	v1581 = m.ExcPending
	if v1581 != 0 {
		goto L224
	} else {
		goto L297
	}
L296:
	;
	goto L221
L297:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1580)), 144, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1580)), 200, 8))) = v1540
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1580)), 0, 4))) = int32(16875820)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1580)), 8, 4))) = v1544
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1580)), 4, 4))) = v1578
	if v1539 != 0 {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v1591 = int32(2)
	goto L300
L299:
	;
	v1591 = int32(1)
	goto L300
L300:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1580)), 152, 4))) = v1591
	if v1544 == int32(0) {
		goto L301
	} else {
		goto L302
	}
L301:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1580)), 12, 4))) = v1541
	if v1541 == int32(0) {
		goto L304
	} else {
		goto L305
	}
L302:
	;
	if v1544 == int32(0) {
		goto L301
	} else {
		goto L303
	}
L303:
	;
	base.MemoryCopy(m, v1580+int32(16), v1080, v1544)
	goto L301
L304:
	;
	v1614 = F_my_hash_search(m, l2, v1580+int32(8), v1566+int32(8))
	mBase = m.M
	v1615 = m.ExcPending
	if v1615 != 0 {
		goto L224
	} else {
		goto L307
	}
L305:
	;
	if v1541 == int32(0) {
		goto L304
	} else {
		goto L306
	}
L306:
	;
	base.MemoryCopy(m, v1580+v1544+int32(16), v1541+v1080, v1541)
	goto L304
L307:
	;
	if v1614 != 0 {
		goto L308
	} else {
		goto L309
	}
L308:
	;
	v1616 = F_my_hash_delete(m, l2, v1614)
	mBase = m.M
	v1617 = m.ExcPending
	if v1617 != 0 {
		goto L224
	} else {
		goto L311
	}
L309:
	;
	goto L310
L310:
	;
	v1618 = F_my_hash_insert(m, l2, v1580)
	mBase = m.M
	v1619 = m.ExcPending
	if v1619 != 0 {
		goto L224
	} else {
		goto L312
	}
L311:
	;
	goto L310
L312:
	;
	if v1618 == int32(0) {
		goto L226
	} else {
		goto L313
	}
L313:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 128, 8))) = v1540
	F__Z15sql_print_errorPKcz(m, int32(8425205), v24+int32(128))
	mBase = m.M
	v1627 = m.ExcPending
	if v1627 != 0 {
		goto L224
	} else {
		goto L314
	}
L314:
	;
	v1628 = v1580
	goto L235
L315:
	;
	v1640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1628)), 0, 4)))
	v1641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1640)), 4, 4)))
	m.T0[v1641].(func(*base.Module, int32))(m, v1628)
	mBase = m.M
	v1643 = m.ExcPending
	if v1643 != 0 {
		goto L317
	} else {
		goto L318
	}
L316:
	;
	goto L221
L317:
	;
	goto L224
L318:
	;
	goto L316
L319:
	;
	v1647 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 33, 1))) = uint8(v1647)
	goto L226
L320:
	;
	F__ZN19binlog_chunk_readerD2Ev(m, v1040)
	mBase = m.M
	v1687 = m.ExcPending
	if v1687 != 0 {
		goto L4
	} else {
		goto L324
	}
L321:
	;
	F_dlfree(m, v1066)
	mBase = m.M
	goto L320
L322:
	;
	v1677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1677 == int32(0) {
		goto L321
	} else {
		goto L323
	}
L323:
	;
	v1681 = F_malloc_usable_size(m, v1066)
	mBase = m.M
	v1684 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1681))
	goto L321
L324:
	;
	{
		m.ExcTag = uint32(v1670)
		m.ExcVals[0] = uint64(v1671)
		m.ExcPending = 1
	}
	goto L4
L325:
	;
	F__ZN19binlog_chunk_readerD2Ev(m, v1040)
	mBase = m.M
	v1714 = m.ExcPending
	if v1714 != 0 {
		goto L4
	} else {
		goto L329
	}
L326:
	;
	F_dlfree(m, v1066)
	mBase = m.M
	goto L325
L327:
	;
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1704 == int32(0) {
		goto L326
	} else {
		goto L328
	}
L328:
	;
	v1708 = F_malloc_usable_size(m, v1066)
	mBase = m.M
	v1711 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1708))
	goto L326
L329:
	;
	v1884 = v1034
	goto L6
L330:
	;
	F__ZN19binlog_chunk_readerD2Ev(m, v1040)
	mBase = m.M
	v1728 = m.ExcPending
	if v1728 != 0 {
		goto L4
	} else {
		goto L334
	}
L331:
	;
	F_dlfree(m, v1066)
	mBase = m.M
	goto L330
L332:
	;
	v1718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1718 == int32(0) {
		goto L331
	} else {
		goto L333
	}
L333:
	;
	v1722 = F_malloc_usable_size(m, v1066)
	mBase = m.M
	v1725 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1722))
	goto L331
L334:
	;
	goto L213
L335:
	;
	if v1751 == int32(0) {
		goto L336
	} else {
		goto L337
	}
L336:
	;
	F__Z15sql_print_errorPKcz(m, int32(8787942), int32(0))
	mBase = m.M
	v1758 = m.ExcPending
	if v1758 != 0 {
		goto L4
	} else {
		goto L339
	}
L337:
	;
	goto L338
L338:
	;
	v1759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v1759 != 0 {
		goto L341
	} else {
		goto L342
	}
L339:
	;
	v1884 = v1034
	goto L6
L340:
	;
	F_lf_pinbox_put_pins(m, v1751)
	mBase = m.M
	v1882 = m.ExcPending
	if v1882 != 0 {
		goto L4
	} else {
		goto L364
	}
L341:
	;
	v1761 = int32(0)
	goto L344
L342:
	;
	goto L343
L343:
	;
	v1880 = int32(0)
	goto L340
L344:
	;
	v1783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v1761) < base.Ui32(v1783) {
		goto L348
	} else {
		goto L349
	}
L345:
	;
	goto L343
L346:
	;
	v1834 = v1761 + int32(1)
	v1835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v1834) < base.Ui32(v1835) {
		v1761 = v1834
		goto L344
	} else {
		goto L363
	}
L347:
	;
	v1791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1790)), 152, 4)))
	if v1791 != 0 {
		goto L346
	} else {
		goto L351
	}
L348:
	;
	v1785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v1789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1785+v1761*int32(12))), 8, 4)))
	v1790 = v1789
	goto L350
L349:
	;
	v1790 = int32(0)
	goto L350
L350:
	;
	goto L347
L351:
	;
	v1794 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1790)), 160, 8)))
	if v1794 == int64(0) {
		goto L352
	} else {
		goto L353
	}
L352:
	;
	v1797 = int32(200)
	goto L354
L353:
	;
	v1797 = int32(168)
	goto L354
L354:
	;
	v1799 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1790+v1797)), 0, 8)))
	v1802 = F__ZN17ibb_file_oob_refs19get_oob_ref_file_noEyP7LF_PINSPy(m, v1799, v1751, v24+int32(288))
	mBase = m.M
	v1803 = m.ExcPending
	if v1803 != 0 {
		goto L4
	} else {
		goto L355
	}
L355:
	;
	if v1802 != 0 {
		goto L356
	} else {
		goto L357
	}
L356:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 8))) = v1799
	F__Z15sql_print_errorPKcz(m, int32(8640554), v24+int32(16))
	mBase = m.M
	v1809 = m.ExcPending
	if v1809 != 0 {
		goto L4
	} else {
		goto L359
	}
L357:
	;
	goto L358
L358:
	;
	v1812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614604, 0, 4)))
	v1815 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1790)), 160, 8)))
	v1816 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1790)), 168, 8)))
	v1817 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1790)), 176, 8)))
	v1818 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1790)), 184, 8)))
	v1819 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1790)), 192, 8)))
	v1820 = F__ZN12ibb_xid_hash7add_xidEPK5xid_tyP7LF_PINSyyyyy(m, v1812, v1790+int32(4), v1799, v1751, v1815, v1816, v1817, v1818, v1819)
	mBase = m.M
	v1821 = m.ExcPending
	if v1821 != 0 {
		goto L4
	} else {
		goto L360
	}
L359:
	;
	v1880 = int32(1)
	goto L340
L360:
	;
	if v1820 == int32(0) {
		goto L346
	} else {
		goto L361
	}
L361:
	;
	v1828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v1829 = F_fwrite(m, int32(8480896), int32(72), int32(1), v1828)
	mBase = m.M
	v1830 = m.ExcPending
	if v1830 != 0 {
		goto L4
	} else {
		goto L362
	}
L362:
	;
	v1880 = int32(1)
	goto L340
L363:
	;
	goto L345
L364:
	;
	v1884 = v1880
	goto L6
}
func F__Z18log_slow_statementP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v86 int64
	_ = v86
	var v87 int64
	_ = v87
	var v95 int64
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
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
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v249 int32
	_ = v249
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int64
	_ = v323
	var v324 int64
	_ = v324
	var v327 int64
	_ = v327
	var v328 int64
	_ = v328
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v371 int32
	_ = v371
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	F__Z20delete_explain_queryP3LEX(m, v431)
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L107
	} else {
		goto L123
	}
L2:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10459, 1))))
	if v14 != int32(1) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	if v17&int32(48) == int32(0) {
		v36 = v17
		goto L4
	} else {
		goto L5
	}
L4:
	;
	if v36&int32(2048) == int32(0) {
		goto L1
	} else {
		goto L8
	}
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10220, 4)))
	if v22 < int32(0) {
		v36 = v17
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1920, 1))))
	if v25&int32(64) == int32(0) {
		v36 = v17
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v31 = v17 | int32(2048)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10220, 4))) = v22 | int32(64)
	v36 = v31
	goto L4
L8:
	;
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10096, 8)))
	v43 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2160, 4))))
	if base.Ui64(v42) < base.Ui64(v43) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7464, 8)))
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1848, 8)))
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7456, 8)))
	if base.Ui64(v45) < base.Ui64(v46+v47) {
		goto L1
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3648, 4)))
	v51 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3648, 4))) = v50 + v51
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10220, 4)))
	if v54&v51 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L11
L13:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2452, 1))))
	if v66 == int32(0) {
		goto L1
	} else {
		goto L20
	}
L14:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1936, 1))))
	if v57&int32(1) != 0 {
		goto L1
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27403508, 0, 1))))
	if v63 == int32(0) {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27403508, 0, 1))))
	if v61 != 0 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L1
L19:
	;
	goto L13
L20:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2316, 4)))
	if base.Ui32(v69) < base.Ui32(int32(2)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1920))), 0, 8)))
	v87 = int64(0)
	if base.B2i32(v86 != v87)&base.B2i32(v86&base.I64_extend_i32_u(v54) == v87) != 0 {
		goto L1
	} else {
		goto L25
	}
L22:
	;
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7464, 8)))
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1848, 8)))
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7456, 8)))
	if base.Ui64(v73+v74) <= base.Ui64(v72) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v79 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27398144), int32(0), 8)))))
	v81 = base.I64_rem_s(v79, base.I64_extend_i32_u(v69))
	if v81 != int64(0) {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	goto L21
L25:
	;
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549688, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v95, int64(32))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7464, 8)))
	v102 = m.G0
	v104 = v102 - int32(560)
	m.G0 = v104
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466644, 0, 4)))
	if v107 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	m.G0 = v104 + int32(560)
	goto L1
L27:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2452, 1))))
	if v110 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v114 = int32(27466580)
	v117 = F___pthread_rwlock_tryrdlock(m, v114)
	mBase = m.M
	if v117 != int32(10) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27403508, 0, 1))))
	if v186 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L30:
	;
	goto L29
L31:
	;
	v122 = int32(-100)
	goto L32
L32:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 0, 4)))
	if v124 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v137 = F___pthread_rwlock_tryrdlock(m, v114)
	mBase = m.M
	if v137 != int32(10) {
		goto L30
	} else {
		goto L40
	}
L34:
	;
	goto L33
L35:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 4, 4)))
	if v127 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v128 = base.AtomicFence(m)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 0, 4)))
	if v129 == int32(0) {
		goto L34
	} else {
		goto L37
	}
L37:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 4, 4)))
	if v132 != 0 {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	v133 = base.AtomicFence(m)
	v135 = v122 + int32(2)
	if v135 != 0 {
		v122 = v135
		goto L32
	} else {
		goto L39
	}
L39:
	;
	goto L34
L40:
	;
	goto L41
L41:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 0, 4)))
	v144 = int32(2147483647)
	if v143&v144 != v144 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L30
L43:
	;
	v179 = F___pthread_rwlock_tryrdlock(m, v114)
	mBase = m.M
	if v179 == int32(10) {
		goto L41
	} else {
		goto L53
	}
L44:
	;
	goto L45
L45:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 4, 4)))
	v155 = base.AtomicRmwCmpxchg32(m, v114, int32(4), v151, v151+int32(1))
	if v151 != v155 {
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v157 = int32(-1)
	v159 = base.AtomicRmwCmpxchg32(m, v114, int32(0), v143, v157)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 8, 4)))
	v162 = F___timedwait(m, v114, v157)
	mBase = m.M
	goto L48
L47:
	;
	goto L46
L48:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 4, 4)))
	v170 = base.AtomicRmwCmpxchg32(m, v114, int32(4), v166, v166-int32(1))
	if v166 != v170 {
		goto L48
	} else {
		goto L50
	}
L49:
	;
	if v162 == int32(0) {
		goto L43
	} else {
		goto L51
	}
L50:
	;
	goto L49
L51:
	;
	if v162 != int32(27) {
		goto L30
	} else {
		goto L52
	}
L52:
	;
	goto L43
L53:
	;
	goto L42
L54:
	;
	v189 = int32(27466580)
	goto L58
L55:
	;
	goto L56
L56:
	;
	v223 = v113 + int32(12)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4)))
	if v224 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L57:
	;
	goto L26
L58:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 4, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 0, 4)))
	v201 = int32(1)
	v205 = v200 & int32(2147483647)
	if v205 != v201 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	if v212 != 0 {
		goto L67
	} else {
		goto L68
	}
L60:
	;
	v208 = v200 - v201
	goto L62
L61:
	;
	v208 = int32(0)
	goto L62
L62:
	;
	if v205 != int32(2147483647) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v212 = v208
	goto L65
L64:
	;
	v212 = int32(0)
	goto L65
L65:
	;
	v214 = base.AtomicRmwCmpxchg32(m, v189, int32(0), v200, v212)
	if v214 != v200 {
		goto L58
	} else {
		goto L66
	}
L66:
	;
	goto L59
L67:
	;
	goto L57
L68:
	;
	v216 = int32(0)
	if base.B2i32(v199 == v216)&base.B2i32(v216 <= v200) != 0 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	F___wasilibc_futex_wake_wasix(m, v189, v205)
	mBase = m.M
	goto L67
L70:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v229 != 0 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	v231 = v224
	goto L72
L72:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(28))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(24))), 0, 4))) = int32(8717027)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(16))), 0, 4))) = int32(8717148)
	if v233 != 0 {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	v230 = int32(8772156)
	goto L75
L74:
	;
	v230 = int32(8953159)
	goto L75
L75:
	;
	v231 = v230
	goto L72
L76:
	;
	v249 = v233
	goto L78
L77:
	;
	v249 = int32(8953159)
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(20))), 0, 4))) = v249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 4))) = int32(8928151)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4))) = v231
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = int32(8717149)
	if v232 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v257 = v232
	goto L81
L80:
	;
	v257 = int32(8953159)
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4))) = v257
	v260 = v104 + int32(32)
	v263 = m.G0
	v265 = v263 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4))) = v104
	if v223 == int32(0) {
		v295 = v260
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7404, 4)))
	if v99 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L83:
	;
	v300 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v300)
	goto L82
L84:
	;
	v269 = v104 + int32(544)
	v270 = v260
	v272 = v223
	goto L85
L85:
	;
	if v270 == v269 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v295 = v276
	goto L83
L87:
	;
	v295 = v269
	goto L83
L88:
	;
	goto L89
L89:
	;
	v276 = v270
	v278 = v272
	goto L91
L90:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4))) = v290 + int32(4)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	if v294 != 0 {
		v270 = v276
		v272 = v294
		goto L85
	} else {
		goto L95
	}
L91:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))) = uint8(v281)
	if v281 == int32(0) {
		goto L90
	} else {
		goto L93
	}
L92:
	;
	v295 = v269
	goto L83
L93:
	;
	v285 = int32(1)
	v288 = v276 + v285
	if v288 != v269 {
		v276 = v288
		v278 = v278 + v285
		goto L91
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	goto L86
L96:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466644, 0, 4)))
	if v322 != 0 {
		goto L102
	} else {
		goto L103
	}
L97:
	;
	v310 = v308 << (uint(int32(3)) % 32)
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 16825584, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(16825584))), 4, 4)))
	v318 = v311
	v319 = v314
	v320 = int32(1)
	goto L96
L98:
	;
	v308 = v302
	goto L97
L99:
	;
	goto L100
L100:
	;
	v305 = int32(22)
	if v302 != v305 {
		v318 = v99
		v319 = v100
		v320 = int32(0)
		goto L96
	} else {
		goto L101
	}
L101:
	;
	v308 = v305
	goto L97
L102:
	;
	v323 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7456, 8)))
	v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7448, 8)))
	v327 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4))))
	v328 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4))))
	v338 = v322
	v339 = int32(27466648)
	goto L105
L103:
	;
	goto L104
L104:
	;
	v371 = int32(27466580)
	goto L111
L105:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 8, 4)))
	v353 = m.T0[v352].(func(*base.Module, int32, int32, int64, int32, int32, int64, int64, int32, int32, int32) int32)(m, v338, l0, v327+v328*int64(1000000), v104+int32(32), v295-(v104+int32(32)), v101-v324, v323-v324, v320, v318, v319)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	goto L104
L107:
	;
	return
L108:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	if v356 != 0 {
		v338 = v356
		v339 = v339 + int32(4)
		goto L105
	} else {
		goto L109
	}
L109:
	;
	goto L106
L110:
	;
	goto L26
L111:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 4, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27466580, 0, 4)))
	v383 = int32(1)
	v387 = v382 & int32(2147483647)
	if v387 != v383 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	if v394 != 0 {
		goto L120
	} else {
		goto L121
	}
L113:
	;
	v390 = v382 - v383
	goto L115
L114:
	;
	v390 = int32(0)
	goto L115
L115:
	;
	if v387 != int32(2147483647) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v394 = v390
	goto L118
L117:
	;
	v394 = int32(0)
	goto L118
L118:
	;
	v396 = base.AtomicRmwCmpxchg32(m, v371, int32(0), v382, v394)
	if v396 != v382 {
		goto L111
	} else {
		goto L119
	}
L119:
	;
	goto L112
L120:
	;
	goto L110
L121:
	;
	v398 = int32(0)
	if base.B2i32(v381 == v398)&base.B2i32(v398 <= v382) != 0 {
		goto L120
	} else {
		goto L122
	}
L122:
	;
	F___wasilibc_futex_wake_wasix(m, v371, v387)
	mBase = m.M
	goto L120
L123:
	;
	return
}
func F__Z18mlog_encode_varintPhm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	if base.Ui32(l1) < base.Ui32(int32(128)) {
		v60 = l0
		v61 = l1
	} else {
		if base.Ui32(l1) <= base.Ui32(int32(16511)) {
			v9 = int32(128)
			v10 = l1 - v9
			v14 = int32(base.Ui32(v10)>>(uint(int32(8))%32)) | v9
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v14)
			v60 = l0 + int32(1)
			v61 = v10
		} else {
			if base.Ui32(l1) <= base.Ui32(int32(2113663)) {
				v21 = l1 - int32(16512)
				v25 = int32(base.Ui32(v21)>>(uint(int32(16))%32)) | int32(192)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v25)
				v52 = v21
				v53 = l0
			} else {
				if base.Ui32(l1) <= base.Ui32(int32(270549119)) {
					v30 = l1 - int32(2113664)
					v45 = v30
					v46 = int32(base.Ui32(v30)>>(uint(int32(24))%32)) | int32(-32)
					v47 = l0 + int32(1)
				} else {
					v38 = l1 - int32(270549120)
					v40 = int32(base.Ui32(v38) >> (uint(int32(24)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v40)
					v45 = v38
					v46 = int32(240)
					v47 = l0 + int32(2)
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v46)
				v50 = int32(base.Ui32(v45) >> (uint(int32(16)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v50)
				v52 = v45
				v53 = v47
			}
			v56 = int32(base.Ui32(v52) >> (uint(int32(8)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1, 1))) = uint8(v56)
			v60 = v53 + int32(2)
			v61 = v52
		}
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v61)
	return v60 + int32(1)
}
func F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	if l1 != 0 {
		v6 = F___pthread_mutex_lock(m, int32(27478212))
		mBase = m.M
		v7 = l0
		v8 = l1
		for {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			if v11 == int32(0) {
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
				if v14 == int32(0) {
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
					v19 = v17 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v19
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
					if v21 != int32(2) {
					} else {
						if v19 != 0 {
						} else {
							v25 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27479216, 0, 1))) = uint8(v25)
						}
					}
				}
			}
			v31 = v8 - int32(1)
			if v31 != 0 {
				v7 = v7 + int32(4)
				v8 = v31
				continue
			} else {
				break
			}
			break
		}
		F__ZL12reap_pluginsv(m)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return
		} else {
			v35 = F___pthread_mutex_unlock(m, int32(27478212))
			mBase = m.M
			return
		}
	} else {
		return
	}
}
func F__Z18print_keydup_errorP5TABLEP6st_keym(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 2516, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2344, 4)))
	F__Z18print_keydup_errorP5TABLEP6st_keyPKcm(m, l0, l1, v6, int32(0))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		return
	}
}
func F__Z18seconds2my_decimalbymP10my_decimal(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v19 int64
	_ = v19
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v62 int32
	_ = v62
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v78 int64
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v104 int64
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v137 int64
	_ = v137
	var v144 int32
	_ = v144
	var v148 int64
	_ = v148
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int64
	_ = v171
	var v174 int64
	_ = v174
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v190 int64
	_ = v190
	var v191 int32
	_ = v191
	var v196 int64
	_ = v196
	var v198 int64
	_ = v198
	var v199 int64
	_ = v199
	var v201 int64
	_ = v201
	var v207 int64
	_ = v207
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v222 int64
	_ = v222
	var v229 int64
	_ = v229
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v238 int64
	_ = v238
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v262 int64
	_ = v262
	var v269 int32
	_ = v269
	var v273 int64
	_ = v273
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v298 int64
	_ = v298
	var v301 int64
	_ = v301
	var v305 int32
	_ = v305
	var v306 int64
	_ = v306
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v316 int64
	_ = v316
	var v318 int32
	_ = v318
	var v323 int64
	_ = v323
	var v325 int64
	_ = v325
	var v326 int64
	_ = v326
	var v328 int64
	_ = v328
	var v334 int64
	_ = v334
	var v339 int32
	_ = v339
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v360 int32
	_ = v360
	var v363 int64
	_ = v363
	var v371 int64
	_ = v371
	var v374 int64
	_ = v374
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	v1 = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = l3 + int32(20)
	v19 = int64(base.Ui64(l1) >> (uint(int64(63)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))) = uint8(v19)
	if l1 < int64(0) {
		if l1 == int64(-9223372036854775807-1) {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
			if v26 <= int32(2) {
				v30 = v26
			} else {
				v30 = int32(3)
			}
			v32 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v30*int32(9) - int32(8)
			if v30 == v32 {
			} else {
				v42 = v30 << (uint(int32(2)) % 32)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
				if v30 == int32(1) {
					v360 = v43 + v42
					v363 = int64(-9223372036854775807 - 1)
					v371 = base.I64_div_u_s(v363, int64(1000000000))
					v374 = v371*int64(3294967296) + v363
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360-int32(4))), 0, 4))) = uint32(v374)
				} else {
					v58 = v43 + v42 - int32(8)
					v61 = int64(-9223372036854775807 - 1)
					v62 = v30 & int32(-2)
					for {
						v67 = base.I64_div_u_s(v61, int64(1000000000000000000))
						v68 = int64(3294967296)
						v71 = base.I64_div_u_s(v61, int64(1000000000))
						v72 = v67*v68 + v71
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = uint32(v72)
						v78 = v61 + v71*v68
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(4))), 0, 4))) = uint32(v78)
						v81 = v58 - int32(8)
						v83 = v62 - int32(2)
						if v83 != 0 {
							v58 = v81
							v61 = v67
							v62 = v83
							continue
						} else {
							break
						}
						break
					}
					if v30&int32(1) == int32(0) {
					} else {
						v360 = v81 + int32(8)
						v363 = v67
						v371 = base.I64_div_u_s(v363, int64(1000000000))
						v374 = v371*int64(3294967296) + v363
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360-int32(4))), 0, 4))) = uint32(v374)
					}
				}
			}
		} else {
			v88 = int32(1)
			v90 = int64(0) - l1
			if base.Ui64(int64(1000000000)) <= base.Ui64(v90) {
				v96 = v88
				v97 = v90
				for {
					v104 = base.I64_div_u_s(v97, int64(1000000000))
					v106 = v96 + int32(1)
					if base.Ui64(int64(999999999999999999)) < base.Ui64(v97) {
						v96 = v106
						v97 = v104
						continue
					} else {
						break
					}
					break
				}
				v112 = v106
				v113 = v104
			} else {
				v112 = v88
				v113 = v90
			}
			v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
			if v119 < v112 {
				v122 = v119
			} else {
				v122 = v112
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(0)
			v126 = int32(9)
			v129 = v122*v126 - v126
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v129
			if v113 != int64(0) {
				v135 = v129
				v137 = v113
				for {
					v144 = v135 + int32(1)
					v148 = base.I64_div_u_s(v137, int64(10))
					if base.Ui64(int64(9)) < base.Ui64(v137) {
						v135 = v144
						v137 = v148
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v144
			} else {
			}
			if v122 == int32(0) {
			} else {
				v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
				v165 = v162 + v122<<(uint(int32(2))%32)
				if v122&int32(1) != 0 {
					v169 = v165 - int32(4)
					v171 = base.I64_div_u_s(v90, int64(1000000000))
					v174 = v171*int64(3294967296) - l1
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = uint32(v174)
					v178 = v169
					v179 = v171
					v180 = v122 - int32(1)
				} else {
					v178 = v165
					v179 = v90
					v180 = v122
				}
				if v122 == int32(1) {
				} else {
					v187 = v178 - int32(8)
					v190 = v179
					v191 = v180
					for {
						v196 = base.I64_div_u_s(v190, int64(1000000000))
						v198 = base.I64_div_u_s(v190, int64(1000000000000000000))
						v199 = int64(3294967296)
						v201 = v196 + v198*v199
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = uint32(v201)
						v207 = v196*v199 + v190
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+int32(4))), 0, 4))) = uint32(v207)
						v212 = v191 - int32(2)
						if v212 != 0 {
							v187 = v187 - int32(8)
							v190 = v198
							v191 = v212
							continue
						} else {
							break
						}
						break
					}
				}
			}
		}
	} else {
		if l1 == int64(0) {
			v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
			v351 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 4))) = v351
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))) = uint8(v351)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(1)
		} else {
			v215 = int32(1)
			if base.Ui64(int64(1000000000)) <= base.Ui64(l1) {
				v221 = v215
				v222 = l1
				for {
					v229 = base.I64_div_u_s(v222, int64(1000000000))
					v231 = v221 + int32(1)
					if base.Ui64(int64(999999999999999999)) < base.Ui64(v222) {
						v221 = v231
						v222 = v229
						continue
					} else {
						break
					}
					break
				}
				v237 = v231
				v238 = v229
			} else {
				v237 = v215
				v238 = l1
			}
			v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
			if v244 < v237 {
				v247 = v244
			} else {
				v247 = v237
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(0)
			v251 = int32(9)
			v254 = v247*v251 - v251
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v254
			if v238 != int64(0) {
				v260 = v254
				v262 = v238
				for {
					v269 = v260 + int32(1)
					v273 = base.I64_div_u_s(v262, int64(10))
					if base.Ui64(int64(9)) < base.Ui64(v262) {
						v260 = v269
						v262 = v273
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v269
			} else {
			}
			if v247 == int32(0) {
			} else {
				v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
				v290 = v287 + v247<<(uint(int32(2))%32)
				if v247&int32(1) == int32(0) {
					v305 = v290
					v306 = l1
					v307 = v247
				} else {
					v296 = v290 - int32(4)
					v298 = base.I64_div_u_s(l1, int64(1000000000))
					v301 = v298*int64(3294967296) + l1
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = uint32(v301)
					v305 = v296
					v306 = v298
					v307 = v247 - int32(1)
				}
				if v247 == int32(1) {
				} else {
					v314 = v305 - int32(8)
					v316 = v306
					v318 = v307
					for {
						v323 = base.I64_div_u_s(v316, int64(1000000000))
						v325 = base.I64_div_u_s(v316, int64(1000000000000000000))
						v326 = int64(3294967296)
						v328 = v323 + v325*v326
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4))) = uint32(v328)
						v334 = v323*v326 + v316
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314+int32(4))), 0, 4))) = uint32(v334)
						v339 = v318 - int32(2)
						if v339 != 0 {
							v314 = v314 - int32(8)
							v316 = v325
							v318 = v339
							continue
						} else {
							break
						}
						break
					}
				}
			}
		}
	}
	if l2 != 0 {
		v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
		v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v392 = base.I32_div_s(v388-int32(1), int32(9))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387+v392<<(uint(int32(2))%32)+int32(4))), 0, 4))) = l2 * int32(1000)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(6)
	} else {
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))) = uint8(v1)
	return l3
}

package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F_DecodeAsymKey_Assign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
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
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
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
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	v11 = int32(0)
	v15 = m.G0
	v16 = int32(336)
	v17 = v15 - v16
	m.G0 = v17
	base.MemoryFill(m, v17, v11, v16)
	v22 = int32(-173)
	if l0 == v11 {
		v155 = v22
	} else {
		if l1 == int32(0) {
			v155 = v22
		} else {
			if l2 == int32(0) {
				v155 = v22
			} else {
				if l4 != 0 {
					v30 = l3
				} else {
					v30 = int32(1)
				}
				if v30 == int32(0) {
					v155 = v22
				} else {
					v33 = int32(0)
					if base.B2i32(l4 == v33)&base.B2i32(l3 != v33) != 0 {
						v155 = v22
					} else {
						if l5 == int32(0) {
							v155 = v22
						} else {
							if l6 == int32(0) {
								v155 = v22
							} else {
								if l7 == int32(0) {
									v155 = v22
								} else {
									if l8 == int32(0) {
										v155 = v22
									} else {
										if l9 == int32(0) {
											v155 = v22
										} else {
											v48 = int32(0)
											v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4)))
											if v49 <= int32(2058777634) {
												switch v49 - int32(2025223203) {
												case 0:
													v72 = int32(15940108)
													v74 = int32(9)
													v75 = v72
												case 1, 2, 3, 4:
													v74 = v48
													v75 = v11
												case 5:
													v72 = int32(15940117)
													v74 = int32(9)
													v75 = v72
												default:
													if v49 != int32(826901527) {
														v74 = v48
														v75 = v11
													} else {
														v74 = int32(7)
														v75 = int32(15940126)
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 4))) = v75
												v77 = int32(6)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 108, 1))) = uint8(v77)
												v81 = v74
												v83 = v17 + int32(96)
											} else {
												if v49 == int32(2058777635) {
													v72 = int32(15940136)
													v74 = int32(9)
													v75 = v72
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 4))) = v75
													v77 = int32(6)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 108, 1))) = uint8(v77)
													v81 = v74
													v83 = v17 + int32(96)
												} else {
													if v49 == int32(2140104148) {
														v74 = int32(3)
														v75 = int32(15940133)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 4))) = v75
														v77 = int32(6)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 108, 1))) = uint8(v77)
														v81 = v74
														v83 = v17 + int32(96)
													} else {
														if v49 != int32(2147483647) {
															v74 = v48
															v75 = v11
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 4))) = v75
															v77 = int32(6)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 108, 1))) = uint8(v77)
															v81 = v74
															v83 = v17 + int32(96)
														} else {
															v81 = int32(2)
															v83 = v17 + int32(100)
														}
													}
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v81
											v88 = F_GetASN_Items(m, int32(15942240), v17, int32(12), int32(1), l0, l1, l2)
											mBase = m.M
											if v88 == int32(0) {
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4)))
												if v91 != int32(2147483647) {
												} else {
													v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v94
												}
												v105 = int32(0)
												v109 = base.B2i32(l3 != v105) & base.B2i32(l4 != v105)
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 152, 4)))
												if v110 != 0 {
													if v109 != 0 {
														v111 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v111
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v111
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v110
													v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 4)))
													v142 = v116
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v142
													v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 320, 4)))
													if v144 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v144
														v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 316, 4)))
														v150 = v146
													} else {
														v147 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v147
														v150 = v147
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v150
													v155 = int32(0)
												} else {
													v117 = int32(0)
													v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 180, 4)))
													if base.B2i32(v118 != v117)&v109 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v118
														v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 176, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v123
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
														v142 = v117
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v142
														v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 320, 4)))
														if v144 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v144
															v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 316, 4)))
															v150 = v146
														} else {
															v147 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v147
															v150 = v147
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v150
														v155 = int32(0)
													} else {
														v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 208, 4)))
														v128 = int32(0)
														if base.B2i32(v127 != v128)&v109 == v128 {
															v155 = int32(-140)
														} else {
															v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 236, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v134
															v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 232, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v136
															v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 264, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v138
															v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 260, 4)))
															v142 = v140
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v142
															v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 320, 4)))
															if v144 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v144
																v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 316, 4)))
																v150 = v146
															} else {
																v147 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v147
																v150 = v147
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v150
															v155 = int32(0)
														}
													}
												}
											} else {
												v100 = int32(0)
												v101 = F_GetASN_Items(m, int32(15942260), v17+int32(140), int32(5), v100, l0, l1, l2)
												mBase = m.M
												if v101 == v100 {
													v105 = int32(0)
													v109 = base.B2i32(l3 != v105) & base.B2i32(l4 != v105)
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 152, 4)))
													if v110 != 0 {
														if v109 != 0 {
															v111 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v111
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v111
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v110
														v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 4)))
														v142 = v116
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v142
														v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 320, 4)))
														if v144 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v144
															v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 316, 4)))
															v150 = v146
														} else {
															v147 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v147
															v150 = v147
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v150
														v155 = int32(0)
													} else {
														v117 = int32(0)
														v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 180, 4)))
														if base.B2i32(v118 != v117)&v109 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v118
															v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 176, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v123
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
															v142 = v117
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v142
															v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 320, 4)))
															if v144 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v144
																v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 316, 4)))
																v150 = v146
															} else {
																v147 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v147
																v150 = v147
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v150
															v155 = int32(0)
														} else {
															v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 208, 4)))
															v128 = int32(0)
															if base.B2i32(v127 != v128)&v109 == v128 {
																v155 = int32(-140)
															} else {
																v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 236, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v134
																v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 232, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v136
																v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 264, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v138
																v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 260, 4)))
																v142 = v140
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v142
																v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 320, 4)))
																if v144 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v144
																	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 316, 4)))
																	v150 = v146
																} else {
																	v147 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v147
																	v150 = v147
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v150
																v155 = int32(0)
															}
														}
													}
												} else {
													v155 = int32(-140)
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
	m.G0 = v17 + int32(336)
	return v155
}
func F_DecodeExtensionType(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v34 int32
	_ = v34
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v69 int32
	_ = v69
	var v79 int32
	_ = v79
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v116 int32
	_ = v116
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int64
	_ = v200
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v272 int32
	_ = v272
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v314 int32
	_ = v314
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v491 int32
	_ = v491
	var v503 int32
	_ = v503
	var v517 int32
	_ = v517
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v584 int32
	_ = v584
	var v597 int32
	_ = v597
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v620 int32
	_ = v620
	var v634 int32
	_ = v634
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v687 int32
	_ = v687
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v740 int32
	_ = v740
	var v747 int32
	_ = v747
	var v749, v749__h uint64
	_, _ = v749, v749__h
	var v754 int32
	_ = v754
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v779 int32
	_ = v779
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v804 int32
	_ = v804
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v817, v817__h uint64
	_, _ = v817, v817__h
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v834 int32
	_ = v834
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v856 int32
	_ = v856
	var v860 int32
	_ = v860
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v881 int32
	_ = v881
	var v883, v883__h uint64
	_, _ = v883, v883__h
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v894 int32
	_ = v894
	var v901 int32
	_ = v901
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v923 int32
	_ = v923
	var v927 int32
	_ = v927
	var v942 int32
	_ = v942
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v948 int32
	_ = v948
	var v952 int32
	_ = v952
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v960 int32
	_ = v960
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v980 int32
	_ = v980
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v992 int32
	_ = v992
	var v995 int32
	_ = v995
	var v1001 int32
	_ = v1001
	var v1014 int32
	_ = v1014
	var v1018 int32
	_ = v1018
	var v1024 int32
	_ = v1024
	var v1028 int32
	_ = v1028
	var v1035 int32
	_ = v1035
	var v1039 int32
	_ = v1039
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1061 int32
	_ = v1061
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1073 int32
	_ = v1073
	var v1078 int32
	_ = v1078
	var v1095 int32
	_ = v1095
	var v1099 int32
	_ = v1099
	var v1107 int32
	_ = v1107
	var v1115 int32
	_ = v1115
	var v1119 int32
	_ = v1119
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1136 int32
	_ = v1136
	var v1138, v1138__h uint64
	_, _ = v1138, v1138__h
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1156 int32
	_ = v1156
	var v1160 int32
	_ = v1160
	var v1163 int32
	_ = v1163
	var v1178 int32
	_ = v1178
	var v1183 int32
	_ = v1183
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1203 int32
	_ = v1203
	var v1205, v1205__h uint64
	_, _ = v1205, v1205__h
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1223 int32
	_ = v1223
	var v1227 int32
	_ = v1227
	var v1230 int32
	_ = v1230
	var v1245 int32
	_ = v1245
	var v1249 int32
	_ = v1249
	var v1285 int32
	_ = v1285
	var v1307 int32
	_ = v1307
	var v1320 int32
	_ = v1320
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1345 int32
	_ = v1345
	var v1352 int32
	_ = v1352
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1361 int32
	_ = v1361
	var v1374 int32
	_ = v1374
	var v1376 int32
	_ = v1376
	var v1379 int32
	_ = v1379
	var v1383 int32
	_ = v1383
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1399 int32
	_ = v1399
	var v1414 int32
	_ = v1414
	var v1419 int32
	_ = v1419
	var v1425 int32
	_ = v1425
	var v1429 int32
	_ = v1429
	var v1439 int32
	_ = v1439
	var v1451 int32
	_ = v1451
	var v1456 int32
	_ = v1456
	var v1458 int32
	_ = v1458
	var v1460 int32
	_ = v1460
	var v1470 int32
	_ = v1470
	var v1473 int32
	_ = v1473
	var v1474 int32
	_ = v1474
	var v1477 int32
	_ = v1477
	var v1483 int32
	_ = v1483
	var v1498 int32
	_ = v1498
	var v1500 int32
	_ = v1500
	var v1504 int32
	_ = v1504
	var v1518 int32
	_ = v1518
	var v1520 int32
	_ = v1520
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1542 int32
	_ = v1542
	var v1546 int32
	_ = v1546
	var v1548 int32
	_ = v1548
	var v1549 int32
	_ = v1549
	var v1553 int32
	_ = v1553
	var v1567 int32
	_ = v1567
	var v1568 int32
	_ = v1568
	var v1573 int32
	_ = v1573
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1585 int32
	_ = v1585
	var v1588 int32
	_ = v1588
	var v1594 int32
	_ = v1594
	var v1607 int32
	_ = v1607
	var v1611 int32
	_ = v1611
	var v1617 int32
	_ = v1617
	var v1621 int32
	_ = v1621
	var v1631 int32
	_ = v1631
	var v1634 int32
	_ = v1634
	var v1647 int32
	_ = v1647
	var v1649 int32
	_ = v1649
	var v1654 int32
	_ = v1654
	var v1659 int32
	_ = v1659
	var v1662 int32
	_ = v1662
	var v1663 int32
	_ = v1663
	var v1666 int32
	_ = v1666
	var v1674 int32
	_ = v1674
	var v1691 int32
	_ = v1691
	var v1692 int32
	_ = v1692
	var v1694 int32
	_ = v1694
	var v1711 int32
	_ = v1711
	var v1714 int32
	_ = v1714
	var v1727 int32
	_ = v1727
	var v1732 int32
	_ = v1732
	var v1740 int32
	_ = v1740
	var v1750 int32
	_ = v1750
	var v1753 int32
	_ = v1753
	var v1763 int32
	_ = v1763
	var v1764 int32
	_ = v1764
	var v1767 int32
	_ = v1767
	var v1770 int32
	_ = v1770
	var v1771 int32
	_ = v1771
	var v1772 int32
	_ = v1772
	var v1776 int32
	_ = v1776
	var v1777 int32
	_ = v1777
	var v1780 int32
	_ = v1780
	var v1783 int32
	_ = v1783
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1790 int32
	_ = v1790
	var v1795 int32
	_ = v1795
	var v1806 int32
	_ = v1806
	var v1815 int32
	_ = v1815
	var v1818 int32
	_ = v1818
	var v1822, v1822__h uint64
	_, _ = v1822, v1822__h
	var v1827 int32
	_ = v1827
	var v1844 int32
	_ = v1844
	var v1845 int32
	_ = v1845
	var v1847 int32
	_ = v1847
	var v1850 int32
	_ = v1850
	var v1853 int32
	_ = v1853
	var v1860 int32
	_ = v1860
	var v1868 int32
	_ = v1868
	var v1872 int32
	_ = v1872
	var v1879 int32
	_ = v1879
	var v1882 int32
	_ = v1882
	var v1883 int32
	_ = v1883
	var v1884 int32
	_ = v1884
	var v1888 int32
	_ = v1888
	var v1901 int32
	_ = v1901
	var v1903 int32
	_ = v1903
	var v1906 int32
	_ = v1906
	var v1910 int32
	_ = v1910
	var v1911 int32
	_ = v1911
	var v1912 int32
	_ = v1912
	var v1913 int32
	_ = v1913
	var v1924 int32
	_ = v1924
	var v1941 int32
	_ = v1941
	var v1946 int32
	_ = v1946
	var v1952 int32
	_ = v1952
	var v1956 int32
	_ = v1956
	var v1966 int32
	_ = v1966
	var v1978 int32
	_ = v1978
	var v1981 int32
	_ = v1981
	var v1985 int32
	_ = v1985
	var v1989 int32
	_ = v1989
	var v1997 int32
	_ = v1997
	var v2000 int32
	_ = v2000
	var v2001 int32
	_ = v2001
	var v2004 int32
	_ = v2004
	var v2010 int32
	_ = v2010
	var v2023 int32
	_ = v2023
	var v2027 int32
	_ = v2027
	var v2033 int32
	_ = v2033
	var v2043 int32
	_ = v2043
	var v2047 int32
	_ = v2047
	var v2062 int32
	_ = v2062
	var v2065 int32
	_ = v2065
	var v2068 int32
	_ = v2068
	var v2070 int32
	_ = v2070
	var v2071, v2071__h uint64
	_, _ = v2071, v2071__h
	var v2075 int32
	_ = v2075
	var v2077 int32
	_ = v2077
	var v2079 int32
	_ = v2079
	var v2083 int32
	_ = v2083
	var v2086 int32
	_ = v2086
	var v2089 int32
	_ = v2089
	var v2090 int32
	_ = v2090
	var v2091 int32
	_ = v2091
	var v2102 int32
	_ = v2102
	var v2129 int32
	_ = v2129
	var v2134 int32
	_ = v2134
	var v2142 int32
	_ = v2142
	var v2146 int32
	_ = v2146
	var v2148 int32
	_ = v2148
	var v2151 int32
	_ = v2151
	var v2152 int32
	_ = v2152
	var v2162 int32
	_ = v2162
	var v2163 int32
	_ = v2163
	var v2164 int32
	_ = v2164
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2170 int32
	_ = v2170
	var v2174, v2174__h uint64
	_, _ = v2174, v2174__h
	var v2179 int32
	_ = v2179
	var v2188 int32
	_ = v2188
	var v2189 int32
	_ = v2189
	var v2191 int32
	_ = v2191
	var v2192 int32
	_ = v2192
	var v2194 int32
	_ = v2194
	var v2195 int32
	_ = v2195
	var v2196 int32
	_ = v2196
	var v2198 int32
	_ = v2198
	var v2199 int32
	_ = v2199
	var v2200 int32
	_ = v2200
	var v2203 int32
	_ = v2203
	var v2205 int32
	_ = v2205
	var v2207 int32
	_ = v2207
	var v2208 int32
	_ = v2208
	var v2209 int32
	_ = v2209
	var v2210 int32
	_ = v2210
	var v2212 int32
	_ = v2212
	var v2213 int32
	_ = v2213
	var v2215 int32
	_ = v2215
	var v2222 int32
	_ = v2222
	var v2225 int32
	_ = v2225
	var v2227 int32
	_ = v2227
	var v2228, v2228__h uint64
	_, _ = v2228, v2228__h
	var v2231 int32
	_ = v2231
	var v2233 int32
	_ = v2233
	var v2235 int32
	_ = v2235
	var v2239 int32
	_ = v2239
	var v2242 int32
	_ = v2242
	var v2245 int32
	_ = v2245
	var v2246 int32
	_ = v2246
	var v2247 int32
	_ = v2247
	var v2259 int32
	_ = v2259
	var v2271 int32
	_ = v2271
	var v2275 int32
	_ = v2275
	var v2288 int32
	_ = v2288
	var v2298 int32
	_ = v2298
	v7 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(240)
	m.G0 = v20
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	goto L3
L2:
	;
	goto L3
L3:
	;
	if l2 <= int32(2145394089) {
		goto L18
	} else {
		goto L19
	}
L4:
	;
	m.G0 = v20 + int32(240)
	return v2298
L5:
	;
	v2298 = int32(0)
	goto L4
L6:
	;
	v2288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v2288 & int32(-49)
	goto L5
L7:
	;
	v2134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	if v2134&int32(4) != 0 {
		goto L461
	} else {
		goto L462
	}
L8:
	;
	v1860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	if v1860&int32(2) != 0 {
		goto L407
	} else {
		goto L408
	}
L9:
	;
	if l3 != 0 {
		goto L401
	} else {
		goto L402
	}
L10:
	;
	if l3 != 0 {
		goto L398
	} else {
		goto L399
	}
L11:
	;
	v1740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	if v1740&int32(8) != 0 {
		goto L378
	} else {
		goto L379
	}
L12:
	;
	v1732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	if v1732&int32(65536) != 0 {
		goto L375
	} else {
		goto L376
	}
L13:
	;
	v2298 = int32(-140)
	goto L4
L14:
	;
	v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	if v1334&int32(4096) != 0 {
		goto L301
	} else {
		goto L302
	}
L15:
	;
	if l5 != 0 {
		goto L295
	} else {
		goto L296
	}
L16:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	if v517&int32(32768) != 0 {
		goto L139
	} else {
		goto L140
	}
L17:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	if v206&int32(1024) != 0 {
		goto L79
	} else {
		goto L80
	}
L18:
	;
	if l2 <= int32(2145066409) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	if l2 <= int32(2146311593) {
		goto L36
	} else {
		goto L37
	}
L21:
	;
	if l2 == int32(67109166) {
		goto L17
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if l2 == int32(2145066410) {
		goto L14
	} else {
		goto L28
	}
L24:
	;
	if l2 == int32(2143886762) {
		goto L12
	} else {
		goto L25
	}
L25:
	;
	if l2 != int32(2145000874) {
		goto L15
	} else {
		goto L26
	}
L26:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	if v34&int32(256) == int32(0) {
		goto L10
	} else {
		goto L27
	}
L27:
	;
	v2298 = int32(-144)
	goto L4
L28:
	;
	if l2 == int32(2145131946) {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	if l2 != int32(2145328554) {
		goto L15
	} else {
		goto L30
	}
L30:
	;
	if l3 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v48 = int32(-160)
	goto L33
L32:
	;
	v48 = int32(0)
	goto L33
L33:
	;
	v2298 = v48
	goto L4
L34:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	if v169&int32(512) != 0 {
		goto L70
	} else {
		goto L71
	}
L35:
	;
	if l3 != 0 {
		goto L53
	} else {
		goto L54
	}
L36:
	;
	if l2 == int32(2145394090) {
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	if l2 <= int32(2146508201) {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	if l2 == int32(2145459626) {
		goto L11
	} else {
		goto L40
	}
L40:
	;
	if l2 != int32(2146180522) {
		goto L15
	} else {
		goto L41
	}
L41:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	if v57&int32(2048) == int32(0) {
		goto L35
	} else {
		goto L42
	}
L42:
	;
	v2298 = int32(-144)
	goto L4
L43:
	;
	if l2 == int32(2146311594) {
		goto L16
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	if l2 == int32(2146508202) {
		goto L8
	} else {
		goto L49
	}
L46:
	;
	if l2 != int32(2146442666) {
		goto L15
	} else {
		goto L47
	}
L47:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	if v69&int32(128) == int32(0) {
		goto L9
	} else {
		goto L48
	}
L48:
	;
	v2298 = int32(-144)
	goto L4
L49:
	;
	if l2 != int32(2146795800) {
		goto L15
	} else {
		goto L50
	}
L50:
	;
	v79 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 236, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v79
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = int64(0)
	v85, v85__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v20, v79, v85, v85__h)
	v93 = F_GetASN_Items(m, int32(15939932), v20, int32(1), v79, l0, v20+int32(236), l1)
	mBase = m.M
	if v93 != 0 {
		goto L13
	} else {
		goto L51
	}
L51:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 236, 4)))
	if base.Ui32(l1) <= base.Ui32(v94) {
		goto L13
	} else {
		goto L52
	}
L52:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v94)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1244, 1))) = uint8(v97)
	v2298 = int32(0)
	goto L4
L53:
	;
	v104 = int32(1050624)
	goto L55
L54:
	;
	v104 = int32(2048)
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v57&int32(-1050625) | v104
	v107 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 228, 2))) = uint16(v107)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 236, 4))) = v107
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 234, 1))) = uint8(v107)
	base.MemoryFill(m, v20, v107, int32(84))
	v116 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 1))) = uint8(v116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v20 + int32(234)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4))) = v20 + int32(228)
	v129 = F_GetASN_Items(m, int32(15940772), v20, int32(3), int32(1), l0, v20+int32(236), l1)
	mBase = m.M
	if v129 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v2298 = int32(-140)
	goto L4
L57:
	;
	if v129 == int32(0) {
		goto L6
	} else {
		goto L69
	}
L58:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v130 == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4)))
	v134 = int32(0)
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 234, 1))))
	if base.B2i32(v133 == v134)|base.B2i32(v136 != v134) == v134 {
		goto L56
	} else {
		goto L60
	}
L60:
	;
	v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 228, 2))))
	if base.Ui32(int32(127)) < base.Ui32(v142) {
		goto L56
	} else {
		goto L61
	}
L61:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4)))
	if v150 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v151 = int32(32)
	goto L64
L63:
	;
	v151 = int32(0)
	goto L64
L64:
	;
	if v136&int32(255) != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v156 = int32(16)
	goto L67
L66:
	;
	v156 = int32(0)
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v145&int32(-49) | (v151 | v156)
	if v150 == int32(0) {
		goto L5
	} else {
		goto L68
	}
L68:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1004, 2))) = uint16(v142)
	v2298 = int32(0)
	goto L4
L69:
	;
	goto L56
L70:
	;
	v2298 = int32(-144)
	goto L4
L71:
	;
	goto L72
L72:
	;
	if l3 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v177 = int32(262656)
	goto L75
L74:
	;
	v177 = int32(512)
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v169&int32(-262657) | v177
	v180 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 236, 4))) = v180
	base.MemoryFill(m, v20, v180, int32(224))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 928, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 924, 4))) = l0
	v187 = int32(11)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 136, 1))) = uint8(v187)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 120, 4))) = int32(15940800)
	v196 = F_GetASN_Items(m, int32(15942624), v20, int32(8), v180, l0, v20+int32(236), l1)
	mBase = m.M
	if v196 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v2298 = v196 >> (uint(int32(31)) % 32) & int32(-140)
	goto L4
L77:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 137, 1))))
	if v197 != int32(134) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 120, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 932, 8))) = v200
	goto L76
L79:
	;
	v2298 = int32(-144)
	goto L4
L80:
	;
	goto L81
L81:
	;
	if l3 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v214 = int32(525312)
	goto L84
L83:
	;
	v214 = int32(1024)
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v206&int32(-525313) | v214
	if l3 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v2298 = int32(-160)
	goto L4
L86:
	;
	goto L87
L87:
	;
	v218 = m.G0
	v220 = v218 - int32(96)
	m.G0 = v220
	v222 = int32(-140)
	if l1 == int32(0) {
		v503 = v222
		goto L88
	} else {
		goto L89
	}
L88:
	;
	m.G0 = v220 + int32(96)
	v2298 = v503 >> (uint(int32(31)) % 32) & int32(-140)
	goto L4
L89:
	;
	if l1 == int32(1) {
		v503 = v222
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v227 != int32(48) {
		v503 = v222
		goto L88
	} else {
		goto L91
	}
L91:
	;
	v230 = int32(2)
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v232 = base.I32_extend8_s(v231)
	if v232 < int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v236 = v231 & int32(127)
	if v232 != int32(-128) {
		goto L98
	} else {
		goto L99
	}
L93:
	;
	v391 = v230
	v395 = v231
	goto L94
L94:
	;
	if v391+v395 != l1 {
		v503 = v222
		goto L88
	} else {
		goto L120
	}
L95:
	;
	if v375 < int32(0) {
		v503 = v222
		goto L88
	} else {
		goto L118
	}
L96:
	;
	v260 = int32(3)
	v261 = v231 & v260
	if base.Ui32(v236-int32(1)) < base.Ui32(v260) {
		goto L108
	} else {
		goto L109
	}
L97:
	;
	v254 = int32(3)
	if base.Ui32(l1) < base.Ui32(v254) {
		v503 = v222
		goto L88
	} else {
		goto L105
	}
L98:
	;
	if v236 == int32(1) {
		goto L97
	} else {
		goto L101
	}
L99:
	;
	v249 = v7
	goto L100
L100:
	;
	v251 = v236 + int32(2)
	if base.Ui32(l1) < base.Ui32(v251) {
		v503 = v222
		goto L88
	} else {
		goto L103
	}
L101:
	;
	if base.Ui32(int32(4)) < base.Ui32(v236) {
		v503 = v222
		goto L88
	} else {
		goto L102
	}
L102:
	;
	v249 = int32(1) << (uint(v236<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L100
L103:
	;
	if v236 != 0 {
		v258 = v251
		v259 = v249
		goto L96
	} else {
		goto L104
	}
L104:
	;
	v371 = v230
	v375 = int32(0)
	v377 = v249
	goto L95
L105:
	;
	v258 = v254
	v259 = int32(128)
	goto L96
L106:
	;
	v371 = v258
	v375 = v358
	v377 = v259
	goto L95
L107:
	;
	v329 = v326 + l0
	v333 = v314
	v339 = v261
	goto L115
L108:
	;
	v314 = int32(0)
	v326 = int32(2)
	goto L107
L109:
	;
	goto L110
L110:
	;
	v272 = int32(0)
	goto L111
L111:
	;
	v289 = v272 + int32(4)
	if v231&int32(124) != v289 {
		v272 = v289
		goto L111
	} else {
		goto L113
	}
L112:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+l0-int32(2))), 0, 4)))
	v300 = int32(8)
	v304 = int32(base.Ui32((v294^base.I32_rotr(v294, int32(16)))&int32(-16711936))>>(uint(v300)%32)) ^ base.I32_rotr(v294, v300)
	if v261 == int32(0) {
		v358 = v304
		goto L106
	} else {
		goto L114
	}
L113:
	;
	goto L112
L114:
	;
	v314 = v304
	v326 = v272 + int32(6)
	goto L107
L115:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 1))))
	v348 = v345 | v333<<(uint(int32(8))%32)
	v349 = int32(1)
	v352 = v339 - v349
	if v352 != 0 {
		v329 = v329 + v349
		v333 = v348
		v339 = v352
		goto L115
	} else {
		goto L117
	}
L116:
	;
	v358 = v348
	goto L106
L117:
	;
	goto L116
L118:
	;
	if base.Ui32(v375) < base.Ui32(v377) {
		v503 = v222
		goto L88
	} else {
		goto L119
	}
L119:
	;
	v391 = v371
	v395 = v375
	goto L94
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 92, 4))) = v391
	if base.Ui32(l1) <= base.Ui32(v391) {
		v503 = int32(0)
		goto L88
	} else {
		goto L121
	}
L121:
	;
	goto L122
L122:
	;
	v431 = int32(0)
	base.MemoryFill(m, v220, v431, int32(84))
	v434 = int32(11)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 80, 1))) = uint8(v434)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 44, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 64, 4))) = int32(15940800)
	v445 = F_GetASN_Items(m, int32(15942656), v220, int32(3), v431, l0, v220+int32(92), l1)
	mBase = m.M
	if v445 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v503 = v445
	goto L88
L124:
	;
	if v445 != 0 {
		v503 = v445
		goto L88
	} else {
		goto L137
	}
L125:
	;
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 81, 1))))
	if v446 != int32(134) {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 48, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 68, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 64, 4)))
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1416, 1))))
	v454 = v452 & int32(127)
	if base.Ui32(v454) <= base.Ui32(int32(7)) {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1416, 1))) = uint8(v474)
	if v449 != int32(120652078) {
		goto L131
	} else {
		goto L132
	}
L128:
	;
	v459 = l4 + int32(1320) + v454*int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 8, 4))) = v450
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 4, 4))) = v451
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1416, 1))))
	v474 = (v463+int32(1))&int32(127) | v463&int32(-128)
	goto L127
L129:
	;
	goto L130
L130:
	;
	v474 = v452 | int32(-128)
	goto L127
L131:
	;
	if v449 != int32(70320430) {
		goto L124
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 916, 4)))
	if v483 != 0 {
		goto L124
	} else {
		goto L136
	}
L134:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 908, 4)))
	if v480 != 0 {
		goto L124
	} else {
		goto L135
	}
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 912, 4))) = v450
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 908, 4))) = v451
	goto L124
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 920, 4))) = v450
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 916, 4))) = v451
	goto L124
L137:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 92, 4)))
	if base.Ui32(v491) < base.Ui32(l1) {
		goto L122
	} else {
		goto L138
	}
L138:
	;
	goto L123
L139:
	;
	v2298 = int32(-144)
	goto L4
L140:
	;
	goto L141
L141:
	;
	if l3 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v525 = int32(4194304)
	goto L144
L143:
	;
	v525 = int32(0)
	goto L144
L144:
	;
	v526 = v517&int32(-4227073) | v525
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v526 | int32(32768)
	v530 = int32(-140)
	if l1 == int32(0) {
		v2298 = v530
		goto L4
	} else {
		goto L145
	}
L145:
	;
	if l1 == int32(1) {
		v2298 = v530
		goto L4
	} else {
		goto L146
	}
L146:
	;
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v535 != int32(48) {
		v2298 = v530
		goto L4
	} else {
		goto L147
	}
L147:
	;
	v538 = int32(2)
	v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v540 = base.I32_extend8_s(v539)
	if v540 < int32(0) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v544 = v539 & int32(127)
	if v540 != int32(-128) {
		goto L154
	} else {
		goto L155
	}
L149:
	;
	v701 = v539
	v703 = v538
	goto L150
L150:
	;
	if v701+v703 != l1 {
		v2298 = v530
		goto L4
	} else {
		goto L176
	}
L151:
	;
	if v681 < int32(0) {
		v2298 = v530
		goto L4
	} else {
		goto L174
	}
L152:
	;
	v568 = int32(3)
	v569 = v539 & v568
	if base.Ui32(v544-int32(1)) < base.Ui32(v568) {
		goto L164
	} else {
		goto L165
	}
L153:
	;
	v562 = int32(3)
	if base.Ui32(l1) < base.Ui32(v562) {
		v2298 = v530
		goto L4
	} else {
		goto L161
	}
L154:
	;
	if v544 == int32(1) {
		goto L153
	} else {
		goto L157
	}
L155:
	;
	v557 = v7
	goto L156
L156:
	;
	v559 = v544 + int32(2)
	if base.Ui32(l1) < base.Ui32(v559) {
		v2298 = v530
		goto L4
	} else {
		goto L159
	}
L157:
	;
	if base.Ui32(int32(4)) < base.Ui32(v544) {
		v2298 = v530
		goto L4
	} else {
		goto L158
	}
L158:
	;
	v557 = int32(1) << (uint(v544<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L156
L159:
	;
	if v544 != 0 {
		v566 = v559
		v567 = v557
		goto L152
	} else {
		goto L160
	}
L160:
	;
	v681 = int32(0)
	v683 = v538
	v687 = v557
	goto L151
L161:
	;
	v566 = v562
	v567 = int32(128)
	goto L152
L162:
	;
	v681 = v664
	v683 = v566
	v687 = v567
	goto L151
L163:
	;
	v639 = v620
	v641 = v634 + l0
	v643 = v569
	goto L171
L164:
	;
	v620 = int32(0)
	v634 = int32(2)
	goto L163
L165:
	;
	goto L166
L166:
	;
	v584 = int32(0)
	goto L167
L167:
	;
	v597 = v584 + int32(4)
	if v539&int32(124) != v597 {
		v584 = v597
		goto L167
	} else {
		goto L169
	}
L168:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v597-int32(2))), 0, 4)))
	v608 = int32(8)
	v612 = int32(base.Ui32((v602^base.I32_rotr(v602, int32(16)))&int32(-16711936))>>(uint(v608)%32)) ^ base.I32_rotr(v602, v608)
	if v569 == int32(0) {
		v664 = v612
		goto L162
	} else {
		goto L170
	}
L169:
	;
	goto L168
L170:
	;
	v620 = v612
	v634 = v584 + int32(6)
	goto L163
L171:
	;
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 1))))
	v656 = v653 | v639<<(uint(int32(8))%32)
	v657 = int32(1)
	v660 = v643 - v657
	if v660 != 0 {
		v639 = v656
		v641 = v641 + v657
		v643 = v660
		goto L171
	} else {
		goto L173
	}
L172:
	;
	v664 = v656
	goto L162
L173:
	;
	goto L172
L174:
	;
	if base.Ui32(v681) < base.Ui32(v687) {
		v2298 = v530
		goto L4
	} else {
		goto L175
	}
L175:
	;
	v701 = v681
	v703 = v683
	goto L150
L176:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 236, 4))) = v703
	if v701 == int32(0) {
		v2298 = v530
		goto L4
	} else {
		goto L177
	}
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v526 | int32(32832)
	v724 = l4 + int32(52)
	v726 = l4 + int32(48)
	v728 = l4 + int32(44)
	v740 = int32(1)
	goto L178
L178:
	;
	v747 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v747
	v749, v749__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v20, v747, v749, v749__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = int64(0)
	v754 = int32(11)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 1))) = uint8(v754)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(15940800)
	v763 = F_GetASN_Items(m, int32(15940810), v20, int32(1), v747, l0, v20+int32(236), l1)
	mBase = m.M
	if v763 != 0 {
		v2298 = v763
		goto L4
	} else {
		goto L180
	}
L179:
	;
	v2298 = int32(-161)
	goto L4
L180:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 236, 4)))
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v766 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 25, 1))))
	switch v766 - int32(129) {
	case 0:
		goto L187
	case 1:
		goto L185
	default:
		goto L184
	case 5:
		goto L188
	case 35:
		goto L186
	}
L181:
	;
	if base.B2i32(v740 == int32(1024)) == int32(0) {
		v740 = v740 + int32(1)
		goto L178
	} else {
		goto L294
	}
L182:
	;
	F_wolfSSL_Free(m, v1307)
	mBase = m.M
	v1320 = m.ExcPending
	if v1320 != 0 {
		goto L199
	} else {
		goto L293
	}
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 236, 4))) = v1285
	if base.Ui32(v1285) < base.Ui32(l1) {
		goto L181
	} else {
		goto L292
	}
L184:
	;
	v1285 = v765 + v764
	goto L183
L185:
	;
	v1198 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v1199 = m.ExcPending
	if v1199 != 0 {
		goto L199
	} else {
		goto L277
	}
L186:
	;
	v942 = int32(-140)
	v944 = v764 + int32(1)
	v945 = v765 + v764
	if base.Ui32(v945) < base.Ui32(v944) {
		v2298 = v942
		goto L4
	} else {
		goto L230
	}
L187:
	;
	v876 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v877 = m.ExcPending
	if v877 != 0 {
		goto L199
	} else {
		goto L215
	}
L188:
	;
	v769 = int32(-161)
	if v765 <= int32(0) {
		v2298 = v769
		goto L4
	} else {
		goto L189
	}
L189:
	;
	v772 = l0 + v764
	v779 = int32(0)
	goto L190
L190:
	;
	v792 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772+v779)), 0, 1))))
	switch v792 - int32(47) {
	case 0:
		goto L194
	default:
		v795 = v779
		goto L193
	case 11:
		v799 = v779
		goto L192
	}
L191:
	;
	if v799 == int32(0) {
		v2298 = v769
		goto L4
	} else {
		goto L196
	}
L192:
	;
	goto L191
L193:
	;
	v797 = v795 + int32(1)
	if v797 < v765 {
		v779 = v797
		goto L190
	} else {
		goto L195
	}
L194:
	;
	v795 = v765
	goto L193
L195:
	;
	v799 = v797
	goto L192
L196:
	;
	if v765 == v799 {
		v2298 = v769
		goto L4
	} else {
		goto L197
	}
L197:
	;
	v804 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772+v799)), 0, 1))))
	if v804 != int32(58) {
		v2298 = v769
		goto L4
	} else {
		goto L198
	}
L198:
	;
	v808 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v811 = m.ExcPending
	if v811 != 0 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	return int32(0)
L200:
	;
	if v808 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v2298 = int32(-125)
	goto L4
L202:
	;
	goto L203
L203:
	;
	v815 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 16, 4))) = v815
	v817, v817__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v808, v815, v817, v817__h)
	v822 = F_wolfSSL_Malloc(m, v765+int32(1))
	mBase = m.M
	v823 = m.ExcPending
	if v823 != 0 {
		goto L199
	} else {
		goto L204
	}
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 12, 4))) = v822
	if v822 == int32(0) {
		v1307 = v808
		goto L182
	} else {
		goto L205
	}
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 8, 4))) = v765
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 4, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 16, 4))) = int32(1)
	if v765 != 0 {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	base.MemoryCopy(m, v822, v772, v765)
	goto L208
L207:
	;
	goto L208
L208:
	;
	v834 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822+v765)), 0, 1))) = uint8(v834)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 0, 4))) = v834
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 4)))
	if v838 != 0 {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v841 = v838
	goto L212
L210:
	;
	v860 = v728
	goto L211
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860)), 0, 4))) = v808
	goto L184
L212:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 0, 4)))
	if v856 != 0 {
		v841 = v856
		goto L212
	} else {
		goto L214
	}
L213:
	;
	v860 = v841
	goto L211
L214:
	;
	goto L213
L215:
	;
	if v876 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v2298 = int32(-125)
	goto L4
L217:
	;
	goto L218
L218:
	;
	v881 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 16, 4))) = v881
	v883, v883__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v876, v881, v883, v883__h)
	v888 = F_wolfSSL_Malloc(m, v765+int32(1))
	mBase = m.M
	v889 = m.ExcPending
	if v889 != 0 {
		goto L199
	} else {
		goto L219
	}
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 12, 4))) = v888
	if v888 == int32(0) {
		v1307 = v876
		goto L182
	} else {
		goto L220
	}
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 8, 4))) = v765
	v894 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 4, 4))) = v894
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 16, 4))) = v894
	if v765 != 0 {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	base.MemoryCopy(m, v888, l0+v764, v765)
	goto L223
L222:
	;
	goto L223
L223:
	;
	v901 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888+v765)), 0, 1))) = uint8(v901)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 0, 4))) = v901
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 0, 4)))
	if v905 != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v908 = v905
	goto L227
L225:
	;
	v927 = v726
	goto L226
L226:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 0, 4))) = v876
	goto L184
L227:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 0, 4)))
	if v923 != 0 {
		v908 = v923
		goto L227
	} else {
		goto L229
	}
L228:
	;
	v927 = v908
	goto L226
L229:
	;
	goto L228
L230:
	;
	v948 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v764)), 0, 1))))
	if v948 != int32(48) {
		v2298 = v942
		goto L4
	} else {
		goto L231
	}
L231:
	;
	v952 = v764 + int32(2)
	if base.Ui32(v945) < base.Ui32(v952) {
		v2298 = v942
		goto L4
	} else {
		goto L232
	}
L232:
	;
	v955 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v944)), 0, 1))))
	v956 = base.I32_extend8_s(v955)
	if int32(0) <= v956 {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	if v1115+v1119 != v945 {
		v2298 = v942
		goto L4
	} else {
		goto L261
	}
L234:
	;
	v1115 = v955
	v1119 = v952
	goto L233
L235:
	;
	goto L236
L236:
	;
	v960 = v955 & int32(127)
	if v956 != int32(-128) {
		goto L240
	} else {
		goto L241
	}
L237:
	;
	if v1095 < int32(0) {
		v2298 = v942
		goto L4
	} else {
		goto L259
	}
L238:
	;
	v984 = int32(3)
	v985 = v955 & v984
	if base.Ui32(v984) <= base.Ui32(v960-int32(1)) {
		goto L249
	} else {
		goto L250
	}
L239:
	;
	v980 = v764 + int32(3)
	if base.Ui32(v945) < base.Ui32(v980) {
		v2298 = v942
		goto L4
	} else {
		goto L247
	}
L240:
	;
	if v960 == int32(1) {
		goto L239
	} else {
		goto L243
	}
L241:
	;
	v974 = int32(0)
	goto L242
L242:
	;
	v975 = v952 + v960
	if base.Ui32(v945) < base.Ui32(v975) {
		v2298 = v942
		goto L4
	} else {
		goto L245
	}
L243:
	;
	if base.Ui32(int32(4)) < base.Ui32(v960) {
		v2298 = v942
		goto L4
	} else {
		goto L244
	}
L244:
	;
	v974 = int32(1) << (uint(v960<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L242
L245:
	;
	if v960 != 0 {
		v982 = v975
		v983 = v974
		goto L238
	} else {
		goto L246
	}
L246:
	;
	v1095 = int32(0)
	v1099 = v952
	v1107 = v974
	goto L237
L247:
	;
	v982 = v980
	v983 = int32(128)
	goto L238
L248:
	;
	v1095 = v1078
	v1099 = v982
	v1107 = v983
	goto L237
L249:
	;
	v992 = v955 & int32(124)
	v995 = v764 + v992 + int32(2)
	v1001 = v992
	goto L252
L250:
	;
	v1035 = int32(0)
	v1039 = v952
	goto L251
L251:
	;
	v1053 = v1035
	v1054 = l0 + v1039
	v1061 = v985
	goto L256
L252:
	;
	v1014 = v1001 - int32(4)
	if v1014 != 0 {
		v1001 = v1014
		goto L252
	} else {
		goto L254
	}
L253:
	;
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v995-int32(4))), 0, 4)))
	v1024 = int32(8)
	v1028 = int32(base.Ui32((v1018^base.I32_rotr(v1018, int32(16)))&int32(-16711936))>>(uint(v1024)%32)) ^ base.I32_rotr(v1018, v1024)
	if v985 == int32(0) {
		v1078 = v1028
		goto L248
	} else {
		goto L255
	}
L254:
	;
	goto L253
L255:
	;
	v1035 = v1028
	v1039 = v995
	goto L251
L256:
	;
	v1066 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 0, 1))))
	v1069 = v1066 | v1053<<(uint(int32(8))%32)
	v1070 = int32(1)
	v1073 = v1061 - v1070
	if v1073 != 0 {
		v1053 = v1069
		v1054 = v1054 + v1070
		v1061 = v1073
		goto L256
	} else {
		goto L258
	}
L257:
	;
	v1078 = v1069
	goto L248
L258:
	;
	goto L257
L259:
	;
	if base.Ui32(v1095) < base.Ui32(v1107) {
		v2298 = v942
		goto L4
	} else {
		goto L260
	}
L260:
	;
	v1115 = v1095
	v1119 = v1099
	goto L233
L261:
	;
	v1131 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v1132 = m.ExcPending
	if v1132 != 0 {
		goto L199
	} else {
		goto L262
	}
L262:
	;
	if v1131 == int32(0) {
		goto L263
	} else {
		goto L264
	}
L263:
	;
	v2298 = int32(-125)
	goto L4
L264:
	;
	goto L265
L265:
	;
	v1136 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131)), 16, 4))) = v1136
	v1138, v1138__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1131, v1136, v1138, v1138__h)
	v1143 = F_wolfSSL_Malloc(m, v1115+int32(1))
	mBase = m.M
	v1144 = m.ExcPending
	if v1144 != 0 {
		goto L199
	} else {
		goto L266
	}
L266:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131)), 12, 4))) = v1143
	if v1143 == int32(0) {
		v1307 = v1131
		goto L182
	} else {
		goto L267
	}
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131)), 8, 4))) = v1115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131)), 4, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131)), 16, 4))) = int32(1)
	if v1115 != 0 {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	base.MemoryCopy(m, v1143, l0+v1119, v1115)
	goto L270
L269:
	;
	goto L270
L270:
	;
	v1156 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143+v1115)), 0, 1))) = uint8(v1156)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131)), 0, 4))) = v1156
	v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4)))
	if v1160 != 0 {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1163 = v1160
	goto L274
L272:
	;
	v1183 = v724
	goto L273
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 0, 4))) = v1131
	v1285 = v945
	goto L183
L274:
	;
	v1178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1163)), 0, 4)))
	if v1178 != 0 {
		v1163 = v1178
		goto L274
	} else {
		goto L276
	}
L275:
	;
	v1183 = v1163
	goto L273
L276:
	;
	goto L275
L277:
	;
	if v1198 == int32(0) {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	v2298 = int32(-125)
	goto L4
L279:
	;
	goto L280
L280:
	;
	v1203 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 16, 4))) = v1203
	v1205, v1205__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1198, v1203, v1205, v1205__h)
	v1210 = F_wolfSSL_Malloc(m, v765+int32(1))
	mBase = m.M
	v1211 = m.ExcPending
	if v1211 != 0 {
		goto L199
	} else {
		goto L281
	}
L281:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 12, 4))) = v1210
	if v1210 == int32(0) {
		v1307 = v1198
		goto L182
	} else {
		goto L282
	}
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 8, 4))) = v765
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 16, 4))) = int32(1)
	if v765 != 0 {
		goto L283
	} else {
		goto L284
	}
L283:
	;
	base.MemoryCopy(m, v1210, l0+v764, v765)
	goto L285
L284:
	;
	goto L285
L285:
	;
	v1223 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210+v765)), 0, 1))) = uint8(v1223)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 0, 4))) = v1223
	v1227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 4)))
	if v1227 != 0 {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v1230 = v1227
	goto L289
L287:
	;
	v1249 = v728
	goto L288
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 0, 4))) = v1198
	goto L184
L289:
	;
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1230)), 0, 4)))
	if v1245 != 0 {
		v1230 = v1245
		goto L289
	} else {
		goto L291
	}
L290:
	;
	v1249 = v1230
	goto L288
L291:
	;
	goto L290
L292:
	;
	v2298 = int32(0)
	goto L4
L293:
	;
	v2298 = int32(-125)
	goto L4
L294:
	;
	goto L179
L295:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(1)
	goto L297
L296:
	;
	goto L297
L297:
	;
	if l3 != 0 {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v1333 = int32(-160)
	goto L300
L299:
	;
	v1333 = int32(0)
	goto L300
L300:
	;
	v2298 = v1333
	goto L4
L301:
	;
	v2298 = int32(-144)
	goto L4
L302:
	;
	goto L303
L303:
	;
	if l3 != 0 {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v1342 = int32(2101248)
	goto L306
L305:
	;
	v1342 = int32(4096)
	goto L306
L306:
	;
	v1343 = v1334&int32(-2101249) | v1342
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v1343
	v1345 = int32(-140)
	if l0 == int32(0) {
		v2298 = v1345
		goto L4
	} else {
		goto L307
	}
L307:
	;
	if l1 == int32(0) {
		v2298 = v1345
		goto L4
	} else {
		goto L308
	}
L308:
	;
	if base.Ui32(l1) < base.Ui32(int32(2)) {
		v2298 = v1345
		goto L4
	} else {
		goto L309
	}
L309:
	;
	v1352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v1352 != int32(48) {
		v2298 = v1345
		goto L4
	} else {
		goto L310
	}
L310:
	;
	v1355 = int32(2)
	v1356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v1357 = base.I32_extend8_s(v1356)
	if v1357 < int32(0) {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	v1361 = v1356 & int32(127)
	if v1357 != int32(-128) {
		goto L317
	} else {
		goto L318
	}
L312:
	;
	v1518 = v1355
	v1520 = v1356
	goto L313
L313:
	;
	if v1520 == int32(0) {
		v2298 = v1345
		goto L4
	} else {
		goto L339
	}
L314:
	;
	if v1500 < int32(0) {
		v2298 = v1345
		goto L4
	} else {
		goto L337
	}
L315:
	;
	v1385 = int32(3)
	v1386 = v1356 & v1385
	if base.Ui32(v1361-int32(1)) < base.Ui32(v1385) {
		goto L327
	} else {
		goto L328
	}
L316:
	;
	v1379 = int32(3)
	if base.Ui32(l1) < base.Ui32(v1379) {
		v2298 = v1345
		goto L4
	} else {
		goto L324
	}
L317:
	;
	if v1361 == int32(1) {
		goto L316
	} else {
		goto L320
	}
L318:
	;
	v1374 = v7
	goto L319
L319:
	;
	v1376 = v1361 + int32(2)
	if base.Ui32(l1) < base.Ui32(v1376) {
		v2298 = v1345
		goto L4
	} else {
		goto L322
	}
L320:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1361) {
		v2298 = v1345
		goto L4
	} else {
		goto L321
	}
L321:
	;
	v1374 = int32(1) << (uint(v1361<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L319
L322:
	;
	if v1361 != 0 {
		v1383 = v1376
		v1384 = v1374
		goto L315
	} else {
		goto L323
	}
L323:
	;
	v1498 = v1355
	v1500 = int32(0)
	v1504 = v1374
	goto L314
L324:
	;
	v1383 = v1379
	v1384 = int32(128)
	goto L315
L325:
	;
	v1498 = v1383
	v1500 = v1483
	v1504 = v1384
	goto L314
L326:
	;
	v1456 = v1451 + l0
	v1458 = v1439
	v1460 = v1386
	goto L334
L327:
	;
	v1439 = int32(0)
	v1451 = int32(2)
	goto L326
L328:
	;
	goto L329
L329:
	;
	v1399 = int32(0)
	goto L330
L330:
	;
	v1414 = v1399 + int32(4)
	if v1356&int32(124) != v1414 {
		v1399 = v1414
		goto L330
	} else {
		goto L332
	}
L331:
	;
	v1419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1414-int32(2))), 0, 4)))
	v1425 = int32(8)
	v1429 = int32(base.Ui32((v1419^base.I32_rotr(v1419, int32(16)))&int32(-16711936))>>(uint(v1425)%32)) ^ base.I32_rotr(v1419, v1425)
	if v1386 == int32(0) {
		v1483 = v1429
		goto L325
	} else {
		goto L333
	}
L332:
	;
	goto L331
L333:
	;
	v1439 = v1429
	v1451 = v1399 + int32(6)
	goto L326
L334:
	;
	v1470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1456)), 0, 1))))
	v1473 = v1470 | v1458<<(uint(int32(8))%32)
	v1474 = int32(1)
	v1477 = v1460 - v1474
	if v1477 != 0 {
		v1456 = v1456 + v1474
		v1458 = v1473
		v1460 = v1477
		goto L334
	} else {
		goto L336
	}
L335:
	;
	v1483 = v1473
	goto L325
L336:
	;
	goto L335
L337:
	;
	if base.Ui32(v1500) < base.Ui32(v1504) {
		v2298 = v1345
		goto L4
	} else {
		goto L338
	}
L338:
	;
	v1518 = v1498
	v1520 = v1500
	goto L313
L339:
	;
	if base.Ui32(l1) < base.Ui32(v1518+v1520) {
		v2298 = v1345
		goto L4
	} else {
		goto L340
	}
L340:
	;
	v1537 = l0 + v1518
	v1538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1537)), 0, 1))))
	switch v1538 - int32(128) {
	case 0:
		v1542 = int32(8192)
		goto L341
	case 1:
		goto L342
	default:
		v2298 = v1345
		goto L4
	}
L341:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v1542 | v1343
	v1546 = v1518 + int32(2)
	if base.Ui32(l1) < base.Ui32(v1546) {
		v2298 = v1345
		goto L4
	} else {
		goto L343
	}
L342:
	;
	v1542 = int32(16384)
	goto L341
L343:
	;
	v1548 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1537)), 1, 1))))
	v1549 = base.I32_extend8_s(v1548)
	if int32(0) <= v1549 {
		goto L345
	} else {
		goto L346
	}
L344:
	;
	if base.Ui32(l1) < base.Ui32(v1711+v1714) {
		v2298 = v1345
		goto L4
	} else {
		goto L372
	}
L345:
	;
	v1711 = v1548
	v1714 = v1546
	goto L344
L346:
	;
	goto L347
L347:
	;
	v1553 = v1548 & int32(127)
	if v1549 != int32(-128) {
		goto L351
	} else {
		goto L352
	}
L348:
	;
	if v1691 < int32(0) {
		v2298 = v1345
		goto L4
	} else {
		goto L370
	}
L349:
	;
	v1577 = int32(3)
	v1578 = v1548 & v1577
	if base.Ui32(v1577) <= base.Ui32(v1553-int32(1)) {
		goto L360
	} else {
		goto L361
	}
L350:
	;
	v1573 = v1518 + int32(3)
	if base.Ui32(l1) < base.Ui32(v1573) {
		v2298 = v1345
		goto L4
	} else {
		goto L358
	}
L351:
	;
	if v1553 == int32(1) {
		goto L350
	} else {
		goto L354
	}
L352:
	;
	v1567 = int32(0)
	goto L353
L353:
	;
	v1568 = v1553 + v1546
	if base.Ui32(l1) < base.Ui32(v1568) {
		v2298 = v1345
		goto L4
	} else {
		goto L356
	}
L354:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1553) {
		v2298 = v1345
		goto L4
	} else {
		goto L355
	}
L355:
	;
	v1567 = int32(1) << (uint(v1553<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L353
L356:
	;
	if v1553 != 0 {
		v1575 = v1567
		v1576 = v1568
		goto L349
	} else {
		goto L357
	}
L357:
	;
	v1691 = int32(0)
	v1692 = v1567
	v1694 = v1546
	goto L348
L358:
	;
	v1575 = int32(128)
	v1576 = v1573
	goto L349
L359:
	;
	v1691 = v1674
	v1692 = v1575
	v1694 = v1576
	goto L348
L360:
	;
	v1585 = v1548 & int32(124)
	v1588 = v1518 + v1585 + int32(2)
	v1594 = v1585
	goto L363
L361:
	;
	v1631 = int32(0)
	v1634 = v1546
	goto L362
L362:
	;
	v1647 = l0 + v1634
	v1649 = v1631
	v1654 = v1578
	goto L367
L363:
	;
	v1607 = v1594 - int32(4)
	if v1607 != 0 {
		v1594 = v1607
		goto L363
	} else {
		goto L365
	}
L364:
	;
	v1611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1588-int32(4))), 0, 4)))
	v1617 = int32(8)
	v1621 = int32(base.Ui32((v1611^base.I32_rotr(v1611, int32(16)))&int32(-16711936))>>(uint(v1617)%32)) ^ base.I32_rotr(v1611, v1617)
	if v1578 == int32(0) {
		v1674 = v1621
		goto L359
	} else {
		goto L366
	}
L365:
	;
	goto L364
L366:
	;
	v1631 = v1621
	v1634 = v1588
	goto L362
L367:
	;
	v1659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 0, 1))))
	v1662 = v1659 | v1649<<(uint(int32(8))%32)
	v1663 = int32(1)
	v1666 = v1654 - v1663
	if v1666 != 0 {
		v1647 = v1647 + v1663
		v1649 = v1662
		v1654 = v1666
		goto L367
	} else {
		goto L369
	}
L368:
	;
	v1674 = v1662
	goto L359
L369:
	;
	goto L368
L370:
	;
	if base.Ui32(v1691) < base.Ui32(v1692) {
		v2298 = v1345
		goto L4
	} else {
		goto L371
	}
L371:
	;
	v1711 = v1691
	v1714 = v1694
	goto L344
L372:
	;
	if base.Ui32(int32(1)) < base.Ui32(v1711) {
		v2298 = v1345
		goto L4
	} else {
		goto L373
	}
L373:
	;
	if base.Ui32(l1) <= base.Ui32(v1714) {
		v2298 = v1345
		goto L4
	} else {
		goto L374
	}
L374:
	;
	v1727 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1714)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1008, 1))) = uint8(v1727)
	v2298 = int32(0)
	goto L4
L375:
	;
	v2298 = int32(-144)
	goto L4
L376:
	;
	goto L377
L377:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v1732 | int32(65536)
	v2298 = int32(0)
	goto L4
L378:
	;
	v2298 = int32(-144)
	goto L4
L379:
	;
	goto L380
L380:
	;
	if l3 != 0 {
		goto L381
	} else {
		goto L382
	}
L381:
	;
	v1750 = int32(16777224)
	goto L383
L382:
	;
	v1750 = int32(8)
	goto L383
L383:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v1740&int32(-16777225) | v1750
	v1753 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 236, 4))) = v1753
	base.MemoryFill(m, v20, v1753, int32(84))
	v1763 = F_GetASN_Items(m, int32(15942668), v20, int32(3), int32(1), l0, v20+int32(236), l1)
	mBase = m.M
	if v1763 != 0 {
		v1772 = v1763
		goto L384
	} else {
		goto L385
	}
L384:
	;
	if v1740&int32(16) != 0 {
		goto L388
	} else {
		goto L389
	}
L385:
	;
	v1764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
	if v1764 == int32(0) {
		v1772 = v1763
		goto L384
	} else {
		goto L386
	}
L386:
	;
	v1767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4)))
	v1770 = F_DecodeSubtree(m, v1764, v1767, l4+int32(56))
	mBase = m.M
	v1771 = m.ExcPending
	if v1771 != 0 {
		goto L199
	} else {
		goto L387
	}
L387:
	;
	v1772 = v1770
	goto L384
L388:
	;
	v1776 = int32(0)
	goto L390
L389:
	;
	v1776 = int32(-198)
	goto L390
L390:
	;
	if v1772 != 0 {
		v1785 = v1772
		goto L391
	} else {
		goto L392
	}
L391:
	;
	if v1785 < int32(0) {
		goto L395
	} else {
		goto L396
	}
L392:
	;
	v1777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4)))
	if v1777 == int32(0) {
		v1785 = v1772
		goto L391
	} else {
		goto L393
	}
L393:
	;
	v1780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4)))
	v1783 = F_DecodeSubtree(m, v1777, v1780, l4+int32(60))
	mBase = m.M
	v1784 = m.ExcPending
	if v1784 != 0 {
		goto L199
	} else {
		goto L394
	}
L394:
	;
	v1785 = v1783
	goto L391
L395:
	;
	v1790 = int32(-140)
	goto L397
L396:
	;
	v1790 = v1776
	goto L397
L397:
	;
	v2298 = v1790
	goto L4
L398:
	;
	v1795 = int32(134217984)
	goto L400
L399:
	;
	v1795 = int32(256)
	goto L400
L400:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v34&int32(-134217985) | v1795
	v1806 = F_DecodeExtKeyUsage(m, l0, l1, l4+int32(1016), l4+int32(1020), l4+int32(1024), l4+int32(1012), v34)
	mBase = m.M
	v2298 = v1806 >> (uint(int32(31)) % 32) & int32(-140)
	goto L4
L401:
	;
	v1815 = int32(67108992)
	goto L403
L402:
	;
	v1815 = int32(128)
	goto L403
L403:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v69&int32(-67108993) | v1815
	v1818 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = v1818
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 236, 4))) = v1818
	v1822, v1822__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v20, int32(8), v1822, v1822__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = int64(0)
	v1827 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 1))) = uint8(v1827)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 234, 2))) = uint16(v1818)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 228, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v20 + int32(228)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v20 + int32(234)
	v1844 = F_GetASN_Items(m, int32(15940814), v20, int32(1), v1818, l0, v20+int32(236), l1)
	mBase = m.M
	if v1844 != 0 {
		goto L404
	} else {
		goto L405
	}
L404:
	;
	v2298 = v1844 >> (uint(int32(31)) % 32) & int32(-140)
	goto L4
L405:
	;
	v1845 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 234, 1))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1010, 2))) = uint16(v1845)
	v1847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 228, 4)))
	if v1847 != int32(2) {
		goto L404
	} else {
		goto L406
	}
L406:
	;
	v1850 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 235, 1))))
	v1853 = v1850<<(uint(int32(8))%32) | v1845
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1010, 2))) = uint16(v1853)
	goto L404
L407:
	;
	v2298 = int32(-144)
	goto L4
L408:
	;
	goto L409
L409:
	;
	if l3 != 0 {
		goto L410
	} else {
		goto L411
	}
L410:
	;
	v1868 = int32(33554434)
	goto L412
L411:
	;
	v1868 = int32(2)
	goto L412
L412:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v1860&int32(-33554435) | v1868
	if l3 != 0 {
		goto L413
	} else {
		goto L414
	}
L413:
	;
	v2298 = int32(-160)
	goto L4
L414:
	;
	goto L415
L415:
	;
	v1872 = int32(-140)
	if l0 == int32(0) {
		v2102 = v1872
		goto L417
	} else {
		goto L418
	}
L416:
	;
	v2298 = v2129 >> (uint(int32(31)) % 32) & int32(-140)
	goto L4
L417:
	;
	v2129 = v2102
	goto L416
L418:
	;
	if l1 == int32(0) {
		v2102 = v1872
		goto L417
	} else {
		goto L419
	}
L419:
	;
	if base.Ui32(l1) < base.Ui32(int32(2)) {
		v2102 = v1872
		goto L417
	} else {
		goto L420
	}
L420:
	;
	v1879 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v1879 != int32(4) {
		v2102 = v1872
		goto L417
	} else {
		goto L421
	}
L421:
	;
	v1882 = int32(2)
	v1883 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v1884 = base.I32_extend8_s(v1883)
	if v1884 < int32(0) {
		goto L422
	} else {
		goto L423
	}
L422:
	;
	v1888 = v1883 & int32(127)
	if v1884 != int32(-128) {
		goto L428
	} else {
		goto L429
	}
L423:
	;
	v2043 = v1882
	v2047 = v1883
	goto L424
L424:
	;
	if base.Ui32(l1) < base.Ui32(v2043+v2047) {
		v2102 = v1872
		goto L417
	} else {
		goto L450
	}
L425:
	;
	if v2027 < int32(0) {
		v2102 = v1872
		goto L417
	} else {
		goto L448
	}
L426:
	;
	v1912 = int32(3)
	v1913 = v1883 & v1912
	if base.Ui32(v1888-int32(1)) < base.Ui32(v1912) {
		goto L438
	} else {
		goto L439
	}
L427:
	;
	v1906 = int32(3)
	if base.Ui32(l1) < base.Ui32(v1906) {
		v2102 = v1872
		goto L417
	} else {
		goto L435
	}
L428:
	;
	if v1888 == int32(1) {
		goto L427
	} else {
		goto L431
	}
L429:
	;
	v1901 = v7
	goto L430
L430:
	;
	v1903 = v1888 + int32(2)
	if base.Ui32(l1) < base.Ui32(v1903) {
		v2102 = v1872
		goto L417
	} else {
		goto L433
	}
L431:
	;
	if base.Ui32(int32(4)) < base.Ui32(v1888) {
		v2102 = v1872
		goto L417
	} else {
		goto L432
	}
L432:
	;
	v1901 = int32(1) << (uint(v1888<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L430
L433:
	;
	if v1888 != 0 {
		v1910 = v1903
		v1911 = v1901
		goto L426
	} else {
		goto L434
	}
L434:
	;
	v2023 = v1882
	v2027 = int32(0)
	v2033 = v1901
	goto L425
L435:
	;
	v1910 = v1906
	v1911 = int32(128)
	goto L426
L436:
	;
	v2023 = v1910
	v2027 = v2010
	v2033 = v1911
	goto L425
L437:
	;
	v1981 = v1978 + l0
	v1985 = v1966
	v1989 = v1913
	goto L445
L438:
	;
	v1966 = int32(0)
	v1978 = int32(2)
	goto L437
L439:
	;
	goto L440
L440:
	;
	v1924 = int32(0)
	goto L441
L441:
	;
	v1941 = v1924 + int32(4)
	if v1883&int32(124) != v1941 {
		v1924 = v1941
		goto L441
	} else {
		goto L443
	}
L442:
	;
	v1946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1941-int32(2))), 0, 4)))
	v1952 = int32(8)
	v1956 = int32(base.Ui32((v1946^base.I32_rotr(v1946, int32(16)))&int32(-16711936))>>(uint(v1952)%32)) ^ base.I32_rotr(v1946, v1952)
	if v1913 == int32(0) {
		v2010 = v1956
		goto L436
	} else {
		goto L444
	}
L443:
	;
	goto L442
L444:
	;
	v1966 = v1956
	v1978 = v1924 + int32(6)
	goto L437
L445:
	;
	v1997 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1981)), 0, 1))))
	v2000 = v1997 | v1985<<(uint(int32(8))%32)
	v2001 = int32(1)
	v2004 = v1989 - v2001
	if v2004 != 0 {
		v1981 = v1981 + v2001
		v1985 = v2000
		v1989 = v2004
		goto L445
	} else {
		goto L447
	}
L446:
	;
	v2010 = v2000
	goto L436
L447:
	;
	goto L446
L448:
	;
	if base.Ui32(v2027) < base.Ui32(v2033) {
		v2102 = v1872
		goto L417
	} else {
		goto L449
	}
L449:
	;
	v2043 = v2023
	v2047 = v2027
	goto L424
L450:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 960, 4))) = v2047
	v2062 = l0 + v2043
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1040, 4))) = v2062
	v2065 = l4 + int32(940)
	if v2047 == int32(20) {
		goto L451
	} else {
		goto L452
	}
L451:
	;
	v2068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2062)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2065)), 16, 4))) = v2068
	v2070 = int32(0)
	base.Simd_p_fx0(m, v2062, v2065)
	v2129 = v2070
	goto L416
L452:
	;
	goto L453
L453:
	;
	v2075 = int32(0)
	v2077 = m.G0
	v2079 = v2077 - int32(112)
	m.G0 = v2079
	v2083 = F_wc_InitSha_ex(m, v2079, v2075, int32(-2))
	mBase = m.M
	if v2083 == v2075 {
		goto L455
	} else {
		goto L456
	}
L454:
	;
	v2102 = v2091
	goto L417
L455:
	;
	v2086 = F_wc_ShaUpdate(m, v2079, v2062, v2047)
	mBase = m.M
	if v2086 == int32(0) {
		goto L458
	} else {
		goto L459
	}
L456:
	;
	v2091 = v2083
	goto L457
L457:
	;
	m.G0 = v2079 + int32(112)
	goto L454
L458:
	;
	v2089 = F_wc_ShaFinal(m, v2079, v2065)
	mBase = m.M
	v2090 = v2089
	goto L460
L459:
	;
	v2090 = v2086
	goto L460
L460:
	;
	v2091 = v2090
	goto L457
L461:
	;
	v2298 = int32(-144)
	goto L4
L462:
	;
	goto L463
L463:
	;
	if l3 != 0 {
		goto L464
	} else {
		goto L465
	}
L464:
	;
	v2142 = int32(8388612)
	goto L466
L465:
	;
	v2142 = int32(4)
	goto L466
L466:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v2134&int32(-8388613) | v2142
	if l3 != 0 {
		goto L467
	} else {
		goto L468
	}
L467:
	;
	v2298 = int32(-160)
	goto L4
L468:
	;
	goto L469
L469:
	;
	v2146 = m.G0
	v2148 = v2146 - int32(144)
	m.G0 = v2148
	v2151 = v2148 + int32(32)
	v2152 = int32(0)
	base.MemoryFill(m, v2151, v2152, int32(112))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 0, 4))) = v2152
	v2162 = F_GetASN_Items(m, int32(15940784), v2151, int32(4), int32(1), l0, v2148, l1)
	mBase = m.M
	v2163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 68, 4)))
	v2164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 72, 4)))
	if v2162 != 0 {
		goto L471
	} else {
		goto L472
	}
L470:
	;
	if v2196 != 0 {
		goto L484
	} else {
		goto L485
	}
L471:
	;
	v2196 = v2162
	v2198 = v7
	v2199 = int32(0)
	goto L470
L472:
	;
	goto L473
L473:
	;
	v2166 = int32(0)
	v2167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 96, 4)))
	if v2167 == v2166 {
		v2196 = v2162
		v2198 = v7
		v2199 = v2166
		goto L470
	} else {
		goto L474
	}
L474:
	;
	v2170 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 28, 4))) = v2170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 24, 4))) = v2170
	v2174, v2174__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v2148, v2170, v2174, v2174__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 16, 8))) = int64(0)
	v2179 = int32(11)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 24, 1))) = uint8(v2179)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 8, 4))) = int32(15940800)
	v2188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 100, 4)))
	v2189 = F_GetASN_Items(m, int32(15940810), v2148, int32(1), v2170, v2167, v2148+int32(28), v2188)
	mBase = m.M
	v2191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 8, 4)))
	if v2189 != 0 {
		goto L475
	} else {
		goto L476
	}
L475:
	;
	v2192 = v2170
	goto L477
L476:
	;
	v2192 = v2191
	goto L477
L477:
	;
	v2194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 12, 4)))
	if v2189 != 0 {
		goto L478
	} else {
		goto L479
	}
L478:
	;
	v2195 = int32(0)
	goto L480
L479:
	;
	v2195 = v2194
	goto L480
L480:
	;
	v2196 = v2189
	v2198 = v2192
	v2199 = v2195
	goto L470
L481:
	;
	m.G0 = v2148 + int32(144)
	v2298 = v2275 >> (uint(int32(31)) % 32) & int32(-140)
	goto L4
L482:
	;
	v2271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v2271 & int32(-5)
	v2275 = v2196
	goto L481
L483:
	;
	v2209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4)))
	v2210 = int32(0)
	if v2163 != 0 {
		goto L491
	} else {
		goto L492
	}
L484:
	;
	if v2196 != 0 {
		goto L482
	} else {
		goto L487
	}
L485:
	;
	v2200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 124, 4)))
	if v2200 == int32(0) {
		goto L484
	} else {
		goto L486
	}
L486:
	;
	v2203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2148)), 128, 4)))
	v2207 = v2200
	v2208 = v2203
	goto L483
L487:
	;
	v2205 = int32(0)
	v2207 = v2205
	v2208 = v2205
	goto L483
L488:
	;
	if v2259 != 0 {
		goto L516
	} else {
		goto L517
	}
L489:
	;
	if v2259 != 0 {
		goto L488
	} else {
		goto L513
	}
L490:
	;
	v2259 = int32(0)
	goto L489
L491:
	;
	v2212 = v2164
	goto L493
L492:
	;
	v2212 = v2210
	goto L493
L493:
	;
	if v2162 != 0 {
		goto L494
	} else {
		goto L495
	}
L494:
	;
	v2213 = v2210
	goto L496
L495:
	;
	v2213 = v2212
	goto L496
L496:
	;
	if v2213 != 0 {
		goto L497
	} else {
		goto L498
	}
L497:
	;
	if v2162 != 0 {
		goto L500
	} else {
		goto L501
	}
L498:
	;
	goto L499
L499:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v2209 & int32(-5)
	goto L490
L500:
	;
	v2215 = int32(0)
	goto L502
L501:
	;
	v2215 = v2163
	goto L502
L502:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1036, 4))) = v2215
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 984, 4))) = v2213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1316, 4))) = v2209 | int32(4)
	v2222 = l4 + int32(964)
	if v2213 == int32(20) {
		goto L503
	} else {
		goto L504
	}
L503:
	;
	v2225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2163)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2222)), 16, 4))) = v2225
	v2227 = int32(0)
	base.Simd_p_fx0(m, v2163, v2222)
	goto L490
L504:
	;
	goto L505
L505:
	;
	v2231 = int32(0)
	v2233 = m.G0
	v2235 = v2233 - int32(112)
	m.G0 = v2235
	v2239 = F_wc_InitSha_ex(m, v2235, v2231, int32(-2))
	mBase = m.M
	if v2239 == v2231 {
		goto L507
	} else {
		goto L508
	}
L506:
	;
	v2259 = v2247
	goto L489
L507:
	;
	v2242 = F_wc_ShaUpdate(m, v2235, v2215, v2213)
	mBase = m.M
	if v2242 == int32(0) {
		goto L510
	} else {
		goto L511
	}
L508:
	;
	v2247 = v2239
	goto L509
L509:
	;
	m.G0 = v2235 + int32(112)
	goto L506
L510:
	;
	v2245 = F_wc_ShaFinal(m, v2235, v2222)
	mBase = m.M
	v2246 = v2245
	goto L512
L511:
	;
	v2246 = v2242
	goto L512
L512:
	;
	v2247 = v2246
	goto L509
L513:
	;
	if v2199 == int32(0) {
		goto L488
	} else {
		goto L514
	}
L514:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 992, 4))) = v2199
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 988, 4))) = v2198
	goto L488
L515:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1032, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1028, 4))) = l0
	v2275 = int32(0)
	goto L481
L516:
	;
	if v2259 != 0 {
		v2275 = v2259
		goto L481
	} else {
		goto L519
	}
L517:
	;
	if v2208 == int32(0) {
		goto L516
	} else {
		goto L518
	}
L518:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1000, 4))) = v2208
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 996, 4))) = v2207
	goto L515
L519:
	;
	goto L515
}
func F_Des3ProcessBlock(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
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
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v386 int32
	_ = v386
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v458 int32
	_ = v458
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
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v556 int32
	_ = v556
	var v562 int32
	_ = v562
	var v569 int32
	_ = v569
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v587 int32
	_ = v587
	var v594 int32
	_ = v594
	var v601 int32
	_ = v601
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	v7 = m.G0
	v8 = int32(16)
	v9 = v7 - v8
	m.G0 = v9
	v14 = int32(-16711936)
	v16 = int32(8)
	v22 = base.I32_rotl(int32(base.Ui32((l2^base.I32_rotr(l2, v8))&v14)>>(uint(v16)%32))^base.I32_rotr(l2, v16), int32(4))
	v32 = int32(base.Ui32((l1^base.I32_rotr(l1, v8))&v14)>>(uint(v16)%32)) ^ base.I32_rotr(l1, v16)
	v35 = (v22 ^ v32) & int32(-252645136)
	v37 = int32(12)
	v38 = base.I32_rotl(v35^v22, v37)
	v39 = v32 ^ v35
	v42 = (v38 ^ v39) & int32(-65536)
	v45 = base.I32_rotl(v42^v38, int32(14))
	v46 = v39 ^ v42
	v49 = (v45 ^ v46) & int32(858993459)
	v52 = base.I32_rotl(v49^v45, int32(26))
	v53 = v46 ^ v49
	v56 = (v52 ^ v53) & int32(16711935)
	v59 = base.I32_rotl(v56^v52, int32(9))
	v60 = v53 ^ v56
	v63 = (v59 ^ v60) & int32(-1431655766)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v63 ^ v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = base.I32_rotl(v60^v63, int32(1))
	v71 = v9 + v37
	v73 = v9 + v16
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v92 = v85
	v93 = v86
	v94 = int32(0)
	for {
		v101 = l0 + v94
		v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
		v103 = int32(15945120)
		v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(8))), 0, 4)))
		v107 = int32(28)
		v109 = v102 ^ base.I32_rotl(v92, v107)
		v110 = int32(63)
		v112 = int32(2)
		v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v109&v110<<(uint(v112)%32))), 0, 4)))
		v117 = int32(15943584)
		v118 = int32(15944608)
		v119 = int32(6)
		v121 = int32(252)
		v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(base.Ui32(v109)>>(uint(v119)%32))&v121)), 0, 4)))
		v127 = int32(15944096)
		v128 = int32(14)
		v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(base.Ui32(v109)>>(uint(v128)%32))&v121)), 0, 4)))
		v135 = int32(22)
		v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(base.Ui32(v109)>>(uint(v135)%32))&v121)), 0, 4)))
		v143 = int32(15945376)
		v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(4))), 0, 4)))
		v147 = v146 ^ v92
		v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v147&v110<<(uint(v112)%32))), 0, 4)))
		v156 = int32(15944864)
		v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(base.Ui32(v147)>>(uint(v119)%32))&v121)), 0, 4)))
		v165 = int32(15944352)
		v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(base.Ui32(v147)>>(uint(v128)%32))&v121)), 0, 4)))
		v174 = int32(15943840)
		v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+int32(base.Ui32(v147)>>(uint(v135)%32))&v121)), 0, 4)))
		v181 = v115 ^ v93 ^ v124 ^ v133 ^ v140 ^ v153 ^ v162 ^ v171 ^ v180
		v184 = v106 ^ base.I32_rotl(v181, v107)
		v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v184&v110<<(uint(v112)%32))), 0, 4)))
		v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(base.Ui32(v184)>>(uint(v119)%32))&v121)), 0, 4)))
		v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(base.Ui32(v184)>>(uint(v128)%32))&v121)), 0, 4)))
		v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+int32(base.Ui32(v184)>>(uint(v135)%32))&v121)), 0, 4)))
		v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(12))), 0, 4)))
		v215 = v214 ^ v181
		v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v215&v110<<(uint(v112)%32))), 0, 4)))
		v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(base.Ui32(v215)>>(uint(v119)%32))&v121)), 0, 4)))
		v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(base.Ui32(v215)>>(uint(v128)%32))&v121)), 0, 4)))
		v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+int32(base.Ui32(v215)>>(uint(v135)%32))&v121)), 0, 4)))
		v244 = v92 ^ (v190 ^ v196 ^ v203 ^ v210 ^ v221 ^ v228 ^ v235 ^ v242)
		v246 = v94 + int32(16)
		if v246 != int32(128) {
			v92 = v244
			v93 = v181
			v94 = v246
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = v244
	v252 = v9 + int32(8)
	v254 = v9 + int32(12)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	v275 = v268
	v276 = v269
	v277 = int32(0)
	for {
		v284 = l0 + int32(128) + v277
		v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
		v286 = int32(15945120)
		v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+int32(8))), 0, 4)))
		v290 = int32(28)
		v292 = v285 ^ base.I32_rotl(v275, v290)
		v293 = int32(63)
		v295 = int32(2)
		v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286+v292&v293<<(uint(v295)%32))), 0, 4)))
		v300 = int32(15943584)
		v301 = int32(15944608)
		v302 = int32(6)
		v304 = int32(252)
		v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301+int32(base.Ui32(v292)>>(uint(v302)%32))&v304)), 0, 4)))
		v310 = int32(15944096)
		v311 = int32(14)
		v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(base.Ui32(v292)>>(uint(v311)%32))&v304)), 0, 4)))
		v318 = int32(22)
		v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v292)>>(uint(v318)%32))&v304)), 0, 4)))
		v326 = int32(15945376)
		v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+int32(4))), 0, 4)))
		v330 = v329 ^ v275
		v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326+v330&v293<<(uint(v295)%32))), 0, 4)))
		v339 = int32(15944864)
		v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339+int32(base.Ui32(v330)>>(uint(v302)%32))&v304)), 0, 4)))
		v348 = int32(15944352)
		v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348+int32(base.Ui32(v330)>>(uint(v311)%32))&v304)), 0, 4)))
		v357 = int32(15943840)
		v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+int32(base.Ui32(v330)>>(uint(v318)%32))&v304)), 0, 4)))
		v364 = v298 ^ v276 ^ v307 ^ v316 ^ v323 ^ v336 ^ v345 ^ v354 ^ v363
		v367 = v289 ^ base.I32_rotl(v364, v290)
		v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286+v367&v293<<(uint(v295)%32))), 0, 4)))
		v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301+int32(base.Ui32(v367)>>(uint(v302)%32))&v304)), 0, 4)))
		v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(base.Ui32(v367)>>(uint(v311)%32))&v304)), 0, 4)))
		v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(base.Ui32(v367)>>(uint(v318)%32))&v304)), 0, 4)))
		v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284+int32(12))), 0, 4)))
		v398 = v397 ^ v364
		v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326+v398&v293<<(uint(v295)%32))), 0, 4)))
		v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339+int32(base.Ui32(v398)>>(uint(v302)%32))&v304)), 0, 4)))
		v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348+int32(base.Ui32(v398)>>(uint(v311)%32))&v304)), 0, 4)))
		v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+int32(base.Ui32(v398)>>(uint(v318)%32))&v304)), 0, 4)))
		v427 = v275 ^ (v373 ^ v379 ^ v386 ^ v393 ^ v404 ^ v411 ^ v418 ^ v425)
		v429 = v277 + int32(16)
		if v429 != int32(128) {
			v275 = v427
			v276 = v364
			v277 = v429
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = v364
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v427
	v435 = v9 + int32(12)
	v437 = v9 + int32(8)
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
	v458 = v451
	v459 = v452
	v460 = int32(0)
	for {
		v467 = l0 + int32(256) + v460
		v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4)))
		v469 = int32(15945120)
		v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467+int32(8))), 0, 4)))
		v473 = int32(28)
		v475 = v468 ^ base.I32_rotl(v458, v473)
		v476 = int32(63)
		v478 = int32(2)
		v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469+v475&v476<<(uint(v478)%32))), 0, 4)))
		v483 = int32(15943584)
		v484 = int32(15944608)
		v485 = int32(6)
		v487 = int32(252)
		v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+int32(base.Ui32(v475)>>(uint(v485)%32))&v487)), 0, 4)))
		v493 = int32(15944096)
		v494 = int32(14)
		v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+int32(base.Ui32(v475)>>(uint(v494)%32))&v487)), 0, 4)))
		v501 = int32(22)
		v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483+int32(base.Ui32(v475)>>(uint(v501)%32))&v487)), 0, 4)))
		v509 = int32(15945376)
		v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467+int32(4))), 0, 4)))
		v513 = v512 ^ v458
		v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509+v513&v476<<(uint(v478)%32))), 0, 4)))
		v522 = int32(15944864)
		v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522+int32(base.Ui32(v513)>>(uint(v485)%32))&v487)), 0, 4)))
		v531 = int32(15944352)
		v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531+int32(base.Ui32(v513)>>(uint(v494)%32))&v487)), 0, 4)))
		v540 = int32(15943840)
		v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540+int32(base.Ui32(v513)>>(uint(v501)%32))&v487)), 0, 4)))
		v547 = v481 ^ v459 ^ v490 ^ v499 ^ v506 ^ v519 ^ v528 ^ v537 ^ v546
		v550 = v472 ^ base.I32_rotl(v547, v473)
		v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469+v550&v476<<(uint(v478)%32))), 0, 4)))
		v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+int32(base.Ui32(v550)>>(uint(v485)%32))&v487)), 0, 4)))
		v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+int32(base.Ui32(v550)>>(uint(v494)%32))&v487)), 0, 4)))
		v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483+int32(base.Ui32(v550)>>(uint(v501)%32))&v487)), 0, 4)))
		v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467+int32(12))), 0, 4)))
		v581 = v580 ^ v547
		v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509+v581&v476<<(uint(v478)%32))), 0, 4)))
		v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522+int32(base.Ui32(v581)>>(uint(v485)%32))&v487)), 0, 4)))
		v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531+int32(base.Ui32(v581)>>(uint(v494)%32))&v487)), 0, 4)))
		v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540+int32(base.Ui32(v581)>>(uint(v501)%32))&v487)), 0, 4)))
		v610 = v458 ^ (v556 ^ v562 ^ v569 ^ v576 ^ v587 ^ v594 ^ v601 ^ v608)
		v612 = v460 + int32(16)
		if v612 != int32(128) {
			v458 = v610
			v459 = v547
			v460 = v612
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4))) = v547
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4))) = v610
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v620 = base.I32_rotl(v618, int32(31))
	v623 = (v617 ^ v620) & int32(-1431655766)
	v626 = base.I32_rotl(v623^v617, int32(23))
	v627 = v623 ^ v620
	v630 = (v626 ^ v627) & int32(16711935)
	v633 = base.I32_rotl(v630^v626, int32(6))
	v634 = v630 ^ v627
	v637 = (v633 ^ v634) & int32(858993459)
	v640 = base.I32_rotl(v637^v633, int32(18))
	v641 = v637 ^ v634
	v644 = (v640 ^ v641) & int32(-65536)
	v646 = int32(20)
	v647 = base.I32_rotl(v644^v640, v646)
	v648 = v644 ^ v641
	v651 = (v647 ^ v648) & int32(-252645136)
	v652 = v651 ^ v647
	v658 = int32(-16711936)
	v660 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(base.Ui32((base.I32_rotl(v652, int32(28))^base.I32_rotr(v652, v646))&v658)>>(uint(v660)%32)) ^ base.I32_rotr(v652, int32(12))
	v666 = v651 ^ v648
	v667 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(base.Ui32((v666^base.I32_rotr(v666, v667))&v658)>>(uint(v660)%32)) ^ base.I32_rotr(v666, v660)
	m.G0 = v9 + v667
	return
}
func F__DH_compute_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v338 int32
	_ = v338
	var v344 int32
	_ = v344
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v393 int32
	_ = v393
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v527 int32
	_ = v527
	var v538 int32
	_ = v538
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v573 int32
	_ = v573
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v595 int32
	_ = v595
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v672 int32
	_ = v672
	var v678 int32
	_ = v678
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v710 int32
	_ = v710
	var v727 int32
	_ = v727
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v770 int32
	_ = v770
	var v775 int32
	_ = v775
	var v781 int32
	_ = v781
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v807 int32
	_ = v807
	var v813 int32
	_ = v813
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v837 int32
	_ = v837
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v845 int32
	_ = v845
	var v850 int32
	_ = v850
	var v861 int32
	_ = v861
	var v872 int32
	_ = v872
	var v894 int32
	_ = v894
	var v899 int32
	_ = v899
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v919 int32
	_ = v919
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v926 int32
	_ = v926
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v936 int32
	_ = v936
	var v940 int32
	_ = v940
	var v944 int32
	_ = v944
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v951 int32
	_ = v951
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v1002 int32
	_ = v1002
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1011 int32
	_ = v1011
	var v1015 int32
	_ = v1015
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1029 int32
	_ = v1029
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1044 int32
	_ = v1044
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(2064)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2060, 4))) = v5
	if l2 == v5 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v12 + int32(2064)
	return v1044
L2:
	;
	v1041 = base.AtomicFence(m)
	v1044 = v1040
	goto L1
L3:
	;
	v1029 = base.AtomicFence(m)
	base.MemoryFill(m, v12, int32(0), int32(1024))
	v1040 = int32(-1)
	goto L2
L4:
	;
	if l1 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v20 == int32(0) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v23 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v28 = int32(0)
	if v24 == v28 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v24 != 0 {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2060, 4))) = int32(0)
	goto L3
L11:
	;
	goto L10
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2060, 4))) = v88
	if v88 == int32(0) {
		goto L3
	} else {
		goto L32
	}
L13:
	;
	v88 = int32(0)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))))
	if v34 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v88 = (v78 + int32(7)) >> (uint(int32(3)) % 32)
	goto L12
L17:
	;
	v78 = v28
	goto L16
L18:
	;
	goto L19
L19:
	;
	v46 = v34<<(uint(int32(2))%32) + v24 + int32(4)
	v48 = v34 << (uint(int32(5)) % 32)
	v49 = v34 + int32(1)
	goto L21
L20:
	;
	if base.Ui32(v50) <= base.Ui32(int32(65535)) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v50 != 0 {
		goto L20
	} else {
		goto L23
	}
L22:
	;
	v78 = int32(0)
	goto L16
L23:
	;
	v56 = v49 - int32(1)
	if int32(2) <= v56 {
		v46 = v46 - int32(4)
		v48 = v48 - int32(32)
		v49 = v56
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v78 = v48 - base.I32_clz(v50)
	goto L16
L26:
	;
	goto L27
L27:
	;
	if v50 < int32(0) {
		v78 = v48
		goto L16
	} else {
		goto L28
	}
L28:
	;
	v67 = v50
	v68 = v48
	goto L29
L29:
	;
	v70 = int32(1)
	v71 = v68 - v70
	v73 = v67 << (uint(v70) % 32)
	if int32(0) <= v73 {
		v67 = v73
		v68 = v71
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v78 = v71
	goto L16
L31:
	;
	goto L30
L32:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v92 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v162 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L34:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	if v95 == int32(0) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v98 = int32(0)
	if v95 == v98 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v158 <= int32(1024) {
		goto L33
	} else {
		goto L56
	}
L37:
	;
	v158 = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
	if v104 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v158 = (v148 + int32(7)) >> (uint(int32(3)) % 32)
	goto L36
L41:
	;
	v148 = v98
	goto L40
L42:
	;
	goto L43
L43:
	;
	v116 = v104<<(uint(int32(2))%32) + v95 + int32(4)
	v118 = v104 << (uint(int32(5)) % 32)
	v119 = v104 + int32(1)
	goto L45
L44:
	;
	if base.Ui32(v120) <= base.Ui32(int32(65535)) {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	if v120 != 0 {
		goto L44
	} else {
		goto L47
	}
L46:
	;
	v148 = int32(0)
	goto L40
L47:
	;
	v126 = v119 - int32(1)
	if int32(2) <= v126 {
		v116 = v116 - int32(4)
		v118 = v118 - int32(32)
		v119 = v126
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	v148 = v118 - base.I32_clz(v120)
	goto L40
L50:
	;
	goto L51
L51:
	;
	if v120 < int32(0) {
		v148 = v118
		goto L40
	} else {
		goto L52
	}
L52:
	;
	v137 = v120
	v138 = v118
	goto L53
L53:
	;
	v140 = int32(1)
	v141 = v138 - v140
	v143 = v137 << (uint(v140) % 32)
	if int32(0) <= v143 {
		v137 = v143
		v138 = v141
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v148 = v141
	goto L40
L55:
	;
	goto L54
L56:
	;
	goto L3
L57:
	;
	v228 = int32(-1)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v229 == int32(0) {
		v1044 = v228
		goto L1
	} else {
		goto L80
	}
L58:
	;
	v165 = int32(0)
	if v162 == v165 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	if v225 <= int32(1024) {
		goto L57
	} else {
		goto L79
	}
L60:
	;
	v225 = int32(0)
	goto L59
L61:
	;
	goto L62
L62:
	;
	v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 2))))
	if v171 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v225 = (v215 + int32(7)) >> (uint(int32(3)) % 32)
	goto L59
L64:
	;
	v215 = v165
	goto L63
L65:
	;
	goto L66
L66:
	;
	v183 = v171<<(uint(int32(2))%32) + v162 + int32(4)
	v185 = v171 << (uint(int32(5)) % 32)
	v186 = v171 + int32(1)
	goto L68
L67:
	;
	if base.Ui32(v187) <= base.Ui32(int32(65535)) {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	if v187 != 0 {
		goto L67
	} else {
		goto L70
	}
L69:
	;
	v215 = int32(0)
	goto L63
L70:
	;
	v193 = v186 - int32(1)
	if int32(2) <= v193 {
		v183 = v183 - int32(4)
		v185 = v185 - int32(32)
		v186 = v193
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v215 = v185 - base.I32_clz(v187)
	goto L63
L73:
	;
	goto L74
L74:
	;
	if v187 < int32(0) {
		v215 = v185
		goto L63
	} else {
		goto L75
	}
L75:
	;
	v204 = v187
	v205 = v185
	goto L76
L76:
	;
	v207 = int32(1)
	v208 = v205 - v207
	v210 = v204 << (uint(v207) % 32)
	if int32(0) <= v210 {
		v204 = v210
		v205 = v208
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v215 = v208
	goto L63
L78:
	;
	goto L77
L79:
	;
	goto L3
L80:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 4, 4)))
	if v232 == int32(0) {
		v1044 = v228
		goto L1
	} else {
		goto L81
	}
L81:
	;
	v235 = int32(0)
	if v232 == v235 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 4, 4)))
	v297 = int32(0)
	v309 = int32(-98)
	if v296 == v297 {
		v538 = v309
		goto L103
	} else {
		goto L104
	}
L83:
	;
	v295 = int32(0)
	goto L82
L84:
	;
	goto L85
L85:
	;
	v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 2))))
	if v241 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v295 = (v285 + int32(7)) >> (uint(int32(3)) % 32)
	goto L82
L87:
	;
	v285 = v235
	goto L86
L88:
	;
	goto L89
L89:
	;
	v253 = v241<<(uint(int32(2))%32) + v232 + int32(4)
	v255 = v241 << (uint(int32(5)) % 32)
	v256 = v241 + int32(1)
	goto L91
L90:
	;
	if base.Ui32(v257) <= base.Ui32(int32(65535)) {
		goto L95
	} else {
		goto L96
	}
L91:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	if v257 != 0 {
		goto L90
	} else {
		goto L93
	}
L92:
	;
	v285 = int32(0)
	goto L86
L93:
	;
	v263 = v256 - int32(1)
	if int32(2) <= v263 {
		v253 = v253 - int32(4)
		v255 = v255 - int32(32)
		v256 = v263
		goto L91
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	v285 = v255 - base.I32_clz(v257)
	goto L86
L96:
	;
	goto L97
L97:
	;
	if v257 < int32(0) {
		v285 = v255
		goto L86
	} else {
		goto L98
	}
L98:
	;
	v274 = v257
	v275 = v255
	goto L99
L99:
	;
	v277 = int32(1)
	v278 = v275 - v277
	v280 = v274 << (uint(v277) % 32)
	if int32(0) <= v280 {
		v274 = v280
		v275 = v278
		goto L99
	} else {
		goto L101
	}
L100:
	;
	v285 = v278
	goto L86
L101:
	;
	goto L100
L102:
	;
	if v560 != 0 {
		v1044 = v228
		goto L1
	} else {
		goto L150
	}
L103:
	;
	v560 = v538
	goto L102
L104:
	;
	v312 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 2))))
	if v312 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	if v12 == int32(0) {
		v538 = v309
		goto L103
	} else {
		goto L121
	}
L106:
	;
	v376 = v297
	goto L105
L107:
	;
	goto L108
L108:
	;
	v326 = v312 << (uint(int32(5)) % 32)
	v327 = v312 + int32(1)
	v328 = v312<<(uint(int32(2))%32) + v296 + int32(4)
	goto L110
L109:
	;
	if base.Ui32(v338) <= base.Ui32(int32(65535)) {
		goto L114
	} else {
		goto L115
	}
L110:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	if v338 != 0 {
		goto L109
	} else {
		goto L112
	}
L111:
	;
	v376 = int32(0)
	goto L105
L112:
	;
	v344 = v327 - int32(1)
	if int32(2) <= v344 {
		v326 = v326 - int32(32)
		v327 = v344
		v328 = v328 - int32(4)
		goto L110
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	v376 = v326 - base.I32_clz(v338)
	goto L105
L115:
	;
	goto L116
L116:
	;
	if v338 < int32(0) {
		v376 = v326
		goto L105
	} else {
		goto L117
	}
L117:
	;
	v356 = v326
	v359 = v338
	goto L118
L118:
	;
	v368 = int32(1)
	v369 = v356 - v368
	v371 = v359 << (uint(v368) % 32)
	if int32(0) <= v371 {
		v356 = v369
		v359 = v371
		goto L118
	} else {
		goto L120
	}
L119:
	;
	v376 = v369
	goto L105
L120:
	;
	goto L119
L121:
	;
	v393 = (v376 + int32(7)) >> (uint(int32(3)) % 32)
	if v393 < int32(0) {
		v538 = v309
		goto L103
	} else {
		goto L122
	}
L122:
	;
	if v393 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v527 = int32(0)
	if v516 == v527 {
		v538 = v527
		goto L103
	} else {
		goto L149
	}
L124:
	;
	if v393 != 0 {
		v516 = v393
		goto L123
	} else {
		goto L148
	}
L125:
	;
	if v312 == int32(0) {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v393-int32(1))), 0, 1))) = uint8(v404)
	v407 = int32(base.Ui32(v404) >> (uint(int32(8)) % 32))
	v408 = int32(2)
	v411 = int32(base.Ui32(v393+v408) >> (uint(v408) % 32))
	if v411 != 0 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v503 = int32(-98)
	if v493 != 0 {
		goto L142
	} else {
		goto L143
	}
L128:
	;
	v420 = int32(0)
	v424 = v420
	v426 = v407
	v427 = v404
	v428 = v420
	v430 = int32(-1)
	v431 = v12 - int32(5)
	goto L131
L129:
	;
	v479 = v407
	goto L130
L130:
	;
	v493 = v479
	v495 = v411
	goto L127
L131:
	;
	v436 = v393 + v431
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(3))), 0, 1))) = uint8(v426)
	v441 = int32(base.Ui32(v427) >> (uint(int32(16)) % 32))
	if v424 == v393-int32(2) {
		v493 = v441
		v495 = v428
		goto L127
	} else {
		goto L133
	}
L132:
	;
	v479 = v473
	goto L130
L133:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(2))), 0, 1))) = uint8(v441)
	v447 = int32(base.Ui32(v427) >> (uint(int32(24)) % 32))
	if base.Ui32(v393+v430) < base.Ui32(int32(3)) {
		v493 = v447
		v495 = v428
		goto L127
	} else {
		goto L134
	}
L134:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436+int32(1))), 0, 1))) = uint8(v447)
	if v424 == v393-int32(4) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v493 = int32(0)
	v495 = v428
	goto L127
L136:
	;
	goto L137
L137:
	;
	v457 = v428 + int32(1)
	v458 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 2))))
	if base.Ui32(v458) <= base.Ui32(v457) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v516 = v393 - v424 - int32(4)
	goto L123
L139:
	;
	goto L140
L140:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+(v296+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 1))) = uint8(v464)
	v466 = int32(4)
	v473 = int32(base.Ui32(v464) >> (uint(int32(8)) % 32))
	if v457 != v411 {
		v424 = v424 + v466
		v426 = v473
		v427 = v464
		v428 = v457
		v430 = v430 - v466
		v431 = v431 - v466
		goto L131
	} else {
		goto L141
	}
L141:
	;
	goto L132
L142:
	;
	v506 = v503
	goto L144
L143:
	;
	v506 = int32(0)
	goto L144
L144:
	;
	v507 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 2))))
	if base.Ui32(v495) < base.Ui32(v507-int32(1)) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v511 = v503
	goto L147
L146:
	;
	v511 = v506
	goto L147
L147:
	;
	v560 = v511
	goto L102
L148:
	;
	v560 = int32(0)
	goto L102
L149:
	;
	base.MemoryFill(m, v12, int32(0), v516)
	v538 = v527
	goto L103
L150:
	;
	if v295 <= int32(0) {
		v1044 = v228
		goto L1
	} else {
		goto L151
	}
L151:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v563 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	v1007 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(v295) {
		goto L277
	} else {
		goto L278
	}
L153:
	;
	v1006 = int32(-1)
	goto L152
L154:
	;
	goto L155
L155:
	;
	v567 = int32(0)
	if v563 == v567 {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v630 = v12 + int32(1024)
	v631 = int32(0)
	v643 = int32(-98)
	if v628 == v631 {
		v872 = v643
		goto L177
	} else {
		goto L178
	}
L157:
	;
	v627 = int32(0)
	goto L156
L158:
	;
	goto L159
L159:
	;
	v573 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 2))))
	if v573 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	v627 = (v617 + int32(7)) >> (uint(int32(3)) % 32)
	goto L156
L161:
	;
	v617 = v567
	goto L160
L162:
	;
	goto L163
L163:
	;
	v585 = v573<<(uint(int32(2))%32) + v563 + int32(4)
	v587 = v573 << (uint(int32(5)) % 32)
	v588 = v573 + int32(1)
	goto L165
L164:
	;
	if base.Ui32(v589) <= base.Ui32(int32(65535)) {
		goto L169
	} else {
		goto L170
	}
L165:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 0, 4)))
	if v589 != 0 {
		goto L164
	} else {
		goto L167
	}
L166:
	;
	v617 = int32(0)
	goto L160
L167:
	;
	v595 = v588 - int32(1)
	if int32(2) <= v595 {
		v585 = v585 - int32(4)
		v587 = v587 - int32(32)
		v588 = v595
		goto L165
	} else {
		goto L168
	}
L168:
	;
	goto L166
L169:
	;
	v617 = v587 - base.I32_clz(v589)
	goto L160
L170:
	;
	goto L171
L171:
	;
	if v589 < int32(0) {
		v617 = v587
		goto L160
	} else {
		goto L172
	}
L172:
	;
	v606 = v589
	v607 = v587
	goto L173
L173:
	;
	v609 = int32(1)
	v610 = v607 - v609
	v612 = v606 << (uint(v609) % 32)
	if int32(0) <= v612 {
		v606 = v612
		v607 = v610
		goto L173
	} else {
		goto L175
	}
L174:
	;
	v617 = v610
	goto L160
L175:
	;
	goto L174
L176:
	;
	if v627 <= int32(0) {
		goto L224
	} else {
		goto L225
	}
L177:
	;
	v894 = v872
	goto L176
L178:
	;
	v646 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
	if v646 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	if v630 == int32(0) {
		v872 = v643
		goto L177
	} else {
		goto L195
	}
L180:
	;
	v710 = v631
	goto L179
L181:
	;
	goto L182
L182:
	;
	v660 = v646 << (uint(int32(5)) % 32)
	v661 = v646 + int32(1)
	v662 = v646<<(uint(int32(2))%32) + v628 + int32(4)
	goto L184
L183:
	;
	if base.Ui32(v672) <= base.Ui32(int32(65535)) {
		goto L188
	} else {
		goto L189
	}
L184:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 4)))
	if v672 != 0 {
		goto L183
	} else {
		goto L186
	}
L185:
	;
	v710 = int32(0)
	goto L179
L186:
	;
	v678 = v661 - int32(1)
	if int32(2) <= v678 {
		v660 = v660 - int32(32)
		v661 = v678
		v662 = v662 - int32(4)
		goto L184
	} else {
		goto L187
	}
L187:
	;
	goto L185
L188:
	;
	v710 = v660 - base.I32_clz(v672)
	goto L179
L189:
	;
	goto L190
L190:
	;
	if v672 < int32(0) {
		v710 = v660
		goto L179
	} else {
		goto L191
	}
L191:
	;
	v690 = v660
	v693 = v672
	goto L192
L192:
	;
	v702 = int32(1)
	v703 = v690 - v702
	v705 = v693 << (uint(v702) % 32)
	if int32(0) <= v705 {
		v690 = v703
		v693 = v705
		goto L192
	} else {
		goto L194
	}
L193:
	;
	v710 = v703
	goto L179
L194:
	;
	goto L193
L195:
	;
	v727 = (v710 + int32(7)) >> (uint(int32(3)) % 32)
	if v727 < int32(0) {
		v872 = v643
		goto L177
	} else {
		goto L196
	}
L196:
	;
	if v727 == int32(0) {
		goto L198
	} else {
		goto L199
	}
L197:
	;
	v861 = int32(0)
	if v850 == v861 {
		v872 = v861
		goto L177
	} else {
		goto L223
	}
L198:
	;
	if v727 != 0 {
		v850 = v727
		goto L197
	} else {
		goto L222
	}
L199:
	;
	if v646 == int32(0) {
		goto L198
	} else {
		goto L200
	}
L200:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630+v727-int32(1))), 0, 1))) = uint8(v738)
	v741 = int32(base.Ui32(v738) >> (uint(int32(8)) % 32))
	v742 = int32(2)
	v745 = int32(base.Ui32(v727+v742) >> (uint(v742) % 32))
	if v745 != 0 {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	v837 = int32(-98)
	if v827 != 0 {
		goto L216
	} else {
		goto L217
	}
L202:
	;
	v754 = int32(0)
	v758 = v754
	v760 = v741
	v761 = v738
	v762 = v754
	v764 = int32(-1)
	v765 = v630 - int32(5)
	goto L205
L203:
	;
	v813 = v741
	goto L204
L204:
	;
	v827 = v813
	v829 = v745
	goto L201
L205:
	;
	v770 = v727 + v765
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770+int32(3))), 0, 1))) = uint8(v760)
	v775 = int32(base.Ui32(v761) >> (uint(int32(16)) % 32))
	if v758 == v727-int32(2) {
		v827 = v775
		v829 = v762
		goto L201
	} else {
		goto L207
	}
L206:
	;
	v813 = v807
	goto L204
L207:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770+int32(2))), 0, 1))) = uint8(v775)
	v781 = int32(base.Ui32(v761) >> (uint(int32(24)) % 32))
	if base.Ui32(v727+v764) < base.Ui32(int32(3)) {
		v827 = v781
		v829 = v762
		goto L201
	} else {
		goto L208
	}
L208:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770+int32(1))), 0, 1))) = uint8(v781)
	if v758 == v727-int32(4) {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v827 = int32(0)
	v829 = v762
	goto L201
L210:
	;
	goto L211
L211:
	;
	v791 = v762 + int32(1)
	v792 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
	if base.Ui32(v792) <= base.Ui32(v791) {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v850 = v727 - v758 - int32(4)
	goto L197
L213:
	;
	goto L214
L214:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758+(v628+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 0, 1))) = uint8(v798)
	v800 = int32(4)
	v807 = int32(base.Ui32(v798) >> (uint(int32(8)) % 32))
	if v791 != v745 {
		v758 = v758 + v800
		v760 = v807
		v761 = v798
		v762 = v791
		v764 = v764 - v800
		v765 = v765 - v800
		goto L205
	} else {
		goto L215
	}
L215:
	;
	goto L206
L216:
	;
	v840 = v837
	goto L218
L217:
	;
	v840 = int32(0)
	goto L218
L218:
	;
	v841 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
	if base.Ui32(v829) < base.Ui32(v841-int32(1)) {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	v845 = v837
	goto L221
L220:
	;
	v845 = v840
	goto L221
L221:
	;
	v894 = v845
	goto L176
L222:
	;
	v894 = int32(0)
	goto L176
L223:
	;
	base.MemoryFill(m, v630, int32(0), v850)
	v872 = v861
	goto L177
L224:
	;
	v1006 = int32(-1)
	goto L152
L225:
	;
	goto L226
L226:
	;
	if v894 != 0 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v1006 = int32(-1)
	goto L152
L228:
	;
	goto L229
L229:
	;
	v899 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 1))))
	if v899 != 0 {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	if l3 != 0 {
		goto L250
	} else {
		goto L251
	}
L231:
	;
	if l2 == int32(0) {
		goto L234
	} else {
		goto L235
	}
L232:
	;
	if v940 == int32(1) {
		goto L230
	} else {
		goto L247
	}
L233:
	;
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v911 = F_wc_FreeDhKey(m, v910)
	mBase = m.M
	v912 = int32(-1)
	v913 = F_wc_InitDhKey(m, v910)
	mBase = m.M
	if v913 != 0 {
		v936 = v912
		goto L238
	} else {
		goto L239
	}
L234:
	;
	v940 = int32(-1)
	goto L232
L235:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v905 == int32(0) {
		goto L234
	} else {
		goto L236
	}
L236:
	;
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v908 != 0 {
		goto L233
	} else {
		goto L237
	}
L237:
	;
	goto L234
L238:
	;
	v940 = v936
	goto L232
L239:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v914 == int32(0) {
		v936 = v912
		goto L238
	} else {
		goto L240
	}
L240:
	;
	if v910 == int32(0) {
		v936 = v912
		goto L238
	} else {
		goto L241
	}
L241:
	;
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 4, 4)))
	if v919 == int32(0) {
		v936 = v912
		goto L238
	} else {
		goto L242
	}
L242:
	;
	v922 = F_sp_copy(m, v919, v910)
	mBase = m.M
	if v922 != 0 {
		v936 = v912
		goto L238
	} else {
		goto L243
	}
L243:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v923 == int32(0) {
		v936 = v912
		goto L238
	} else {
		goto L244
	}
L244:
	;
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 4, 4)))
	if v926 == int32(0) {
		v936 = v912
		goto L238
	} else {
		goto L245
	}
L245:
	;
	v931 = F_sp_copy(m, v926, v910+int32(2060))
	mBase = m.M
	if v931 != 0 {
		v936 = v912
		goto L238
	} else {
		goto L246
	}
L246:
	;
	v932 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 1))) = uint8(v932)
	v936 = v932
	goto L238
L247:
	;
	v1006 = int32(-1)
	goto L152
L248:
	;
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2060, 4)))
	v1006 = v1002
	goto L152
L249:
	;
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2060, 4)))
	if base.Ui32(v88) <= base.Ui32(v996) {
		goto L270
	} else {
		goto L271
	}
L250:
	;
	v946 = v12 + int32(2060)
	v948 = v12 + int32(1024)
	v951 = int32(-173)
	if v944 == int32(0) {
		v969 = v951
		goto L254
	} else {
		goto L255
	}
L251:
	;
	goto L252
L252:
	;
	v976 = v12 + int32(2060)
	v978 = v12 + int32(1024)
	v980 = int32(-173)
	if v944 == int32(0) {
		v993 = v980
		goto L263
	} else {
		goto L264
	}
L253:
	;
	if int32(0) <= v969 {
		goto L249
	} else {
		goto L261
	}
L254:
	;
	goto L253
L255:
	;
	if l0 == int32(0) {
		v969 = v951
		goto L254
	} else {
		goto L256
	}
L256:
	;
	if v946 == int32(0) {
		v969 = v951
		goto L254
	} else {
		goto L257
	}
L257:
	;
	if v12 == int32(0) {
		v969 = v951
		goto L254
	} else {
		goto L258
	}
L258:
	;
	if v948 == int32(0) {
		v969 = v951
		goto L254
	} else {
		goto L259
	}
L259:
	;
	v963 = F_sp_unsigned_bin_size(m, v944)
	mBase = m.M
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946)), 0, 4)))
	if base.Ui32(v964) < base.Ui32(v963) {
		v969 = int32(-132)
		goto L254
	} else {
		goto L260
	}
L260:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946)), 0, 4))) = v963
	v968 = F_wc_DhAgree_Sync(m, v944, l0, v946, v12, v295, v948, v627, int32(1))
	mBase = m.M
	v969 = v968
	goto L254
L261:
	;
	v1006 = int32(-1)
	goto L152
L262:
	;
	if int32(0) <= v993 {
		goto L248
	} else {
		goto L269
	}
L263:
	;
	goto L262
L264:
	;
	if l0 == int32(0) {
		v993 = v980
		goto L263
	} else {
		goto L265
	}
L265:
	;
	if v976 == int32(0) {
		v993 = v980
		goto L263
	} else {
		goto L266
	}
L266:
	;
	if v12 == int32(0) {
		v993 = v980
		goto L263
	} else {
		goto L267
	}
L267:
	;
	if v978 == int32(0) {
		v993 = v980
		goto L263
	} else {
		goto L268
	}
L268:
	;
	v992 = F_wc_DhAgree_Sync(m, v944, l0, v976, v12, v295, v978, v627, int32(0))
	mBase = m.M
	v993 = v992
	goto L263
L269:
	;
	v1006 = int32(-1)
	goto L152
L270:
	;
	v1006 = v996
	goto L152
L271:
	;
	goto L272
L272:
	;
	v998 = v88 - v996
	if v998 != 0 {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	base.MemoryFill(m, l0, int32(0), v998)
	goto L275
L274:
	;
	goto L275
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2060, 4))) = v88
	v1006 = v88
	goto L152
L276:
	;
	v1040 = v1006
	goto L2
L277:
	;
	v1011 = v295 & int32(2147483644)
	if v1011 != 0 {
		goto L280
	} else {
		goto L281
	}
L278:
	;
	v1019 = v12
	v1020 = v295
	goto L279
L279:
	;
	if v1020 == int32(0) {
		goto L276
	} else {
		goto L284
	}
L280:
	;
	base.MemoryFill(m, v12, int32(0), v1011)
	goto L282
L281:
	;
	goto L282
L282:
	;
	v1015 = v295 & int32(3)
	if v1015 == int32(0) {
		goto L276
	} else {
		goto L283
	}
L283:
	;
	v1019 = v1011 + v12
	v1020 = v1015
	goto L279
L284:
	;
	base.MemoryFill(m, v1019, int32(0), v1020)
	goto L276
}
func F_d2i_make_pkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v7 == int32(0) {
		v11 = F_wolfSSL_Malloc(m, int32(92))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			if v11 == int32(0) {
				return int32(0)
			} else {
				v21 = int32(0)
				base.MemoryFill(m, v11+int32(8), v21, int32(84))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = int64(68719476736)
				v30 = F_wc_InitRng_ex(m, v11+int32(36), v21, int32(-2))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v30 != 0 {
						F_wolfSSL_Free(m, v11)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(16))), 0, 4))) = int32(1)
						v40 = v11
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4))) = l2
						if l2 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = l3
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v40
							return int32(1)
						} else {
							v44 = F_wolfSSL_Malloc(m, l2)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4))) = v44
								if v44 == int32(0) {
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if v57 == int32(0) {
										F_wolfSSL_EVP_PKEY_free(m, v40)
										mBase = m.M
										v61 = m.ExcPending
										if v61 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										return int32(0)
									}
								} else {
									if l2 == int32(0) {
									} else {
										base.MemoryCopy(m, v44, l1, l2)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = l3
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v40
									return int32(1)
								}
							}
						}
					}
				}
			}
		}
	} else {
		v40 = v7
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4))) = l2
		if l2 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v40
			return int32(1)
		} else {
			v44 = F_wolfSSL_Malloc(m, l2)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4))) = v44
				if v44 == int32(0) {
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v57 == int32(0) {
						F_wolfSSL_EVP_PKEY_free(m, v40)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					} else {
						return int32(0)
					}
				} else {
					if l2 == int32(0) {
					} else {
						base.MemoryCopy(m, v44, l1, l2)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v40
					return int32(1)
				}
			}
		}
	}
}
func F_deadlock(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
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
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l0
	v16 = F_deadlock_search(m, v10, l1, l2)
	mBase = m.M
	if v16 == int32(-2) {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v23 = base.B2i32(l3 == v20) * int32(132)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 19000256, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 19000256, 4))) = v24 + int32(1)
		v89 = int32(0)
		v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
		if v90 != 0 {
			if l2|v89 == int32(0) {
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 156, 4)))
				if v96 != 0 {
					v97 = int32(0)
				} else {
					v97 = int32(-3)
				}
				v98 = v97
			} else {
				v98 = v89
			}
			v100 = v90 + int32(72)
			v101 = F___pthread_mutex_lock(m, v100)
			mBase = m.M
			v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4)))
			if v102 < int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4))) = v102 & int32(2147483647)
				v118 = v90 + int32(24)
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
				if v120 == int32(0) {
					v124 = F___private_cond_signal(m, v118, int32(-1))
					mBase = m.M
				} else {
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
					if v125 != 0 {
						v127 = v90 + int32(32)
						for {
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
							v134 = base.AtomicRmwCmpxchg32(m, v127, int32(0), v130, v130+int32(1))
							if v130 != v134 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v127, int32(2147483647))
						mBase = m.M
					} else {
					}
				}
			} else {
				v111 = (v102 - int32(1)) & int32(65535)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4))) = v111 | v102&int32(2147418112)
				if v111 != 0 {
				} else {
					v118 = v90 + int32(24)
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
					if v120 == int32(0) {
						v124 = F___private_cond_signal(m, v118, int32(-1))
						mBase = m.M
					} else {
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
						if v125 != 0 {
							v127 = v90 + int32(32)
							for {
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
								v134 = base.AtomicRmwCmpxchg32(m, v127, int32(0), v130, v130+int32(1))
								if v130 != v134 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v127, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
				}
			}
			v145 = F___pthread_mutex_unlock(m, v100)
			mBase = m.M
			v148 = v98
		} else {
			v148 = v89
		}
		if v148 != int32(-1) {
			v243 = v148
		} else {
			v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
			v153 = v152
			if l0 == v153 {
				v243 = int32(-1)
			} else {
				v160 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 56, 1))) = uint8(v160)
				v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 28, 4)))
				v164 = v162 + int32(100)
				v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
				if v166 == int32(0) {
					v170 = F___private_cond_signal(m, v164, int32(-1))
					mBase = m.M
				} else {
					v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4)))
					if v171 != 0 {
						v173 = v162 + int32(108)
						for {
							v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
							v180 = base.AtomicRmwCmpxchg32(m, v173, int32(0), v176, v176+int32(1))
							if v176 != v180 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v173, int32(2147483647))
						mBase = m.M
					} else {
					}
				}
				v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 28, 4)))
				v192 = v190 + int32(72)
				v193 = F___pthread_mutex_lock(m, v192)
				mBase = m.M
				v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4)))
				if v194 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4))) = v194 & int32(2147483647)
					v210 = v190 + int32(24)
					v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
					if v212 == int32(0) {
						v216 = F___private_cond_signal(m, v210, int32(-1))
						mBase = m.M
					} else {
						v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
						if v217 != 0 {
							v219 = v190 + int32(32)
							for {
								v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
								v226 = base.AtomicRmwCmpxchg32(m, v219, int32(0), v222, v222+int32(1))
								if v222 != v226 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v219, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
				} else {
					v203 = (v194 - int32(1)) & int32(65535)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4))) = v203 | v194&int32(2147418112)
					if v203 != 0 {
					} else {
						v210 = v190 + int32(24)
						v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
						if v212 == int32(0) {
							v216 = F___private_cond_signal(m, v210, int32(-1))
							mBase = m.M
						} else {
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
							if v217 != 0 {
								v219 = v190 + int32(32)
								for {
									v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
									v226 = base.AtomicRmwCmpxchg32(m, v219, int32(0), v222, v222+int32(1))
									if v222 != v226 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v219, int32(2147483647))
								mBase = m.M
							} else {
							}
						}
					}
				}
				v237 = F___pthread_mutex_unlock(m, v192)
				mBase = m.M
				v243 = int32(0)
			}
		}
	} else {
		if l2 == int32(0) {
			v89 = v16
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			if v90 != 0 {
				if l2|v89 == int32(0) {
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 156, 4)))
					if v96 != 0 {
						v97 = int32(0)
					} else {
						v97 = int32(-3)
					}
					v98 = v97
				} else {
					v98 = v89
				}
				v100 = v90 + int32(72)
				v101 = F___pthread_mutex_lock(m, v100)
				mBase = m.M
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4)))
				if v102 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4))) = v102 & int32(2147483647)
					v118 = v90 + int32(24)
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
					if v120 == int32(0) {
						v124 = F___private_cond_signal(m, v118, int32(-1))
						mBase = m.M
					} else {
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
						if v125 != 0 {
							v127 = v90 + int32(32)
							for {
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
								v134 = base.AtomicRmwCmpxchg32(m, v127, int32(0), v130, v130+int32(1))
								if v130 != v134 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v127, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
				} else {
					v111 = (v102 - int32(1)) & int32(65535)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4))) = v111 | v102&int32(2147418112)
					if v111 != 0 {
					} else {
						v118 = v90 + int32(24)
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
						if v120 == int32(0) {
							v124 = F___private_cond_signal(m, v118, int32(-1))
							mBase = m.M
						} else {
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
							if v125 != 0 {
								v127 = v90 + int32(32)
								for {
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
									v134 = base.AtomicRmwCmpxchg32(m, v127, int32(0), v130, v130+int32(1))
									if v130 != v134 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v127, int32(2147483647))
								mBase = m.M
							} else {
							}
						}
					}
				}
				v145 = F___pthread_mutex_unlock(m, v100)
				mBase = m.M
				v148 = v98
			} else {
				v148 = v89
			}
			if v148 != int32(-1) {
				v243 = v148
			} else {
				v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
				v153 = v152
				if l0 == v153 {
					v243 = int32(-1)
				} else {
					v160 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 56, 1))) = uint8(v160)
					v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 28, 4)))
					v164 = v162 + int32(100)
					v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
					if v166 == int32(0) {
						v170 = F___private_cond_signal(m, v164, int32(-1))
						mBase = m.M
					} else {
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4)))
						if v171 != 0 {
							v173 = v162 + int32(108)
							for {
								v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
								v180 = base.AtomicRmwCmpxchg32(m, v173, int32(0), v176, v176+int32(1))
								if v176 != v180 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v173, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
					v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 28, 4)))
					v192 = v190 + int32(72)
					v193 = F___pthread_mutex_lock(m, v192)
					mBase = m.M
					v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4)))
					if v194 < int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4))) = v194 & int32(2147483647)
						v210 = v190 + int32(24)
						v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
						if v212 == int32(0) {
							v216 = F___private_cond_signal(m, v210, int32(-1))
							mBase = m.M
						} else {
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
							if v217 != 0 {
								v219 = v190 + int32(32)
								for {
									v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
									v226 = base.AtomicRmwCmpxchg32(m, v219, int32(0), v222, v222+int32(1))
									if v222 != v226 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v219, int32(2147483647))
								mBase = m.M
							} else {
							}
						}
					} else {
						v203 = (v194 - int32(1)) & int32(65535)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4))) = v203 | v194&int32(2147418112)
						if v203 != 0 {
						} else {
							v210 = v190 + int32(24)
							v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
							if v212 == int32(0) {
								v216 = F___private_cond_signal(m, v210, int32(-1))
								mBase = m.M
							} else {
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
								if v217 != 0 {
									v219 = v190 + int32(32)
									for {
										v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
										v226 = base.AtomicRmwCmpxchg32(m, v219, int32(0), v222, v222+int32(1))
										if v222 != v226 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v219, int32(2147483647))
									mBase = m.M
								} else {
								}
							}
						}
					}
					v237 = F___pthread_mutex_unlock(m, v192)
					mBase = m.M
					v243 = int32(0)
				}
			}
		} else {
			if v16 != int32(-1) {
				v89 = v16
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				if v90 != 0 {
					if l2|v89 == int32(0) {
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 156, 4)))
						if v96 != 0 {
							v97 = int32(0)
						} else {
							v97 = int32(-3)
						}
						v98 = v97
					} else {
						v98 = v89
					}
					v100 = v90 + int32(72)
					v101 = F___pthread_mutex_lock(m, v100)
					mBase = m.M
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4)))
					if v102 < int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4))) = v102 & int32(2147483647)
						v118 = v90 + int32(24)
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
						if v120 == int32(0) {
							v124 = F___private_cond_signal(m, v118, int32(-1))
							mBase = m.M
						} else {
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
							if v125 != 0 {
								v127 = v90 + int32(32)
								for {
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
									v134 = base.AtomicRmwCmpxchg32(m, v127, int32(0), v130, v130+int32(1))
									if v130 != v134 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v127, int32(2147483647))
								mBase = m.M
							} else {
							}
						}
					} else {
						v111 = (v102 - int32(1)) & int32(65535)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4))) = v111 | v102&int32(2147418112)
						if v111 != 0 {
						} else {
							v118 = v90 + int32(24)
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
							if v120 == int32(0) {
								v124 = F___private_cond_signal(m, v118, int32(-1))
								mBase = m.M
							} else {
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
								if v125 != 0 {
									v127 = v90 + int32(32)
									for {
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
										v134 = base.AtomicRmwCmpxchg32(m, v127, int32(0), v130, v130+int32(1))
										if v130 != v134 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v127, int32(2147483647))
									mBase = m.M
								} else {
								}
							}
						}
					}
					v145 = F___pthread_mutex_unlock(m, v100)
					mBase = m.M
					v148 = v98
				} else {
					v148 = v89
				}
				if v148 != int32(-1) {
					v243 = v148
				} else {
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
					v153 = v152
					if l0 == v153 {
						v243 = int32(-1)
					} else {
						v160 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 56, 1))) = uint8(v160)
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 28, 4)))
						v164 = v162 + int32(100)
						v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
						if v166 == int32(0) {
							v170 = F___private_cond_signal(m, v164, int32(-1))
							mBase = m.M
						} else {
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4)))
							if v171 != 0 {
								v173 = v162 + int32(108)
								for {
									v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
									v180 = base.AtomicRmwCmpxchg32(m, v173, int32(0), v176, v176+int32(1))
									if v176 != v180 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v173, int32(2147483647))
								mBase = m.M
							} else {
							}
						}
						v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 28, 4)))
						v192 = v190 + int32(72)
						v193 = F___pthread_mutex_lock(m, v192)
						mBase = m.M
						v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4)))
						if v194 < int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4))) = v194 & int32(2147483647)
							v210 = v190 + int32(24)
							v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
							if v212 == int32(0) {
								v216 = F___private_cond_signal(m, v210, int32(-1))
								mBase = m.M
							} else {
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
								if v217 != 0 {
									v219 = v190 + int32(32)
									for {
										v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
										v226 = base.AtomicRmwCmpxchg32(m, v219, int32(0), v222, v222+int32(1))
										if v222 != v226 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v219, int32(2147483647))
									mBase = m.M
								} else {
								}
							}
						} else {
							v203 = (v194 - int32(1)) & int32(65535)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4))) = v203 | v194&int32(2147418112)
							if v203 != 0 {
							} else {
								v210 = v190 + int32(24)
								v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
								if v212 == int32(0) {
									v216 = F___private_cond_signal(m, v210, int32(-1))
									mBase = m.M
								} else {
									v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
									if v217 != 0 {
										v219 = v190 + int32(32)
										for {
											v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
											v226 = base.AtomicRmwCmpxchg32(m, v219, int32(0), v222, v222+int32(1))
											if v222 != v226 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v219, int32(2147483647))
										mBase = m.M
									} else {
									}
								}
							}
						}
						v237 = F___pthread_mutex_unlock(m, v192)
						mBase = m.M
						v243 = int32(0)
					}
				}
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 52, 4)))
				if base.Ui32(v36) <= base.Ui32(v34) {
					v89 = int32(-1)
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					if v90 != 0 {
						if l2|v89 == int32(0) {
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 156, 4)))
							if v96 != 0 {
								v97 = int32(0)
							} else {
								v97 = int32(-3)
							}
							v98 = v97
						} else {
							v98 = v89
						}
						v100 = v90 + int32(72)
						v101 = F___pthread_mutex_lock(m, v100)
						mBase = m.M
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4)))
						if v102 < int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4))) = v102 & int32(2147483647)
							v118 = v90 + int32(24)
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
							if v120 == int32(0) {
								v124 = F___private_cond_signal(m, v118, int32(-1))
								mBase = m.M
							} else {
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
								if v125 != 0 {
									v127 = v90 + int32(32)
									for {
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
										v134 = base.AtomicRmwCmpxchg32(m, v127, int32(0), v130, v130+int32(1))
										if v130 != v134 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v127, int32(2147483647))
									mBase = m.M
								} else {
								}
							}
						} else {
							v111 = (v102 - int32(1)) & int32(65535)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4))) = v111 | v102&int32(2147418112)
							if v111 != 0 {
							} else {
								v118 = v90 + int32(24)
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
								if v120 == int32(0) {
									v124 = F___private_cond_signal(m, v118, int32(-1))
									mBase = m.M
								} else {
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
									if v125 != 0 {
										v127 = v90 + int32(32)
										for {
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
											v134 = base.AtomicRmwCmpxchg32(m, v127, int32(0), v130, v130+int32(1))
											if v130 != v134 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v127, int32(2147483647))
										mBase = m.M
									} else {
									}
								}
							}
						}
						v145 = F___pthread_mutex_unlock(m, v100)
						mBase = m.M
						v148 = v98
					} else {
						v148 = v89
					}
					if v148 != int32(-1) {
						v243 = v148
					} else {
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						v153 = v152
						if l0 == v153 {
							v243 = int32(-1)
						} else {
							v160 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 56, 1))) = uint8(v160)
							v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 28, 4)))
							v164 = v162 + int32(100)
							v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
							if v166 == int32(0) {
								v170 = F___private_cond_signal(m, v164, int32(-1))
								mBase = m.M
							} else {
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4)))
								if v171 != 0 {
									v173 = v162 + int32(108)
									for {
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
										v180 = base.AtomicRmwCmpxchg32(m, v173, int32(0), v176, v176+int32(1))
										if v176 != v180 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v173, int32(2147483647))
									mBase = m.M
								} else {
								}
							}
							v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 28, 4)))
							v192 = v190 + int32(72)
							v193 = F___pthread_mutex_lock(m, v192)
							mBase = m.M
							v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4)))
							if v194 < int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4))) = v194 & int32(2147483647)
								v210 = v190 + int32(24)
								v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
								if v212 == int32(0) {
									v216 = F___private_cond_signal(m, v210, int32(-1))
									mBase = m.M
								} else {
									v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
									if v217 != 0 {
										v219 = v190 + int32(32)
										for {
											v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
											v226 = base.AtomicRmwCmpxchg32(m, v219, int32(0), v222, v222+int32(1))
											if v222 != v226 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v219, int32(2147483647))
										mBase = m.M
									} else {
									}
								}
							} else {
								v203 = (v194 - int32(1)) & int32(65535)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4))) = v203 | v194&int32(2147418112)
								if v203 != 0 {
								} else {
									v210 = v190 + int32(24)
									v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
									if v212 == int32(0) {
										v216 = F___private_cond_signal(m, v210, int32(-1))
										mBase = m.M
									} else {
										v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
										if v217 != 0 {
											v219 = v190 + int32(32)
											for {
												v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
												v226 = base.AtomicRmwCmpxchg32(m, v219, int32(0), v222, v222+int32(1))
												if v222 != v226 {
													continue
												} else {
													break
												}
												break
											}
											F___wasilibc_futex_wake_wasix(m, v219, int32(2147483647))
											mBase = m.M
										} else {
										}
									}
								}
							}
							v237 = F___pthread_mutex_unlock(m, v192)
							mBase = m.M
							v243 = int32(0)
						}
					}
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					if v35 == v38 {
						v153 = l1
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
						v42 = v40 + int32(72)
						v43 = F___pthread_mutex_lock(m, v42)
						mBase = m.M
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 96, 4)))
						if v44 < int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 96, 4))) = v44 & int32(2147483647)
							v60 = v40 + int32(24)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
							if v62 == int32(0) {
								v66 = F___private_cond_signal(m, v60, int32(-1))
								mBase = m.M
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
								if v67 != 0 {
									v69 = v40 + int32(32)
									for {
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
										v76 = base.AtomicRmwCmpxchg32(m, v69, int32(0), v72, v72+int32(1))
										if v72 != v76 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v69, int32(2147483647))
									mBase = m.M
								} else {
								}
							}
						} else {
							v53 = (v44 - int32(1)) & int32(65535)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 96, 4))) = v53 | v44&int32(2147418112)
							if v53 != 0 {
							} else {
								v60 = v40 + int32(24)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
								if v62 == int32(0) {
									v66 = F___private_cond_signal(m, v60, int32(-1))
									mBase = m.M
								} else {
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
									if v67 != 0 {
										v69 = v40 + int32(32)
										for {
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
											v76 = base.AtomicRmwCmpxchg32(m, v69, int32(0), v72, v72+int32(1))
											if v72 != v76 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v69, int32(2147483647))
										mBase = m.M
									} else {
									}
								}
							}
						}
						v87 = F___pthread_mutex_unlock(m, v42)
						mBase = m.M
						v153 = l1
					}
					if l0 == v153 {
						v243 = int32(-1)
					} else {
						v160 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 56, 1))) = uint8(v160)
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 28, 4)))
						v164 = v162 + int32(100)
						v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
						if v166 == int32(0) {
							v170 = F___private_cond_signal(m, v164, int32(-1))
							mBase = m.M
						} else {
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4)))
							if v171 != 0 {
								v173 = v162 + int32(108)
								for {
									v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
									v180 = base.AtomicRmwCmpxchg32(m, v173, int32(0), v176, v176+int32(1))
									if v176 != v180 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v173, int32(2147483647))
								mBase = m.M
							} else {
							}
						}
						v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 28, 4)))
						v192 = v190 + int32(72)
						v193 = F___pthread_mutex_lock(m, v192)
						mBase = m.M
						v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4)))
						if v194 < int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4))) = v194 & int32(2147483647)
							v210 = v190 + int32(24)
							v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
							if v212 == int32(0) {
								v216 = F___private_cond_signal(m, v210, int32(-1))
								mBase = m.M
							} else {
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
								if v217 != 0 {
									v219 = v190 + int32(32)
									for {
										v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
										v226 = base.AtomicRmwCmpxchg32(m, v219, int32(0), v222, v222+int32(1))
										if v222 != v226 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v219, int32(2147483647))
									mBase = m.M
								} else {
								}
							}
						} else {
							v203 = (v194 - int32(1)) & int32(65535)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 96, 4))) = v203 | v194&int32(2147418112)
							if v203 != 0 {
							} else {
								v210 = v190 + int32(24)
								v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
								if v212 == int32(0) {
									v216 = F___private_cond_signal(m, v210, int32(-1))
									mBase = m.M
								} else {
									v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
									if v217 != 0 {
										v219 = v190 + int32(32)
										for {
											v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
											v226 = base.AtomicRmwCmpxchg32(m, v219, int32(0), v222, v222+int32(1))
											if v222 != v226 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v219, int32(2147483647))
										mBase = m.M
									} else {
									}
								}
							}
						}
						v237 = F___pthread_mutex_unlock(m, v192)
						mBase = m.M
						v243 = int32(0)
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(16)
	return v243
}
func F_deadlock_search(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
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
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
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
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v255 int32
	_ = v255
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v287 int32
	_ = v287
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	v4 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v4
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v12) < base.Ui32(l2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-2)
L2:
	;
	goto L3
L3:
	;
	goto L4
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v26, int32(0), 4))), uint32(v27))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v30 != v27 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 32, 4)))
	v160 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v159, int32(0), 4))), uint32(v160))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 156, 4)))
	if v163 != 0 {
		goto L45
	} else {
		goto L46
	}
L6:
	;
	v36 = int32(200)
	goto L9
L7:
	;
	v56 = v27
	goto L8
L8:
	;
	if v56 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v43 = v36 - int32(1)
	if v43 != 0 {
		v36 = v43
		goto L9
	} else {
		goto L11
	}
L10:
	;
	v56 = v46
	goto L8
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v45, int32(0), 4))), uint32(v46))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v46 != v50 {
		v36 = int32(200)
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	goto L15
L15:
	;
	v66 = v56 + int32(72)
	v67 = F___pthread_mutex_lock(m, v66)
	mBase = m.M
	v69 = v56 + int32(24)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 96, 4)))
	if v70 < int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	goto L19
L17:
	;
	v92 = v70
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 96, 4))) = (v92+int32(1))&int32(65535) | v92&int32(2147418112)
	v104 = F___pthread_mutex_unlock(m, v66)
	mBase = m.M
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4)))
	if v105 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L19:
	;
	v83 = F___pthread_cond_timedwait(m, v69, v66, int32(0))
	mBase = m.M
	goto L21
L20:
	;
	v92 = v84
	goto L18
L21:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 96, 4)))
	if v84 < int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	goto L5
L24:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v108 == v56 {
		goto L23
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v110 = F___pthread_mutex_lock(m, v66)
	mBase = m.M
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 96, 4)))
	if v111 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L26
L28:
	;
	v152 = F___pthread_mutex_unlock(m, v66)
	mBase = m.M
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 32, 4)))
	v155 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v154, int32(0), 4))), uint32(v155))
	goto L4
L29:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v127 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 96, 4))) = v111 & int32(2147483647)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v120 = (v111 - int32(1)) & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 96, 4))) = v120 | v111&int32(2147418112)
	if v120 != 0 {
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L29
L34:
	;
	goto L28
L35:
	;
	v131 = F___private_cond_signal(m, v69, int32(-1))
	mBase = m.M
	goto L34
L36:
	;
	goto L37
L37:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
	if v132 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v134 = v56 + int32(32)
	goto L41
L39:
	;
	goto L40
L40:
	;
	goto L34
L41:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v141 = base.AtomicRmwCmpxchg32(m, v134, int32(0), v137, v137+int32(1))
	if v137 != v141 {
		goto L41
	} else {
		goto L43
	}
L42:
	;
	F___wasilibc_futex_wake_wasix(m, v134, int32(2147483647))
	mBase = m.M
	goto L40
L43:
	;
	goto L42
L44:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 48, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
	v346 = int32(32)
	if base.Ui32(v346) <= base.Ui32(l2) {
		goto L99
	} else {
		goto L100
	}
L45:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 152, 4)))
	v167 = v163
	v169 = v165
	goto L48
L46:
	;
	v336 = v4
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v56
	return v336
L48:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	if v175 == v164 {
		goto L44
	} else {
		goto L50
	}
L49:
	;
	v187 = int32(0)
	v191 = v4
	goto L52
L50:
	;
	v180 = v167 - int32(1)
	if v180 != 0 {
		v167 = v180
		v169 = v169 + int32(4)
		goto L48
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 152, 4)))
	v194 = int32(2)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193+v187<<(uint(v194)%32))), 0, 4)))
	v198 = F_deadlock_search(m, l0, v197, l2+int32(1))
	mBase = m.M
	switch v198 + v194 {
	case 0:
		goto L56
	case 1:
		goto L55
	default:
		v270 = v187
		v273 = v191
		goto L54
	}
L53:
	;
	v336 = v273
	goto L47
L54:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v274 != 0 {
		goto L79
	} else {
		goto L80
	}
L55:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 52, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 52, 4)))
	if base.Ui32(v202) < base.Ui32(v204) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v270 = v187
	v273 = int32(-2)
	goto L54
L57:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v206 != v203 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L59
L59:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 156, 4)))
	v270 = v267
	v273 = int32(-1)
	goto L54
L60:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 28, 4)))
	v210 = v208 + int32(72)
	v211 = F___pthread_mutex_lock(m, v210)
	mBase = m.M
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 96, 4)))
	if v212 < int32(0) {
		goto L65
	} else {
		goto L66
	}
L61:
	;
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v197
	goto L59
L63:
	;
	v255 = F___pthread_mutex_unlock(m, v210)
	mBase = m.M
	goto L62
L64:
	;
	v228 = v208 + int32(24)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	if v230 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 96, 4))) = v212 & int32(2147483647)
	goto L64
L66:
	;
	goto L67
L67:
	;
	v221 = (v212 - int32(1)) & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 96, 4))) = v221 | v212&int32(2147418112)
	if v221 != 0 {
		goto L63
	} else {
		goto L68
	}
L68:
	;
	goto L64
L69:
	;
	goto L63
L70:
	;
	v234 = F___private_cond_signal(m, v228, int32(-1))
	mBase = m.M
	goto L69
L71:
	;
	goto L72
L72:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 12, 4)))
	if v235 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v237 = v208 + int32(32)
	goto L76
L74:
	;
	goto L75
L75:
	;
	goto L69
L76:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	v244 = base.AtomicRmwCmpxchg32(m, v237, int32(0), v240, v240+int32(1))
	if v240 != v244 {
		goto L76
	} else {
		goto L78
	}
L77:
	;
	F___wasilibc_futex_wake_wasix(m, v237, int32(2147483647))
	mBase = m.M
	goto L75
L78:
	;
	goto L77
L79:
	;
	v276 = v274 + int32(72)
	v277 = F___pthread_mutex_lock(m, v276)
	mBase = m.M
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 96, 4)))
	if v278 < int32(0) {
		goto L84
	} else {
		goto L85
	}
L80:
	;
	goto L81
L81:
	;
	v326 = v270 + int32(1)
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 156, 4)))
	if base.Ui32(v326) < base.Ui32(v327) {
		v187 = v326
		v191 = v273
		goto L52
	} else {
		goto L98
	}
L82:
	;
	v321 = F___pthread_mutex_unlock(m, v276)
	mBase = m.M
	goto L81
L83:
	;
	v294 = v274 + int32(24)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	if v296 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 96, 4))) = v278 & int32(2147483647)
	goto L83
L85:
	;
	goto L86
L86:
	;
	v287 = (v278 - int32(1)) & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 96, 4))) = v287 | v278&int32(2147418112)
	if v287 != 0 {
		goto L82
	} else {
		goto L87
	}
L87:
	;
	goto L83
L88:
	;
	goto L82
L89:
	;
	v300 = F___private_cond_signal(m, v294, int32(-1))
	mBase = m.M
	goto L88
L90:
	;
	goto L91
L91:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 12, 4)))
	if v301 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v303 = v274 + int32(32)
	goto L95
L93:
	;
	goto L94
L94:
	;
	goto L88
L95:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	v310 = base.AtomicRmwCmpxchg32(m, v303, int32(0), v306, v306+int32(1))
	if v306 != v310 {
		goto L95
	} else {
		goto L97
	}
L96:
	;
	F___wasilibc_futex_wake_wasix(m, v303, int32(2147483647))
	mBase = m.M
	goto L94
L97:
	;
	goto L96
L98:
	;
	goto L53
L99:
	;
	v349 = v346
	goto L101
L100:
	;
	v349 = l2
	goto L101
L101:
	;
	v352 = base.B2i32(v340 == v342)*int32(132) + v349<<(uint(int32(2))%32)
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 19000128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 19000128, 4))) = v353 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v56
	return int32(-1)
}
func F_decimal2double(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v355 int32
	_ = v355
	var v365 int32
	_ = v365
	var v374 int32
	_ = v374
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v536 float64
	_ = v536
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	v3 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(368)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(350)
	v10 = int32(16)
	v11 = v6 + v10
	v13 = v6 + int32(8)
	v25 = m.G0
	v27 = v25 - v10
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v33 = base.I32_rem_s(v29-int32(1), int32(9))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v10)), 0, 4)))
	if v29 == v3 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	v527 = v6 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v525 + v527
	v536 = F_my_strtod(m, v527, v6+int32(12), v6+int32(4))
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L122
	} else {
		goto L123
	}
L2:
	;
	v159 = v148 & int32(65535)
	if int32(0)-v159 == v28 {
		goto L27
	} else {
		goto L28
	}
L3:
	;
	v148 = int32(0)
	v153 = v36
	goto L2
L4:
	;
	goto L5
L5:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v40 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v99 = base.I32_rem_u_s((v86-int32(1))&int32(65535), int32(9))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99<<(uint(int32(2))%32))), 16037152, 4)))
	if v90 < v102 {
		goto L21
	} else {
		goto L22
	}
L7:
	;
	v86 = v29
	v88 = v36
	v90 = v40
	goto L6
L8:
	;
	goto L9
L9:
	;
	v42 = v36 + int32(4)
	v45 = v29 + (v33 ^ int32(-1))
	v47 = v45 & int32(65535)
	if v47 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v148 = int32(0)
	v153 = v42
	goto L2
L11:
	;
	goto L12
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v51 != 0 {
		v86 = v45
		v88 = v42
		v90 = v51
		goto L6
	} else {
		goto L13
	}
L13:
	;
	v61 = v47
	v65 = v36 + int32(8)
	goto L15
L14:
	;
	v86 = v69
	v88 = v74 - int32(4)
	v90 = v72
	goto L6
L15:
	;
	v69 = v61 - int32(9)
	v71 = v69 & int32(65535)
	if v71 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v148 = int32(0)
	v153 = v65
	goto L2
L17:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v74 = v65 + int32(4)
	if v72 == int32(0) {
		v61 = v71
		v65 = v74
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	goto L16
L20:
	;
	goto L14
L21:
	;
	v110 = v86
	v111 = v99
	goto L24
L22:
	;
	v134 = v86
	goto L23
L23:
	;
	v148 = v134
	v153 = v88
	goto L2
L24:
	;
	v118 = int32(1)
	v119 = v110 - v118
	v121 = v111 - v118
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	if v90 < v126 {
		v110 = v119
		v111 = v121
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v134 = v119
	goto L23
L26:
	;
	goto L25
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = int32(0)
	v167 = int32(1)
	v168 = v27 + int32(12)
	goto L29
L28:
	;
	v167 = v159
	v168 = v153
	goto L29
L29:
	;
	v170 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	goto L31
L31:
	;
	goto L32
L32:
	;
	if base.Ui32(v167) <= base.Ui32(int32(1)) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v175 = int32(1)
	goto L35
L34:
	;
	v175 = v167
	goto L35
L35:
	;
	goto L37
L37:
	;
	goto L38
L38:
	;
	v181 = v170 + (v175 + (base.B2i32(v28 != int32(0)) + v28))
	goto L41
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v224
	v232 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v224)), 0, 1))) = uint8(v232)
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v234 != 0 {
		goto L67
	} else {
		goto L68
	}
L41:
	;
	goto L42
L42:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v192 = v190 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v192
	if v181 < v190 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v223 = v28
	v224 = v181
	v226 = v167
	v227 = v28
	v229 = int32(0)
	goto L39
L53:
	;
	goto L54
L54:
	;
	v195 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v196 = int32(0)
	v197 = v181 - v192
	v202 = v197 - base.B2i32(v28 != v196)&base.B2i32(v28 < v197)
	v203 = v28 - v202
	v204 = base.B2i32(v28 < v202)
	if v28 < v202 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v205 = v196
	goto L57
L56:
	;
	v205 = v203
	goto L57
L57:
	;
	v207 = int32(0)
	if v28 < v202 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v212 = v203
	goto L60
L59:
	;
	v212 = v207
	goto L60
L60:
	;
	v214 = int32(1)
	if v197 <= v28+v214 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v219 = v214
	goto L63
L62:
	;
	v219 = int32(2)
	goto L63
L63:
	;
	if v28 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v221 = v219
	goto L66
L65:
	;
	v221 = int32(2)
	goto L66
L66:
	;
	v223 = v205
	v224 = v195 + (v205 + v175 + base.B2i32(v205 != v207))
	v226 = v212 + v167
	v227 = v205
	v229 = v221
	goto L39
L67:
	;
	v235 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v235)
	v239 = v6 + int32(17)
	goto L69
L68:
	;
	v239 = v11
	goto L69
L69:
	;
	if v227 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v395 = v175 - v226 - base.B2i32(v226 == int32(0))
	if v395 != 0 {
		goto L95
	} else {
		goto L96
	}
L71:
	;
	v242 = v239 + v175
	v243 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v243)
	v246 = v242 + int32(1)
	if int32(0) < v227 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v250 = int32(0)
	if v250 < v226 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v365 = v246
	goto L74
L74:
	;
	if v223 == v227 {
		goto L70
	} else {
		goto L93
	}
L75:
	;
	v253 = int32(8)
	goto L77
L76:
	;
	v253 = v250
	goto L77
L77:
	;
	v256 = base.I32_div_s(v253+v226, int32(9))
	v262 = v168 + v256<<(uint(int32(2))%32)
	v263 = v227
	v266 = v246
	goto L78
L78:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	v275 = int32(9)
	if base.Ui32(v275) <= base.Ui32(v263) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v365 = v345
	goto L74
L80:
	;
	v278 = v275
	goto L82
L81:
	;
	v278 = v263
	goto L82
L82:
	;
	if v278&int32(1) != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v282 = base.I32_div_s(v274, int32(100000000))
	v284 = v282 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v284)
	v286 = int32(1)
	v296 = v266 + v286
	v297 = (v282*int32(-100000000) + v274) * int32(10)
	v298 = v278 - v286
	goto L85
L84:
	;
	v296 = v266
	v297 = v274
	v298 = v278
	goto L85
L85:
	;
	if v263 != int32(1) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v307 = v296
	v308 = v297
	v311 = v298
	goto L89
L87:
	;
	v345 = v296
	goto L88
L88:
	;
	v355 = int32(9)
	if v355 < v263 {
		v262 = v262 + int32(4)
		v263 = v263 - v355
		v266 = v345
		goto L78
	} else {
		goto L92
	}
L89:
	;
	v316 = base.I32_div_s(v308, int32(100000000))
	v317 = int32(48)
	v318 = v316 + v317
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))) = uint8(v318)
	v324 = v316*int32(-100000000) + v308
	v326 = base.I32_div_s(v324, int32(10000000))
	v328 = v326 + v317
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307+int32(1))), 0, 1))) = uint8(v328)
	v335 = int32(2)
	v336 = v307 + v335
	v338 = v311 - v335
	if v338 != 0 {
		v307 = v336
		v308 = v326*int32(-1000000000) + v324*int32(100)
		v311 = v338
		goto L89
	} else {
		goto L91
	}
L90:
	;
	v345 = v336
	goto L88
L91:
	;
	goto L90
L92:
	;
	goto L79
L93:
	;
	v374 = v223 - v227
	if v374 == int32(0) {
		goto L70
	} else {
		goto L94
	}
L94:
	;
	base.MemoryFill(m, v365, v3, v374)
	goto L70
L95:
	;
	if v395 != 0 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	v398 = v239
	goto L97
L97:
	;
	if v226 != 0 {
		goto L102
	} else {
		goto L103
	}
L98:
	;
	base.MemoryFill(m, v239, v3, v395)
	goto L100
L99:
	;
	goto L100
L100:
	;
	v398 = v239 + v395
	goto L97
L101:
	;
	goto L1
L102:
	;
	if v226 <= int32(0) {
		goto L101
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v509 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))) = uint8(v509)
	goto L101
L105:
	;
	v405 = base.I32_div_u_s(v226+int32(8), int32(9))
	v409 = v398 + v226
	v411 = v168 + v405<<(uint(int32(2))%32)
	v417 = v226
	goto L106
L106:
	;
	v424 = v411 - int32(4)
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 4)))
	v426 = int32(9)
	if base.Ui32(v426) <= base.Ui32(v417) {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	goto L101
L108:
	;
	if v417 != int32(1) {
		goto L115
	} else {
		goto L116
	}
L109:
	;
	v429 = v426
	goto L111
L110:
	;
	v429 = v417
	goto L111
L111:
	;
	if v429&int32(1) == int32(0) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v446 = v409
	v447 = v425
	v448 = v429
	goto L108
L113:
	;
	goto L114
L114:
	;
	v434 = int32(1)
	v435 = v409 - v434
	v437 = base.I32_div_s(v425, int32(10))
	v442 = v437*int32(246) + v425 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 1))) = uint8(v442)
	v446 = v435
	v447 = v437
	v448 = v429 - v434
	goto L108
L115:
	;
	v459 = v447
	v460 = v446 - int32(2)
	v463 = v448
	goto L118
L116:
	;
	v491 = v446
	goto L117
L117:
	;
	v505 = int32(9)
	if v505 < v417 {
		v409 = v491
		v411 = v424
		v417 = v417 - v505
		goto L106
	} else {
		goto L121
	}
L118:
	;
	v468 = base.I32_div_s(v459, int32(10))
	v470 = base.I32_div_s(v459, int32(100))
	v471 = int32(246)
	v474 = int32(48)
	v475 = v468 + v470*v471 + v474
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 1))) = uint8(v475)
	v483 = v468*v471 + v459 + v474
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460+int32(1))), 0, 1))) = uint8(v483)
	v485 = int32(2)
	v486 = v460 - v485
	v488 = v463 - v485
	if v488 != 0 {
		v459 = v470
		v460 = v486
		v463 = v488
		goto L118
	} else {
		goto L120
	}
L119:
	;
	v491 = v486 + int32(2)
	goto L117
L120:
	;
	goto L119
L121:
	;
	goto L107
L122:
	;
	return int32(0)
L123:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v536
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	m.G0 = v6 + int32(368)
	if v541 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v547 = int32(2)
	goto L126
L125:
	;
	v547 = int32(0)
	goto L126
L126:
	;
	if v229 != 0 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v548 = v229
	goto L129
L128:
	;
	v548 = v547
	goto L129
L129:
	;
	return v548
}
func F_decode_bytes_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v249 int32
	_ = v249
	v14 = int32(-1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v23 = l2
	v25 = v20
	goto L1
L1:
	;
	if base.Ui32(v16) <= base.Ui32(v25) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v239
	return
L3:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v68 = v63 - v16
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(base.Ui32(v65)>>(uint(v68)%32))&(v14<<(uint(v16)%32)^v14)<<(uint(int32(1))%32))), 0, 2))))
	v75 = base.I32_extend16_s(v74)
	if v75 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v63 = v25
	v65 = v35
	goto L3
L5:
	;
	goto L6
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v37+int32(1)) < base.Ui32(v36) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	return
L8:
	;
	goto L9
L9:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v36 + int32(3)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v50 = int32(24)
	v58 = v44 | v49<<(uint(v50)%32) | v45<<(uint(int32(8))%32) | v43<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v58
	v63 = v25 + v50
	v65 = v58
	goto L3
L10:
	;
	v249 = v23 + int32(1)
	if v249 != l3 {
		v23 = v249
		v25 = v239
		goto L1
	} else {
		goto L30
	}
L11:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v75)
	v239 = v63 - int32(base.Ui32(v74)>>(uint(int32(8))%32))&int32(31)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v87 = v67 + v74<<(uint(int32(1))%32)
	v94 = v65
	v95 = v68
	goto L15
L14:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v230)
	v239 = v233
	goto L10
L15:
	;
	if base.Ui32(int32(7)) < base.Ui32(v95) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v230 = v224
	v233 = v130
	goto L14
L17:
	;
	v124 = v94
	v126 = v95
	goto L19
L18:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2, 1))))
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v102 + int32(3)
	v109 = int32(24)
	v117 = v104 | v94<<(uint(v109)%32) | v105<<(uint(int32(8))%32) | v103<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v117
	v124 = v117
	v126 = v95 | v109
	goto L19
L19:
	;
	v130 = v126 - int32(8)
	v131 = int32(base.Ui32(v124) >> (uint(v130) % 32))
	v136 = v87 + int32(base.Ui32(v131)>>(uint(int32(6))%32))&int32(2)
	v137 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))))
	if v137 < int32(0) {
		v230 = v137
		v233 = v126 - int32(1)
		goto L14
	} else {
		goto L20
	}
L20:
	;
	v140 = int32(2)
	v149 = v136 + v137<<(uint(int32(1))%32) + int32(base.Ui32(v131)>>(uint(int32(5))%32))&v140
	v150 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 2))))
	if v150 < int32(0) {
		v230 = v150
		v233 = v126 - v140
		goto L14
	} else {
		goto L21
	}
L21:
	;
	v162 = v149 + v150<<(uint(int32(1))%32) + int32(base.Ui32(v131)>>(uint(int32(4))%32))&int32(2)
	v163 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 2))))
	if v163 < int32(0) {
		v230 = v163
		v233 = v126 - int32(3)
		goto L14
	} else {
		goto L22
	}
L22:
	;
	v175 = v162 + v163<<(uint(int32(1))%32) + int32(base.Ui32(v131)>>(uint(int32(3))%32))&int32(2)
	v176 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 2))))
	if v176 < int32(0) {
		v230 = v176
		v233 = v126 - int32(4)
		goto L14
	} else {
		goto L23
	}
L23:
	;
	v184 = int32(2)
	v188 = v175 + v176<<(uint(int32(1))%32) + int32(base.Ui32(v131)>>(uint(v184)%32))&v184
	v189 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 2))))
	if v189 < int32(0) {
		v230 = v189
		v233 = v126 - int32(5)
		goto L14
	} else {
		goto L24
	}
L24:
	;
	v194 = int32(1)
	v201 = v188 + v189<<(uint(v194)%32) + int32(base.Ui32(v131)>>(uint(v194)%32))&int32(2)
	v202 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 2))))
	if v202 < int32(0) {
		v230 = v202
		v233 = v126 - int32(6)
		goto L14
	} else {
		goto L25
	}
L25:
	;
	v212 = v201 + v202<<(uint(int32(1))%32) + v131&int32(2)
	v213 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 2))))
	if v213 < int32(0) {
		v230 = v213
		v233 = v126 - int32(7)
		goto L14
	} else {
		goto L26
	}
L26:
	;
	v216 = int32(1)
	v223 = v212 + v213<<(uint(v216)%32) + v131<<(uint(v216)%32)&int32(2)
	v224 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 2))))
	if int32(0) <= v224 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v87 = v223 + v224<<(uint(int32(1))%32)
	v94 = v124
	v95 = v130
	goto L15
L28:
	;
	goto L29
L29:
	;
	goto L16
L30:
	;
	goto L2
}
func F_der_write_to_file_as_pem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	v5 = int32(0)
	v11 = F_wc_DerToPemEx(m, l0, l1, v5, v5, v5, l3)
	if v11 < int32(0) {
		v34 = v5
		return v34
	} else {
		v14 = F_wolfSSL_Malloc(m, v11)
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v14 == int32(0) {
				v34 = v5
				return v34
			} else {
				v21 = F_wc_DerToPemEx(m, l0, l1, v14, v11, int32(0), l3)
				if v21 < int32(0) {
					v30 = v5
					F_wolfSSL_Free(m, v14)
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						v34 = v30
						return v34
					}
				} else {
					v24 = int32(1)
					v26 = F_fwrite(m, v14, v24, v11, l2)
					v27 = m.ExcPending
					if v27 != 0 {
						return int32(0)
					} else {
						if v26 == v11 {
							v30 = v24
						} else {
							v30 = int32(0)
						}
						F_wolfSSL_Free(m, v14)
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							v34 = v30
							return v34
						}
					}
				}
			}
		}
	}
}
func F_dispose_chunk(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var __phi56 int32
	_ = __phi56
	var v57 int32
	_ = v57
	var __phi57 int32
	_ = __phi57
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var __phi216 int32
	_ = __phi216
	var v217 int32
	_ = v217
	var __phi217 int32
	_ = __phi217
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v298 int32
	_ = v298
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v371 int32
	_ = v371
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v432 int32
	_ = v432
	v10 = l0 + l1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v11&int32(1) != 0 {
		v128 = l0
		v129 = l1
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v137&int32(2) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L3:
	;
	if v11&int32(2) == int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = v18 + l1
	v20 = l0 - v18
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4)))
	if v20 != v22 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	if v38 == int32(0) {
		v128 = v20
		v129 = v19
		goto L2
	} else {
		goto L27
	}
L6:
	;
	v89 = int32(0)
	goto L5
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v24
	v128 = v20
	v129 = v19
	goto L2
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if base.Ui32(v18) <= base.Ui32(int32(255)) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v71 = int32(3)
	if v70&v71 != v71 {
		v128 = v20
		v129 = v19
		goto L2
	} else {
		goto L26
	}
L11:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v24 != v27 {
		goto L7
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
	if v20 != v24 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v29 = int32(18773580)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4))) = v31 & base.I32_rotl(int32(-2), int32(base.Ui32(v18)>>(uint(int32(3))%32)))
	v128 = v20
	v129 = v19
	goto L2
L15:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v40
	v89 = v24
	goto L5
L16:
	;
	goto L17
L17:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	if v43 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v51 = v43
	v52 = v20 + int32(20)
	goto L20
L19:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	if v46 == int32(0) {
		goto L6
	} else {
		goto L21
	}
L20:
	;
	__phi56 = v51
	__phi57 = v52
	v56 = __phi56
	v57 = __phi57
	goto L22
L21:
	;
	v51 = v46
	v52 = v20 + int32(16)
	goto L20
L22:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4)))
	if v64 != 0 {
		__phi56 = v64
		__phi57 = v56 + int32(20)
		v56 = __phi56
		v57 = __phi57
		goto L22
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = int32(0)
	v89 = v56
	goto L5
L24:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4)))
	if v67 != 0 {
		__phi56 = v67
		__phi57 = v56 + int32(16)
		v56 = __phi56
		v57 = __phi57
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v70 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v19 | int32(1)
	return
L27:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	v100 = v98 << (uint(int32(2)) % 32)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 18773884, 4)))
	if v101 == v20 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 24, 4))) = v38
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	if v120 != 0 {
		goto L38
	} else {
		goto L39
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(18773884))), 0, 4))) = v89
	if v89 != 0 {
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	if v20 == v113 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v106 = int32(18773584)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4))) = v108 & base.I32_rotl(int32(-2), v98)
	v128 = v20
	v129 = v19
	goto L2
L33:
	;
	if v89 == int32(0) {
		v128 = v20
		v129 = v19
		goto L2
	} else {
		goto L37
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = v89
	goto L33
L35:
	;
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v89
	goto L33
L37:
	;
	goto L28
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 24, 4))) = v89
	goto L40
L39:
	;
	goto L40
L40:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	if v123 == int32(0) {
		v128 = v20
		v129 = v19
		goto L2
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 4))) = v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 24, 4))) = v89
	v128 = v20
	v129 = v19
	goto L2
L42:
	;
	if base.Ui32(v298) <= base.Ui32(int32(255)) {
		goto L89
	} else {
		goto L90
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v181)), 0, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4))) = v181 | int32(1)
	if v128 != v165 {
		v298 = v181
		goto L42
	} else {
		goto L88
	}
L44:
	;
	if v198 == int32(0) {
		goto L43
	} else {
		goto L73
	}
L45:
	;
	v241 = int32(0)
	goto L44
L46:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773604, 0, 4)))
	if v143 == v10 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v137 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v129)), 0, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4))) = v129 | int32(1)
	v298 = v129
	goto L42
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773604, 0, 4))) = v128
	v147 = int32(18773592)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773592, 0, 4)))
	v150 = v149 + v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773592, 0, 4))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4))) = v150 | int32(1)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4)))
	if v128 != v156 {
		goto L1
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4)))
	if v165 == v10 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v159 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4))) = v159
	return
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773600, 0, 4))) = v128
	v169 = int32(18773588)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4)))
	v172 = v171 + v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4))) = v172
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4))) = v172 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v172)), 0, 4))) = v172
	return
L54:
	;
	goto L55
L55:
	;
	v181 = v137&int32(-8) + v129
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if base.Ui32(v137) <= base.Ui32(int32(255)) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	if v185 == v182 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L58
L58:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if v182 != v10 {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	v187 = int32(18773580)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4))) = v189 & base.I32_rotl(int32(-2), int32(base.Ui32(v137)>>(uint(int32(3))%32)))
	goto L43
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 8, 4))) = v185
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 12, 4))) = v182
	goto L43
L62:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 12, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 8, 4))) = v200
	v241 = v182
	goto L44
L63:
	;
	goto L64
L64:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	if v203 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v211 = v203
	v212 = v10 + int32(20)
	goto L67
L66:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	if v206 == int32(0) {
		goto L45
	} else {
		goto L68
	}
L67:
	;
	__phi216 = v211
	__phi217 = v212
	v216 = __phi216
	v217 = __phi217
	goto L69
L68:
	;
	v211 = v206
	v212 = v10 + int32(16)
	goto L67
L69:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 20, 4)))
	if v224 != 0 {
		__phi216 = v224
		__phi217 = v216 + int32(20)
		v216 = __phi216
		v217 = __phi217
		goto L69
	} else {
		goto L71
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4))) = int32(0)
	v241 = v216
	goto L44
L71:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 16, 4)))
	if v227 != 0 {
		__phi216 = v227
		__phi217 = v216 + int32(16)
		v216 = __phi216
		v217 = __phi217
		goto L69
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
	v252 = v250 << (uint(int32(2)) % 32)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 18773884, 4)))
	if v253 == v10 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 24, 4))) = v198
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	if v272 != 0 {
		goto L84
	} else {
		goto L85
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252+int32(18773884))), 0, 4))) = v241
	if v241 != 0 {
		goto L74
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 16, 4)))
	if v10 == v265 {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	v258 = int32(18773584)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4))) = v260 & base.I32_rotl(int32(-2), v250)
	goto L43
L79:
	;
	if v241 == int32(0) {
		goto L43
	} else {
		goto L83
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 16, 4))) = v241
	goto L79
L81:
	;
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 20, 4))) = v241
	goto L79
L83:
	;
	goto L74
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 16, 4))) = v272
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 24, 4))) = v241
	goto L86
L85:
	;
	goto L86
L86:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	if v275 == int32(0) {
		goto L43
	} else {
		goto L87
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 20, 4))) = v275
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 24, 4))) = v241
	goto L43
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773588, 0, 4))) = v181
	return
L89:
	;
	v311 = v298&int32(-8) + int32(18773620)
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4)))
	v317 = int32(1) << (uint(int32(base.Ui32(v298)>>(uint(int32(3))%32))) % 32)
	if v313&v317 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L90:
	;
	goto L91
L91:
	;
	if base.Ui32(v298) <= base.Ui32(int32(16777215)) {
		goto L96
	} else {
		goto L97
	}
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 12, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 8, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4))) = v311
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4))) = v325
	return
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773580, 0, 4))) = v317 | v313
	v325 = v311
	goto L92
L94:
	;
	goto L95
L95:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 8, 4)))
	v325 = v324
	goto L92
L96:
	;
	v333 = int32(8)
	v334 = int32(base.Ui32(v298) >> (uint(v333) % 32))
	v337 = int32(16)
	v340 = int32(base.Ui32(v334+int32(1048320))>>(uint(v337)%32)) & v333
	v341 = v334 << (uint(v340) % 32)
	v347 = int32(base.Ui32(v341+int32(520192))>>(uint(v337)%32)) & int32(4)
	v348 = v341 << (uint(v347) % 32)
	v354 = int32(base.Ui32(v348+int32(245760))>>(uint(v337)%32)) & int32(2)
	v360 = int32(base.Ui32(v348<<(uint(v354)%32))>>(uint(int32(15))%32)) - (v340 | v347 | v354)
	v361 = int32(1)
	v371 = v360<<(uint(v361)%32) | int32(base.Ui32(v298)>>(uint(v360+int32(21))%32))&v361 + int32(28)
	goto L98
L97:
	;
	v371 = int32(31)
	goto L98
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 28, 4))) = v371
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 8))) = int64(0)
	v380 = v371<<(uint(int32(2))%32) + int32(18773884)
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4)))
	v384 = int32(1) << (uint(v371) % 32)
	if v382&v384 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18773584, 0, 4))) = v382 | v384
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 24, 4))) = v380
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4))) = v128
	return
L100:
	;
	goto L101
L101:
	;
	if v371 != int32(31) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v402 = int32(25) - int32(base.Ui32(v371)>>(uint(int32(1))%32))
	goto L104
L103:
	;
	v402 = int32(0)
	goto L104
L104:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4)))
	v407 = v298 << (uint(v402) % 32)
	v409 = v404
	goto L106
L105:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 12, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 8, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4))) = v409
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4))) = v432
	goto L1
L106:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 4, 4)))
	if v414&int32(-8) == v298 {
		goto L105
	} else {
		goto L108
	}
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+int32(16))), 0, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 24, 4))) = v409
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4))) = v128
	return
L108:
	;
	v424 = v409 + int32(base.Ui32(v407)>>(uint(int32(29))%32))&int32(4)
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 16, 4)))
	if v425 != 0 {
		v407 = v407 << (uint(int32(1)) % 32)
		v409 = v425
		goto L106
	} else {
		goto L109
	}
L109:
	;
	goto L107
}
func F_dummy_1(m *base.Module, l0 int32) int32 {
	return l0
}

package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ASN1_BIT_STRING_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v3 != 0 {
			F_wolfSSL_Free(m, v3)
			mBase = m.M
			v5 = m.ExcPending
			if v5 != 0 {
				return
			} else {
				F_wolfSSL_Free(m, l0)
				mBase = m.M
				v7 = m.ExcPending
				if v7 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			F_wolfSSL_Free(m, l0)
			mBase = m.M
			v7 = m.ExcPending
			if v7 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
func F_wolfSSL_ASN1_INTEGER_dup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	v2 = int32(0)
	v4, v4__h = 0x0, 0x0
	if l0 == v2 {
		v84 = v2
		return v84
	} else {
		v9 = F_wolfSSL_Malloc(m, int32(44))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				v84 = v2
				return v84
			} else {
				v15, v15__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v9, int32(16), v15, v15__h)
				v18 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v18
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8))) = int64(0)
				base.Simd_p_v128_store(m, v9, v18, v4, v4__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = int32(20)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v9
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v27
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v29)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v31
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
				if v33&int32(1) == v18 {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v38
					v40 = int32(0)
					base.Simd_p_fx0(m, l0, v9)
					return v9
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					if int32(21) <= v45 {
						v48 = F_wolfSSL_Malloc(m, v45)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return int32(0)
						} else {
							if v48 == int32(0) {
								v66 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v66
								v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
								if v69&int32(1) == v66 {
									F_wolfSSL_Free(m, v9)
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										return int32(0)
									} else {
										v84 = v66
										return v84
									}
								} else {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
									if v74 == int32(0) {
										F_wolfSSL_Free(m, v9)
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											return int32(0)
										} else {
											v84 = v66
											return v84
										}
									} else {
										F_wolfSSL_Free(m, v74)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v9)
											mBase = m.M
											v81 = m.ExcPending
											if v81 != 0 {
												return int32(0)
											} else {
												v84 = v66
												return v84
											}
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v45
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v48
								v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
								v56 = v54 | int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))) = uint8(v56)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = int32(0)
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
								if v61 != 0 {
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									base.MemoryCopy(m, v62, v63, v61)
								} else {
								}
								return v9
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = int32(0)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
						if v61 != 0 {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							base.MemoryCopy(m, v62, v63, v61)
						} else {
						}
						return v9
					}
				}
			}
		}
	}
}
func F_wolfSSL_ASN1_STRING_cmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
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
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	v5 = int32(-1)
	if l0 == int32(0) {
		v47 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v47
L2:
	;
	if l1 == int32(0) {
		v47 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	if v10 != v11 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return v10 - v11
L5:
	;
	goto L6
L6:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	v17 = int32(0)
	if v10 == v17 {
		v41 = v17
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v41 != 0 {
		v47 = v41
		goto L1
	} else {
		goto L16
	}
L8:
	;
	goto L7
L9:
	;
	v22 = v15
	v23 = v16
	v24 = v10
	goto L10
L10:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v28 == v29 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v41 = v28 - v29
	goto L8
L12:
	;
	v31 = int32(1)
	v36 = v24 - v31
	if v36 != 0 {
		v22 = v22 + v31
		v23 = v23 + v31
		v24 = v36
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	v41 = v17
	goto L8
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v47 = v44 - v45
	goto L1
}
func F_wolfSSL_ASN1_STRING_dup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	v2 = int32(0)
	if l0 == v2 {
		return v2
	} else {
		v7 = F_wolfSSL_Malloc(m, int32(88))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return v2
			} else {
				base.MemoryFill(m, v7, int32(0), int32(88))
				v16 = F_wolfSSL_ASN1_STRING_copy(m, v7, l0)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					if v16 != 0 {
						return v7
					} else {
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 64, 4)))
						if v19 <= int32(0) {
							F_wolfSSL_Free(m, v7)
							mBase = m.M
							v34 = m.ExcPending
							if v34 != 0 {
								return int32(0)
							} else {
								return v2
							}
						} else {
							v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 1))))
							if v22&int32(1) == int32(0) {
								F_wolfSSL_Free(m, v7)
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return int32(0)
								} else {
									return v2
								}
							} else {
								v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
								if v27 == int32(0) {
									F_wolfSSL_Free(m, v7)
									mBase = m.M
									v34 = m.ExcPending
									if v34 != 0 {
										return int32(0)
									} else {
										return v2
									}
								} else {
									F_wolfSSL_Free(m, v27)
									mBase = m.M
									v31 = m.ExcPending
									if v31 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_Free(m, v7)
										mBase = m.M
										v34 = m.ExcPending
										if v34 != 0 {
											return int32(0)
										} else {
											return v2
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
func F_wolfSSL_ASN1_STRING_new(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_Malloc(m, int32(88))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			base.MemoryFill(m, v3, int32(0), int32(88))
		} else {
		}
		return v3
	}
}
func F_wolfSSL_ASN1_TIME_to_tm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v54 int32
	_ = v54
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v185, v185__h uint64
	_, _ = v185, v185__h
	var v186 int32
	_ = v186
	var v189, v189__h uint64
	_, _ = v189, v189__h
	var v192 int32
	_ = v192
	var v193, v193__h uint64
	_, _ = v193, v193__h
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int64
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v242 int64
	_ = v242
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v279 int64
	_ = v279
	var v280 int64
	_ = v280
	var v281 int64
	_ = v281
	var v284 int64
	_ = v284
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v356 int64
	_ = v356
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int64
	_ = v370
	var v371 int64
	_ = v371
	var v372 int64
	_ = v372
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int64
	_ = v415
	var v419 int64
	_ = v419
	var v425 int32
	_ = v425
	var v433 int64
	_ = v433
	var v434 int64
	_ = v434
	var v436 int32
	_ = v436
	var v449 int32
	_ = v449
	var v455 int64
	_ = v455
	var v456 int64
	_ = v456
	var v457 int64
	_ = v457
	var v460 int64
	_ = v460
	var v461 int64
	_ = v461
	var v463 int64
	_ = v463
	var v464 int64
	_ = v464
	var v465 int64
	_ = v465
	var v468 int64
	_ = v468
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v522 int64
	_ = v522
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v565 int32
	_ = v565
	var v567 int64
	_ = v567
	var v572 int32
	_ = v572
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v594 int32
	_ = v594
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v619 int32
	_ = v619
	var v636 int32
	_ = v636
	var v644 int64
	_ = v644
	var v648 int64
	_ = v648
	var v652 int64
	_ = v652
	var v658 int64
	_ = v658
	var v664 int64
	_ = v664
	var v670 int64
	_ = v670
	var v672 int32
	_ = v672
	var v678 int64
	_ = v678
	var v691 int32
	_ = v691
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 + int32(-64)
	m.G0 = v13
	if l0 == v3 {
		if l1 == int32(0) {
			v691 = v3
			m.G0 = v13 - int32(-64)
			return v691
		} else {
			v20 = F_wc_Time(m, int32(0))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v20
				if v20 <= int64(0) {
					v691 = v3
				} else {
					v30 = v11 + int32(-48)
					v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(-56))), 0, 8)))
					v32 = F___secs_to_tm(m, v31, v30)
					mBase = m.M
					if v32 < int32(0) {
						v35 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(61)
						v43 = int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4))) = int32(15919683)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 8))) = int64(0)
						v43 = v30
					}
					if v43 == int32(0) {
						v691 = v3
					} else {
						v46 = int32(32)
						v50 = int32(16)
						v54 = int32(0)
						base.Simd_p_fx38(m, v43, l1)
						v691 = int32(1)
					}
				}
				m.G0 = v13 - int32(-64)
				return v691
			}
		}
	} else {
		if l1 == int32(0) {
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if int32(25) < v60 {
				v691 = v3
				m.G0 = v13 - int32(-64)
				return v691
			} else {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				v67 = F_GetTimeString(m, l0, v63, v11+int32(-48), int32(25), v60)
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					return int32(0)
				} else {
					v691 = base.B2i32(v67 != int32(0))
					m.G0 = v13 - int32(-64)
					return v691
				}
			}
		} else {
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if v71 <= int32(0) {
				v691 = v3
			} else {
				v74, v74__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l1, int32(32), v74, v74__h)
				base.Simd_p_v128_store(m, l1, int32(16), v74, v74__h)
				base.Simd_p_v128_store(m, l1, int32(0), v74, v74__h)
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				switch v83 - int32(23) {
				case 0:
					if base.Ui32(v71) < base.Ui32(int32(13)) {
						v691 = v3
					} else {
						v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
						if v88 != int32(90) {
							v691 = v3
						} else {
							v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
							v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
							v98 = v94 + v95*int32(10)
							if base.Ui32(v98) < base.Ui32(int32(578)) {
								v101 = int32(-428)
							} else {
								v101 = int32(-528)
							}
							v125 = int32(2)
							v126 = v101 + v98
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v126
							v128 = l0 + v125
							v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))))
							v130 = int32(10)
							v132 = int32(480)
							v133 = v129*v130 - v132
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v133
							v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v135 + v133 - int32(49)
							v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 2, 1))))
							v144 = v140*v130 - v132
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v144
							v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 3, 1))))
							v148 = int32(48)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v146 + v144 - v148
							v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 1))))
							v155 = v151*v130 - v132
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v155
							v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 5, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v157 + v155 - v148
							v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 6, 1))))
							v166 = v162*v130 - v132
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v166
							v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v168 + v166 - v148
							v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 1))))
							v177 = v173*v130 - v132
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v177
							v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 9, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v179 + v177 - v148
							v184 = int32(16)
							v186 = int32(32)
							v192 = int32(0)
							v185, v185__h, v189, v189__h, v193, v193__h = base.Simd_p_fx226(m, l1, v184, v13, v186, v148, v192)
							v196 = m.G0
							v198 = v196 + int32(-64)
							m.G0 = v198
							v201 = v11 + int32(-48)
							v213 = m.G0
							v215 = v213 - v184
							m.G0 = v215
							v217 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 20, 4))))
							v218 = int32(12)
							v219 = v215 + v218
							v220 = m.G0
							v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 16, 4)))
							if base.Ui32(v218) <= base.Ui32(v223) {
								v226 = int32(12)
								v227 = base.I32_div_s(v223, v226)
								v230 = v223 - v227*v226
								if v230 < int32(0) {
									v235 = v230 + v226
								} else {
									v235 = v230
								}
								v242 = base.I64_extend_i32_s(v227+v230>>(uint(int32(31))%32)) + v217
								v243 = v235
							} else {
								v242 = v217
								v243 = v223
							}
							if base.Ui64(v242-int64(2)) <= base.Ui64(int64(136)) {
								v249 = base.I32_wrap_i64(v242)
								v253 = (v249 - int32(68)) >> (uint(int32(2)) % 32)
								if v249&int32(3) == int32(0) {
									v259 = v253 - int32(1)
									if v219 == int32(0) {
										v269 = v259
									} else {
										v266 = v259
										v267 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))) = v267
										v269 = v266
									}
								} else {
									if v219 == int32(0) {
										v269 = v253
									} else {
										v266 = v253
										v267 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))) = v267
										v269 = v266
									}
								}
								v356 = base.I64_extend_i32_s(v249*int32(31536000) + v269*int32(86400) + int32(2087447296))
							} else {
								v279 = v242 - int64(100)
								v280 = int64(400)
								v281 = base.I64_div_s(v279, v280)
								v284 = v279 - v281*v280
								if v219 != 0 {
									v292 = v219
								} else {
									v292 = v220 - v184 + int32(12)
								}
								v293 = base.I32_wrap_i64(v284)
								if v284 < int64(0) {
									v298 = v293 + int32(400)
								} else {
									v298 = v293
								}
								if v298 == int32(0) {
									v330 = int32(0)
									v331 = v192
									v332 = int32(1)
								} else {
									if int32(200) <= v298 {
										if base.Ui32(int32(300)) <= base.Ui32(v298) {
											v319 = int32(3)
											v320 = v298 - int32(300)
										} else {
											v319 = int32(2)
											v320 = v298 - int32(200)
										}
									} else {
										v317 = base.B2i32(int32(99) < v298)
										if int32(99) < v298 {
											v318 = v298 - int32(100)
										} else {
											v318 = v298
										}
										v319 = v317
										v320 = v318
									}
									if v320 == int32(0) {
										v330 = v319
										v331 = v192
										v332 = int32(0)
									} else {
										v330 = v319
										v331 = int32(base.Ui32(v320) >> (uint(int32(2)) % 32))
										v332 = base.B2i32(v320&int32(3) == int32(0))
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4))) = v332
								v356 = v279*int64(31536000) + base.I64_extend_i32_s(v330*int32(24)+(base.I32_wrap_i64(v284>>(uint(int64(63))%64))+base.I32_wrap_i64(v281))*int32(97)+v331-v332)*int64(86400) + int64(946771200)
							}
							v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243<<(uint(int32(2))%32)+int32(15919696))), 0, 4)))
							v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 12, 4)))
							if v364 != 0 {
								v365 = v361 + int32(86400)
							} else {
								v365 = v361
							}
							if int32(1) < v243 {
								v368 = v365
							} else {
								v368 = v361
							}
							v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
							v370 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4))))
							v371 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4))))
							v372 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))))
							m.G0 = v215 + int32(16)
							v392 = v196 + int32(-16)
							v394 = v196 + int32(-12)
							v398 = v196 + int32(-8)
							v399 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4))) = v399
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+int32(-52))), 0, 4))) = v399
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4))) = int32(15919683)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = v399
							v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 12, 4)))
							v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 52, 4)))
							v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 32, 4)))
							v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 48, 4)))
							if v412 != v413 {
								v415 = base.I64_extend_i32_s(v407 - v408)
							} else {
								v415 = int64(0)
							}
							if int32(0) <= v412 {
								v419 = v415
							} else {
								v419 = int64(0)
							}
							v425 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4))) = v425
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+int32(-52))), 0, 4))) = v425
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4))) = int32(15919683)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = v425
							v433 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 52, 4))))
							v434 = v372 + (v356 + base.I64_extend_i32_s(v368) + base.I64_extend_i32_s(v369-int32(1))*int64(86400) + v370*int64(3600) + v371*int64(60)) - (v419 + base.I64_extend_i32_s(v408)) + v433
							v436 = v196 + int32(-48)
							v449 = int32(-1)
							if base.Ui64(v434-int64(67908586878892801)) < base.Ui64(int64(-135817173789408001)) {
								v636 = v449
							} else {
								v455 = v434 - int64(951868800)
								v456 = int64(86400)
								v457 = base.I64_div_s(v455, v456)
								v460 = v455 - v457*v456
								v461 = int64(63)
								v463 = v460>>(uint(v461)%64) + v457
								v464 = int64(146097)
								v465 = base.I64_div_s(v463, v464)
								v468 = v463 - v465*v464
								v476 = base.I32_wrap_i64(v468)
								if v468 < int64(0) {
									v481 = v476 + int32(146097)
								} else {
									v481 = v476
								}
								v482 = int32(36524)
								v483 = base.I32_div_u_s(v481, v482)
								if base.Ui32(v481-int32(146096)) < base.Ui32(v482) {
									v488 = int32(3)
								} else {
									v488 = v483
								}
								v491 = v488*int32(-36524) + v481
								v492 = int32(1461)
								v493 = base.I32_div_s(v491, v492)
								if base.Ui32(v491-int32(36525)) < base.Ui32(v492) {
									v498 = int32(24)
								} else {
									v498 = v493
								}
								v507 = v498*int32(-1461) + v491
								v508 = int32(365)
								v509 = base.I32_div_s(v507, v508)
								if base.Ui32(v507-int32(1460)) < base.Ui32(v508) {
									v514 = int32(3)
								} else {
									v514 = v509
								}
								v518 = int32(31)
								v522 = base.I64_rem_s(v463+int64(3), int64(7))
								v525 = v514*int32(-365) + v507
								v526 = int32(0)
								if v518 <= v525 {
									v531 = v526
									v532 = v525
									v536 = v518
									for {
										v546 = v531 + int32(1)
										v547 = v532 - v536
										v548 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531+int32(15919672))), 0, 1))))
										if v548 <= v547 {
											v531 = v546
											v532 = v547
											v536 = v548
											continue
										} else {
											break
										}
										break
									}
									v552 = v546
									v553 = v547
								} else {
									v552 = v526
									v553 = v525
								}
								v565 = base.B2i32(base.Ui32(int32(9)) < base.Ui32(v552))
								v567 = (v468>>(uint(v461)%64)+v465)*int64(400) + base.I64_extend_i32_s(v498<<(uint(int32(2))%32)+v488*int32(100)+v514) + base.I64_extend_i32_u(v565)
								if base.Ui64(v567-int64(2147483548)) < base.Ui64(int64(-4294967296)) {
									v636 = v449
								} else {
									v572 = int32(0)
									v583 = int32(306)
									if v525 < v583 {
										v587 = v525 + base.B2i32(v514 == v572)&(base.B2i32(v488 == v572)|base.B2i32(v498 != v572)) + int32(59)
									} else {
										v587 = v525 - v583
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 28, 4))) = v587
									v589 = base.I32_wrap_i64(v522)
									if v522 < int64(0) {
										v594 = v589 + int32(7)
									} else {
										v594 = v589
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 24, 4))) = v594
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 4))) = v553 + int32(1)
									v599 = base.I32_wrap_i64(v460)
									if v460 < int64(0) {
										v604 = v599 + int32(86400)
									} else {
										v604 = v599
									}
									v606 = base.I32_div_u_s(v604, int32(3600))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 8, 4))) = v606
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 20, 4))) = base.I32_wrap_i64(v567) + int32(100)
									v612 = int32(60)
									v613 = base.I32_div_u_s(v604, v612)
									v615 = base.I32_rem_u_s(v613, v612)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 4, 4))) = v615
									if base.Ui32(int32(9)) < base.Ui32(v552) {
										v619 = v552 - int32(12)
									} else {
										v619 = v552
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 16, 4))) = v619 + int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4))) = v604 - v613*int32(60)
									v636 = int32(0)
								}
							}
							if int32(0) <= v636 {
								v644 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 16, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 8))) = v644
								v648 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(-8))), 0, 8))) = v648
								v652 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(-16))), 0, 8))) = v652
								v714 = int32(-24)
								v658 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+v714)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v714)), 0, 8))) = v658
								v716 = int32(-32)
								v664 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+v716)), 0, 8)))
								v718 = int32(-40)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v716)), 0, 8))) = v664
								v670 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+v718)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v718)), 0, 8))) = v670
							} else {
								v672 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4))) = int32(61)
							}
							m.G0 = v198 - int32(-64)
							v678 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v678
							v691 = int32(1)
						}
					}
				case 1:
					if base.Ui32(v71) < base.Ui32(int32(15)) {
						v691 = v3
					} else {
						v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
						if v105 != int32(90) {
							v691 = v3
						} else {
							v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
							v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
							v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
							v125 = int32(4)
							v126 = v109 + (v110*int32(1000) + v113*int32(100) + v117*int32(10)) - int32(55228)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v126
							v128 = l0 + v125
							v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))))
							v130 = int32(10)
							v132 = int32(480)
							v133 = v129*v130 - v132
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v133
							v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v135 + v133 - int32(49)
							v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 2, 1))))
							v144 = v140*v130 - v132
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v144
							v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 3, 1))))
							v148 = int32(48)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v146 + v144 - v148
							v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 1))))
							v155 = v151*v130 - v132
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v155
							v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 5, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v157 + v155 - v148
							v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 6, 1))))
							v166 = v162*v130 - v132
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v166
							v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v168 + v166 - v148
							v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 1))))
							v177 = v173*v130 - v132
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v177
							v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 9, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v179 + v177 - v148
							v184 = int32(16)
							v186 = int32(32)
							v192 = int32(0)
							v185, v185__h, v189, v189__h, v193, v193__h = base.Simd_p_fx226(m, l1, v184, v13, v186, v148, v192)
							v196 = m.G0
							v198 = v196 + int32(-64)
							m.G0 = v198
							v201 = v11 + int32(-48)
							v213 = m.G0
							v215 = v213 - v184
							m.G0 = v215
							v217 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 20, 4))))
							v218 = int32(12)
							v219 = v215 + v218
							v220 = m.G0
							v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 16, 4)))
							if base.Ui32(v218) <= base.Ui32(v223) {
								v226 = int32(12)
								v227 = base.I32_div_s(v223, v226)
								v230 = v223 - v227*v226
								if v230 < int32(0) {
									v235 = v230 + v226
								} else {
									v235 = v230
								}
								v242 = base.I64_extend_i32_s(v227+v230>>(uint(int32(31))%32)) + v217
								v243 = v235
							} else {
								v242 = v217
								v243 = v223
							}
							if base.Ui64(v242-int64(2)) <= base.Ui64(int64(136)) {
								v249 = base.I32_wrap_i64(v242)
								v253 = (v249 - int32(68)) >> (uint(int32(2)) % 32)
								if v249&int32(3) == int32(0) {
									v259 = v253 - int32(1)
									if v219 == int32(0) {
										v269 = v259
									} else {
										v266 = v259
										v267 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))) = v267
										v269 = v266
									}
								} else {
									if v219 == int32(0) {
										v269 = v253
									} else {
										v266 = v253
										v267 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))) = v267
										v269 = v266
									}
								}
								v356 = base.I64_extend_i32_s(v249*int32(31536000) + v269*int32(86400) + int32(2087447296))
							} else {
								v279 = v242 - int64(100)
								v280 = int64(400)
								v281 = base.I64_div_s(v279, v280)
								v284 = v279 - v281*v280
								if v219 != 0 {
									v292 = v219
								} else {
									v292 = v220 - v184 + int32(12)
								}
								v293 = base.I32_wrap_i64(v284)
								if v284 < int64(0) {
									v298 = v293 + int32(400)
								} else {
									v298 = v293
								}
								if v298 == int32(0) {
									v330 = int32(0)
									v331 = v192
									v332 = int32(1)
								} else {
									if int32(200) <= v298 {
										if base.Ui32(int32(300)) <= base.Ui32(v298) {
											v319 = int32(3)
											v320 = v298 - int32(300)
										} else {
											v319 = int32(2)
											v320 = v298 - int32(200)
										}
									} else {
										v317 = base.B2i32(int32(99) < v298)
										if int32(99) < v298 {
											v318 = v298 - int32(100)
										} else {
											v318 = v298
										}
										v319 = v317
										v320 = v318
									}
									if v320 == int32(0) {
										v330 = v319
										v331 = v192
										v332 = int32(0)
									} else {
										v330 = v319
										v331 = int32(base.Ui32(v320) >> (uint(int32(2)) % 32))
										v332 = base.B2i32(v320&int32(3) == int32(0))
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4))) = v332
								v356 = v279*int64(31536000) + base.I64_extend_i32_s(v330*int32(24)+(base.I32_wrap_i64(v284>>(uint(int64(63))%64))+base.I32_wrap_i64(v281))*int32(97)+v331-v332)*int64(86400) + int64(946771200)
							}
							v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243<<(uint(int32(2))%32)+int32(15919696))), 0, 4)))
							v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 12, 4)))
							if v364 != 0 {
								v365 = v361 + int32(86400)
							} else {
								v365 = v361
							}
							if int32(1) < v243 {
								v368 = v365
							} else {
								v368 = v361
							}
							v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
							v370 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4))))
							v371 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4))))
							v372 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))))
							m.G0 = v215 + int32(16)
							v392 = v196 + int32(-16)
							v394 = v196 + int32(-12)
							v398 = v196 + int32(-8)
							v399 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4))) = v399
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+int32(-52))), 0, 4))) = v399
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4))) = int32(15919683)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = v399
							v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 12, 4)))
							v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 52, 4)))
							v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 32, 4)))
							v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 48, 4)))
							if v412 != v413 {
								v415 = base.I64_extend_i32_s(v407 - v408)
							} else {
								v415 = int64(0)
							}
							if int32(0) <= v412 {
								v419 = v415
							} else {
								v419 = int64(0)
							}
							v425 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4))) = v425
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+int32(-52))), 0, 4))) = v425
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4))) = int32(15919683)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = v425
							v433 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 52, 4))))
							v434 = v372 + (v356 + base.I64_extend_i32_s(v368) + base.I64_extend_i32_s(v369-int32(1))*int64(86400) + v370*int64(3600) + v371*int64(60)) - (v419 + base.I64_extend_i32_s(v408)) + v433
							v436 = v196 + int32(-48)
							v449 = int32(-1)
							if base.Ui64(v434-int64(67908586878892801)) < base.Ui64(int64(-135817173789408001)) {
								v636 = v449
							} else {
								v455 = v434 - int64(951868800)
								v456 = int64(86400)
								v457 = base.I64_div_s(v455, v456)
								v460 = v455 - v457*v456
								v461 = int64(63)
								v463 = v460>>(uint(v461)%64) + v457
								v464 = int64(146097)
								v465 = base.I64_div_s(v463, v464)
								v468 = v463 - v465*v464
								v476 = base.I32_wrap_i64(v468)
								if v468 < int64(0) {
									v481 = v476 + int32(146097)
								} else {
									v481 = v476
								}
								v482 = int32(36524)
								v483 = base.I32_div_u_s(v481, v482)
								if base.Ui32(v481-int32(146096)) < base.Ui32(v482) {
									v488 = int32(3)
								} else {
									v488 = v483
								}
								v491 = v488*int32(-36524) + v481
								v492 = int32(1461)
								v493 = base.I32_div_s(v491, v492)
								if base.Ui32(v491-int32(36525)) < base.Ui32(v492) {
									v498 = int32(24)
								} else {
									v498 = v493
								}
								v507 = v498*int32(-1461) + v491
								v508 = int32(365)
								v509 = base.I32_div_s(v507, v508)
								if base.Ui32(v507-int32(1460)) < base.Ui32(v508) {
									v514 = int32(3)
								} else {
									v514 = v509
								}
								v518 = int32(31)
								v522 = base.I64_rem_s(v463+int64(3), int64(7))
								v525 = v514*int32(-365) + v507
								v526 = int32(0)
								if v518 <= v525 {
									v531 = v526
									v532 = v525
									v536 = v518
									for {
										v546 = v531 + int32(1)
										v547 = v532 - v536
										v548 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531+int32(15919672))), 0, 1))))
										if v548 <= v547 {
											v531 = v546
											v532 = v547
											v536 = v548
											continue
										} else {
											break
										}
										break
									}
									v552 = v546
									v553 = v547
								} else {
									v552 = v526
									v553 = v525
								}
								v565 = base.B2i32(base.Ui32(int32(9)) < base.Ui32(v552))
								v567 = (v468>>(uint(v461)%64)+v465)*int64(400) + base.I64_extend_i32_s(v498<<(uint(int32(2))%32)+v488*int32(100)+v514) + base.I64_extend_i32_u(v565)
								if base.Ui64(v567-int64(2147483548)) < base.Ui64(int64(-4294967296)) {
									v636 = v449
								} else {
									v572 = int32(0)
									v583 = int32(306)
									if v525 < v583 {
										v587 = v525 + base.B2i32(v514 == v572)&(base.B2i32(v488 == v572)|base.B2i32(v498 != v572)) + int32(59)
									} else {
										v587 = v525 - v583
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 28, 4))) = v587
									v589 = base.I32_wrap_i64(v522)
									if v522 < int64(0) {
										v594 = v589 + int32(7)
									} else {
										v594 = v589
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 24, 4))) = v594
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 12, 4))) = v553 + int32(1)
									v599 = base.I32_wrap_i64(v460)
									if v460 < int64(0) {
										v604 = v599 + int32(86400)
									} else {
										v604 = v599
									}
									v606 = base.I32_div_u_s(v604, int32(3600))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 8, 4))) = v606
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 20, 4))) = base.I32_wrap_i64(v567) + int32(100)
									v612 = int32(60)
									v613 = base.I32_div_u_s(v604, v612)
									v615 = base.I32_rem_u_s(v613, v612)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 4, 4))) = v615
									if base.Ui32(int32(9)) < base.Ui32(v552) {
										v619 = v552 - int32(12)
									} else {
										v619 = v552
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 16, 4))) = v619 + int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4))) = v604 - v613*int32(60)
									v636 = int32(0)
								}
							}
							if int32(0) <= v636 {
								v644 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 16, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 8))) = v644
								v648 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(-8))), 0, 8))) = v648
								v652 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(-16))), 0, 8))) = v652
								v714 = int32(-24)
								v658 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+v714)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v714)), 0, 8))) = v658
								v716 = int32(-32)
								v664 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+v716)), 0, 8)))
								v718 = int32(-40)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v716)), 0, 8))) = v664
								v670 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+v718)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v718)), 0, 8))) = v670
							} else {
								v672 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4))) = int32(61)
							}
							m.G0 = v198 - int32(-64)
							v678 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v678
							v691 = int32(1)
						}
					}
				default:
					v691 = v3
				}
			}
			m.G0 = v13 - int32(-64)
			return v691
		}
	}
}
func F_wolfSSL_ASN1_UNIVERSALSTRING_to_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	v2 = int32(0)
	if l0 == v2 {
		v69 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v69
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v8 != int32(28) {
		v69 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v11&int32(3) != 0 {
		v69 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if int32(0) < v11 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v57 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v57)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(19)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v63 = base.I32_div_s(v61, int32(4))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v63
	v69 = int32(1)
	goto L1
L6:
	;
	v17 = v11 + v14
	v19 = v14
	goto L9
L7:
	;
	goto L8
L8:
	;
	if v11 != 0 {
		v69 = v2
		goto L1
	} else {
		goto L20
	}
L9:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v23 != 0 {
		v33 = v19
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v33 != v17 {
		v69 = v2
		goto L1
	} else {
		goto L16
	}
L11:
	;
	goto L10
L12:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(1))), 0, 1))))
	if v26 != 0 {
		v33 = v19
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(2))), 0, 1))))
	if v29 != 0 {
		v33 = v19
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v31 = v19 + int32(4)
	if base.Ui32(v31) < base.Ui32(v17) {
		v19 = v31
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v33 = v31
	goto L11
L16:
	;
	v36 = v14
	v37 = v14
	goto L17
L17:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v42)
	v45 = v37 + int32(1)
	v47 = v36 + int32(4)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(v47) < base.Ui32(v48+v49) {
		v36 = v47
		v37 = v45
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v54 = v45
	goto L5
L19:
	;
	goto L18
L20:
	;
	v54 = v14
	goto L5
}

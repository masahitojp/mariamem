package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F___wrap_malloc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v42 int64
	_ = v42
	v3 = F_dlmalloc(m, l0)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
		if v8 == int32(0) {
		} else {
			if v3 == int32(0) {
			} else {
				v13 = int32(0)
				if v3 == v13 {
					v35 = int32(0)
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3-int32(4))), 0, 4)))
					v21 = v19 & int32(3)
					if v21 == int32(1) {
						v35 = int32(0)
					} else {
						v24 = int32(-8)
						if v21 != 0 {
							v28 = int32(-4)
						} else {
							v28 = v24
						}
						v35 = v19&v24 + v28
					}
				}
				v38 = base.AtomicRmwAdd64(m, v13, int32(18829328), base.I64_extend_i32_u(v35))
				v42 = base.AtomicRmwAdd64(m, int32(0), int32(18829344), base.I64_extend_i32_u(l0))
			}
		}
		return v3
	}
}
func F___wrap_posix_memalign(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v77 int64
	_ = v77
	var v81 int64
	_ = v81
	if l1 == int32(16) {
		v9 = F_dlmalloc(m, l2)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v35 = v9
			if v35 == int32(0) {
				v46 = int32(48)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35
				v41 = int32(0)
				v46 = v41
			}
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v48 == int32(0) {
			} else {
				if v46 != 0 {
				} else {
					v51 = int32(0)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v52 == v51 {
						v74 = int32(0)
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-int32(4))), 0, 4)))
						v60 = v58 & int32(3)
						if v60 == int32(1) {
							v74 = int32(0)
						} else {
							v63 = int32(-8)
							if v60 != 0 {
								v67 = int32(-4)
							} else {
								v67 = v63
							}
							v74 = v58&v63 + v67
						}
					}
					v77 = base.AtomicRmwAdd64(m, v51, int32(18829328), base.I64_extend_i32_u(v74))
					v81 = base.AtomicRmwAdd64(m, int32(0), int32(18829344), base.I64_extend_i32_u(l2))
				}
			}
			return v46
		}
	} else {
		v13 = int32(28)
		if base.Ui32(l1) < base.Ui32(int32(4)) {
			v41 = v13
			v46 = v41
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v48 == int32(0) {
			} else {
				if v46 != 0 {
				} else {
					v51 = int32(0)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v52 == v51 {
						v74 = int32(0)
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-int32(4))), 0, 4)))
						v60 = v58 & int32(3)
						if v60 == int32(1) {
							v74 = int32(0)
						} else {
							v63 = int32(-8)
							if v60 != 0 {
								v67 = int32(-4)
							} else {
								v67 = v63
							}
							v74 = v58&v63 + v67
						}
					}
					v77 = base.AtomicRmwAdd64(m, v51, int32(18829328), base.I64_extend_i32_u(v74))
					v81 = base.AtomicRmwAdd64(m, int32(0), int32(18829344), base.I64_extend_i32_u(l2))
				}
			}
			return v46
		} else {
			if l1&int32(3) != 0 {
				v41 = v13
				v46 = v41
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v48 == int32(0) {
				} else {
					if v46 != 0 {
					} else {
						v51 = int32(0)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v52 == v51 {
							v74 = int32(0)
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-int32(4))), 0, 4)))
							v60 = v58 & int32(3)
							if v60 == int32(1) {
								v74 = int32(0)
							} else {
								v63 = int32(-8)
								if v60 != 0 {
									v67 = int32(-4)
								} else {
									v67 = v63
								}
								v74 = v58&v63 + v67
							}
						}
						v77 = base.AtomicRmwAdd64(m, v51, int32(18829328), base.I64_extend_i32_u(v74))
						v81 = base.AtomicRmwAdd64(m, int32(0), int32(18829344), base.I64_extend_i32_u(l2))
					}
				}
				return v46
			} else {
				v19 = int32(base.Ui32(l1) >> (uint(int32(2)) % 32))
				if v19&(v19-int32(1)) != 0 {
					v41 = v13
					v46 = v41
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v48 == int32(0) {
					} else {
						if v46 != 0 {
						} else {
							v51 = int32(0)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v52 == v51 {
								v74 = int32(0)
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-int32(4))), 0, 4)))
								v60 = v58 & int32(3)
								if v60 == int32(1) {
									v74 = int32(0)
								} else {
									v63 = int32(-8)
									if v60 != 0 {
										v67 = int32(-4)
									} else {
										v67 = v63
									}
									v74 = v58&v63 + v67
								}
							}
							v77 = base.AtomicRmwAdd64(m, v51, int32(18829328), base.I64_extend_i32_u(v74))
							v81 = base.AtomicRmwAdd64(m, int32(0), int32(18829344), base.I64_extend_i32_u(l2))
						}
					}
					return v46
				} else {
					if base.Ui32(int32(-64)-l1) < base.Ui32(l2) {
						v46 = int32(48)
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v48 == int32(0) {
						} else {
							if v46 != 0 {
							} else {
								v51 = int32(0)
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v52 == v51 {
									v74 = int32(0)
								} else {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-int32(4))), 0, 4)))
									v60 = v58 & int32(3)
									if v60 == int32(1) {
										v74 = int32(0)
									} else {
										v63 = int32(-8)
										if v60 != 0 {
											v67 = int32(-4)
										} else {
											v67 = v63
										}
										v74 = v58&v63 + v67
									}
								}
								v77 = base.AtomicRmwAdd64(m, v51, int32(18829328), base.I64_extend_i32_u(v74))
								v81 = base.AtomicRmwAdd64(m, int32(0), int32(18829344), base.I64_extend_i32_u(l2))
							}
						}
						return v46
					} else {
						v27 = int32(16)
						if base.Ui32(l1) <= base.Ui32(v27) {
							v30 = v27
						} else {
							v30 = l1
						}
						v31 = F_internal_memalign(m, v30, l2)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							v35 = v31
							if v35 == int32(0) {
								v46 = int32(48)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35
								v41 = int32(0)
								v46 = v41
							}
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v48 == int32(0) {
							} else {
								if v46 != 0 {
								} else {
									v51 = int32(0)
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									if v52 == v51 {
										v74 = int32(0)
									} else {
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-int32(4))), 0, 4)))
										v60 = v58 & int32(3)
										if v60 == int32(1) {
											v74 = int32(0)
										} else {
											v63 = int32(-8)
											if v60 != 0 {
												v67 = int32(-4)
											} else {
												v67 = v63
											}
											v74 = v58&v63 + v67
										}
									}
									v77 = base.AtomicRmwAdd64(m, v51, int32(18829328), base.I64_extend_i32_u(v74))
									v81 = base.AtomicRmwAdd64(m, int32(0), int32(18829344), base.I64_extend_i32_u(l2))
								}
							}
							return v46
						}
					}
				}
			}
		}
	}
}
func F___wrap_pthread_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int64
	_ = v22
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v175 int64
	_ = v175
	var v177 int64
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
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
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v247 int32
	_ = v247
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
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
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v436 int32
	_ = v436
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v481 int32
	_ = v481
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v521 int32
	_ = v521
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v628 int32
	_ = v628
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v666 int32
	_ = v666
	var v670 int32
	_ = v670
	var v673 int64
	_ = v673
	var v694 int32
	_ = v694
	var v699 int32
	_ = v699
	var v705 int64
	_ = v705
	v5 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(48)
	m.G0 = v18
	v22 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(16))), 0, 8))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(24))), 0, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8))) = v22
	v38 = m.G1
	v40 = v38 + int32(4)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18769984, 0, 1))))
	if v43 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F___lock(m, int32(18770020))
	mBase = m.M
	goto L4
L2:
	;
	goto L3
L3:
	;
	v154 = l1 + int32(1)
	if base.Ui32(int32(2)) <= base.Ui32(v154) {
		goto L30
	} else {
		goto L31
	}
L4:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770024, 0, 4)))
	if v49 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v54 = v49
	goto L8
L6:
	;
	goto L7
L7:
	;
	v86 = int32(18770020)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770020, 0, 4)))
	if int32(0) <= v88 {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 72, 4)))
	if v65 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 72, 4))) = int32(0)
	goto L12
L11:
	;
	goto L12
L12:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 52, 4)))
	if v70 != 0 {
		v54 = v70
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18492040, 0, 4)))
	if v106 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L15:
	;
	goto L14
L16:
	;
	goto L17
L17:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770020, 0, 4)))
	v97 = base.AtomicRmwCmpxchg32(m, v86, int32(0), v93, v93+int32(2147483647))
	if v93 != v97 {
		goto L17
	} else {
		goto L19
	}
L18:
	;
	if v93 == int32(-2147483647) {
		goto L15
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	F___wasilibc_futex_wake_wasix(m, v86, int32(1))
	mBase = m.M
	goto L15
L21:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126848, 0, 4)))
	if v115 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 72, 4)))
	if int32(0) <= v109 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 72, 4))) = int32(0)
	goto L21
L24:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126536, 0, 4)))
	if v124 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 72, 4)))
	if int32(0) <= v118 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 72, 4))) = int32(0)
	goto L24
L27:
	;
	v133 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18769984, 0, 1))) = uint8(v133)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 68, 4))) = int32(18888816)
	goto L3
L28:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 72, 4)))
	if int32(0) <= v127 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 72, 4))) = int32(0)
	goto L27
L30:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v157
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v159
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v161
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v163
	v165 = int32(24)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v165)), 0, 4))) = v169
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v165)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(16))), 0, 8))) = v175
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8))) = v177
	v179 = v161
	v180 = v157
	v181 = v159
	goto L32
L31:
	;
	v179 = int32(0)
	v180 = v5
	v181 = v5
	goto L32
L32:
	;
	v182 = int32(18889888)
	v185 = F___pthread_rwlock_tryrdlock(m, v182)
	mBase = m.M
	if v185 != int32(10) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if base.Ui32(v154) <= base.Ui32(int32(1)) {
		goto L58
	} else {
		goto L59
	}
L34:
	;
	goto L33
L35:
	;
	v190 = int32(-100)
	goto L36
L36:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 0, 4)))
	if v192 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v205 = F___pthread_rwlock_tryrdlock(m, v182)
	mBase = m.M
	if v205 != int32(10) {
		goto L34
	} else {
		goto L44
	}
L38:
	;
	goto L37
L39:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 4, 4)))
	if v195 != 0 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v196 = base.AtomicFence(m)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 0, 4)))
	if v197 == int32(0) {
		goto L38
	} else {
		goto L41
	}
L41:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 4, 4)))
	if v200 != 0 {
		goto L38
	} else {
		goto L42
	}
L42:
	;
	v201 = base.AtomicFence(m)
	v203 = v190 + int32(2)
	if v203 != 0 {
		v190 = v203
		goto L36
	} else {
		goto L43
	}
L43:
	;
	goto L38
L44:
	;
	goto L45
L45:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 0, 4)))
	v212 = int32(2147483647)
	if v211&v212 != v212 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L34
L47:
	;
	v247 = F___pthread_rwlock_tryrdlock(m, v182)
	mBase = m.M
	if v247 == int32(10) {
		goto L45
	} else {
		goto L57
	}
L48:
	;
	goto L49
L49:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 4, 4)))
	v223 = base.AtomicRmwCmpxchg32(m, v182, int32(4), v219, v219+int32(1))
	if v219 != v223 {
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v225 = int32(-1)
	v227 = base.AtomicRmwCmpxchg32(m, v182, int32(0), v211, v225)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 8, 4)))
	v230 = F___timedwait(m, v182, v225)
	mBase = m.M
	goto L52
L51:
	;
	goto L50
L52:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 4, 4)))
	v238 = base.AtomicRmwCmpxchg32(m, v182, int32(4), v234, v234-int32(1))
	if v234 != v238 {
		goto L52
	} else {
		goto L54
	}
L53:
	;
	if v230 == int32(0) {
		goto L47
	} else {
		goto L55
	}
L54:
	;
	goto L53
L55:
	;
	if v230 != int32(27) {
		goto L34
	} else {
		goto L56
	}
L56:
	;
	goto L47
L57:
	;
	goto L46
L58:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126564, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v256
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126568, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v259
	v261 = v256
	v262 = v259
	goto L60
L59:
	;
	v261 = v180
	v262 = v181
	goto L60
L60:
	;
	if v179 != 0 {
		goto L69
	} else {
		goto L70
	}
L61:
	;
	m.G0 = v18 + int32(48)
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v699 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L62:
	;
	v576 = int32(18769988)
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769988, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769988, 0, 4))) = v578 + int32(1)
	if v578 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L63:
	;
	v555 = int32(18889920)
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889920, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889920, 0, 4))) = v557 + int32(1)
	goto L62
L64:
	;
	v521 = int32(18889888)
	goto L134
L65:
	;
	v370 = v366 + int32(4)
	v371 = int32(3)
	v375 = v370 + v370&v371*int32(-108)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 56, 4))) = v362
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 52, 4))) = v360 - v365
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 48, 4))) = v360
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 44, 4))) = v363
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 40, 4))) = v364
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 92, 4))) = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 68, 4))) = v367
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4))) = v375
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	if v388 != 0 {
		goto L94
	} else {
		goto L95
	}
L66:
	;
	v341 = v335 + v337
	v343 = int32(18126572)
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126572, 0, 4)))
	v345 = v341 + v336 - v344
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126572, 0, 4)))
	if v347 != 0 {
		goto L85
	} else {
		goto L86
	}
L67:
	;
	v329 = F___wrap_malloc(m, v323)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L80
	} else {
		goto L83
	}
L68:
	;
	v321 = v289
	v323 = v261
	v325 = v263
	goto L67
L69:
	;
	v263 = v179 - v261
	v265 = v179 & int32(-16)
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126572, 0, 4)))
	v269 = v267 + int32(617)
	if base.B2i32(base.Ui32(v269) <= base.Ui32(int32(2047)))&base.B2i32(base.Ui32(v269) < base.Ui32(int32(base.Ui32(v261)>>(uint(int32(3))%32)))) == int32(0) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	goto L71
L71:
	;
	v296 = int32(0)
	v299 = int32(-4096)
	v300 = (v262 + int32(4095)) & v299
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126572, 0, 4)))
	v308 = v300 + (v261+v302+int32(4712))&v299
	if v300 == v296 {
		v321 = v296
		v323 = v308
		v325 = v262
		goto L67
	} else {
		goto L79
	}
L72:
	;
	v321 = v265
	v323 = (v267 + int32(4712)) & int32(-4096)
	v325 = v263
	goto L67
L73:
	;
	goto L74
L74:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126572, 0, 4)))
	v285 = v265 - v284
	v287 = v285 - int32(112)
	v289 = v287 - int32(505)
	if v269 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	base.MemoryFill(m, v289, int32(0), v269)
	goto L77
L76:
	;
	goto L77
L77:
	;
	if v265 == int32(0) {
		goto L68
	} else {
		goto L78
	}
L78:
	;
	v360 = v289
	v362 = int32(0)
	v363 = v261
	v364 = int32(0)
	v365 = v263
	v366 = v287
	v367 = v285
	v368 = int32(-505)
	goto L65
L79:
	;
	v314 = F___wrap_malloc(m, v308+v300<<(uint(int32(1))%32))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	return int32(0)
L81:
	;
	if v314 == int32(0) {
		goto L64
	} else {
		goto L82
	}
L82:
	;
	v334 = v296
	v335 = v300
	v336 = v308
	v337 = v314
	v338 = v262
	goto L66
L83:
	;
	if v329 == int32(0) {
		goto L64
	} else {
		goto L84
	}
L84:
	;
	v334 = v321
	v335 = int32(0)
	v336 = v323
	v337 = v329
	v338 = v325
	goto L66
L85:
	;
	base.MemoryFill(m, v345, int32(0), v347)
	goto L87
L86:
	;
	goto L87
L87:
	;
	v350 = int32(112)
	v351 = v345 - v350
	base.MemoryFill(m, v351, int32(0), v350)
	if v334 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v355 = v338
	goto L90
L89:
	;
	v355 = v341
	goto L90
L90:
	;
	if v334 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v358 = v334
	goto L93
L92:
	;
	v358 = v351 - int32(505)
	goto L93
L93:
	;
	v360 = v358
	v362 = v335
	v363 = v336
	v364 = v337
	v365 = v355
	v366 = v351
	v367 = v345
	v368 = int32(-505)
	goto L65
L94:
	;
	v389 = v371
	goto L96
L95:
	;
	v389 = int32(2)
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 28, 4))) = v389
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 16, 4))) = v391
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 12, 4))) = v393
	v396 = v360 + int32(-64)
	v398 = v396 & int32(-4)
	v399 = v398 - v365
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 52, 4))) = v399
	v401 = int32(-16)
	v402 = v396 & v401
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 48, 4))) = v402
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 12, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 8, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4))) = v402
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 60, 4))) = v362
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 56, 4))) = v399
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 16, 4))) = v375
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 4, 4))) = (v366 + v368 + int32(16)) & v401
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 72, 4))) = v375 + int32(72)
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 20, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888808, 0, 4)))
	if v420 == v422 {
		goto L63
	} else {
		goto L97
	}
L97:
	;
	v424 = int32(0)
	v427 = base.AtomicRmwCmpxchg32(m, v424, int32(18888808), v424, v420)
	if v427 == v424 {
		goto L62
	} else {
		goto L98
	}
L98:
	;
	v436 = v427
	goto L99
L99:
	;
	v445 = int32(18888808)
	v446 = int32(18889924)
	v452 = int32(-100)
	goto L105
L100:
	;
	goto L62
L101:
	;
	v509 = int32(0)
	v512 = base.AtomicRmwCmpxchg32(m, v509, int32(18888808), v509, v420)
	if v512 != 0 {
		v436 = v512
		goto L99
	} else {
		goto L132
	}
L102:
	;
	goto L101
L103:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888808, 0, 4)))
	if v436 == v481 {
		goto L122
	} else {
		goto L123
	}
L104:
	;
	goto L119
L105:
	;
	goto L107
L106:
	;
	goto L104
L107:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889924, 0, 4)))
	if v453 != 0 {
		goto L104
	} else {
		goto L110
	}
L109:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888808, 0, 4)))
	if v454 != v436 {
		goto L102
	} else {
		goto L111
	}
L110:
	;
	goto L109
L111:
	;
	v456 = base.AtomicFence(m)
	goto L112
L112:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889924, 0, 4)))
	if v457 != 0 {
		goto L104
	} else {
		goto L115
	}
L114:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888808, 0, 4)))
	if v458 != v436 {
		goto L102
	} else {
		goto L116
	}
L115:
	;
	goto L114
L116:
	;
	v460 = base.AtomicFence(m)
	v462 = v452 + int32(2)
	if v462 != 0 {
		v452 = v462
		goto L105
	} else {
		goto L117
	}
L117:
	;
	goto L106
L119:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889924, 0, 4)))
	v473 = base.AtomicRmwCmpxchg32(m, v446, int32(0), v469, v469+int32(1))
	if v469 != v473 {
		goto L119
	} else {
		goto L121
	}
L120:
	;
	goto L103
L121:
	;
	goto L120
L122:
	;
	goto L125
L123:
	;
	goto L124
L124:
	;
	goto L128
L125:
	;
	v488 = F___wasilibc_futex_wait_wasix(m, v445, v436, int64(-1))
	mBase = m.M
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888808, 0, 4)))
	if v489 == v436 {
		goto L125
	} else {
		goto L127
	}
L126:
	;
	goto L124
L127:
	;
	goto L126
L128:
	;
	goto L129
L129:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889924, 0, 4)))
	v503 = base.AtomicRmwCmpxchg32(m, v446, int32(0), v499, v499-int32(1))
	if v499 != v503 {
		goto L129
	} else {
		goto L131
	}
L130:
	;
	goto L102
L131:
	;
	goto L130
L132:
	;
	goto L100
L133:
	;
	v694 = int32(6)
	goto L61
L134:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 4, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 0, 4)))
	v533 = int32(1)
	v537 = v532 & int32(2147483647)
	if v537 != v533 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	if v544 != 0 {
		goto L143
	} else {
		goto L144
	}
L136:
	;
	v540 = v532 - v533
	goto L138
L137:
	;
	v540 = int32(0)
	goto L138
L138:
	;
	if v537 != int32(2147483647) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v544 = v540
	goto L141
L140:
	;
	v544 = int32(0)
	goto L141
L141:
	;
	v546 = base.AtomicRmwCmpxchg32(m, v521, int32(0), v532, v544)
	if v546 != v532 {
		goto L134
	} else {
		goto L142
	}
L142:
	;
	goto L135
L143:
	;
	goto L133
L144:
	;
	v548 = int32(0)
	if base.B2i32(v531 == v548)&base.B2i32(v548 <= v532) != 0 {
		goto L143
	} else {
		goto L145
	}
L145:
	;
	F___wasilibc_futex_wake_wasix(m, v521, v537)
	mBase = m.M
	goto L143
L146:
	;
	v585 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18769985, 0, 1))) = uint8(v585)
	goto L148
L147:
	;
	goto L148
L148:
	;
	v587 = base.ThreadSpawn(m, v398)
	mBase = m.M
	if int32(0) <= v587 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889920, 0, 4)))
	if v611 != 0 {
		goto L155
	} else {
		goto L156
	}
L150:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v375, int32(20), 4))), uint32(v587))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 4, 4))) = v41
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 4, 4))) = v375
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 8, 4))) = v593
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 8, 4))) = v375
	v609 = v587
	goto L149
L151:
	;
	goto L152
L152:
	;
	v598 = int32(18769988)
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769988, 0, 4)))
	v602 = v600 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769988, 0, 4))) = v602
	v604 = int32(-6)
	if v602 != 0 {
		v609 = v604
		goto L149
	} else {
		goto L153
	}
L153:
	;
	v606 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18769985, 0, 1))) = uint8(v606)
	v609 = v604
	goto L149
L154:
	;
	v628 = int32(18889888)
	goto L160
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889920, 0, 4))) = v611 - int32(1)
	goto L154
L156:
	;
	goto L157
L157:
	;
	v616 = base.AtomicFence(m)
	v618 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18888808, 0, 4))) = v618
	v620 = base.AtomicFence(m)
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889924, 0, 4)))
	if v622 == v618 {
		goto L154
	} else {
		goto L158
	}
L158:
	;
	F___wasilibc_futex_wake_wasix(m, int32(18888808), int32(1))
	mBase = m.M
	goto L154
L159:
	;
	if v609 < int32(0) {
		goto L172
	} else {
		goto L173
	}
L160:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 4, 4)))
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 0, 4)))
	v640 = int32(1)
	v644 = v639 & int32(2147483647)
	if v644 != v640 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	if v651 != 0 {
		goto L169
	} else {
		goto L170
	}
L162:
	;
	v647 = v639 - v640
	goto L164
L163:
	;
	v647 = int32(0)
	goto L164
L164:
	;
	if v644 != int32(2147483647) {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v651 = v647
	goto L167
L166:
	;
	v651 = int32(0)
	goto L167
L167:
	;
	v653 = base.AtomicRmwCmpxchg32(m, v628, int32(0), v639, v651)
	if v653 != v639 {
		goto L160
	} else {
		goto L168
	}
L168:
	;
	goto L161
L169:
	;
	goto L159
L170:
	;
	v655 = int32(0)
	if base.B2i32(v638 == v655)&base.B2i32(v655 <= v639) != 0 {
		goto L169
	} else {
		goto L171
	}
L171:
	;
	F___wasilibc_futex_wake_wasix(m, v628, v644)
	mBase = m.M
	goto L169
L172:
	;
	if v364 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L173:
	;
	goto L174
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v375
	v694 = int32(0)
	goto L61
L175:
	;
	v694 = int32(0) - v609
	goto L61
L176:
	;
	F_dlfree(m, v364)
	mBase = m.M
	goto L175
L177:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v666 == int32(0) {
		goto L176
	} else {
		goto L178
	}
L178:
	;
	v670 = F_malloc_usable_size(m, v364)
	mBase = m.M
	v673 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v670))
	goto L176
L179:
	;
	return v694
L180:
	;
	if v694 != 0 {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v705 = base.AtomicRmwAdd64(m, int32(0), int32(18829352), int64(1))
	goto L179
}

package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_WOLFSSL_RSA_GetRNG(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	v4 = int32(0)
	if l0 == v4 {
		v56 = v4
		return v56
	} else {
		if l2 == int32(0) {
			v56 = v4
			return v56
		} else {
			v9 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v9
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16500, 4)))
			if l1 == v9 {
				v56 = v12
				return v56
			} else {
				if v12 != 0 {
					v56 = v12
					return v56
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v15 == int32(0) {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
						if v25 != 0 {
							v50 = int32(18995684)
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							if v51 == int32(0) {
								v56 = v50
							} else {
								v54 = v50
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54
								v56 = v54
							}
							return v56
						} else {
							v29 = F___pthread_mutex_lock(m, int32(18995844))
							mBase = m.M
							if v29 != 0 {
								v30 = int32(-106)
							} else {
								v30 = int32(0)
							}
							if v30 == int32(0) {
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
								if v34 != 0 {
									v44 = F___pthread_mutex_unlock(m, int32(18995844))
									mBase = m.M
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
									if v47 != 0 {
										v50 = int32(18995684)
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										if v51 == int32(0) {
											v56 = v50
										} else {
											v54 = v50
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54
											v56 = v54
										}
										return v56
									} else {
										return int32(0)
									}
								} else {
									v36 = F_wc_InitRng(m, int32(18995684))
									mBase = m.M
									v37 = m.ExcPending
									if v37 != 0 {
										return int32(0)
									} else {
										if v36 != 0 {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(1)
										}
										v44 = F___pthread_mutex_unlock(m, int32(18995844))
										mBase = m.M
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
										if v47 != 0 {
											v50 = int32(18995684)
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											if v51 == int32(0) {
												v56 = v50
											} else {
												v54 = v50
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54
												v56 = v54
											}
											return v56
										} else {
											return int32(0)
										}
									}
								}
							} else {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
								if v47 != 0 {
									v50 = int32(18995684)
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									if v51 == int32(0) {
										v56 = v50
									} else {
										v54 = v50
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54
										v56 = v54
									}
									return v56
								} else {
									return int32(0)
								}
							}
						}
					} else {
						v18 = F_wc_InitRng(m, v15)
						mBase = m.M
						v21 = m.ExcPending
						if v21 != 0 {
							return int32(0)
						} else {
							if v18 != 0 {
								v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
								if v25 != 0 {
									v50 = int32(18995684)
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									if v51 == int32(0) {
										v56 = v50
									} else {
										v54 = v50
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54
										v56 = v54
									}
									return v56
								} else {
									v29 = F___pthread_mutex_lock(m, int32(18995844))
									mBase = m.M
									if v29 != 0 {
										v30 = int32(-106)
									} else {
										v30 = int32(0)
									}
									if v30 == int32(0) {
										v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
										if v34 != 0 {
											v44 = F___pthread_mutex_unlock(m, int32(18995844))
											mBase = m.M
											v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
											if v47 != 0 {
												v50 = int32(18995684)
												v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												if v51 == int32(0) {
													v56 = v50
												} else {
													v54 = v50
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54
													v56 = v54
												}
												return v56
											} else {
												return int32(0)
											}
										} else {
											v36 = F_wc_InitRng(m, int32(18995684))
											mBase = m.M
											v37 = m.ExcPending
											if v37 != 0 {
												return int32(0)
											} else {
												if v36 != 0 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4))) = int32(1)
												}
												v44 = F___pthread_mutex_unlock(m, int32(18995844))
												mBase = m.M
												v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
												if v47 != 0 {
													v50 = int32(18995684)
													v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													if v51 == int32(0) {
														v56 = v50
													} else {
														v54 = v50
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54
														v56 = v54
													}
													return v56
												} else {
													return int32(0)
												}
											}
										}
									} else {
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
										if v47 != 0 {
											v50 = int32(18995684)
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											if v51 == int32(0) {
												v56 = v50
											} else {
												v54 = v50
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54
												v56 = v54
											}
											return v56
										} else {
											return int32(0)
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1)
								v54 = v15
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v54
								v56 = v54
								return v56
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_RSA_LoadDer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_wolfSSL_RSA_LoadDer_ex(m, l0, l1, l2, int32(1))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wolfSSL_RSA_To_Der_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	v6 = int32(-173)
	if l0 == int32(0) {
		v122 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l2 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L2:
	;
	if base.Ui32(int32(1)) < base.Ui32(l2) {
		v122 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = int32(1)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v12&v11 != 0 {
		v122 = v11
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l0 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v122 = v121
	goto L1
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v20 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v17 != 0 {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v121 = int32(-1)
	goto L5
L10:
	;
	goto L9
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16488, 4))) = int32(0)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v48 != 0 {
		goto L20
	} else {
		goto L21
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16488, 4))) = int32(0)
	v121 = int32(-1)
	goto L5
L13:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v30 == int32(0) {
		goto L11
	} else {
		goto L17
	}
L14:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v23 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v26 = F_sp_copy(m, v23, v17)
	mBase = m.M
	if v26 == int32(0) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	if v33 == int32(0) {
		goto L12
	} else {
		goto L18
	}
L18:
	;
	v38 = F_sp_copy(m, v33, v17+int32(2060))
	mBase = m.M
	if v38 == int32(0) {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	goto L12
L20:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	if v49 != 0 {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	goto L22
L22:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v59 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16488, 4))) = int32(1)
	goto L22
L24:
	;
	v52 = F_sp_copy(m, v49, v17+int32(4120))
	mBase = m.M
	if v52 == int32(0) {
		goto L23
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v121 = int32(-1)
	goto L5
L27:
	;
	goto L26
L28:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v70 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	if v62 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v65 = F_sp_copy(m, v62, v17+int32(6180))
	mBase = m.M
	if v65 == int32(0) {
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v121 = int32(-1)
	goto L5
L33:
	;
	goto L32
L34:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v81 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L35:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	if v73 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v76 = F_sp_copy(m, v73, v17+int32(8240))
	mBase = m.M
	if v76 == int32(0) {
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v121 = int32(-1)
	goto L5
L39:
	;
	goto L38
L40:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v92 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L41:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	if v84 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v87 = F_sp_copy(m, v84, v17+int32(10300))
	mBase = m.M
	if v87 == int32(0) {
		goto L40
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v121 = int32(-1)
	goto L5
L45:
	;
	goto L44
L46:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v103 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	if v95 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v98 = F_sp_copy(m, v95, v17+int32(12360))
	mBase = m.M
	if v98 == int32(0) {
		goto L46
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v121 = int32(-1)
	goto L5
L51:
	;
	goto L50
L52:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	v115 = int32(1)
	v116 = v114 | v115
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v116)
	v121 = v115
	goto L5
L53:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
	if v106 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v109 = F_sp_copy(m, v106, v17+int32(14420))
	mBase = m.M
	if v109 == int32(0) {
		goto L52
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v121 = int32(-1)
	goto L5
L57:
	;
	goto L56
L58:
	;
	return v475
L59:
	;
	if l1 == int32(0) {
		v475 = v293
		goto L58
	} else {
		goto L103
	}
L60:
	;
	v196 = int32(0)
	v201 = m.G0
	v203 = v201 - int32(224)
	m.G0 = v203
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4))) = v196
	v207 = int32(-173)
	if v135 == v196 {
		v271 = v207
		v272 = v196
		goto L84
	} else {
		goto L85
	}
L61:
	;
	v142 = m.G0
	v144 = v142 - int32(208)
	m.G0 = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 4))) = int32(0)
	if v139 != 0 {
		goto L70
	} else {
		goto L71
	}
L62:
	;
	if v122 != int32(1) {
		v475 = v122
		goto L58
	} else {
		goto L67
	}
L63:
	;
	if v122 != int32(1) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v127 = int32(-173)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 2))))
	if v129 == int32(0) {
		v475 = v127
		goto L58
	} else {
		goto L65
	}
L65:
	;
	v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 2060, 2))))
	if v132 != 0 {
		v139 = v128
		goto L61
	} else {
		goto L66
	}
L66:
	;
	v475 = v127
	goto L58
L67:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if l2 == int32(0) {
		goto L60
	} else {
		goto L68
	}
L68:
	;
	v139 = v135
	goto L61
L69:
	;
	if int32(0) <= v189 {
		v293 = v189
		goto L59
	} else {
		goto L82
	}
L70:
	;
	base.MemoryFill(m, v144+int32(16), int32(0), int32(180))
	v153 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 172, 1))) = uint8(v153)
	v155 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 113, 1))) = uint8(v155)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 64, 4))) = int32(15937980)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 192, 1))) = uint8(v153)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 164, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 184, 4))) = v139 + int32(2060)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 68, 4))) = int32(9)
	goto L73
L71:
	;
	v189 = int32(-173)
	goto L72
L72:
	;
	m.G0 = v144 + int32(208)
	goto L69
L73:
	;
	goto L75
L75:
	;
	goto L76
L76:
	;
	goto L78
L78:
	;
	v184 = F_SizeASN_Items(m, int32(15938528), v144+int32(16), int32(9), v144+int32(12))
	mBase = m.M
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 4)))
	if v184 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v186 = v184
	goto L81
L80:
	;
	v186 = v185
	goto L81
L81:
	;
	v189 = v186
	goto L72
L82:
	;
	return v189
L83:
	;
	if int32(0) <= v289 {
		v293 = v289
		goto L59
	} else {
		goto L102
	}
L84:
	;
	goto L87
L85:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16488, 4)))
	if v212 != int32(1) {
		v271 = v207
		v272 = int32(0)
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v216 = v203 + int32(16)
	base.MemoryFill(m, v216, int32(0), int32(200))
	v220 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 72, 1))) = uint8(v220)
	v222 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 52, 1))) = uint8(v222)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 92, 1))) = uint8(v220)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 112, 1))) = uint8(v220)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 132, 1))) = uint8(v220)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 152, 1))) = uint8(v220)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 172, 1))) = uint8(v220)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 192, 1))) = uint8(v220)
	v236 = int32(18534432)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 64, 4))) = v135 + v237
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 84, 4))) = v135 + v240
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 104, 4))) = v135 + v243
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 124, 4))) = v135 + v246
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 144, 4))) = v135 + v249
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 164, 4))) = v135 + v252
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 212, 1))) = uint8(v220)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 184, 4))) = v135 + v257
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 204, 4))) = v135 + v260
	v269 = F_SizeASN_Items(m, int32(15939904), v216, int32(10), v203+int32(12))
	mBase = m.M
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4)))
	v271 = v269
	v272 = v270
	goto L84
L87:
	;
	goto L89
L89:
	;
	goto L90
L90:
	;
	goto L92
L92:
	;
	goto L94
L94:
	;
	goto L95
L95:
	;
	goto L96
L96:
	;
	m.G0 = v203 + int32(224)
	if v271 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v289 = v271
	goto L101
L100:
	;
	v289 = v272
	goto L101
L101:
	;
	goto L83
L102:
	;
	return v289
L103:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v297 != 0 {
		v304 = v297
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if int32(0) < l2 {
		goto L110
	} else {
		goto L111
	}
L105:
	;
	v298 = F_wolfSSL_Malloc(m, v293)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	return int32(0)
L107:
	;
	if v298 != 0 {
		v304 = v298
		goto L104
	} else {
		goto L108
	}
L108:
	;
	return int32(-303)
L109:
	;
	if int32(0) <= v461 {
		goto L154
	} else {
		goto L155
	}
L110:
	;
	v308 = int32(0)
	v310 = m.G0
	v312 = v310 - int32(208)
	m.G0 = v312
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 12, 4))) = v308
	v316 = int32(-173)
	if v305 == v308 {
		v350 = v316
		v351 = v308
		goto L114
	} else {
		goto L115
	}
L111:
	;
	goto L112
L112:
	;
	v369 = int32(0)
	v372 = m.G0
	v374 = v372 - int32(224)
	m.G0 = v374
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 12, 4))) = v369
	v378 = int32(-173)
	if v305 == v369 {
		v442 = v378
		v443 = v369
		goto L136
	} else {
		goto L137
	}
L113:
	;
	v461 = v368
	goto L109
L114:
	;
	if base.Ui32(v293) < base.Ui32(v351) {
		goto L120
	} else {
		goto L121
	}
L115:
	;
	if v304 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	if v293 < int32(6) {
		v350 = v316
		v351 = int32(0)
		goto L114
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v324 = v312 + int32(16)
	base.MemoryFill(m, v324, int32(0), int32(180))
	v328 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 172, 1))) = uint8(v328)
	v330 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 113, 1))) = uint8(v330)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 64, 4))) = int32(15937980)
	v334 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 68, 4))) = v334
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 192, 1))) = uint8(v328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 164, 4))) = v305
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 184, 4))) = v305 + int32(2060)
	v348 = F_SizeASN_Items(m, int32(15938528), v324, v334, v312+int32(12))
	mBase = m.M
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 12, 4)))
	v350 = v348
	v351 = v349
	goto L114
L119:
	;
	goto L118
L120:
	;
	v355 = int32(-132)
	goto L122
L121:
	;
	v355 = int32(0)
	goto L122
L122:
	;
	if v350 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v356 = v350
	goto L125
L124:
	;
	v356 = v355
	goto L125
L125:
	;
	if v304 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v357 = v356
	goto L128
L127:
	;
	v357 = v350
	goto L128
L128:
	;
	if v304 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	m.G0 = v312 + int32(208)
	if v357 != 0 {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	if v357 != 0 {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v364 = F_SetASN_Items(m, int32(15938528), v312+int32(16), int32(9), v304)
	mBase = m.M
	goto L129
L132:
	;
	v368 = v357
	goto L134
L133:
	;
	v368 = v351
	goto L134
L134:
	;
	goto L113
L135:
	;
	v461 = v460
	goto L109
L136:
	;
	if base.Ui32(v293) < base.Ui32(v443) {
		goto L139
	} else {
		goto L140
	}
L137:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 16488, 4)))
	if v383 != int32(1) {
		v442 = v378
		v443 = int32(0)
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v387 = v374 + int32(16)
	base.MemoryFill(m, v387, int32(0), int32(200))
	v391 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 72, 1))) = uint8(v391)
	v393 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 52, 1))) = uint8(v393)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 92, 1))) = uint8(v391)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 112, 1))) = uint8(v391)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 132, 1))) = uint8(v391)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 152, 1))) = uint8(v391)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 172, 1))) = uint8(v391)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 192, 1))) = uint8(v391)
	v407 = int32(18534432)
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 64, 4))) = v305 + v408
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 84, 4))) = v305 + v411
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 104, 4))) = v305 + v414
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 124, 4))) = v305 + v417
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 144, 4))) = v305 + v420
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 164, 4))) = v305 + v423
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 212, 1))) = uint8(v391)
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 184, 4))) = v305 + v428
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18534432, 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 204, 4))) = v305 + v431
	v440 = F_SizeASN_Items(m, int32(15939904), v387, int32(10), v374+int32(12))
	mBase = m.M
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 12, 4)))
	v442 = v440
	v443 = v441
	goto L136
L139:
	;
	v447 = int32(-173)
	goto L141
L140:
	;
	v447 = int32(0)
	goto L141
L141:
	;
	if v442 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v448 = v442
	goto L144
L143:
	;
	v448 = v447
	goto L144
L144:
	;
	if v304 != 0 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v449 = v448
	goto L147
L146:
	;
	v449 = v442
	goto L147
L147:
	;
	if v304 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	m.G0 = v374 + int32(224)
	if v449 != 0 {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	if v449 != 0 {
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v456 = F_SetASN_Items(m, int32(15939904), v374+int32(16), int32(10), v304)
	mBase = m.M
	goto L148
L151:
	;
	v460 = v449
	goto L153
L152:
	;
	v460 = v443
	goto L153
L153:
	;
	goto L135
L154:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v464 != 0 {
		goto L157
	} else {
		goto L158
	}
L155:
	;
	goto L156
L156:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v470 == v304 {
		v475 = v461
		goto L58
	} else {
		goto L160
	}
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v464 + v461
	return v461
L158:
	;
	goto L159
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v304
	return v461
L160:
	;
	F_wolfSSL_Free(m, v304)
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L106
	} else {
		goto L161
	}
L161:
	;
	v475 = v461
	goto L58
}
func F_wolfSSL_RSA_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v567 int32
	_ = v567
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v578 int32
	_ = v578
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v606 int32
	_ = v606
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v639, v639__h uint64
	_, _ = v639, v639__h
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v7 = l0 + int32(44)
	v8 = int32(1)
	v10 = base.AtomicRmwSub32(m, v7, int32(0), v8)
	if v10 != v8 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v15 == v13 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v48 != 0 {
		goto L19
	} else {
		goto L20
	}
L5:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v18&int32(4) == int32(0) {
		v37 = v15
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v39 = F_wc_FreeRsaKey(m, v37)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L13
	} else {
		goto L16
	}
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16500, 4)))
	if v23 == int32(0) {
		v37 = v15
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995680, 0, 4)))
	if v29 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v30 = int32(18995684)
	goto L11
L10:
	;
	v30 = int32(0)
	goto L11
L11:
	;
	if v23 == v30 {
		v37 = v15
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v32 = F_wc_FreeRng(m, v23)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return
L14:
	;
	F_wolfSSL_Free(m, v23)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v37 = v36
	goto L6
L16:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v41 == int32(0) {
		goto L4
	} else {
		goto L17
	}
L17:
	;
	F_wolfSSL_Free(m, v41)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L4
L19:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	if v49 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v142 != 0 {
		goto L52
	} else {
		goto L53
	}
L22:
	;
	F_wolfSSL_Free(m, v48)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L13
	} else {
		goto L51
	}
L23:
	;
	if v49 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	goto L22
L25:
	;
	v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 2, 2))))
	v57 = v55 << (uint(int32(2)) % 32)
	v58 = base.AtomicFence(m)
	v60 = v49 + int32(8)
	if v60&int32(3) == int32(0) {
		v103 = v57
		v104 = v60
		goto L29
	} else {
		goto L30
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	v127 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 2))) = uint16(v127)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v127
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 1))) = uint8(v127)
	goto L27
L29:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v103) {
		goto L41
	} else {
		goto L42
	}
L30:
	;
	if v55 == int32(0) {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 1))) = uint8(v67)
	v70 = v49 + int32(9)
	if v70&int32(3) == v67 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v103 = v57 - int32(1)
	v104 = v70
	goto L29
L33:
	;
	goto L34
L34:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 9, 1))) = uint8(v77)
	v80 = v49 + int32(10)
	if v80&int32(3) == v77 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v103 = v57 - int32(2)
	v104 = v80
	goto L29
L36:
	;
	goto L37
L37:
	;
	v87 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10, 1))) = uint8(v87)
	v90 = v49 + int32(11)
	if v90&int32(3) == v87 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v103 = v57 - int32(3)
	v104 = v90
	goto L29
L39:
	;
	goto L40
L40:
	;
	v97 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 11, 1))) = uint8(v97)
	v103 = v57 - int32(4)
	v104 = v49 + int32(12)
	goto L29
L41:
	;
	v108 = v103 & int32(-4)
	if v108 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v114 = v103
	v115 = v104
	goto L43
L43:
	;
	if v114 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	base.MemoryFill(m, v104, int32(0), v108)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v114 = v103 & int32(3)
	v115 = v104 + v108
	goto L43
L47:
	;
	v123 = base.AtomicFence(m)
	goto L28
L48:
	;
	if v114 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	base.MemoryFill(m, v115, int32(0), v114)
	goto L47
L51:
	;
	goto L21
L52:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	if v143 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v236 != 0 {
		goto L85
	} else {
		goto L86
	}
L55:
	;
	F_wolfSSL_Free(m, v142)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L13
	} else {
		goto L84
	}
L56:
	;
	if v143 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	goto L55
L58:
	;
	v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 2))))
	v151 = v149 << (uint(int32(2)) % 32)
	v152 = base.AtomicFence(m)
	v154 = v143 + int32(8)
	if v154&int32(3) == int32(0) {
		v197 = v151
		v198 = v154
		goto L62
	} else {
		goto L63
	}
L59:
	;
	goto L60
L60:
	;
	goto L57
L61:
	;
	v221 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 2))) = uint16(v221)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4))) = v221
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 1))) = uint8(v221)
	goto L60
L62:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v197) {
		goto L74
	} else {
		goto L75
	}
L63:
	;
	if v149 == int32(0) {
		goto L61
	} else {
		goto L64
	}
L64:
	;
	v161 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 1))) = uint8(v161)
	v164 = v143 + int32(9)
	if v164&int32(3) == v161 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v197 = v151 - int32(1)
	v198 = v164
	goto L62
L66:
	;
	goto L67
L67:
	;
	v171 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 9, 1))) = uint8(v171)
	v174 = v143 + int32(10)
	if v174&int32(3) == v171 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v197 = v151 - int32(2)
	v198 = v174
	goto L62
L69:
	;
	goto L70
L70:
	;
	v181 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 10, 1))) = uint8(v181)
	v184 = v143 + int32(11)
	if v184&int32(3) == v181 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v197 = v151 - int32(3)
	v198 = v184
	goto L62
L72:
	;
	goto L73
L73:
	;
	v191 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 11, 1))) = uint8(v191)
	v197 = v151 - int32(4)
	v198 = v143 + int32(12)
	goto L62
L74:
	;
	v202 = v197 & int32(-4)
	if v202 != 0 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	v208 = v197
	v209 = v198
	goto L76
L76:
	;
	if v208 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	base.MemoryFill(m, v198, int32(0), v202)
	goto L79
L78:
	;
	goto L79
L79:
	;
	v208 = v197 & int32(3)
	v209 = v198 + v202
	goto L76
L80:
	;
	v217 = base.AtomicFence(m)
	goto L61
L81:
	;
	if v208 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	base.MemoryFill(m, v209, int32(0), v208)
	goto L80
L84:
	;
	goto L54
L85:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 4)))
	if v237 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	goto L87
L87:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v330 != 0 {
		goto L118
	} else {
		goto L119
	}
L88:
	;
	F_wolfSSL_Free(m, v236)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L13
	} else {
		goto L117
	}
L89:
	;
	if v237 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 4)))
	goto L88
L91:
	;
	v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 2, 2))))
	v245 = v243 << (uint(int32(2)) % 32)
	v246 = base.AtomicFence(m)
	v248 = v237 + int32(8)
	if v248&int32(3) == int32(0) {
		v291 = v245
		v292 = v248
		goto L95
	} else {
		goto L96
	}
L92:
	;
	goto L93
L93:
	;
	goto L90
L94:
	;
	v315 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 2))) = uint16(v315)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 4))) = v315
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 1))) = uint8(v315)
	goto L93
L95:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v291) {
		goto L107
	} else {
		goto L108
	}
L96:
	;
	if v243 == int32(0) {
		goto L94
	} else {
		goto L97
	}
L97:
	;
	v255 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 1))) = uint8(v255)
	v258 = v237 + int32(9)
	if v258&int32(3) == v255 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v291 = v245 - int32(1)
	v292 = v258
	goto L95
L99:
	;
	goto L100
L100:
	;
	v265 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 9, 1))) = uint8(v265)
	v268 = v237 + int32(10)
	if v268&int32(3) == v265 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v291 = v245 - int32(2)
	v292 = v268
	goto L95
L102:
	;
	goto L103
L103:
	;
	v275 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 10, 1))) = uint8(v275)
	v278 = v237 + int32(11)
	if v278&int32(3) == v275 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v291 = v245 - int32(3)
	v292 = v278
	goto L95
L105:
	;
	goto L106
L106:
	;
	v285 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 11, 1))) = uint8(v285)
	v291 = v245 - int32(4)
	v292 = v237 + int32(12)
	goto L95
L107:
	;
	v296 = v291 & int32(-4)
	if v296 != 0 {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	v302 = v291
	v303 = v292
	goto L109
L109:
	;
	if v302 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L110:
	;
	base.MemoryFill(m, v292, int32(0), v296)
	goto L112
L111:
	;
	goto L112
L112:
	;
	v302 = v291 & int32(3)
	v303 = v292 + v296
	goto L109
L113:
	;
	v311 = base.AtomicFence(m)
	goto L94
L114:
	;
	if v302 == int32(0) {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	base.MemoryFill(m, v303, int32(0), v302)
	goto L113
L117:
	;
	goto L87
L118:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 4, 4)))
	if v331 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L119:
	;
	goto L120
L120:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v424 != 0 {
		goto L151
	} else {
		goto L152
	}
L121:
	;
	F_wolfSSL_Free(m, v330)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L13
	} else {
		goto L150
	}
L122:
	;
	if v331 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 4, 4)))
	goto L121
L124:
	;
	v337 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 2, 2))))
	v339 = v337 << (uint(int32(2)) % 32)
	v340 = base.AtomicFence(m)
	v342 = v331 + int32(8)
	if v342&int32(3) == int32(0) {
		v385 = v339
		v386 = v342
		goto L128
	} else {
		goto L129
	}
L125:
	;
	goto L126
L126:
	;
	goto L123
L127:
	;
	v409 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 2))) = uint16(v409)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 8, 4))) = v409
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 1))) = uint8(v409)
	goto L126
L128:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v385) {
		goto L140
	} else {
		goto L141
	}
L129:
	;
	if v337 == int32(0) {
		goto L127
	} else {
		goto L130
	}
L130:
	;
	v349 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 8, 1))) = uint8(v349)
	v352 = v331 + int32(9)
	if v352&int32(3) == v349 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v385 = v339 - int32(1)
	v386 = v352
	goto L128
L132:
	;
	goto L133
L133:
	;
	v359 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 9, 1))) = uint8(v359)
	v362 = v331 + int32(10)
	if v362&int32(3) == v359 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v385 = v339 - int32(2)
	v386 = v362
	goto L128
L135:
	;
	goto L136
L136:
	;
	v369 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 10, 1))) = uint8(v369)
	v372 = v331 + int32(11)
	if v372&int32(3) == v369 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v385 = v339 - int32(3)
	v386 = v372
	goto L128
L138:
	;
	goto L139
L139:
	;
	v379 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 11, 1))) = uint8(v379)
	v385 = v339 - int32(4)
	v386 = v331 + int32(12)
	goto L128
L140:
	;
	v390 = v385 & int32(-4)
	if v390 != 0 {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	v396 = v385
	v397 = v386
	goto L142
L142:
	;
	if v396 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L143:
	;
	base.MemoryFill(m, v386, int32(0), v390)
	goto L145
L144:
	;
	goto L145
L145:
	;
	v396 = v385 & int32(3)
	v397 = v386 + v390
	goto L142
L146:
	;
	v405 = base.AtomicFence(m)
	goto L127
L147:
	;
	if v396 == int32(0) {
		goto L146
	} else {
		goto L148
	}
L148:
	;
	base.MemoryFill(m, v397, int32(0), v396)
	goto L146
L150:
	;
	goto L120
L151:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 4, 4)))
	if v425 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	goto L153
L153:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v518 != 0 {
		goto L184
	} else {
		goto L185
	}
L154:
	;
	F_wolfSSL_Free(m, v424)
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L13
	} else {
		goto L183
	}
L155:
	;
	if v425 != 0 {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 4, 4)))
	goto L154
L157:
	;
	v431 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 2, 2))))
	v433 = v431 << (uint(int32(2)) % 32)
	v434 = base.AtomicFence(m)
	v436 = v425 + int32(8)
	if v436&int32(3) == int32(0) {
		v479 = v433
		v480 = v436
		goto L161
	} else {
		goto L162
	}
L158:
	;
	goto L159
L159:
	;
	goto L156
L160:
	;
	v503 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 2))) = uint16(v503)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 8, 4))) = v503
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 4, 1))) = uint8(v503)
	goto L159
L161:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v479) {
		goto L173
	} else {
		goto L174
	}
L162:
	;
	if v431 == int32(0) {
		goto L160
	} else {
		goto L163
	}
L163:
	;
	v443 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 8, 1))) = uint8(v443)
	v446 = v425 + int32(9)
	if v446&int32(3) == v443 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v479 = v433 - int32(1)
	v480 = v446
	goto L161
L165:
	;
	goto L166
L166:
	;
	v453 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 9, 1))) = uint8(v453)
	v456 = v425 + int32(10)
	if v456&int32(3) == v453 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v479 = v433 - int32(2)
	v480 = v456
	goto L161
L168:
	;
	goto L169
L169:
	;
	v463 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 10, 1))) = uint8(v463)
	v466 = v425 + int32(11)
	if v466&int32(3) == v463 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v479 = v433 - int32(3)
	v480 = v466
	goto L161
L171:
	;
	goto L172
L172:
	;
	v473 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 11, 1))) = uint8(v473)
	v479 = v433 - int32(4)
	v480 = v425 + int32(12)
	goto L161
L173:
	;
	v484 = v479 & int32(-4)
	if v484 != 0 {
		goto L176
	} else {
		goto L177
	}
L174:
	;
	v490 = v479
	v491 = v480
	goto L175
L175:
	;
	if v490 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L176:
	;
	base.MemoryFill(m, v480, int32(0), v484)
	goto L178
L177:
	;
	goto L178
L178:
	;
	v490 = v479 & int32(3)
	v491 = v480 + v484
	goto L175
L179:
	;
	v499 = base.AtomicFence(m)
	goto L160
L180:
	;
	if v490 == int32(0) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	base.MemoryFill(m, v491, int32(0), v490)
	goto L179
L183:
	;
	goto L153
L184:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 4, 4)))
	if v519 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L185:
	;
	goto L186
L186:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v612 != 0 {
		goto L217
	} else {
		goto L218
	}
L187:
	;
	F_wolfSSL_Free(m, v518)
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L13
	} else {
		goto L216
	}
L188:
	;
	if v519 != 0 {
		goto L190
	} else {
		goto L191
	}
L189:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 4, 4)))
	goto L187
L190:
	;
	v525 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 2, 2))))
	v527 = v525 << (uint(int32(2)) % 32)
	v528 = base.AtomicFence(m)
	v530 = v519 + int32(8)
	if v530&int32(3) == int32(0) {
		v573 = v527
		v574 = v530
		goto L194
	} else {
		goto L195
	}
L191:
	;
	goto L192
L192:
	;
	goto L189
L193:
	;
	v597 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 2))) = uint16(v597)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 8, 4))) = v597
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 4, 1))) = uint8(v597)
	goto L192
L194:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v573) {
		goto L206
	} else {
		goto L207
	}
L195:
	;
	if v525 == int32(0) {
		goto L193
	} else {
		goto L196
	}
L196:
	;
	v537 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 8, 1))) = uint8(v537)
	v540 = v519 + int32(9)
	if v540&int32(3) == v537 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v573 = v527 - int32(1)
	v574 = v540
	goto L194
L198:
	;
	goto L199
L199:
	;
	v547 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 9, 1))) = uint8(v547)
	v550 = v519 + int32(10)
	if v550&int32(3) == v547 {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v573 = v527 - int32(2)
	v574 = v550
	goto L194
L201:
	;
	goto L202
L202:
	;
	v557 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 10, 1))) = uint8(v557)
	v560 = v519 + int32(11)
	if v560&int32(3) == v557 {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v573 = v527 - int32(3)
	v574 = v560
	goto L194
L204:
	;
	goto L205
L205:
	;
	v567 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 11, 1))) = uint8(v567)
	v573 = v527 - int32(4)
	v574 = v519 + int32(12)
	goto L194
L206:
	;
	v578 = v573 & int32(-4)
	if v578 != 0 {
		goto L209
	} else {
		goto L210
	}
L207:
	;
	v584 = v573
	v585 = v574
	goto L208
L208:
	;
	if v584 == int32(0) {
		goto L212
	} else {
		goto L213
	}
L209:
	;
	base.MemoryFill(m, v574, int32(0), v578)
	goto L211
L210:
	;
	goto L211
L211:
	;
	v584 = v573 & int32(3)
	v585 = v574 + v578
	goto L208
L212:
	;
	v593 = base.AtomicFence(m)
	goto L193
L213:
	;
	if v584 == int32(0) {
		goto L212
	} else {
		goto L214
	}
L214:
	;
	base.MemoryFill(m, v585, int32(0), v584)
	goto L212
L216:
	;
	goto L186
L217:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 4, 4)))
	F_wolfSSL_Free(m, v612)
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L13
	} else {
		goto L220
	}
L218:
	;
	goto L219
L219:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v616 != 0 {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	goto L219
L221:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 4, 4)))
	F_wolfSSL_Free(m, v616)
	mBase = m.M
	v619 = m.ExcPending
	if v619 != 0 {
		goto L13
	} else {
		goto L224
	}
L222:
	;
	goto L223
L223:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v620 == int32(0) {
		goto L225
	} else {
		goto L226
	}
L224:
	;
	goto L223
L225:
	;
	v634 = base.AtomicFence(m)
	v635 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v635
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
	v639, v639__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(32), v639, v639__h)
	base.Simd_p_v128_store(m, l0, int32(16), v639, v639__h)
	base.Simd_p_v128_store(m, l0, v635, v639, v639__h)
	v648 = base.AtomicFence(m)
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v650 = m.ExcPending
	if v650 != 0 {
		goto L13
	} else {
		goto L233
	}
L226:
	;
	v623 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 8, 1))))
	if v623&int32(1) == int32(0) {
		goto L225
	} else {
		goto L227
	}
L227:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 4, 4)))
	if v628 != 0 {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	F_wolfSSL_Free(m, v628)
	mBase = m.M
	v630 = m.ExcPending
	if v630 != 0 {
		goto L13
	} else {
		goto L231
	}
L229:
	;
	goto L230
L230:
	;
	F_wolfSSL_Free(m, v620)
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L13
	} else {
		goto L232
	}
L231:
	;
	goto L230
L232:
	;
	goto L225
L233:
	;
	goto L1
}
func F_wolfSSL_RSA_print(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v269 int32
	_ = v269
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v333 int32
	_ = v333
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v493 int32
	_ = v493
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v547 int32
	_ = v547
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v616 int32
	_ = v616
	var v627 int32
	_ = v627
	var v638 int32
	_ = v638
	var v660 int32
	_ = v660
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v817 int32
	_ = v817
	var v822 int32
	_ = v822
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v839 int32
	_ = v839
	var v841 int32
	_ = v841
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v949 int32
	_ = v949
	var v970 int32
	_ = v970
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v982 int32
	_ = v982
	var v1002 int32
	_ = v1002
	var v1007 int32
	_ = v1007
	var v1036 int32
	_ = v1036
	v24 = m.G0
	v26 = v24 - int32(288)
	m.G0 = v26
	v28 = int32(-1)
	if l0 == int32(0) {
		v1036 = v28
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v26 + int32(288)
	return v1036
L2:
	;
	if l1 == int32(0) {
		v1036 = v28
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if int32(48) < l2 {
		v1036 = v28
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v35 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if l2 <= int32(0) {
		goto L31
	} else {
		goto L32
	}
L6:
	;
	v1036 = int32(0)
	goto L1
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if v38 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v38 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if int32(0) < v99 {
		goto L5
	} else {
		goto L30
	}
L10:
	;
	v99 = int32(0)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	if v48 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v99 = int32(0)
	goto L9
L14:
	;
	goto L15
L15:
	;
	v61 = v48<<(uint(int32(2))%32) + v38 + int32(4)
	v63 = v48 << (uint(int32(5)) % 32)
	v64 = v48 + int32(1)
	goto L17
L16:
	;
	if base.Ui32(v65) <= base.Ui32(int32(65535)) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v65 != 0 {
		goto L16
	} else {
		goto L19
	}
L18:
	;
	v99 = int32(0)
	goto L9
L19:
	;
	v71 = v64 - int32(1)
	if int32(2) <= v71 {
		v61 = v61 - int32(4)
		v63 = v63 - int32(32)
		v64 = v71
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v99 = v63 - base.I32_clz(v65)
	goto L9
L22:
	;
	goto L23
L23:
	;
	if int32(0) <= v65 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v82 = v65
	v83 = v63
	goto L27
L25:
	;
	v93 = v63
	goto L26
L26:
	;
	v99 = v93
	goto L9
L27:
	;
	v85 = int32(1)
	v86 = v83 - v85
	v88 = v82 << (uint(v85) % 32)
	if int32(0) <= v88 {
		v82 = v88
		v83 = v86
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v93 = v86
	goto L26
L29:
	;
	goto L28
L30:
	;
	goto L6
L31:
	;
	v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4120, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 148, 4))) = v99
	if v135 != 0 {
		goto L43
	} else {
		goto L44
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 164, 4))) = int32(8929410)
	v109 = int32(47)
	if base.Ui32(v109) <= base.Ui32(l2) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v112 = v109
	goto L35
L34:
	;
	v112 = l2
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4))) = v112
	v120 = F_snprintf(m, v26+int32(176), int32(48), int32(8505376), v26+int32(160))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	return int32(0)
L37:
	;
	if base.Ui32(int32(48)) <= base.Ui32(v120) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v1036 = int32(0)
	goto L1
L39:
	;
	goto L40
L40:
	;
	v129 = F_wolfSSL_BIO_write(m, l0, v26+int32(176), v120)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L36
	} else {
		goto L41
	}
L41:
	;
	if int32(0) < v129 {
		goto L31
	} else {
		goto L42
	}
L42:
	;
	v1036 = int32(0)
	goto L1
L43:
	;
	v139 = int32(8417005)
	goto L45
L44:
	;
	v139 = int32(8417017)
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 144, 4))) = v139
	v147 = F_snprintf(m, v26+int32(176), int32(48), int32(8949588), v26+int32(144))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L36
	} else {
		goto L46
	}
L46:
	;
	if int32(48) <= v147 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v1036 = int32(0)
	goto L1
L48:
	;
	goto L49
L49:
	;
	v154 = F_wolfSSL_BIO_write(m, l0, v26+int32(176), v147)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L36
	} else {
		goto L50
	}
L50:
	;
	if v154 <= int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v1036 = int32(0)
	goto L1
L52:
	;
	goto L53
L53:
	;
	v159 = int32(49)
	if base.Ui32(v159) <= base.Ui32(l2) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v162 = v159
	goto L56
L55:
	;
	v162 = l2
	goto L56
L56:
	;
	v163 = int32(48)
	if base.Ui32(v163) <= base.Ui32(l2) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v166 = v163
	goto L59
L58:
	;
	v166 = l2
	goto L59
L59:
	;
	v168 = v41 + int32(2060)
	v181 = int32(0)
	v182 = base.B2i32(l2 <= v181)
	v185 = v181
	goto L60
L60:
	;
	switch v185 - int32(1) {
	case 0:
		goto L65
	case 1:
		goto L64
	case 2:
		goto L70
	case 3:
		goto L69
	case 4:
		goto L68
	case 5:
		goto L67
	case 6:
		goto L66
	default:
		v317 = v41
		goto L63
	}
L61:
	;
	v1036 = v1007
	goto L1
L62:
	;
	if v1007 == int32(0) {
		v1036 = v1007
		goto L1
	} else {
		goto L252
	}
L63:
	;
	v318 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 2))))
	if v318 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L64:
	;
	v317 = v41 + int32(4120)
	goto L63
L65:
	;
	v209 = int32(0)
	if v168 == v209 {
		goto L72
	} else {
		goto L73
	}
L66:
	;
	v317 = v41 + int32(14420)
	goto L63
L67:
	;
	v317 = v41 + int32(12360)
	goto L63
L68:
	;
	v317 = v41 + int32(10300)
	goto L63
L69:
	;
	v317 = v41 + int32(8240)
	goto L63
L70:
	;
	v317 = v41 + int32(6180)
	goto L63
L71:
	;
	if base.Ui32(int32(5)) <= base.Ui32(v269) {
		goto L91
	} else {
		goto L92
	}
L72:
	;
	v269 = int32(0)
	goto L71
L73:
	;
	goto L74
L74:
	;
	v215 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 2))))
	if v215 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v269 = (v259 + int32(7)) >> (uint(int32(3)) % 32)
	goto L71
L76:
	;
	v259 = v209
	goto L75
L77:
	;
	goto L78
L78:
	;
	v227 = v215<<(uint(int32(2))%32) + v168 + int32(4)
	v229 = v215 << (uint(int32(5)) % 32)
	v230 = v215 + int32(1)
	goto L80
L79:
	;
	if base.Ui32(v231) <= base.Ui32(int32(65535)) {
		goto L84
	} else {
		goto L85
	}
L80:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	if v231 != 0 {
		goto L79
	} else {
		goto L82
	}
L81:
	;
	v259 = int32(0)
	goto L75
L82:
	;
	v237 = v230 - int32(1)
	if int32(2) <= v237 {
		v227 = v227 - int32(4)
		v229 = v229 - int32(32)
		v230 = v237
		goto L80
	} else {
		goto L83
	}
L83:
	;
	goto L81
L84:
	;
	v259 = v229 - base.I32_clz(v231)
	goto L75
L85:
	;
	goto L86
L86:
	;
	if v231 < int32(0) {
		v259 = v229
		goto L75
	} else {
		goto L87
	}
L87:
	;
	v248 = v231
	v249 = v229
	goto L88
L88:
	;
	v251 = int32(1)
	v252 = v249 - v251
	v254 = v248 << (uint(v251) % 32)
	if int32(0) <= v254 {
		v248 = v254
		v249 = v252
		goto L88
	} else {
		goto L90
	}
L89:
	;
	v259 = v252
	goto L75
L90:
	;
	goto L89
L91:
	;
	v1007 = int32(0)
	goto L62
L92:
	;
	goto L93
L93:
	;
	if l2 <= v181 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2068, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 120, 4))) = v295
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 116, 4))) = v295
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 4))) = int32(8806705)
	v306 = F_snprintf(m, v26+int32(224), int32(49), int32(8949408), v26+int32(112))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L36
	} else {
		goto L102
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4))) = v166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4))) = int32(8929410)
	v282 = F_snprintf(m, v26+int32(224), int32(49), int32(8505376), v26+int32(128))
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L36
	} else {
		goto L96
	}
L96:
	;
	if base.Ui32(int32(49)) <= base.Ui32(v282) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v1007 = int32(0)
	goto L62
L98:
	;
	goto L99
L99:
	;
	v289 = F_wolfSSL_BIO_write(m, l0, v26+int32(224), v282)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L36
	} else {
		goto L100
	}
L100:
	;
	if int32(0) < v289 {
		goto L94
	} else {
		goto L101
	}
L101:
	;
	v1007 = int32(0)
	goto L62
L102:
	;
	if int32(49) <= v306 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v1007 = int32(0)
	goto L62
L104:
	;
	goto L105
L105:
	;
	v313 = F_wolfSSL_BIO_write(m, l0, v26+int32(224), v306)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L36
	} else {
		goto L106
	}
L106:
	;
	v1007 = base.B2i32(int32(0) < v313)
	goto L62
L107:
	;
	v1007 = int32(1)
	goto L62
L108:
	;
	goto L109
L109:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185<<(uint(int32(2))%32)+int32(18524880))), 0, 4)))
	v327 = int32(0)
	if v317 == v327 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	if v387 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L111:
	;
	v387 = int32(0)
	goto L110
L112:
	;
	goto L113
L113:
	;
	v333 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 2))))
	if v333 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	v387 = (v377 + int32(7)) >> (uint(int32(3)) % 32)
	goto L110
L115:
	;
	v377 = v327
	goto L114
L116:
	;
	goto L117
L117:
	;
	v345 = v333<<(uint(int32(2))%32) + v317 + int32(4)
	v347 = v333 << (uint(int32(5)) % 32)
	v348 = v333 + int32(1)
	goto L119
L118:
	;
	if base.Ui32(v349) <= base.Ui32(int32(65535)) {
		goto L123
	} else {
		goto L124
	}
L119:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	if v349 != 0 {
		goto L118
	} else {
		goto L121
	}
L120:
	;
	v377 = int32(0)
	goto L114
L121:
	;
	v355 = v348 - int32(1)
	if int32(2) <= v355 {
		v345 = v345 - int32(4)
		v347 = v347 - int32(32)
		v348 = v355
		goto L119
	} else {
		goto L122
	}
L122:
	;
	goto L120
L123:
	;
	v377 = v347 - base.I32_clz(v349)
	goto L114
L124:
	;
	goto L125
L125:
	;
	if v349 < int32(0) {
		v377 = v347
		goto L114
	} else {
		goto L126
	}
L126:
	;
	v366 = v349
	v367 = v347
	goto L127
L127:
	;
	v369 = int32(1)
	v370 = v367 - v369
	v372 = v366 << (uint(v369) % 32)
	if int32(0) <= v372 {
		v366 = v372
		v367 = v370
		goto L127
	} else {
		goto L129
	}
L128:
	;
	v377 = v370
	goto L114
L129:
	;
	goto L128
L130:
	;
	v1007 = int32(0)
	goto L62
L131:
	;
	goto L132
L132:
	;
	v391 = F_wolfSSL_Malloc(m, v387)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L36
	} else {
		goto L133
	}
L133:
	;
	if v391 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v1007 = int32(0)
	goto L62
L135:
	;
	goto L136
L136:
	;
	v396 = int32(0)
	v409 = int32(-98)
	if v317 == v396 {
		v638 = v409
		goto L139
	} else {
		goto L140
	}
L137:
	;
	F_wolfSSL_Free(m, v391)
	mBase = m.M
	v1002 = m.ExcPending
	if v1002 != 0 {
		goto L36
	} else {
		goto L251
	}
L138:
	;
	if v660 < int32(0) {
		v982 = v396
		goto L137
	} else {
		goto L186
	}
L139:
	;
	v660 = v638
	goto L138
L140:
	;
	v412 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 2))))
	if v412 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	if v391 == int32(0) {
		v638 = v409
		goto L139
	} else {
		goto L157
	}
L142:
	;
	v476 = v396
	goto L141
L143:
	;
	goto L144
L144:
	;
	v426 = v412 << (uint(int32(5)) % 32)
	v427 = v412 + int32(1)
	v428 = v412<<(uint(int32(2))%32) + v317 + int32(4)
	goto L146
L145:
	;
	if base.Ui32(v438) <= base.Ui32(int32(65535)) {
		goto L150
	} else {
		goto L151
	}
L146:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4)))
	if v438 != 0 {
		goto L145
	} else {
		goto L148
	}
L147:
	;
	v476 = int32(0)
	goto L141
L148:
	;
	v444 = v427 - int32(1)
	if int32(2) <= v444 {
		v426 = v426 - int32(32)
		v427 = v444
		v428 = v428 - int32(4)
		goto L146
	} else {
		goto L149
	}
L149:
	;
	goto L147
L150:
	;
	v476 = v426 - base.I32_clz(v438)
	goto L141
L151:
	;
	goto L152
L152:
	;
	if v438 < int32(0) {
		v476 = v426
		goto L141
	} else {
		goto L153
	}
L153:
	;
	v456 = v426
	v459 = v438
	goto L154
L154:
	;
	v468 = int32(1)
	v469 = v456 - v468
	v471 = v459 << (uint(v468) % 32)
	if int32(0) <= v471 {
		v456 = v469
		v459 = v471
		goto L154
	} else {
		goto L156
	}
L155:
	;
	v476 = v469
	goto L141
L156:
	;
	goto L155
L157:
	;
	v493 = (v476 + int32(7)) >> (uint(int32(3)) % 32)
	if v493 < int32(0) {
		v638 = v409
		goto L139
	} else {
		goto L158
	}
L158:
	;
	if v493 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	v627 = int32(0)
	if v616 == v627 {
		v638 = v627
		goto L139
	} else {
		goto L185
	}
L160:
	;
	if v493 != 0 {
		v616 = v493
		goto L159
	} else {
		goto L184
	}
L161:
	;
	if v412 == int32(0) {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391+v493-int32(1))), 0, 1))) = uint8(v504)
	v507 = int32(base.Ui32(v504) >> (uint(int32(8)) % 32))
	v508 = int32(2)
	v511 = int32(base.Ui32(v493+v508) >> (uint(v508) % 32))
	if v511 != 0 {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	v603 = int32(-98)
	if v593 != 0 {
		goto L178
	} else {
		goto L179
	}
L164:
	;
	v520 = int32(0)
	v524 = v520
	v526 = v507
	v527 = v504
	v528 = v520
	v530 = int32(-1)
	v531 = v391 - int32(5)
	goto L167
L165:
	;
	v579 = v507
	goto L166
L166:
	;
	v593 = v579
	v595 = v511
	goto L163
L167:
	;
	v536 = v493 + v531
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+int32(3))), 0, 1))) = uint8(v526)
	v541 = int32(base.Ui32(v527) >> (uint(int32(16)) % 32))
	if v524 == v493-int32(2) {
		v593 = v541
		v595 = v528
		goto L163
	} else {
		goto L169
	}
L168:
	;
	v579 = v573
	goto L166
L169:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+int32(2))), 0, 1))) = uint8(v541)
	v547 = int32(base.Ui32(v527) >> (uint(int32(24)) % 32))
	if base.Ui32(v493+v530) < base.Ui32(int32(3)) {
		v593 = v547
		v595 = v528
		goto L163
	} else {
		goto L170
	}
L170:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+int32(1))), 0, 1))) = uint8(v547)
	if v524 == v493-int32(4) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v593 = int32(0)
	v595 = v528
	goto L163
L172:
	;
	goto L173
L173:
	;
	v557 = v528 + int32(1)
	v558 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 2))))
	if base.Ui32(v558) <= base.Ui32(v557) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v616 = v493 - v524 - int32(4)
	goto L159
L175:
	;
	goto L176
L176:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524+(v317+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 1))) = uint8(v564)
	v566 = int32(4)
	v573 = int32(base.Ui32(v564) >> (uint(int32(8)) % 32))
	if v557 != v511 {
		v524 = v524 + v566
		v526 = v573
		v527 = v564
		v528 = v557
		v530 = v530 - v566
		v531 = v531 - v566
		goto L167
	} else {
		goto L177
	}
L177:
	;
	goto L168
L178:
	;
	v606 = v603
	goto L180
L179:
	;
	v606 = int32(0)
	goto L180
L180:
	;
	v607 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 2))))
	if base.Ui32(v595) < base.Ui32(v607-int32(1)) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v611 = v603
	goto L183
L182:
	;
	v611 = v606
	goto L183
L183:
	;
	v660 = v611
	goto L138
L184:
	;
	v660 = int32(0)
	goto L138
L185:
	;
	base.MemoryFill(m, v391, int32(0), v616)
	v638 = v627
	goto L139
L186:
	;
	if v182 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 100, 4))) = int32(8929410)
	v674 = F_snprintf(m, v26+int32(224), int32(50), int32(8505376), v26+int32(96))
	mBase = m.M
	v675 = m.ExcPending
	if v675 != 0 {
		goto L36
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 80, 4))) = v326
	v692 = F_snprintf(m, v26+int32(224), int32(50), int32(8934758), v26+int32(80))
	mBase = m.M
	v693 = m.ExcPending
	if v693 != 0 {
		goto L36
	} else {
		goto L194
	}
L190:
	;
	if base.Ui32(int32(50)) <= base.Ui32(v674) {
		v982 = v396
		goto L137
	} else {
		goto L191
	}
L191:
	;
	v680 = F_wolfSSL_BIO_write(m, l0, v26+int32(224), v674)
	mBase = m.M
	v681 = m.ExcPending
	if v681 != 0 {
		goto L36
	} else {
		goto L192
	}
L192:
	;
	if v680 <= int32(0) {
		v982 = v396
		goto L137
	} else {
		goto L193
	}
L193:
	;
	goto L189
L194:
	;
	if int32(50) <= v692 {
		v982 = v396
		goto L137
	} else {
		goto L195
	}
L195:
	;
	v698 = F_wolfSSL_BIO_write(m, l0, v26+int32(224), v692)
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L36
	} else {
		goto L196
	}
L196:
	;
	if v698 <= int32(0) {
		v982 = v396
		goto L137
	} else {
		goto L197
	}
L197:
	;
	if v182 == int32(0) {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 4))) = int32(8929410)
	v713 = F_snprintf(m, v26+int32(224), int32(50), int32(8505376), v26-int32(-64))
	mBase = m.M
	v714 = m.ExcPending
	if v714 != 0 {
		goto L36
	} else {
		goto L201
	}
L199:
	;
	goto L200
L200:
	;
	v726 = int32(0)
	if v317 == v726 {
		v749 = v726
		goto L206
	} else {
		goto L207
	}
L201:
	;
	if base.Ui32(int32(50)) <= base.Ui32(v713) {
		v982 = v396
		goto L137
	} else {
		goto L202
	}
L202:
	;
	v719 = F_wolfSSL_BIO_write(m, l0, v26+int32(224), v713)
	mBase = m.M
	v720 = m.ExcPending
	if v720 != 0 {
		goto L36
	} else {
		goto L203
	}
L203:
	;
	if v719 <= int32(0) {
		v982 = v396
		goto L137
	} else {
		goto L204
	}
L204:
	;
	goto L200
L205:
	;
	if v749 != 0 {
		goto L212
	} else {
		goto L213
	}
L206:
	;
	goto L205
L207:
	;
	v730 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 2))))
	if v730 == int32(0) {
		v749 = v726
		goto L206
	} else {
		goto L208
	}
L208:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317+v730<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v739 = v738
	goto L209
L209:
	;
	if base.Ui32(int32(255)) < base.Ui32(v739) {
		v739 = int32(base.Ui32(v739) >> (uint(int32(8)) % 32))
		goto L209
	} else {
		goto L211
	}
L210:
	;
	v749 = int32(base.Ui32(v739) >> (uint(int32(7)) % 32))
	goto L206
L211:
	;
	goto L210
L212:
	;
	v751 = int32(8807331)
	goto L214
L213:
	;
	v751 = int32(8951523)
	goto L214
L214:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = v751
	v759 = F_snprintf(m, v26+int32(224), int32(50), int32(8518738), v26+int32(48))
	mBase = m.M
	v760 = m.ExcPending
	if v760 != 0 {
		goto L36
	} else {
		goto L215
	}
L215:
	;
	if int32(50) <= v759 {
		v982 = v396
		goto L137
	} else {
		goto L216
	}
L216:
	;
	if int32(0) < v387 {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	if l2 <= int32(0) {
		goto L221
	} else {
		goto L222
	}
L218:
	;
	v949 = v759
	goto L219
L219:
	;
	v970 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v949+int32(223))), 0, 1))) = uint8(v970)
	v974 = F_wolfSSL_BIO_write(m, l0, v26+int32(224), v949)
	mBase = m.M
	v975 = m.ExcPending
	if v975 != 0 {
		goto L36
	} else {
		goto L250
	}
L220:
	;
	if v925 == int32(0) {
		v982 = v396
		goto L137
	} else {
		goto L249
	}
L221:
	;
	v773 = v759
	v775 = int32(0)
	goto L224
L222:
	;
	goto L223
L223:
	;
	v839 = v759
	v841 = int32(0)
	goto L234
L224:
	;
	v792 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775+v391)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4))) = v792
	v796 = v26 + int32(224) + v773
	v798 = int32(50) - v773
	v802 = F_snprintf(m, v796, v798, int32(8806534), v26+int32(32))
	mBase = m.M
	v803 = m.ExcPending
	if v803 != 0 {
		goto L36
	} else {
		goto L227
	}
L225:
	;
	v924 = v829
	v925 = v827
	goto L220
L226:
	;
	if v827 == int32(0) {
		v924 = v829
		v925 = v827
		goto L220
	} else {
		goto L232
	}
L227:
	;
	if v798 <= v802 {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v805 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 1))) = uint8(v805)
	v811 = F_wolfSSL_BIO_write(m, l0, v26+int32(224), v773+int32(1))
	mBase = m.M
	v812 = m.ExcPending
	if v812 != 0 {
		goto L36
	} else {
		goto L231
	}
L229:
	;
	goto L230
L230:
	;
	v822 = int32(1)
	v827 = v822
	v828 = v775 + v822
	v829 = v773 + v802
	goto L226
L231:
	;
	v814 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8929338, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 228, 1))) = uint8(v814)
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8929334, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 4))) = v817
	v827 = base.B2i32(int32(0) < v811)
	v828 = v775
	v829 = int32(4)
	goto L226
L232:
	;
	if v828 < v387 {
		v773 = v829
		v775 = v828
		goto L224
	} else {
		goto L233
	}
L233:
	;
	goto L225
L234:
	;
	v858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841+v391)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = v858
	v862 = v26 + int32(224) + v839
	v864 = int32(50) - v839
	v868 = F_snprintf(m, v862, v864, int32(8806534), v26+int32(16))
	mBase = m.M
	v869 = m.ExcPending
	if v869 != 0 {
		goto L36
	} else {
		goto L237
	}
L235:
	;
	v924 = v915
	v925 = v913
	goto L220
L236:
	;
	if v913 == int32(0) {
		v924 = v915
		v925 = v913
		goto L220
	} else {
		goto L247
	}
L237:
	;
	if v864 <= v868 {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v871 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 0, 1))) = uint8(v871)
	v873 = int32(0)
	v878 = F_wolfSSL_BIO_write(m, l0, v26+int32(224), v839+int32(1))
	mBase = m.M
	v879 = m.ExcPending
	if v879 != 0 {
		goto L36
	} else {
		goto L242
	}
L239:
	;
	goto L240
L240:
	;
	v908 = int32(1)
	v913 = v908
	v914 = v841 + v908
	v915 = v839 + v868
	goto L236
L241:
	;
	v902 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8929338, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 228, 1))) = uint8(v902)
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8929334, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 4))) = v905
	v913 = v900
	v914 = v841
	v915 = int32(4)
	goto L236
L242:
	;
	if v878 <= int32(0) {
		v900 = v873
		goto L241
	} else {
		goto L243
	}
L243:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = int32(8929410)
	v889 = F_snprintf(m, v26+int32(224), int32(50), int32(8505376), v26)
	mBase = m.M
	v890 = m.ExcPending
	if v890 != 0 {
		goto L36
	} else {
		goto L244
	}
L244:
	;
	if base.Ui32(int32(50)) <= base.Ui32(v889) {
		v900 = v873
		goto L241
	} else {
		goto L245
	}
L245:
	;
	v895 = F_wolfSSL_BIO_write(m, l0, v26+int32(224), v889)
	mBase = m.M
	v896 = m.ExcPending
	if v896 != 0 {
		goto L36
	} else {
		goto L246
	}
L246:
	;
	v900 = base.B2i32(int32(0) < v895)
	goto L241
L247:
	;
	if v914 < v387 {
		v839 = v915
		v841 = v914
		goto L234
	} else {
		goto L248
	}
L248:
	;
	goto L235
L249:
	;
	v949 = v924
	goto L219
L250:
	;
	v982 = base.B2i32(int32(0) < v974)
	goto L137
L251:
	;
	v1007 = v982
	goto L62
L252:
	;
	if base.Ui32(v185) < base.Ui32(int32(7)) {
		v185 = v185 + int32(1)
		goto L60
	} else {
		goto L253
	}
L253:
	;
	goto L61
}
func F_wolfSSL_RSA_set_method(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = l1
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v4
	} else {
	}
	return int32(1)
}
func F_wolfSSL_RSA_sign_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v8 = int32(0)
	if base.Ui32(int32(1)) < base.Ui32(l6) {
		v25 = v8
		return v25
	} else {
		if l4 == int32(0) {
			if l6 == int32(0) {
				v25 = v8
				return v25
			} else {
				return int32(0)
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1024)
			v21 = F_wolfSSL_RSA_sign_mgf(m, l0, l1, l2, l3, l4, l5, l6, int32(0), l0, int32(-1))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = v21
				return v25
			}
		}
	}
}

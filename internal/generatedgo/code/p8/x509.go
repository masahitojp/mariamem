package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_X509StoreLoadCertBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	v5 = int32(0)
	if l0 == v5 {
		v125 = v5
		return v125
	} else {
		if l1 == int32(0) {
			v125 = v5
			return v125
		} else {
			v12 = int32(0)
			v15 = F_loadX509orX509REQFromBuffer(m, l1, l2, l3, v12, v12, v12)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				if v15 == int32(0) {
					v125 = v5
					return v125
				} else {
					v22 = F_wolfSSL_X509_STORE_add_cert(m, l0, v15)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						if v22 != int32(1) {
							v99 = int32(0)
							v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 1))))
							if v105 == int32(0) {
								v125 = v99
								return v125
							} else {
								v110 = int32(1)
								v112 = base.AtomicRmwSub32(m, v15+int32(164), int32(0), v110)
								if v112 != v110 {
									v125 = v99
									return v125
								} else {
									F_FreeX509(m, v15)
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_Free(m, v15)
										mBase = m.M
										v118 = m.ExcPending
										if v118 != 0 {
											return int32(0)
										} else {
											v125 = v99
											return v125
										}
									}
								}
							}
						} else {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
							if v27 == int32(0) {
								v99 = int32(1)
								v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 1))))
								if v105 == int32(0) {
									v125 = v99
									return v125
								} else {
									v110 = int32(1)
									v112 = base.AtomicRmwSub32(m, v15+int32(164), int32(0), v110)
									if v112 != v110 {
										v125 = v99
										return v125
									} else {
										F_FreeX509(m, v15)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v15)
											mBase = m.M
											v118 = m.ExcPending
											if v118 != 0 {
												return int32(0)
											} else {
												v125 = v99
												return v125
											}
										}
									}
								}
							} else {
								v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
								if v30 == int32(0) {
									v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
									if v33 == int32(5) {
										v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 8))) = v36
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v15
									}
									v39 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v39
									return v39
								} else {
									v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
									v46 = F_wolfSSL_Malloc(m, int32(24))
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return int32(0)
									} else {
										if v46 == int32(0) {
											v99 = int32(0)
											v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 1))))
											if v105 == int32(0) {
												v125 = v99
												return v125
											} else {
												v110 = int32(1)
												v112 = base.AtomicRmwSub32(m, v15+int32(164), int32(0), v110)
												if v112 != v110 {
													v125 = v99
													return v125
												} else {
													F_FreeX509(m, v15)
													mBase = m.M
													v116 = m.ExcPending
													if v116 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v15)
														mBase = m.M
														v118 = m.ExcPending
														if v118 != 0 {
															return int32(0)
														} else {
															v125 = v99
															return v125
														}
													}
												}
											}
										} else {
											v50, v50__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v46, int32(0), v50, v50__h)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 8))) = int64(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = v43
											v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
											v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = v57
											if v57 == int32(5) {
												v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 8))) = v61
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v15
											}
											v64 = int32(1)
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v65 + v64
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
											if v69 == int32(0) {
												v83 = v56
												v84 = v27
											} else {
												v72 = v56
												v75 = v69
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v72
													v81 = v72 - int32(1)
													v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 4)))
													if v82 != 0 {
														v72 = v81
														v75 = v82
														continue
													} else {
														break
													}
													break
												}
												v83 = v81
												v84 = v75
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v83
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = v91
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 4))) = v46
											v94 = int32(0)
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
											if v94 < v95 {
												v125 = v64
												return v125
											} else {
												v99 = v94
												v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 1))))
												if v105 == int32(0) {
													v125 = v99
													return v125
												} else {
													v110 = int32(1)
													v112 = base.AtomicRmwSub32(m, v15+int32(164), int32(0), v110)
													if v112 != v110 {
														v125 = v99
														return v125
													} else {
														F_FreeX509(m, v15)
														mBase = m.M
														v116 = m.ExcPending
														if v116 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_Free(m, v15)
															mBase = m.M
															v118 = m.ExcPending
															if v118 != 0 {
																return int32(0)
															} else {
																v125 = v99
																return v125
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
	}
}
func F_X509VerifyCertSetupRetry(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int64
	_ = v157
	var v159 int32
	_ = v159
	var v160, v160__h uint64
	_, _ = v160, v160__h
	var v168 int32
	_ = v168
	var __phi168 int32
	_ = __phi168
	var v169 int32
	_ = v169
	var __phi169 int32
	_ = __phi169
	var v172 int32
	_ = v172
	var __phi172 int32
	_ = __phi172
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int64
	_ = v245
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256, v256__h uint64
	_, _ = v256, v256__h
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int64
	_ = v267
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v348 int32
	_ = v348
	var __phi348 int32
	_ = __phi348
	var v349 int32
	_ = v349
	var __phi349 int32
	_ = __phi349
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v400 int32
	_ = v400
	var v408 int32
	_ = v408
	v6 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(32)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v19 == v6 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l1 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v22 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 152, 4)))
	if v25 == int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 176, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 336, 4)))
	if v30 == int32(20) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v48 != 0 {
		goto L1
	} else {
		goto L12
	}
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v35
	v37 = int32(0)
	base.Simd_p_fx0(m, v29, v17)
	v48 = v37
	goto L5
L7:
	;
	goto L8
L8:
	;
	goto L9
L9:
	;
	v45 = F_wc_ShaHash(m, v29, v30, v17)
	mBase = m.M
	goto L11
L11:
	;
	v48 = v45
	goto L5
L12:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v51 = F_RemoveCA(m, v49, v17, int32(3))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return
L14:
	;
	goto L1
L15:
	;
	v330 = int32(0)
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v331 == v330 {
		v400 = v330
		goto L82
	} else {
		goto L83
	}
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v56 == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v59 <= int32(0) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v71 = v6
	v72 = int32(2)
	goto L19
L19:
	;
	if v71 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L15
L21:
	;
	v83 = v71
	v84 = l1
	goto L24
L22:
	;
	v109 = l1
	v110 = int32(0)
	goto L23
L23:
	;
	v117 = int32(0)
	if v109 == v117 {
		v121 = v117
		goto L29
	} else {
		goto L30
	}
L24:
	;
	v93 = v83 - int32(1)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 4)))
	if v94 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v109 = v94
	v110 = base.B2i32(v93 != int32(0))
	goto L23
L26:
	;
	goto L25
L27:
	;
	if base.Ui32(int32(1)) < base.Ui32(v83) {
		v83 = v93
		v84 = v94
		goto L24
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	if v121 == v56 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	if v110 != 0 {
		v121 = v117
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	v121 = v120
	goto L29
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v59 - int32(1)
	if v71 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L33:
	;
	goto L34
L34:
	;
	v311 = int32(1)
	v314 = v71 + v311
	if v314 != v59 {
		v71 = v314
		v72 = v72 - v311
		goto L19
	} else {
		goto L81
	}
L35:
	;
	if v229 == int32(0) {
		goto L15
	} else {
		goto L61
	}
L36:
	;
	F_wolfSSL_Free(m, v212)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L13
	} else {
		goto L60
	}
L37:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 16, 4))) = v200
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 20, 4)))
	if v203 == int32(5) {
		v212 = v191
		v213 = int32(0)
		goto L36
	} else {
		goto L59
	}
L38:
	;
	__phi168 = v133
	__phi169 = v128
	__phi172 = v72
	v168 = __phi168
	v169 = __phi169
	v172 = __phi172
	goto L53
L39:
	;
	v143 = int32(0)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v144 == int32(5) {
		v153 = v143
		goto L49
	} else {
		goto L50
	}
L40:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v128 == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	if v71 == int32(1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v187 = l1
	v191 = v128
	goto L37
L43:
	;
	goto L44
L44:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4)))
	if v133 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v187 = l1
	v191 = v128
	goto L37
L46:
	;
	goto L47
L47:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v136 - int32(1)
	if v71 != int32(2) {
		goto L38
	} else {
		goto L48
	}
L48:
	;
	v187 = v128
	v191 = v133
	goto L37
L49:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v154 == int32(0) {
		v229 = v153
		goto L35
	} else {
		goto L52
	}
L50:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v147 == int32(0) {
		v153 = v143
		goto L49
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
	v153 = v147
	goto L49
L52:
	;
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v157
	v159 = int32(0)
	base.Simd_p_fx0(m, v154, l1)
	v212 = v154
	v213 = v153
	goto L36
L53:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16, 4)))
	if v177 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v187 = v168
	v191 = v177
	goto L37
L55:
	;
	v187 = v169
	v191 = v168
	goto L37
L56:
	;
	goto L57
L57:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v181 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v180 - v181
	v185 = v172 + v181
	if v185 != 0 {
		__phi168 = v177
		__phi169 = v168
		__phi172 = v185
		v168 = __phi168
		v169 = __phi169
		v172 = __phi172
		goto L53
	} else {
		goto L58
	}
L58:
	;
	goto L54
L59:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
	v212 = v191
	v213 = v206
	goto L36
L60:
	;
	v229 = v213
	goto L35
L61:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v239 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	if v242 == int32(5) {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	goto L64
L64:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v252 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L13
	} else {
		goto L69
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1)
	goto L15
L66:
	;
	v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 8))) = v245
	goto L65
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v229
	goto L65
L69:
	;
	if v252 == int32(0) {
		goto L15
	} else {
		goto L70
	}
L70:
	;
	v256, v256__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v252, int32(0), v256, v256__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 12, 4))) = v250
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 20, 4))) = v263
	if v263 == int32(5) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v270 + int32(1)
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v274 != 0 {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 4, 8))) = v267
	goto L71
L73:
	;
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 4, 4))) = v229
	goto L71
L75:
	;
	v280 = v262
	v281 = v274
	goto L78
L76:
	;
	v295 = l2
	v298 = v262
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = v298
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 16, 4))) = v308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 16, 4))) = v252
	goto L15
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4))) = v280
	v291 = v280 - int32(1)
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 16, 4)))
	if v292 != 0 {
		v280 = v291
		v281 = v292
		goto L78
	} else {
		goto L80
	}
L79:
	;
	v295 = v281
	v298 = v291
	goto L77
L80:
	;
	goto L79
L81:
	;
	goto L20
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v400
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v408 < l4 {
		goto L100
	} else {
		goto L101
	}
L83:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	if v334 == int32(0) {
		v400 = v330
		goto L82
	} else {
		goto L84
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = v334 - int32(1)
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 16, 4)))
	if v340 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 16, 4)))
	if v341 != 0 {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	goto L87
L87:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 20, 4)))
	if v385 == int32(5) {
		v400 = v330
		goto L82
	} else {
		goto L98
	}
L88:
	;
	__phi348 = v340
	__phi349 = v341
	v348 = __phi348
	v349 = __phi349
	goto L91
L89:
	;
	v366 = v331
	v367 = v340
	goto L90
L90:
	;
	v375 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 16, 4))) = v375
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 20, 4)))
	if v378 != int32(5) {
		goto L94
	} else {
		goto L95
	}
L91:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4))) = v356 - int32(1)
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 16, 4)))
	if v360 != 0 {
		__phi348 = v349
		__phi349 = v360
		v348 = __phi348
		v349 = __phi349
		goto L91
	} else {
		goto L93
	}
L92:
	;
	v366 = v348
	v367 = v349
	goto L90
L93:
	;
	goto L92
L94:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 4, 4)))
	v382 = v381
	goto L96
L95:
	;
	v382 = v375
	goto L96
L96:
	;
	F_wolfSSL_Free(m, v367)
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L13
	} else {
		goto L97
	}
L97:
	;
	v400 = v382
	goto L82
L98:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 4)))
	if v388 == int32(0) {
		v400 = v330
		goto L82
	} else {
		goto L99
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 4, 4))) = int32(0)
	v400 = v388
	goto L82
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v408 + int32(1)
	goto L102
L101:
	;
	goto L102
L102:
	;
	m.G0 = v17 + int32(32)
	return
}
func F_x509_aia_append_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int64
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	v10 = F_wolfSSL_Malloc(m, l2+int32(1))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		if v10 == int32(0) {
			v94 = int32(-1)
			return v94
		} else {
			if l2 != 0 {
				base.MemoryCopy(m, v10, l1, l2)
			} else {
			}
			v18 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v10)), 0, 1))) = uint8(v18)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v20 == v18 {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v23 == int32(5) {
					v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v26
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v10
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
				return int32(0)
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v35 = F_wolfSSL_Malloc(m, int32(24))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					if v35 != 0 {
						v37, v37__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v35, int32(0), v37, v37__h)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v33
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4))) = v44
						if v44 == int32(5) {
							v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 8))) = v48
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v10
						}
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v51 + int32(1)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v55 == int32(0) {
							v70 = v43
							v71 = l0
						} else {
							v59 = v55
							v60 = v43
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v60
								v66 = v60 - int32(1)
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4)))
								if v67 != 0 {
									v59 = v67
									v60 = v66
									continue
								} else {
									break
								}
								break
							}
							v70 = v66
							v71 = v59
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v70
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = v75
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4))) = v35
						v78 = int32(0)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v78 < v79 {
							v94 = v78
							return v94
						} else {
							F_wolfSSL_Free(m, v10)
							mBase = m.M
							v89 = m.ExcPending
							if v89 != 0 {
								return int32(0)
							} else {
								v94 = int32(-1)
								return v94
							}
						}
					} else {
						F_wolfSSL_Free(m, v10)
						mBase = m.M
						v89 = m.ExcPending
						if v89 != 0 {
							return int32(0)
						} else {
							v94 = int32(-1)
							return v94
						}
					}
				}
			}
		}
	}
}

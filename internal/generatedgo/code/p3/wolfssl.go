package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ACCESS_DESCRIPTION_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v43 != 0 {
		goto L24
	} else {
		goto L25
	}
L5:
	;
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 1))))
	if v8&int32(2) != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v11 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 4)))
	if v17 != 0 {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	F_wolfSSL_Free(m, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = int32(0)
	goto L8
L12:
	;
	return
L13:
	;
	goto L11
L14:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 1))))
	if v18&int32(1) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 72, 1))))
	if v34&int32(1) == int32(0) {
		goto L4
	} else {
		goto L22
	}
L17:
	;
	F_wolfSSL_Free(m, v17)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L12
	} else {
		goto L21
	}
L18:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4)))
	if v23 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	F_wolfSSL_Free(m, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 4))) = int32(0)
	goto L16
L22:
	;
	F_wolfSSL_Free(m, v5)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	goto L4
L24:
	;
	F_wolfSSL_GENERAL_NAME_type_free(m, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L12
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	F_wolfSSL_Free(m, l0)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L12
	} else {
		goto L29
	}
L27:
	;
	F_wolfSSL_Free(m, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L12
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	goto L3
}
func F_wolfSSL_BioReceive(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 4)))
	v7 = F_BioReceiveInternal(m, v5, v6, l1, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_wolfSSL_CRYPTO_set_mem_functions(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998128, 0, 4))) = int32(727)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998124, 0, 4))) = int32(726)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998132, 0, 4))) = int32(728)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998008, 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998004, 0, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998012, 0, 4))) = l1
	return int32(1)
}
func F_wolfSSL_CertManagerDisableOCSP(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
		v8 = v6 & int32(251)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v8)
		return int32(1)
	}
}
func F_wolfSSL_CertManagerEnableOCSP(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	if l0 != 0 {
		v5 = int32(-174)
	} else {
		v5 = int32(-173)
	}
	return v5
}
func F_wolfSSL_CertManagerSetVerify(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_EnableCRL(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	v5, v5__h = 0x0, 0x0
	v6 = int32(-173)
	if l0 == int32(0) {
		v86 = v6
		return v86
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
		if v9 != 0 {
			v21 = v9 + int32(4)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 328, 4)))
			if v13 != 0 {
				v18 = v13 + int32(4)
			} else {
				v18 = v12 + int32(104)
			}
			v21 = v18
		}
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		if v22 == int32(0) {
			v86 = v6
			return v86
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4)))
			if v25 != 0 {
				v73 = int32(1)
				v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 1))))
				v76 = v74 | v73
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 1))) = uint8(v76)
				if l1&v73 == int32(0) {
					v86 = v73
				} else {
					v83 = v74 | int32(3)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 1))) = uint8(v83)
					v86 = v73
				}
				return v86
			} else {
				v27 = F_wolfSSL_Malloc(m, int32(44))
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4))) = v27
					if v27 == int32(0) {
						return int32(-125)
					} else {
						v36 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 4))) = v36
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 8))) = int64(0)
						v40, v40__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v27, int32(16), v40, v40__h)
						base.Simd_p_v128_store(m, v27, v36, v5, v5__h)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4)))
						if v22 != 0 {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
							v49 = v47
						} else {
							v49 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v22
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4))) = v49
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 8))) = int64(0)
						v57 = F_wc_InitMutex(m, v45+int32(12))
						mBase = m.M
						if v57 != 0 {
							v61 = int32(-106)
						} else {
							v58 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 36, 4))) = v58
							v61 = v58
						}
						if v61 == int32(0) {
							v73 = int32(1)
							v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 1))))
							v76 = v74 | v73
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 1))) = uint8(v76)
							if l1&v73 == int32(0) {
								v86 = v73
							} else {
								v83 = v74 | int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 1))) = uint8(v83)
								v86 = v73
							}
							return v86
						} else {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4)))
							F_FreeCRL(m, v64, int32(1))
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								v68 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4))) = v68
								return v68
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_FreeHandshakeResources(m *base.Module, l0 int32) int32 {
	var v9 int32
	_ = v9
	if l0 == int32(0) {
		return int32(-173)
	} else {
		F_FreeHandshakeResources(m, l0)
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	}
}
func F_wolfSSL_GetAllocators(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	if l0 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998124, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v5
	} else {
	}
	if l1 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998128, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v8
	} else {
	}
	if l2 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998132, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v11
	} else {
	}
	return int32(0)
}
func F_wolfSSL_GetHmacType_ex(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
		v12 = (v8 - int32(1)) & int32(255)
		if base.Ui32(v12) <= base.Ui32(int32(4)) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(int32(2))%32)+int32(15921752))), 0, 4)))
			v20 = v19
		} else {
			v20 = int32(-1)
		}
		return v20
	}
}
func F_wolfSSL_GetSessionFromCache(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v353, v353__h uint64
	_, _ = v353, v353__h
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v455 int32
	_ = v455
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v484 int64
	_ = v484
	var v485 int64
	_ = v485
	var v489 int64
	_ = v489
	var v490 int64
	_ = v490
	var v493 int64
	_ = v493
	var v494 int64
	_ = v494
	var v498 int64
	_ = v498
	var v499 int64
	_ = v499
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v562 int32
	_ = v562
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v601 int32
	_ = v601
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v656 int32
	_ = v656
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v682 int32
	_ = v682
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v714 int32
	_ = v714
	var v718 int32
	_ = v718
	var v725 int32
	_ = v725
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v754 int64
	_ = v754
	var v755 int64
	_ = v755
	var v759 int64
	_ = v759
	var v760 int64
	_ = v760
	var v763 int64
	_ = v763
	var v764 int64
	_ = v764
	var v768 int64
	_ = v768
	var v769 int64
	_ = v769
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v832 int32
	_ = v832
	var v842 int32
	_ = v842
	var v846 int32
	_ = v846
	var v850 int32
	_ = v850
	var v852 int32
	_ = v852
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v903 int32
	_ = v903
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v914 int32
	_ = v914
	var v916 int32
	_ = v916
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v928 int32
	_ = v928
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v979 int32
	_ = v979
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v1009 int32
	_ = v1009
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1021 int32
	_ = v1021
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1032 int32
	_ = v1032
	var v1034 int32
	_ = v1034
	var v1040, v1040__h uint64
	_, _ = v1040, v1040__h
	var v1044, v1044__h uint64
	_, _ = v1044, v1044__h
	var v1047 int32
	_ = v1047
	var v1049 int32
	_ = v1049
	v3 = int32(0)
	v12, v12__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4))) = v3
	if l1 == v3 {
		v1049 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 - int32(-64)
	return v1049
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(804))), 0, 4)))
	if v23&int32(16) != 0 {
		v1049 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if v23&int32(262144) == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 1))))
	if v31&int32(1) == int32(0) {
		v1049 = v3
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v36, v36__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(32), v36, v36__h)
	base.Simd_p_v128_store(m, v15, int32(16), v12, v12__h)
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10, 2))) = uint16(v41)
	v44 = v13 + int32(-54)
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	v46 = int32(3)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1, 1))))
	goto L11
L7:
	;
	goto L6
L8:
	;
	v90 = l0 + int32(494)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 352, 4)))
	if v92 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L9:
	;
	v87 = v84
	v88 = int32(0)
	goto L8
L10:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 44, 1))))
	if v64&int32(1) != 0 {
		goto L17
	} else {
		goto L18
	}
L11:
	;
	if base.B2i32(v45 == v46)&base.B2i32(base.Ui32(v46) < base.Ui32(v48)) != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v62 = v52
	goto L10
L13:
	;
	goto L14
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v54 == int32(0) {
		v62 = v53
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 44, 1))))
	if v57&int32(1) != 0 {
		v62 = v53
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v84 = v54 + int32(84)
	goto L9
L17:
	;
	v68 = v62 + int32(12)
	if l1 != v62 {
		v87 = v68
		v88 = int32(0)
		goto L8
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v84 = v62 + int32(68)
	goto L9
L20:
	;
	base.Simd_p_fx506(m, v62, v15)
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 100, 1))))
	v87 = v68
	v88 = v79
	goto L8
L21:
	;
	v374 = int32(0)
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(804))), 0, 4)))
	if v377&int32(128) != 0 {
		v1049 = v374
		goto L1
	} else {
		goto L98
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = int32(0)
	v100 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v87, int32(32), v13+int32(-8))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return int32(0)
L24:
	;
	if v100 == int32(0) {
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 1))))
	if v106 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
	if v362 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L27:
	;
	v107 = int32(1)
	v108 = int32(0)
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 178, 1))))
	if v106 != v109 {
		v358 = v108
		v360 = v107
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v144 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 2))) = uint16(v144)
	v147 = v13 + int32(-56)
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	v149 = int32(3)
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1, 1))))
	goto L41
L30:
	;
	v115 = int32(0)
	if v106 == v115 {
		v139 = v115
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v139 != 0 {
		v358 = v108
		v360 = v107
		goto L26
	} else {
		goto L40
	}
L32:
	;
	goto L31
L33:
	;
	v120 = l0 + int32(848)
	v121 = v100 + int32(179)
	v122 = v106
	goto L34
L34:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v126 == v127 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v139 = v126 - v127
	goto L32
L36:
	;
	v129 = int32(1)
	v134 = v122 - v129
	if v134 != 0 {
		v120 = v120 + v129
		v121 = v121 + v129
		v122 = v134
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L35
L39:
	;
	v139 = v115
	goto L32
L40:
	;
	goto L29
L41:
	;
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 152, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 6, 2))) = uint16(v155)
	v158 = v13 + int32(-58)
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	v160 = int32(3)
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1, 1))))
	goto L42
L42:
	;
	if base.B2i32(v159 == v160)&base.B2i32(base.Ui32(v160) < base.Ui32(v162)) != base.B2i32(v148 == v149)&base.B2i32(base.Ui32(v149) < base.Ui32(v151)) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v358 = int32(0)
	v360 = int32(1)
	goto L26
L44:
	;
	goto L45
L45:
	;
	v169 = int32(0)
	v174 = m.G0
	v176 = v174 + int32(-64)
	m.G0 = v176
	if v100 == v169 {
		v240 = v169
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v246 = int32(0)
	v250 = m.G0
	v252 = v250 + int32(-64)
	m.G0 = v252
	if l1 == v246 {
		v316 = v246
		goto L67
	} else {
		goto L68
	}
L47:
	;
	m.G0 = v176 - int32(-64)
	goto L46
L48:
	;
	if base.Ui32(v100) < base.Ui32(int32(18980256)) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v240 = v100
	goto L47
L50:
	;
	goto L51
L51:
	;
	if base.Ui32(int32(18997856)) <= base.Ui32(v100) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v240 = v100
	goto L47
L53:
	;
	goto L54
L54:
	;
	v185 = F_wc_LockMutex(m, int32(18980224))
	mBase = m.M
	if v185 != 0 {
		v240 = v169
		goto L47
	} else {
		goto L55
	}
L55:
	;
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 2))))
	if base.Ui32(int32(10)) < base.Ui32(v186) {
		v234 = v169
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v238 = F_wc_UnLockMutex(m, int32(18980224))
	mBase = m.M
	v240 = v234
	goto L47
L57:
	;
	v189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2, 2))))
	if base.Ui32(int32(2)) < base.Ui32(v189) {
		v234 = v169
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v192 = base.AtomicFence(m)
	v194 = F_wc_LockMutex(m, int32(18972976))
	mBase = m.M
	if v194 != 0 {
		v234 = v169
		goto L56
	} else {
		goto L59
	}
L59:
	;
	v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2, 2))))
	v196 = base.AtomicFence(m)
	v203 = v186*int32(656) + int32(18973008) + v195*int32(216)
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 108, 1))))
	if v204 == int32(0) {
		v229 = v169
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v232 = F_wc_UnLockMutex(m, int32(18972976))
	mBase = m.M
	v234 = v229
	goto L56
L61:
	;
	v212 = F_wc_Md5Hash(m, v203+int32(76), int32(32), v176)
	mBase = m.M
	if v212 != 0 {
		v229 = v169
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v221 = int32(8)
	if v214 == int32(base.Ui32((v215^base.I32_rotr(v215, int32(16)))&int32(-16711936))>>(uint(v221)%32))^base.I32_rotr(v215, v221) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v227 = v203 + int32(8)
	goto L65
L64:
	;
	v227 = int32(0)
	goto L65
L65:
	;
	v229 = v227
	goto L60
L66:
	;
	v322 = int32(0)
	if v240 == v322 {
		v340 = v322
		goto L86
	} else {
		goto L87
	}
L67:
	;
	m.G0 = v252 - int32(-64)
	goto L66
L68:
	;
	if base.Ui32(l1) < base.Ui32(int32(18980256)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v316 = l1
	goto L67
L70:
	;
	goto L71
L71:
	;
	if base.Ui32(int32(18997856)) <= base.Ui32(l1) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v316 = l1
	goto L67
L73:
	;
	goto L74
L74:
	;
	v261 = F_wc_LockMutex(m, int32(18980224))
	mBase = m.M
	if v261 != 0 {
		v316 = v246
		goto L67
	} else {
		goto L75
	}
L75:
	;
	v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if base.Ui32(int32(10)) < base.Ui32(v262) {
		v310 = v246
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v314 = F_wc_UnLockMutex(m, int32(18980224))
	mBase = m.M
	v316 = v310
	goto L67
L77:
	;
	v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	if base.Ui32(int32(2)) < base.Ui32(v265) {
		v310 = v246
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v268 = base.AtomicFence(m)
	v270 = F_wc_LockMutex(m, int32(18972976))
	mBase = m.M
	if v270 != 0 {
		v310 = v246
		goto L76
	} else {
		goto L79
	}
L79:
	;
	v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v272 = base.AtomicFence(m)
	v279 = v262*int32(656) + int32(18973008) + v271*int32(216)
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 108, 1))))
	if v280 == int32(0) {
		v305 = v246
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v308 = F_wc_UnLockMutex(m, int32(18972976))
	mBase = m.M
	v310 = v305
	goto L76
L81:
	;
	v288 = F_wc_Md5Hash(m, v279+int32(76), int32(32), v252)
	mBase = m.M
	if v288 != 0 {
		v305 = v246
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	v297 = int32(8)
	if v290 == int32(base.Ui32((v291^base.I32_rotr(v291, int32(16)))&int32(-16711936))>>(uint(v297)%32))^base.I32_rotr(v291, v297) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v303 = v279 + int32(8)
	goto L85
L84:
	;
	v303 = int32(0)
	goto L85
L85:
	;
	v305 = v303
	goto L80
L86:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	if l1 != v341 {
		v358 = v340
		v360 = v169
		goto L26
	} else {
		goto L91
	}
L87:
	;
	if v316 == int32(0) {
		v340 = v322
		goto L86
	} else {
		goto L88
	}
L88:
	;
	if v316 == v240 {
		v340 = v322
		goto L86
	} else {
		goto L89
	}
L89:
	;
	v328 = int32(56)
	base.MemoryCopy(m, v316+v328, v240+v328, int32(160))
	v334 = int32(1)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	if v335 == int32(2) {
		v340 = v334
		goto L86
	} else {
		goto L90
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 4, 4))) = int32(-1)
	v340 = v334
	goto L86
L91:
	;
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 44, 1))))
	if v343&int32(1) == int32(0) {
		v358 = v340
		v360 = v169
		goto L26
	} else {
		goto L92
	}
L92:
	;
	base.Simd_p_fx507(m, v15, v341)
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 100, 1))) = uint8(v88)
	v358 = v340
	v360 = v169
	goto L26
L93:
	;
	F_wolfSSL_FreeSession(m, v15, v100)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L23
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	if v360 == int32(0) {
		v1049 = v358
		goto L1
	} else {
		goto L97
	}
L96:
	;
	goto L95
L97:
	;
	goto L21
L98:
	;
	v380 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4))) = v380
	v383 = v13 + int32(-4)
	v398 = m.G0
	v400 = v398 + int32(-64)
	m.G0 = v400
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4))) = v380
	v405 = F_wc_Md5Hash(m, v87, int32(32), v400)
	mBase = m.M
	if v405 != 0 {
		v562 = v405
		goto L101
	} else {
		goto L102
	}
L99:
	;
	v1032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	if l1 != v1032 {
		v1049 = v1027
		goto L1
	} else {
		goto L249
	}
L100:
	;
	if v562 != 0 {
		v1027 = v374
		goto L99
	} else {
		goto L130
	}
L101:
	;
	m.G0 = v400 - int32(-64)
	goto L100
L102:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4)))
	v412 = int32(8)
	v418 = base.I32_rem_u_s(int32(base.Ui32((v406^base.I32_rotr(v406, int32(16)))&int32(-16711936))>>(uint(v412)%32))^base.I32_rotr(v406, v412), int32(11))
	goto L104
L103:
	;
	if v420 != 0 {
		v562 = int32(-313)
		goto L101
	} else {
		goto L107
	}
L104:
	;
	v420 = F_wc_LockMutex(m, int32(18972976))
	mBase = m.M
	goto L103
L107:
	;
	v430 = v418 * int32(656)
	v431 = int32(18973008) + v430
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 4, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v432) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v435 = int32(-1)
	goto L110
L109:
	;
	v435 = int32(0)
	goto L110
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4))) = v435
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4)))
	v444 = v437&int32(3) | v432&(v440^int32(-1))
	if int32(0) < v444 {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	v562 = int32(0)
	goto L101
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(-8))), 0, 4))) = v418
	goto L111
L113:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 4)))
	if base.Ui32(v448-int32(4)) < base.Ui32(int32(-3)) {
		goto L116
	} else {
		goto L117
	}
L114:
	;
	goto L115
L115:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	if v528 != 0 {
		goto L112
	} else {
		goto L129
	}
L116:
	;
	v455 = int32(2)
	goto L118
L117:
	;
	v455 = v448 - int32(1)
	goto L118
L118:
	;
	v469 = v455
	v471 = v444 + int32(1)
	goto L119
L119:
	;
	v478 = v430 + int32(18973016) + v469*int32(216)
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 100, 1))))
	if v479 != int32(32) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	goto L115
L121:
	;
	if v469 <= int32(0) {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 56, 1))))
	if v482 != int32(base.Ui32(v377)>>(uint(int32(8))%32))&int32(3) {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 68, 8)))
	v485 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8)))
	v489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478+int32(84))), 0, 8)))
	v490 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(16))), 0, 8)))
	v493 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 76, 8)))
	v494 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 8)))
	v498 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478+int32(92))), 0, 8)))
	v499 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(24))), 0, 8)))
	if v484^v485|(v489^v490)|(v493^v494|(v498^v499)) != int64(0) {
		goto L121
	} else {
		goto L124
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4))) = v478
	goto L112
L125:
	;
	v511 = int32(2)
	goto L127
L126:
	;
	v511 = v469 - int32(1)
	goto L127
L127:
	;
	v512 = int32(1)
	v513 = v471 - v512
	if v512 < v513 {
		v469 = v511
		v471 = v513
		goto L119
	} else {
		goto L128
	}
L128:
	;
	goto L120
L129:
	;
	v530 = F_wc_UnLockMutex(m, int32(18972976))
	mBase = m.M
	goto L111
L130:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 60, 4)))
	if v572 == int32(0) {
		v1027 = v374
		goto L99
	} else {
		goto L131
	}
L131:
	;
	v575 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 1))))
	if v575 != 0 {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	v638 = F_LowResTimer(m)
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L23
	} else {
		goto L155
	}
L133:
	;
	v636 = F___pthread_mutex_unlock(m, int32(18972976))
	mBase = m.M
	goto L152
L134:
	;
	v576 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 178, 1))))
	if v575 != v576 {
		goto L133
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	v609 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 2))) = uint16(v609)
	v612 = v13 + int32(-60)
	v613 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 0, 1))))
	v614 = int32(3)
	v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 1, 1))))
	goto L148
L137:
	;
	v582 = int32(0)
	if v575 == v582 {
		v606 = v582
		goto L139
	} else {
		goto L140
	}
L138:
	;
	if v606 != 0 {
		goto L133
	} else {
		goto L147
	}
L139:
	;
	goto L138
L140:
	;
	v587 = l0 + int32(848)
	v588 = v572 + int32(179)
	v589 = v575
	goto L141
L141:
	;
	v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 1))))
	v594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 1))))
	if v593 == v594 {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	v606 = v593 - v594
	goto L139
L143:
	;
	v596 = int32(1)
	v601 = v589 - v596
	if v601 != 0 {
		v587 = v587 + v596
		v588 = v588 + v596
		v589 = v601
		goto L141
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	goto L142
L146:
	;
	v606 = v582
	goto L139
L147:
	;
	goto L136
L148:
	;
	v620 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 152, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 2))) = uint16(v620)
	v623 = v13 + int32(-62)
	v624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 1))))
	v625 = int32(3)
	v627 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 1, 1))))
	goto L149
L149:
	;
	if base.B2i32(v624 == v625)&base.B2i32(base.Ui32(v625) < base.Ui32(v627)) == base.B2i32(v613 == v614)&base.B2i32(base.Ui32(v614) < base.Ui32(v616)) {
		goto L132
	} else {
		goto L150
	}
L150:
	;
	goto L133
L151:
	;
	v1027 = v374
	goto L99
L152:
	;
	goto L154
L154:
	;
	goto L151
L155:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 64, 4)))
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 60, 4)))
	if base.Ui32(v640+v641) <= base.Ui32(v638) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v647 = F___pthread_mutex_unlock(m, int32(18972976))
	mBase = m.M
	goto L160
L157:
	;
	goto L158
L158:
	;
	v852 = int32(0)
	v856 = m.G0
	v858 = v856 + int32(-64)
	m.G0 = v858
	if v572 == v852 {
		v922 = v852
		goto L201
	} else {
		goto L202
	}
L159:
	;
	v650 = v13 + int32(-52)
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(804))), 0, 4)))
	v668 = m.G0
	v670 = v668 + int32(-64)
	m.G0 = v670
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4))) = int32(0)
	v675 = F_wc_Md5Hash(m, v87, int32(32), v670)
	mBase = m.M
	if v675 != 0 {
		v832 = v675
		goto L164
	} else {
		goto L165
	}
L160:
	;
	goto L162
L162:
	;
	goto L159
L163:
	;
	if v832 != 0 {
		v1027 = v374
		goto L99
	} else {
		goto L193
	}
L164:
	;
	m.G0 = v670 - int32(-64)
	goto L163
L165:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 0, 4)))
	v682 = int32(8)
	v688 = base.I32_rem_u_s(int32(base.Ui32((v676^base.I32_rotr(v676, int32(16)))&int32(-16711936))>>(uint(v682)%32))^base.I32_rotr(v676, v682), int32(11))
	goto L168
L166:
	;
	if v692 != 0 {
		v832 = int32(-313)
		goto L164
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	v692 = F_wc_LockMutex(m, int32(18972976))
	mBase = m.M
	goto L166
L170:
	;
	v700 = v688 * int32(656)
	v701 = int32(18973008) + v700
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 4, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v702) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v705 = int32(-1)
	goto L173
L172:
	;
	v705 = int32(0)
	goto L173
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 0, 4))) = v705
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 0, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 0, 4)))
	v714 = v707&int32(3) | v702&(v710^int32(-1))
	if int32(0) < v714 {
		goto L176
	} else {
		goto L177
	}
L174:
	;
	v832 = int32(0)
	goto L164
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(-8))), 0, 4))) = v688
	goto L174
L176:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 0, 4)))
	if base.Ui32(v718-int32(4)) < base.Ui32(int32(-3)) {
		goto L179
	} else {
		goto L180
	}
L177:
	;
	goto L178
L178:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4)))
	if v798 != 0 {
		goto L175
	} else {
		goto L192
	}
L179:
	;
	v725 = int32(2)
	goto L181
L180:
	;
	v725 = v718 - int32(1)
	goto L181
L181:
	;
	v739 = v725
	v741 = v714 + int32(1)
	goto L182
L182:
	;
	v748 = v700 + int32(18973016) + v739*int32(216)
	v749 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 100, 1))))
	if v749 != int32(32) {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	goto L178
L184:
	;
	if v739 <= int32(0) {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	v752 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 56, 1))))
	if v752 != int32(base.Ui32(v656)>>(uint(int32(8))%32))&int32(3) {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	v754 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 68, 8)))
	v755 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 8)))
	v759 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748+int32(84))), 0, 8)))
	v760 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(16))), 0, 8)))
	v763 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 76, 8)))
	v764 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 8)))
	v768 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748+int32(92))), 0, 8)))
	v769 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(24))), 0, 8)))
	if v754^v755|(v759^v760)|(v763^v764|(v768^v769)) != int64(0) {
		goto L184
	} else {
		goto L187
	}
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4))) = v748
	goto L175
L188:
	;
	v781 = int32(2)
	goto L190
L189:
	;
	v781 = v739 - int32(1)
	goto L190
L190:
	;
	v782 = int32(1)
	v783 = v741 - v782
	if v782 < v783 {
		v739 = v781
		v741 = v783
		goto L182
	} else {
		goto L191
	}
L191:
	;
	goto L183
L192:
	;
	v800 = F_wc_UnLockMutex(m, int32(18972976))
	mBase = m.M
	goto L174
L193:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v842 == int32(0) {
		v1027 = v374
		goto L99
	} else {
		goto L194
	}
L194:
	;
	F_EvictSessionFromCache(m, v842)
	mBase = m.M
	v846 = m.ExcPending
	if v846 != 0 {
		goto L23
	} else {
		goto L195
	}
L195:
	;
	v850 = F___pthread_mutex_unlock(m, int32(18972976))
	mBase = m.M
	goto L197
L196:
	;
	v1027 = v374
	goto L99
L197:
	;
	goto L199
L199:
	;
	goto L196
L200:
	;
	v928 = int32(0)
	v932 = m.G0
	v934 = v932 + int32(-64)
	m.G0 = v934
	if l1 == v928 {
		v998 = v928
		goto L221
	} else {
		goto L222
	}
L201:
	;
	m.G0 = v858 - int32(-64)
	goto L200
L202:
	;
	if base.Ui32(v572) < base.Ui32(int32(18980256)) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v922 = v572
	goto L201
L204:
	;
	goto L205
L205:
	;
	if base.Ui32(int32(18997856)) <= base.Ui32(v572) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v922 = v572
	goto L201
L207:
	;
	goto L208
L208:
	;
	v867 = F_wc_LockMutex(m, int32(18980224))
	mBase = m.M
	if v867 != 0 {
		v922 = v852
		goto L201
	} else {
		goto L209
	}
L209:
	;
	v868 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 2))))
	if base.Ui32(int32(10)) < base.Ui32(v868) {
		v916 = v852
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v920 = F_wc_UnLockMutex(m, int32(18980224))
	mBase = m.M
	v922 = v916
	goto L201
L211:
	;
	v871 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 2, 2))))
	if base.Ui32(int32(2)) < base.Ui32(v871) {
		v916 = v852
		goto L210
	} else {
		goto L212
	}
L212:
	;
	v874 = base.AtomicFence(m)
	v876 = F_wc_LockMutex(m, int32(18972976))
	mBase = m.M
	if v876 != 0 {
		v916 = v852
		goto L210
	} else {
		goto L213
	}
L213:
	;
	v877 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 2, 2))))
	v878 = base.AtomicFence(m)
	v885 = v868*int32(656) + int32(18973008) + v877*int32(216)
	v886 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 108, 1))))
	if v886 == int32(0) {
		v911 = v852
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v914 = F_wc_UnLockMutex(m, int32(18972976))
	mBase = m.M
	v916 = v911
	goto L210
L215:
	;
	v894 = F_wc_Md5Hash(m, v885+int32(76), int32(32), v858)
	mBase = m.M
	if v894 != 0 {
		v911 = v852
		goto L214
	} else {
		goto L216
	}
L216:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 4, 4)))
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 0, 4)))
	v903 = int32(8)
	if v896 == int32(base.Ui32((v897^base.I32_rotr(v897, int32(16)))&int32(-16711936))>>(uint(v903)%32))^base.I32_rotr(v897, v903) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v909 = v885 + int32(8)
	goto L219
L218:
	;
	v909 = int32(0)
	goto L219
L219:
	;
	v911 = v909
	goto L214
L220:
	;
	if v922 == int32(0) {
		v1021 = v374
		goto L240
	} else {
		goto L241
	}
L221:
	;
	m.G0 = v934 - int32(-64)
	goto L220
L222:
	;
	if base.Ui32(l1) < base.Ui32(int32(18980256)) {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v998 = l1
	goto L221
L224:
	;
	goto L225
L225:
	;
	if base.Ui32(int32(18997856)) <= base.Ui32(l1) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v998 = l1
	goto L221
L227:
	;
	goto L228
L228:
	;
	v943 = F_wc_LockMutex(m, int32(18980224))
	mBase = m.M
	if v943 != 0 {
		v998 = v928
		goto L221
	} else {
		goto L229
	}
L229:
	;
	v944 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if base.Ui32(int32(10)) < base.Ui32(v944) {
		v992 = v928
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v996 = F_wc_UnLockMutex(m, int32(18980224))
	mBase = m.M
	v998 = v992
	goto L221
L231:
	;
	v947 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	if base.Ui32(int32(2)) < base.Ui32(v947) {
		v992 = v928
		goto L230
	} else {
		goto L232
	}
L232:
	;
	v950 = base.AtomicFence(m)
	v952 = F_wc_LockMutex(m, int32(18972976))
	mBase = m.M
	if v952 != 0 {
		v992 = v928
		goto L230
	} else {
		goto L233
	}
L233:
	;
	v953 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v954 = base.AtomicFence(m)
	v961 = v944*int32(656) + int32(18973008) + v953*int32(216)
	v962 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 108, 1))))
	if v962 == int32(0) {
		v987 = v928
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v990 = F_wc_UnLockMutex(m, int32(18972976))
	mBase = m.M
	v992 = v987
	goto L230
L235:
	;
	v970 = F_wc_Md5Hash(m, v961+int32(76), int32(32), v934)
	mBase = m.M
	if v970 != 0 {
		v987 = v928
		goto L234
	} else {
		goto L236
	}
L236:
	;
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934)), 0, 4)))
	v979 = int32(8)
	if v972 == int32(base.Ui32((v973^base.I32_rotr(v973, int32(16)))&int32(-16711936))>>(uint(v979)%32))^base.I32_rotr(v973, v979) {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	v985 = v961 + int32(8)
	goto L239
L238:
	;
	v985 = int32(0)
	goto L239
L239:
	;
	v987 = v985
	goto L234
L240:
	;
	v1025 = F___pthread_mutex_unlock(m, int32(18972976))
	mBase = m.M
	goto L246
L241:
	;
	if v998 == int32(0) {
		v1021 = v374
		goto L240
	} else {
		goto L242
	}
L242:
	;
	if v998 == v922 {
		v1021 = v374
		goto L240
	} else {
		goto L243
	}
L243:
	;
	v1009 = int32(56)
	base.MemoryCopy(m, v998+v1009, v922+v1009, int32(160))
	v1015 = int32(1)
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 0, 4)))
	if v1016 == int32(2) {
		v1021 = v1015
		goto L240
	} else {
		goto L244
	}
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 4, 4))) = int32(-1)
	v1021 = v1015
	goto L240
L245:
	;
	v1027 = v1021
	goto L99
L246:
	;
	goto L248
L248:
	;
	goto L245
L249:
	;
	v1034 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1032)), 44, 1))))
	if v1034&int32(1) == int32(0) {
		v1049 = v1027
		goto L1
	} else {
		goto L250
	}
L250:
	;
	base.Simd_p_fx507(m, v15, v1032)
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 100, 1))) = uint8(v88)
	v1049 = v1027
	goto L1
}
func F_wolfSSL_Init(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	v4 = int32(-106)
	v8 = F___pthread_mutex_lock(m, int32(18997968))
	mBase = m.M
	if v8 != 0 {
		v9 = v4
	} else {
		v9 = int32(0)
	}
	if v9 == int32(0) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
		if v13 == int32(0) {
			v16 = int32(-228)
			v17 = int32(0)
			v22 = base.AtomicRmwAdd32(m, int32(18998136), v17, int32(1))
			if v22 == v17 {
				v25 = F_wc_LoggingInit(m)
				mBase = m.M
				if v25 != 0 {
					v38 = v25
					v40 = v38
				} else {
					v28 = int32(0)
					v29 = base.AtomicRmwAdd32(m, int32(18998136), v28, int32(1))
					v40 = v28
				}
			} else {
				if int32(1) < v22 {
					v38 = v17
				} else {
					v36 = base.AtomicRmwSub32(m, int32(18998136), int32(0), int32(1))
					v38 = int32(-1006)
				}
				v40 = v38
			}
			if v40 != 0 {
				v132 = v16
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
				v139 = F___pthread_mutex_unlock(m, int32(18997968))
				mBase = m.M
				v141 = F_wolfSSL_Cleanup(m)
				mBase = m.M
				v142 = m.ExcPending
				if v142 != 0 {
					return int32(0)
				} else {
					return v132
				}
			} else {
				v44 = F___pthread_mutex_lock(m, int32(18998044))
				mBase = m.M
				if v44 != 0 {
					v45 = int32(-106)
				} else {
					v45 = int32(0)
				}
				if v45 == int32(0) {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998068, 0, 4)))
					if v49 == int32(0) {
						v66 = F___pthread_mutex_unlock(m, int32(18998044))
						mBase = m.M
						v72 = F___pthread_mutex_lock(m, int32(18998020))
						mBase = m.M
						if v72 != 0 {
							v132 = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
							v139 = F___pthread_mutex_unlock(m, int32(18997968))
							mBase = m.M
							v141 = F_wolfSSL_Cleanup(m)
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								return int32(0)
							} else {
								return v132
							}
						} else {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
							if v75 == int32(0) {
								v79 = F_wc_InitRng(m, int32(18997860))
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
									return int32(0)
								} else {
									if v79 != 0 {
										v92 = v79
										v93 = int32(18998020)
										v96 = F___pthread_mutex_unlock(m, v93)
										mBase = m.M
										if v92 != int32(1) {
											v132 = v16
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
											v139 = F___pthread_mutex_unlock(m, int32(18997968))
											mBase = m.M
											v141 = F_wolfSSL_Cleanup(m)
											mBase = m.M
											v142 = m.ExcPending
											if v142 != 0 {
												return int32(0)
											} else {
												return v132
											}
										} else {
											v107 = F_pthread_mutex_init(m, int32(18972976), int32(0))
											mBase = m.M
											if v107 != 0 {
												v132 = int32(-106)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
												v139 = F___pthread_mutex_unlock(m, int32(18997968))
												mBase = m.M
												v141 = F_wolfSSL_Cleanup(m)
												mBase = m.M
												v142 = m.ExcPending
												if v142 != 0 {
													return int32(0)
												} else {
													return v132
												}
											} else {
												v110 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997992, 0, 1))) = uint8(v110)
												v115 = int32(1)
												v116 = int32(18997884)
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = v117 + v115
												v124 = F___pthread_mutex_unlock(m, int32(18997968))
												mBase = m.M
												v128 = v115
												return v128
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4))) = int32(1)
										v90 = F___pthread_mutex_unlock(m, int32(18998020))
										mBase = m.M
										v107 = F_pthread_mutex_init(m, int32(18972976), int32(0))
										mBase = m.M
										if v107 != 0 {
											v132 = int32(-106)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
											v139 = F___pthread_mutex_unlock(m, int32(18997968))
											mBase = m.M
											v141 = F_wolfSSL_Cleanup(m)
											mBase = m.M
											v142 = m.ExcPending
											if v142 != 0 {
												return int32(0)
											} else {
												return v132
											}
										} else {
											v110 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997992, 0, 1))) = uint8(v110)
											v115 = int32(1)
											v116 = int32(18997884)
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = v117 + v115
											v124 = F___pthread_mutex_unlock(m, int32(18997968))
											mBase = m.M
											v128 = v115
											return v128
										}
									}
								}
							} else {
								v90 = F___pthread_mutex_unlock(m, int32(18998020))
								mBase = m.M
								v107 = F_pthread_mutex_init(m, int32(18972976), int32(0))
								mBase = m.M
								if v107 != 0 {
									v132 = int32(-106)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
									v139 = F___pthread_mutex_unlock(m, int32(18997968))
									mBase = m.M
									v141 = F_wolfSSL_Cleanup(m)
									mBase = m.M
									v142 = m.ExcPending
									if v142 != 0 {
										return int32(0)
									} else {
										return v132
									}
								} else {
									v110 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997992, 0, 1))) = uint8(v110)
									v115 = int32(1)
									v116 = int32(18997884)
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = v117 + v115
									v124 = F___pthread_mutex_unlock(m, int32(18997968))
									mBase = m.M
									v128 = v115
									return v128
								}
							}
						}
					} else {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						if v52 == int32(0) {
							v66 = F___pthread_mutex_unlock(m, int32(18998044))
							mBase = m.M
							v72 = F___pthread_mutex_lock(m, int32(18998020))
							mBase = m.M
							if v72 != 0 {
								v132 = v16
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
								v139 = F___pthread_mutex_unlock(m, int32(18997968))
								mBase = m.M
								v141 = F_wolfSSL_Cleanup(m)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									return int32(0)
								} else {
									return v132
								}
							} else {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
								if v75 == int32(0) {
									v79 = F_wc_InitRng(m, int32(18997860))
									mBase = m.M
									v80 = m.ExcPending
									if v80 != 0 {
										return int32(0)
									} else {
										if v79 != 0 {
											v92 = v79
											v93 = int32(18998020)
											v96 = F___pthread_mutex_unlock(m, v93)
											mBase = m.M
											if v92 != int32(1) {
												v132 = v16
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
												v139 = F___pthread_mutex_unlock(m, int32(18997968))
												mBase = m.M
												v141 = F_wolfSSL_Cleanup(m)
												mBase = m.M
												v142 = m.ExcPending
												if v142 != 0 {
													return int32(0)
												} else {
													return v132
												}
											} else {
												v107 = F_pthread_mutex_init(m, int32(18972976), int32(0))
												mBase = m.M
												if v107 != 0 {
													v132 = int32(-106)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
													v139 = F___pthread_mutex_unlock(m, int32(18997968))
													mBase = m.M
													v141 = F_wolfSSL_Cleanup(m)
													mBase = m.M
													v142 = m.ExcPending
													if v142 != 0 {
														return int32(0)
													} else {
														return v132
													}
												} else {
													v110 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997992, 0, 1))) = uint8(v110)
													v115 = int32(1)
													v116 = int32(18997884)
													v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = v117 + v115
													v124 = F___pthread_mutex_unlock(m, int32(18997968))
													mBase = m.M
													v128 = v115
													return v128
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4))) = int32(1)
											v90 = F___pthread_mutex_unlock(m, int32(18998020))
											mBase = m.M
											v107 = F_pthread_mutex_init(m, int32(18972976), int32(0))
											mBase = m.M
											if v107 != 0 {
												v132 = int32(-106)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
												v139 = F___pthread_mutex_unlock(m, int32(18997968))
												mBase = m.M
												v141 = F_wolfSSL_Cleanup(m)
												mBase = m.M
												v142 = m.ExcPending
												if v142 != 0 {
													return int32(0)
												} else {
													return v132
												}
											} else {
												v110 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997992, 0, 1))) = uint8(v110)
												v115 = int32(1)
												v116 = int32(18997884)
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = v117 + v115
												v124 = F___pthread_mutex_unlock(m, int32(18997968))
												mBase = m.M
												v128 = v115
												return v128
											}
										}
									}
								} else {
									v90 = F___pthread_mutex_unlock(m, int32(18998020))
									mBase = m.M
									v107 = F_pthread_mutex_init(m, int32(18972976), int32(0))
									mBase = m.M
									if v107 != 0 {
										v132 = int32(-106)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
										v139 = F___pthread_mutex_unlock(m, int32(18997968))
										mBase = m.M
										v141 = F_wolfSSL_Cleanup(m)
										mBase = m.M
										v142 = m.ExcPending
										if v142 != 0 {
											return int32(0)
										} else {
											return v132
										}
									} else {
										v110 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997992, 0, 1))) = uint8(v110)
										v115 = int32(1)
										v116 = int32(18997884)
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = v117 + v115
										v124 = F___pthread_mutex_unlock(m, int32(18997968))
										mBase = m.M
										v128 = v115
										return v128
									}
								}
							}
						} else {
							v56 = int32(0)
							v58 = m.T0[v52].(func(*base.Module, int32, int32) int32)(m, v56, v56)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								v92 = v58
								v93 = int32(18998044)
								v96 = F___pthread_mutex_unlock(m, v93)
								mBase = m.M
								if v92 != int32(1) {
									v132 = v16
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
									v139 = F___pthread_mutex_unlock(m, int32(18997968))
									mBase = m.M
									v141 = F_wolfSSL_Cleanup(m)
									mBase = m.M
									v142 = m.ExcPending
									if v142 != 0 {
										return int32(0)
									} else {
										return v132
									}
								} else {
									v107 = F_pthread_mutex_init(m, int32(18972976), int32(0))
									mBase = m.M
									if v107 != 0 {
										v132 = int32(-106)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
										v139 = F___pthread_mutex_unlock(m, int32(18997968))
										mBase = m.M
										v141 = F_wolfSSL_Cleanup(m)
										mBase = m.M
										v142 = m.ExcPending
										if v142 != 0 {
											return int32(0)
										} else {
											return v132
										}
									} else {
										v110 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997992, 0, 1))) = uint8(v110)
										v115 = int32(1)
										v116 = int32(18997884)
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = v117 + v115
										v124 = F___pthread_mutex_unlock(m, int32(18997968))
										mBase = m.M
										v128 = v115
										return v128
									}
								}
							}
						}
					}
				} else {
					v72 = F___pthread_mutex_lock(m, int32(18998020))
					mBase = m.M
					if v72 != 0 {
						v132 = v16
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
						v139 = F___pthread_mutex_unlock(m, int32(18997968))
						mBase = m.M
						v141 = F_wolfSSL_Cleanup(m)
						mBase = m.M
						v142 = m.ExcPending
						if v142 != 0 {
							return int32(0)
						} else {
							return v132
						}
					} else {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4)))
						if v75 == int32(0) {
							v79 = F_wc_InitRng(m, int32(18997860))
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								return int32(0)
							} else {
								if v79 != 0 {
									v92 = v79
									v93 = int32(18998020)
									v96 = F___pthread_mutex_unlock(m, v93)
									mBase = m.M
									if v92 != int32(1) {
										v132 = v16
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
										v139 = F___pthread_mutex_unlock(m, int32(18997968))
										mBase = m.M
										v141 = F_wolfSSL_Cleanup(m)
										mBase = m.M
										v142 = m.ExcPending
										if v142 != 0 {
											return int32(0)
										} else {
											return v132
										}
									} else {
										v107 = F_pthread_mutex_init(m, int32(18972976), int32(0))
										mBase = m.M
										if v107 != 0 {
											v132 = int32(-106)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
											v139 = F___pthread_mutex_unlock(m, int32(18997968))
											mBase = m.M
											v141 = F_wolfSSL_Cleanup(m)
											mBase = m.M
											v142 = m.ExcPending
											if v142 != 0 {
												return int32(0)
											} else {
												return v132
											}
										} else {
											v110 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997992, 0, 1))) = uint8(v110)
											v115 = int32(1)
											v116 = int32(18997884)
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = v117 + v115
											v124 = F___pthread_mutex_unlock(m, int32(18997968))
											mBase = m.M
											v128 = v115
											return v128
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997856, 0, 4))) = int32(1)
									v90 = F___pthread_mutex_unlock(m, int32(18998020))
									mBase = m.M
									v107 = F_pthread_mutex_init(m, int32(18972976), int32(0))
									mBase = m.M
									if v107 != 0 {
										v132 = int32(-106)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
										v139 = F___pthread_mutex_unlock(m, int32(18997968))
										mBase = m.M
										v141 = F_wolfSSL_Cleanup(m)
										mBase = m.M
										v142 = m.ExcPending
										if v142 != 0 {
											return int32(0)
										} else {
											return v132
										}
									} else {
										v110 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997992, 0, 1))) = uint8(v110)
										v115 = int32(1)
										v116 = int32(18997884)
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = v117 + v115
										v124 = F___pthread_mutex_unlock(m, int32(18997968))
										mBase = m.M
										v128 = v115
										return v128
									}
								}
							}
						} else {
							v90 = F___pthread_mutex_unlock(m, int32(18998020))
							mBase = m.M
							v107 = F_pthread_mutex_init(m, int32(18972976), int32(0))
							mBase = m.M
							if v107 != 0 {
								v132 = int32(-106)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = int32(1)
								v139 = F___pthread_mutex_unlock(m, int32(18997968))
								mBase = m.M
								v141 = F_wolfSSL_Cleanup(m)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									return int32(0)
								} else {
									return v132
								}
							} else {
								v110 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18997992, 0, 1))) = uint8(v110)
								v115 = int32(1)
								v116 = int32(18997884)
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = v117 + v115
								v124 = F___pthread_mutex_unlock(m, int32(18997968))
								mBase = m.M
								v128 = v115
								return v128
							}
						}
					}
				}
			}
		} else {
			v115 = int32(1)
			v116 = int32(18997884)
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997884, 0, 4))) = v117 + v115
			v124 = F___pthread_mutex_unlock(m, int32(18997968))
			mBase = m.M
			v128 = v115
			return v128
		}
	} else {
		v128 = v4
		return v128
	}
}
func F_wolfSSL_KeepHandshakeResources(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v6 | int32(262144)
		return int32(0)
	}
}
func F_wolfSSL_RSAPublicKey_dup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v2
	if l0 == v2 {
		v47 = v2
		F_wolfSSL_RSA_free(m, v47)
		mBase = m.M
		v50 = m.ExcPending
		if v50 != 0 {
			return int32(0)
		} else {
			v54 = v2
			m.G0 = v8 + int32(16)
			return v54
		}
	} else {
		v16 = F_wolfSSL_RSA_new_ex(m, int32(0), int32(-2))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 == int32(0) {
				F_wolfSSL_RSA_free(m, int32(0))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					v54 = v2
					m.G0 = v8 + int32(16)
					return v54
				}
			} else {
				v28 = F_wolfSSL_RSA_To_Der_ex(m, l0, v8+int32(12), int32(1))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					if v28 < int32(0) {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						if v32 == int32(0) {
							v47 = v16
							F_wolfSSL_RSA_free(m, v47)
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								return int32(0)
							} else {
								v54 = v2
								m.G0 = v8 + int32(16)
								return v54
							}
						} else {
							v43 = v32
							F_wolfSSL_Free(m, v43)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return int32(0)
							} else {
								v47 = v16
								F_wolfSSL_RSA_free(m, v47)
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									v54 = v2
									m.G0 = v8 + int32(16)
									return v54
								}
							}
						}
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v37 = F_wolfSSL_RSA_LoadDer_ex(m, v16, v35, v28, int32(2))
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							if v37 != int32(1) {
								if v35 != 0 {
									v43 = v35
									F_wolfSSL_Free(m, v43)
									mBase = m.M
									v45 = m.ExcPending
									if v45 != 0 {
										return int32(0)
									} else {
										v47 = v16
										F_wolfSSL_RSA_free(m, v47)
										mBase = m.M
										v50 = m.ExcPending
										if v50 != 0 {
											return int32(0)
										} else {
											v54 = v2
											m.G0 = v8 + int32(16)
											return v54
										}
									}
								} else {
									v47 = v16
									F_wolfSSL_RSA_free(m, v47)
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										v54 = v2
										m.G0 = v8 + int32(16)
										return v54
									}
								}
							} else {
								if v35 != 0 {
									F_wolfSSL_Free(m, v35)
									mBase = m.M
									v42 = m.ExcPending
									if v42 != 0 {
										return int32(0)
									} else {
										v54 = v16
										m.G0 = v8 + int32(16)
										return v54
									}
								} else {
									v54 = v16
									m.G0 = v8 + int32(16)
									return v54
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_RefWithMutexDec(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	v5 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	if v5 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(-106)
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if int32(0) < v10 {
			v14 = v10 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v14
			v16 = v14
		} else {
			v16 = v10
		}
		v17 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = base.B2i32(v16 == v17)
		v20 = F___pthread_mutex_unlock(m, l0)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v17
		return
	}
}
func F_wolfSSL_RefWithMutexInit(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	var v21 int64
	_ = v21
	var v25 int64
	_ = v25
	var v29 int64
	_ = v29
	v8 = m.G0
	v10 = v8 - int32(32)
	v11 = int32(16)
	v12 = v10 + v11
	v13 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v13
	v16 = v10 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v13
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v13
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v21
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 8))) = v25
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v11)), 0, 8))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	return
}
func F_wolfSSL_SendUserCanceled(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	if l0 == int32(0) {
		return int32(0)
	} else {
		v9 = F_SendAlert(m, l0, int32(1), int32(90))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v9
			if v9 < int32(0) {
				F_WOLFSSL_ERROR_LINE(m, v9, int32(8685911), int32(4013), int32(8706838), int32(0))
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			} else {
				v24 = F_wolfSSL_shutdown(m, l0)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					return v24
				}
			}
		}
	}
}
func F_wolfSSL_SessionIsSetup(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 214, 1))))
		return v6 & int32(1)
	}
}
func F_wolfSSL_SetAllocators(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998128, 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998124, 0, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998132, 0, 4))) = l2
	return int32(0)
}
func F_wolfSSL_SetIOWriteFlags(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 4))) = l1
	} else {
	}
	return
}
func F_wolfSSL_SetMinVersion(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v4 = int32(-173)
	if l0 == int32(0) {
		v16 = v4
	} else {
		v8 = l1 - int32(1)
		if base.Ui32(int32(3)) < base.Ui32(v8) {
			v16 = v4
		} else {
			v11 = int32(1)
			v13 = v8 + v11
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))) = uint8(v13)
			v16 = v11
		}
	}
	return v16
}
func F_wolfSSL_SetTmpDH_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v47 int32
	_ = v47
	v7 = m.G0
	v9 = v7 - int32(1040)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(1024)
	v14 = v9 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v14
	v16 = int32(-173)
	if l0 == int32(0) {
		v39 = v16
		v40 = v14
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
		if v41 == int32(0) {
			m.G0 = v9 + int32(1040)
			return v39
		} else {
			if v40 == int32(0) {
				m.G0 = v9 + int32(1040)
				return v39
			} else {
				F_wolfSSL_Free(m, v40)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(1040)
					return v39
				}
			}
		}
	} else {
		if l1 == int32(0) {
			v39 = v16
			v40 = v14
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			if v41 == int32(0) {
				m.G0 = v9 + int32(1040)
				return v39
			} else {
				if v40 == int32(0) {
					m.G0 = v9 + int32(1040)
					return v39
				} else {
					F_wolfSSL_Free(m, v40)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(1040)
						return v39
					}
				}
			}
		} else {
			v25 = F_wolfssl_read_file_static(m, l1, v9+int32(4), v9)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				if v25 != 0 {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
					v39 = v25
					v40 = v29
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					if v41 == int32(0) {
						m.G0 = v9 + int32(1040)
						return v39
					} else {
						if v40 == int32(0) {
							m.G0 = v9 + int32(1040)
							return v39
						} else {
							F_wolfSSL_Free(m, v40)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								m.G0 = v9 + int32(1040)
								return v39
							}
						}
					}
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
					if l0 != 0 {
						v33 = F_ws_ctx_ssl_set_tmp_dh(m, int32(0), l0, v31, v30, l2)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							v39 = v33
							v40 = v31
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							if v41 == int32(0) {
								m.G0 = v9 + int32(1040)
								return v39
							} else {
								if v40 == int32(0) {
									m.G0 = v9 + int32(1040)
									return v39
								} else {
									F_wolfSSL_Free(m, v40)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return int32(0)
									} else {
										m.G0 = v9 + int32(1040)
										return v39
									}
								}
							}
						}
					} else {
						v35 = int32(0)
						v37 = F_ws_ctx_ssl_set_tmp_dh(m, v35, v35, v31, v30, l2)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							v39 = v37
							v40 = v31
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							if v41 == int32(0) {
								m.G0 = v9 + int32(1040)
								return v39
							} else {
								if v40 == int32(0) {
									m.G0 = v9 + int32(1040)
									return v39
								} else {
									F_wolfSSL_Free(m, v40)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return int32(0)
									} else {
										m.G0 = v9 + int32(1040)
										return v39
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
func F_wolfSSL_StoreExternalIV(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v37 int32
	_ = v37
	if l0 == int32(0) {
		return int32(-1)
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
		switch v8 - int32(1) {
		case 0, 1, 2:
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
			if v11 == int32(0) {
			} else {
				base.MemoryCopy(m, l0+int32(14), l0+int32(280), v11)
			}
			v37 = int32(1)
		case 3, 4, 5:
			base.Simd_p_fx31(m, l0)
			v37 = int32(1)
		case 6, 7, 8, 13, 14, 37, 38:
			v37 = int32(1)
		case 9:
			v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 8))) = v31
			v37 = int32(1)
		default:
			v37 = int32(-1)
		case 11:
			v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 8))) = v33
			v37 = int32(1)
		case 20, 21, 22:
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
			if v19 == int32(0) {
			} else {
				base.MemoryCopy(m, l0+int32(14), l0+int32(280), v19)
			}
			v37 = int32(1)
		}
		return v37
	}
}
func F_wolfSSL_UnloadCertsKeys(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-173)
L2:
	;
	goto L3
L3:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 1))))
	if v11 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 345, 1))))
	if v43 != 0 {
		goto L15
	} else {
		goto L16
	}
L5:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4480, 1))))
	if v14 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	F_FreeDer(m, l0+int32(384))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4476, 4)))
	if v21 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v38 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 1))) = uint8(v38)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4476, 4))) = v38
	goto L4
L10:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 160, 1))))
	if v24 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v29 = int32(1)
	v31 = base.AtomicRmwSub32(m, v21+int32(164), int32(0), v29)
	if v31 != v29 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	F_FreeX509(m, v21)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	F_wolfSSL_Free(m, v21)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	F_FreeDer(m, l0+int32(404))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L7
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 346, 1))))
	if v50 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v48 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 345, 1))) = uint8(v48)
	goto L17
L19:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v53 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	return int32(1)
L22:
	;
	F_FreeDer(m, l0+int32(388))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L7
	} else {
		goto L49
	}
L23:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v56 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v60 = base.AtomicFence(m)
	if v56&int32(3) == int32(0) {
		v109 = v59
		v110 = v56
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v109) {
		goto L40
	} else {
		goto L41
	}
L26:
	;
	if v59 == int32(0) {
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))) = uint8(v67)
	v69 = int32(1)
	v70 = v59 - v69
	v72 = v56 + v69
	if v72&int32(3) == v67 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v109 = v70
	v110 = v72
	goto L25
L29:
	;
	goto L30
L30:
	;
	if v70 == int32(0) {
		goto L22
	} else {
		goto L31
	}
L31:
	;
	v79 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))) = uint8(v79)
	v81 = int32(2)
	v82 = v59 - v81
	v84 = v56 + v81
	if v84&int32(3) == v79 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v109 = v82
	v110 = v84
	goto L25
L33:
	;
	goto L34
L34:
	;
	if v82 == int32(0) {
		goto L22
	} else {
		goto L35
	}
L35:
	;
	v91 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2, 1))) = uint8(v91)
	v93 = int32(3)
	v94 = v59 - v93
	v96 = v56 + v93
	if v96&v93 == v91 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v109 = v94
	v110 = v96
	goto L25
L37:
	;
	goto L38
L38:
	;
	if v94 == int32(0) {
		goto L22
	} else {
		goto L39
	}
L39:
	;
	v103 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 3, 1))) = uint8(v103)
	v105 = int32(4)
	v109 = v59 - v105
	v110 = v56 + v105
	goto L25
L40:
	;
	v116 = v109 & int32(-4)
	if v116 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v122 = v109
	v123 = v110
	goto L42
L42:
	;
	if v122 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	base.MemoryFill(m, v110, int32(0), v116)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v122 = v109 & int32(3)
	v123 = v110 + v116
	goto L42
L46:
	;
	v131 = base.AtomicFence(m)
	goto L22
L47:
	;
	if v122 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	base.MemoryFill(m, v123, int32(0), v122)
	goto L46
L49:
	;
	v138 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 346, 1))) = uint8(v138)
	goto L21
}
func F_wolfSSL_UseSecureRenegotiation(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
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
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-173)
L2:
	;
	goto L3
L3:
	;
	v9 = l0 + int32(4496)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v11 = F_TLSX_UseSecureRenegotiation(m, v9, v10)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v11 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v17 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v34 = v11
	goto L8
L8:
	;
	return v34
L9:
	;
	if v29 != 0 {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v19 = v17
	goto L13
L11:
	;
	goto L12
L12:
	;
	v29 = int32(0)
	goto L9
L13:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if int32(65281) == v21 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	v29 = v19
	goto L9
L16:
	;
	goto L17
L17:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	if v23 != 0 {
		v19 = v23
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L14
L19:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4))) = v30
	goto L21
L20:
	;
	goto L21
L21:
	;
	v34 = int32(1)
	goto L8
}
func F_wolfSSL_check_domain_name(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	if l0 == int32(0) {
		return int32(0)
	} else {
		if l1 == int32(0) {
			return int32(0)
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
			if v9 != 0 {
				F_wolfSSL_Free(m, v9)
				mBase = m.M
				v13 = m.ExcPending
				if v13 != 0 {
					return int32(0)
				} else {
					v14 = F_strlen(m, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v14
					v18 = F_wolfSSL_Malloc(m, v14+int32(1))
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4))) = v18
						if v18 != 0 {
							v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
							if v21 != 0 {
								base.MemoryCopy(m, v18, l1, v21)
							} else {
							}
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
							v25 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v23)), 0, 1))) = uint8(v25)
							return int32(1)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(-303)
							return int32(0)
						}
					}
				}
			} else {
				v14 = F_strlen(m, l1)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v14
				v18 = F_wolfSSL_Malloc(m, v14+int32(1))
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4))) = v18
					if v18 != 0 {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
						if v21 != 0 {
							base.MemoryCopy(m, v18, l1, v21)
						} else {
						}
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
						v25 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v23)), 0, 1))) = uint8(v25)
						return int32(1)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(-303)
						return int32(0)
					}
				}
			}
		}
	}
}
func F_wolfSSL_curve_is_disabled(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	if base.Ui32(int32(255)) < base.Ui32(l1) {
		return int32(0)
	} else {
		if base.Ui32(int32(46)) < base.Ui32(l1) {
			return int32(1)
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 908, 4)))
			if base.Ui32(int32(32)) <= base.Ui32(l1) {
				return int32(base.Ui32(v11)>>(uint(l1-int32(32))%32)) & int32(1)
			} else {
				return int32(base.Ui32(v11)>>(uint(l1)%32)) & int32(1)
			}
		}
	}
}
func F_wolfSSL_dtls(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
		return int32(base.Ui32(v6)>>(uint(int32(22))%32)) & int32(1)
	}
}
func F_wolfSSL_get0_param(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 904, 4)))
		return v6
	}
}
func F_wolfSSL_get_alert_history(m *base.Module, l0 int32, l1 int32) int32 {
	var v8, v8__h uint64
	_, _ = v8, v8__h
	if l0 == int32(0) {
	} else {
		if l1 == int32(0) {
		} else {
			base.Simd_p_fx508(m, l0, l1)
		}
	}
	return int32(1)
}
func F_wolfSSL_get_read_ahead(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 916, 1))))
		return v6
	}
}
func F_wolfSSL_get_signature_type_nid(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	v3 = int32(0)
	if l0 == v3 {
		v25 = v3
	} else {
		if l1 == int32(0) {
			v25 = v3
		} else {
			v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))))
			if base.Ui32(int32(19)) < base.Ui32(v8) {
				v25 = v3
			} else {
				if int32(base.Ui32(int32(784143))>>(uint(v8)%32))&int32(1) == int32(0) {
					v25 = v3
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8<<(uint(int32(2))%32)+int32(15930780))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v21
					v25 = int32(1)
				}
			}
		}
	}
	return v25
}
func F_wolfSSL_i2s_ASN1_STRING(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	v3 = int32(0)
	if l1 == v3 {
		v83 = v3
		return v83
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
		if v11 == int32(0) {
			v83 = v3
			return v83
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
			if v14 == int32(0) {
				v18 = F_wolfSSL_Malloc(m, int32(1))
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					if v18 == int32(0) {
						v83 = v3
						return v83
					} else {
						v24 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v24)
						return v18
					}
				}
			} else {
				v29 = F_wolfSSL_Malloc(m, v14*int32(3))
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					if v29 == int32(0) {
						v83 = v3
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
						if int32(0) < v33 {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
							v38 = v29
							v40 = int32(0)
							for {
								v45 = int32(1)
								v47 = int32(15929504)
								v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v36)), 0, 1))))
								v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v49&int32(15))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v45)), 0, 1))) = uint8(v53)
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(base.Ui32(v49)>>(uint(int32(4))%32)))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v58)
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
								if v40 < v64-v45 {
									v68 = int32(58)
								} else {
									v68 = int32(0)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(2))), 0, 1))) = uint8(v68)
								v73 = v40 + int32(1)
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
								if v73 < v74 {
									v38 = v38 + int32(3)
									v40 = v73
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						v83 = v29
					}
					return v83
				}
			}
		}
	}
}
func F_wolfSSL_read_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
		if v10 != 0 {
			m.T0[v10].(func(*base.Module, int32, int32, int32))(m, l0, int32(4), int32(1))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(4)
				if l1 == int32(0) {
					return int32(0)
				} else {
					v24 = F_ReceiveData(m, l0, l1, l2, int32(0))
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						v26 = int32(0)
						v27 = base.B2i32(v26 < v24)
						if l3 == v26 {
							v34 = v27
						} else {
							if v24 <= int32(0) {
								v34 = v27
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v24
								v34 = int32(1)
							}
						}
						return v34
					}
				}
			}
		} else {
			if l1 == int32(0) {
				return int32(0)
			} else {
				v24 = F_ReceiveData(m, l0, l1, l2, int32(0))
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					v26 = int32(0)
					v27 = base.B2i32(v26 < v24)
					if l3 == v26 {
						v34 = v27
					} else {
						if v24 <= int32(0) {
							v34 = v27
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v24
							v34 = int32(1)
						}
					}
					return v34
				}
			}
		}
	}
}
func F_wolfSSL_send(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	v7 = int32(-173)
	if l0 == int32(0) {
		v31 = v7
		return v31
	} else {
		if l1 == int32(0) {
			v31 = v7
			return v31
		} else {
			if l2 < int32(0) {
				v31 = v7
				return v31
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 4))) = l3
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
				if v16 != 0 {
					m.T0[v16].(func(*base.Module, int32, int32, int32))(m, l0, int32(8), int32(1))
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(8)
						v25 = F_SendData(m, l0, l1, l2)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 4))) = v14
							v31 = v25 | v25>>(uint(int32(31))%32)
							return v31
						}
					}
				} else {
					v25 = F_SendData(m, l0, l1, l2)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 4))) = v14
						v31 = v25 | v25>>(uint(int32(31))%32)
						return v31
					}
				}
			}
		}
	}
}
func F_wolfSSL_set1_groups(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v196 int32
	_ = v196
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	if l2 == v4 {
		v267 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(48)
	return v267
L2:
	;
	if int32(10) < l2 {
		v267 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if int32(0) < l2 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v20 = l1
	v23 = v11
	v26 = l2
	goto L7
L5:
	;
	goto L6
L6:
	;
	v255 = F_wolfSSL_set_groups(m, l0, v11, l2)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L187
	} else {
		goto L188
	}
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v28 = int32(65535)
	v34 = (v27&v28 - int32(15)) & v28
	if base.Ui32(v34) <= base.Ui32(int32(245)) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L6
L9:
	;
	if v40 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(15930416))), 0, 1))))
	v40 = v39
	goto L12
L11:
	;
	v40 = int32(0)
	goto L12
L12:
	;
	goto L9
L13:
	;
	switch int32(3) {
	case 0:
		goto L32
	case 1:
		goto L31
	case 2:
		goto L30
	case 3:
		goto L29
	case 4:
		goto L28
	default:
		v221 = int32(-1)
		goto L17
	case 6:
		goto L27
	case 7:
		goto L26
	case 8:
		goto L25
	case 9:
		goto L24
	case 10:
		goto L23
	case 11:
		goto L22
	case 12:
		goto L20
	case 13:
		goto L19
	case 14:
		goto L21
	}
L14:
	;
	v239 = v27
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v239
	v241 = int32(4)
	v246 = v26 - int32(1)
	if v246 != 0 {
		v20 = v20 + v241
		v23 = v23 + v241
		v26 = v246
		goto L7
	} else {
		goto L186
	}
L16:
	;
	switch v223 - int32(2131000840) {
	case 0:
		goto L181
	case 1:
		goto L182
	case 2:
		v234 = int32(21)
		goto L179
	default:
		goto L183
	}
L17:
	;
	v223 = v221
	goto L16
L18:
	;
	v221 = int32(-1)
	goto L17
L19:
	;
	if v27 <= int32(33260063) {
		goto L164
	} else {
		goto L165
	}
L20:
	;
	switch v27 - int32(2142468823) {
	case 0, 12:
		v221 = v27
		goto L17
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L18
	default:
		goto L162
	}
L21:
	;
	if base.Ui32(int32(3)) <= base.Ui32(v27-int32(1)) {
		goto L18
	} else {
		goto L161
	}
L22:
	;
	v196 = int32(2092332078)
	if v27 != v196 {
		goto L18
	} else {
		goto L160
	}
L23:
	;
	if v27 <= int32(117571885) {
		goto L149
	} else {
		goto L150
	}
L24:
	;
	if v27 != int32(73) {
		goto L18
	} else {
		goto L148
	}
L25:
	;
	if v27 != int32(75) {
		goto L18
	} else {
		goto L147
	}
L26:
	;
	if v27 == int32(179) {
		goto L141
	} else {
		goto L142
	}
L27:
	;
	if v27 <= int32(2145394089) {
		goto L107
	} else {
		goto L108
	}
L28:
	;
	switch v27 - int32(66) {
	case 0:
		goto L103
	case 1:
		goto L102
	default:
		goto L104
	}
L29:
	;
	switch v27 - int32(704) {
	case 0:
		goto L93
	case 1:
		goto L92
	case 2:
		goto L91
	case 3:
		goto L90
	case 4:
		goto L84
	case 5:
		goto L89
	case 6:
		goto L88
	case 7:
		goto L83
	case 8:
		goto L82
	case 9:
		goto L87
	case 10:
		goto L81
	case 11:
		goto L86
	case 12:
		goto L85
	default:
		goto L94
	}
L30:
	;
	if v27 == int32(18) {
		goto L68
	} else {
		goto L69
	}
L31:
	;
	if v27 <= int32(415) {
		goto L58
	} else {
		goto L59
	}
L32:
	;
	if v27 <= int32(1095) {
		goto L42
	} else {
		goto L43
	}
L33:
	;
	v223 = int32(2092137200)
	goto L16
L34:
	;
	v223 = int32(2092137203)
	goto L16
L35:
	;
	v223 = int32(2092137202)
	goto L16
L36:
	;
	v223 = int32(2092137213)
	goto L16
L37:
	;
	v223 = int32(2092137209)
	goto L16
L38:
	;
	v223 = int32(2092137208)
	goto L16
L39:
	;
	v223 = int32(2092137211)
	goto L16
L40:
	;
	v223 = int32(2092137214)
	goto L16
L41:
	;
	if v27 != int32(64) {
		goto L18
	} else {
		goto L47
	}
L42:
	;
	switch v27 - int32(672) {
	case 0:
		goto L39
	case 1:
		goto L38
	case 2:
		goto L37
	case 3:
		goto L40
	default:
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	switch v27 - int32(1096) {
	case 0:
		goto L36
	case 1:
		goto L35
	case 2:
		goto L34
	case 3:
		goto L33
	default:
		goto L18
	}
L45:
	;
	if v27 != int32(40) {
		goto L41
	} else {
		goto L46
	}
L46:
	;
	v223 = int32(55217117)
	goto L16
L47:
	;
	v223 = int32(2097410353)
	goto L16
L48:
	;
	v223 = int32(1246462487)
	goto L16
L49:
	;
	v223 = int32(1296794135)
	goto L16
L50:
	;
	v223 = int32(1280016919)
	goto L16
L51:
	;
	v223 = int32(1330348567)
	goto L16
L52:
	;
	if v27 != int32(416) {
		goto L18
	} else {
		goto L67
	}
L53:
	;
	v223 = int32(2025223215)
	goto L16
L54:
	;
	v223 = int32(2025223214)
	goto L16
L55:
	;
	v223 = int32(2025223209)
	goto L16
L56:
	;
	v223 = int32(2025223212)
	goto L16
L57:
	;
	v223 = int32(2025223207)
	goto L16
L58:
	;
	if v27 == int32(9) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	switch v27 - int32(668) {
	case 0:
		goto L55
	case 1:
		goto L54
	case 2:
		goto L53
	case 3:
		goto L56
	default:
		goto L66
	}
L61:
	;
	v223 = int32(2025223200)
	goto L16
L62:
	;
	goto L63
L63:
	;
	if v27 == int32(65) {
		goto L57
	} else {
		goto L64
	}
L64:
	;
	if v27 != int32(99) {
		goto L18
	} else {
		goto L65
	}
L65:
	;
	v223 = int32(2025223206)
	goto L16
L66:
	;
	switch v27 - int32(793) {
	case 0:
		goto L51
	case 1:
		goto L50
	case 2:
		goto L49
	case 3:
		goto L48
	default:
		goto L52
	}
L67:
	;
	v223 = int32(826901015)
	goto L16
L68:
	;
	v97 = int32(826901527)
	goto L70
L69:
	;
	v97 = int32(-1)
	goto L70
L70:
	;
	if v27 == int32(16) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v100 = int32(2025223203)
	goto L73
L72:
	;
	v100 = v97
	goto L73
L73:
	;
	v223 = v100
	goto L16
L74:
	;
	v223 = int32(2113786843)
	goto L16
L75:
	;
	v223 = int32(2113786845)
	goto L16
L76:
	;
	v223 = int32(2113786847)
	goto L16
L77:
	;
	v223 = int32(2113786833)
	goto L16
L78:
	;
	v223 = int32(2113786835)
	goto L16
L79:
	;
	v223 = int32(2113786837)
	goto L16
L80:
	;
	v223 = int32(2113786839)
	goto L16
L81:
	;
	v223 = int32(2131000865)
	goto L16
L82:
	;
	v223 = int32(2131000843)
	goto L16
L83:
	;
	v223 = int32(2131000884)
	goto L16
L84:
	;
	v223 = int32(2131000866)
	goto L16
L85:
	;
	v223 = int32(2131000840)
	goto L16
L86:
	;
	v223 = int32(2131000841)
	goto L16
L87:
	;
	v223 = int32(2131000842)
	goto L16
L88:
	;
	v223 = int32(2131000885)
	goto L16
L89:
	;
	v223 = int32(2131000867)
	goto L16
L90:
	;
	v223 = int32(2131000886)
	goto L16
L91:
	;
	v223 = int32(2131000887)
	goto L16
L92:
	;
	v223 = int32(2131000876)
	goto L16
L93:
	;
	v223 = int32(2131000877)
	goto L16
L94:
	;
	switch v27 - int32(409) {
	case 0:
		v221 = int32(1330218263)
		goto L17
	case 1:
		goto L100
	case 2:
		goto L99
	case 3:
		goto L98
	case 4:
		goto L97
	case 5, 7, 8:
		goto L18
	case 6:
		goto L95
	case 9:
		goto L96
	default:
		goto L101
	}
L95:
	;
	v223 = int32(1229554967)
	goto L16
L96:
	;
	v223 = int32(1212777751)
	goto L16
L97:
	;
	v223 = int32(1263109399)
	goto L16
L98:
	;
	v223 = int32(1246332183)
	goto L16
L99:
	;
	v223 = int32(1296663831)
	goto L16
L100:
	;
	v223 = int32(1279886615)
	goto L16
L101:
	;
	switch v27 - int32(921) {
	case 0:
		goto L80
	default:
		goto L18
	case 2:
		goto L79
	case 4:
		goto L78
	case 6:
		goto L77
	case 8:
		goto L76
	case 10:
		goto L75
	case 12:
		goto L74
	}
L102:
	;
	v223 = int32(21728221)
	goto L16
L103:
	;
	v223 = int32(2097410348)
	goto L16
L104:
	;
	switch v27 - int32(2142468844) {
	case 0, 12:
		v221 = v27
		goto L17
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L18
	default:
		goto L105
	}
L105:
	;
	if v27 != int32(2142468816) {
		goto L18
	} else {
		goto L106
	}
L106:
	;
	v221 = v27
	goto L17
L107:
	;
	if v27 <= int32(2145000873) {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	goto L109
L109:
	;
	if v27 <= int32(2146311593) {
		goto L124
	} else {
		goto L125
	}
L110:
	;
	if v27 == int32(67109166) {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	goto L112
L112:
	;
	if v27 == int32(2145000874) {
		goto L117
	} else {
		goto L118
	}
L113:
	;
	v223 = v27
	goto L16
L114:
	;
	goto L115
L115:
	;
	if v27 != int32(2143886762) {
		goto L18
	} else {
		goto L116
	}
L116:
	;
	v221 = v27
	goto L17
L117:
	;
	v223 = v27
	goto L16
L118:
	;
	goto L119
L119:
	;
	if v27 == int32(2145131946) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v223 = v27
	goto L16
L121:
	;
	goto L122
L122:
	;
	if v27 != int32(2145328554) {
		goto L18
	} else {
		goto L123
	}
L123:
	;
	v221 = v27
	goto L17
L124:
	;
	if v27 == int32(2145394090) {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	goto L126
L126:
	;
	if v27 == int32(2146311594) {
		goto L134
	} else {
		goto L135
	}
L127:
	;
	v223 = v27
	goto L16
L128:
	;
	goto L129
L129:
	;
	if v27 == int32(2145459626) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v223 = v27
	goto L16
L131:
	;
	goto L132
L132:
	;
	if v27 != int32(2146180522) {
		goto L18
	} else {
		goto L133
	}
L133:
	;
	v221 = v27
	goto L17
L134:
	;
	v223 = v27
	goto L16
L135:
	;
	goto L136
L136:
	;
	if v27 == int32(2146442666) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v223 = v27
	goto L16
L138:
	;
	goto L139
L139:
	;
	if v27 != int32(2146508202) {
		goto L18
	} else {
		goto L140
	}
L140:
	;
	v221 = v27
	goto L17
L141:
	;
	v175 = int32(120652078)
	goto L143
L142:
	;
	v175 = int32(-1)
	goto L143
L143:
	;
	if v27 == int32(178) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v178 = int32(70320430)
	goto L146
L145:
	;
	v178 = v175
	goto L146
L146:
	;
	v223 = v178
	goto L16
L147:
	;
	v223 = int32(14622122)
	goto L16
L148:
	;
	v223 = int32(17367342)
	goto L16
L149:
	;
	if v27 == int32(76) {
		goto L152
	} else {
		goto L153
	}
L150:
	;
	goto L151
L151:
	;
	if v27 == int32(201457966) {
		goto L156
	} else {
		goto L157
	}
L152:
	;
	v223 = int32(14294442)
	goto L16
L153:
	;
	goto L154
L154:
	;
	if v27 != int32(67240238) {
		goto L18
	} else {
		goto L155
	}
L155:
	;
	v221 = v27
	goto L17
L156:
	;
	v223 = v27
	goto L16
L157:
	;
	goto L158
L158:
	;
	if v27 != int32(117571886) {
		goto L18
	} else {
		goto L159
	}
L159:
	;
	v221 = v27
	goto L17
L160:
	;
	v221 = v196
	goto L17
L161:
	;
	v221 = v27
	goto L17
L162:
	;
	if v27 != int32(2142468863) {
		goto L18
	} else {
		goto L163
	}
L163:
	;
	v221 = v27
	goto L17
L164:
	;
	if v27 == int32(33259552) {
		goto L167
	} else {
		goto L168
	}
L165:
	;
	goto L166
L166:
	;
	if v27 == int32(33260064) {
		goto L171
	} else {
		goto L172
	}
L167:
	;
	v223 = v27
	goto L16
L168:
	;
	goto L169
L169:
	;
	if v27 != int32(33259808) {
		goto L18
	} else {
		goto L170
	}
L170:
	;
	v221 = v27
	goto L17
L171:
	;
	v223 = v27
	goto L16
L172:
	;
	goto L173
L173:
	;
	if v27 == int32(33260320) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v223 = v27
	goto L16
L175:
	;
	goto L176
L176:
	;
	if v27 == int32(1875195472) {
		v221 = v27
		goto L17
	} else {
		goto L177
	}
L177:
	;
	goto L18
L178:
	;
	if v236 == int32(0) {
		v267 = v4
		goto L1
	} else {
		goto L185
	}
L179:
	;
	v236 = v234
	goto L178
L180:
	;
	v234 = int32(0)
	goto L179
L181:
	;
	v236 = int32(25)
	goto L178
L182:
	;
	v236 = int32(24)
	goto L178
L183:
	;
	if v223 != int32(1229554967) {
		goto L180
	} else {
		goto L184
	}
L184:
	;
	v236 = int32(23)
	goto L178
L185:
	;
	v239 = v236
	goto L15
L186:
	;
	goto L8
L187:
	;
	return int32(0)
L188:
	;
	v267 = base.B2i32(v255 == int32(1))
	goto L1
}
func F_wolfSSL_set_rbio(m *base.Module, l0 int32, l1 int32) {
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
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	if l0 == int32(0) {
		return
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4)))
		if v6 != 0 {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
			if v7 != 0 {
				v8 = F_wolfSSL_BIO_free(m, v6)
				mBase = m.M
				v9 = m.ExcPending
				if v9 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = int32(0)
					if l1 == int32(0) {
					} else {
						v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
						if v14&int32(2) != 0 {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v14 | int32(2)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = l1
					v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
					if v22&int32(1) == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = int32(716)
					} else {
					}
					if l1 == int32(0) {
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v31 | int32(20)
					}
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = int32(0)
				if l1 == int32(0) {
				} else {
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
					if v14&int32(2) != 0 {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v14 | int32(2)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = l1
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
				if v22&int32(1) == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = int32(716)
				} else {
				}
				if l1 == int32(0) {
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v31 | int32(20)
				}
				return
			}
		} else {
			if l1 == int32(0) {
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
				if v14&int32(2) != 0 {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v14 | int32(2)
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = l1
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v22&int32(1) == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = int32(716)
			} else {
			}
			if l1 == int32(0) {
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v31 | int32(20)
			}
			return
		}
	}
}
func F_wolfSSL_set_timeout(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(-173)
	} else {
		if l1 != 0 {
			v8 = l1
		} else {
			v8 = int32(500)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 468, 4))) = v8
		return int32(1)
	}
}
func F_wolfSSL_set_tmp_dh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v334 int32
	_ = v334
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v468 int32
	_ = v468
	var v479 int32
	_ = v479
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v517 int32
	_ = v517
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v614 int32
	_ = v614
	var v620 int32
	_ = v620
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v652 int32
	_ = v652
	var v669 int32
	_ = v669
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v712 int32
	_ = v712
	var v717 int32
	_ = v717
	var v723 int32
	_ = v723
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v749 int32
	_ = v749
	var v755 int32
	_ = v755
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v787 int32
	_ = v787
	var v792 int32
	_ = v792
	var v803 int32
	_ = v803
	var v814 int32
	_ = v814
	var v836 int32
	_ = v836
	var v840 int32
	_ = v840
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v848 int32
	_ = v848
	var v852 int32
	_ = v852
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v865 int32
	_ = v865
	v8 = int32(-173)
	if l0 == int32(0) {
		v865 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v865
L2:
	;
	if l1 == int32(0) {
		v865 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = int32(-1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v15 == int32(0) {
		v84 = v13
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v85 == int32(0) {
		v865 = v13
		goto L1
	} else {
		goto L27
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	if v19 == int32(0) {
		v84 = int32(-1)
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v22 = int32(0)
	if v19 == v22 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v84 = v82
	goto L4
L8:
	;
	v82 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))))
	if v28 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v82 = (v72 + int32(7)) >> (uint(int32(3)) % 32)
	goto L7
L12:
	;
	v72 = v22
	goto L11
L13:
	;
	goto L14
L14:
	;
	v40 = v28<<(uint(int32(2))%32) + v19 + int32(4)
	v42 = v28 << (uint(int32(5)) % 32)
	v43 = v28 + int32(1)
	goto L16
L15:
	;
	if base.Ui32(v44) <= base.Ui32(int32(65535)) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v44 != 0 {
		goto L15
	} else {
		goto L18
	}
L17:
	;
	v72 = int32(0)
	goto L11
L18:
	;
	v50 = v43 - int32(1)
	if int32(2) <= v50 {
		v40 = v40 - int32(4)
		v42 = v42 - int32(32)
		v43 = v50
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v72 = v42 - base.I32_clz(v44)
	goto L11
L21:
	;
	goto L22
L22:
	;
	if v44 < int32(0) {
		v72 = v42
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v61 = v44
	v62 = v42
	goto L24
L24:
	;
	v64 = int32(1)
	v65 = v62 - v64
	v67 = v61 << (uint(v64) % 32)
	if int32(0) <= v67 {
		v61 = v67
		v62 = v65
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v72 = v65
	goto L11
L26:
	;
	goto L25
L27:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v88 == int32(0) {
		v865 = v13
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v91 = int32(0)
	if v88 == v91 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v84 <= int32(0) {
		v865 = v13
		goto L1
	} else {
		goto L49
	}
L30:
	;
	v151 = int32(0)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 2))))
	if v97 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v151 = (v141 + int32(7)) >> (uint(int32(3)) % 32)
	goto L29
L34:
	;
	v141 = v91
	goto L33
L35:
	;
	goto L36
L36:
	;
	v109 = v97<<(uint(int32(2))%32) + v88 + int32(4)
	v111 = v97 << (uint(int32(5)) % 32)
	v112 = v97 + int32(1)
	goto L38
L37:
	;
	if base.Ui32(v113) <= base.Ui32(int32(65535)) {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	if v113 != 0 {
		goto L37
	} else {
		goto L40
	}
L39:
	;
	v141 = int32(0)
	goto L33
L40:
	;
	v119 = v112 - int32(1)
	if int32(2) <= v119 {
		v109 = v109 - int32(4)
		v111 = v111 - int32(32)
		v112 = v119
		goto L38
	} else {
		goto L41
	}
L41:
	;
	goto L39
L42:
	;
	v141 = v111 - base.I32_clz(v113)
	goto L33
L43:
	;
	goto L44
L44:
	;
	if v113 < int32(0) {
		v141 = v111
		goto L33
	} else {
		goto L45
	}
L45:
	;
	v130 = v113
	v131 = v111
	goto L46
L46:
	;
	v133 = int32(1)
	v134 = v131 - v133
	v136 = v130 << (uint(v133) % 32)
	if int32(0) <= v136 {
		v130 = v136
		v131 = v134
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v141 = v134
	goto L33
L48:
	;
	goto L47
L49:
	;
	if v151 <= int32(0) {
		v865 = v13
		goto L1
	} else {
		goto L50
	}
L50:
	;
	v156 = F_wolfSSL_Malloc(m, v84)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	return int32(0)
L52:
	;
	v160 = F_wolfSSL_Malloc(m, v151)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	if v156 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	if v160 != 0 {
		goto L212
	} else {
		goto L213
	}
L55:
	;
	F_wolfSSL_Free(m, v156)
	mBase = m.M
	v856 = m.ExcPending
	if v856 != 0 {
		goto L51
	} else {
		goto L211
	}
L56:
	;
	v848 = int32(-125)
	if v156 == int32(0) {
		v858 = v848
		goto L54
	} else {
		goto L210
	}
L57:
	;
	if v160 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v166 = int32(-1)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v168 == int32(0) {
		v504 = v166
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v505 == int32(0) {
		v852 = v166
		goto L55
	} else {
		goto L133
	}
L60:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4)))
	if v172 == int32(0) {
		v504 = int32(-1)
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v176 = int32(0)
	if v172 == v176 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4)))
	v238 = int32(0)
	v250 = int32(-98)
	if v237 == v238 {
		v479 = v250
		goto L83
	} else {
		goto L84
	}
L63:
	;
	v236 = int32(0)
	goto L62
L64:
	;
	goto L65
L65:
	;
	v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 2))))
	if v182 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v236 = (v226 + int32(7)) >> (uint(int32(3)) % 32)
	goto L62
L67:
	;
	v226 = v176
	goto L66
L68:
	;
	goto L69
L69:
	;
	v194 = v182<<(uint(int32(2))%32) + v172 + int32(4)
	v196 = v182 << (uint(int32(5)) % 32)
	v197 = v182 + int32(1)
	goto L71
L70:
	;
	if base.Ui32(v198) <= base.Ui32(int32(65535)) {
		goto L75
	} else {
		goto L76
	}
L71:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	if v198 != 0 {
		goto L70
	} else {
		goto L73
	}
L72:
	;
	v226 = int32(0)
	goto L66
L73:
	;
	v204 = v197 - int32(1)
	if int32(2) <= v204 {
		v194 = v194 - int32(4)
		v196 = v196 - int32(32)
		v197 = v204
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	v226 = v196 - base.I32_clz(v198)
	goto L66
L76:
	;
	goto L77
L77:
	;
	if v198 < int32(0) {
		v226 = v196
		goto L66
	} else {
		goto L78
	}
L78:
	;
	v215 = v198
	v216 = v196
	goto L79
L79:
	;
	v218 = int32(1)
	v219 = v216 - v218
	v221 = v215 << (uint(v218) % 32)
	if int32(0) <= v221 {
		v215 = v221
		v216 = v219
		goto L79
	} else {
		goto L81
	}
L80:
	;
	v226 = v219
	goto L66
L81:
	;
	goto L80
L82:
	;
	if v501 != 0 {
		goto L130
	} else {
		goto L131
	}
L83:
	;
	v501 = v479
	goto L82
L84:
	;
	v253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 2))))
	if v253 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	if v156 == int32(0) {
		v479 = v250
		goto L83
	} else {
		goto L101
	}
L86:
	;
	v317 = v238
	goto L85
L87:
	;
	goto L88
L88:
	;
	v267 = v253 << (uint(int32(5)) % 32)
	v268 = v253 + int32(1)
	v269 = v253<<(uint(int32(2))%32) + v237 + int32(4)
	goto L90
L89:
	;
	if base.Ui32(v279) <= base.Ui32(int32(65535)) {
		goto L94
	} else {
		goto L95
	}
L90:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	if v279 != 0 {
		goto L89
	} else {
		goto L92
	}
L91:
	;
	v317 = int32(0)
	goto L85
L92:
	;
	v285 = v268 - int32(1)
	if int32(2) <= v285 {
		v267 = v267 - int32(32)
		v268 = v285
		v269 = v269 - int32(4)
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	v317 = v267 - base.I32_clz(v279)
	goto L85
L95:
	;
	goto L96
L96:
	;
	if v279 < int32(0) {
		v317 = v267
		goto L85
	} else {
		goto L97
	}
L97:
	;
	v297 = v267
	v300 = v279
	goto L98
L98:
	;
	v309 = int32(1)
	v310 = v297 - v309
	v312 = v300 << (uint(v309) % 32)
	if int32(0) <= v312 {
		v297 = v310
		v300 = v312
		goto L98
	} else {
		goto L100
	}
L99:
	;
	v317 = v310
	goto L85
L100:
	;
	goto L99
L101:
	;
	v334 = (v317 + int32(7)) >> (uint(int32(3)) % 32)
	if v334 < int32(0) {
		v479 = v250
		goto L83
	} else {
		goto L102
	}
L102:
	;
	if v334 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v468 = int32(0)
	if v457 == v468 {
		v479 = v468
		goto L83
	} else {
		goto L129
	}
L104:
	;
	if v334 != 0 {
		v457 = v334
		goto L103
	} else {
		goto L128
	}
L105:
	;
	if v253 == int32(0) {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v334-int32(1))), 0, 1))) = uint8(v345)
	v348 = int32(base.Ui32(v345) >> (uint(int32(8)) % 32))
	v349 = int32(2)
	v352 = int32(base.Ui32(v334+v349) >> (uint(v349) % 32))
	if v352 != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v444 = int32(-98)
	if v434 != 0 {
		goto L122
	} else {
		goto L123
	}
L108:
	;
	v361 = int32(0)
	v365 = v361
	v367 = v348
	v368 = v345
	v369 = v361
	v371 = int32(-1)
	v372 = v156 - int32(5)
	goto L111
L109:
	;
	v420 = v348
	goto L110
L110:
	;
	v434 = v420
	v436 = v352
	goto L107
L111:
	;
	v377 = v334 + v372
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+int32(3))), 0, 1))) = uint8(v367)
	v382 = int32(base.Ui32(v368) >> (uint(int32(16)) % 32))
	if v365 == v334-int32(2) {
		v434 = v382
		v436 = v369
		goto L107
	} else {
		goto L113
	}
L112:
	;
	v420 = v414
	goto L110
L113:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+int32(2))), 0, 1))) = uint8(v382)
	v388 = int32(base.Ui32(v368) >> (uint(int32(24)) % 32))
	if base.Ui32(v334+v371) < base.Ui32(int32(3)) {
		v434 = v388
		v436 = v369
		goto L107
	} else {
		goto L114
	}
L114:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+int32(1))), 0, 1))) = uint8(v388)
	if v365 == v334-int32(4) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v434 = int32(0)
	v436 = v369
	goto L107
L116:
	;
	goto L117
L117:
	;
	v398 = v369 + int32(1)
	v399 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 2))))
	if base.Ui32(v399) <= base.Ui32(v398) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v457 = v334 - v365 - int32(4)
	goto L103
L119:
	;
	goto L120
L120:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+(v237+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))) = uint8(v405)
	v407 = int32(4)
	v414 = int32(base.Ui32(v405) >> (uint(int32(8)) % 32))
	if v398 != v352 {
		v365 = v365 + v407
		v367 = v414
		v368 = v405
		v369 = v398
		v371 = v371 - v407
		v372 = v372 - v407
		goto L111
	} else {
		goto L121
	}
L121:
	;
	goto L112
L122:
	;
	v447 = v444
	goto L124
L123:
	;
	v447 = int32(0)
	goto L124
L124:
	;
	v448 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 2))))
	if base.Ui32(v436) < base.Ui32(v448-int32(1)) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v452 = v444
	goto L127
L126:
	;
	v452 = v447
	goto L127
L127:
	;
	v501 = v452
	goto L82
L128:
	;
	v501 = int32(0)
	goto L82
L129:
	;
	base.MemoryFill(m, v156, int32(0), v457)
	v479 = v468
	goto L83
L130:
	;
	v502 = int32(-1)
	goto L132
L131:
	;
	v502 = v236
	goto L132
L132:
	;
	v504 = v502
	goto L59
L133:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4, 4)))
	if v508 == int32(0) {
		v852 = v166
		goto L55
	} else {
		goto L134
	}
L134:
	;
	v511 = int32(0)
	if v508 == v511 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4, 4)))
	v573 = int32(0)
	v585 = int32(-98)
	if v572 == v573 {
		v814 = v585
		goto L156
	} else {
		goto L157
	}
L136:
	;
	v571 = int32(0)
	goto L135
L137:
	;
	goto L138
L138:
	;
	v517 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 2))))
	if v517 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v571 = (v561 + int32(7)) >> (uint(int32(3)) % 32)
	goto L135
L140:
	;
	v561 = v511
	goto L139
L141:
	;
	goto L142
L142:
	;
	v529 = v517<<(uint(int32(2))%32) + v508 + int32(4)
	v531 = v517 << (uint(int32(5)) % 32)
	v532 = v517 + int32(1)
	goto L144
L143:
	;
	if base.Ui32(v533) <= base.Ui32(int32(65535)) {
		goto L148
	} else {
		goto L149
	}
L144:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 4)))
	if v533 != 0 {
		goto L143
	} else {
		goto L146
	}
L145:
	;
	v561 = int32(0)
	goto L139
L146:
	;
	v539 = v532 - int32(1)
	if int32(2) <= v539 {
		v529 = v529 - int32(4)
		v531 = v531 - int32(32)
		v532 = v539
		goto L144
	} else {
		goto L147
	}
L147:
	;
	goto L145
L148:
	;
	v561 = v531 - base.I32_clz(v533)
	goto L139
L149:
	;
	goto L150
L150:
	;
	if v533 < int32(0) {
		v561 = v531
		goto L139
	} else {
		goto L151
	}
L151:
	;
	v550 = v533
	v551 = v531
	goto L152
L152:
	;
	v553 = int32(1)
	v554 = v551 - v553
	v556 = v550 << (uint(v553) % 32)
	if int32(0) <= v556 {
		v550 = v556
		v551 = v554
		goto L152
	} else {
		goto L154
	}
L153:
	;
	v561 = v554
	goto L139
L154:
	;
	goto L153
L155:
	;
	if v504 <= int32(0) {
		v852 = v166
		goto L55
	} else {
		goto L203
	}
L156:
	;
	v836 = v814
	goto L155
L157:
	;
	v588 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 2))))
	if v588 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	if v160 == int32(0) {
		v814 = v585
		goto L156
	} else {
		goto L174
	}
L159:
	;
	v652 = v573
	goto L158
L160:
	;
	goto L161
L161:
	;
	v602 = v588 << (uint(int32(5)) % 32)
	v603 = v588 + int32(1)
	v604 = v588<<(uint(int32(2))%32) + v572 + int32(4)
	goto L163
L162:
	;
	if base.Ui32(v614) <= base.Ui32(int32(65535)) {
		goto L167
	} else {
		goto L168
	}
L163:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4)))
	if v614 != 0 {
		goto L162
	} else {
		goto L165
	}
L164:
	;
	v652 = int32(0)
	goto L158
L165:
	;
	v620 = v603 - int32(1)
	if int32(2) <= v620 {
		v602 = v602 - int32(32)
		v603 = v620
		v604 = v604 - int32(4)
		goto L163
	} else {
		goto L166
	}
L166:
	;
	goto L164
L167:
	;
	v652 = v602 - base.I32_clz(v614)
	goto L158
L168:
	;
	goto L169
L169:
	;
	if v614 < int32(0) {
		v652 = v602
		goto L158
	} else {
		goto L170
	}
L170:
	;
	v632 = v602
	v635 = v614
	goto L171
L171:
	;
	v644 = int32(1)
	v645 = v632 - v644
	v647 = v635 << (uint(v644) % 32)
	if int32(0) <= v647 {
		v632 = v645
		v635 = v647
		goto L171
	} else {
		goto L173
	}
L172:
	;
	v652 = v645
	goto L158
L173:
	;
	goto L172
L174:
	;
	v669 = (v652 + int32(7)) >> (uint(int32(3)) % 32)
	if v669 < int32(0) {
		v814 = v585
		goto L156
	} else {
		goto L175
	}
L175:
	;
	if v669 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	v803 = int32(0)
	if v792 == v803 {
		v814 = v803
		goto L156
	} else {
		goto L202
	}
L177:
	;
	if v669 != 0 {
		v792 = v669
		goto L176
	} else {
		goto L201
	}
L178:
	;
	if v588 == int32(0) {
		goto L177
	} else {
		goto L179
	}
L179:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v669-int32(1))), 0, 1))) = uint8(v680)
	v683 = int32(base.Ui32(v680) >> (uint(int32(8)) % 32))
	v684 = int32(2)
	v687 = int32(base.Ui32(v669+v684) >> (uint(v684) % 32))
	if v687 != 0 {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v779 = int32(-98)
	if v769 != 0 {
		goto L195
	} else {
		goto L196
	}
L181:
	;
	v696 = int32(0)
	v700 = v696
	v702 = v683
	v703 = v680
	v704 = v696
	v706 = int32(-1)
	v707 = v160 - int32(5)
	goto L184
L182:
	;
	v755 = v683
	goto L183
L183:
	;
	v769 = v755
	v771 = v687
	goto L180
L184:
	;
	v712 = v669 + v707
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712+int32(3))), 0, 1))) = uint8(v702)
	v717 = int32(base.Ui32(v703) >> (uint(int32(16)) % 32))
	if v700 == v669-int32(2) {
		v769 = v717
		v771 = v704
		goto L180
	} else {
		goto L186
	}
L185:
	;
	v755 = v749
	goto L183
L186:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712+int32(2))), 0, 1))) = uint8(v717)
	v723 = int32(base.Ui32(v703) >> (uint(int32(24)) % 32))
	if base.Ui32(v669+v706) < base.Ui32(int32(3)) {
		v769 = v723
		v771 = v704
		goto L180
	} else {
		goto L187
	}
L187:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712+int32(1))), 0, 1))) = uint8(v723)
	if v700 == v669-int32(4) {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v769 = int32(0)
	v771 = v704
	goto L180
L189:
	;
	goto L190
L190:
	;
	v733 = v704 + int32(1)
	v734 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 2))))
	if base.Ui32(v734) <= base.Ui32(v733) {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v792 = v669 - v700 - int32(4)
	goto L176
L192:
	;
	goto L193
L193:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700+(v572+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 1))) = uint8(v740)
	v742 = int32(4)
	v749 = int32(base.Ui32(v740) >> (uint(int32(8)) % 32))
	if v733 != v687 {
		v700 = v700 + v742
		v702 = v749
		v703 = v740
		v704 = v733
		v706 = v706 - v742
		v707 = v707 - v742
		goto L184
	} else {
		goto L194
	}
L194:
	;
	goto L185
L195:
	;
	v782 = v779
	goto L197
L196:
	;
	v782 = int32(0)
	goto L197
L197:
	;
	v783 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 2))))
	if base.Ui32(v771) < base.Ui32(v783-int32(1)) {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v787 = v779
	goto L200
L199:
	;
	v787 = v782
	goto L200
L200:
	;
	v836 = v787
	goto L155
L201:
	;
	v836 = int32(0)
	goto L155
L202:
	;
	base.MemoryFill(m, v160, int32(0), v792)
	v814 = v803
	goto L156
L203:
	;
	if v836 != 0 {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v840 = int32(-1)
	goto L206
L205:
	;
	v840 = v571
	goto L206
L206:
	;
	if v840 <= int32(0) {
		v852 = v166
		goto L55
	} else {
		goto L207
	}
L207:
	;
	v844 = F_wolfssl_set_tmp_dh(m, l0, v156, v504, v160, v840)
	mBase = m.M
	v845 = m.ExcPending
	if v845 != 0 {
		goto L51
	} else {
		goto L208
	}
L208:
	;
	if v844 != int32(1) {
		v852 = v844
		goto L55
	} else {
		goto L209
	}
L209:
	;
	v865 = int32(1)
	goto L1
L210:
	;
	v852 = v848
	goto L55
L211:
	;
	v858 = v852
	goto L54
L212:
	;
	F_wolfSSL_Free(m, v160)
	mBase = m.M
	v862 = m.ExcPending
	if v862 != 0 {
		goto L51
	} else {
		goto L215
	}
L213:
	;
	goto L214
L214:
	;
	v865 = v858
	goto L1
L215:
	;
	goto L214
}
func F_wolfSSL_state_string_long(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	v2 = int32(0)
	if l0 == v2 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4)))
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v12 != int32(254) {
			if v12 != int32(3) {
				v32 = int32(100)
				v33 = int32(1)
			} else {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				switch v18 {
				case 0:
					v32 = v18
					v33 = v2
				case 1:
					v32 = int32(1)
					v33 = v2
				case 2:
					v32 = int32(2)
					v33 = v2
				case 3:
					v32 = int32(3)
					v33 = v2
				case 4:
					v32 = int32(4)
					v33 = v2
				default:
					v32 = int32(100)
					v33 = int32(1)
				}
			}
		} else {
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			switch v24 - int32(252) {
			case 0:
				v32 = int32(7)
				v33 = v2
			case 1:
				v32 = int32(6)
				v33 = v2
			default:
				v32 = int32(100)
				v33 = int32(1)
			case 3:
				v32 = int32(5)
				v33 = v2
			}
		}
		v34 = int32(1)
		if v10 == v34 {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
			switch v37 {
			case 0:
				v119 = v34
			case 1:
				v119 = int32(15)
			case 2:
				v119 = int32(4)
			case 3:
				v119 = int32(2)
			case 4:
				v119 = int32(7)
			case 5:
				v119 = int32(20)
			case 6:
				v119 = int32(3)
			default:
				v119 = int32(0)
			case 8:
				v119 = int32(6)
			case 11:
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
				v47 = int32(base.Ui32(v43)>>(uint(int32(8))%32)) & int32(3)
				if v47 == int32(1) {
					v50 = int32(9)
				} else {
					v50 = int32(0)
				}
				if v47 != 0 {
					v52 = v50
				} else {
					v52 = int32(17)
				}
				v119 = v52
			case 12:
				v119 = int32(10)
			case 13:
				v119 = int32(8)
			case 14:
				v119 = int32(11)
			case 15:
				v119 = int32(19)
			case 16:
				v119 = int32(16)
			case 20:
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
				v61 = int32(base.Ui32(v57)>>(uint(int32(8))%32)) & int32(3)
				if v61 == int32(1) {
					v64 = int32(13)
				} else {
					v64 = int32(0)
				}
				if v61 != 0 {
					v66 = v64
				} else {
					v66 = int32(21)
				}
				v119 = v66
			case 22:
				v119 = int32(5)
			case 24:
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
				v74 = int32(base.Ui32(v70)>>(uint(int32(8))%32)) & int32(3)
				if v74 == int32(1) {
					v77 = int32(14)
				} else {
					v77 = int32(0)
				}
				if v74 != 0 {
					v79 = v77
				} else {
					v79 = int32(22)
				}
				v119 = v79
			case 55:
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
				v86 = int32(base.Ui32(v82)>>(uint(int32(8))%32)) & int32(3)
				if v86 == int32(1) {
					v89 = int32(12)
				} else {
					v89 = int32(0)
				}
				if v86 != 0 {
					v91 = v89
				} else {
					v91 = int32(18)
				}
				v119 = v91
			}
		} else {
			v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
			if v101&int32(3) != 0 {
				v104 = int32(826)
			} else {
				v104 = int32(825)
			}
			v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v104)), 0, 1))))
			v110 = (v106 - int32(1)) & int32(255)
			if base.Ui32(v110) < base.Ui32(int32(16)) {
				v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(15930744))), 0, 1))))
				v119 = v117
			} else {
				v119 = int32(0)
			}
		}
		if v33 != 0 {
			return int32(8953159)
		} else {
			v131 = int32(1)
			if v10 != v131 {
				v136 = int32(2)
			} else {
				v136 = int32(0)
			}
			if v10 == int32(2) {
				v139 = v131
			} else {
				v139 = v136
			}
			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119*int32(96)+int32(18527088)+v32*int32(12)+v139<<(uint(int32(2))%32))), 0, 4)))
			return v143
		}
	}
}
func F_wolfSSL_update_keys(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(-173)
	if l0 == int32(0) {
		v37 = v8
		m.G0 = v6 + int32(16)
		return v37
	} else {
		v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 14, 2))) = uint16(v11)
		v14 = v6 + int32(14)
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
		v16 = int32(3)
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
		if base.B2i32(v15 == v16)&base.B2i32(base.Ui32(v16) < base.Ui32(v18)) == int32(0) {
			v37 = v8
			m.G0 = v6 + int32(16)
			return v37
		} else {
			v26 = F_SendTls13KeyUpdate(m, l0)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				if base.Ui32(v26) <= base.Ui32(int32(1)) {
					v32 = int32(1)
				} else {
					v32 = v26
				}
				if v26 == int32(-327) {
					v35 = int32(3)
				} else {
					v35 = v32
				}
				v37 = v35
				m.G0 = v6 + int32(16)
				return v37
			}
		}
	}
}
func F_wolfSSL_want(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	if l0 == int32(0) {
		return int32(1)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
		if v9 == int32(-327) {
			v12 = int32(2)
		} else {
			v12 = int32(1)
		}
		if v9 == int32(-323) {
			v15 = int32(3)
		} else {
			v15 = v12
		}
		return v15
	}
}

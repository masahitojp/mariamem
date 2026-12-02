package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_xml_enter(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v61 int32
	_ = v61
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1032, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v14 = base.I32_div_u_s(v12, int32(24))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1032, 4))) = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v16<<(uint(int32(2))%32))), 8, 4))) = v14
	if base.Ui32(v16) <= base.Ui32(int32(254)) {
		v24 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v16 + v24
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
		v36 = F__ZN13Binary_string7reserveEmm(m, v11+int32(4), int32(24), v31<<(uint(v24)%32)+int32(512))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			if v36 == int32(0) {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
				v44 = v42 + v43
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4))) = l1 + l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = v10
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v16
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v51 + int32(24)
			} else {
			}
			v61 = base.B2i32(v36 != int32(0))
			return v61
		}
	} else {
		v61 = int32(1)
		return v61
	}
}
func F_xml_leave(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v8 = v6 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1032, 4)))
	v13 = int32(24)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v12*v13)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1032, 4))) = v16
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+v8<<(uint(int32(2))%32))), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v21*v13)), 20, 4))) = v25
	return int32(0)
}
func F_xorbuf(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v196, v196__h uint64
	_, _ = v196, v196__h
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321, v321__h uint64
	_, _ = v321, v321__h
	var v323, v323__h uint64
	_, _ = v323, v323__h
	var v324, v324__h uint64
	_, _ = v324, v324__h
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	if (l0|l1)&int32(3) == int32(0) {
		if base.Ui32(l2) < base.Ui32(int32(4)) {
			v279 = l0
			v281 = l1
		} else {
			v19 = l1 + l2&int32(-4)
			v21 = l1 + int32(4)
			if base.Ui32(v21) < base.Ui32(v19) {
				v23 = v19
			} else {
				v23 = v21
			}
			v25 = l1 ^ int32(-1)
			v26 = v23 + v25
			if base.Ui32(v26) < base.Ui32(int32(76)) {
				v252 = l0
				v254 = l1
				v261 = v252
				v263 = v254
				for {
					v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
					v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4))) = v267 ^ v268
					v271 = int32(4)
					v272 = v261 + v271
					v274 = v263 + v271
					if base.Ui32(v274) < base.Ui32(v19) {
						v261 = v272
						v263 = v274
						continue
					} else {
						break
					}
					break
				}
				v279 = v272
				v281 = v274
			} else {
				v30 = l1 + int32(4)
				if base.Ui32(v30) < base.Ui32(v19) {
					v32 = v19
				} else {
					v32 = v30
				}
				v37 = (v32+v25)&int32(-4) + int32(4)
				if base.B2i32(base.Ui32(l0) < base.Ui32(l1+v37))&base.B2i32(base.Ui32(l1) < base.Ui32(l0+v37)) != 0 {
					v252 = l0
					v254 = l1
					v261 = v252
					v263 = v254
					for {
						v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
						v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4))) = v267 ^ v268
						v271 = int32(4)
						v272 = v261 + v271
						v274 = v263 + v271
						if base.Ui32(v274) < base.Ui32(v19) {
							v261 = v272
							v263 = v274
							continue
						} else {
							break
						}
						break
					}
					v279 = v272
					v281 = v274
				} else {
					v43 = int32(2)
					v46 = int32(base.Ui32(v26)>>(uint(v43)%32)) + int32(1)
					v48 = v46 & int32(2147483644)
					v50 = v48 << (uint(v43) % 32)
					v51 = l1 + v50
					v52 = l0 + v50
					v53 = l0
					v54 = l1
					v59 = v48
					for {
						v62 = int32(0)
						base.Simd_p_fx40(m, v53, v54)
						v69 = int32(16)
						v74 = v59 - int32(4)
						if v74 != 0 {
							v53 = v53 + v69
							v54 = v54 + v69
							v59 = v74
							continue
						} else {
							break
						}
						break
					}
					if v48 == v46 {
						v279 = v52
						v281 = v51
					} else {
						v252 = v52
						v254 = v51
						v261 = v252
						v263 = v254
						for {
							v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
							v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4))) = v267 ^ v268
							v271 = int32(4)
							v272 = v261 + v271
							v274 = v263 + v271
							if base.Ui32(v274) < base.Ui32(v19) {
								v261 = v272
								v263 = v274
								continue
							} else {
								break
							}
							break
						}
						v279 = v272
						v281 = v274
					}
				}
			}
		}
		v289 = l2 & int32(3)
		v290 = v279
		v292 = v281
	} else {
		if (l0^l1)&int32(3) != 0 {
			v289 = l2
			v290 = l0
			v292 = l1
		} else {
			if l0&int32(3) == int32(0) {
				v143 = l0
				v144 = l1
				v145 = l2
			} else {
				if l2 == int32(0) {
					v143 = l0
					v144 = l1
					v145 = l2
				} else {
					v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
					v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
					v87 = v85 ^ v86
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v87)
					v89 = int32(1)
					v90 = l2 - v89
					v92 = l1 + v89
					v94 = l0 + v89
					if v94&int32(3) == int32(0) {
						v143 = v94
						v144 = v92
						v145 = v90
					} else {
						if v90 == int32(0) {
							v143 = v94
							v144 = v92
							v145 = v90
						} else {
							v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
							v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
							v103 = v101 ^ v102
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v103)
							v105 = int32(2)
							v106 = l2 - v105
							v108 = l1 + v105
							v110 = l0 + v105
							if v110&int32(3) == int32(0) {
								v143 = v110
								v144 = v108
								v145 = v106
							} else {
								if v106 == int32(0) {
									v143 = v110
									v144 = v108
									v145 = v106
								} else {
									v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
									v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
									v119 = v117 ^ v118
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v119)
									v121 = int32(3)
									v122 = l2 - v121
									v124 = l1 + v121
									v126 = l0 + v121
									if v126&v121 == int32(0) {
										v143 = v126
										v144 = v124
										v145 = v122
									} else {
										if v122 == int32(0) {
											v143 = v126
											v144 = v124
											v145 = v122
										} else {
											v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
											v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
											v135 = v133 ^ v134
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v135)
											v137 = int32(4)
											v143 = l0 + v137
											v144 = l1 + v137
											v145 = l2 - v137
										}
									}
								}
							}
						}
					}
				}
			}
			if base.Ui32(v145) < base.Ui32(int32(4)) {
				v239 = v143
				v241 = v144
			} else {
				v150 = v144 + v145&int32(-4)
				v152 = v144 + int32(4)
				if base.Ui32(v152) < base.Ui32(v150) {
					v154 = v150
				} else {
					v154 = v152
				}
				v156 = v144 ^ int32(-1)
				v157 = v154 + v156
				if base.Ui32(v157) < base.Ui32(int32(76)) {
					v212 = v143
					v214 = v144
					v221 = v212
					v223 = v214
					for {
						v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
						v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v227 ^ v228
						v231 = int32(4)
						v232 = v221 + v231
						v234 = v223 + v231
						if base.Ui32(v234) < base.Ui32(v150) {
							v221 = v232
							v223 = v234
							continue
						} else {
							break
						}
						break
					}
					v239 = v232
					v241 = v234
				} else {
					v161 = v144 + int32(4)
					if base.Ui32(v161) < base.Ui32(v150) {
						v163 = v150
					} else {
						v163 = v161
					}
					v168 = (v163+v156)&int32(-4) + int32(4)
					if base.B2i32(base.Ui32(v143) < base.Ui32(v144+v168))&base.B2i32(base.Ui32(v144) < base.Ui32(v168+v143)) != 0 {
						v212 = v143
						v214 = v144
						v221 = v212
						v223 = v214
						for {
							v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
							v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v227 ^ v228
							v231 = int32(4)
							v232 = v221 + v231
							v234 = v223 + v231
							if base.Ui32(v234) < base.Ui32(v150) {
								v221 = v232
								v223 = v234
								continue
							} else {
								break
							}
							break
						}
						v239 = v232
						v241 = v234
					} else {
						v174 = int32(2)
						v177 = int32(base.Ui32(v157)>>(uint(v174)%32)) + int32(1)
						v179 = v177 & int32(2147483644)
						v181 = v179 << (uint(v174) % 32)
						v182 = v144 + v181
						v183 = v181 + v143
						v185 = v179
						v188 = v143
						v190 = v144
						for {
							v193 = int32(0)
							base.Simd_p_fx40(m, v188, v190)
							v200 = int32(16)
							v205 = v185 - int32(4)
							if v205 != 0 {
								v185 = v205
								v188 = v188 + v200
								v190 = v190 + v200
								continue
							} else {
								break
							}
							break
						}
						if v179 == v177 {
							v239 = v183
							v241 = v182
						} else {
							v212 = v183
							v214 = v182
							v221 = v212
							v223 = v214
							for {
								v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
								v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v227 ^ v228
								v231 = int32(4)
								v232 = v221 + v231
								v234 = v223 + v231
								if base.Ui32(v234) < base.Ui32(v150) {
									v221 = v232
									v223 = v234
									continue
								} else {
									break
								}
								break
							}
							v239 = v232
							v241 = v234
						}
					}
				}
			}
			v289 = v145 & int32(3)
			v290 = v239
			v292 = v241
		}
	}
	if v289 == int32(0) {
	} else {
		if base.Ui32(v289) < base.Ui32(int32(16)) {
			v334 = v290
			v335 = v292
			v338 = v289
			v346 = v338 & int32(3)
			if v346 != 0 {
				v349 = v334
				v350 = v335
				v352 = v346
				for {
					v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
					v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))))
					v360 = v358 ^ v359
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))) = uint8(v360)
					v362 = int32(1)
					v363 = v349 + v362
					v365 = v350 + v362
					v367 = v352 - v362
					if v367 != 0 {
						v349 = v363
						v350 = v365
						v352 = v367
						continue
					} else {
						break
					}
					break
				}
				v368 = v363
				v369 = v365
				v372 = v338 & int32(-4)
			} else {
				v368 = v334
				v369 = v335
				v372 = v338
			}
			if base.Ui32(v338-int32(1)) < base.Ui32(int32(3)) {
			} else {
				v379 = v368
				v380 = v369
				v383 = v372
				for {
					v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))))
					v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
					v390 = v388 ^ v389
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v390)
					v392 = int32(1)
					v393 = v379 + v392
					v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))))
					v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v392)), 0, 1))))
					v398 = v394 ^ v397
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))) = uint8(v398)
					v400 = int32(2)
					v401 = v379 + v400
					v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))))
					v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v400)), 0, 1))))
					v406 = v402 ^ v405
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))) = uint8(v406)
					v408 = int32(3)
					v409 = v379 + v408
					v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))))
					v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v408)), 0, 1))))
					v414 = v410 ^ v413
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))) = uint8(v414)
					v416 = int32(4)
					v421 = v383 - v416
					if v421 != 0 {
						v379 = v379 + v416
						v380 = v380 + v416
						v383 = v421
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			if base.B2i32(base.Ui32(v292) < base.Ui32(v289+v290))&base.B2i32(base.Ui32(v290) < base.Ui32(v289+v292)) != 0 {
				v334 = v290
				v335 = v292
				v338 = v289
				v346 = v338 & int32(3)
				if v346 != 0 {
					v349 = v334
					v350 = v335
					v352 = v346
					for {
						v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
						v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))))
						v360 = v358 ^ v359
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))) = uint8(v360)
						v362 = int32(1)
						v363 = v349 + v362
						v365 = v350 + v362
						v367 = v352 - v362
						if v367 != 0 {
							v349 = v363
							v350 = v365
							v352 = v367
							continue
						} else {
							break
						}
						break
					}
					v368 = v363
					v369 = v365
					v372 = v338 & int32(-4)
				} else {
					v368 = v334
					v369 = v335
					v372 = v338
				}
				if base.Ui32(v338-int32(1)) < base.Ui32(int32(3)) {
				} else {
					v379 = v368
					v380 = v369
					v383 = v372
					for {
						v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))))
						v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
						v390 = v388 ^ v389
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v390)
						v392 = int32(1)
						v393 = v379 + v392
						v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))))
						v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v392)), 0, 1))))
						v398 = v394 ^ v397
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))) = uint8(v398)
						v400 = int32(2)
						v401 = v379 + v400
						v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))))
						v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v400)), 0, 1))))
						v406 = v402 ^ v405
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))) = uint8(v406)
						v408 = int32(3)
						v409 = v379 + v408
						v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))))
						v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v408)), 0, 1))))
						v414 = v410 ^ v413
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))) = uint8(v414)
						v416 = int32(4)
						v421 = v383 - v416
						if v421 != 0 {
							v379 = v379 + v416
							v380 = v380 + v416
							v383 = v421
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				v308 = v289 & int32(-16)
				v314 = v290
				v316 = v292
				v317 = v308
				for {
					v320 = int32(0)
					base.Simd_p_fx40(m, v314, v316)
					v327 = int32(16)
					v332 = v317 - v327
					if v332 != 0 {
						v314 = v314 + v327
						v316 = v316 + v327
						v317 = v332
						continue
					} else {
						break
					}
					break
				}
				if v289 == v308 {
				} else {
					v334 = v290 + v308
					v335 = v292 + v308
					v338 = v289 & int32(15)
					v346 = v338 & int32(3)
					if v346 != 0 {
						v349 = v334
						v350 = v335
						v352 = v346
						for {
							v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
							v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))))
							v360 = v358 ^ v359
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))) = uint8(v360)
							v362 = int32(1)
							v363 = v349 + v362
							v365 = v350 + v362
							v367 = v352 - v362
							if v367 != 0 {
								v349 = v363
								v350 = v365
								v352 = v367
								continue
							} else {
								break
							}
							break
						}
						v368 = v363
						v369 = v365
						v372 = v338 & int32(-4)
					} else {
						v368 = v334
						v369 = v335
						v372 = v338
					}
					if base.Ui32(v338-int32(1)) < base.Ui32(int32(3)) {
					} else {
						v379 = v368
						v380 = v369
						v383 = v372
						for {
							v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))))
							v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
							v390 = v388 ^ v389
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v390)
							v392 = int32(1)
							v393 = v379 + v392
							v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))))
							v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v392)), 0, 1))))
							v398 = v394 ^ v397
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))) = uint8(v398)
							v400 = int32(2)
							v401 = v379 + v400
							v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))))
							v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v400)), 0, 1))))
							v406 = v402 ^ v405
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))) = uint8(v406)
							v408 = int32(3)
							v409 = v379 + v408
							v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))))
							v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v408)), 0, 1))))
							v414 = v410 ^ v413
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))) = uint8(v414)
							v416 = int32(4)
							v421 = v383 - v416
							if v421 != 0 {
								v379 = v379 + v416
								v380 = v380 + v416
								v383 = v421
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
	}
	return
}

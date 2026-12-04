package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12ha_myisammrg10index_prevEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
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
	var v43 int32
	_ = v43
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v8 == int32(0) {
		v43 = int32(120)
		return v43
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v13 = F_mi_rprev(m, v11, int32(0), v5)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 != 0 {
				if v13 != int32(137) {
					v41 = v13
					v43 = v41
					return v43
				} else {
					v22 = F_queue_remove(m, v7+int32(84), int32(1))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4)))
						if v25 != 0 {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4)))
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v36
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v39 = F__myrg_mi_read_record(m, v38, l1)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								v41 = v39
								v43 = v41
								return v43
							}
						} else {
							v41 = int32(137)
							v43 = v41
							return v43
						}
					}
				}
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v27
				F__downheap(m, v7+int32(84), int32(1))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v36
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					v39 = F__myrg_mi_read_record(m, v38, l1)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v41 = v39
						v43 = v41
						return v43
					}
				}
			}
		}
	}
}
func F__ZN12ha_myisammrg18append_create_infoEP6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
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
	var v49 int32
	_ = v49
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
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = m.G1
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v23 = F__ZN6String6appendEPKcm(m, l1, int32(8802600), int32(15))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v47 = v19
	goto L4
L4:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	if v48 != v49 {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	return
L6:
	;
	v25 = int32(18763172)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 4)))
	v29 = v27 - int32(1)
	v31 = int32(8800708)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763172, 0, 4)))
	if base.Ui32(v32) <= base.Ui32(v29) {
		v42 = v31
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v43 = F_strlen(m, v42)
	mBase = m.M
	v44 = F__ZN6String6appendEPKcm(m, l1, v42, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L5
	} else {
		goto L11
	}
L8:
	;
	goto L7
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763172, 8, 4)))
	if v34 == int32(0) {
		v42 = v31
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v29<<(uint(int32(2))%32))), 0, 4)))
	v42 = v40
	goto L8
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v47 = v46
	goto L4
L12:
	;
	v53 = F__ZN6String6appendEPKcm(m, l1, int32(8897577), int32(8))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	m.G0 = v13 + int32(16)
	return
L15:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 348, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 344, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v62 = v59
	goto L16
L16:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 24, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 20, 4)))
	if v62 != v59 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v154 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v154)
	v159 = F__ZN6String6appendEPKcm(m, l1, v13+int32(15), int32(1))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L5
	} else {
		goto L49
	}
L18:
	;
	v73 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 13, 1))) = uint8(v73)
	v78 = F__ZN6String6appendEPKcm(m, l1, v13+int32(13), int32(1))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L5
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if v70 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L20
L22:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 28, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(32))), 0, 4)))
	v147 = F__Z17append_identifierP3THDP6StringPKcm(m, v18, l1, v143, v146)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L5
	} else {
		goto L45
	}
L23:
	;
	if v70 == v57 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	if v57 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L26
L26:
	;
	v134 = F__Z17append_identifierP3THDP6StringPKcm(m, v18, l1, v71, v70)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L5
	} else {
		goto L43
	}
L27:
	;
	if v131 == int32(0) {
		goto L22
	} else {
		goto L42
	}
L28:
	;
	v131 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	if v88 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	v131 = v122 - v124
	goto L27
L32:
	;
	v120 = v71
	v122 = int32(0)
	goto L31
L33:
	;
	goto L34
L34:
	;
	v92 = int32(1)
	v96 = v58 + v92
	v97 = v71
	v98 = v57 - v92
	v99 = v88
	goto L36
L35:
	;
	v120 = v116
	v122 = v118
	goto L31
L36:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	if v99 != v101 {
		v116 = v97
		v118 = v99
		goto L35
	} else {
		goto L38
	}
L37:
	;
	v116 = v110
	v118 = int32(0)
	goto L35
L38:
	;
	if v101 == int32(0) {
		v116 = v97
		v118 = v99
		goto L35
	} else {
		goto L39
	}
L39:
	;
	if v98 == int32(0) {
		v116 = v97
		v118 = v99
		goto L35
	} else {
		goto L40
	}
L40:
	;
	v107 = int32(1)
	v110 = v97 + v107
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	if v111 != 0 {
		v96 = v96 + v107
		v97 = v110
		v98 = v98 - v107
		v99 = v111
		goto L36
	} else {
		goto L41
	}
L41:
	;
	goto L37
L42:
	;
	goto L26
L43:
	;
	v136 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 1))) = uint8(v136)
	v141 = F__ZN6String6appendEPKcm(m, l1, v13+int32(14), int32(1))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L5
	} else {
		goto L44
	}
L44:
	;
	goto L22
L45:
	;
	v150 = v62 + int32(4)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	if v150 != v151 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v62 = v153
	goto L16
L47:
	;
	goto L48
L48:
	;
	goto L17
L49:
	;
	goto L14
}
func F__ZN12ha_myisammrg5extraE17ha_extra_function(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int64
	_ = v105
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int64
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v217 int32
	_ = v217
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int64
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v366 int64
	_ = v366
	var v367 int32
	_ = v367
	var v371 int64
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v416 int32
	_ = v416
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v492 int32
	_ = v492
	var v500 int32
	_ = v500
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int64
	_ = v510
	var v511 int32
	_ = v511
	var v512 int64
	_ = v512
	var v515 int64
	_ = v515
	var v516 int32
	_ = v516
	var v517 int64
	_ = v517
	var v520 int64
	_ = v520
	var v521 int32
	_ = v521
	var v522 int64
	_ = v522
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v571 int32
	_ = v571
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int64
	_ = v608
	var v609 int32
	_ = v609
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v633 int32
	_ = v633
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v675 int32
	_ = v675
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v756 int32
	_ = v756
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v806 int32
	_ = v806
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v868 int32
	_ = v868
	var v876 int32
	_ = v876
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v900 int32
	_ = v900
	var v903 int32
	_ = v903
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v945 int32
	_ = v945
	var v952 int32
	_ = v952
	var v962 int32
	_ = v962
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v978 int32
	_ = v978
	var v984 int32
	_ = v984
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1023 int32
	_ = v1023
	var v1043 int32
	_ = v1043
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1065 int32
	_ = v1065
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1075 int32
	_ = v1075
	var v1084 int32
	_ = v1084
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1093 int32
	_ = v1093
	var v1096 int32
	_ = v1096
	var v1099 int32
	_ = v1099
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1114 int32
	_ = v1114
	var v1118 int32
	_ = v1118
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1126 int32
	_ = v1126
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1138 int32
	_ = v1138
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1149 int32
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1153 int32
	_ = v1153
	var v1156 int32
	_ = v1156
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1163 int32
	_ = v1163
	var v1167 int32
	_ = v1167
	var v1171 int32
	_ = v1171
	var v1176 int32
	_ = v1176
	var v1195 int32
	_ = v1195
	var v1370 int32
	_ = v1370
	var v1372 int32
	_ = v1372
	var v1374 int32
	_ = v1374
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1396 int32
	_ = v1396
	var v1399 int32
	_ = v1399
	var v1402 int32
	_ = v1402
	var v1405 int32
	_ = v1405
	var v1407 int32
	_ = v1407
	var v1409 int32
	_ = v1409
	var v1412 int32
	_ = v1412
	var v1414 int32
	_ = v1414
	var v1419 int32
	_ = v1419
	var v1430 int32
	_ = v1430
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1459 int32
	_ = v1459
	var v1461 int32
	_ = v1461
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1473 int32
	_ = v1473
	var v1477 int32
	_ = v1477
	var v1478 int32
	_ = v1478
	var v1482 int32
	_ = v1482
	var v1487 int32
	_ = v1487
	var v1493 int32
	_ = v1493
	var v1496 int32
	_ = v1496
	var v1503 int32
	_ = v1503
	var v1504 int32
	_ = v1504
	var v1506 int32
	_ = v1506
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1520 int32
	_ = v1520
	var v1523 int32
	_ = v1523
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1533 int32
	_ = v1533
	var v1538 int32
	_ = v1538
	var v1539 int32
	_ = v1539
	var v1546 int32
	_ = v1546
	var v1547 int32
	_ = v1547
	var v1548 int32
	_ = v1548
	var v1551 int32
	_ = v1551
	var v1552 int32
	_ = v1552
	var v1554 int32
	_ = v1554
	var v1555 int32
	_ = v1555
	var v1556 int32
	_ = v1556
	var v1562 int32
	_ = v1562
	var v1563 int32
	_ = v1563
	var v1565 int32
	_ = v1565
	var v1572 int32
	_ = v1572
	var v1580 int32
	_ = v1580
	var v1585 int32
	_ = v1585
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1591 int32
	_ = v1591
	var v1593 int32
	_ = v1593
	var v1594 int32
	_ = v1594
	var v1597 int32
	_ = v1597
	var v1599 int32
	_ = v1599
	var v1627 int32
	_ = v1627
	var v1635 int32
	_ = v1635
	var v1646 int32
	_ = v1646
	var v1647 int32
	_ = v1647
	var v1649 int32
	_ = v1649
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1656 int32
	_ = v1656
	var v1657 int32
	_ = v1657
	var v1660 int32
	_ = v1660
	var v1662 int32
	_ = v1662
	var v1663 int32
	_ = v1663
	var v1664 int64
	_ = v1664
	var v1668 int32
	_ = v1668
	var v1669 int32
	_ = v1669
	var v1696 int32
	_ = v1696
	var v1718 int32
	_ = v1718
	var v1723 int32
	_ = v1723
	var v1724 int32
	_ = v1724
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1730 int32
	_ = v1730
	var v1735 int32
	_ = v1735
	var v1736 int32
	_ = v1736
	var v1739 int32
	_ = v1739
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1749 int32
	_ = v1749
	var v1750 int32
	_ = v1750
	var v1754 int32
	_ = v1754
	var v1757 int32
	_ = v1757
	var v1758 int32
	_ = v1758
	var v1761 int32
	_ = v1761
	var v1764 int32
	_ = v1764
	var v1766 int32
	_ = v1766
	var v1767 int32
	_ = v1767
	var v1768 int32
	_ = v1768
	var v1769 int32
	_ = v1769
	var v1770 int32
	_ = v1770
	var v1772 int32
	_ = v1772
	var v1773 int32
	_ = v1773
	var v1774 int32
	_ = v1774
	var v1775 int32
	_ = v1775
	var v1777 int32
	_ = v1777
	var v1778 int32
	_ = v1778
	var v1780 int32
	_ = v1780
	var v1781 int32
	_ = v1781
	var v1782 int32
	_ = v1782
	var v1783 int32
	_ = v1783
	var v1784 int32
	_ = v1784
	var v1786 int32
	_ = v1786
	var v1787 int32
	_ = v1787
	var v1789 int32
	_ = v1789
	var v1790 int32
	_ = v1790
	var v1791 int32
	_ = v1791
	var v1793 int32
	_ = v1793
	var v1798 int32
	_ = v1798
	var v1800 int32
	_ = v1800
	var v1804 int32
	_ = v1804
	var v1808 int32
	_ = v1808
	var v1809 int32
	_ = v1809
	var v1810 int32
	_ = v1810
	var v1813 int32
	_ = v1813
	var v1816 int32
	_ = v1816
	var v1819 int32
	_ = v1819
	var v1827, v1827__h uint64
	_, _ = v1827, v1827__h
	var v1830 int32
	_ = v1830
	var v1836 int32
	_ = v1836
	var v1839 int32
	_ = v1839
	var v1843 int32
	_ = v1843
	var v1866 int32
	_ = v1866
	var v1869 int32
	_ = v1869
	var v1870 int32
	_ = v1870
	var v1873 int32
	_ = v1873
	var v1876 int32
	_ = v1876
	var v1879 int32
	_ = v1879
	var v1883 int32
	_ = v1883
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1891 int32
	_ = v1891
	var v1892 int32
	_ = v1892
	var v1893 int32
	_ = v1893
	var v1894 int32
	_ = v1894
	var v1899 int32
	_ = v1899
	var v1900 int32
	_ = v1900
	var v1903 int32
	_ = v1903
	var v1907 int32
	_ = v1907
	var v1908 int32
	_ = v1908
	var v1913 int32
	_ = v1913
	var v1914 int32
	_ = v1914
	var v1918 int32
	_ = v1918
	var v1921 int32
	_ = v1921
	var v1922 int32
	_ = v1922
	var v1925 int32
	_ = v1925
	var v1928 int32
	_ = v1928
	var v1930 int32
	_ = v1930
	var v1931 int32
	_ = v1931
	var v1932 int32
	_ = v1932
	var v1933 int32
	_ = v1933
	var v1934 int32
	_ = v1934
	var v1936 int32
	_ = v1936
	var v1937 int32
	_ = v1937
	var v1938 int32
	_ = v1938
	var v1939 int32
	_ = v1939
	var v1941 int32
	_ = v1941
	var v1942 int32
	_ = v1942
	var v1944 int32
	_ = v1944
	var v1945 int32
	_ = v1945
	var v1946 int32
	_ = v1946
	var v1947 int32
	_ = v1947
	var v1948 int32
	_ = v1948
	var v1950 int32
	_ = v1950
	var v1951 int32
	_ = v1951
	var v1953 int32
	_ = v1953
	var v1954 int32
	_ = v1954
	var v1955 int32
	_ = v1955
	var v1957 int32
	_ = v1957
	var v1962 int32
	_ = v1962
	var v1964 int32
	_ = v1964
	var v1968 int32
	_ = v1968
	var v1972 int32
	_ = v1972
	var v1973 int32
	_ = v1973
	var v1974 int32
	_ = v1974
	var v1977 int32
	_ = v1977
	var v1980 int32
	_ = v1980
	var v1983 int32
	_ = v1983
	var v1991, v1991__h uint64
	_, _ = v1991, v1991__h
	var v1994 int32
	_ = v1994
	var v2004 int32
	_ = v2004
	var v2007 int32
	_ = v2007
	var v2009 int32
	_ = v2009
	var v2010 int32
	_ = v2010
	var v2019 int32
	_ = v2019
	v3 = int32(0)
	switch l1 - int32(21) {
	case 0, 6, 21:
		v2019 = v3
		goto L1
	default:
		goto L2
	case 22:
		goto L6
	case 23:
		goto L5
	case 24:
		goto L4
	case 25:
		goto L3
	}
L1:
	;
	return v2019
L2:
	;
	if l1 == int32(33) {
		goto L448
	} else {
		goto L449
	}
L3:
	;
	v1883 = int32(0)
	v1887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 48, 4)))
	if v1888 == v1883 {
		goto L421
	} else {
		goto L422
	}
L4:
	;
	v1873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if v1873 == int32(0) {
		v2019 = v3
		goto L1
	} else {
		goto L418
	}
L5:
	;
	v234 = int32(0)
	v235 = m.G0
	v237 = v235 - int32(576)
	m.G0 = v237
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 644, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 144, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 40, 8))) = int64(0)
	v246 = l0 + int32(1284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 32, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 24, 4))) = v242
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 28, 4))) = v249
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 36, 4))) = v251
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 20, 1))) = uint8(v234)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 48, 4))) = v255
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 48, 4)))
	if v258 == v234 {
		goto L48
	} else {
		goto L49
	}
L6:
	;
	v25 = m.G0
	v27 = v25 - int32(16)
	m.G0 = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4)))
	if v30 == int32(0) {
		v217 = v3
		goto L7
	} else {
		goto L8
	}
L7:
	;
	m.G0 = v27 + int32(16)
	return v217
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 144, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 304, 4)))
	if v35 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	if v40 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v201
	F_my_error(m, int32(1472), int32(0), v27)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L17
	} else {
		goto L45
	}
L12:
	;
	v43 = int32(1)
	v44 = v40
	v56 = v39
	goto L15
L13:
	;
	goto L14
L14:
	;
	v178 = v34 + int32(4)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v180 != 0 {
		goto L38
	} else {
		goto L39
	}
L15:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	v68 = F_alloc_root(m, v66, int32(1304))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	return int32(0)
L18:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4)))
	v77 = F_memdup_root(m, v72, v73, v74+int32(1))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v79 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
	v85 = F_memdup_root(m, v80, v81, v82+int32(1))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	if v68 == int32(0) {
		v217 = v43
		goto L7
	} else {
		goto L21
	}
L21:
	;
	if v77 == int32(0) {
		v217 = v43
		goto L7
	} else {
		goto L22
	}
L22:
	;
	if v85 == int32(0) {
		v217 = v43
		goto L7
	} else {
		goto L23
	}
L23:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 556, 4)))
	base.MemoryFill(m, v68, int32(0), int32(1304))
	v98 = int32(6)
	v99 = base.B2i32(v98 < v94)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 578, 1))) = uint8(v99)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 556, 4))) = v94
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 48, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4))) = v85
	v105 = int64(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 20, 8))) = base.I64_extend_i32_u(v77) | v79<<(uint(v105)%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 8))) = base.I64_extend_i32_u(v85) | base.I64_extend_i32_u(v93)<<(uint(v105)%64)
	v116 = v68 + int32(756)
	if v94 == v98 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v123 = int32(7)
	goto L26
L25:
	;
	v123 = int32(3)
	goto L26
L26:
	;
	if v98 < v94 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v124 = int32(4)
	goto L29
L28:
	;
	v124 = v123
	goto L29
L29:
	;
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v116, int32(2), v77, v85, v124, int32(1), int32(8595252), int32(2687))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L17
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 304, 4))) = v34
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 240, 4))) = v131
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1296, 8))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1292, 4))) = v133
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 652, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 652, 4))) = v137
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 232, 4)))
	if v139 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	if v145 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 756, 4)))
	if v140 != int32(5) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(7)
	goto L31
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4))) = v145
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	v148 = v147
	goto L36
L35:
	;
	v148 = l0 + int32(1296)
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4))) = v68 + int32(4)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
	if v154 != 0 {
		v44 = v154
		v56 = v153
		goto L15
	} else {
		goto L37
	}
L37:
	;
	goto L16
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 4))) = v179
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v184 = v182
	goto L40
L39:
	;
	v184 = int32(0)
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v184
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v186
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 4))) = v178
	v189 = int32(0)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
	if v178 == v191 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4))) = v193
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	v196 = v195
	goto L43
L42:
	;
	v196 = v190
	goto L43
L43:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 16, 4)))
	if v197 != v178 {
		v217 = v189
		goto L7
	} else {
		goto L44
	}
L44:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 16, 4))) = v199
	v217 = v189
	goto L7
L45:
	;
	v217 = int32(1)
	goto L7
L46:
	;
	m.G0 = v237 + int32(576)
	if v1843 != 0 {
		v2019 = v1843
		goto L1
	} else {
		goto L416
	}
L47:
	;
	F__ZN7handler11print_errorEim(m, l0, v1696, int32(0))
	mBase = m.M
	v1718 = m.ExcPending
	if v1718 != 0 {
		goto L17
	} else {
		goto L386
	}
L48:
	;
	v1843 = int32(0)
	goto L46
L49:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	v262 = m.G1
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(372))), 0, 4)))
	goto L51
L50:
	;
	if v744 != 0 {
		goto L153
	} else {
		goto L154
	}
L51:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 10344, 4)))
	v269 = v237 + int32(20)
	v273 = v257 + int32(124)
	v274 = F___pthread_mutex_lock(m, v273)
	mBase = m.M
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 48, 4)))
	if v275 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v703 = m.G1
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703+int32(368))), 0, 4)))
	goto L147
L53:
	;
	v675 = m.G1
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675+int32(368))), 0, 4)))
	goto L146
L54:
	;
	v277 = (v261 | v266) & int32(32)
	v280 = v234
	v282 = v3
	v291 = int32(1)
	v292 = v3
	v293 = int64(0)
	v294 = v3
	v295 = v3
	goto L57
L55:
	;
	v633 = v3
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 60, 4))) = v633
	v643 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 69, 1))) = uint8(v643)
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 12, 4))) = v645
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 52, 4))) = v647 & int32(-65541)
	v651 = F___pthread_mutex_unlock(m, v273)
	mBase = m.M
	v744 = int32(0)
	goto L50
L57:
	;
	v302 = m.T0[int32(13017)].(func(*base.Module, int32) int32)(m, v269)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L17
	} else {
		goto L60
	}
L58:
	;
	if v609 != 0 {
		v654 = v595
		goto L53
	} else {
		goto L145
	}
L59:
	;
	v617 = v295 + int32(1)
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 48, 4)))
	if base.Ui32(v617) < base.Ui32(v618) {
		v280 = v595
		v282 = v597
		v291 = v606
		v292 = v607
		v293 = v608
		v294 = v609
		v295 = v617
		goto L57
	} else {
		goto L144
	}
L60:
	;
	if v302 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	if v277 != 0 {
		v595 = v280
		v597 = v282
		v606 = v291
		v607 = v292
		v608 = v293
		v609 = int32(1)
		goto L59
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	if v291 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v654 = v280
	goto L53
L65:
	;
	v358 = v295 << (uint(int32(4)) % 32)
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+v359)), 0, 4))) = v302
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+v358)), 8, 8))) = v293
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	v366 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 40, 8)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 296, 4))) = v367 | int32(2048)
	v371 = v293 + v366
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 56, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 268, 4)))
	if v372 == v374 {
		goto L86
	} else {
		goto L87
	}
L66:
	;
	v352 = v282
	v355 = v280
	v356 = v292
	goto L65
L67:
	;
	goto L68
L68:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 268, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 56, 4))) = v310
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 120, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 344, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 304, 4)))
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))))
	if v316 != 0 {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	if v346 == int32(0) {
		v352 = v314
		v355 = v347
		v356 = v315
		goto L65
	} else {
		goto L83
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 64, 4))) = v314
	v332 = int32(1)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750496, 0, 4)))
	v336 = v314 << (uint(int32(2)) % 32)
	v340 = F_my_realloc(m, v330, v336|v332, int32(208))
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L17
	} else {
		goto L81
	}
L71:
	;
	F_my_free(m, v312)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L17
	} else {
		goto L80
	}
L72:
	;
	if v312 != 0 {
		goto L71
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	if v312 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v330 = int32(0)
	goto L70
L76:
	;
	v330 = int32(0)
	goto L70
L77:
	;
	goto L78
L78:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 64, 4)))
	if v321 != v314 {
		v330 = v312
		goto L70
	} else {
		goto L79
	}
L79:
	;
	v345 = v312
	v346 = v314 << (uint(int32(2)) % 32)
	v347 = v280
	goto L69
L80:
	;
	v327 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 120, 4))) = v327
	v330 = v327
	goto L70
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 120, 4))) = v340
	if v340 == int32(0) {
		v682 = v280
		goto L52
	} else {
		goto L82
	}
L82:
	;
	v345 = v340
	v346 = v336
	v347 = v332
	goto L69
L83:
	;
	base.MemoryFill(m, v345, int32(0), v346)
	v352 = v314
	v355 = v347
	v356 = v315
	goto L65
L84:
	;
	v595 = v355
	v597 = v352
	v606 = v584
	v607 = v585
	v608 = v371
	v609 = v587
	goto L59
L85:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 52, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 52, 4))) = v506 | v507
	v510 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 16, 8)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	v512 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 16, 8))) = v510 + v512
	v515 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 24, 8)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	v517 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 24, 8))) = v515 + v517
	v520 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 32, 8)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 4, 4)))
	v522 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 32, 8))) = v520 + v522
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 304, 4)))
	if base.Ui32(v356) < base.Ui32(v526) {
		goto L135
	} else {
		goto L136
	}
L86:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 344, 4)))
	if v352 == v376 {
		goto L85
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	if v277 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L88
L90:
	;
	v654 = v355
	goto L53
L91:
	;
	goto L92
L92:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 160, 4)))
	v381 = int32(0)
	v383 = m.G0
	v385 = v383 - int32(528)
	m.G0 = v385
	goto L95
L93:
	;
	v416 = v385 + int32(16)
	v423 = v416
	v424 = v416 - int32(1)
	goto L103
L94:
	;
	goto L93
L95:
	;
	v391 = v385 + int32(16)
	v392 = v380
	v393 = int32(511)
	goto L98
L97:
	;
	v409 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 1))) = uint8(v409)
	goto L94
L98:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))) = uint8(v395)
	if v395 == int32(0) {
		goto L94
	} else {
		goto L100
	}
L99:
	;
	goto L97
L100:
	;
	v399 = int32(1)
	v400 = v391 + v399
	v404 = v393 - v399
	if v404 != 0 {
		v391 = v400
		v392 = v392 + v399
		v393 = v404
		goto L98
	} else {
		goto L101
	}
L101:
	;
	goto L99
L102:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v431) {
		goto L110
	} else {
		goto L111
	}
L103:
	;
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 1))))
	if v426 != int32(47) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v423 = v423 + int32(1)
	v424 = v432
	goto L103
L106:
	;
	if v426 != 0 {
		v432 = v424
		goto L105
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v432 = v423
	goto L105
L109:
	;
	v431 = v424 - v416 + int32(1)
	goto L102
L110:
	;
	v440 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+v431+int32(15))), 0, 1))) = uint8(v440)
	v443 = v385 + int32(16)
	v450 = v443
	v451 = v443 - int32(1)
	goto L114
L111:
	;
	v466 = v381
	v467 = v381
	goto L112
L112:
	;
	v468 = v431 + v380
	v471 = F_strrchr(m, v468, int32(47))
	mBase = m.M
	if v471 != 0 {
		goto L122
	} else {
		goto L123
	}
L113:
	;
	v466 = v431 + (v458 ^ int32(-1))
	v467 = v380 + v458
	goto L112
L114:
	;
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 1))))
	if v453 != int32(47) {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v450 = v450 + int32(1)
	v451 = v459
	goto L114
L117:
	;
	if v453 != 0 {
		v459 = v451
		goto L116
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v459 = v450
	goto L116
L120:
	;
	v458 = v451 - v443 + int32(1)
	goto L113
L121:
	;
	if v466 != 0 {
		goto L128
	} else {
		goto L129
	}
L122:
	;
	v472 = v471
	goto L124
L123:
	;
	v472 = v468
	goto L124
L124:
	;
	v474 = F_strchr(m, v472, int32(46))
	mBase = m.M
	if v474 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v476 = v474
	goto L127
L126:
	;
	v475 = F_strend(m, v472)
	mBase = m.M
	v476 = v475
	goto L127
L127:
	;
	goto L121
L128:
	;
	base.MemoryCopy(m, v385+int32(16), v467, v466)
	goto L130
L129:
	;
	goto L130
L130:
	;
	v482 = v385 + int32(16) + v466
	v483 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 1))) = uint8(v483)
	v485 = v476 - v468
	if v485 != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	base.MemoryCopy(m, v482+int32(1), v468, v485)
	goto L133
L132:
	;
	goto L133
L133:
	;
	v492 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+v485+int32(1))), 0, 1))) = uint8(v492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4))) = v385 + int32(16)
	F_my_error(m, int32(1472), v492, v385)
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L17
	} else {
		goto L134
	}
L134:
	;
	m.G0 = v385 + int32(528)
	v584 = int32(0)
	v585 = v356
	v587 = int32(1)
	goto L84
L135:
	;
	v528 = v356
	goto L137
L136:
	;
	v528 = v526
	goto L137
L137:
	;
	if v352 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v531 = int32(0)
	v595 = v355
	v597 = v531
	v606 = v531
	v607 = v528
	v608 = v371
	v609 = v294
	goto L59
L139:
	;
	goto L140
L140:
	;
	v533 = int32(0)
	v536 = v352
	v539 = v533
	goto L141
L141:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 120, 4)))
	v558 = v557 + v539
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 4)))
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 120, 4)))
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561+v539)), 0, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 48, 4)))
	v565 = base.I32_div_u_s(v563, v564)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 4))) = v559 + v565
	v571 = v536 - int32(1)
	if v571 != 0 {
		v536 = v571
		v539 = v539 + int32(4)
		goto L141
	} else {
		goto L143
	}
L142:
	;
	v584 = v533
	v585 = v528
	v587 = v294
	goto L84
L143:
	;
	goto L142
L144:
	;
	goto L58
L145:
	;
	v633 = v607
	goto L56
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 0, 4))) = int32(143)
	v682 = v654
	goto L52
L147:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 0, 4)))
	if v682 == int32(1) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 120, 4)))
	F_my_free(m, v710)
	mBase = m.M
	v712 = m.ExcPending
	if v712 != 0 {
		goto L17
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	v715 = F___pthread_mutex_unlock(m, v273)
	mBase = m.M
	v716 = m.G1
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716+int32(368))), 0, 4)))
	goto L152
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 120, 4))) = int32(0)
	goto L150
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4))) = v707
	v744 = int32(1)
	goto L50
L153:
	;
	v745 = m.G1
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745+int32(368))), 0, 4)))
	goto L156
L154:
	;
	goto L155
L155:
	;
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 0, 4)))
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 8, 4)))
	if v751 != v752 {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 0, 4)))
	v1696 = v749
	goto L47
L157:
	;
	v756 = v751
	goto L160
L158:
	;
	goto L159
L159:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v806) {
		goto L163
	} else {
		goto L164
	}
L160:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 0, 4)))
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 540, 4))) = int32(926)
	v781 = v756 + int32(16)
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 8, 4)))
	if v781 != v782 {
		v756 = v781
		goto L160
	} else {
		goto L162
	}
L161:
	;
	goto L159
L162:
	;
	goto L161
L163:
	;
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v812 = F_myrg_extra(m, v809, int32(13), int32(0))
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L17
	} else {
		goto L166
	}
L164:
	;
	goto L165
L165:
	;
	v815 = F__ZN12ha_myisammrg4infoEj(m, l0, int32(26))
	mBase = m.M
	v816 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 1))))
	if v816&int32(1) == int32(0) {
		goto L167
	} else {
		goto L168
	}
L166:
	;
	goto L165
L167:
	;
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v824 = F_myrg_extra(m, v821, int32(12), int32(0))
	mBase = m.M
	v825 = m.ExcPending
	if v825 != 0 {
		goto L17
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	v826 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 20, 1))))
	if v826 != int32(1) {
		goto L48
	} else {
		goto L171
	}
L170:
	;
	goto L169
L171:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 0, 4)))
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 424, 4)))
	if v829 == v832 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v969 = F__Z12table2myisamP5TABLEPP12st_mi_keydefPP12st_columndefPj(m, v830, v237+int32(56), v237+int32(60), v237+int32(52))
	mBase = m.M
	v970 = m.ExcPending
	if v970 != 0 {
		goto L17
	} else {
		goto L218
	}
L173:
	;
	if v829 == int32(0) {
		goto L172
	} else {
		goto L174
	}
L174:
	;
	v836 = int32(143)
	v837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 1))))
	if v837&int32(32) == int32(0) {
		v1696 = v836
		goto L47
	} else {
		goto L175
	}
L175:
	;
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 0, 4)))
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845)), 0, 4)))
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 160, 4)))
	goto L178
L176:
	;
	v876 = v237 - int32(-64)
	v883 = v876
	v884 = v876 - int32(1)
	goto L186
L177:
	;
	goto L176
L178:
	;
	v850 = v237 - int32(-64)
	v851 = v847
	v852 = int32(511)
	goto L181
L180:
	;
	v868 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 0, 1))) = uint8(v868)
	goto L177
L181:
	;
	v854 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v850)), 0, 1))) = uint8(v854)
	if v854 == int32(0) {
		goto L177
	} else {
		goto L183
	}
L182:
	;
	goto L180
L183:
	;
	v858 = int32(1)
	v859 = v850 + v858
	v863 = v852 - v858
	if v863 != 0 {
		v850 = v859
		v851 = v851 + v858
		v852 = v863
		goto L181
	} else {
		goto L184
	}
L184:
	;
	goto L182
L185:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v891) {
		goto L193
	} else {
		goto L194
	}
L186:
	;
	v886 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883)), 0, 1))))
	if v886 != int32(47) {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	v883 = v883 + int32(1)
	v884 = v892
	goto L186
L189:
	;
	if v886 != 0 {
		v892 = v884
		goto L188
	} else {
		goto L192
	}
L190:
	;
	goto L191
L191:
	;
	v892 = v883
	goto L188
L192:
	;
	v891 = v884 - v876 + int32(1)
	goto L185
L193:
	;
	v900 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+v891+int32(63))), 0, 1))) = uint8(v900)
	v903 = v237 - int32(-64)
	v910 = v903
	v911 = v903 - int32(1)
	goto L197
L194:
	;
	v926 = v3
	v927 = int32(0)
	goto L195
L195:
	;
	v928 = v847 + v891
	v931 = F_strrchr(m, v928, int32(47))
	mBase = m.M
	if v931 != 0 {
		goto L205
	} else {
		goto L206
	}
L196:
	;
	v926 = v847 + v918
	v927 = v891 + (v918 ^ int32(-1))
	goto L195
L197:
	;
	v913 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 1))))
	if v913 != int32(47) {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	v910 = v910 + int32(1)
	v911 = v919
	goto L197
L200:
	;
	if v913 != 0 {
		v919 = v911
		goto L199
	} else {
		goto L203
	}
L201:
	;
	goto L202
L202:
	;
	v919 = v910
	goto L199
L203:
	;
	v918 = v911 - v903 + int32(1)
	goto L196
L204:
	;
	if v927 != 0 {
		goto L211
	} else {
		goto L212
	}
L205:
	;
	v932 = v931
	goto L207
L206:
	;
	v932 = v928
	goto L207
L207:
	;
	v934 = F_strchr(m, v932, int32(46))
	mBase = m.M
	if v934 != 0 {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v936 = v934
	goto L210
L209:
	;
	v935 = F_strend(m, v932)
	mBase = m.M
	v936 = v935
	goto L210
L210:
	;
	goto L204
L211:
	;
	base.MemoryCopy(m, v237-int32(-64), v926, v927)
	goto L213
L212:
	;
	goto L213
L213:
	;
	v942 = v237 - int32(-64) + v927
	v943 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v942)), 0, 1))) = uint8(v943)
	v945 = v936 - v928
	if v945 != 0 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	base.MemoryCopy(m, v942+int32(1), v928, v945)
	goto L216
L215:
	;
	goto L216
L216:
	;
	v952 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945+v942+int32(1))), 0, 1))) = uint8(v952)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 16, 4))) = v237 - int32(-64)
	F_my_error(m, int32(1472), v952, v237+int32(16))
	mBase = m.M
	v962 = m.ExcPending
	if v962 != 0 {
		goto L17
	} else {
		goto L217
	}
L217:
	;
	v1696 = v836
	goto L47
L218:
	;
	if v969 != 0 {
		v1696 = v969
		goto L47
	} else {
		goto L219
	}
L219:
	;
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971)), 0, 4)))
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971)), 8, 4)))
	if base.Ui32(v972) < base.Ui32(v973) {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	v1627 = l0 + int32(1296)
	v1635 = v246
	goto L374
L221:
	;
	v978 = v972
	v984 = v3
	goto L224
L222:
	;
	goto L223
L223:
	;
	v1597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 60, 4)))
	F_my_free(m, v1597)
	mBase = m.M
	v1599 = m.ExcPending
	if v1599 != 0 {
		goto L17
	} else {
		goto L373
	}
L224:
	;
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 56, 4)))
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 60, 4)))
	v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 52, 4)))
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 0, 4)))
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 0, 4)))
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 420, 4)))
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 432, 4)))
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 304, 4)))
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 288, 4)))
	goto L228
L225:
	;
	v1591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 60, 4)))
	F_my_free(m, v1591)
	mBase = m.M
	v1593 = m.ExcPending
	if v1593 != 0 {
		goto L17
	} else {
		goto L371
	}
L226:
	;
	if v1453 != 0 {
		goto L321
	} else {
		goto L322
	}
L228:
	;
	goto L229
L229:
	;
	goto L233
L230:
	;
	v1453 = v1430
	goto L226
L231:
	;
	if v241 == int32(0) {
		goto L239
	} else {
		goto L240
	}
L233:
	;
	goto L234
L234:
	;
	v1023 = int32(1)
	if base.Ui32(v1004) < base.Ui32(v241) {
		v1430 = v1023
		goto L230
	} else {
		goto L237
	}
L237:
	;
	if v999 != v1005 {
		v1430 = v1023
		goto L230
	} else {
		goto L238
	}
L238:
	;
	goto L231
L239:
	;
	if v999 == int32(0) {
		goto L306
	} else {
		goto L307
	}
L240:
	;
	goto L241
L241:
	;
	v1043 = int32(0)
	goto L244
L244:
	;
	v1048 = v1043 * int32(68)
	v1049 = v1002 + v1048
	v1050 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 8, 1))))
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 32, 4)))
	v1052 = v997 + v1048
	v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 32, 4)))
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 8, 1))))
	switch v1054 - int32(2) {
	case 0:
		goto L249
	default:
		goto L247
	case 2:
		goto L248
	}
L245:
	;
	goto L239
L246:
	;
	v1195 = v1043 + int32(1)
	if v1195 != v241 {
		v1043 = v1195
		goto L244
	} else {
		goto L275
	}
L247:
	;
	v1065 = int32(1)
	if v1054 != v1050&int32(255) {
		v1430 = v1065
		goto L230
	} else {
		goto L252
	}
L248:
	;
	if v1050&int32(255) == int32(4) {
		goto L246
	} else {
		goto L251
	}
L249:
	;
	if v1050&int32(255) == int32(2) {
		goto L246
	} else {
		goto L250
	}
L250:
	;
	goto L247
L251:
	;
	goto L247
L252:
	;
	v1069 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 4, 2))))
	v1070 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 4, 2))))
	if v1069 != v1070 {
		v1430 = v1065
		goto L230
	} else {
		goto L253
	}
L253:
	;
	if v1069 == int32(0) {
		goto L246
	} else {
		goto L254
	}
L254:
	;
	v1075 = v1069 * int32(24)
	v1084 = v1051
	v1090 = v1053
	v1091 = int32(0)
	goto L255
L255:
	;
	v1093 = v1075 + v1090
	v1096 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1093-int32(4))), 0, 1))))
	v1099 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1093-int32(10))), 0, 2))))
	if v1099&int32(32) == int32(0) {
		v1131 = v1096
		goto L257
	} else {
		goto L258
	}
L256:
	;
	goto L246
L257:
	;
	v1132 = int32(6)
	v1134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1093-v1132)), 0, 2))))
	v1135 = v1084 + v1075
	v1138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135-v1132)), 0, 2))))
	if v1134 != v1138 {
		v1430 = v1065
		goto L230
	} else {
		goto L268
	}
L258:
	;
	v1104 = v1084 + v1075
	v1107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104-int32(10))), 0, 1))))
	if v1107&int32(32) == int32(0) {
		v1131 = v1096
		goto L257
	} else {
		goto L259
	}
L259:
	;
	switch v1096 - int32(17) {
	case 0:
		goto L261
	case 1:
		goto L260
	default:
		v1131 = v1096
		goto L257
	}
L260:
	;
	v1122 = int32(16)
	v1126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104-int32(4))), 0, 1))))
	if v1126 == v1122 {
		goto L265
	} else {
		goto L266
	}
L261:
	;
	v1114 = int32(15)
	v1118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104-int32(4))), 0, 1))))
	if v1118 == v1114 {
		goto L262
	} else {
		goto L263
	}
L262:
	;
	v1121 = v1114
	goto L264
L263:
	;
	v1121 = int32(17)
	goto L264
L264:
	;
	v1131 = v1121
	goto L257
L265:
	;
	v1129 = v1122
	goto L267
L266:
	;
	v1129 = int32(18)
	goto L267
L267:
	;
	v1131 = v1129
	goto L257
L268:
	;
	v1142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135-int32(4))), 0, 1))))
	if v1131 != v1142 {
		v1430 = v1065
		goto L230
	} else {
		goto L269
	}
L269:
	;
	v1144 = int32(3)
	v1146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1093-v1144)), 0, 1))))
	v1149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135-v1144)), 0, 1))))
	if v1146 != v1149 {
		v1430 = v1065
		goto L230
	} else {
		goto L270
	}
L270:
	;
	v1151 = int32(8)
	v1153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1093-v1151)), 0, 2))))
	v1156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135-v1151)), 0, 2))))
	if v1153 != v1156 {
		v1430 = v1065
		goto L230
	} else {
		goto L271
	}
L271:
	;
	v1158 = int32(20)
	v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1093-v1158)), 0, 4)))
	v1163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135-v1158)), 0, 4)))
	if v1160 != v1163 {
		v1430 = v1065
		goto L230
	} else {
		goto L272
	}
L272:
	;
	v1167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135-int32(10))), 0, 2))))
	if (v1167^v1099)&int32(128) != 0 {
		v1430 = v1065
		goto L230
	} else {
		goto L273
	}
L273:
	;
	v1171 = int32(24)
	v1176 = v1091 + v1171
	if v1075 != v1176 {
		v1084 = v1084 - v1171
		v1090 = v1090 - v1171
		v1091 = v1176
		goto L255
	} else {
		goto L274
	}
L274:
	;
	goto L256
L275:
	;
	goto L245
L306:
	;
	v1453 = int32(0)
	goto L226
L307:
	;
	goto L308
L308:
	;
	v1370 = v998
	v1372 = v999
	v1374 = v1003
	goto L309
L309:
	;
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1370)), 0, 4)))
	v1386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 0, 4)))
	if v1385 == v1386 {
		goto L312
	} else {
		goto L313
	}
L310:
	;
	v1453 = int32(0)
	goto L226
L311:
	;
	v1402 = int32(1)
	v1405 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374+int32(4))), 0, 2))))
	if v1399&int32(65535) != v1405 {
		v1430 = v1402
		goto L230
	} else {
		goto L318
	}
L312:
	;
	v1390 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1370+int32(4))), 0, 2))))
	v1399 = v1390
	goto L311
L313:
	;
	goto L314
L314:
	;
	v1391 = int32(1)
	if v1385 != int32(3) {
		v1430 = v1391
		goto L230
	} else {
		goto L315
	}
L315:
	;
	if v1386 != 0 {
		v1430 = v1391
		goto L230
	} else {
		goto L316
	}
L316:
	;
	v1396 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1370+int32(4))), 0, 2))))
	if v1396 != int32(1) {
		v1430 = v1391
		goto L230
	} else {
		goto L317
	}
L317:
	;
	v1399 = v1391
	goto L311
L318:
	;
	v1407 = int32(12)
	v1409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1370+v1407)), 0, 1))))
	v1412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374+v1407)), 0, 1))))
	if v1409 != v1412 {
		v1430 = v1402
		goto L230
	} else {
		goto L319
	}
L319:
	;
	v1414 = int32(36)
	v1419 = v1372 - int32(1)
	if v1419 != 0 {
		v1370 = v1370 + v1414
		v1372 = v1419
		v1374 = v1374 + v1414
		goto L309
	} else {
		goto L320
	}
L320:
	;
	goto L310
L321:
	;
	v1454 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 1))))
	if v1454&int32(32) == int32(0) {
		goto L324
	} else {
		goto L325
	}
L322:
	;
	v1585 = v984
	goto L323
L323:
	;
	v1587 = v978 + int32(16)
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588)), 8, 4)))
	if base.Ui32(v1587) < base.Ui32(v1589) {
		v978 = v1587
		v984 = v1585
		goto L224
	} else {
		goto L370
	}
L324:
	;
	v1459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 60, 4)))
	F_my_free(m, v1459)
	mBase = m.M
	v1461 = m.ExcPending
	if v1461 != 0 {
		goto L17
	} else {
		goto L327
	}
L325:
	;
	goto L326
L326:
	;
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 0, 4)))
	v1466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465)), 160, 4)))
	goto L330
L327:
	;
	v1696 = int32(143)
	goto L47
L328:
	;
	v1493 = int32(0)
	v1496 = v237 - int32(-64)
	v1503 = v1496
	v1504 = v1496 - int32(1)
	goto L338
L329:
	;
	goto L328
L330:
	;
	v1469 = v237 - int32(-64)
	v1470 = v1466
	v1471 = int32(511)
	goto L333
L332:
	;
	v1487 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1478)), 0, 1))) = uint8(v1487)
	goto L329
L333:
	;
	v1473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469)), 0, 1))) = uint8(v1473)
	if v1473 == int32(0) {
		goto L329
	} else {
		goto L335
	}
L334:
	;
	goto L332
L335:
	;
	v1477 = int32(1)
	v1478 = v1469 + v1477
	v1482 = v1471 - v1477
	if v1482 != 0 {
		v1469 = v1478
		v1470 = v1470 + v1477
		v1471 = v1482
		goto L333
	} else {
		goto L336
	}
L336:
	;
	goto L334
L337:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v1511) {
		goto L345
	} else {
		goto L346
	}
L338:
	;
	v1506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1503)), 0, 1))))
	if v1506 != int32(47) {
		goto L341
	} else {
		goto L342
	}
L340:
	;
	v1503 = v1503 + int32(1)
	v1504 = v1512
	goto L338
L341:
	;
	if v1506 != 0 {
		v1512 = v1504
		goto L340
	} else {
		goto L344
	}
L342:
	;
	goto L343
L343:
	;
	v1512 = v1503
	goto L340
L344:
	;
	v1511 = v1504 - v1496 + int32(1)
	goto L337
L345:
	;
	v1520 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+v1511+int32(63))), 0, 1))) = uint8(v1520)
	v1523 = v237 - int32(-64)
	v1530 = v1523
	v1531 = v1523 - int32(1)
	goto L349
L346:
	;
	v1546 = v1493
	v1547 = v1493
	goto L347
L347:
	;
	v1548 = v1466 + v1511
	v1551 = F_strrchr(m, v1548, int32(47))
	mBase = m.M
	if v1551 != 0 {
		goto L357
	} else {
		goto L358
	}
L348:
	;
	v1546 = v1466 + v1538
	v1547 = v1511 + (v1538 ^ int32(-1))
	goto L347
L349:
	;
	v1533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1530)), 0, 1))))
	if v1533 != int32(47) {
		goto L352
	} else {
		goto L353
	}
L351:
	;
	v1530 = v1530 + int32(1)
	v1531 = v1539
	goto L349
L352:
	;
	if v1533 != 0 {
		v1539 = v1531
		goto L351
	} else {
		goto L355
	}
L353:
	;
	goto L354
L354:
	;
	v1539 = v1530
	goto L351
L355:
	;
	v1538 = v1531 - v1523 + int32(1)
	goto L348
L356:
	;
	if v1547 != 0 {
		goto L363
	} else {
		goto L364
	}
L357:
	;
	v1552 = v1551
	goto L359
L358:
	;
	v1552 = v1548
	goto L359
L359:
	;
	v1554 = F_strchr(m, v1552, int32(46))
	mBase = m.M
	if v1554 != 0 {
		goto L360
	} else {
		goto L361
	}
L360:
	;
	v1556 = v1554
	goto L362
L361:
	;
	v1555 = F_strend(m, v1552)
	mBase = m.M
	v1556 = v1555
	goto L362
L362:
	;
	goto L356
L363:
	;
	base.MemoryCopy(m, v237-int32(-64), v1546, v1547)
	goto L365
L364:
	;
	goto L365
L365:
	;
	v1562 = v237 - int32(-64) + v1547
	v1563 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1562)), 0, 1))) = uint8(v1563)
	v1565 = v1556 - v1548
	if v1565 != 0 {
		goto L366
	} else {
		goto L367
	}
L366:
	;
	base.MemoryCopy(m, v1562+int32(1), v1548, v1565)
	goto L368
L367:
	;
	goto L368
L368:
	;
	v1572 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1562+v1565+int32(1))), 0, 1))) = uint8(v1572)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4))) = v237 - int32(-64)
	F_my_error(m, int32(1472), v1572, v237)
	mBase = m.M
	v1580 = m.ExcPending
	if v1580 != 0 {
		goto L17
	} else {
		goto L369
	}
L369:
	;
	v1585 = int32(143)
	goto L323
L370:
	;
	goto L225
L371:
	;
	v1594 = int32(143)
	if v1585 == v1594 {
		v1696 = v1594
		goto L47
	} else {
		goto L372
	}
L372:
	;
	goto L220
L373:
	;
	goto L220
L374:
	;
	v1646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1635)), 0, 4)))
	v1647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1646)), 4, 4)))
	v1649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1627)), 0, 4)))
	v1650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1649)), 148, 4)))
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1650)), 0, 4)))
	v1652 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1651)), 727, 1))))
	if v1652 == int32(0) {
		goto L376
	} else {
		goto L377
	}
L375:
	;
	goto L48
L376:
	;
	v1656 = int32(4)
	v1657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1651)), 552, 4)))
	if v1657 == v1656 {
		goto L379
	} else {
		goto L380
	}
L377:
	;
	v1663 = int32(1)
	goto L378
L378:
	;
	v1664 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1651)), 736, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 8, 8))) = v1664
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647)), 0, 4))) = v1663
	v1668 = v1649 + int32(4)
	v1669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	if v1668 != v1669 {
		v1627 = v1668
		v1635 = v1646
		goto L374
	} else {
		goto L385
	}
L379:
	;
	v1660 = int32(3)
	goto L381
L380:
	;
	v1660 = v1656
	goto L381
L381:
	;
	if v1657 != 0 {
		goto L382
	} else {
		goto L383
	}
L382:
	;
	v1662 = v1660
	goto L384
L383:
	;
	v1662 = int32(2)
	goto L384
L384:
	;
	v1663 = v1662
	goto L378
L385:
	;
	goto L375
L386:
	;
	v1723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1723)), 48, 4)))
	if v1724 == int32(0) {
		goto L388
	} else {
		goto L389
	}
L387:
	;
	v1836 = m.G1
	v1839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1836+int32(368))), 0, 4)))
	goto L415
L388:
	;
	goto L387
L389:
	;
	v1727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	if v1727 != 0 {
		goto L390
	} else {
		goto L391
	}
L390:
	;
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1728)), 32, 4)))
	v1730 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 772, 4))) = v1730
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 148, 4))) = v1730
	v1735 = v1727 + int32(4)
	v1736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	if v1735 != v1736 {
		goto L393
	} else {
		goto L394
	}
L391:
	;
	v1800 = v1723
	goto L392
L392:
	;
	v1804 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800)), 69, 1))))
	if v1804 == int32(0) {
		goto L388
	} else {
		goto L411
	}
L393:
	;
	v1739 = v1735
	goto L396
L394:
	;
	v1754 = v1736
	goto L395
L395:
	;
	v1757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v1758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1757)), 8, 4)))
	if v1758 == int32(0) {
		v1767 = v1754
		goto L399
	} else {
		goto L400
	}
L396:
	;
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1739)), 0, 4)))
	v1744 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1743)), 772, 4))) = v1744
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1743)), 148, 4))) = v1744
	v1749 = v1743 + int32(4)
	v1750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	if v1749 != v1750 {
		v1739 = v1749
		goto L396
	} else {
		goto L398
	}
L397:
	;
	v1754 = v1750
	goto L395
L398:
	;
	goto L397
L399:
	;
	v1768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1767)), 0, 4)))
	if v1768 != 0 {
		goto L402
	} else {
		goto L403
	}
L400:
	;
	v1761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 0, 4)))
	if v1761 == int32(0) {
		v1767 = v1754
		goto L399
	} else {
		goto L401
	}
L401:
	;
	v1764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1754)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 0, 4))) = v1764
	v1766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	v1767 = v1766
	goto L399
L402:
	;
	v1769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v1770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1769)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1768)), 8, 4))) = v1770
	v1772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	v1773 = v1772
	goto L404
L403:
	;
	v1773 = v1767
	goto L404
L404:
	;
	v1774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1729)), 48, 4)))
	v1775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 12, 4)))
	if v1773 == v1775 {
		goto L405
	} else {
		goto L406
	}
L405:
	;
	v1777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v1778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1777)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1774)), 12, 4))) = v1778
	v1780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	v1781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1729)), 48, 4)))
	v1782 = v1781
	v1783 = v1780
	goto L407
L406:
	;
	v1782 = v1774
	v1783 = v1773
	goto L407
L407:
	;
	v1784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1782)), 16, 4)))
	if v1783 == v1784 {
		goto L408
	} else {
		goto L409
	}
L408:
	;
	v1786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v1787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1786)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1782)), 16, 4))) = v1787
	v1789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	v1790 = v1789
	goto L410
L409:
	;
	v1790 = v1783
	goto L410
L410:
	;
	v1791 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1790)), 0, 4))) = v1791
	v1793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1793)), 8, 4))) = v1791
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 8))) = int64(0)
	v1798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1800 = v1798
	goto L392
L411:
	;
	v1808 = v1800 + int32(124)
	v1809 = F___pthread_mutex_lock(m, v1808)
	mBase = m.M
	v1810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800)), 48, 4)))
	if v1810 == int32(0) {
		goto L412
	} else {
		goto L413
	}
L412:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800)), 52, 4))) = int32(0)
	v1827, v1827__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1800, int32(24), v1827, v1827__h)
	v1830 = F___pthread_mutex_unlock(m, v1808)
	mBase = m.M
	goto L388
L413:
	;
	v1813 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800)), 69, 1))) = uint8(v1813)
	v1816 = v1810 << (uint(int32(4)) % 32)
	if v1816 == v1813 {
		goto L412
	} else {
		goto L414
	}
L414:
	;
	v1819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800)), 0, 4)))
	base.MemoryFill(m, v1819, int32(0), v1816)
	goto L412
L415:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1839)), 0, 4))) = v1696
	v1843 = v1696
	goto L46
L416:
	;
	v1866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1869 = F_myrg_extra(m, v1866, int32(5), int32(0))
	mBase = m.M
	v1870 = m.ExcPending
	if v1870 != 0 {
		goto L17
	} else {
		goto L417
	}
L417:
	;
	return int32(0)
L418:
	;
	v1876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1873)), 48, 4)))
	if v1876 == int32(0) {
		v2019 = v3
		goto L1
	} else {
		goto L419
	}
L419:
	;
	v1879 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1873)), 69, 1))))
	return base.B2i32(v1879 != int32(0))
L420:
	;
	return v1883
L421:
	;
	goto L420
L422:
	;
	v1891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	if v1891 != 0 {
		goto L423
	} else {
		goto L424
	}
L423:
	;
	v1892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1892)), 32, 4)))
	v1894 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1891)), 772, 4))) = v1894
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1891)), 148, 4))) = v1894
	v1899 = v1891 + int32(4)
	v1900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	if v1899 != v1900 {
		goto L426
	} else {
		goto L427
	}
L424:
	;
	v1964 = v1887
	goto L425
L425:
	;
	v1968 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 69, 1))))
	if v1968 == int32(0) {
		goto L421
	} else {
		goto L444
	}
L426:
	;
	v1903 = v1899
	goto L429
L427:
	;
	v1918 = v1900
	goto L428
L428:
	;
	v1921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v1922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1921)), 8, 4)))
	if v1922 == int32(0) {
		v1931 = v1918
		goto L432
	} else {
		goto L433
	}
L429:
	;
	v1907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903)), 0, 4)))
	v1908 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1907)), 772, 4))) = v1908
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1907)), 148, 4))) = v1908
	v1913 = v1907 + int32(4)
	v1914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	if v1913 != v1914 {
		v1903 = v1913
		goto L429
	} else {
		goto L431
	}
L430:
	;
	v1918 = v1914
	goto L428
L431:
	;
	goto L430
L432:
	;
	v1932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 4)))
	if v1932 != 0 {
		goto L435
	} else {
		goto L436
	}
L433:
	;
	v1925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1922)), 0, 4)))
	if v1925 == int32(0) {
		v1931 = v1918
		goto L432
	} else {
		goto L434
	}
L434:
	;
	v1928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1922)), 0, 4))) = v1928
	v1930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	v1931 = v1930
	goto L432
L435:
	;
	v1933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v1934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1933)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1932)), 8, 4))) = v1934
	v1936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	v1937 = v1936
	goto L437
L436:
	;
	v1937 = v1931
	goto L437
L437:
	;
	v1938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1893)), 48, 4)))
	v1939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1938)), 12, 4)))
	if v1937 == v1939 {
		goto L438
	} else {
		goto L439
	}
L438:
	;
	v1941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v1942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1941)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1938)), 12, 4))) = v1942
	v1944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	v1945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1893)), 48, 4)))
	v1946 = v1945
	v1947 = v1944
	goto L440
L439:
	;
	v1946 = v1938
	v1947 = v1937
	goto L440
L440:
	;
	v1948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1946)), 16, 4)))
	if v1947 == v1948 {
		goto L441
	} else {
		goto L442
	}
L441:
	;
	v1950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v1951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1950)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1946)), 16, 4))) = v1951
	v1953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	v1954 = v1953
	goto L443
L442:
	;
	v1954 = v1947
	goto L443
L443:
	;
	v1955 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954)), 0, 4))) = v1955
	v1957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 8, 4))) = v1955
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 8))) = int64(0)
	v1962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v1964 = v1962
	goto L425
L444:
	;
	v1972 = v1964 + int32(124)
	v1973 = F___pthread_mutex_lock(m, v1972)
	mBase = m.M
	v1974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 48, 4)))
	if v1974 == int32(0) {
		goto L445
	} else {
		goto L446
	}
L445:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 52, 4))) = int32(0)
	v1991, v1991__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1964, int32(24), v1991, v1991__h)
	v1994 = F___pthread_mutex_unlock(m, v1972)
	mBase = m.M
	goto L421
L446:
	;
	v1977 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 69, 1))) = uint8(v1977)
	v1980 = v1974 << (uint(int32(4)) % 32)
	if v1980 == v1977 {
		goto L445
	} else {
		goto L447
	}
L447:
	;
	v1983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1964)), 0, 4)))
	base.MemoryFill(m, v1983, int32(0), v1980)
	goto L445
L448:
	;
	v2004 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397926, 0, 1))))
	if v2004 == int32(0) {
		v2019 = v3
		goto L1
	} else {
		goto L451
	}
L449:
	;
	goto L450
L450:
	;
	v2007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v2009 = F_myrg_extra(m, v2007, l1, int32(0))
	mBase = m.M
	v2010 = m.ExcPending
	if v2010 != 0 {
		goto L17
	} else {
		goto L452
	}
L451:
	;
	goto L450
L452:
	;
	v2019 = v2009
	goto L1
}
func F__ZN12ha_myisammrg7rnd_posEPhS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v12 int64
	_ = v12
	var v14 int64
	_ = v14
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v45 int64
	_ = v45
	var v54 int64
	_ = v54
	var v62 int64
	_ = v62
	var v68 int64
	_ = v68
	var v74 int64
	_ = v74
	var v84 int64
	_ = v84
	var v95 int64
	_ = v95
	var v107 int64
	_ = v107
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v125 int64
	_ = v125
	var v126 int64
	_ = v126
	var v130 int64
	_ = v130
	var v134 int64
	_ = v134
	var v138 int64
	_ = v138
	var v139 int64
	_ = v139
	var v143 int64
	_ = v143
	var v147 int64
	_ = v147
	var v148 int64
	_ = v148
	var v152 int64
	_ = v152
	var v153 int64
	_ = v153
	var v156 int64
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	switch v5 - int32(1) {
	case 0:
		v152 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v153 = v152
		v156 = v153
	case 1:
		v147 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v148 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v156 = v147 | v148<<(uint(int64(8))%64)
	case 2:
		v138 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
		v139 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v143 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v156 = v138 | v139<<(uint(int64(8))%64) | v143<<(uint(int64(16))%64)
	case 3:
		v125 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
		v126 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
		v130 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v134 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v156 = v125 | v126<<(uint(int64(8))%64) | v130<<(uint(int64(16))%64) | v134<<(uint(int64(24))%64)
	case 4:
		v107 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(1))), 0, 4)))
		v118 = int32(8)
		v156 = v107<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v112^base.I32_rotr(v112, int32(16)))&int32(-16711936))>>(uint(v118)%32))^base.I32_rotr(v112, v118))
	case 5:
		v74 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
		v84 = int64(8)
		v95 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 2))))
		v156 = v74<<(uint(int64(40))%64)&int64(280375465082880) | v74<<(uint(int64(24))%64)&int64(1095216660480) | (v74<<(uint(v84)%64)&int64(4278190080) | int64(base.Ui64(v74)>>(uint(v84)%64))&int64(16711680) | (v95<<(uint(v84)%64)&int64(65280) | int64(base.Ui64(v95<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	case 6:
		v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
		v54 = int64(16)
		v62 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
		v68 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
		v156 = v45<<(uint(int64(48))%64)&int64(71776119061217280) | (v45<<(uint(int64(32))%64)&int64(280375465082880) | v45<<(uint(v54)%64)&int64(1095216660480)) | (v45&int64(4278190080) | v62<<(uint(v54)%64)&int64(16711680) | (v68 | v62&int64(65280)))
	case 7:
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		v10 = int64(56)
		v12 = int64(65280)
		v14 = int64(40)
		v17 = int64(16711680)
		v19 = int64(24)
		v21 = int64(4278190080)
		v23 = int64(8)
		v156 = v9<<(uint(v10)%64) | v9&v12<<(uint(v14)%64) | (v9&v17<<(uint(v19)%64) | v9&v21<<(uint(v23)%64)) | (int64(base.Ui64(v9)>>(uint(v23)%64))&v21 | int64(base.Ui64(v9)>>(uint(v19)%64))&v17 | (int64(base.Ui64(v9)>>(uint(v14)%64))&v12 | int64(base.Ui64(v9)>>(uint(v10)%64))))
	default:
		v153 = int64(0)
		v156 = v153
	}
	v157 = F_myrg_rrnd(m, v4, l1, v156)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		return int32(0)
	} else {
		return v157
	}
}
func F__ZN12ha_myisammrg8rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = F_myrg_rrnd(m, v3, l1, int64(-1))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN12ha_myisammrgD0Ev(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	v3 = m.G0
	F_free_root(m, l0+int32(1248), int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		return
	}
}
func F__ZN12ha_partition10index_lastEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3504, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3504, 4))) = v6 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4))) = int32(3)
	v12 = F__ZN12ha_partition17common_first_lastEPh(m, l0, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		return v12
	}
}
func F__ZN12ha_partition10index_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3516, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3516, 4))) = v6 - int32(1)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4)))
	if v11 != int32(3) {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))))
		if v14 == int32(0) {
			v18 = F__ZN12ha_partition21handle_unordered_nextEPhb(m, l0, l1, int32(0))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				return v18
			}
		} else {
			v24 = F__ZN12ha_partition19handle_ordered_nextEPhb(m, l0, l1, int32(0))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v26 = v24
				return v26
			}
		}
	} else {
		v26 = int32(131)
		return v26
	}
}
func F__ZN12ha_partition10pre_ft_endEv(m *base.Module, l0 int32) int32 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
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
	var v57 int64
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v93 int32
	_ = v93
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	v8 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v8)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4)))
	if v10 == v8 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	if v13 == int32(-1) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4))) = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v7)
	v93 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1332, 4))) = v93
	return v93
L4:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v41 = v39
	v43 = v39
	goto L12
L5:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v16 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v19&int32(1) == int32(0) {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v13<<(uint(int32(2))%32))), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 340, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32, int32) int32)(m, v28, int32(4))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L8
L10:
	;
	return int32(0)
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = int32(-1)
	goto L4
L12:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 168, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v51 = (v41 - v48) >> (uint(int32(2)) % 32)
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(base.Ui32(v51)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v57)>>(uint(base.I64_extend_i32_u(v51))%64))&int64(1) == int64(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L3
L14:
	;
	v77 = int32(4)
	v80 = v43 + v77
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	if v81 != 0 {
		v41 = v41 + v77
		v43 = v80
		goto L12
	} else {
		goto L21
	}
L15:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v66 == int32(1) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 276, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32) int32)(m, v64)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L10
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 272, 4)))
	m.T0[v72].(func(*base.Module, int32))(m, v64)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L10
	} else {
		goto L20
	}
L19:
	;
	goto L14
L20:
	;
	goto L14
L21:
	;
	goto L13
}
func F__ZN12ha_partition10update_rowEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int64
	_ = v38
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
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
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int64
	_ = v99
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int64
	_ = v123
	var v132 int32
	_ = v132
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int64
	_ = v180
	var v184 int64
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v199 int64
	_ = v199
	var v224 int32
	_ = v224
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4))) = int32(0)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v26 = F__Z16get_part_for_bufPKhS0_P14partition_infoPj(m, l2, v22, v23, v11+int32(12))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	goto L1
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	if v14 != 0 {
		v17 = v14
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v16 = F__current_thd(m)
	mBase = m.M
	v17 = v16
	goto L2
L6:
	;
	goto L5
L7:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 132, 4)))
	if v84 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L8:
	;
	return int32(0)
L9:
	;
	if v26 != 0 {
		v80 = v26
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 192, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(base.Ui32(v32)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v38)>>(uint(base.I64_extend_i32_u(v32))%64))&int64(1) == int64(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v80 = int32(178)
	goto L7
L12:
	;
	goto L13
L13:
	;
	F__ZN12ha_partition22start_part_bulk_insertEP3THDj(m, l0, v17, v32)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v20 == v48 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v20<<(uint(int32(2))%32))), 0, 4)))
	v55 = F__ZN7handler13ha_update_rowEPKhS1_(m, v54, l1, l2)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L8
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 128, 4))) = int32(0)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v48<<(uint(int32(2))%32))), 0, 4)))
	v66 = F__ZN7handler12ha_write_rowEPKh(m, v65, l2)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L8
	} else {
		goto L19
	}
L18:
	;
	v80 = v55
	goto L7
L19:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 128, 4))) = v58
	if v66 != 0 {
		v80 = v66
		goto L7
	} else {
		goto L20
	}
L20:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v20<<(uint(int32(2))%32))), 0, 4)))
	v75 = F__ZN7handler13ha_delete_rowEPKh(m, v74, l1)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L8
	} else {
		goto L21
	}
L21:
	;
	if v75 != 0 {
		v80 = v75
		goto L7
	} else {
		goto L22
	}
L22:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v77
	v80 = int32(0)
	goto L7
L23:
	;
	m.G0 = v11 + int32(16)
	return v80
L24:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 36, 4)))
	if l2 != v87 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 696, 4)))
	if v90 != 0 {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 340, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 100, 2))))
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(base.Ui32(v93)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if int64(base.Ui64(v99)>>(uint(base.I64_extend_i32_u(v93))%64))&int64(1) == int64(0) {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 1))))
	if v107 == int32(1) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 1))))
	if v259 != int32(1) {
		goto L23
	} else {
		goto L64
	}
L29:
	;
	v111 = l0 + int32(1552)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
	if base.Ui32(v115) <= base.Ui32(v116) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L31
L31:
	;
	v248 = F__ZN12ha_partition4infoEj(m, l0, int32(64))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L8
	} else {
		goto L63
	}
L32:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v144) <= base.Ui32(v143) {
		goto L28
	} else {
		goto L42
	}
L33:
	;
	v119 = int32(0)
	v120 = v115
	goto L36
L34:
	;
	goto L35
L35:
	;
	v143 = int32(-1)
	goto L32
L36:
	;
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8)))
	if v123 != int64(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L35
L38:
	;
	v143 = base.I32_wrap_i64(base.I64_ctz(v123)) + v119
	goto L32
L39:
	;
	goto L40
L40:
	;
	v132 = v120 + int32(8)
	if base.Ui32(v132) <= base.Ui32(v116) {
		v119 = v119 - int32(-64)
		v120 = v132
		goto L36
	} else {
		goto L41
	}
L41:
	;
	goto L37
L42:
	;
	v148 = v143
	goto L43
L43:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v148<<(uint(int32(2))%32))), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 368, 4)))
	v161 = m.T0[v160].(func(*base.Module, int32) int32)(m, v158)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L8
	} else {
		goto L45
	}
L44:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v237 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 4, 1))) = uint8(v237)
	goto L31
L45:
	;
	if v161 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v169 = int32(-1)
	v171 = v148 + int32(1)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
	if base.Ui32(v172) <= base.Ui32(v171) {
		v224 = v169
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L48
L48:
	;
	goto L44
L49:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v233) < base.Ui32(v234) {
		v148 = v233
		goto L43
	} else {
		goto L62
	}
L50:
	;
	v233 = v224
	goto L49
L51:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v179 = v174 + int32(base.Ui32(v171)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 8)))
	v184 = v180 & (int64(-1) << (uint(base.I64_extend_i32_u(v171)) % 64))
	if v184 == int64(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
	v190 = v179 + int32(8)
	v191 = v171
	goto L55
L53:
	;
	goto L54
L54:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v184)>>(uint(base.I64_extend_i32_u(v171&int32(63)))%64)))&int32(1) != 0 {
		goto L59
	} else {
		goto L60
	}
L55:
	;
	if base.Ui32(v187) < base.Ui32(v190) {
		v224 = v169
		goto L50
	} else {
		goto L57
	}
L56:
	;
	v233 = base.I32_wrap_i64(base.I64_ctz(v199)) | v198&int32(-64)
	goto L49
L57:
	;
	v198 = v191 - int32(-64)
	v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 8)))
	if v199 == int64(0) {
		v190 = v190 + int32(8)
		v191 = v198
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	v233 = v171
	goto L49
L60:
	;
	goto L61
L61:
	;
	v224 = base.I32_wrap_i64(base.I64_ctz(v184)) | v171&int32(-64)
	goto L50
L62:
	;
	goto L28
L63:
	;
	goto L28
L64:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 132, 4)))
	F__ZN12ha_partition28set_auto_increment_if_higherEP5Field(m, l0, v263)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L8
	} else {
		goto L65
	}
L65:
	;
	goto L23
}
func F__ZN12ha_partition13del_ren_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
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
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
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
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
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
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v292 int32
	_ = v292
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(2096)
	m.G0 = v13
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 520, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1036, 4))) = v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 516, 4))) = v4
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v23 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	if v28 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	goto L1
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	if v24 != 0 {
		v27 = v24
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v26 = F__current_thd(m)
	mBase = m.M
	v27 = v26
	goto L2
L6:
	;
	goto L5
L7:
	;
	m.G0 = v13 + int32(2096)
	return v292
L8:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 112, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 9, 1))))
	if v66&int32(128) != 0 {
		goto L28
	} else {
		goto L29
	}
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	v30 = F__ZN12ha_partition13read_par_fileEPKc(m, l0, l1)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v47 = m.G1
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(368))), 0, 4)))
	goto L23
L11:
	;
	v38 = F__ZN12ha_partition19get_def_part_engineEPKc(m, l0, l1)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L13
	} else {
		goto L19
	}
L12:
	;
	v34 = F__ZN12ha_partition18re_create_par_fileEPKc(m, l0, l1)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L13
	} else {
		goto L15
	}
L13:
	;
	return int32(0)
L14:
	;
	switch v30 {
	case 0:
		goto L11
	case 1:
		goto L12
	default:
		goto L10
	}
L15:
	;
	if v34 != 0 {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v36 = F__ZN12ha_partition13read_par_fileEPKc(m, l0, l1)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	if v36 != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	goto L11
L19:
	;
	if v38 == int32(0) {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	v42 = F__ZN12ha_partition18setup_engine_arrayEP11st_mem_rootP10handlerton(m, l0, v29, v38)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	if v42 == int32(0) {
		goto L8
	} else {
		goto L22
	}
L22:
	;
	goto L10
L23:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v51 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v292 = int32(44)
	goto L7
L25:
	;
	goto L26
L26:
	;
	v55 = m.G1
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(368))), 0, 4)))
	goto L27
L27:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v292 = v59
	goto L7
L28:
	;
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 7472, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 7472, 8))) = v69 | int64(268435456)
	goto L30
L29:
	;
	goto L30
L30:
	;
	if l2 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v78 = int32(8779250)
	goto L33
L32:
	;
	v74 = F__ZN7handler12delete_tableEPKc(m, l0, l1)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L13
	} else {
		goto L34
	}
L33:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 112, 4)))
	v82 = F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc(m, v27, v81, v78)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L13
	} else {
		goto L36
	}
L34:
	;
	if v74 != 0 {
		v292 = v74
		goto L7
	} else {
		goto L35
	}
L35:
	;
	v78 = int32(8747624)
	goto L33
L36:
	;
	if v82 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v292 = int32(0)
	goto L7
L38:
	;
	goto L39
L39:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if l1 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v86 = F_strlen(m, l1)
	mBase = m.M
	v88 = v86
	goto L42
L41:
	;
	v88 = int32(0)
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1044, 4))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1040, 4))) = l1
	F__ZNK7handler22get_canonical_filenameERK11Lex_cstringP17Table_path_buffer(m, v13+int32(1568), v85, v13+int32(1040), v13+int32(520))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L13
	} else {
		goto L43
	}
L43:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1568, 4)))
	if l2 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	if base.Ui32(v234) < base.Ui32(v230) {
		goto L86
	} else {
		goto L87
	}
L45:
	;
	v222 = F__ZN7handler12rename_tableEPKcS1_(m, l0, l2, l1)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L13
	} else {
		goto L85
	}
L46:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 112, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 164, 4)))
	if v200 == int32(0) {
		v292 = v194
		goto L7
	} else {
		goto L73
	}
L47:
	;
	v108 = v62
	v109 = v63
	v110 = int32(0)
	goto L50
L48:
	;
	goto L49
L49:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v136 = F_strlen(m, l2)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1044, 4))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1040, 4))) = l2
	F__ZNK7handler22get_canonical_filenameERK11Lex_cstringP17Table_path_buffer(m, v13+int32(1568), v135, v13+int32(1040), v13)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L13
	} else {
		goto L60
	}
L50:
	;
	v116 = int32(0)
	v118 = F__Z21create_partition_namePcmPKcS1_jb(m, v13+int32(1568), int32(513), v99, v108, v116, v116)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L13
	} else {
		goto L52
	}
L51:
	;
	v193 = v133
	v194 = v129
	v196 = v4
	goto L46
L52:
	;
	if v118 != 0 {
		v228 = v118
		v230 = v109
		v233 = v4
		goto L44
	} else {
		goto L53
	}
L53:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 620, 4)))
	v125 = m.T0[v124].(func(*base.Module, int32, int32) int32)(m, v120, v13+int32(1568))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L13
	} else {
		goto L54
	}
L54:
	;
	v127 = F_strlen(m, v108)
	mBase = m.M
	goto L55
L55:
	;
	if v125 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v129 = v125
	goto L58
L57:
	;
	v129 = v110
	goto L58
L58:
	;
	v133 = v109 + int32(4)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	if v134 != 0 {
		v108 = v127 + v108 + int32(1)
		v109 = v133
		v110 = v129
		goto L50
	} else {
		goto L59
	}
L59:
	;
	goto L51
L60:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1568, 4)))
	v151 = v62
	v152 = v63
	goto L61
L61:
	;
	v159 = int32(0)
	v161 = F__Z21create_partition_namePcmPKcS1_jb(m, v13+int32(1568), int32(513), v99, v151, v159, v159)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L13
	} else {
		goto L63
	}
L62:
	;
	v184 = F__ZN7handler12rename_tableEPKcS1_(m, l0, l1, l2)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L13
	} else {
		goto L71
	}
L63:
	;
	if v161 != 0 {
		v228 = v161
		v230 = v152
		v233 = v145
		goto L44
	} else {
		goto L64
	}
L64:
	;
	v166 = int32(0)
	v168 = F__Z21create_partition_namePcmPKcS1_jb(m, v13+int32(1040), int32(513), v145, v151, v166, v166)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L13
	} else {
		goto L65
	}
L65:
	;
	if v168 != 0 {
		v228 = v168
		v230 = v152
		v233 = v145
		goto L44
	} else {
		goto L66
	}
L66:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v175 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v170, v13+int32(1568), v13+int32(1040))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L13
	} else {
		goto L67
	}
L67:
	;
	if v175 != 0 {
		v228 = v175
		v230 = v152
		v233 = v145
		goto L44
	} else {
		goto L68
	}
L68:
	;
	v177 = F_strlen(m, v151)
	mBase = m.M
	goto L69
L69:
	;
	v182 = v152 + int32(4)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v183 != 0 {
		v151 = v177 + v151 + int32(1)
		v152 = v182
		goto L61
	} else {
		goto L70
	}
L70:
	;
	goto L62
L71:
	;
	if v184 != 0 {
		goto L45
	} else {
		goto L72
	}
L72:
	;
	v193 = v182
	v194 = int32(0)
	v196 = v145
	goto L46
L73:
	;
	if l2 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v205 = int32(2)
	goto L76
L75:
	;
	v205 = int32(1)
	goto L76
L76:
	;
	v206 = m.T0[v200].(func(*base.Module, int32, int32, int32) int32)(m, l2, l1, v205)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L13
	} else {
		goto L77
	}
L77:
	;
	if v206 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v208 = v206
	goto L80
L79:
	;
	v208 = v194
	goto L80
L80:
	;
	if l2 == int32(0) {
		v292 = v208
		goto L7
	} else {
		goto L81
	}
L81:
	;
	if v206 == int32(0) {
		v292 = v208
		goto L7
	} else {
		goto L82
	}
L82:
	;
	v213 = F__ZN7handler12rename_tableEPKcS1_(m, l0, l2, l1)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L13
	} else {
		goto L83
	}
L83:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 112, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 164, 4)))
	v220 = m.T0[v219].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, int32(2))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L13
	} else {
		goto L84
	}
L84:
	;
	v228 = v206
	v230 = v193
	v233 = v196
	goto L44
L85:
	;
	v228 = v184
	v230 = v182
	v233 = v145
	goto L44
L86:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4)))
	v238 = v234
	v242 = v236
	goto L89
L87:
	;
	goto L88
L88:
	;
	v292 = v228
	goto L7
L89:
	;
	v250 = int32(0)
	v252 = F__Z21create_partition_namePcmPKcS1_jb(m, v13+int32(1568), int32(513), v99, v242, v250, v250)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L13
	} else {
		goto L92
	}
L90:
	;
	goto L88
L91:
	;
	v268 = F_strlen(m, v242)
	mBase = m.M
	goto L97
L92:
	;
	if v252 != 0 {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v257 = int32(0)
	v259 = F__Z21create_partition_namePcmPKcS1_jb(m, v13+int32(1040), int32(513), v233, v242, v257, v257)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L13
	} else {
		goto L94
	}
L94:
	;
	if v259 != 0 {
		goto L91
	} else {
		goto L95
	}
L95:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v266 = F__ZN7handler15ha_rename_tableEPKcS1_(m, v261, v13+int32(1040), v13+int32(1568))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L13
	} else {
		goto L96
	}
L96:
	;
	goto L91
L97:
	;
	v273 = v238 + int32(4)
	if base.Ui32(v273) < base.Ui32(v230) {
		v238 = v273
		v242 = v268 + v242 + int32(1)
		goto L89
	} else {
		goto L98
	}
L98:
	;
	goto L90
}
func F__ZN12ha_partition13set_end_rangeEPK12st_key_rangeN7handler25enum_range_scan_directionE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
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
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int64
	_ = v50
	var v59 int32
	_ = v59
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v109 int64
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v149 int32
	_ = v149
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(0)
	if l1 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v38 = v36 + int32(168)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	if base.Ui32(v42) <= base.Ui32(v43) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v9 = int32(336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = l0 + v9
	v12 = int32(0)
	base.Simd_p_fx109(m, l1, l0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v19 == int32(3) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	goto L1
L5:
	;
	v22 = int32(-1)
	goto L7
L6:
	;
	v22 = v12
	goto L7
L7:
	;
	if v19 == int32(4) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v25 = int32(1)
	goto L10
L9:
	;
	v25 = v22
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 112, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v29*int32(120))), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v33
	goto L4
L11:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v70) < base.Ui32(v71) {
		goto L21
	} else {
		goto L22
	}
L12:
	;
	v46 = int32(0)
	v47 = v42
	goto L15
L13:
	;
	goto L14
L14:
	;
	v70 = int32(-1)
	goto L11
L15:
	;
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
	if v50 != int64(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v70 = base.I32_wrap_i64(base.I64_ctz(v50)) + v46
	goto L11
L18:
	;
	goto L19
L19:
	;
	v59 = v47 + int32(8)
	if base.Ui32(v59) <= base.Ui32(v43) {
		v46 = v46 - int32(-64)
		v47 = v59
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	v76 = v70
	goto L24
L22:
	;
	goto L23
L23:
	;
	return
L24:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v76<<(uint(int32(2))%32))), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 260, 4)))
	m.T0[v84].(func(*base.Module, int32, int32, int32))(m, v82, l1, l2)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	return
L27:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v89 = v87 + int32(168)
	v94 = int32(-1)
	v96 = v76 + int32(1)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	if base.Ui32(v97) <= base.Ui32(v96) {
		v149 = v94
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v158) < base.Ui32(v159) {
		v76 = v158
		goto L24
	} else {
		goto L41
	}
L29:
	;
	v158 = v149
	goto L28
L30:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v104 = v99 + int32(base.Ui32(v96)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 8)))
	v109 = v105 & (int64(-1) << (uint(base.I64_extend_i32_u(v96)) % 64))
	if v109 == int64(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
	v115 = v104 + int32(8)
	v116 = v96
	goto L34
L32:
	;
	goto L33
L33:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v109)>>(uint(base.I64_extend_i32_u(v96&int32(63)))%64)))&int32(1) != 0 {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	if base.Ui32(v112) < base.Ui32(v115) {
		v149 = v94
		goto L29
	} else {
		goto L36
	}
L35:
	;
	v158 = base.I32_wrap_i64(base.I64_ctz(v124)) | v123&int32(-64)
	goto L28
L36:
	;
	v123 = v116 - int32(-64)
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8)))
	if v124 == int64(0) {
		v115 = v115 + int32(8)
		v116 = v123
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v158 = v96
	goto L28
L39:
	;
	goto L40
L40:
	;
	v149 = base.I32_wrap_i64(base.I64_ctz(v109)) | v96&int32(-64)
	goto L29
L41:
	;
	goto L25
}
func F__ZN12ha_partition13set_part_infoEP14partition_info(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4))) = l1
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 320, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))) = uint8(base.B2i32(v4 != int32(0)))
	return
}
func F__ZN12ha_partition17common_index_readEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int64
	_ = v103
	var v112 int32
	_ = v112
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	v4 = int32(0)
	if l2 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v80 == v81 {
		goto L20
	} else {
		goto L21
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v16 = v14 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4))) = v16
	v80 = v4
	v81 = v16
	goto L1
L3:
	;
	goto L4
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 4)))
	v22 = int32(0)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4)))
	v26 = v23 + v19*int32(120)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1867, 1))))
	if v30&int32(8) != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1436, 4))) = v63
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	F__Z17get_partition_setPK5TABLEPhjPK12st_key_rangeP13part_id_range(m, v65, l1, v66, l0+int32(1432), l0+int32(1416))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L16
	} else {
		goto L17
	}
L6:
	;
	goto L5
L7:
	;
	v33 = int32(24)
	goto L9
L8:
	;
	v33 = int32(16)
	goto L9
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v33)), 0, 4)))
	if v35 == int32(0) {
		v63 = v22
		goto L6
	} else {
		goto L10
	}
L10:
	;
	if v21 == int32(0) {
		v63 = v22
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4)))
	v47 = v40 + int32(16)
	v49 = v21
	v50 = int32(0)
	goto L12
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v52 = v51 + v50
	if base.Ui32(v40+v35*int32(28)) <= base.Ui32(v47+int32(12)) {
		v63 = v52
		goto L6
	} else {
		goto L14
	}
L13:
	;
	v63 = v52
	goto L6
L14:
	;
	v59 = int32(base.Ui32(v49) >> (uint(int32(1)) % 32))
	if v59 != 0 {
		v47 = v47 + int32(28)
		v49 = v59
		v50 = v52
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	return int32(0)
L17:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v75) <= base.Ui32(v76) {
		v80 = v75
		v81 = v76
		goto L1
	} else {
		goto L18
	}
L18:
	;
	return int32(137)
L19:
	;
	v140 = int32(0)
	if l2 == v140 {
		v149 = v140
		goto L41
	} else {
		goto L42
	}
L20:
	;
	v87 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))) = uint8(v87)
	goto L19
L21:
	;
	goto L22
L22:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v91 = v89 + int32(168)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	if base.Ui32(v95) <= base.Ui32(v96) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v123 == int32(-1) {
		goto L33
	} else {
		goto L34
	}
L24:
	;
	v99 = int32(0)
	v100 = v95
	goto L27
L25:
	;
	goto L26
L26:
	;
	v123 = int32(-1)
	goto L23
L27:
	;
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8)))
	if v103 != int64(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	v123 = base.I32_wrap_i64(base.I64_ctz(v103)) + v99
	goto L23
L30:
	;
	goto L31
L31:
	;
	v112 = v100 + int32(8)
	if base.Ui32(v112) <= base.Ui32(v96) {
		v99 = v99 - int32(-64)
		v100 = v112
		goto L27
	} else {
		goto L32
	}
L32:
	;
	goto L28
L33:
	;
	return int32(137)
L34:
	;
	goto L35
L35:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	if base.Ui32(v128) < base.Ui32(v123) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v123
	goto L38
L37:
	;
	goto L38
L38:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1468, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))) = uint8(v131)
	v133 = F__ZN12ha_partition22can_skip_merging_scansEv(m, l0)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L16
	} else {
		goto L39
	}
L39:
	;
	if v133 == int32(0) {
		goto L19
	} else {
		goto L40
	}
L40:
	;
	v137 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))) = uint8(v137)
	goto L19
L41:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))))
	if v150 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1444, 4)))
	if base.Ui32(int32(7)) < base.Ui32(v143) {
		v149 = v140
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v149 = int32(base.Ui32(int32(208)) >> (uint(v143) % 32))
	goto L41
L44:
	;
	return v165
L45:
	;
	v154 = F__ZN12ha_partition15handle_pre_scanEbb(m, l0, int32(0))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L16
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v163 = F__ZN12ha_partition25handle_ordered_index_scanEPhb(m, l0, l1, v149&int32(1))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L16
	} else {
		goto L51
	}
L48:
	;
	if v154 != 0 {
		v165 = v154
		goto L44
	} else {
		goto L49
	}
L49:
	;
	v158 = F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m, l0, l1, v149&int32(1))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L16
	} else {
		goto L50
	}
L50:
	;
	return v158
L51:
	;
	v165 = v163
	goto L44
}
func F__ZN12ha_partition17return_top_recordEPh(m *base.Module, l0 int32, l1 int32) {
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
	var v13 int32
	_ = v13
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
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 2))))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	if v9 != 0 {
		base.MemoryCopy(m, l1, v7+int32(6), v9)
	} else {
	}
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 608, 4)))
	if v15 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb(m, l0, l1, v16, int32(1))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v21 = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4))) = v8
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v8
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 472, 4))) = int32(0)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v8<<(uint(int32(2))%32))), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 464, 4)))
			m.T0[v32].(func(*base.Module, int32))(m, v30)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		v21 = v13
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 472, 4))) = int32(0)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v8<<(uint(int32(2))%32))), 0, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 464, 4)))
		m.T0[v32].(func(*base.Module, int32))(m, v30)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN12ha_partition17start_bulk_updateEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	v4, v4__h = 0x0, 0x0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v9 = v7 + int32(112)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 340, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v18 = v17
	v19 = v16
	goto L3
L1:
	;
	return v64
L2:
	;
	if v39 != 0 {
		v64 = int32(1)
		goto L1
	} else {
		goto L9
	}
L3:
	;
	if base.Ui32(v15) < base.Ui32(v18) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v39 = int32(1)
	goto L2
L5:
	;
	v39 = int32(0)
	goto L2
L6:
	;
	goto L7
L7:
	;
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	v27 = int32(8)
	if v25&v26 == int64(0) {
		v18 = v18 + v27
		v19 = v19 + v27
		goto L3
	} else {
		goto L8
	}
L8:
	;
	goto L4
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v41 = v40
	v42 = v5
	goto L10
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1056, 8))) = int64(0)
	v47, v47__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v41, int32(1040), v47, v47__h)
	base.Simd_p_v128_store(m, v41, int32(1024), v4, v4__h)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 124, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v52)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v64 = v55
	goto L1
L12:
	;
	return int32(0)
L13:
	;
	if v55 != 0 {
		v64 = v55
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v60 = v42 + int32(4)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if v61 != 0 {
		v41 = v61
		v42 = v60
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L11
}
func F__ZN12ha_partition18assign_to_keycacheEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj(m, l0, l1, l2, int32(5))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN12ha_partition18can_switch_enginesEv(m *base.Module, l0 int32) int32 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v8 = v7
	v9 = v4 + int32(4)
	goto L1
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 412, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return v13
L3:
	;
	return int32(0)
L4:
	;
	if v13 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v17 != 0 {
		v8 = v17
		v9 = v9 + int32(4)
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L2
L8:
	;
	goto L7
}
func F__ZN12ha_partition18direct_update_rowsEPyS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int64
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int64
	_ = v70
	var v74 int32
	_ = v74
	var v76 int64
	_ = v76
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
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
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v141 int64
	_ = v141
	var v142 int64
	_ = v142
	var v145 int64
	_ = v145
	var v146 int64
	_ = v146
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	v4 = int32(0)
	v11 = int64(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v11
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v23 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v37 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v37
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v37
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v42) < base.Ui32(v41) {
		v210 = v4
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v24 = int32(408)
	goto L4
L3:
	;
	v24 = int32(404)
	goto L4
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v24)), 0, 4)))
	if v26 != int32(2) {
		v36 = v4
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4)))
	if v30 != int32(1) {
		v36 = int32(0)
		goto L1
	} else {
		goto L6
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4))) = int32(2)
	v36 = int32(1)
	goto L1
L7:
	;
	m.G0 = v14 + int32(16)
	return v210
L8:
	;
	v52 = v41
	v54 = v41 << (uint(int32(2)) % 32)
	goto L11
L9:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+v200)), 0, 4)))
	v204 = m.T0[v203].(func(*base.Module, int32) int32)(m, v59)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L29
	} else {
		goto L61
	}
L10:
	;
	v195 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 352, 4))) = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 404, 4))) = v195
	v200 = int32(644)
	goto L9
L11:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v54)), 0, 4)))
	v62 = int64(1) << (uint(base.I64_extend_i32_u(v52)) % 64)
	v66 = int32(base.Ui32(v52)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 168, 4)))
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v68)), 0, 8)))
	if v62&v70 == int64(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v210 = int32(0)
	goto L7
L13:
	;
	if v36 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L14:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 192, 4)))
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v66)), 0, 8)))
	if v76&v62 == int64(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v36 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	if v132 != 0 {
		goto L43
	} else {
		goto L44
	}
L17:
	;
	v128 = F__ZN7handler21ha_direct_update_rowsEPyS0_(m, v59, v14+int32(8), v14)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L29
	} else {
		goto L42
	}
L18:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 676, 4)))
	v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v59)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L29
	} else {
		goto L41
	}
L19:
	;
	if v80&int32(1) == int32(0) {
		goto L17
	} else {
		goto L40
	}
L20:
	;
	v86 = v80 & int32(1)
	if v86 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v87 = int32(408)
	goto L23
L22:
	;
	v87 = int32(404)
	goto L23
L23:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v87)), 0, 4)))
	if v89 != 0 {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if v86 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v111 != 0 {
		v210 = v111
		goto L7
	} else {
		goto L38
	}
L26:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 176, 4)))
	v95 = m.T0[v94].(func(*base.Module, int32, int32) int32)(m, v59, int32(1))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 640, 4)))
	v103 = m.T0[v102].(func(*base.Module, int32, int32) int32)(m, v59, int32(1))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L29
	} else {
		goto L34
	}
L29:
	;
	return int32(0)
L30:
	;
	if v95 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v99 = int32(0)
	goto L33
L32:
	;
	v99 = int32(2)
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 408, 4))) = v99
	v111 = v95
	goto L25
L34:
	;
	v105 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 352, 4))) = v105
	if v103 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v109 = v105
	goto L37
L36:
	;
	v109 = int32(2)
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 404, 4))) = v109
	v111 = v103
	goto L25
L38:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v112 != 0 {
		goto L18
	} else {
		goto L39
	}
L39:
	;
	goto L17
L40:
	;
	goto L18
L41:
	;
	v132 = v122
	goto L16
L42:
	;
	v132 = v128
	goto L16
L43:
	;
	if v36 == int32(0) {
		v210 = v132
		goto L7
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v141 + v142
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v145 + v146
	goto L13
L46:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v135 != int32(1) {
		goto L10
	} else {
		goto L47
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 408, 4))) = int32(0)
	v200 = int32(180)
	goto L9
L48:
	;
	v191 = v52 + int32(1)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v191) <= base.Ui32(v192) {
		v52 = v191
		v54 = v54 + int32(4)
		goto L11
	} else {
		goto L60
	}
L49:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v153 == int32(1) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v181)), 0, 4)))
	v185 = m.T0[v184].(func(*base.Module, int32) int32)(m, v59)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L29
	} else {
		goto L58
	}
L51:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 408, 4)))
	switch v157 - int32(1) {
	case 0:
		v161 = int32(188)
		goto L54
	case 1:
		goto L55
	default:
		goto L48
	}
L52:
	;
	goto L53
L53:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 404, 4)))
	switch v164 - int32(1) {
	case 0:
		goto L57
	case 1:
		goto L56
	default:
		goto L48
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 408, 4))) = int32(0)
	v181 = v161
	goto L50
L55:
	;
	v161 = int32(180)
	goto L54
L56:
	;
	v176 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 352, 4))) = v176
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 404, 4))) = v176
	v181 = int32(644)
	goto L50
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 388, 4))) = int32(64)
	v169 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 404, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 352, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 332, 4))) = v169
	v181 = int32(636)
	goto L50
L58:
	;
	if v185 != 0 {
		v210 = v185
		goto L7
	} else {
		goto L59
	}
L59:
	;
	goto L48
L60:
	;
	goto L12
L61:
	;
	v210 = v132
	goto L7
}
func F__ZN12ha_partition18index_read_idx_mapEPhjPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v117 int64
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v132 int64
	_ = v132
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3508, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3508, 4))) = v11 - int32(1)
	if l5 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v180
L2:
	;
	v17 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1444, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4))) = l3
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
	v26 = v23 + l2*int32(120)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1867, 1))))
	if v30&int32(8) != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	goto L4
L4:
	;
	v173 = F__ZN7handler18index_read_idx_mapEPhjPKhj16ha_rkey_function(m, l0, l1, l2, l3, l4, l5)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L16
	} else {
		goto L39
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1436, 4))) = v63
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	F__Z17get_partition_setPK5TABLEPhjPK12st_key_rangeP13part_id_range(m, v65, l1, l2, l0+int32(1432), l0+int32(1416))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L16
	} else {
		goto L17
	}
L6:
	;
	goto L5
L7:
	;
	v33 = int32(24)
	goto L9
L8:
	;
	v33 = int32(16)
	goto L9
L9:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v33)), 0, 4)))
	if v35 == int32(0) {
		v63 = v17
		goto L6
	} else {
		goto L10
	}
L10:
	;
	if l4 == int32(0) {
		v63 = v17
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4)))
	v47 = v40 + int32(16)
	v49 = l4
	v50 = int32(0)
	goto L12
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v52 = v51 + v50
	if base.Ui32(v40+v35*int32(28)) <= base.Ui32(v47+int32(12)) {
		v63 = v52
		goto L6
	} else {
		goto L14
	}
L13:
	;
	v63 = v52
	goto L6
L14:
	;
	v59 = int32(base.Ui32(v49) >> (uint(int32(1)) % 32))
	if v59 != 0 {
		v47 = v47 + int32(28)
		v49 = v59
		v50 = v52
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	return int32(0)
L17:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v76) < base.Ui32(v75) {
		v180 = int32(120)
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v84 = v75
	goto L19
L19:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v84<<(uint(int32(2))%32))), 0, 4)))
	v91 = F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m, v90, l1, l2, l3, l4)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L16
	} else {
		goto L23
	}
L20:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v169) < base.Ui32(v84) {
		v180 = v91
		goto L1
	} else {
		goto L38
	}
L21:
	;
	goto L20
L22:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v97 = v95 + int32(168)
	v102 = int32(-1)
	v104 = v84 + int32(1)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4)))
	if base.Ui32(v105) <= base.Ui32(v104) {
		v157 = v102
		goto L25
	} else {
		goto L26
	}
L23:
	;
	switch v91 - int32(120) {
	case 0, 17:
		goto L22
	default:
		goto L21
	}
L24:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v166) <= base.Ui32(v167) {
		v84 = v166
		goto L19
	} else {
		goto L37
	}
L25:
	;
	v166 = v157
	goto L24
L26:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v112 = v107 + int32(base.Ui32(v104)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 8)))
	v117 = v113 & (int64(-1) << (uint(base.I64_extend_i32_u(v104)) % 64))
	if v117 == int64(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v123 = v112 + int32(8)
	v124 = v104
	goto L30
L28:
	;
	goto L29
L29:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v117)>>(uint(base.I64_extend_i32_u(v104&int32(63)))%64)))&int32(1) != 0 {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	if base.Ui32(v120) < base.Ui32(v123) {
		v157 = v102
		goto L25
	} else {
		goto L32
	}
L31:
	;
	v166 = base.I32_wrap_i64(base.I64_ctz(v132)) | v131&int32(-64)
	goto L24
L32:
	;
	v131 = v124 - int32(-64)
	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 8)))
	if v132 == int64(0) {
		v123 = v123 + int32(8)
		v124 = v131
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v166 = v104
	goto L24
L35:
	;
	goto L36
L36:
	;
	v157 = base.I32_wrap_i64(base.I64_ctz(v117)) | v104&int32(-64)
	goto L25
L37:
	;
	v180 = v91
	goto L1
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v84
	return v91
L39:
	;
	v180 = v173
	goto L1
}
func F__ZN12ha_partition18update_create_infoEP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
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
	var v49 int32
	_ = v49
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v61 int64
	_ = v61
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v291 int64
	_ = v291
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v366 int64
	_ = v366
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v470 int64
	_ = v470
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v503 int32
	_ = v503
	v3 = int32(0)
	v6, v6__h = 0x0, 0x0
	v20 = m.G0
	v22 = v20 - int32(336)
	m.G0 = v22
	v25 = F__ZN12ha_partition4infoEj(m, l0, int32(272))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v28 = F__ZN12ha_partition4infoEj(m, l0, int32(64))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 1))))
	if v30&int32(1) == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v35
	goto L6
L5:
	;
	goto L6
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 8))) = int64(0)
	if v37 == int32(-1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	m.G0 = v22 + int32(336)
	return
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 332, 4)))
	if v44 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v45 = base.I32_div_u_s(v42, v44)
	v46 = v45
	goto L11
L10:
	;
	v46 = v42
	goto L11
L11:
	;
	v49 = int32(0)
	base.MemoryFill(m, v22+int32(8), v49, int32(216))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 228, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 224, 4))) = int32(8777533)
	v56, v56__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v22, int32(232), v56, v56__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 248, 1))) = uint8(v49)
	v61 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 252, 8))) = v61
	base.Simd_p_v128_store(m, v22, int32(260), v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 276, 1))) = uint8(v49)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 284, 8))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 280, 4))) = int32(-1)
	base.Simd_p_v128_store(m, v22, int32(292), v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 308, 1))) = uint8(v49)
	base.Simd_p_v128_store(m, v22, int32(312), v6, v6__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 325, 8))) = v61
	if v46 == v49 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v82 = v43 + int32(16)
	if v44 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v233 = v22 + int32(312)
	v235 = v22 + int32(284)
	v237 = v22 + int32(252)
	v239 = v22 + int32(232)
	if v44 != 0 {
		goto L40
	} else {
		goto L41
	}
L14:
	;
	v91 = v3
	v92 = v3
	v93 = v3
	v100 = v82
	goto L17
L15:
	;
	goto L16
L16:
	;
	v179 = int32(0)
	v181 = v46
	v182 = v82
	goto L32
L17:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
	if v105 == int32(0) {
		goto L7
	} else {
		goto L19
	}
L18:
	;
	goto L13
L19:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v108 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v175 = v93 + int32(1)
	if v175 != v46 {
		v91 = v91 + v44
		v92 = v92 + v44<<(uint(int32(2))%32)
		v93 = v175
		v100 = v104
		goto L17
	} else {
		goto L31
	}
L21:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v93<<(uint(int32(2))%32))), 0, 4)))
	if v115 != 0 {
		goto L20
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v119 = v91
	v121 = v105 + int32(4)
	v122 = v92
	v131 = v44
	goto L25
L24:
	;
	goto L7
L25:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	if v138 == int32(0) {
		goto L7
	} else {
		goto L27
	}
L26:
	;
	goto L20
L27:
	;
	if base.Ui32(v42) <= base.Ui32(v119) {
		goto L7
	} else {
		goto L28
	}
L28:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+v122)), 0, 4)))
	if v144 == int32(0) {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	v147 = int32(1)
	v152 = v131 - v147
	if v152 != 0 {
		v119 = v119 + v147
		v121 = v137
		v122 = v122 + int32(4)
		v131 = v152
		goto L25
	} else {
		goto L30
	}
L30:
	;
	goto L26
L31:
	;
	goto L18
L32:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 4)))
	if v198 == int32(0) {
		goto L7
	} else {
		goto L34
	}
L33:
	;
	goto L13
L34:
	;
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v201 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+v179)), 0, 4)))
	if v206 == int32(0) {
		goto L7
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v212 = v181 - int32(1)
	if v212 != 0 {
		v179 = v179 + int32(4)
		v181 = v212
		v182 = v197
		goto L32
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	goto L33
L40:
	;
	v254 = v82
	v258 = v3
	v259 = v3
	goto L43
L41:
	;
	goto L42
L42:
	;
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v420 != 0 {
		goto L7
	} else {
		goto L63
	}
L43:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 4, 4)))
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v263 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L7
L45:
	;
	v418 = v259 + int32(1)
	if v418 != v46 {
		v254 = v261
		v258 = v258 + v44<<(uint(int32(2))%32)
		v259 = v418
		goto L43
	} else {
		goto L62
	}
L46:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 8))) = int64(0)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+v259<<(uint(int32(2))%32))), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 124, 4)))
	if v273 != 0 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L48
L48:
	;
	v322 = v258
	v334 = v262 + int32(4)
	v335 = v44
	goto L54
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 76, 4))) = v316
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 72, 4))) = v315
	goto L45
L50:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 384, 4)))
	m.T0[v277].(func(*base.Module, int32, int32))(m, v272, v22+int32(8))
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L1
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v282 = int32(8)
	v284 = int32(0)
	base.MemoryFill(m, v22+v282, v284, int32(216))
	base.Simd_p_v128_store(m, v239, v284, v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 16, 1))) = uint8(v284)
	v291 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 8))) = v291
	base.Simd_p_v128_store(m, v237, v282, v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 24, 1))) = uint8(v284)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 8))) = v291
	base.Simd_p_v128_store(m, v235, v282, v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 24, 1))) = uint8(v284)
	base.Simd_p_v128_store(m, v233, v284, v6, v6__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 13, 8))) = v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 228, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 224, 4))) = int32(8777533)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 280, 4))) = int32(-1)
	v315 = v284
	v316 = v284
	goto L49
L53:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
	v315 = v280
	v316 = v281
	goto L49
L54:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 8))) = int64(0)
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344+v322)), 0, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 124, 4)))
	if v347 != 0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L45
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 76, 4))) = v389
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 72, 4))) = v390
	v396 = v335 - int32(1)
	if v396 != 0 {
		v322 = v322 + int32(4)
		v334 = v340
		v335 = v396
		goto L54
	} else {
		goto L61
	}
L57:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 384, 4)))
	m.T0[v351].(func(*base.Module, int32, int32))(m, v346, v22+int32(8))
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L1
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v356 = int32(0)
	v357 = int32(8)
	base.MemoryFill(m, v22+v357, v356, int32(216))
	base.Simd_p_v128_store(m, v239, v356, v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 16, 1))) = uint8(v356)
	v366 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 8))) = v366
	base.Simd_p_v128_store(m, v237, v357, v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 24, 1))) = uint8(v356)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 8))) = v366
	base.Simd_p_v128_store(m, v235, v357, v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 24, 1))) = uint8(v356)
	base.Simd_p_v128_store(m, v233, v356, v6, v6__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 13, 8))) = v366
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 228, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 224, 4))) = int32(8777533)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 280, 4))) = int32(-1)
	v389 = v356
	v390 = v356
	goto L56
L60:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 4)))
	v389 = v354
	v390 = v355
	goto L56
L61:
	;
	goto L55
L62:
	;
	goto L44
L63:
	;
	v423 = int32(0)
	v431 = v46
	v434 = v82
	goto L64
L64:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4)))
	v442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v442 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	goto L7
L66:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 8))) = int64(0)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+v423)), 0, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 124, 4)))
	if v451 != 0 {
		goto L70
	} else {
		goto L71
	}
L67:
	;
	goto L68
L68:
	;
	v503 = v431 - int32(1)
	if v503 != 0 {
		v423 = v423 + int32(4)
		v431 = v503
		v434 = v441
		goto L64
	} else {
		goto L74
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 76, 4))) = v493
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 72, 4))) = v494
	goto L68
L70:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 384, 4)))
	m.T0[v455].(func(*base.Module, int32, int32))(m, v450, v22+int32(8))
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L1
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v460 = int32(0)
	v461 = int32(8)
	base.MemoryFill(m, v22+v461, v460, int32(216))
	base.Simd_p_v128_store(m, v239, v460, v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 16, 1))) = uint8(v460)
	v470 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 8))) = v470
	base.Simd_p_v128_store(m, v237, v461, v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 24, 1))) = uint8(v460)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 8))) = v470
	base.Simd_p_v128_store(m, v235, v461, v6, v6__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 24, 1))) = uint8(v460)
	base.Simd_p_v128_store(m, v233, v460, v6, v6__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 13, 8))) = v470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 228, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 224, 4))) = int32(8777533)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 280, 4))) = int32(-1)
	v493 = v460
	v494 = v460
	goto L69
L73:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 4)))
	v493 = v458
	v494 = v459
	goto L69
L74:
	;
	goto L65
}
func F__ZN12ha_partition19handle_ordered_nextEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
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
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v100 int64
	_ = v100
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int64
	_ = v143
	var v147 int64
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v187 int32
	_ = v187
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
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
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v341 int64
	_ = v341
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v413 int64
	_ = v413
	var v417 int32
	_ = v417
	var v419 int64
	_ = v419
	var v423 int32
	_ = v423
	var v425 int64
	_ = v425
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v458 int64
	_ = v458
	var v467 int32
	_ = v467
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v503 int64
	_ = v503
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v542 int64
	_ = v542
	var v546 int64
	_ = v546
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v560 int32
	_ = v560
	var v561 int64
	_ = v561
	var v586 int32
	_ = v586
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v689 int32
	_ = v689
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v717 int32
	_ = v717
	var v744 int32
	_ = v744
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4)))
	if v16 == int32(-1) {
		v717 = int32(137)
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v761 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 1))))
	if v761 != 0 {
		goto L172
	} else {
		goto L173
	}
L2:
	;
	F__ZN12ha_partition17return_top_recordEPh(m, l0, l1)
	mBase = m.M
	v744 = m.ExcPending
	if v744 != 0 {
		goto L29
	} else {
		goto L171
	}
L3:
	;
	return v717
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1648, 1))))
	if v21 != int32(1) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v296) <= base.Ui32(v16) {
		v717 = int32(137)
		goto L3
	} else {
		goto L64
	}
L6:
	;
	if l2 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v24 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1648, 1))) = uint8(v24)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1640, 4)))
	v32 = int32(base.Ui32(v26+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v32 == v24 {
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1324, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v43 = v41 + int32(168)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if base.Ui32(v47) <= base.Ui32(v48) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1624, 4)))
	base.MemoryFill(m, v35, int32(0), v32)
	goto L5
L11:
	;
	if v239 != 0 {
		v717 = v239
		goto L3
	} else {
		goto L53
	}
L12:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v75) < base.Ui32(v76) {
		goto L22
	} else {
		goto L23
	}
L13:
	;
	v51 = int32(0)
	v52 = v47
	goto L16
L14:
	;
	goto L15
L15:
	;
	v75 = int32(-1)
	goto L12
L16:
	;
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8)))
	if v55 != int64(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L15
L18:
	;
	v75 = base.I32_wrap_i64(base.I64_ctz(v55)) + v51
	goto L12
L19:
	;
	goto L20
L20:
	;
	v64 = v52 + int32(8)
	if base.Ui32(v64) <= base.Ui32(v48) {
		v51 = v51 - int32(-64)
		v52 = v64
		goto L16
	} else {
		goto L21
	}
L21:
	;
	goto L17
L22:
	;
	v83 = v75
	v88 = v39
	goto L25
L23:
	;
	goto L24
L24:
	;
	v213 = int32(0)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1640, 4)))
	v220 = int32(base.Ui32(v214+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v220 != 0 {
		goto L49
	} else {
		goto L50
	}
L25:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1624, 4)))
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(base.Ui32(v83)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v100)>>(uint(base.I64_extend_i32_u(v83))%64))&int64(1) == int64(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L24
L27:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1388, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v127 = v125 + int32(168)
	v132 = int32(-1)
	v134 = v83 + int32(1)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 16, 4)))
	if base.Ui32(v135) <= base.Ui32(v134) {
		v187 = v132
		goto L36
	} else {
		goto L37
	}
L28:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v83<<(uint(int32(2))%32))), 0, 4)))
	v114 = F__ZN7handler13ha_index_nextEPh(m, v111, v88+int32(6))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	return int32(0)
L30:
	;
	if v114 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	switch v114 - int32(120) {
	case 0, 17:
		goto L27
	default:
		v239 = v114
		goto L11
	}
L32:
	;
	goto L33
L33:
	;
	F_queue_insert(m, l0+int32(1352), v88)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L27
L35:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v196) < base.Ui32(v197) {
		v83 = v196
		v88 = v88 + v123
		goto L25
	} else {
		goto L48
	}
L36:
	;
	v196 = v187
	goto L35
L37:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v142 = v137 + int32(base.Ui32(v134)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
	v147 = v143 & (int64(-1) << (uint(base.I64_extend_i32_u(v134)) % 64))
	if v147 == int64(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	v153 = v142 + int32(8)
	v154 = v134
	goto L41
L39:
	;
	goto L40
L40:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v147)>>(uint(base.I64_extend_i32_u(v134&int32(63)))%64)))&int32(1) != 0 {
		goto L45
	} else {
		goto L46
	}
L41:
	;
	if base.Ui32(v150) < base.Ui32(v153) {
		v187 = v132
		goto L36
	} else {
		goto L43
	}
L42:
	;
	v196 = base.I32_wrap_i64(base.I64_ctz(v162)) | v161&int32(-64)
	goto L35
L43:
	;
	v161 = v154 - int32(-64)
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 8)))
	if v162 == int64(0) {
		v153 = v153 + int32(8)
		v154 = v161
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v196 = v134
	goto L35
L46:
	;
	goto L47
L47:
	;
	v187 = base.I32_wrap_i64(base.I64_ctz(v147)) | v134&int32(-64)
	goto L36
L48:
	;
	goto L26
L49:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1624, 4)))
	base.MemoryFill(m, v221, int32(0), v220)
	goto L51
L50:
	;
	goto L51
L51:
	;
	v224 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1648, 1))) = uint8(v224)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
	if base.Ui32(v226) <= base.Ui32(v40) {
		v239 = v213
		goto L11
	} else {
		goto L52
	}
L52:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 4)))
	v230 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4))) = v230
	v239 = v213
	goto L11
L53:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
	if v38 == v246 {
		goto L5
	} else {
		goto L54
	}
L54:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4)))
	if v16 == v248 {
		goto L5
	} else {
		goto L55
	}
L55:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4)))
	v252 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 2))))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	if v253 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	base.MemoryCopy(m, l1, v251+int32(6), v253)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 608, 4)))
	if v259 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb(m, l0, l1, v260, int32(1))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L29
	} else {
		goto L62
	}
L60:
	;
	v265 = v257
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4))) = v252
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v252
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 472, 4))) = int32(0)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v252<<(uint(int32(2))%32))), 0, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 464, 4)))
	m.T0[v276].(func(*base.Module, int32))(m, v274)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L29
	} else {
		goto L63
	}
L62:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v265 = v264
	goto L61
L63:
	;
	return int32(0)
L64:
	;
	v299 = l0 + int32(1352)
	v301 = v20 + int32(6)
	v303 = v16 << (uint(int32(2)) % 32)
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+v304)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4)))
	switch v307 - int32(5) {
	case 0:
		goto L68
	default:
		goto L66
	case 2:
		goto L67
	}
L65:
	;
	if v689 == int32(0) {
		goto L1
	} else {
		goto L164
	}
L66:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if l2 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L67:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 244, 4)))
	v331 = m.T0[v330].(func(*base.Module, int32, int32) int32)(m, v306, v327+v303)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L29
	} else {
		goto L77
	}
L68:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 256, 4)))
	v312 = m.T0[v311].(func(*base.Module, int32) int32)(m, v306)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L29
	} else {
		goto L69
	}
L69:
	;
	if v312 != 0 {
		v689 = v312
		goto L65
	} else {
		goto L70
	}
L70:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	if v314 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 36, 4)))
	base.MemoryCopy(m, v301, v316, v314)
	goto L73
L72:
	;
	goto L73
L73:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 608, 4)))
	if v320 == int32(0) {
		goto L1
	} else {
		goto L74
	}
L74:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb(m, l0, v301, v323, int32(0))
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L29
	} else {
		goto L75
	}
L75:
	;
	goto L1
L76:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v388) < base.Ui32(v387) {
		v689 = v385
		goto L65
	} else {
		goto L95
	}
L77:
	;
	if v331 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	switch v331 - int32(120) {
	case 0, 17:
		goto L81
	default:
		v689 = v331
		goto L65
	}
L79:
	;
	goto L80
L80:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	if v357 != 0 {
		goto L85
	} else {
		goto L86
	}
L81:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1712, 4)))
	v340 = v335 + int32(base.Ui32(v16)>>(uint(int32(3))%32))&int32(536870904)
	v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 8))) = v341 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(v16))
	v347 = int32(137)
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
	if v348 == int32(0) {
		v385 = v347
		goto L76
	} else {
		goto L82
	}
L82:
	;
	v352 = F_queue_remove(m, v299, int32(1))
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L29
	} else {
		goto L83
	}
L83:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
	if v354 == int32(0) {
		v385 = v347
		goto L76
	} else {
		goto L84
	}
L84:
	;
	goto L2
L85:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 36, 4)))
	base.MemoryCopy(m, v301, v359, v357)
	goto L87
L86:
	;
	goto L87
L87:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 608, 4)))
	if v363 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb(m, l0, v301, v364, int32(0))
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L29
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v369 = v16 << (uint(int32(2)) % 32)
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+v370)), 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	if v373 == v375 {
		goto L1
	} else {
		goto L92
	}
L91:
	;
	goto L90
L92:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1736, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+v369)), 0, 4))) = v373
	v381 = F_queue_remove(m, v299, int32(1))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L29
	} else {
		goto L93
	}
L93:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
	if v383 != 0 {
		goto L1
	} else {
		goto L94
	}
L94:
	;
	v385 = int32(0)
	goto L76
L95:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v394 = v392 + int32(168)
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 168, 4)))
	v399 = v387 << (uint(int32(2)) % 32)
	v401 = v387
	v402 = int32(-1)
	goto L96
L96:
	;
	v413 = int64(1) << (uint(base.I64_extend_i32_u(v401)) % 64)
	v417 = int32(base.Ui32(v401)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v419 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395+v417)), 0, 8)))
	if v413&v419 == int64(0) {
		v434 = v402
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v434 == int32(-1) {
		v689 = v385
		goto L65
	} else {
		goto L105
	}
L98:
	;
	v439 = v401 + int32(1)
	if base.Ui32(v439) <= base.Ui32(v388) {
		v399 = v399 + int32(4)
		v401 = v439
		v402 = v434
		goto L96
	} else {
		goto L104
	}
L99:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1712, 4)))
	v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423+v417)), 0, 8)))
	if v425&v413 == int64(0) {
		v434 = v402
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1736, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429+v399)), 0, 4)))
	if base.Ui32(v402) < base.Ui32(v431) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v433 = v402
	goto L103
L102:
	;
	v433 = v431
	goto L103
L103:
	;
	v434 = v433
	goto L98
L104:
	;
	goto L97
L105:
	;
	v443 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4))) = v443
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1324, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 4, 4)))
	if base.Ui32(v450) <= base.Ui32(v451) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v478) <= base.Ui32(v479) {
		goto L116
	} else {
		goto L117
	}
L107:
	;
	v454 = int32(0)
	v455 = v450
	goto L110
L108:
	;
	goto L109
L109:
	;
	v478 = int32(-1)
	goto L106
L110:
	;
	v458 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 8)))
	if v458 != int64(0) {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	goto L109
L112:
	;
	v478 = base.I32_wrap_i64(base.I64_ctz(v458)) + v454
	goto L106
L113:
	;
	goto L114
L114:
	;
	v467 = v455 + int32(8)
	if base.Ui32(v467) <= base.Ui32(v451) {
		v454 = v454 - int32(-64)
		v455 = v467
		goto L110
	} else {
		goto L115
	}
L115:
	;
	goto L111
L116:
	;
	v483 = v443
	v484 = v478
	v485 = v446
	goto L119
L117:
	;
	v602 = v443
	goto L118
L118:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 0, 4)))
	if base.Ui32(v615) < base.Ui32(v434) {
		goto L140
	} else {
		goto L141
	}
L119:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	if base.Ui32(v484) < base.Ui32(v495) {
		v522 = v483
		goto L121
	} else {
		goto L122
	}
L120:
	;
	v602 = v522
	goto L118
L121:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v526 = v524 + int32(168)
	v531 = int32(-1)
	v533 = v484 + int32(1)
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 16, 4)))
	if base.Ui32(v534) <= base.Ui32(v533) {
		v586 = v531
		goto L127
	} else {
		goto L128
	}
L122:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1712, 4)))
	v503 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497+int32(base.Ui32(v484)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v503)>>(uint(base.I64_extend_i32_u(v484))%64))&int64(1) == int64(0) {
		v522 = v483
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1736, 4)))
	v513 = v510 + v484<<(uint(int32(2))%32)
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4)))
	if v434 != v514 {
		v522 = v483
		goto L121
	} else {
		goto L124
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4))) = int32(0)
	F_queue_insert(m, v299, v485)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L29
	} else {
		goto L125
	}
L125:
	;
	v522 = v483 + int32(1)
	goto L121
L126:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1388, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v595) <= base.Ui32(v598) {
		v483 = v522
		v484 = v595
		v485 = v485 + v596
		goto L119
	} else {
		goto L139
	}
L127:
	;
	v595 = v586
	goto L126
L128:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 4)))
	v541 = v536 + int32(base.Ui32(v533)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v542 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 8)))
	v546 = v542 & (int64(-1) << (uint(base.I64_extend_i32_u(v533)) % 64))
	if v546 == int64(0) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 4, 4)))
	v552 = v541 + int32(8)
	v553 = v533
	goto L132
L130:
	;
	goto L131
L131:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v546)>>(uint(base.I64_extend_i32_u(v533&int32(63)))%64)))&int32(1) != 0 {
		goto L136
	} else {
		goto L137
	}
L132:
	;
	if base.Ui32(v549) < base.Ui32(v552) {
		v586 = v531
		goto L127
	} else {
		goto L134
	}
L133:
	;
	v595 = base.I32_wrap_i64(base.I64_ctz(v561)) | v560&int32(-64)
	goto L126
L134:
	;
	v560 = v553 - int32(-64)
	v561 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 8)))
	if v561 == int64(0) {
		v552 = v552 + int32(8)
		v553 = v560
		goto L132
	} else {
		goto L135
	}
L135:
	;
	goto L133
L136:
	;
	v595 = v533
	goto L126
L137:
	;
	goto L138
L138:
	;
	v586 = base.I32_wrap_i64(base.I64_ctz(v546)) | v533&int32(-64)
	goto L127
L139:
	;
	goto L120
L140:
	;
	v620 = v614
	goto L143
L141:
	;
	goto L142
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4))) = v602
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1380, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1356, 4))) = l0
	F_queue_fix(m, v299)
	mBase = m.M
	v654 = m.ExcPending
	if v654 != 0 {
		goto L29
	} else {
		goto L146
	}
L143:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4))) = v631
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 0, 4)))
	if base.Ui32(v633) < base.Ui32(v434) {
		v620 = v631
		goto L143
	} else {
		goto L145
	}
L144:
	;
	goto L142
L145:
	;
	goto L144
L146:
	;
	goto L2
L147:
	;
	if v656 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L148:
	;
	goto L149
L149:
	;
	if v656 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L150:
	;
	v662 = F__ZN7handler13ha_index_nextEPh(m, v306, v301)
	mBase = m.M
	v663 = m.ExcPending
	if v663 != 0 {
		goto L29
	} else {
		goto L153
	}
L151:
	;
	goto L152
L152:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 36, 4)))
	v665 = F__ZN7handler13ha_index_nextEPh(m, v306, v664)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L29
	} else {
		goto L154
	}
L153:
	;
	v689 = v662
	goto L65
L154:
	;
	if v665 != 0 {
		v689 = v665
		goto L65
	} else {
		goto L155
	}
L155:
	;
	if v655 == int32(0) {
		goto L1
	} else {
		goto L156
	}
L156:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 36, 4)))
	base.MemoryCopy(m, v301, v669, v655)
	goto L1
L157:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1436, 4)))
	v675 = F__ZN7handler18ha_index_next_sameEPhPKhj(m, v306, v301, v673, v674)
	mBase = m.M
	v676 = m.ExcPending
	if v676 != 0 {
		goto L29
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 36, 4)))
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1436, 4)))
	v680 = F__ZN7handler18ha_index_next_sameEPhPKhj(m, v306, v677, v678, v679)
	mBase = m.M
	v681 = m.ExcPending
	if v681 != 0 {
		goto L29
	} else {
		goto L161
	}
L160:
	;
	v689 = v675
	goto L65
L161:
	;
	if v680 != 0 {
		v689 = v680
		goto L65
	} else {
		goto L162
	}
L162:
	;
	if v655 == int32(0) {
		goto L1
	} else {
		goto L163
	}
L163:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 36, 4)))
	base.MemoryCopy(m, v301, v684, v655)
	goto L1
L164:
	;
	if v689 != int32(137) {
		v717 = v689
		goto L3
	} else {
		goto L165
	}
L165:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
	if v704 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	return int32(137)
L167:
	;
	goto L168
L168:
	;
	v710 = F_queue_remove(m, v299, int32(1))
	mBase = m.M
	v711 = m.ExcPending
	if v711 != 0 {
		goto L29
	} else {
		goto L169
	}
L169:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4)))
	if v713 != 0 {
		goto L2
	} else {
		goto L170
	}
L170:
	;
	v717 = int32(137)
	goto L3
L171:
	;
	return int32(0)
L172:
	;
	F__downheap(m, v299, int32(1))
	mBase = m.M
	v776 = m.ExcPending
	if v776 != 0 {
		goto L29
	} else {
		goto L176
	}
L173:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 316, 4)))
	m.T0[v763].(func(*base.Module, int32, int32))(m, v306, v301)
	mBase = m.M
	v765 = m.ExcPending
	if v765 != 0 {
		goto L29
	} else {
		goto L174
	}
L174:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 396, 4)))
	if v766 == int32(0) {
		goto L172
	} else {
		goto L175
	}
L175:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 124, 4)))
	base.MemoryCopy(m, v301+v769, v771, v766)
	goto L172
L176:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 4)))
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 4, 4)))
	v779 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 4, 2))))
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	if v780 != 0 {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	base.MemoryCopy(m, l1, v778+int32(6), v780)
	goto L179
L178:
	;
	goto L179
L179:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 4)))
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 608, 4)))
	if v786 != 0 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 0, 4)))
	F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb(m, l0, l1, v787, int32(1))
	mBase = m.M
	v790 = m.ExcPending
	if v790 != 0 {
		goto L29
	} else {
		goto L183
	}
L181:
	;
	v792 = v784
	goto L182
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4))) = v779
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v779
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 472, 4))) = int32(0)
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797+v779<<(uint(int32(2))%32))), 0, 4)))
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 0, 4)))
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 464, 4)))
	m.T0[v803].(func(*base.Module, int32))(m, v801)
	mBase = m.M
	v805 = m.ExcPending
	if v805 != 0 {
		goto L29
	} else {
		goto L184
	}
L183:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v792 = v791
	goto L182
L184:
	;
	return int32(0)
}
func F__ZN12ha_partition19index_read_last_mapEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(0)
	v9 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1468, 1))) = uint8(v9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1444, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4))) = l2
	v16 = F__ZN12ha_partition17common_index_readEPhb(m, l0, l1, v9)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		return v16
	}
}
func F__ZN12ha_partition21multi_range_read_initEP15st_range_seq_ifPvjjP17st_handler_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v90 int64
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int64
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v172 int32
	_ = v172
	v7 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1788, 4))) = l1
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 366, 1))) = uint8(v7)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32) int32)(m, l2, l3, l4)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1784, 4))) = v17
	v22 = F__ZN12ha_partition26multi_range_key_create_keyEP15st_range_seq_ifPv(m, l0, l1, v17)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	return v172
L4:
	;
	if v22 != 0 {
		v172 = v7
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1800, 4))) = int32(3019)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1796, 4))) = int32(3020)
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v31 = int32(3021)
	goto L8
L7:
	;
	v31 = int32(0)
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1792, 4))) = v31
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v35 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v36 = int32(3022)
	goto L11
L10:
	;
	v36 = int32(0)
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1804, 4))) = v36
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v40 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v41 = int32(3023)
	goto L14
L13:
	;
	v41 = int32(0)
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1808, 4))) = v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1696, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1704, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1700, 4)))
	if base.Ui32(v45) < base.Ui32(v44) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if v43 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v63 = v43
	goto L17
L17:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v69 = v67
	v75 = v63
	v77 = v67
	goto L26
L18:
	;
	F_my_free(m, v43)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	v50 = v44
	goto L20
L20:
	;
	v52 = F_my_malloc(m, v50, int32(16))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L1
	} else {
		goto L22
	}
L21:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1704, 4)))
	v50 = v49
	goto L20
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1696, 4))) = v52
	if v52 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1700, 4))) = int32(0)
	return int32(128)
L24:
	;
	goto L25
L25:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1704, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1700, 4))) = v61
	v63 = v52
	goto L17
L26:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1712, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v84 = (v69 - v81) >> (uint(int32(2)) % 32)
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(base.Ui32(v84)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(base.I64_extend_i32_u(v84))%64))&int64(1)) != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v157 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 1))) = uint8(v157)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1744, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1740, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4))) = int32(7)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1760, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4))) = v163
	v172 = int32(0)
	goto L3
L28:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1704, 4)))
	if v96 != 0 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	v150 = v75
	goto L30
L30:
	;
	v152 = int32(4)
	v155 = v77 + v152
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	if v156 != 0 {
		v69 = v69 + v152
		v75 = v150
		v77 = v155
		goto L26
	} else {
		goto L38
	}
L31:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v131 = v84 * int32(12)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1780, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1768, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134-v81+v69)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1688, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 240, 4)))
	v142 = m.T0[v141].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v129, l0+int32(1792), v131+v132, v137, l4, v138+v131)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L1
	} else {
		goto L36
	}
L32:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1692, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97-v81+v69)), 0, 4)))
	if v100 == int32(0) {
		v127 = v75
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1688, 4)))
	v122 = v119 + v84*int32(12)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4))) = v123
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 8))) = v125
	v127 = v75
	goto L31
L35:
	;
	v104 = v84 * int32(12)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v105)), 0, 4))) = v75
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v104)), 8, 4))) = v75
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1688, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1692, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-v81+v69)), 0, 4)))
	v117 = v75 + v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v104)), 4, 4))) = v117
	v127 = v117
	goto L31
L36:
	;
	if v142 != 0 {
		v172 = v142
		goto L3
	} else {
		goto L37
	}
L37:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1736, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144-v81+v69)), 0, 4))) = int32(0)
	v150 = v127
	goto L30
L38:
	;
	goto L27
}
func F__ZN12ha_partition24calculate_key_hash_valueEPP5Field(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v211 int32
	_ = v211
	var v212 int64
	_ = v212
	var v213 int32
	_ = v213
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 660, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 368, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14<<(uint(int32(2))%32))), 18633024, 4)))
	m.T0[v17].(func(*base.Module, int32))(m, v9)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int64(0)
L2:
	;
	base.Simd_p_fx939(m, v9)
	if v14 != int32(1) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
	v212 = m.T0[v211].(func(*base.Module, int32) int64)(m, v7+int32(-32))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L1
	} else {
		goto L74
	}
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v32 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v80 = v78
	v82 = l0 + int32(4)
	goto L24
L7:
	;
	v37 = l0 + int32(4)
	v38 = v32
	goto L8
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	if v43 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L3
L10:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v75 != 0 {
		v37 = v37 + int32(4)
		v38 = v75
		goto L8
	} else {
		goto L23
	}
L11:
	;
	if v49&int32(255) != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 102, 1))))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	v49 = v44 & v45
	goto L11
L13:
	;
	goto L14
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 506, 1))))
	v49 = v48
	goto L11
L15:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v52 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 500, 4)))
	m.T0[v69].(func(*base.Module, int32, int32))(m, v38, v7+int32(-32))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L1
	} else {
		goto L22
	}
L18:
	;
	v55 = int32(0)
	m.T0[v52].(func(*base.Module, int32, int32, int32))(m, v7+int32(-32), v55, v55)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
	v60 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v59<<(uint(v60)%32) | v60 ^ v59
	goto L10
L21:
	;
	goto L10
L22:
	;
	goto L10
L23:
	;
	goto L9
L24:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 244, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32) int32)(m, v80)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L1
	} else {
		goto L26
	}
L25:
	;
	goto L3
L26:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	if int32(1)<<(uint(v87)%32)&int32(31678) != 0 {
		goto L31
	} else {
		goto L32
	}
L27:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	if v202 != 0 {
		v80 = v202
		v82 = v82 + int32(4)
		goto L24
	} else {
		goto L73
	}
L28:
	;
	if v89 != 0 {
		goto L62
	} else {
		goto L63
	}
L29:
	;
	if v89 != 0 {
		goto L49
	} else {
		goto L50
	}
L30:
	;
	if v89 != 0 {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	v97 = base.B2i32(base.Ui32(v87) <= base.Ui32(int32(14)))
	goto L33
L32:
	;
	v97 = int32(0)
	goto L33
L33:
	;
	if v97 != 0 {
		goto L30
	} else {
		goto L34
	}
L34:
	;
	switch v87 - int32(246) {
	case 0:
		goto L30
	case 1, 2:
		goto L29
	default:
		goto L28
	}
L35:
	;
	if v105&int32(255) != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 102, 1))))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	v105 = v100 & v101
	goto L35
L37:
	;
	goto L38
L38:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 506, 1))))
	v105 = v104
	goto L35
L39:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v108 != 0 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 152, 4)))
	v124 = m.T0[v123].(func(*base.Module, int32) int32)(m, v80)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L1
	} else {
		goto L46
	}
L42:
	;
	v111 = int32(0)
	m.T0[v108].(func(*base.Module, int32, int32, int32))(m, v7+int32(-32), v111, v111)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L1
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
	v116 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v115<<(uint(v116)%32) | v116 ^ v115
	goto L27
L45:
	;
	goto L27
L46:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522008, 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 36, 4)))
	m.T0[v132].(func(*base.Module, int32, int32, int32, int32))(m, v7+int32(-32), int32(18521900), v129, v124)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L1
	} else {
		goto L47
	}
L47:
	;
	goto L27
L48:
	;
	if v140&int32(255) != 0 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 102, 1))))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	v140 = v135 & v136
	goto L48
L50:
	;
	goto L51
L51:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 506, 1))))
	v140 = v139
	goto L48
L52:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v143 != 0 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 152, 4)))
	v159 = m.T0[v158].(func(*base.Module, int32) int32)(m, v80)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L1
	} else {
		goto L59
	}
L55:
	;
	v146 = int32(0)
	m.T0[v143].(func(*base.Module, int32, int32, int32))(m, v7+int32(-32), v146, v146)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L1
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
	v151 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v150<<(uint(v151)%32) | v151 ^ v150
	goto L27
L58:
	;
	goto L27
L59:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522120, 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 36, 4)))
	m.T0[v167].(func(*base.Module, int32, int32, int32, int32))(m, v7+int32(-32), int32(18522012), v164, v159)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L1
	} else {
		goto L60
	}
L60:
	;
	goto L27
L61:
	;
	if v175&int32(255) != 0 {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 102, 1))))
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	v175 = v170 & v171
	goto L61
L63:
	;
	goto L64
L64:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 506, 1))))
	v175 = v174
	goto L61
L65:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v178 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 500, 4)))
	m.T0[v195].(func(*base.Module, int32, int32))(m, v80, v7+int32(-32))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L1
	} else {
		goto L72
	}
L68:
	;
	v181 = int32(0)
	m.T0[v178].(func(*base.Module, int32, int32, int32))(m, v7+int32(-32), v181, v181)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L1
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
	v186 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v185<<(uint(v186)%32) | v186 ^ v185
	goto L27
L71:
	;
	goto L27
L72:
	;
	goto L27
L73:
	;
	goto L25
L74:
	;
	m.G0 = v9 - int32(-64)
	return v212
}
func F__ZN12ha_partition25get_next_global_for_childEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	if v4 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v11 = v4
	v12 = v3 + int32(4)
	goto L5
L4:
	;
	return v15
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 580, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	return int32(0)
L7:
	;
	return int32(0)
L8:
	;
	if v15 != 0 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v19 != 0 {
		v11 = v19
		v12 = v12 + int32(4)
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
}
func F__ZN12ha_partition25handle_ordered_index_scanEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int64
	_ = v75
	var v84 int32
	_ = v84
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v139 int64
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v154 int64
	_ = v154
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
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
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v295 int64
	_ = v295
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int64
	_ = v302
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int64
	_ = v316
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v361 int64
	_ = v361
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v433 int64
	_ = v433
	var v437 int64
	_ = v437
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v451 int32
	_ = v451
	var v452 int64
	_ = v452
	var v477 int32
	_ = v477
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v511 int64
	_ = v511
	var v520 int32
	_ = v520
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v559 int64
	_ = v559
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v602 int32
	_ = v602
	var v603 int64
	_ = v603
	var v607 int64
	_ = v607
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v621 int32
	_ = v621
	var v622 int64
	_ = v622
	var v647 int32
	_ = v647
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v669 int32
	_ = v669
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v682 int32
	_ = v682
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v712 int32
	_ = v712
	var v719 int32
	_ = v719
	var v726 int32
	_ = v726
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v765 int32
	_ = v765
	v4 = int32(0)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1684, 4)))
	if v20 == int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = int32(3)
	goto L3
L2:
	;
	v23 = int32(1)
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1684, 4))) = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1324, 4)))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v26 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return v765
L5:
	;
	v37 = F__ZN12ha_partition15handle_pre_scanEbb(m, l0, v34&int32(1))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L9
	} else {
		goto L11
	}
L6:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1549, 1))))
	v34 = v29
	goto L5
L7:
	;
	goto L8
L8:
	;
	v30 = F__ZN12ha_partition21check_parallel_searchEv(m, l0)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	v34 = v30
	goto L5
L11:
	;
	if v37 != 0 {
		v765 = v37
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1648, 1))))
	if v39 != int32(1) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4))) = int32(-1)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v63 = v61 + int32(168)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	if base.Ui32(v67) <= base.Ui32(v68) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v42 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1648, 1))) = uint8(v42)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1640, 4)))
	v50 = int32(base.Ui32(v44+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v50 == v42 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1624, 4)))
	base.MemoryFill(m, v53, int32(0), v50)
	goto L13
L16:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	if base.Ui32(v95) < base.Ui32(v96) {
		goto L26
	} else {
		goto L27
	}
L17:
	;
	v71 = int32(0)
	v72 = v67
	goto L20
L18:
	;
	goto L19
L19:
	;
	v95 = int32(-1)
	goto L16
L20:
	;
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
	if v75 != int64(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L19
L22:
	;
	v95 = base.I32_wrap_i64(base.I64_ctz(v75)) + v71
	goto L16
L23:
	;
	goto L24
L24:
	;
	v84 = v72 + int32(8)
	if base.Ui32(v84) <= base.Ui32(v68) {
		v71 = v71 - int32(-64)
		v72 = v84
		goto L20
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	v101 = v95
	v104 = v25
	goto L29
L27:
	;
	v194 = v95
	v197 = v25
	goto L28
L28:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v209) < base.Ui32(v194) {
		v765 = int32(137)
		goto L4
	} else {
		goto L45
	}
L29:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1388, 4)))
	v116 = v104 + v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v119 = v117 + int32(168)
	v124 = int32(-1)
	v126 = v101 + int32(1)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 16, 4)))
	if base.Ui32(v127) <= base.Ui32(v126) {
		v179 = v124
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v194 = v188
	v197 = v116
	goto L28
L31:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	if base.Ui32(v188) < base.Ui32(v189) {
		v101 = v188
		v104 = v116
		goto L29
	} else {
		goto L44
	}
L32:
	;
	v188 = v179
	goto L31
L33:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v134 = v129 + int32(base.Ui32(v126)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 8)))
	v139 = v135 & (int64(-1) << (uint(base.I64_extend_i32_u(v126)) % 64))
	if v139 == int64(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	v145 = v134 + int32(8)
	v146 = v126
	goto L37
L35:
	;
	goto L36
L36:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v139)>>(uint(base.I64_extend_i32_u(v126&int32(63)))%64)))&int32(1) != 0 {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	if base.Ui32(v142) < base.Ui32(v145) {
		v179 = v124
		goto L32
	} else {
		goto L39
	}
L38:
	;
	v188 = base.I32_wrap_i64(base.I64_ctz(v154)) | v153&int32(-64)
	goto L31
L39:
	;
	v153 = v146 - int32(-64)
	v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8)))
	if v154 == int64(0) {
		v145 = v145 + int32(8)
		v146 = v153
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v188 = v126
	goto L31
L42:
	;
	goto L43
L43:
	;
	v179 = base.I32_wrap_i64(base.I64_ctz(v139)) | v126&int32(-64)
	goto L32
L44:
	;
	goto L30
L45:
	;
	v212 = l0 + int32(1352)
	v219 = l2
	v220 = v194
	v223 = v197
	v226 = v4
	v227 = int32(1)
	v228 = v4
	v231 = int32(137)
	goto L46
L46:
	;
	v235 = v223 + int32(6)
	v237 = v220 << (uint(int32(2)) % 32)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+v238)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4)))
	switch v242 {
	case 0:
		goto L55
	case 1:
		goto L51
	default:
		v765 = int32(137)
		goto L4
	case 3:
		goto L54
	case 5:
		goto L53
	case 7:
		goto L52
	}
L47:
	;
	v491 = int32(0)
	if base.B2i32(v409 == v491)|v411 == v491 {
		goto L118
	} else {
		goto L119
	}
L48:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v417 = v415 + int32(168)
	v422 = int32(-1)
	v424 = v220 + int32(1)
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 16, 4)))
	if base.Ui32(v425) <= base.Ui32(v424) {
		v477 = v422
		goto L104
	} else {
		goto L105
	}
L49:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 1))))
	if v375 != 0 {
		goto L97
	} else {
		goto L98
	}
L50:
	;
	if v347 == int32(0) {
		v370 = v346
		goto L49
	} else {
		goto L95
	}
L51:
	;
	v344 = F__ZN7handler14ha_index_firstEPh(m, v240, v235)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L9
	} else {
		goto L94
	}
L52:
	;
	v295 = int64(1) << (uint(base.I64_extend_i32_u(v220)) % 64)
	v299 = int32(base.Ui32(v220)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1712, 4)))
	v302 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+v300)), 0, 8)))
	if v295&v302 == int64(0) {
		v405 = v219
		v409 = v226
		v410 = v227
		v411 = v228
		v413 = v231
		goto L48
	} else {
		goto L82
	}
L53:
	;
	v278 = int32(0)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
	if v280 != 0 {
		goto L74
	} else {
		goto L75
	}
L54:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	if v263 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L55:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	if v243 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1444, 4)))
	v249 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v240, v235, v246, v247, v248)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L9
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 36, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1444, 4)))
	v257 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v240, v253, v254, v255, v256)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L9
	} else {
		goto L60
	}
L59:
	;
	v346 = v219
	v347 = v249
	goto L50
L60:
	;
	if v257 != 0 {
		v346 = v219
		v347 = v257
		goto L50
	} else {
		goto L61
	}
L61:
	;
	if v251 == int32(0) {
		v370 = v219
		goto L49
	} else {
		goto L62
	}
L62:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 36, 4)))
	base.MemoryCopy(m, v235, v261, v251)
	v370 = v219
	goto L49
L63:
	;
	v267 = F__ZN7handler13ha_index_lastEPh(m, v240, v235)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L9
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 36, 4)))
	v272 = F__ZN7handler13ha_index_lastEPh(m, v240, v271)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L9
	} else {
		goto L67
	}
L66:
	;
	v346 = int32(1)
	v347 = v267
	goto L50
L67:
	;
	if v272 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v346 = int32(1)
	v347 = v272
	goto L50
L69:
	;
	goto L70
L70:
	;
	if v269 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 36, 4)))
	base.MemoryCopy(m, v235, v275, v269)
	goto L73
L72:
	;
	goto L73
L73:
	;
	v370 = int32(1)
	goto L49
L74:
	;
	v281 = l0 + int32(1432)
	goto L76
L75:
	;
	v281 = v278
	goto L76
L76:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 366, 1))))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 252, 4)))
	v287 = m.T0[v286].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v240, v281, v282, v283, int32(1))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L9
	} else {
		goto L77
	}
L77:
	;
	if v287 != 0 {
		v346 = v278
		v347 = v287
		goto L50
	} else {
		goto L78
	}
L78:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	if v289 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 36, 4)))
	base.MemoryCopy(m, v235, v291, v289)
	goto L81
L80:
	;
	goto L81
L81:
	;
	v370 = v278
	goto L49
L82:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 244, 4)))
	v310 = m.T0[v309].(func(*base.Module, int32, int32) int32)(m, v240, v306+v237)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L9
	} else {
		goto L85
	}
L83:
	;
	if v310 != 0 {
		v346 = v219
		v347 = v310
		goto L50
	} else {
		goto L86
	}
L84:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1712, 4)))
	v315 = v314 + v299
	v316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 8))) = v316 & (v295 ^ int64(-1))
	v405 = v219
	v409 = v226
	v410 = v227
	v411 = v228
	v413 = v231
	goto L48
L85:
	;
	switch v310 - int32(120) {
	case 0, 17:
		goto L84
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		v346 = v219
		v347 = v310
		goto L50
	default:
		goto L83
	}
L86:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	if v321 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 36, 4)))
	base.MemoryCopy(m, v235, v323, v321)
	goto L89
L88:
	;
	goto L89
L89:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1736, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327+v237)), 0, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325+v237)), 0, 4))) = v330
	v332 = int32(0)
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1736, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333+v237)), 0, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	if v335 == v337 {
		v370 = v332
		goto L49
	} else {
		goto L90
	}
L90:
	;
	if base.Ui32(v226-int32(1)) < base.Ui32(v335) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v342 = v226
	goto L93
L92:
	;
	v342 = v335
	goto L93
L93:
	;
	v405 = v332
	v409 = v342
	v410 = v227
	v411 = v228
	v413 = v231
	goto L48
L94:
	;
	v346 = int32(0)
	v347 = v344
	goto L50
L95:
	;
	switch v347 - int32(120) {
	case 0:
		goto L96
	default:
		v765 = v347
		goto L4
	case 17:
		v405 = v346
		v409 = v226
		v410 = v227
		v411 = v228
		v413 = v231
		goto L48
	}
L96:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1624, 4)))
	v360 = v355 + int32(base.Ui32(v220)>>(uint(int32(3))%32))&int32(536870904)
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 8))) = v361 | int64(1)<<(uint(base.I64_extend_i32_u(v220))%64)
	v367 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1648, 1))) = uint8(v367)
	v405 = v346
	v409 = v226
	v410 = v227
	v411 = v228
	v413 = int32(120)
	goto L48
L97:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388+v227<<(uint(int32(2))%32))), 0, 4))) = v223
	v393 = int32(1)
	v395 = v227 + v393
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 608, 4)))
	if v398 == int32(0) {
		v405 = v370
		v409 = v226
		v410 = v395
		v411 = v393
		v413 = v231
		goto L48
	} else {
		goto L101
	}
L98:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 316, 4)))
	m.T0[v377].(func(*base.Module, int32, int32))(m, v240, v235)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L9
	} else {
		goto L99
	}
L99:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 396, 4)))
	if v380 == int32(0) {
		goto L97
	} else {
		goto L100
	}
L100:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 124, 4)))
	base.MemoryCopy(m, v235+v383, v385, v380)
	goto L97
L101:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb(m, l0, v235, v401, int32(0))
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L9
	} else {
		goto L102
	}
L102:
	;
	v405 = v370
	v409 = v226
	v410 = v395
	v411 = v393
	v413 = v231
	goto L48
L103:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1388, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v486) <= base.Ui32(v489) {
		v219 = v405
		v220 = v486
		v223 = v223 + v487
		v226 = v409
		v227 = v410
		v228 = v411
		v231 = v413
		goto L46
	} else {
		goto L116
	}
L104:
	;
	v486 = v477
	goto L103
L105:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
	v432 = v427 + int32(base.Ui32(v424)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 8)))
	v437 = v433 & (int64(-1) << (uint(base.I64_extend_i32_u(v424)) % 64))
	if v437 == int64(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 4, 4)))
	v443 = v432 + int32(8)
	v444 = v424
	goto L109
L107:
	;
	goto L108
L108:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v437)>>(uint(base.I64_extend_i32_u(v424&int32(63)))%64)))&int32(1) != 0 {
		goto L113
	} else {
		goto L114
	}
L109:
	;
	if base.Ui32(v440) < base.Ui32(v443) {
		v477 = v422
		goto L104
	} else {
		goto L111
	}
L110:
	;
	v486 = base.I32_wrap_i64(base.I64_ctz(v452)) | v451&int32(-64)
	goto L103
L111:
	;
	v451 = v444 - int32(-64)
	v452 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 8)))
	if v452 == int64(0) {
		v443 = v443 + int32(8)
		v444 = v451
		goto L109
	} else {
		goto L112
	}
L112:
	;
	goto L110
L113:
	;
	v486 = v424
	goto L103
L114:
	;
	goto L115
L115:
	;
	v477 = base.I32_wrap_i64(base.I64_ctz(v437)) | v424&int32(-64)
	goto L104
L116:
	;
	goto L47
L117:
	;
	v719 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1360, 4))) = v712 - v719
	if v405&v719 != 0 {
		goto L159
	} else {
		goto L160
	}
L118:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1324, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v499 = v497 + int32(168)
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 4, 4)))
	if base.Ui32(v503) <= base.Ui32(v504) {
		goto L122
	} else {
		goto L123
	}
L119:
	;
	goto L120
L120:
	;
	if v411 == int32(0) {
		v765 = v413
		goto L4
	} else {
		goto L158
	}
L121:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v531) <= base.Ui32(v532) {
		goto L131
	} else {
		goto L132
	}
L122:
	;
	v507 = int32(0)
	v508 = v503
	goto L125
L123:
	;
	goto L124
L124:
	;
	v531 = int32(-1)
	goto L121
L125:
	;
	v511 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 8)))
	if v511 != int64(0) {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	goto L124
L127:
	;
	v531 = base.I32_wrap_i64(base.I64_ctz(v511)) + v507
	goto L121
L128:
	;
	goto L129
L129:
	;
	v520 = v508 + int32(8)
	if base.Ui32(v520) <= base.Ui32(v504) {
		v507 = v507 - int32(-64)
		v508 = v520
		goto L125
	} else {
		goto L130
	}
L130:
	;
	goto L126
L131:
	;
	v537 = v531
	v540 = v496
	v544 = v410
	goto L134
L132:
	;
	v669 = v410
	goto L133
L133:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 4)))
	if base.Ui32(v409) <= base.Ui32(v677) {
		v712 = v669
		goto L117
	} else {
		goto L154
	}
L134:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	if base.Ui32(v537) < base.Ui32(v551) {
		v582 = v544
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v669 = v582
	goto L133
L136:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1388, 4)))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v587 = v585 + int32(168)
	v592 = int32(-1)
	v594 = v537 + int32(1)
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 16, 4)))
	if base.Ui32(v595) <= base.Ui32(v594) {
		v647 = v592
		goto L141
	} else {
		goto L142
	}
L137:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1712, 4)))
	v559 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553+int32(base.Ui32(v537)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v559)>>(uint(base.I64_extend_i32_u(v537))%64))&int64(1) == int64(0) {
		v582 = v544
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1736, 4)))
	v569 = v566 + v537<<(uint(int32(2))%32)
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4)))
	if v409 != v570 {
		v582 = v544
		goto L136
	} else {
		goto L139
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4))) = int32(0)
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574+v544<<(uint(int32(2))%32))), 0, 4))) = v540
	v582 = v544 + int32(1)
	goto L136
L140:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if base.Ui32(v656) <= base.Ui32(v657) {
		v537 = v656
		v540 = v540 + v583
		v544 = v582
		goto L134
	} else {
		goto L153
	}
L141:
	;
	v656 = v647
	goto L140
L142:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 0, 4)))
	v602 = v597 + int32(base.Ui32(v594)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v603 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 8)))
	v607 = v603 & (int64(-1) << (uint(base.I64_extend_i32_u(v594)) % 64))
	if v607 == int64(0) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 4, 4)))
	v613 = v602 + int32(8)
	v614 = v594
	goto L146
L144:
	;
	goto L145
L145:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v607)>>(uint(base.I64_extend_i32_u(v594&int32(63)))%64)))&int32(1) != 0 {
		goto L150
	} else {
		goto L151
	}
L146:
	;
	if base.Ui32(v610) < base.Ui32(v613) {
		v647 = v592
		goto L141
	} else {
		goto L148
	}
L147:
	;
	v656 = base.I32_wrap_i64(base.I64_ctz(v622)) | v621&int32(-64)
	goto L140
L148:
	;
	v621 = v614 - int32(-64)
	v622 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 0, 8)))
	if v622 == int64(0) {
		v613 = v613 + int32(8)
		v614 = v621
		goto L146
	} else {
		goto L149
	}
L149:
	;
	goto L147
L150:
	;
	v656 = v594
	goto L140
L151:
	;
	goto L152
L152:
	;
	v647 = base.I32_wrap_i64(base.I64_ctz(v607)) | v594&int32(-64)
	goto L141
L153:
	;
	goto L135
L154:
	;
	v682 = v676
	goto L155
L155:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4))) = v696
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 4)))
	if base.Ui32(v698) < base.Ui32(v409) {
		v682 = v696
		goto L155
	} else {
		goto L157
	}
L156:
	;
	v712 = v669
	goto L117
L157:
	;
	goto L156
L158:
	;
	v712 = v410
	goto L117
L159:
	;
	v726 = int32(-1)
	goto L161
L160:
	;
	v726 = v719
	goto L161
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1380, 4))) = v726
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1356, 4))) = l0
	F_queue_fix(m, v212)
	mBase = m.M
	v730 = m.ExcPending
	if v730 != 0 {
		goto L9
	} else {
		goto L162
	}
L162:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1352, 4)))
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 4, 4)))
	v733 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 4, 2))))
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	if v734 != 0 {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	base.MemoryCopy(m, l1, v732+int32(6), v734)
	goto L165
L164:
	;
	goto L165
L165:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 4)))
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 608, 4)))
	if v740 != 0 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 0, 4)))
	F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb(m, l0, l1, v741, int32(1))
	mBase = m.M
	v744 = m.ExcPending
	if v744 != 0 {
		goto L9
	} else {
		goto L169
	}
L167:
	;
	v746 = v738
	goto L168
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1460, 4))) = v733
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v733
	v749 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 472, 4))) = v749
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752+v733<<(uint(int32(2))%32))), 0, 4)))
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 0, 4)))
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 464, 4)))
	m.T0[v758].(func(*base.Module, int32))(m, v756)
	mBase = m.M
	v760 = m.ExcPending
	if v760 != 0 {
		goto L9
	} else {
		goto L170
	}
L169:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v746 = v745
	goto L168
L170:
	;
	v765 = v749
	goto L4
}
func F__ZN12ha_partition5resetEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v28 int32
	_ = v28
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int64
	_ = v53
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	v2 = int32(0)
	v7 = l0 + int32(1600)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if base.Ui32(v11) <= base.Ui32(v12) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v39) < base.Ui32(v40) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v15 = int32(0)
	v16 = v11
	goto L5
L3:
	;
	goto L4
L4:
	;
	v39 = int32(-1)
	goto L1
L5:
	;
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	if v19 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v39 = base.I32_wrap_i64(base.I64_ctz(v19)) + v15
	goto L1
L8:
	;
	goto L9
L9:
	;
	v28 = v16 + int32(8)
	if base.Ui32(v28) <= base.Ui32(v12) {
		v15 = v15 - int32(-64)
		v16 = v28
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v43 = v39
	v44 = v2
	goto L14
L12:
	;
	v144 = v2
	goto L13
L13:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1616, 4)))
	v153 = int32(base.Ui32(v147+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v153 != 0 {
		goto L38
	} else {
		goto L39
	}
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(base.Ui32(v43)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(base.I64_extend_i32_u(v43))%64))&int64(1)) != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v144 = v69
	goto L13
L16:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v43<<(uint(int32(2))%32))), 0, 4)))
	v64 = F__ZN7handler8ha_resetEv(m, v63)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v69 = v44
	goto L18
L18:
	;
	v75 = int32(-1)
	v77 = v43 + int32(1)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	if base.Ui32(v78) <= base.Ui32(v77) {
		v130 = v75
		goto L25
	} else {
		goto L26
	}
L19:
	;
	return int32(0)
L20:
	;
	if v64 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v68 = v64
	goto L23
L22:
	;
	v68 = v44
	goto L23
L23:
	;
	v69 = v68
	goto L18
L24:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v139) < base.Ui32(v140) {
		v43 = v139
		v44 = v69
		goto L14
	} else {
		goto L37
	}
L25:
	;
	v139 = v130
	goto L24
L26:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v85 = v80 + int32(base.Ui32(v77)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8)))
	v90 = v86 & (int64(-1) << (uint(base.I64_extend_i32_u(v77)) % 64))
	if v90 == int64(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v96 = v85 + int32(8)
	v97 = v77
	goto L30
L28:
	;
	goto L29
L29:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(base.I64_extend_i32_u(v77&int32(63)))%64)))&int32(1) != 0 {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	if base.Ui32(v93) < base.Ui32(v96) {
		v130 = v75
		goto L25
	} else {
		goto L32
	}
L31:
	;
	v139 = base.I32_wrap_i64(base.I64_ctz(v105)) | v104&int32(-64)
	goto L24
L32:
	;
	v104 = v97 - int32(-64)
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8)))
	if v105 == int64(0) {
		v96 = v96 + int32(8)
		v97 = v104
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v139 = v77
	goto L24
L35:
	;
	goto L36
L36:
	;
	v130 = base.I32_wrap_i64(base.I64_ctz(v90)) | v77&int32(-64)
	goto L25
L37:
	;
	goto L15
L38:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1600, 4)))
	base.MemoryFill(m, v154, int32(0), v153)
	goto L40
L39:
	;
	goto L40
L40:
	;
	v157 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1684, 4))) = v157
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))) = uint8(v157)
	return v144
}
func F__ZN12ha_partition6createEPKcP5TABLEP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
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
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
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
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	v13 = m.G0
	v15 = v13 - int32(1072)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v17 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v22 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 1))) = uint8(v22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 540, 4))) = v22
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	if l3 == v22 {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	goto L1
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	if v18 != 0 {
		v21 = v18
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v20 = F__current_thd(m)
	mBase = m.M
	v21 = v20
	goto L2
L6:
	;
	goto L5
L7:
	;
	m.G0 = v15 + int32(1072)
	return v214
L8:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	if v64 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	goto L12
L10:
	;
	goto L11
L11:
	;
	v31 = int32(1)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 128, 4)))
	if v32&v31 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L8
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = int32(8781747)
	F_my_error(m, int32(1506), int32(0), v15)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	goto L18
L16:
	;
	return int32(0)
L17:
	;
	v214 = v31
	goto L7
L18:
	;
	if v44 != int32(3) {
		goto L8
	} else {
		goto L19
	}
L19:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 60, 4)))
	if v47 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v21, int32(1), int32(1618), int32(8679250), int32(0))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L16
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 64, 4)))
	if v54 == int32(0) {
		goto L8
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v21, int32(1), int32(1618), int32(8679194), int32(0))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	goto L8
L26:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	v68 = int32(1)
	v69 = F__ZN12ha_partition13read_par_fileEPKc(m, l0, l1)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L16
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	if l1 != 0 {
		goto L40
	} else {
		goto L41
	}
L29:
	;
	v75 = F__ZN12ha_partition19get_def_part_engineEPKc(m, l0, l1)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L16
	} else {
		goto L36
	}
L30:
	;
	v71 = F__ZN12ha_partition18re_create_par_fileEPKc(m, l0, l1)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L16
	} else {
		goto L32
	}
L31:
	;
	switch v69 {
	case 0:
		goto L29
	case 1:
		goto L30
	default:
		v214 = v68
		goto L7
	}
L32:
	;
	if v71 != 0 {
		v214 = v68
		goto L7
	} else {
		goto L33
	}
L33:
	;
	v73 = F__ZN12ha_partition13read_par_fileEPKc(m, l0, l1)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L16
	} else {
		goto L34
	}
L34:
	;
	if v73 != 0 {
		v214 = v68
		goto L7
	} else {
		goto L35
	}
L35:
	;
	goto L29
L36:
	;
	if v75 == int32(0) {
		v214 = v68
		goto L7
	} else {
		goto L37
	}
L37:
	;
	v79 = F__ZN12ha_partition18setup_engine_arrayEP11st_mem_rootP10handlerton(m, l0, v67, v75)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L16
	} else {
		goto L38
	}
L38:
	;
	if v79 != 0 {
		v214 = v68
		goto L7
	} else {
		goto L39
	}
L39:
	;
	goto L28
L40:
	;
	v87 = F_strlen(m, l1)
	mBase = m.M
	v88 = v87
	goto L42
L41:
	;
	v88 = int32(0)
	goto L42
L42:
	;
	v89 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = l1
	F__ZNK7handler22get_canonical_filenameERK11Lex_cstringP17Table_path_buffer(m, v15+int32(544), v86, v15+v89, v15+int32(24))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L16
	} else {
		goto L43
	}
L43:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 544, 4)))
	v108 = v84
	v110 = int32(18551408)
	v111 = v85
	v114 = v26 + v89
	goto L44
L44:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	if v116 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	if base.Ui32(v155) < base.Ui32(v111) {
		goto L65
	} else {
		goto L66
	}
L46:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	if v120 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v128 = v115
	v129 = v116
	v130 = v114
	goto L48
L48:
	;
	v134 = int32(0)
	v136 = F__Z21create_partition_namePcmPKcS1_jb(m, v15+int32(544), int32(513), v101, v108, v134, v134)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L16
	} else {
		goto L56
	}
L49:
	;
	v214 = int32(0)
	goto L7
L50:
	;
	goto L51
L51:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	if v125 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v126 = v125
	goto L54
L53:
	;
	v126 = v120
	goto L54
L54:
	;
	v128 = v124
	v129 = v126
	v130 = v119
	goto L48
L55:
	;
	goto L45
L56:
	;
	if v136 != 0 {
		v154 = v136
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v140 = F__ZN12ha_partition26set_up_table_before_createEP5TABLEPKcP14HA_CREATE_INFOP17partition_element(m, l0, l2, v15+int32(544), l3, v129)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L16
	} else {
		goto L58
	}
L58:
	;
	if v140 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v154 = int32(1)
	goto L55
L60:
	;
	goto L61
L61:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v146 = F__ZN7handler9ha_createEPKcP5TABLEP14HA_CREATE_INFO(m, v143, v15+int32(544), l2, l3)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L16
	} else {
		goto L62
	}
L62:
	;
	if v146 != 0 {
		v154 = v146
		goto L55
	} else {
		goto L63
	}
L63:
	;
	v150 = F_strlen(m, v108)
	mBase = m.M
	goto L64
L64:
	;
	v108 = v150 + v108 + int32(1)
	v110 = v128
	v111 = v111 + int32(4)
	v114 = v130
	goto L44
L65:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1252, 4)))
	v161 = v155
	v163 = v157
	goto L68
L66:
	;
	goto L67
L67:
	;
	v206 = F__ZN7handler12delete_tableEPKc(m, l0, l1)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L16
	} else {
		goto L77
	}
L68:
	;
	v173 = int32(0)
	v175 = F__Z21create_partition_namePcmPKcS1_jb(m, v15+int32(544), int32(513), v101, v163, v173, v173)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L16
	} else {
		goto L70
	}
L69:
	;
	goto L67
L70:
	;
	if v175 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 620, 4)))
	v184 = m.T0[v183].(func(*base.Module, int32, int32) int32)(m, v179, v15+int32(544))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L16
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v187 = F_strlen(m, v163)
	mBase = m.M
	goto L75
L74:
	;
	goto L73
L75:
	;
	v192 = v161 + int32(4)
	if base.Ui32(v192) < base.Ui32(v111) {
		v161 = v192
		v163 = v187 + v163 + int32(1)
		goto L68
	} else {
		goto L76
	}
L76:
	;
	goto L69
L77:
	;
	v214 = v154
	goto L7
}
func F__ZN12ha_partition6ft_endEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v50 int64
	_ = v50
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4)))
	if v6 == int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	if v9 == int32(-1) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1332, 4))) = int32(0)
	return
L4:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v35 = v33
	v37 = v33
	goto L12
L5:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v12 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v15&int32(1) == int32(0) {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v9<<(uint(int32(2))%32))), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 340, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, v24, int32(4))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L8
L10:
	;
	return
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = int32(-1)
	goto L4
L12:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 168, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v44 = (v35 - v41) >> (uint(int32(2)) % 32)
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(base.Ui32(v44)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v50)>>(uint(base.I64_extend_i32_u(v44))%64))&int64(1) == int64(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L3
L14:
	;
	v70 = int32(4)
	v73 = v37 + v70
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	if v74 != 0 {
		v35 = v35 + v70
		v37 = v73
		goto L12
	} else {
		goto L21
	}
L15:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v59 == int32(1) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 276, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, v57)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L10
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 272, 4)))
	m.T0[v65].(func(*base.Module, int32))(m, v57)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L10
	} else {
		goto L20
	}
L19:
	;
	goto L14
L20:
	;
	goto L14
L21:
	;
	goto L13
}

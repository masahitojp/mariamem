package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z16check_expressionP19Virtual_column_infoRK16Lex_ident_column19enum_vcol_info_typeP10Alter_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = l3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 8))) = int64(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v14 == int32(0) {
		v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v17
	} else {
	}
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v20 = int64(4294967912)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 8))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = v20
	v31 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32) int32)(m, v19, v9+int32(16), v9+int32(36), int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		return int32(0)
	} else {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v35
		if v31 == int32(0) {
			if l2&int32(-3) != 0 {
				v44 = int32(110)
			} else {
				v44 = int32(96)
			}
			if l2 == int32(2) {
				v47 = int32(32)
			} else {
				v47 = v44
			}
			if v35&v47 == int32(0) {
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 696, 4)))
				v77 = m.T0[v76].(func(*base.Module, int32, int32) int32)(m, v73, int32(1))
				mBase = m.M
				v78 = m.ExcPending
				if v78 != 0 {
					return int32(0)
				} else {
					v80 = v77
					m.G0 = v9 + int32(48)
					return v80
				}
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v52
				switch l2 {
				case 0, 1, 6:
					v62 = int32(8738894)
					v65 = v62
				case 2:
					v65 = int32(8728343)
				case 3, 4:
					v65 = int32(8763961)
				case 5:
					v65 = int32(8765438)
				default:
					if l2 == int32(127) {
						v65 = int32(8791882)
					} else {
						v62 = int32(0)
						v65 = v62
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v65
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v51
				F_my_error(m, int32(1901), int32(0), v9)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					v80 = int32(1)
					m.G0 = v9 + int32(48)
					return v80
				}
			}
		} else {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v52
			switch l2 {
			case 0, 1, 6:
				v62 = int32(8738894)
				v65 = v62
			case 2:
				v65 = int32(8728343)
			case 3, 4:
				v65 = int32(8763961)
			case 5:
				v65 = int32(8765438)
			default:
				if l2 == int32(127) {
					v65 = int32(8791882)
				} else {
					v62 = int32(0)
					v65 = v62
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v51
			F_my_error(m, int32(1901), int32(0), v9)
			mBase = m.M
			v71 = m.ExcPending
			if v71 != 0 {
				return int32(0)
			} else {
				v80 = int32(1)
				m.G0 = v9 + int32(48)
				return v80
			}
		}
	}
}
func F__Z16create_key_cachePKcm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v73 int64
	_ = v73
	var v76 int64
	_ = v76
	var v83 int64
	_ = v83
	var v88 int32
	_ = v88
	v8 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893372, 0, 4)))
	v13 = F_my_malloc(m, int32(104), int32(48))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v19 = F_my_malloc(m, int32(24), int32(4120))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v19 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16821836)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v13
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = l1
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412540, 0, 4)))
					v36 = F_my_strndup(m, l0, l1, int32(16))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						v38 = int32(m.ExcTag)
						v39 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
						if v43 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v42
						} else {
						}
						if v42 != 0 {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v45
						} else {
						}
						F_my_free(m, v19)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v38)
								m.ExcVals[0] = uint64(v39)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v36
						v61 = int32(27473032)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473032, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v19
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = int32(27473028)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473032, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v67
						v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18997336, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v70
						v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18997344, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8))) = v73
						v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18997352, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 8))) = v76
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473032, 0, 4))) = v19 + int32(8)
						v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18997360, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 8))) = v83
						v88 = v13
						return v88
					}
				} else {
					F_my_free(m, v13)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				}
			}
		} else {
			v88 = int32(0)
			return v88
		}
	}
}
func F__Z16fill_schema_procP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int64
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v36 int32
	_ = v36
	var v40 int64
	_ = v40
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v117 int64
	_ = v117
	var v120 int64
	_ = v120
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v177 int64
	_ = v177
	var v180 int64
	_ = v180
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v216 int32
	_ = v216
	var v217 int64
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v242 int32
	_ = v242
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
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v395 int32
	_ = v395
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v435 int32
	_ = v435
	var v436 int64
	_ = v436
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v456 int32
	_ = v456
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v477 int32
	_ = v477
	var v483 int32
	_ = v483
	v4 = int32(0)
	v8 = int64(0)
	v14 = m.G0
	v16 = v14 - int32(5040)
	m.G0 = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4256, 8))) = v8
	v20, v20__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(4240), v20, v20__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4424, 4))) = v4
	base.Simd_p_v128_store(m, v16, int32(3756), v20, v20__h)
	base.Simd_p_v128_store(m, v16, int32(3772), v20, v20__h)
	base.Simd_p_v128_store(m, v16, int32(4116), v20, v20__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4436, 4))) = v4
	v36 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4416, 4))) = v36
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 5004, 8))) = v8
	v40 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4996, 8))) = v40
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4988, 8))) = v40
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4956, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4948, 8))) = v40
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4940, 8))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4508, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4492, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4428, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4420, 4))) = v16 + int32(4416)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4432, 4))) = v16 + int32(4428)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3080, 4))) = int32(16835652)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3084, 4))) = v4
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(8799994)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v68 + int32(1041)
	v77 = v16 + int32(3088)
	v79 = v68 + int32(12)
	v82 = m.G0
	v84 = v82 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4))) = v16
	if v79 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v111 = int32(0)
	base.MemoryFill(m, v16+int32(3736), v111, int32(1304))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4292, 4))) = int32(3)
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630456, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3756, 8))) = v117
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630488, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3780, 8))) = v120
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3764, 8))) = v120
	v126 = F__Z23get_lookup_field_valuesP3THDP4ItembP10TABLE_LISTP22st_lookup_field_values(m, l0, l2, v111, l1, v16+int32(3060))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4)))
	v87 = v77
	v88 = v79
	v89 = v86
	goto L5
L3:
	;
	v102 = v77
	goto L4
L4:
	;
	v107 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v107)
	goto L1
L5:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))) = uint8(v92)
	if v92 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v102 = v87
	goto L4
L7:
	;
	v94 = int32(1)
	v87 = v87 + v94
	v88 = v88 + v94
	goto L5
L8:
	;
	goto L9
L9:
	;
	v99 = v89 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 4))) = v99
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	if v101 != 0 {
		v88 = v101
		v89 = v99
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	return int32(0)
L12:
	;
	if v126 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3064, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v134 == int32(0) {
		v159 = v132
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v483 = v4
	goto L15
L15:
	;
	m.G0 = v16 + int32(5040)
	return v483
L16:
	;
	v162 = F__ZN15start_new_transC2EP3THD(m, v16+int32(424), l0)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L11
	} else {
		goto L20
	}
L17:
	;
	if v132 == int32(0) {
		v159 = v132
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403948, 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3060, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 104, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 36, 4)))
	v147 = m.T0[v146].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v140, v141, v132, v16+int32(2864), int32(192))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v150 = v16 + int32(2864)
	v152 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+v150)), 0, 1))) = uint8(v152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3064, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3060, 4))) = v150
	v159 = v147
	goto L16
L20:
	;
	goto L22
L21:
	;
	goto L112
L22:
	;
	v164 = int32(0)
	v165 = m.G0
	v167 = v165 - int32(1312)
	m.G0 = v167
	base.MemoryFill(m, v167+int32(8), v164, int32(1304))
	v174 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 564, 4))) = v174
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630456, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 28, 8))) = v177
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630488, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 52, 8))) = v180
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 36, 8))) = v180
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v167+int32(764), int32(2), base.I32_wrap_i64(v177), base.I32_wrap_i64(v180), v174, int32(1), int32(8595233), int32(2687))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v395 != int32(120) {
		goto L106
	} else {
		goto L107
	}
L24:
	;
	v435 = int32(m.ExcTag)
	v436 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN15start_new_transD2Ev(m, v162)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L11
	} else {
		goto L105
	}
L25:
	;
	v196 = F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m, l0, v167+int32(8))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L24
	} else {
		goto L27
	}
L26:
	;
	m.G0 = v167 + int32(1312)
	if v208 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L27:
	;
	if v196 != 0 {
		v208 = v164
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 156, 4)))
	v201 = F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def(m, int32(18559256), v199, int32(16766348))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L24
	} else {
		goto L29
	}
L29:
	;
	if v201 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 156, 4)))
	v208 = v205
	goto L26
L31:
	;
	goto L32
L32:
	;
	v206 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, l0)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L24
	} else {
		goto L33
	}
L33:
	;
	v208 = v164
	goto L26
L34:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v162)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L24
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v217 & int64(-2147483649)
	v221 = int32(1)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4)))
	v225 = F__ZN7handler13ha_index_initEjb(m, v222, int32(0), v221)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L24
	} else {
		goto L39
	}
L37:
	;
	v456 = int32(1)
	goto L21
L38:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 404, 4)))
	if v405 != 0 {
		goto L99
	} else {
		goto L100
	}
L39:
	;
	if v225 != 0 {
		v395 = v221
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3060, 4)))
	if v227 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	if v335 != 0 {
		v395 = v335
		goto L38
	} else {
		goto L76
	}
L42:
	;
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 1))))
	if v321 != int32(1) {
		v335 = v292
		goto L41
	} else {
		goto L70
	}
L43:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 112, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 72, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 12, 4)))
	v231 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v231
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8))) = int64(1653562408960)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 2))) = uint16(v231)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v16 + int32(38)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = int32(18519724)
	goto L46
L44:
	;
	goto L45
L45:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 36, 4)))
	v319 = F__ZN7handler14ha_index_firstEPh(m, v317, v318)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L24
	} else {
		goto L69
	}
L46:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 12, 4)))
	if base.Ui32(int32(386)) <= base.Ui32(v242) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v298 = int32(m.ExcTag)
	v299 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 1))))
	if v302 == int32(1) {
		goto L61
	} else {
		goto L62
	}
L49:
	;
	v247 = F__ZN13Binary_string10real_allocEm(m, v16+int32(20), v242)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L48
	} else {
		goto L52
	}
L50:
	;
	v251 = v242
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v251
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 116, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 48, 4)))
	v259 = m.T0[v258].(func(*base.Module, int32, int32, int32, int32) int32)(m, v254, v227, v159, v256)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L48
	} else {
		goto L53
	}
L52:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 112, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 12, 4)))
	v251 = v250
	goto L51
L53:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3068, 4)))
	if v261 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 36, 4)))
	F__Z8key_copyPhPKhPK6st_keyjb(m, v284, v285, v228, v282, int32(0))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L48
	} else {
		goto L59
	}
L55:
	;
	v280 = int32(5)
	v282 = v230
	v283 = int32(1)
	goto L54
L56:
	;
	goto L57
L57:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 116, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3072, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 48, 4)))
	v274 = m.T0[v273].(func(*base.Module, int32, int32, int32, int32) int32)(m, v268, v261, v269, v271)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L48
	} else {
		goto L58
	}
L58:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 72, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 40, 4)))
	v280 = int32(0)
	v282 = v277 + v230
	v283 = int32(3)
	goto L54
L59:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 36, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v292 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v289, v290, v291, v283, v280)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L48
	} else {
		goto L60
	}
L60:
	;
	goto L42
L61:
	;
	v305 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 1))) = uint8(v305)
	goto L64
L62:
	;
	goto L63
L63:
	;
	{
		m.ExcTag = uint32(v298)
		m.ExcVals[0] = uint64(v299)
		m.ExcPending = 1
	}
	goto L24
L64:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	F_my_free(m, v307)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	goto L63
L66:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L24
	} else {
		goto L68
	}
L67:
	;
	goto L65
L68:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L69:
	;
	v335 = v319
	goto L41
L70:
	;
	v324 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 1))) = uint8(v324)
	goto L71
L71:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	F_my_free(m, v326)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v335 = v292
	goto L41
L73:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L24
	} else {
		goto L75
	}
L74:
	;
	goto L72
L75:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L76:
	;
	v341 = v16 + int32(3080)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v343 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v353 = base.B2i32(base.Ui32(v63) <= base.Ui32(int32(18625700))) & base.B2i32(base.Ui32(int32(18623456)) <= base.Ui32(v63)) & base.B2i32(v63 == int32(18624864))
	if v353 != 0 {
		goto L82
	} else {
		goto L83
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 4, 4))) = v343
	goto L80
L79:
	;
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v341
	goto L77
L81:
	;
	v367 = v362
	goto L87
L82:
	;
	v356 = F__Z17store_schema_procP3THDP5TABLES2_P22st_lookup_field_valuesbPKc(m, l0, v62, v208, v16+int32(3060))
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L24
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v360 = F__Z19store_schema_paramsP3THDP5TABLES2_P22st_lookup_field_valuesbPKc(m, l0, v62, v208, v16+int32(3060))
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L24
	} else {
		goto L86
	}
L85:
	;
	v362 = v356
	goto L81
L86:
	;
	v362 = v360
	goto L81
L87:
	;
	if v367 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v389
	goto L98
L89:
	;
	goto L88
L90:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 36, 4)))
	v378 = F__ZN7handler13ha_index_nextEPh(m, v376, v377)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L24
	} else {
		goto L91
	}
L91:
	;
	if v378 != 0 {
		goto L89
	} else {
		goto L92
	}
L92:
	;
	if v353 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v382 = F__Z17store_schema_procP3THDP5TABLES2_P22st_lookup_field_valuesbPKc(m, l0, v62, v208, v16+int32(3060))
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L24
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v386 = F__Z19store_schema_paramsP3THDP5TABLES2_P22st_lookup_field_valuesbPKc(m, l0, v62, v208, v16+int32(3060))
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L24
	} else {
		goto L97
	}
L96:
	;
	v367 = v382
	goto L87
L97:
	;
	v367 = v386
	goto L87
L98:
	;
	v395 = v367
	goto L38
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 388, 4))) = int32(64)
	v408 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 404, 4))) = v408
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 352, 4))) = v408
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 332, 4))) = v408
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 636, 4)))
	v416 = m.T0[v415].(func(*base.Module, int32) int32)(m, v404)
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L24
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v418 = F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m, l0)
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L24
	} else {
		goto L103
	}
L102:
	;
	goto L101
L103:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v162)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L24
	} else {
		goto L104
	}
L104:
	;
	goto L23
L105:
	;
	{
		m.ExcTag = uint32(v435)
		m.ExcVals[0] = uint64(v436)
		m.ExcPending = 1
	}
	goto L11
L106:
	;
	v445 = v395
	goto L108
L107:
	;
	v445 = int32(0)
	goto L108
L108:
	;
	if v395 != int32(137) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v449 = v445
	goto L111
L110:
	;
	v449 = int32(0)
	goto L111
L111:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v217
	v456 = v449
	goto L21
L112:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 2420, 4)))
	if v464 != 0 {
		goto L115
	} else {
		goto L116
	}
L113:
	;
	v483 = v456
	goto L15
L114:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L11
	} else {
		goto L120
	}
L115:
	;
	F__ZN15start_new_trans23restore_old_transactionEv(m, v162)
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L114
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	F_free_root(m, v162+int32(2324), int32(0))
	mBase = m.M
	v471 = m.ExcPending
	if v471 != 0 {
		goto L114
	} else {
		goto L119
	}
L118:
	;
	goto L117
L119:
	;
	goto L113
L120:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z16fts_cache_createP12dict_table_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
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
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v69 int32
	_ = v69
	var v74 int64
	_ = v74
	var v78 int64
	_ = v78
	var v82 int64
	_ = v82
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v103 int32
	_ = v103
	var v108 int64
	_ = v108
	var v112 int64
	_ = v112
	var v116 int64
	_ = v116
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
	var v142 int64
	_ = v142
	var v146 int64
	_ = v146
	var v150 int64
	_ = v150
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int64
	_ = v168
	var v171 int32
	_ = v171
	var v176 int64
	_ = v176
	var v180 int64
	_ = v180
	var v184 int64
	_ = v184
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v259 int32
	_ = v259
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int64
	_ = v313
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v333 int64
	_ = v333
	var v337 int64
	_ = v337
	var v341 int64
	_ = v341
	var v345 int64
	_ = v345
	var v349 int64
	_ = v349
	var v353 int64
	_ = v353
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	v2 = int32(0)
	v11 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v2, int32(512), v2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 == int32(0) {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
			v27 = v18
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 8))) = int64(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v11
			v27 = v11
		}
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(36))), 0, 4)))
		v32 = v30 + int32(200)
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(24))), 0, 4)))
		if base.Ui32(v35) < base.Ui32(v32) {
			v38 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(200))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(36))), 0, 4)))
				v45 = v42 + int32(200)
				v46 = v38
				v47 = v42
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(36))), 0, 4))) = v45
				v51 = int32(0)
				v52 = v46 + v47
				base.MemoryFill(m, v52, v51, int32(200))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 192, 4))) = v11
				v61 = m.G0
				v63 = v61 - int32(32)
				v64 = int32(16)
				v65 = v63 + v64
				v66 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8))) = v66
				v69 = v63 + int32(24)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 8))) = v66
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 8))) = v66
				v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8))) = v74
				v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(8))), 0, 8))) = v78
				v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v64)), 0, 8))) = v82
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 52, 4))) = int32(0)
				v95 = m.G0
				v97 = v95 - int32(32)
				v99 = v97 + int32(16)
				v100 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8))) = v100
				v103 = v97 + int32(24)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8))) = v100
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 8))) = v100
				v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(28))), 0, 8))) = v108
				v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(36))), 0, 8))) = v112
				v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(44))), 0, 8))) = v116
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 80, 4))) = int32(0)
				v129 = m.G0
				v131 = v129 - int32(32)
				v133 = v131 + int32(16)
				v134 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8))) = v134
				v137 = v131 + int32(24)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8))) = v134
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 8))) = v134
				v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(56))), 0, 8))) = v142
				v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(64))), 0, 8))) = v146
				v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(72))), 0, 8))) = v150
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 108, 4))) = int32(0)
				v163 = m.G0
				v165 = v163 - int32(32)
				v167 = v165 + int32(16)
				v168 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8))) = v168
				v171 = v165 + int32(24)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 8))) = v168
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 8))) = v168
				v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(84))), 0, 8))) = v176
				v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(92))), 0, 8))) = v180
				v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(100))), 0, 8))) = v184
				v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
				v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(24))), 0, 4)))
				v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(36))), 0, 4)))
				v197 = v195 + int32(16)
				if base.Ui32(v192) < base.Ui32(v197) {
					v200 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(16))
					mBase = m.M
					v201 = m.ExcPending
					if v201 != 0 {
						return int32(0)
					} else {
						if v200 == int32(0) {
							v216 = v51
						} else {
							v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(36))), 0, 4)))
							v209 = v200
							v210 = v206
							v211 = v206 + int32(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+int32(36))), 0, 4))) = v211
							v216 = v209 + v210
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4))) = int32(12399)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 12, 4))) = v11
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 8, 4))) = int32(12400)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4))) = int32(12401)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4))) = v216
						v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(24))), 0, 4)))
						v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(36))), 0, 4)))
						v236 = v234 + int32(16)
						if base.Ui32(v231) < base.Ui32(v236) {
							v240 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(16))
							mBase = m.M
							v241 = m.ExcPending
							if v241 != 0 {
								return int32(0)
							} else {
								if v240 == int32(0) {
									v259 = int32(0)
								} else {
									v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(36))), 0, 4)))
									v249 = v240
									v250 = v246
									v251 = v246 + int32(16)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(36))), 0, 4))) = v251
									v259 = v249 + v250
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 8, 4))) = int32(12400)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = int32(12401)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4))) = int32(12399)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 136, 4))) = v259
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4))) = int32(0)
								v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
								v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(24))), 0, 4)))
								v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(36))), 0, 4)))
								v277 = v275 + int32(104)
								if base.Ui32(v272) < base.Ui32(v277) {
									v280 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(104))
									mBase = m.M
									v281 = m.ExcPending
									if v281 != 0 {
										return int32(0)
									} else {
										v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(36))), 0, 4)))
										v287 = v280
										v288 = v284
										v289 = v284 + int32(104)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
										v293 = v287 + v288
										base.MemoryFill(m, v293, int32(0), int32(104))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
										v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
										v308 = m.G0
										v310 = v308 - int32(48)
										v312 = v310 + int32(8)
										v313 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
										v316 = v310 + int32(16)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
										v320 = v310 + int32(24)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
										v324 = v310 + int32(32)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
										v328 = v310 + int32(40)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
										v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
										v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
										v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
										v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
										v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
										v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
										v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
										v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
										mBase = m.M
										v360 = m.ExcPending
										if v360 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
											F__Z14fts_cache_initP11fts_cache_t(m, v52)
											mBase = m.M
											v363 = m.ExcPending
											if v363 != 0 {
												return int32(0)
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
												v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
												return v52
											}
										}
									}
								} else {
									v287 = v269
									v288 = v275
									v289 = v277
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
									v293 = v287 + v288
									base.MemoryFill(m, v293, int32(0), int32(104))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
									v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
									v308 = m.G0
									v310 = v308 - int32(48)
									v312 = v310 + int32(8)
									v313 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
									v316 = v310 + int32(16)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
									v320 = v310 + int32(24)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
									v324 = v310 + int32(32)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
									v328 = v310 + int32(40)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
									v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
									v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
									v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
									v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
									v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
									v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
									v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
									v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
									mBase = m.M
									v360 = m.ExcPending
									if v360 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
										F__Z14fts_cache_initP11fts_cache_t(m, v52)
										mBase = m.M
										v363 = m.ExcPending
										if v363 != 0 {
											return int32(0)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
											v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
											return v52
										}
									}
								}
							}
						} else {
							v249 = v228
							v250 = v234
							v251 = v236
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(36))), 0, 4))) = v251
							v259 = v249 + v250
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 8, 4))) = int32(12400)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = int32(12401)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4))) = int32(12399)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 136, 4))) = v259
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4))) = int32(0)
							v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(24))), 0, 4)))
							v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(36))), 0, 4)))
							v277 = v275 + int32(104)
							if base.Ui32(v272) < base.Ui32(v277) {
								v280 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(104))
								mBase = m.M
								v281 = m.ExcPending
								if v281 != 0 {
									return int32(0)
								} else {
									v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(36))), 0, 4)))
									v287 = v280
									v288 = v284
									v289 = v284 + int32(104)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
									v293 = v287 + v288
									base.MemoryFill(m, v293, int32(0), int32(104))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
									v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
									v308 = m.G0
									v310 = v308 - int32(48)
									v312 = v310 + int32(8)
									v313 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
									v316 = v310 + int32(16)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
									v320 = v310 + int32(24)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
									v324 = v310 + int32(32)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
									v328 = v310 + int32(40)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
									v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
									v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
									v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
									v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
									v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
									v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
									v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
									v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
									mBase = m.M
									v360 = m.ExcPending
									if v360 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
										F__Z14fts_cache_initP11fts_cache_t(m, v52)
										mBase = m.M
										v363 = m.ExcPending
										if v363 != 0 {
											return int32(0)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
											v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
											return v52
										}
									}
								}
							} else {
								v287 = v269
								v288 = v275
								v289 = v277
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
								v293 = v287 + v288
								base.MemoryFill(m, v293, int32(0), int32(104))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
								v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
								v308 = m.G0
								v310 = v308 - int32(48)
								v312 = v310 + int32(8)
								v313 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
								v316 = v310 + int32(16)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
								v320 = v310 + int32(24)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
								v324 = v310 + int32(32)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
								v328 = v310 + int32(40)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
								v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
								v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
								v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
								v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
								v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
								v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
								v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
								v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
								mBase = m.M
								v360 = m.ExcPending
								if v360 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
									F__Z14fts_cache_initP11fts_cache_t(m, v52)
									mBase = m.M
									v363 = m.ExcPending
									if v363 != 0 {
										return int32(0)
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
										v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
										return v52
									}
								}
							}
						}
					}
				} else {
					v209 = v189
					v210 = v195
					v211 = v197
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+int32(36))), 0, 4))) = v211
					v216 = v209 + v210
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4))) = int32(12399)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 12, 4))) = v11
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 8, 4))) = int32(12400)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4))) = int32(12401)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4))) = v216
					v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(24))), 0, 4)))
					v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(36))), 0, 4)))
					v236 = v234 + int32(16)
					if base.Ui32(v231) < base.Ui32(v236) {
						v240 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(16))
						mBase = m.M
						v241 = m.ExcPending
						if v241 != 0 {
							return int32(0)
						} else {
							if v240 == int32(0) {
								v259 = int32(0)
							} else {
								v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(36))), 0, 4)))
								v249 = v240
								v250 = v246
								v251 = v246 + int32(16)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(36))), 0, 4))) = v251
								v259 = v249 + v250
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 8, 4))) = int32(12400)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = int32(12401)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4))) = int32(12399)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 136, 4))) = v259
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4))) = int32(0)
							v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(24))), 0, 4)))
							v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(36))), 0, 4)))
							v277 = v275 + int32(104)
							if base.Ui32(v272) < base.Ui32(v277) {
								v280 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(104))
								mBase = m.M
								v281 = m.ExcPending
								if v281 != 0 {
									return int32(0)
								} else {
									v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(36))), 0, 4)))
									v287 = v280
									v288 = v284
									v289 = v284 + int32(104)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
									v293 = v287 + v288
									base.MemoryFill(m, v293, int32(0), int32(104))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
									v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
									v308 = m.G0
									v310 = v308 - int32(48)
									v312 = v310 + int32(8)
									v313 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
									v316 = v310 + int32(16)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
									v320 = v310 + int32(24)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
									v324 = v310 + int32(32)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
									v328 = v310 + int32(40)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
									v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
									v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
									v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
									v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
									v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
									v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
									v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
									v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
									mBase = m.M
									v360 = m.ExcPending
									if v360 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
										F__Z14fts_cache_initP11fts_cache_t(m, v52)
										mBase = m.M
										v363 = m.ExcPending
										if v363 != 0 {
											return int32(0)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
											v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
											return v52
										}
									}
								}
							} else {
								v287 = v269
								v288 = v275
								v289 = v277
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
								v293 = v287 + v288
								base.MemoryFill(m, v293, int32(0), int32(104))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
								v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
								v308 = m.G0
								v310 = v308 - int32(48)
								v312 = v310 + int32(8)
								v313 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
								v316 = v310 + int32(16)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
								v320 = v310 + int32(24)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
								v324 = v310 + int32(32)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
								v328 = v310 + int32(40)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
								v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
								v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
								v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
								v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
								v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
								v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
								v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
								v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
								mBase = m.M
								v360 = m.ExcPending
								if v360 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
									F__Z14fts_cache_initP11fts_cache_t(m, v52)
									mBase = m.M
									v363 = m.ExcPending
									if v363 != 0 {
										return int32(0)
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
										v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
										return v52
									}
								}
							}
						}
					} else {
						v249 = v228
						v250 = v234
						v251 = v236
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(36))), 0, 4))) = v251
						v259 = v249 + v250
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 8, 4))) = int32(12400)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = int32(12401)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4))) = int32(12399)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 136, 4))) = v259
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4))) = int32(0)
						v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(24))), 0, 4)))
						v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(36))), 0, 4)))
						v277 = v275 + int32(104)
						if base.Ui32(v272) < base.Ui32(v277) {
							v280 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(104))
							mBase = m.M
							v281 = m.ExcPending
							if v281 != 0 {
								return int32(0)
							} else {
								v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(36))), 0, 4)))
								v287 = v280
								v288 = v284
								v289 = v284 + int32(104)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
								v293 = v287 + v288
								base.MemoryFill(m, v293, int32(0), int32(104))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
								v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
								v308 = m.G0
								v310 = v308 - int32(48)
								v312 = v310 + int32(8)
								v313 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
								v316 = v310 + int32(16)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
								v320 = v310 + int32(24)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
								v324 = v310 + int32(32)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
								v328 = v310 + int32(40)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
								v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
								v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
								v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
								v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
								v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
								v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
								v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
								v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
								mBase = m.M
								v360 = m.ExcPending
								if v360 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
									F__Z14fts_cache_initP11fts_cache_t(m, v52)
									mBase = m.M
									v363 = m.ExcPending
									if v363 != 0 {
										return int32(0)
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
										v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
										return v52
									}
								}
							}
						} else {
							v287 = v269
							v288 = v275
							v289 = v277
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
							v293 = v287 + v288
							base.MemoryFill(m, v293, int32(0), int32(104))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
							v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
							v308 = m.G0
							v310 = v308 - int32(48)
							v312 = v310 + int32(8)
							v313 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
							v316 = v310 + int32(16)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
							v320 = v310 + int32(24)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
							v324 = v310 + int32(32)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
							v328 = v310 + int32(40)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
							v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
							v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
							v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
							v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
							v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
							v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
							v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
							v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
							mBase = m.M
							v360 = m.ExcPending
							if v360 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
								F__Z14fts_cache_initP11fts_cache_t(m, v52)
								mBase = m.M
								v363 = m.ExcPending
								if v363 != 0 {
									return int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
									v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
									return v52
								}
							}
						}
					}
				}
			}
		} else {
			v45 = v32
			v46 = v27
			v47 = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(36))), 0, 4))) = v45
			v51 = int32(0)
			v52 = v46 + v47
			base.MemoryFill(m, v52, v51, int32(200))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 192, 4))) = v11
			v61 = m.G0
			v63 = v61 - int32(32)
			v64 = int32(16)
			v65 = v63 + v64
			v66 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8))) = v66
			v69 = v63 + int32(24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 8))) = v66
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 8))) = v66
			v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8))) = v74
			v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(8))), 0, 8))) = v78
			v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v64)), 0, 8))) = v82
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 52, 4))) = int32(0)
			v95 = m.G0
			v97 = v95 - int32(32)
			v99 = v97 + int32(16)
			v100 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8))) = v100
			v103 = v97 + int32(24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8))) = v100
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 8))) = v100
			v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(28))), 0, 8))) = v108
			v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(36))), 0, 8))) = v112
			v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(44))), 0, 8))) = v116
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 80, 4))) = int32(0)
			v129 = m.G0
			v131 = v129 - int32(32)
			v133 = v131 + int32(16)
			v134 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8))) = v134
			v137 = v131 + int32(24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8))) = v134
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 8))) = v134
			v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(56))), 0, 8))) = v142
			v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(64))), 0, 8))) = v146
			v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(72))), 0, 8))) = v150
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 108, 4))) = int32(0)
			v163 = m.G0
			v165 = v163 - int32(32)
			v167 = v165 + int32(16)
			v168 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8))) = v168
			v171 = v165 + int32(24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 8))) = v168
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 8))) = v168
			v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(84))), 0, 8))) = v176
			v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(92))), 0, 8))) = v180
			v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(100))), 0, 8))) = v184
			v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
			v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(24))), 0, 4)))
			v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(36))), 0, 4)))
			v197 = v195 + int32(16)
			if base.Ui32(v192) < base.Ui32(v197) {
				v200 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(16))
				mBase = m.M
				v201 = m.ExcPending
				if v201 != 0 {
					return int32(0)
				} else {
					if v200 == int32(0) {
						v216 = v51
					} else {
						v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(36))), 0, 4)))
						v209 = v200
						v210 = v206
						v211 = v206 + int32(16)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+int32(36))), 0, 4))) = v211
						v216 = v209 + v210
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4))) = int32(12399)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 12, 4))) = v11
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 8, 4))) = int32(12400)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4))) = int32(12401)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4))) = v216
					v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(24))), 0, 4)))
					v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(36))), 0, 4)))
					v236 = v234 + int32(16)
					if base.Ui32(v231) < base.Ui32(v236) {
						v240 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(16))
						mBase = m.M
						v241 = m.ExcPending
						if v241 != 0 {
							return int32(0)
						} else {
							if v240 == int32(0) {
								v259 = int32(0)
							} else {
								v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(36))), 0, 4)))
								v249 = v240
								v250 = v246
								v251 = v246 + int32(16)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(36))), 0, 4))) = v251
								v259 = v249 + v250
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 8, 4))) = int32(12400)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = int32(12401)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4))) = int32(12399)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 136, 4))) = v259
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4))) = int32(0)
							v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
							v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(24))), 0, 4)))
							v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(36))), 0, 4)))
							v277 = v275 + int32(104)
							if base.Ui32(v272) < base.Ui32(v277) {
								v280 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(104))
								mBase = m.M
								v281 = m.ExcPending
								if v281 != 0 {
									return int32(0)
								} else {
									v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(36))), 0, 4)))
									v287 = v280
									v288 = v284
									v289 = v284 + int32(104)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
									v293 = v287 + v288
									base.MemoryFill(m, v293, int32(0), int32(104))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
									v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
									v308 = m.G0
									v310 = v308 - int32(48)
									v312 = v310 + int32(8)
									v313 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
									v316 = v310 + int32(16)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
									v320 = v310 + int32(24)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
									v324 = v310 + int32(32)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
									v328 = v310 + int32(40)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
									v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
									v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
									v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
									v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
									v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
									v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
									v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
									v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
									mBase = m.M
									v360 = m.ExcPending
									if v360 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
										F__Z14fts_cache_initP11fts_cache_t(m, v52)
										mBase = m.M
										v363 = m.ExcPending
										if v363 != 0 {
											return int32(0)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
											v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
											return v52
										}
									}
								}
							} else {
								v287 = v269
								v288 = v275
								v289 = v277
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
								v293 = v287 + v288
								base.MemoryFill(m, v293, int32(0), int32(104))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
								v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
								v308 = m.G0
								v310 = v308 - int32(48)
								v312 = v310 + int32(8)
								v313 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
								v316 = v310 + int32(16)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
								v320 = v310 + int32(24)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
								v324 = v310 + int32(32)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
								v328 = v310 + int32(40)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
								v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
								v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
								v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
								v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
								v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
								v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
								v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
								v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
								mBase = m.M
								v360 = m.ExcPending
								if v360 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
									F__Z14fts_cache_initP11fts_cache_t(m, v52)
									mBase = m.M
									v363 = m.ExcPending
									if v363 != 0 {
										return int32(0)
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
										v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
										return v52
									}
								}
							}
						}
					} else {
						v249 = v228
						v250 = v234
						v251 = v236
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(36))), 0, 4))) = v251
						v259 = v249 + v250
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 8, 4))) = int32(12400)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = int32(12401)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4))) = int32(12399)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 136, 4))) = v259
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4))) = int32(0)
						v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(24))), 0, 4)))
						v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(36))), 0, 4)))
						v277 = v275 + int32(104)
						if base.Ui32(v272) < base.Ui32(v277) {
							v280 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(104))
							mBase = m.M
							v281 = m.ExcPending
							if v281 != 0 {
								return int32(0)
							} else {
								v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(36))), 0, 4)))
								v287 = v280
								v288 = v284
								v289 = v284 + int32(104)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
								v293 = v287 + v288
								base.MemoryFill(m, v293, int32(0), int32(104))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
								v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
								v308 = m.G0
								v310 = v308 - int32(48)
								v312 = v310 + int32(8)
								v313 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
								v316 = v310 + int32(16)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
								v320 = v310 + int32(24)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
								v324 = v310 + int32(32)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
								v328 = v310 + int32(40)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
								v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
								v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
								v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
								v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
								v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
								v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
								v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
								v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
								mBase = m.M
								v360 = m.ExcPending
								if v360 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
									F__Z14fts_cache_initP11fts_cache_t(m, v52)
									mBase = m.M
									v363 = m.ExcPending
									if v363 != 0 {
										return int32(0)
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
										v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
										return v52
									}
								}
							}
						} else {
							v287 = v269
							v288 = v275
							v289 = v277
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
							v293 = v287 + v288
							base.MemoryFill(m, v293, int32(0), int32(104))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
							v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
							v308 = m.G0
							v310 = v308 - int32(48)
							v312 = v310 + int32(8)
							v313 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
							v316 = v310 + int32(16)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
							v320 = v310 + int32(24)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
							v324 = v310 + int32(32)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
							v328 = v310 + int32(40)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
							v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
							v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
							v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
							v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
							v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
							v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
							v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
							v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
							mBase = m.M
							v360 = m.ExcPending
							if v360 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
								F__Z14fts_cache_initP11fts_cache_t(m, v52)
								mBase = m.M
								v363 = m.ExcPending
								if v363 != 0 {
									return int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
									v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
									return v52
								}
							}
						}
					}
				}
			} else {
				v209 = v189
				v210 = v195
				v211 = v197
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+int32(36))), 0, 4))) = v211
				v216 = v209 + v210
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4))) = int32(12399)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 12, 4))) = v11
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 8, 4))) = int32(12400)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4))) = int32(12401)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4))) = v216
				v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
				v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(24))), 0, 4)))
				v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(36))), 0, 4)))
				v236 = v234 + int32(16)
				if base.Ui32(v231) < base.Ui32(v236) {
					v240 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(16))
					mBase = m.M
					v241 = m.ExcPending
					if v241 != 0 {
						return int32(0)
					} else {
						if v240 == int32(0) {
							v259 = int32(0)
						} else {
							v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(36))), 0, 4)))
							v249 = v240
							v250 = v246
							v251 = v246 + int32(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(36))), 0, 4))) = v251
							v259 = v249 + v250
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 8, 4))) = int32(12400)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = int32(12401)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4))) = int32(12399)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 136, 4))) = v259
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4))) = int32(0)
						v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(24))), 0, 4)))
						v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(36))), 0, 4)))
						v277 = v275 + int32(104)
						if base.Ui32(v272) < base.Ui32(v277) {
							v280 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(104))
							mBase = m.M
							v281 = m.ExcPending
							if v281 != 0 {
								return int32(0)
							} else {
								v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(36))), 0, 4)))
								v287 = v280
								v288 = v284
								v289 = v284 + int32(104)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
								v293 = v287 + v288
								base.MemoryFill(m, v293, int32(0), int32(104))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
								v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
								v308 = m.G0
								v310 = v308 - int32(48)
								v312 = v310 + int32(8)
								v313 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
								v316 = v310 + int32(16)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
								v320 = v310 + int32(24)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
								v324 = v310 + int32(32)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
								v328 = v310 + int32(40)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
								v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
								v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
								v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
								v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
								v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
								v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
								v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
								v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
								mBase = m.M
								v360 = m.ExcPending
								if v360 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
									F__Z14fts_cache_initP11fts_cache_t(m, v52)
									mBase = m.M
									v363 = m.ExcPending
									if v363 != 0 {
										return int32(0)
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
										v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
										return v52
									}
								}
							}
						} else {
							v287 = v269
							v288 = v275
							v289 = v277
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
							v293 = v287 + v288
							base.MemoryFill(m, v293, int32(0), int32(104))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
							v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
							v308 = m.G0
							v310 = v308 - int32(48)
							v312 = v310 + int32(8)
							v313 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
							v316 = v310 + int32(16)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
							v320 = v310 + int32(24)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
							v324 = v310 + int32(32)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
							v328 = v310 + int32(40)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
							v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
							v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
							v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
							v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
							v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
							v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
							v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
							v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
							mBase = m.M
							v360 = m.ExcPending
							if v360 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
								F__Z14fts_cache_initP11fts_cache_t(m, v52)
								mBase = m.M
								v363 = m.ExcPending
								if v363 != 0 {
									return int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
									v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
									return v52
								}
							}
						}
					}
				} else {
					v249 = v228
					v250 = v234
					v251 = v236
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(36))), 0, 4))) = v251
					v259 = v249 + v250
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 8, 4))) = int32(12400)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = int32(12401)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4))) = int32(12399)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 136, 4))) = v259
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4))) = int32(0)
					v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(24))), 0, 4)))
					v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(36))), 0, 4)))
					v277 = v275 + int32(104)
					if base.Ui32(v272) < base.Ui32(v277) {
						v280 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v11, int32(104))
						mBase = m.M
						v281 = m.ExcPending
						if v281 != 0 {
							return int32(0)
						} else {
							v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(36))), 0, 4)))
							v287 = v280
							v288 = v284
							v289 = v284 + int32(104)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
							v293 = v287 + v288
							base.MemoryFill(m, v293, int32(0), int32(104))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
							v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
							v308 = m.G0
							v310 = v308 - int32(48)
							v312 = v310 + int32(8)
							v313 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
							v316 = v310 + int32(16)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
							v320 = v310 + int32(24)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
							v324 = v310 + int32(32)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
							v328 = v310 + int32(40)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
							v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
							v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
							v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
							v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
							v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
							v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
							v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
							v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
							mBase = m.M
							v360 = m.ExcPending
							if v360 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
								F__Z14fts_cache_initP11fts_cache_t(m, v52)
								mBase = m.M
								v363 = m.ExcPending
								if v363 != 0 {
									return int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
									v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
									return v52
								}
							}
						}
					} else {
						v287 = v269
						v288 = v275
						v289 = v277
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v289
						v293 = v287 + v288
						base.MemoryFill(m, v293, int32(0), int32(104))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v293
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4))) = l0
						v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4)))
						v308 = m.G0
						v310 = v308 - int32(48)
						v312 = v310 + int32(8)
						v313 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8))) = v313
						v316 = v310 + int32(16)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8))) = v313
						v320 = v310 + int32(24)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8))) = v313
						v324 = v310 + int32(32)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8))) = v313
						v328 = v310 + int32(40)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8))) = v313
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v313
						v333 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(52))), 0, 8))) = v333
						v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(60))), 0, 8))) = v337
						v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(68))), 0, 8))) = v341
						v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(76))), 0, 8))) = v345
						v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(84))), 0, 8))) = v349
						v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(92))), 0, 8))) = v353
						v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
						v359 = F__Z16ib_vector_createP10ib_alloc_tmm(m, v356, int32(24), int32(2))
						mBase = m.M
						v360 = m.ExcPending
						if v360 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 4))) = v359
							F__Z14fts_cache_initP11fts_cache_t(m, v52)
							mBase = m.M
							v363 = m.ExcPending
							if v363 != 0 {
								return int32(0)
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = int32(1)
								v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v368
								return v52
							}
						}
					}
				}
			}
		}
	}
}
func F__Z16fts_doc_ids_sortP11ib_vector_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = int32(3)
	v12 = v8 + v9<<(uint(v10)%32)
	v20 = int32(1)
	F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m, v8, v12, int32(62)-base.I32_clz((v12-v8)>>(uint(v10)%32))<<(uint(v20)%32), v20)
	mBase = m.M
	m.G0 = v6 + int32(16)
	return
}
func F__Z16hash_join_fanoutP4JOINP13st_join_tableydP8keyuse_tPb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 float64, l4 int32, l5 int32) float64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v99 float64
	_ = v99
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v122 float64
	_ = v122
	var v124 float64
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int64
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int64
	_ = v141
	var v142 int64
	_ = v142
	var v145 int32
	_ = v145
	var v148 int64
	_ = v148
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v169 float64
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int64
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 float64
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v220 float64
	_ = v220
	var v221 int32
	_ = v221
	var v222 int64
	_ = v222
	var v225 float64
	_ = v225
	var v228 float64
	_ = v228
	var v231 float64
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v244 int64
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v262 float64
	_ = v262
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v279 float64
	_ = v279
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	v7 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(48)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 8)))
	goto L1
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10300, 4)))
	if v24 != 0 {
		goto L10
	} else {
		goto L11
	}
L3:
	;
	v298 = int32(m.ExcTag)
	v299 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v304 = F__ZN18Json_writer_objectD2Ev(m, v19+int32(32))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L106
	} else {
		goto L107
	}
L4:
	;
	v95 = l4
	v99 = base.F64_convert_i64_u(v22)
	v101 = int32(0)
	goto L27
L5:
	;
	v70 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 1))) = uint8(v70)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = int32(16762568)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v74
	if v74 == v70 {
		goto L22
	} else {
		goto L23
	}
L6:
	;
	v64 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 1))) = uint8(v64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = int32(16762568)
	v86 = v62
	v88 = v7
	goto L4
L7:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 36, 4)))
	if v58 == int32(0) {
		goto L5
	} else {
		goto L21
	}
L8:
	;
	if v50 == int32(0) {
		v62 = v52
		goto L6
	} else {
		goto L20
	}
L9:
	;
	v35 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 1))) = uint8(v35)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(16257352)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v39
	if v39 == v35 {
		v55 = v24
		v56 = v7
		goto L7
	} else {
		goto L14
	}
L10:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4)))
	if v25 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v28 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 1))) = uint8(v28)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(16257352)
	v50 = v24
	v52 = v28
	goto L8
L13:
	;
	goto L12
L14:
	;
	goto L15
L15:
	;
	v45 = F__ZN11Json_writer10add_memberEPKc(m, v39, int32(8408826))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10300, 4)))
	v50 = v49
	v52 = v39
	goto L8
L17:
	;
	goto L3
L18:
	;
	F__ZN11Json_writer12start_objectEv(m, v39)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	goto L16
L20:
	;
	v55 = v50
	v56 = v52
	goto L7
L21:
	;
	v62 = v56
	goto L6
L22:
	;
	v86 = v56
	v88 = int32(0)
	goto L4
L23:
	;
	goto L24
L24:
	;
	v81 = F__ZN11Json_writer10add_memberEPKc(m, v74, int32(8476522))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L3
	} else {
		goto L25
	}
L25:
	;
	F__ZN11Json_writer11start_arrayEv(m, v74)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v86 = v56
	v88 = v74
	goto L4
L27:
	;
	goto L31
L29:
	;
	v268 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v268)
	goto L98
L30:
	;
	m.G0 = v19 + int32(48)
	return v262
L31:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	if v107 == v108 {
		goto L37
	} else {
		goto L38
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(16257352)
	goto L93
L33:
	;
	v243 = int32(m.ExcTag)
	v244 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v249 = F__ZN17Json_writer_arrayD2Ev(m, v19+int32(16))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L3
	} else {
		goto L92
	}
L34:
	;
	v234 = F__ZN11Json_writer10add_memberEPKc(m, v86, int32(8458825))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L33
	} else {
		goto L90
	}
L35:
	;
	v220 = float64(0.1)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 392, 8)))
	v225 = base.F64_mul(v99, base.F64_div(l3, base.F64_convert_i64_u(v222)))
	if base.F64_lt(v225, v220) != 0 {
		goto L86
	} else {
		goto L87
	}
L36:
	;
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 8)))
	if v133&l2 != int64(0) {
		goto L52
	} else {
		goto L53
	}
L37:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4)))
	if v110 == int32(64) {
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if v88 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L39
L41:
	;
	F__ZN11Json_writer9end_arrayEv(m, v88)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L33
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v115 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 1))) = uint8(v115)
	if v101&v115 == int32(0) {
		goto L35
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	v122 = base.F64_mul(l3, float64(0.1))
	if base.F64_gt(v99, v122) != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v124 = v122
	goto L48
L47:
	;
	v124 = v99
	goto L48
L48:
	;
	if v86 == int32(0) {
		v262 = v124
		goto L30
	} else {
		goto L49
	}
L49:
	;
	v128 = F__ZN11Json_writer10add_memberEPKc(m, v86, int32(8433381))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L33
	} else {
		goto L50
	}
L50:
	;
	F__ZN11Json_writer10add_doubleEd(m, v86, float64(0.1))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L33
	} else {
		goto L51
	}
L51:
	;
	v231 = v124
	goto L34
L52:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 52, 4)))
	if v212 != 0 {
		goto L82
	} else {
		goto L83
	}
L53:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 52, 4)))
	if v137 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	if v138 != int32(1) {
		goto L52
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	v142 = v141 & v133
	if v142 != int64(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L56
L58:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 668, 4)))
	if v145 == int32(0) {
		goto L52
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 116, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 20, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v156<<(uint(int32(2))%32))), 0, 4)))
	v161 = F__Z14is_eits_usableP5Field(m, v160)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L33
	} else {
		goto L63
	}
L61:
	;
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 72, 8)))
	if v142&(v148^int64(-1)) != int64(0) {
		goto L52
	} else {
		goto L62
	}
L62:
	;
	goto L60
L63:
	;
	if v161 == int32(0) {
		goto L52
	} else {
		goto L64
	}
L64:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 116, 4)))
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 24, 8)))
	v169 = base.F64_div(base.F64_convert_i64_u(v166), float64(100000))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10300, 4)))
	if v170 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v204 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v204)
	if base.F64_gt(v99, v169) != 0 {
		goto L78
	} else {
		goto L79
	}
L66:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 36, 4)))
	if v173 != 0 {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v174 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 1))) = uint8(v174)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16257352)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v178
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v178
	if v178 == v174 {
		goto L65
	} else {
		goto L68
	}
L68:
	;
	F__ZN11Json_writer12start_objectEv(m, v178)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L33
	} else {
		goto L69
	}
L69:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 24, 4)))
	goto L70
L70:
	;
	v187 = F__ZN11Json_writer10add_memberEPKc(m, v178, int32(8665298))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v196 = int32(m.ExcTag)
	v197 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v200 = F__ZN18Json_writer_objectD2Ev(m, v19)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L33
	} else {
		goto L77
	}
L73:
	;
	F__ZN11Json_writer7add_strEPKc(m, v178, v185)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v192 = F__ZN11Json_writer10add_memberEPKc(m, v178, int32(8417463))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L72
	} else {
		goto L75
	}
L75:
	;
	F__ZN11Json_writer10add_doubleEd(m, v178, v169)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L72
	} else {
		goto L76
	}
L76:
	;
	goto L29
L77:
	;
	{
		m.ExcTag = uint32(v196)
		m.ExcVals[0] = uint64(v197)
		m.ExcPending = 1
	}
	goto L33
L78:
	;
	v207 = v169
	goto L80
L79:
	;
	v207 = v99
	goto L80
L80:
	;
	v95 = v95 + int32(56)
	v99 = v207
	goto L27
L81:
	;
	v95 = v95 + int32(56)
	v101 = v217
	goto L27
L82:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))))
	if v213 != int32(1) {
		v217 = v101
		goto L81
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v217 = int32(1)
	goto L81
L85:
	;
	goto L84
L86:
	;
	v228 = v220
	goto L88
L87:
	;
	v228 = v225
	goto L88
L88:
	;
	if v86 == int32(0) {
		v262 = v228
		goto L30
	} else {
		goto L89
	}
L89:
	;
	v231 = v228
	goto L34
L90:
	;
	F__ZN11Json_writer10add_doubleEd(m, v86, v231)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L33
	} else {
		goto L91
	}
L91:
	;
	goto L32
L92:
	;
	{
		m.ExcTag = uint32(v243)
		m.ExcVals[0] = uint64(v244)
		m.ExcPending = 1
	}
	goto L3
L93:
	;
	F__ZN11Json_writer10end_objectEv(m, v86)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v262 = v231
	goto L30
L95:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L3
	} else {
		goto L97
	}
L96:
	;
	goto L94
L97:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L98:
	;
	F__ZN11Json_writer10end_objectEv(m, v178)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	if base.F64_gt(v99, v169) != 0 {
		goto L103
	} else {
		goto L104
	}
L100:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L3
	} else {
		goto L102
	}
L101:
	;
	goto L99
L102:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L103:
	;
	v279 = v169
	goto L105
L104:
	;
	v279 = v99
	goto L105
L105:
	;
	v95 = v95 + int32(56)
	v99 = v279
	goto L27
L106:
	;
	return float64(0)
L107:
	;
	{
		m.ExcTag = uint32(v298)
		m.ExcVals[0] = uint64(v299)
		m.ExcPending = 1
	}
	goto L106
}
func F__Z16ibb_set_max_sizem(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4)))
	v11 = int32(base.Ui32(l0) >> (uint(v10) % 32))
	if base.Ui32(v11) <= base.Ui32(int32(3)) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = int64(4) << (uint(base.I64_extend_i32_u(v10)) % 64)
		F__Z17sql_print_warningPKcz(m, int32(8426077), v6)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v22 = int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612232, 0, 4))) = v22
			m.G0 = v6 + int32(16)
			return
		}
	} else {
		v22 = v11
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612232, 0, 4))) = v22
		m.G0 = v6 + int32(16)
		return
	}
}
func F__Z16open_table_errorP11TABLE_SHARE14open_frm_errori(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v288 int32
	_ = v288
	v5 = m.G0
	v7 = v5 - int32(704)
	m.G0 = v7
	switch l1 - int32(1) {
	case 0:
		goto L7
	case 1:
		goto L3
	case 2:
		goto L4
	default:
		goto L1
	case 5:
		goto L6
	case 6:
		goto L5
	case 7:
		goto L2
	}
L1:
	;
	m.G0 = v7 + int32(704)
	return
L2:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v230 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 100, 4))) = v229
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = int32(8861934)
	v236 = v7 + int32(176)
	v241 = m.G0
	v243 = v241 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4))) = v7 + int32(96)
	if v228 == v230 {
		v273 = v236
		goto L63
	} else {
		goto L64
	}
L3:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v169 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 64, 4))) = int32(27399392)
	v174 = v7 + int32(176)
	v179 = m.G0
	v181 = v179 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 12, 4))) = v7 - int32(-64)
	if v168 == v169 {
		v211 = v174
		goto L48
	} else {
		goto L49
	}
L4:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v110 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 164, 4))) = v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 160, 4))) = int32(27399392)
	v115 = v7 + int32(176)
	v120 = m.G0
	v122 = v120 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = v7 + int32(160)
	if v109 == v110 {
		v152 = v115
		goto L33
	} else {
		goto L34
	}
L5:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 136, 4))) = int32(8781894)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4))) = v97
	F_my_error(m, int32(1347), int32(0), v7+int32(128))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L10
	} else {
		goto L31
	}
L6:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 120, 4))) = int32(8722012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 116, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 4))) = v85
	F_my_error(m, int32(1347), int32(0), v7+int32(112))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L10
	} else {
		goto L30
	}
L7:
	;
	switch l2 - int32(28) {
	case 0, 16:
		goto L9
	default:
		goto L8
	}
L8:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v24 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(27399392)
	v29 = v7 + int32(176)
	v31 = int32(16)
	v34 = m.G0
	v36 = v34 - v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = v7 + v31
	if v23 == v24 {
		v66 = v29
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = v13
	F_my_error(m, int32(1146), int32(0), v7+int32(32))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return
L11:
	;
	goto L1
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v7 + int32(176)
	if l2 == int32(33) {
		goto L26
	} else {
		goto L27
	}
L13:
	;
	v71 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v71)
	goto L12
L14:
	;
	v40 = v7 + int32(688)
	v41 = v29
	v43 = v23
	goto L15
L15:
	;
	if v41 == v40 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v66 = v47
	goto L13
L17:
	;
	v66 = v40
	goto L13
L18:
	;
	goto L19
L19:
	;
	v47 = v41
	v49 = v43
	goto L21
L20:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = v61 + int32(4)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v65 != 0 {
		v41 = v47
		v43 = v65
		goto L15
	} else {
		goto L25
	}
L21:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v52)
	if v52 == int32(0) {
		goto L20
	} else {
		goto L23
	}
L22:
	;
	v66 = v40
	goto L13
L23:
	;
	v56 = int32(1)
	v59 = v47 + v56
	if v59 != v40 {
		v47 = v59
		v49 = v49 + v56
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	goto L16
L26:
	;
	v81 = int32(1016)
	goto L28
L27:
	;
	v81 = int32(1017)
	goto L28
L28:
	;
	F_my_error(m, v81, int32(64), v7)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L10
	} else {
		goto L29
	}
L29:
	;
	goto L1
L30:
	;
	goto L1
L31:
	;
	goto L1
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 144, 4))) = v7 + int32(176)
	F_my_error(m, int32(1033), int32(64), v7+int32(144))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L10
	} else {
		goto L46
	}
L33:
	;
	v157 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))) = uint8(v157)
	goto L32
L34:
	;
	v126 = v7 + int32(688)
	v127 = v115
	v129 = v109
	goto L35
L35:
	;
	if v127 == v126 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v152 = v133
	goto L33
L37:
	;
	v152 = v126
	goto L33
L38:
	;
	goto L39
L39:
	;
	v133 = v127
	v135 = v129
	goto L41
L40:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = v147 + int32(4)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	if v151 != 0 {
		v127 = v133
		v129 = v151
		goto L35
	} else {
		goto L45
	}
L41:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v138)
	if v138 == int32(0) {
		goto L40
	} else {
		goto L43
	}
L42:
	;
	v152 = v126
	goto L33
L43:
	;
	v142 = int32(1)
	v145 = v133 + v142
	if v145 != v126 {
		v133 = v145
		v135 = v135 + v142
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	goto L36
L46:
	;
	goto L1
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 52, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 4))) = v7 + int32(176)
	F_my_error(m, int32(1024), int32(64), v7+int32(48))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L10
	} else {
		goto L61
	}
L48:
	;
	v216 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))) = uint8(v216)
	goto L47
L49:
	;
	v185 = v7 + int32(688)
	v186 = v174
	v188 = v168
	goto L50
L50:
	;
	if v186 == v185 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v211 = v192
	goto L48
L52:
	;
	v211 = v185
	goto L48
L53:
	;
	goto L54
L54:
	;
	v192 = v186
	v194 = v188
	goto L56
L55:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 12, 4))) = v206 + int32(4)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	if v210 != 0 {
		v186 = v192
		v188 = v210
		goto L50
	} else {
		goto L60
	}
L56:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))) = uint8(v197)
	if v197 == int32(0) {
		goto L55
	} else {
		goto L58
	}
L57:
	;
	v211 = v185
	goto L48
L58:
	;
	v201 = int32(1)
	v204 = v192 + v201
	if v204 != v185 {
		v192 = v204
		v194 = v194 + v201
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	goto L51
L61:
	;
	goto L1
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = v7 + int32(176)
	F_my_error(m, int32(1707), int32(64), v7+int32(80))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L10
	} else {
		goto L76
	}
L63:
	;
	v278 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 1))) = uint8(v278)
	goto L62
L64:
	;
	v247 = v7 + int32(688)
	v248 = v236
	v250 = v228
	goto L65
L65:
	;
	if v248 == v247 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v273 = v254
	goto L63
L67:
	;
	v273 = v247
	goto L63
L68:
	;
	goto L69
L69:
	;
	v254 = v248
	v256 = v250
	goto L71
L70:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4))) = v268 + int32(4)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4)))
	if v272 != 0 {
		v248 = v254
		v250 = v272
		goto L65
	} else {
		goto L75
	}
L71:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))) = uint8(v259)
	if v259 == int32(0) {
		goto L70
	} else {
		goto L73
	}
L72:
	;
	v273 = v247
	goto L63
L73:
	;
	v263 = int32(1)
	v266 = v254 + v263
	if v266 != v247 {
		v254 = v266
		v256 = v256 + v263
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	goto L66
L76:
	;
	goto L1
}

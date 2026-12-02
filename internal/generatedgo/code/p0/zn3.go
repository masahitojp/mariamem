package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN3LEX11uncacheableEh(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 4))) = v5 & int32(-2049)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v50 != 0 {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	if v12 == int32(0) {
		v39 = v9
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 40, 1))))
	v44 = v42 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 40, 1))) = uint8(v44)
	goto L1
L4:
	;
	v16 = l0 + int32(120)
	if v12 == v16 {
		v39 = v9
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v19 = v9
	v20 = v12
	goto L6
L6:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 1))))
	v23 = int32(4)
	v24 = v22 | v23
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 1))) = uint8(v24)
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 1))))
	v28 = v26 | v23
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 1))) = uint8(v28)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	goto L8
L7:
	;
	v39 = v31
	goto L3
L8:
	;
	if v31 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	if v34 == int32(0) {
		v39 = v31
		goto L3
	} else {
		goto L10
	}
L10:
	;
	if v34 != v16 {
		v19 = v31
		v20 = v34
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 1))))
	v53 = v51 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 1))) = uint8(v53)
	goto L14
L13:
	;
	goto L14
L14:
	;
	return
}
func F__ZN3THD4initEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int64
	_ = v153
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int64
	_ = v165
	var v170 int32
	_ = v170
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int64
	_ = v340
	var v341 int64
	_ = v341
	var v348 int64
	_ = v348
	var v351 int64
	_ = v351
	var v353 int64
	_ = v353
	var v355 int64
	_ = v355
	var v359 int32
	_ = v359
	var v362 int64
	_ = v362
	var v368, v368__h uint64
	_, _ = v368, v368__h
	var v392 int64
	_ = v392
	var v397 int32
	_ = v397
	var v398 int64
	_ = v398
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v416 int64
	_ = v416
	var v419 int32
	_ = v419
	var v420 int64
	_ = v420
	var v422 int64
	_ = v422
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v449 float64
	_ = v449
	var v457 int64
	_ = v457
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v474 int32
	_ = v474
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = v2
	v15 = F___pthread_mutex_lock(m, int32(27404240))
	mBase = m.M
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2476, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2476, 4))) = v2
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2472, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2468, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2468, 8))) = int64(0)
	v24 = l0 + int32(1800)
	F__ZL17cleanup_variablesP16system_variables(m, v24)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4)))
		F_my_free(m, v27)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return
		} else {
			base.MemoryCopy(m, v24, int32(27400680), int32(848))
			F__ZN8Sql_pathaSERKS_(m, l0+int32(2648), int32(27401528))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1812, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1800, 8))) = int64(0)
				v43 = F___pthread_mutex_lock(m, int32(27476036))
				mBase = m.M
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401348, 0, 4)))
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 1))))
				if v46&int32(14) != 0 {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
					if v49 != 0 {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4))) = v50 + int32(1)
					} else {
					}
					v55 = v45
				} else {
					v55 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2468, 4))) = v55
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401352, 0, 4)))
				if v58 != 0 {
					v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 24, 1))))
					if v59&int32(14) == int32(0) {
						v72 = int32(0)
					} else {
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
						if v65 == int32(0) {
							v72 = v58
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 4))) = v68 + int32(1)
							v72 = v58
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2472, 4))) = v72
				} else {
				}
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401356, 0, 4)))
				if v76 != 0 {
					v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 24, 1))))
					if v77&int32(14) == int32(0) {
						v90 = int32(0)
					} else {
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4)))
						if v83 == int32(0) {
							v90 = v76
						} else {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 28, 4))) = v86 + int32(1)
							v90 = v76
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2476, 4))) = v90
				} else {
				}
				if v20 == int32(0) {
				} else {
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
					if v95 == int32(0) {
					} else {
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
						v100 = v98 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4))) = v100
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
						if v102 != int32(2) {
						} else {
							if v100 != 0 {
							} else {
								v106 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27477040, 0, 1))) = uint8(v106)
							}
						}
					}
				}
				if v19 == int32(0) {
				} else {
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
					if v111 == int32(0) {
					} else {
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
						v116 = v114 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4))) = v116
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
						if v118 != int32(2) {
						} else {
							if v116 != 0 {
							} else {
								v122 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27477040, 0, 1))) = uint8(v122)
							}
						}
					}
				}
				if v16 == int32(0) {
				} else {
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
					if v127 == int32(0) {
					} else {
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
						v132 = v130 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v132
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
						if v134 != int32(2) {
						} else {
							if v132 != 0 {
							} else {
								v138 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27477040, 0, 1))) = uint8(v138)
							}
						}
					}
				}
				v142 = F___pthread_mutex_unlock(m, int32(27476036))
				mBase = m.M
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412560, 0, 4)))
				v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401384, 0, 4)))
				v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401388, 0, 4)))
				v150 = F_my_strndup(m, v146, v148, int32(65552))
				mBase = m.M
				v151 = m.ExcPending
				if v151 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2504, 4))) = v150
					v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10312, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8))) = v153
					v156 = F___pthread_mutex_unlock(m, int32(27404240))
					mBase = m.M
					v157 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7424, 8))) = v157
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 4)))
					v163 = int32(base.Ui32(v159)>>(uint(int32(7))%32)) & int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v163
					v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
					if v165&int64(1048580) != v157 {
						v170 = base.I32_wrap_i64(v165)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v163 | (int32(base.Ui32(v170)>>(uint(int32(11))%32))&int32(512) | v170<<(uint(int32(13))%32)&int32(32768))
					} else {
					}
					v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
					v184 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 28, 1))) = uint8(v184)
					v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 12, 1))) = uint8(v184)
					v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 32, 4))) = v184
					v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 16, 4))) = v184
					v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395780, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10344, 4))) = v196
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10356, 4))) = v198
					v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2445, 1))))
					if v202 != 0 {
						v203 = int32(11)
					} else {
						v203 = int32(13)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7528, 4))) = v203
					v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2444, 1))))
					v206 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))) = uint8(base.B2i32(v205 != v206))
					v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
					v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
					v214 = v10 + int32(12)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = v206
					if v210 == v212 {
						v240 = v206
					} else {
						if v212 == int32(0) {
							v240 = v206
						} else {
							if v212 == int32(18519724) {
								v240 = v206
							} else {
								v223 = int32(16)
								v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+v223)), 0, 4)))
								v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+v223)), 0, 4)))
								if v225 == v228 {
									v240 = v206
								} else {
									if v210 == int32(18519724) {
										v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 84, 4)))
										v233 = base.I32_rem_u_s(v206, v232)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = v233
										if v233 == int32(0) {
											v240 = v206
										} else {
											v240 = int32(1)
										}
									} else {
										v240 = int32(1)
									}
								}
							}
						}
					}
					v242 = v240 ^ int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10456, 1))) = uint8(v242)
					v244 = int32(0)
					v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
					v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4)))
					v248 = v10 + int32(12)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = v244
					if v245 == v246 {
						v274 = v244
					} else {
						if v246 == int32(0) {
							v274 = v244
						} else {
							if v246 == int32(18519724) {
								v274 = v244
							} else {
								v257 = int32(16)
								v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v257)), 0, 4)))
								v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v257)), 0, 4)))
								if v259 == v262 {
									v274 = v244
								} else {
									if v245 == int32(18519724) {
										v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 84, 4)))
										v267 = base.I32_rem_u_s(v244, v266)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = v267
										if v267 == int32(0) {
											v274 = v244
										} else {
											v274 = int32(1)
										}
									} else {
										v274 = int32(1)
									}
								}
							}
						}
					}
					v276 = v274 ^ int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10457, 1))) = uint8(v276)
					v278 = int32(0)
					v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
					v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2480, 4)))
					v282 = v10 + int32(12)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v278
					if v279 == v280 {
						v308 = v278
					} else {
						if v280 == int32(0) {
							v308 = v278
						} else {
							if v280 == int32(18519724) {
								v308 = v278
							} else {
								v291 = int32(16)
								v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+v291)), 0, 4)))
								v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v291)), 0, 4)))
								if v293 == v296 {
									v308 = v278
								} else {
									if v279 == int32(18519724) {
										v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 84, 4)))
										v301 = base.I32_rem_u_s(v278, v300)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v301
										if v301 == int32(0) {
											v308 = v278
										} else {
											v308 = int32(1)
										}
									} else {
										v308 = int32(1)
									}
								}
							}
						}
					}
					v310 = v308 ^ int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10458, 1))) = uint8(v310)
					v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
					if v312 == int32(0) {
						v315 = int32(2)
						v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
						if v317 == v315 {
							v320 = v315
						} else {
							v320 = int32(1)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9620, 4))) = v320
					} else {
					}
					v322 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9616, 4))) = v322
					base.MemoryFill(m, l0+int32(2784), v322, int32(1112))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3888, 4))) = int32(1)
					v334 = m.G0
					v335 = int32(16)
					v336 = v334 - v335
					m.G0 = v336
					v339 = F___clock_gettime(m, v322, v336)
					mBase = m.M
					v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 8)))
					v341 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4))))
					m.G0 = v336 + v335
					v348 = base.I64_div_u_s(v341, int64(1000))
					v351 = base.I64_div_u_s(v340*int64(1000000)+v348, int64(1000000))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3936, 8))) = v351
					v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3912, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3896, 8))) = v353
					v355 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3920, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3904, 8))) = v355
					v359 = int32(0)
					base.MemoryFill(m, l0+int32(3944), v359, int32(1160))
					v362 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10528, 8))) = v362
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10248, 8))) = v362
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7544, 1))) = uint8(v359)
					v368, v368__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(16360), v368, v368__h)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9992, 8))) = v362
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9984, 1))) = uint8(v359)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v359
					base.Simd_p_v128_store(m, l0, int32(10000), v368, v368__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10016, 1))) = uint8(v359)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10352, 4))) = int32(5)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16536, 8))) = v362
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4))) = v359
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10508, 8))) = v362
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10504, 4))) = v359
					v392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
					v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2453, 1))))
					if v397 != 0 {
						v398 = int64(262144)
					} else {
						v398 = v362
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v392&int64(-262145) | v398
					v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395656, 0, 1))))
					v403 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7540, 1))) = uint8(base.B2i32(v402 != v403))
					v409 = m.G0
					v411 = v409 - int32(16)
					m.G0 = v411
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 8, 8))) = int64(0)
					v416 = int64(1000000000)
					v419 = F___wasi_clock_time_get(m, v403, v416, v411+int32(8))
					mBase = m.M
					v420 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 8, 8)))
					v422 = base.I64_div_u_s(v420, v416)
					m.G0 = v411 + int32(16)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10496, 8))) = v422
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10488, 8))) = v422
					v430 = l0 + int32(1776)
					v431 = int32(27405200)
					v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405200, 4, 4)))
					v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405200, 0, 4)))
					v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405200, 8, 4)))
					v441 = base.I32_rem_u_s(v435+v436*int32(3), v440)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405200, 0, 4))) = v441
					v446 = base.I32_rem_u_s(v441+v435+int32(33), v440)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405200, 4, 4))) = v446
					v449 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27405200, 16, 8)))
					v457 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27395968), int32(0), 8)))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 16, 8))) = int64(4742290407612743680)
					v461 = int32(1073741823)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 8, 4))) = v461
					v464 = base.I32_rem_u_s(base.I32_wrap_i64(v457), v461)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 4, 4))) = v464
					v467 = base.I32_rem_u_s(base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v441), v449), float64(4.294967295e+09)))+l0, v461)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 4))) = v467
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(10624))), 0, 4))) = l0 + int32(5244)
					v474 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16548, 4))) = v474
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10640, 4))) = v474
					m.G0 = v10 + int32(16)
					return
				}
			}
		}
	}
}

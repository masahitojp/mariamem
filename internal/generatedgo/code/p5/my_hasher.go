package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_hasher_crc32c_hash_byte(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v38 int64
	_ = v38
	var v45 int64
	_ = v45
	var v48 int64
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v73 int32
	_ = v73
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v78 int64
	_ = v78
	var v83 int64
	_ = v83
	var v90 int64
	_ = v90
	var v91 int64
	_ = v91
	var v96 int64
	_ = v96
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v109 int64
	_ = v109
	var v116 int64
	_ = v116
	var v117 int64
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v329 int64
	_ = v329
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v341 int64
	_ = v341
	var v342 int32
	_ = v342
	var v344 int64
	_ = v344
	var v351 int64
	_ = v351
	var v354 int64
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v362 int64
	_ = v362
	var v368 int32
	_ = v368
	var v371 int64
	_ = v371
	var v374 int64
	_ = v374
	var v375 int64
	_ = v375
	var v379 int32
	_ = v379
	var v381 int64
	_ = v381
	var v382 int64
	_ = v382
	var v384 int64
	_ = v384
	var v389 int64
	_ = v389
	var v396 int64
	_ = v396
	var v397 int64
	_ = v397
	var v402 int64
	_ = v402
	var v409 int64
	_ = v409
	var v410 int64
	_ = v410
	var v415 int64
	_ = v415
	var v422 int64
	_ = v422
	var v423 int64
	_ = v423
	var v425 int32
	_ = v425
	var v430 int64
	_ = v430
	v2 = l1
	v4 = m.G0
	v5 = int32(16)
	v6 = v4 - v5
	m.G0 = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))) = uint8(v2)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = v6 + int32(15)
	v18 = base.I64_extend_i32_u(v9 ^ int32(-1))
	v19 = v6 + v5
	v23 = (v6 + int32(30)) & int32(-16)
	if base.Ui32(v19) < base.Ui32(v23) {
		v123 = v11
		v124 = v18
	} else {
		if v11 == v23 {
			v123 = v11
			v124 = v18
		} else {
			v26 = int32(0)
			v29 = (v26 - v11) & int32(3)
			if v29 == v26 {
				v53 = v11
				v56 = v18
			} else {
				v32 = v11
				v35 = v18
				v36 = v29
				for {
					v38 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
					v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v38^v35&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
					v48 = v45 ^ int64(base.Ui64(v35)>>(uint(int64(8))%64))
					v49 = int32(1)
					v50 = v32 + v49
					v52 = v36 - v49
					if v52 != 0 {
						v32 = v50
						v35 = v48
						v36 = v52
						continue
					} else {
						break
					}
					break
				}
				v53 = v50
				v56 = v48
			}
			if base.Ui32(int32(-4)) < base.Ui32(v11-v23) {
				v123 = v23
				v124 = v56
			} else {
				v62 = v53
				v65 = v56
				for {
					v68 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
					v69 = int64(255)
					v73 = int32(2)
					v75 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v68^v65&v69)<<(uint(v73)%32))), 16320896, 4))))
					v76 = int64(8)
					v78 = v75 ^ int64(base.Ui64(v65)>>(uint(v76)%64))
					v83 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(1))), 0, 1))))
					v90 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v83^v78&v69)<<(uint(v73)%32))), 16320896, 4))))
					v91 = int64(base.Ui64(v78)>>(uint(v76)%64)) ^ v90
					v96 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v73)), 0, 1))))
					v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v96^v91&v69)<<(uint(v73)%32))), 16320896, 4))))
					v104 = int64(base.Ui64(v91)>>(uint(v76)%64)) ^ v103
					v109 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(3))), 0, 1))))
					v116 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v109^v104&v69)<<(uint(v73)%32))), 16320896, 4))))
					v117 = int64(base.Ui64(v104)>>(uint(v76)%64)) ^ v116
					v119 = v62 + int32(4)
					if v119 != v23 {
						v62 = v119
						v65 = v117
						continue
					} else {
						break
					}
					break
				}
				v123 = v23
				v124 = v117
			}
		}
	}
	v127 = v19 - v123
	if int32(16) <= v127 {
		v132 = base.I32_wrap_i64(v124)
		v134 = v123
		v136 = v19 - v123
		for {
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(12))), 0, 4)))
			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(8))), 0, 4)))
			v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(4))), 0, 4)))
			v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
			v148 = v147 ^ v132
			v149 = int32(6)
			v151 = int32(1020)
			v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v148)>>(uint(v149)%32))&v151)), 16322944, 4)))
			v154 = int32(255)
			v156 = int32(2)
			v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148&v154<<(uint(v156)%32))), 16321920, 4)))
			v160 = int32(14)
			v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v148)>>(uint(v160)%32))&v151)), 16323968, 4)))
			v166 = int32(22)
			v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v148)>>(uint(v166)%32))&v151)), 16320896, 4)))
			v172 = v146 ^ (v153 ^ v158 ^ v164 ^ v170)
			v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v172)>>(uint(v149)%32))&v151)), 16322944, 4)))
			v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172&v154<<(uint(v156)%32))), 16321920, 4)))
			v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v172)>>(uint(v160)%32))&v151)), 16323968, 4)))
			v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v172)>>(uint(v166)%32))&v151)), 16320896, 4)))
			v196 = v143 ^ (v177 ^ v182 ^ v188 ^ v194)
			v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v196)>>(uint(v149)%32))&v151)), 16322944, 4)))
			v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196&v154<<(uint(v156)%32))), 16321920, 4)))
			v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v196)>>(uint(v160)%32))&v151)), 16323968, 4)))
			v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v196)>>(uint(v166)%32))&v151)), 16320896, 4)))
			v220 = v140 ^ (v201 ^ v206 ^ v212 ^ v218)
			v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v220)>>(uint(v149)%32))&v151)), 16322944, 4)))
			v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220&v154<<(uint(v156)%32))), 16321920, 4)))
			v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v220)>>(uint(v160)%32))&v151)), 16323968, 4)))
			v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v220)>>(uint(v166)%32))&v151)), 16320896, 4)))
			v243 = v225 ^ v230 ^ v236 ^ v242
			v244 = int32(16)
			v245 = v134 + v244
			v247 = v136 - v244
			if int32(15) < v247 {
				v132 = v243
				v134 = v245
				v136 = v247
				continue
			} else {
				break
			}
			break
		}
		v253 = v245
		v254 = base.I64_extend_i32_u(v243)
		v255 = v247
	} else {
		v253 = v123
		v254 = v124
		v255 = v127
	}
	if int32(8) <= v255 {
		v261 = base.I32_wrap_i64(v254)
		v263 = v253
		v265 = v19 - v253
		for {
			v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263+int32(4))), 0, 4)))
			v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
			v271 = v270 ^ v261
			v272 = int32(6)
			v274 = int32(1020)
			v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v271)>>(uint(v272)%32))&v274)), 16322944, 4)))
			v277 = int32(255)
			v279 = int32(2)
			v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271&v277<<(uint(v279)%32))), 16321920, 4)))
			v283 = int32(14)
			v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v271)>>(uint(v283)%32))&v274)), 16323968, 4)))
			v289 = int32(22)
			v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v271)>>(uint(v289)%32))&v274)), 16320896, 4)))
			v295 = v269 ^ (v276 ^ v281 ^ v287 ^ v293)
			v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v295)>>(uint(v272)%32))&v274)), 16322944, 4)))
			v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295&v277<<(uint(v279)%32))), 16321920, 4)))
			v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v295)>>(uint(v283)%32))&v274)), 16323968, 4)))
			v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v295)>>(uint(v289)%32))&v274)), 16320896, 4)))
			v318 = v300 ^ v305 ^ v311 ^ v317
			v319 = int32(8)
			v320 = v263 + v319
			v322 = v265 - v319
			if int32(7) < v322 {
				v261 = v318
				v263 = v320
				v265 = v322
				continue
			} else {
				break
			}
			break
		}
		v328 = v320
		v329 = base.I64_extend_i32_u(v318)
	} else {
		v328 = v253
		v329 = v254
	}
	if v328 == v19 {
		v430 = v329
	} else {
		v335 = (v19 - v328) & int32(3)
		if v335 == int32(0) {
			v359 = v328
			v362 = v329
		} else {
			v338 = v328
			v341 = v329
			v342 = v335
			for {
				v344 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
				v351 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v344^v341&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
				v354 = v351 ^ int64(base.Ui64(v341)>>(uint(int64(8))%64))
				v355 = int32(1)
				v356 = v338 + v355
				v358 = v342 - v355
				if v358 != 0 {
					v338 = v356
					v341 = v354
					v342 = v358
					continue
				} else {
					break
				}
				break
			}
			v359 = v356
			v362 = v354
		}
		if base.Ui32(int32(-4)) < base.Ui32(v328-v19) {
			v430 = v362
		} else {
			v368 = v359
			v371 = v362
			for {
				v374 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 1))))
				v375 = int64(255)
				v379 = int32(2)
				v381 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v374^v371&v375)<<(uint(v379)%32))), 16320896, 4))))
				v382 = int64(8)
				v384 = v381 ^ int64(base.Ui64(v371)>>(uint(v382)%64))
				v389 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368+int32(1))), 0, 1))))
				v396 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v389^v384&v375)<<(uint(v379)%32))), 16320896, 4))))
				v397 = int64(base.Ui64(v384)>>(uint(v382)%64)) ^ v396
				v402 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368+v379)), 0, 1))))
				v409 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v402^v397&v375)<<(uint(v379)%32))), 16320896, 4))))
				v410 = int64(base.Ui64(v397)>>(uint(v382)%64)) ^ v409
				v415 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368+int32(3))), 0, 1))))
				v422 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v415^v410&v375)<<(uint(v379)%32))), 16320896, 4))))
				v423 = int64(base.Ui64(v410)>>(uint(v382)%64)) ^ v422
				v425 = v368 + int32(4)
				if v425 != v19 {
					v368 = v425
					v371 = v423
					continue
				} else {
					break
				}
				break
			}
			v430 = v423
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(base.I32_wrap_i64(v430) ^ int32(-1))
	m.G0 = v6 + int32(16)
	return
}
func F_my_hasher_xxh32(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(11801)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(11796)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(11802)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(11803)
	v15 = F___wrap_malloc(m, int32(48))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v15
		return
	}
}
func F_my_hasher_xxh32_hash_byte(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v18 int32
	_ = v18
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	v2 = l1
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v2)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v13 == int32(0) {
		v16 = int32(0)
		v17, v17__h = base.Simd_p_v128_load32_splat(m, l0, v16)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v19, v19__h = 0x0, 0x0
		base.Simd_p_fx770(m, v18, v19, v19__h, v17, v17__h, 0x85ebca7724234428, 0x61c8864f00000000)
		v32 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v32)
	} else {
	}
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v38 = v10 + int32(15)
	if v38 == int32(0) {
	} else {
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
		v42 = int32(1)
		v43 = v41 + v42
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v43
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v45 | base.B2i32(base.Ui32(int32(15)) < base.Ui32(v43|v42))
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4)))
		v54 = int32(16) - v53
		if base.Ui32(v42) < base.Ui32(v54) {
			v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v53+int32(24))), 0, 1))) = uint8(v60)
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4))) = v62 + int32(1)
		} else {
			v67 = v10 + int32(16)
			if v53 != 0 {
				if v54 != 0 {
					base.MemoryCopy(m, v36+int32(24)+v53, v38, v54)
				} else {
				}
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4)))
				v74 = int32(-2048144777)
				v77 = int32(13)
				v79 = int32(-1640531535)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = base.I32_rotl(v72+v73*v74, v77) * v79
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4)))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = base.I32_rotl(v83+v84*v74, v77) * v79
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4))) = base.I32_rotl(v93+v94*v74, v77) * v79
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4))) = int32(0)
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4))) = base.I32_rotl(v105+v106*v74, v77) * v79
				v119 = v38 - v82 + int32(16)
			} else {
				v119 = v38
			}
			v120 = v67 - v119
			if base.Ui32(int32(16)) <= base.Ui32(v120) {
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
				v128 = v126
				v129 = v119
				for {
					v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
					v135 = int32(-2048144777)
					v138 = int32(13)
					v140 = int32(-1640531535)
					v141 = base.I32_rotl(v134*v135+v128, v138) * v140
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = v141
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(4))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = base.I32_rotl(v143+v146*v135, v138) * v140
					v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(8))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4))) = base.I32_rotl(v155+v158*v135, v138) * v140
					v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
					v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(12))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4))) = base.I32_rotl(v167+v170*v135, v138) * v140
					v180 = v129 + int32(16)
					if base.Ui32(v180) < base.Ui32(v120+v119-int32(15)) {
						v128 = v141
						v129 = v180
						continue
					} else {
						break
					}
					break
				}
				v184 = v180
			} else {
				v184 = v119
			}
			if base.Ui32(v67) <= base.Ui32(v184) {
			} else {
				v190 = v67 - v184
				if v190 != 0 {
					base.MemoryCopy(m, v36+int32(24), v184, v190)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4))) = v190
			}
		}
	}
	m.G0 = v10 + int32(16)
	return
}

package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_CreateRSAEncodedSig(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v21 int32
	_ = v21
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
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
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v86 int32
	_ = v86
	var v98 int32
	_ = v98
	var v110 int32
	_ = v110
	var v122 int32
	_ = v122
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v138 int32
	_ = v138
	var v139, v139__h uint64
	_, _ = v139, v139__h
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v145, v145__h uint64
	_, _ = v145, v145__h
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v183 int32
	_ = v183
	var v191, v191__h uint64
	_, _ = v191, v191__h
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v200, v200__h uint64
	_, _ = v200, v200__h
	var v201 int32
	_ = v201
	var v207, v207__h uint64
	_, _ = v207, v207__h
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223, v223__h uint64
	_, _ = v223, v223__h
	var v226 int32
	_ = v226
	var v227, v227__h uint64
	_, _ = v227, v227__h
	var v230 int32
	_ = v230
	var v231, v231__h uint64
	_, _ = v231, v231__h
	var v234, v234__h uint64
	_, _ = v234, v234__h
	var v237, v237__h uint64
	_, _ = v237, v237__h
	var v240, v240__h uint64
	_, _ = v240, v240__h
	var v243, v243__h uint64
	_, _ = v243, v243__h
	var v249, v249__h uint64
	_, _ = v249, v249__h
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v282 int32
	_ = v282
	var v292 int32
	_ = v292
	var v295, v295__h uint64
	_, _ = v295, v295__h
	var v298, v298__h uint64
	_, _ = v298, v298__h
	var v301, v301__h uint64
	_, _ = v301, v301__h
	var v304, v304__h uint64
	_, _ = v304, v304__h
	var v307, v307__h uint64
	_, _ = v307, v307__h
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323, v323__h uint64
	_, _ = v323, v323__h
	var v326 int32
	_ = v326
	var v327, v327__h uint64
	_, _ = v327, v327__h
	var v330 int32
	_ = v330
	var v331, v331__h uint64
	_, _ = v331, v331__h
	var v334 int32
	_ = v334
	var v335, v335__h uint64
	_, _ = v335, v335__h
	var v338, v338__h uint64
	_, _ = v338, v338__h
	var v341, v341__h uint64
	_, _ = v341, v341__h
	var v344, v344__h uint64
	_, _ = v344, v344__h
	var v347, v347__h uint64
	_, _ = v347, v347__h
	var v353, v353__h uint64
	_, _ = v353, v353__h
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	v7 = m.G0
	v9 = v7 - int32(224)
	m.G0 = v9
	switch l4 - int32(4) {
	case 0:
		if v9 == int32(0) {
			v27 = int32(-173)
		} else {
			v17, v17__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
			base.Simd_p_v128_store(m, v9, int32(16), v17, v17__h)
			v20, v20__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
			v21 = int32(0)
			base.Simd_p_v128_store(m, v9, v21, v20, v20__h)
			v23, v23__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v9, int32(96), v23, v23__h)
			v27 = v21
		}
		if v27 != 0 {
			v395 = v27
		} else {
			v28 = F_wc_Sha256Update(m, v9, l1, l2)
			mBase = m.M
			if v28 == int32(0) {
				v32 = int32(-173)
				if v9 == int32(0) {
					v153 = v32
				} else {
					if l0 == int32(0) {
						v153 = v32
					} else {
						v37 = F_Sha256Final(m, v9)
						mBase = m.M
						if v37 != 0 {
							v153 = v37
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
							v39 = int32(16)
							v42 = int32(-16711936)
							v44 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(base.Ui32((v38^base.I32_rotr(v38, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v38, v44)
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(base.Ui32((v50^base.I32_rotr(v50, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v50, v44)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = int32(base.Ui32((v62^base.I32_rotr(v62, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v62, v44)
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = int32(base.Ui32((v74^base.I32_rotr(v74, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v74, v44)
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(base.Ui32((v86^base.I32_rotr(v86, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v86, v44)
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(base.Ui32((v98^base.I32_rotr(v98, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v98, v44)
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(base.Ui32((v110^base.I32_rotr(v110, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v110, v44)
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(base.Ui32((v122^base.I32_rotr(v122, v39))&v42)>>(uint(v44)%32)) ^ base.I32_rotr(v122, v44)
							v138 = int32(0)
							v142, v142__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
							v145, v145__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
							base.Simd_p_fx59(m, v9, l0, v142, v142__h, v145, v145__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4))) = v138
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 8))) = int64(0)
							v153 = v138
						}
					}
				}
				v154 = v153
			} else {
				v154 = v28
			}
			if v9 != 0 {
				v157 = base.AtomicFence(m)
				v159 = v9 & int32(3)
				if v159 == int32(0) {
					base.MemoryFill(m, v9, int32(0), int32(112))
				} else {
					v166 = int32(4) - v159
					if v166 != 0 {
						base.MemoryFill(m, v9, int32(0), v166)
					} else {
					}
					v169 = v9 + v166
					v170 = int32(0)
					base.MemoryFill(m, v169, v170, int32(108))
					if v159 == v170 {
					} else {
						if v159 == int32(0) {
						} else {
							base.MemoryFill(m, v169+int32(108), int32(0), v159)
						}
					}
				}
				v183 = base.AtomicFence(m)
			} else {
			}
			v391 = v154
			v392 = int32(32)
			if v391 != 0 {
				v393 = v391
			} else {
				v393 = v392
			}
			v395 = v393
		}
	case 1:
		if v9 == int32(0) {
			v211 = int32(-173)
		} else {
			v191, v191__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
			base.Simd_p_v128_store(m, v9, int32(48), v191, v191__h)
			v194, v194__h = 0x67332667ffc00b31, 0x8eb44a8768581511
			base.Simd_p_v128_store(m, v9, int32(32), v194, v194__h)
			v197, v197__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
			base.Simd_p_v128_store(m, v9, int32(16), v197, v197__h)
			v200, v200__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
			v201 = int32(0)
			base.Simd_p_v128_store(m, v9, v201, v200, v200__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 4))) = v201
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 216, 4))) = v201
			v207, v207__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v9, int32(200), v207, v207__h)
			v211 = v201
		}
		if v211 != 0 {
			v395 = v211
		} else {
			v212 = F_wc_Sha512Update(m, v9, l1, l2)
			mBase = m.M
			if v212 == int32(0) {
				v216 = int32(-173)
				if v9 == int32(0) {
					v252 = v216
				} else {
					if l0 == int32(0) {
						v252 = v216
					} else {
						v221 = F_Sha512Final(m, v9)
						mBase = m.M
						if v221 != 0 {
							v252 = v221
						} else {
							v222 = int32(32)
							v226 = int32(16)
							v230 = int32(0)
							v234, v234__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
							v237, v237__h = 0x67332667ffc00b31, 0x8eb44a8768581511
							v240, v240__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
							v243, v243__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
							base.Simd_p_fx290(m, v9, l0, v234, v234__h, v237, v237__h, v240, v240__h, v243, v243__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 4))) = v230
							v249, v249__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v9, int32(200), v249, v249__h)
							v252 = v230
						}
					}
				}
				v253 = v252
			} else {
				v253 = v212
			}
			if v9 != 0 {
				v256 = base.AtomicFence(m)
				v258 = v9 & int32(3)
				if v258 == int32(0) {
					base.MemoryFill(m, v9, int32(0), int32(224))
				} else {
					v265 = int32(4) - v258
					if v265 != 0 {
						base.MemoryFill(m, v9, int32(0), v265)
					} else {
					}
					v268 = v9 + v265
					v269 = int32(0)
					base.MemoryFill(m, v268, v269, int32(220))
					if v258 == v269 {
					} else {
						if v258 == int32(0) {
						} else {
							base.MemoryFill(m, v268+int32(220), int32(0), v258)
						}
					}
				}
				v282 = base.AtomicFence(m)
			} else {
			}
			v391 = v253
			v392 = int32(48)
			if v391 != 0 {
				v393 = v391
			} else {
				v393 = v392
			}
			v395 = v393
		}
	case 2:
		if v9 == int32(0) {
			v311 = int32(-173)
		} else {
			v292 = int32(0)
			base.MemoryFill(m, v9-int32(-64), v292, int32(160))
			v295, v295__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
			base.Simd_p_v128_store(m, v9, int32(48), v295, v295__h)
			v298, v298__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
			base.Simd_p_v128_store(m, v9, int32(32), v298, v298__h)
			v301, v301__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
			base.Simd_p_v128_store(m, v9, int32(16), v301, v301__h)
			v304, v304__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
			base.Simd_p_v128_store(m, v9, v292, v304, v304__h)
			v307, v307__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v9, int32(200), v307, v307__h)
			v311 = v292
		}
		if v311 != 0 {
			v395 = v311
		} else {
			v312 = F_wc_Sha512Update(m, v9, l1, l2)
			mBase = m.M
			if v312 == int32(0) {
				v316 = int32(-173)
				if v9 == int32(0) {
					v356 = v316
				} else {
					if l0 == int32(0) {
						v356 = v316
					} else {
						v321 = F_Sha512Final(m, v9)
						mBase = m.M
						if v321 != 0 {
							v356 = v321
						} else {
							v322 = int32(48)
							v326 = int32(32)
							v330 = int32(16)
							v334 = int32(0)
							v338, v338__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
							v341, v341__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
							v344, v344__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
							v347, v347__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
							base.Simd_p_fx122(m, v9, l0, v338, v338__h, v341, v341__h, v344, v344__h, v347, v347__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 192, 4))) = v334
							v353, v353__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v9, int32(200), v353, v353__h)
							v356 = v334
						}
					}
				}
				v357 = v356
			} else {
				v357 = v312
			}
			if v9 != 0 {
				v360 = base.AtomicFence(m)
				v362 = v9 & int32(3)
				if v362 == int32(0) {
					base.MemoryFill(m, v9, int32(0), int32(224))
				} else {
					v369 = int32(4) - v362
					if v369 != 0 {
						base.MemoryFill(m, v9, int32(0), v369)
					} else {
					}
					v372 = v9 + v369
					v373 = int32(0)
					base.MemoryFill(m, v372, v373, int32(220))
					if v362 == v373 {
					} else {
						if v362 == int32(0) {
						} else {
							base.MemoryFill(m, v372+int32(220), int32(0), v362)
						}
					}
				}
				v386 = base.AtomicFence(m)
			} else {
			}
			v391 = v357
			v392 = int32(64)
			if v391 != 0 {
				v393 = v391
			} else {
				v393 = v392
			}
			v395 = v393
		}
	default:
		v395 = int32(-173)
	}
	m.G0 = v9 + int32(224)
	return v395
}
func F_RsaPrivateDecryptEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var __phi166 int32
	_ = __phi166
	var v171 int32
	_ = v171
	var __phi171 int32
	_ = __phi171
	var v180 int32
	_ = v180
	var __phi180 int32
	_ = __phi180
	var v181 int32
	_ = v181
	var __phi181 int32
	_ = __phi181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v275 int32
	_ = v275
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v431 int32
	_ = v431
	v16 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v16
	v25 = int32(-173)
	if l0 == v16 {
		v431 = v25
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v21 + int32(16)
	return v431
L2:
	;
	if l1 == int32(0) {
		v431 = v25
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v431 = v25
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16492, 4)))
	switch v33 {
	case 0:
		goto L10
	default:
		goto L6
	case 4:
		goto L9
	case 5:
		goto L8
	case 6:
		v316 = int32(-130)
		goto L5
	}
L5:
	;
	v318 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16492, 4))) = v318
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16484, 4)))
	if v320 == v318 {
		goto L74
	} else {
		goto L75
	}
L6:
	;
	v316 = int32(-192)
	goto L5
L7:
	;
	v296 = int32(-108)
	if v294 == v296 {
		v431 = v296
		goto L1
	} else {
		goto L73
	}
L8:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16484, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16496, 4)))
	if l5 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L9:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16484, 4)))
	v63 = F_wc_RsaFunction_ex(m, v58, l1, v58, l5+int32(16496), l6, l5, l14, base.B2i32(l8 != int32(1)))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L18
	} else {
		goto L26
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16496, 4))) = l1
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16484, 4)))
	if v35 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v316 = int32(-192)
	goto L5
L12:
	;
	goto L13
L13:
	;
	if l4 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16492, 4))) = int32(4)
	goto L9
L15:
	;
	v39 = F_wolfSSL_Malloc(m, l1)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16484, 4))) = l2
	v52 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16504, 1))) = uint8(v52)
	goto L14
L18:
	;
	return int32(0)
L19:
	;
	v43 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16504, 1))) = uint8(v43)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16484, 4))) = v39
	if v39 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v316 = int32(-125)
	goto L5
L21:
	;
	goto L22
L22:
	;
	if l1 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	base.MemoryCopy(m, v39, l0, l1)
	goto L25
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16496, 4))) = l1
	goto L14
L26:
	;
	if base.B2i32(v63 < int32(0))&base.B2i32(v63 != int32(-108)) != 0 {
		v294 = v63
		goto L7
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16492, 4))) = int32(5)
	if v63 < int32(0) {
		v294 = v63
		goto L7
	} else {
		goto L28
	}
L28:
	;
	goto L8
L29:
	;
	v138 = F_wc_RsaUnPad_ex(m, v76, v77, v21+int32(12), l7, l8, l9, l10, l11, l12, l13, v137, l5)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L18
	} else {
		goto L50
	}
L30:
	;
	v137 = int32(0)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 2))))
	if v86 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v137 = int32(0)
	goto L29
L34:
	;
	goto L35
L35:
	;
	v99 = v86<<(uint(int32(2))%32) + l5 + int32(4)
	v101 = v86 << (uint(int32(5)) % 32)
	v102 = v86 + int32(1)
	goto L37
L36:
	;
	if base.Ui32(v103) <= base.Ui32(int32(65535)) {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	if v103 != 0 {
		goto L36
	} else {
		goto L39
	}
L38:
	;
	v137 = int32(0)
	goto L29
L39:
	;
	v109 = v102 - int32(1)
	if int32(2) <= v109 {
		v99 = v99 - int32(4)
		v101 = v101 - int32(32)
		v102 = v109
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v137 = v101 - base.I32_clz(v103)
	goto L29
L42:
	;
	goto L43
L43:
	;
	if int32(0) <= v103 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v120 = v103
	v121 = v101
	goto L47
L45:
	;
	v131 = v101
	goto L46
L46:
	;
	v137 = v131
	goto L29
L47:
	;
	v123 = int32(1)
	v124 = v121 - v123
	v126 = v120 << (uint(v123) % 32)
	if int32(0) <= v126 {
		v120 = v126
		v121 = v124
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v131 = v124
	goto L46
L49:
	;
	goto L48
L50:
	;
	if l6 == int32(1) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16492, 4))) = int32(6)
	v294 = v275
	goto L7
L52:
	;
	if l3 < v138 {
		v275 = int32(-131)
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	if v138 < int32(0) {
		v275 = v138
		goto L51
	} else {
		goto L56
	}
L55:
	;
	goto L54
L56:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	if v146 == int32(0) {
		v275 = v138
		goto L51
	} else {
		goto L57
	}
L57:
	;
	if l4 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v234 = int32(31)
	v236 = int32(1)
	v237 = int32(base.Ui32(l3-v138)>>(uint(v234)%32)) - v236
	v238 = int32(-131)
	v240 = v237 & (v138 ^ v238)
	v275 = v240&(int32(base.Ui32(v240^v238-v236)>>(uint(v234)%32))-v236|(int32(base.Ui32(v237)>>(uint(v234)%32))-v236)) ^ v238
	goto L51
L59:
	;
	if l6 == int32(3) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v146
	goto L58
L62:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16496, 4)))
	if v153 == int32(0) {
		goto L58
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	if v138 == int32(0) {
		goto L58
	} else {
		goto L72
	}
L65:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16484, 4)))
	v162 = int32(0)
	__phi166 = v162
	__phi171 = v162
	__phi180 = v146 - v156 + l3 - int32(2)
	__phi181 = v162
	v166 = __phi166
	v171 = __phi171
	v180 = __phi180
	v181 = __phi181
	goto L66
L66:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16484, 4)))
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+v166)), 0, 1))))
	v187 = int32(0)
	v189 = v180 + int32(1)
	if v187 <= v189 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	goto L58
L68:
	;
	v192 = v186
	goto L70
L69:
	;
	v192 = v187
	goto L70
L70:
	;
	v193 = int32(31)
	v196 = v192 | v171&(v189>>(uint(v193)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v181)), 0, 1))) = uint8(v196)
	v205 = int32(1)
	v208 = v166 + v205
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16496, 4)))
	if base.Ui32(v208) < base.Ui32(v209) {
		__phi166 = v208
		__phi171 = v196
		__phi180 = v180 - v205
		__phi181 = v181 + int32(base.Ui32(v166+(v156-v146)|v180^int32(-1))>>(uint(v193)%32))
		v166 = __phi166
		v171 = __phi171
		v180 = __phi180
		v181 = __phi181
		goto L66
	} else {
		goto L71
	}
L71:
	;
	goto L67
L72:
	;
	base.MemoryCopy(m, l2, v146, v138)
	goto L58
L73:
	;
	v316 = v294
	goto L5
L74:
	;
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16504, 1))))
	if v405 != 0 {
		goto L101
	} else {
		goto L102
	}
L75:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16496, 4)))
	if v323 == int32(0) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16488, 4)))
	if v326&int32(-2) != int32(2) {
		goto L74
	} else {
		goto L77
	}
L77:
	;
	v331 = base.AtomicFence(m)
	if v320&int32(3) == int32(0) {
		v379 = v323
		v381 = v320
		goto L78
	} else {
		goto L79
	}
L78:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v379) {
		goto L92
	} else {
		goto L93
	}
L79:
	;
	v336 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))) = uint8(v336)
	v338 = int32(1)
	v339 = v323 - v338
	v341 = v320 + v338
	if v341&int32(3) == v336 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v379 = v339
	v381 = v341
	goto L78
L81:
	;
	goto L82
L82:
	;
	if v339 == int32(0) {
		goto L74
	} else {
		goto L83
	}
L83:
	;
	v348 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 1, 1))) = uint8(v348)
	v350 = int32(2)
	v351 = v323 - v350
	v353 = v320 + v350
	if v353&int32(3) == v348 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v379 = v351
	v381 = v353
	goto L78
L85:
	;
	goto L86
L86:
	;
	if v351 == int32(0) {
		goto L74
	} else {
		goto L87
	}
L87:
	;
	v360 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 2, 1))) = uint8(v360)
	v362 = int32(3)
	v363 = v323 - v362
	v365 = v320 + v362
	if v365&v362 == v360 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v379 = v363
	v381 = v365
	goto L78
L89:
	;
	goto L90
L90:
	;
	if v363 == int32(0) {
		goto L74
	} else {
		goto L91
	}
L91:
	;
	v372 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 3, 1))) = uint8(v372)
	v374 = int32(4)
	v379 = v323 - v374
	v381 = v320 + v374
	goto L78
L92:
	;
	v385 = v379 & int32(-4)
	if v385 != 0 {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	v392 = v379
	v393 = v381
	goto L94
L94:
	;
	if v392 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L95:
	;
	base.MemoryFill(m, v381, int32(0), v385)
	goto L97
L96:
	;
	goto L97
L97:
	;
	v392 = v379 & int32(3)
	v393 = v385 + v381
	goto L94
L98:
	;
	v400 = base.AtomicFence(m)
	goto L74
L99:
	;
	if v392 == int32(0) {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	base.MemoryFill(m, v393, int32(0), v392)
	goto L98
L101:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16484, 4)))
	if v406 != 0 {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	goto L103
L103:
	;
	v412 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16496, 4))) = v412
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16484, 4))) = v412
	v431 = v316
	goto L1
L104:
	;
	F_wolfSSL_Free(m, v406)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L18
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v409 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16504, 1))) = uint8(v409)
	goto L103
L107:
	;
	goto L106
}

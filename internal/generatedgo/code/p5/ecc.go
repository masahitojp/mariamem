package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_CreateECCEncodedSig(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v20 int32
	_ = v20
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v73 int32
	_ = v73
	var v85 int32
	_ = v85
	var v97 int32
	_ = v97
	var v109 int32
	_ = v109
	var v121 int32
	_ = v121
	var v134, v134__h uint64
	_, _ = v134, v134__h
	var v137 int32
	_ = v137
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v182 int32
	_ = v182
	var v190, v190__h uint64
	_, _ = v190, v190__h
	var v193, v193__h uint64
	_, _ = v193, v193__h
	var v196, v196__h uint64
	_, _ = v196, v196__h
	var v199, v199__h uint64
	_, _ = v199, v199__h
	var v200 int32
	_ = v200
	var v206, v206__h uint64
	_, _ = v206, v206__h
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222, v222__h uint64
	_, _ = v222, v222__h
	var v225 int32
	_ = v225
	var v226, v226__h uint64
	_, _ = v226, v226__h
	var v229 int32
	_ = v229
	var v230, v230__h uint64
	_, _ = v230, v230__h
	var v233, v233__h uint64
	_, _ = v233, v233__h
	var v236, v236__h uint64
	_, _ = v236, v236__h
	var v239, v239__h uint64
	_, _ = v239, v239__h
	var v242, v242__h uint64
	_, _ = v242, v242__h
	var v248, v248__h uint64
	_, _ = v248, v248__h
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	var v294, v294__h uint64
	_, _ = v294, v294__h
	var v297, v297__h uint64
	_, _ = v297, v297__h
	var v300, v300__h uint64
	_, _ = v300, v300__h
	var v303, v303__h uint64
	_, _ = v303, v303__h
	var v306, v306__h uint64
	_, _ = v306, v306__h
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322, v322__h uint64
	_, _ = v322, v322__h
	var v325 int32
	_ = v325
	var v326, v326__h uint64
	_, _ = v326, v326__h
	var v329 int32
	_ = v329
	var v330, v330__h uint64
	_, _ = v330, v330__h
	var v333 int32
	_ = v333
	var v334, v334__h uint64
	_, _ = v334, v334__h
	var v337, v337__h uint64
	_, _ = v337, v337__h
	var v340, v340__h uint64
	_, _ = v340, v340__h
	var v343, v343__h uint64
	_, _ = v343, v343__h
	var v346, v346__h uint64
	_, _ = v346, v346__h
	var v352, v352__h uint64
	_, _ = v352, v352__h
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	v6 = m.G0
	v8 = v6 - int32(224)
	m.G0 = v8
	switch l2 - int32(4) {
	case 0:
		if v8 == int32(0) {
			v26 = int32(-173)
		} else {
			v16, v16__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
			base.Simd_p_v128_store(m, v8, int32(16), v16, v16__h)
			v19, v19__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
			v20 = int32(0)
			base.Simd_p_v128_store(m, v8, v20, v19, v19__h)
			v22, v22__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v8, int32(96), v22, v22__h)
			v26 = v20
		}
		if v26 != 0 {
			v394 = v26
		} else {
			v27 = F_wc_Sha256Update(m, v8, l0, l1)
			mBase = m.M
			if v27 == int32(0) {
				v31 = int32(-173)
				if v8 == int32(0) {
					v152 = v31
				} else {
					if l0 == int32(0) {
						v152 = v31
					} else {
						v36 = F_Sha256Final(m, v8)
						mBase = m.M
						if v36 != 0 {
							v152 = v36
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
							v38 = int32(16)
							v41 = int32(-16711936)
							v43 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(base.Ui32((v37^base.I32_rotr(v37, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v37, v43)
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(base.Ui32((v49^base.I32_rotr(v49, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v49, v43)
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(base.Ui32((v61^base.I32_rotr(v61, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v61, v43)
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = int32(base.Ui32((v73^base.I32_rotr(v73, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v73, v43)
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(base.Ui32((v85^base.I32_rotr(v85, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v85, v43)
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(base.Ui32((v97^base.I32_rotr(v97, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v97, v43)
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(base.Ui32((v109^base.I32_rotr(v109, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v109, v43)
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(base.Ui32((v121^base.I32_rotr(v121, v38))&v41)>>(uint(v43)%32)) ^ base.I32_rotr(v121, v43)
							v137 = int32(0)
							v141, v141__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
							v144, v144__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
							base.Simd_p_fx59(m, v8, l0, v141, v141__h, v144, v144__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 4))) = v137
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 8))) = int64(0)
							v152 = v137
						}
					}
				}
				v153 = v152
			} else {
				v153 = v27
			}
			if v8 != 0 {
				v156 = base.AtomicFence(m)
				v158 = v8 & int32(3)
				if v158 == int32(0) {
					base.MemoryFill(m, v8, int32(0), int32(112))
				} else {
					v165 = int32(4) - v158
					if v165 != 0 {
						base.MemoryFill(m, v8, int32(0), v165)
					} else {
					}
					v168 = v8 + v165
					v169 = int32(0)
					base.MemoryFill(m, v168, v169, int32(108))
					if v158 == v169 {
					} else {
						if v158 == int32(0) {
						} else {
							base.MemoryFill(m, v168+int32(108), int32(0), v158)
						}
					}
				}
				v182 = base.AtomicFence(m)
			} else {
			}
			v390 = v153
			v391 = int32(32)
			if v390 != 0 {
				v392 = v390
			} else {
				v392 = v391
			}
			v394 = v392
		}
	case 1:
		if v8 == int32(0) {
			v210 = int32(-173)
		} else {
			v190, v190__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
			base.Simd_p_v128_store(m, v8, int32(48), v190, v190__h)
			v193, v193__h = 0x67332667ffc00b31, 0x8eb44a8768581511
			base.Simd_p_v128_store(m, v8, int32(32), v193, v193__h)
			v196, v196__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
			base.Simd_p_v128_store(m, v8, int32(16), v196, v196__h)
			v199, v199__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
			v200 = int32(0)
			base.Simd_p_v128_store(m, v8, v200, v199, v199__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v200
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 4))) = v200
			v206, v206__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v8, int32(200), v206, v206__h)
			v210 = v200
		}
		if v210 != 0 {
			v394 = v210
		} else {
			v211 = F_wc_Sha512Update(m, v8, l0, l1)
			mBase = m.M
			if v211 == int32(0) {
				v215 = int32(-173)
				if v8 == int32(0) {
					v251 = v215
				} else {
					if l0 == int32(0) {
						v251 = v215
					} else {
						v220 = F_Sha512Final(m, v8)
						mBase = m.M
						if v220 != 0 {
							v251 = v220
						} else {
							v221 = int32(32)
							v225 = int32(16)
							v229 = int32(0)
							v233, v233__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
							v236, v236__h = 0x67332667ffc00b31, 0x8eb44a8768581511
							v239, v239__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
							v242, v242__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
							base.Simd_p_fx290(m, v8, l0, v233, v233__h, v236, v236__h, v239, v239__h, v242, v242__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v229
							v248, v248__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v8, int32(200), v248, v248__h)
							v251 = v229
						}
					}
				}
				v252 = v251
			} else {
				v252 = v211
			}
			if v8 != 0 {
				v255 = base.AtomicFence(m)
				v257 = v8 & int32(3)
				if v257 == int32(0) {
					base.MemoryFill(m, v8, int32(0), int32(224))
				} else {
					v264 = int32(4) - v257
					if v264 != 0 {
						base.MemoryFill(m, v8, int32(0), v264)
					} else {
					}
					v267 = v8 + v264
					v268 = int32(0)
					base.MemoryFill(m, v267, v268, int32(220))
					if v257 == v268 {
					} else {
						if v257 == int32(0) {
						} else {
							base.MemoryFill(m, v267+int32(220), int32(0), v257)
						}
					}
				}
				v281 = base.AtomicFence(m)
			} else {
			}
			v390 = v252
			v391 = int32(48)
			if v390 != 0 {
				v392 = v390
			} else {
				v392 = v391
			}
			v394 = v392
		}
	case 2:
		if v8 == int32(0) {
			v310 = int32(-173)
		} else {
			v291 = int32(0)
			base.MemoryFill(m, v8-int32(-64), v291, int32(160))
			v294, v294__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
			base.Simd_p_v128_store(m, v8, int32(48), v294, v294__h)
			v297, v297__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
			base.Simd_p_v128_store(m, v8, int32(32), v297, v297__h)
			v300, v300__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
			base.Simd_p_v128_store(m, v8, int32(16), v300, v300__h)
			v303, v303__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
			base.Simd_p_v128_store(m, v8, v291, v303, v303__h)
			v306, v306__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v8, int32(200), v306, v306__h)
			v310 = v291
		}
		if v310 != 0 {
			v394 = v310
		} else {
			v311 = F_wc_Sha512Update(m, v8, l0, l1)
			mBase = m.M
			if v311 == int32(0) {
				v315 = int32(-173)
				if v8 == int32(0) {
					v355 = v315
				} else {
					if l0 == int32(0) {
						v355 = v315
					} else {
						v320 = F_Sha512Final(m, v8)
						mBase = m.M
						if v320 != 0 {
							v355 = v320
						} else {
							v321 = int32(48)
							v325 = int32(32)
							v329 = int32(16)
							v333 = int32(0)
							v337, v337__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
							v340, v340__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
							v343, v343__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
							v346, v346__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
							base.Simd_p_fx122(m, v8, l0, v337, v337__h, v340, v340__h, v343, v343__h, v346, v346__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 4))) = v333
							v352, v352__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v8, int32(200), v352, v352__h)
							v355 = v333
						}
					}
				}
				v356 = v355
			} else {
				v356 = v311
			}
			if v8 != 0 {
				v359 = base.AtomicFence(m)
				v361 = v8 & int32(3)
				if v361 == int32(0) {
					base.MemoryFill(m, v8, int32(0), int32(224))
				} else {
					v368 = int32(4) - v361
					if v368 != 0 {
						base.MemoryFill(m, v8, int32(0), v368)
					} else {
					}
					v371 = v8 + v368
					v372 = int32(0)
					base.MemoryFill(m, v371, v372, int32(220))
					if v361 == v372 {
					} else {
						if v361 == int32(0) {
						} else {
							base.MemoryFill(m, v371+int32(220), int32(0), v361)
						}
					}
				}
				v385 = base.AtomicFence(m)
			} else {
			}
			v390 = v356
			v391 = int32(64)
			if v390 != 0 {
				v392 = v390
			} else {
				v392 = v391
			}
			v394 = v392
		}
	default:
		v394 = int32(-173)
	}
	m.G0 = v8 + int32(224)
	return v394
}
func F__ecc_make_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v261 int64
	_ = v261
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v294 int64
	_ = v294
	var v295 int64
	_ = v295
	var v297 int64
	_ = v297
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int64
	_ = v304
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v348 int32
	_ = v348
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v405 int32
	_ = v405
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v535 int32
	_ = v535
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v639 int32
	_ = v639
	var v644 int32
	_ = v644
	var v651 int32
	_ = v651
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	v11 = v9 - int32(1024)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == int32(0) {
		v651 = v13
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(1024)
	return v651
L2:
	;
	if l2 == int32(0) {
		v651 = v13
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v18
	if base.B2i32(l3 < v18)&base.B2i32(l1 <= v18) != 0 {
		v651 = v13
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if int32(66) < l1 {
		v651 = int32(-170)
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v28 != int32(-1) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v31 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v31
	if v31 < l3 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = l4 & int32(255)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = int64(0)
	v93, v93__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v11, int32(16), v93, v93__h)
	v96 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v96
	base.Simd_p_v128_store(m, v11, v96, v8, v8__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v11 + int32(48)
	v106 = l2 + int32(6208)
	if v106 == v96 {
		goto L33
	} else {
		goto L34
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v82
	goto L8
L10:
	;
	v38 = int32(-172)
	v40 = l3 - int32(4)
	if base.Ui32(int32(12)) < base.Ui32(v40) {
		v651 = v38
		goto L1
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	if l1 < int32(29) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if int32(base.Ui32(int32(7177))>>(uint(v40)%32))&int32(1) == int32(0) {
		v651 = v38
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40<<(uint(int32(2))%32)+int32(18535576))), 0, 4)))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(15954432))), 0, 1))))
	v81 = v53
	v82 = v56
	goto L9
L15:
	;
	v81 = int32(18535264)
	v82 = v31
	goto L9
L16:
	;
	goto L17
L17:
	;
	if base.Ui32(l1) < base.Ui32(int32(31)) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v81 = int32(18535316)
	v82 = int32(1)
	goto L9
L19:
	;
	goto L20
L20:
	;
	if base.Ui32(l1) < base.Ui32(int32(33)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v81 = int32(18535368)
	v82 = int32(2)
	goto L9
L22:
	;
	goto L23
L23:
	;
	v75 = base.B2i32(base.Ui32(int32(48)) < base.Ui32(l1))
	if base.Ui32(int32(48)) < base.Ui32(l1) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v76 = int32(18535472)
	goto L26
L25:
	;
	v76 = int32(18535420)
	goto L26
L26:
	;
	if base.Ui32(int32(48)) < base.Ui32(l1) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v79 = int32(4)
	goto L29
L28:
	;
	v79 = int32(3)
	goto L29
L29:
	;
	v81 = v76
	v82 = v79
	goto L9
L30:
	;
	if v11 != 0 {
		goto L150
	} else {
		goto L151
	}
L31:
	;
	if v106 != 0 {
		goto L124
	} else {
		goto L125
	}
L32:
	;
	if v119 != 0 {
		v489 = v119
		goto L31
	} else {
		goto L36
	}
L33:
	;
	v119 = int32(-98)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v110 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v110)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4))) = v110
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 1))) = uint8(v110)
	v116 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 2))) = uint16(v116)
	v119 = v110
	goto L32
L36:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v122 = F_wc_ecc_curve_load(m, v120, v11, int32(63))
	mBase = m.M
	if v122 != 0 {
		v489 = v122
		goto L31
	} else {
		goto L37
	}
L37:
	;
	v123 = int32(-173)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	if v125 < int32(0) {
		v489 = v123
		goto L31
	} else {
		goto L38
	}
L38:
	;
	if base.Ui32(int32(66)) < base.Ui32(v125) {
		v489 = v123
		goto L31
	} else {
		goto L39
	}
L39:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	if v130 == int32(0) {
		v489 = v123
		goto L31
	} else {
		goto L40
	}
L40:
	;
	v136 = v125 + int32(8)
	v137 = F_wc_RNG_GenerateBlock(m, l0, v11+int32(944), v136)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v474 = base.AtomicFence(m)
	v477 = int32(0)
	base.MemoryFill(m, v11+int32(944), v477, int32(74))
	v480 = base.AtomicFence(m)
	v482 = F_ecc_make_pub_ex(m, l2, v11, v477, l0)
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L43
	} else {
		goto L121
	}
L42:
	;
	v467 = base.AtomicFence(m)
	base.MemoryFill(m, v11+int32(944), int32(0), int32(74))
	v473 = base.AtomicFence(m)
	v489 = v466
	goto L31
L43:
	;
	return int32(0)
L44:
	;
	if v137 != 0 {
		v466 = v137
		goto L42
	} else {
		goto L45
	}
L45:
	;
	v142 = v11 + int32(944)
	v149 = m.G0
	v151 = v149 - int32(16)
	v152 = int32(-98)
	if v106 == int32(0) {
		v335 = v152
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v335 != 0 {
		v466 = v335
		goto L42
	} else {
		goto L75
	}
L47:
	;
	goto L46
L48:
	;
	if v136 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v156 = v142
	goto L51
L50:
	;
	v156 = int32(1)
	goto L51
L51:
	;
	if v156 == int32(0) {
		v335 = v152
		goto L47
	} else {
		goto L52
	}
L52:
	;
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 2))))
	if base.Ui32(v159<<(uint(int32(2))%32)) < base.Ui32(v136) {
		v335 = v152
		goto L47
	} else {
		goto L53
	}
L53:
	;
	v164 = v125 + int32(11)
	v166 = int32(base.Ui32(v164) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v166)
	v169 = v136 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v136) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v177 = v164
	v181 = l2 + int32(6216)
	goto L57
L55:
	;
	v211 = v169
	goto L56
L56:
	;
	v215 = int32(0)
	if v215 <= v211 {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+v177-int32(7))), 0, 4)))
	v192 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4))) = int32(base.Ui32((v186^base.I32_rotr(v186, int32(16)))&int32(-16711936))>>(uint(v192)%32)) ^ base.I32_rotr(v186, v192)
	v198 = int32(4)
	v201 = v177 - v198
	if base.Ui32(int32(6)) < base.Ui32(v201) {
		v177 = v201
		v181 = v181 + v198
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v211 = v201 - int32(4)
	goto L56
L59:
	;
	goto L58
L60:
	;
	v219 = l2 + int32(6216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v166<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v211 - int32(1) {
	case 0:
		goto L64
	case 1:
		goto L65
	default:
		goto L63
	}
L61:
	;
	v244 = v166
	goto L62
L62:
	;
	v245 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 14, 2))) = uint16(v245)
	v248 = v244 & v245
	if v248 == int32(0) {
		v328 = v215
		goto L66
	} else {
		goto L67
	}
L63:
	;
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v169)), 0, 1))) = uint8(v240)
	v242 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))))
	v244 = v242
	goto L62
L64:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v219-int32(2))), 0, 1))) = uint8(v237)
	goto L63
L65:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v219-int32(3))), 0, 1))) = uint8(v232)
	goto L64
L66:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v328)
	v335 = int32(0)
	goto L47
L67:
	;
	if v244&int32(1) != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 14, 2))))
	v257 = v248 - int32(1)
	v261 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(6216)+v257<<(uint(int32(2))%32))), 0, 4))))
	v267 = v253 & base.I32_wrap_i64(int64(base.Ui64(v261-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 14, 2))) = uint16(v267)
	v269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 14, 2))))
	v271 = v257
	v272 = v269 + v244
	goto L70
L69:
	;
	v271 = v248
	v272 = v244
	goto L70
L70:
	;
	if v244&int32(65535) == int32(1) {
		v328 = v272
		goto L66
	} else {
		goto L71
	}
L71:
	;
	v277 = int32(2)
	v285 = v106 + v271<<(uint(v277)%32)
	v287 = v271 + v277
	v289 = v272
	goto L72
L72:
	;
	v291 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 14, 2))))
	v294 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+int32(4))), 0, 4))))
	v295 = int64(1)
	v297 = int64(32)
	v300 = v291 & base.I32_wrap_i64(int64(base.Ui64(v294-v295)>>(uint(v297)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 14, 2))) = uint16(v300)
	v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 14, 2))))
	v303 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 14, 2))))
	v304 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4))))
	v310 = v303 & base.I32_wrap_i64(int64(base.Ui64(v304-v295)>>(uint(v297)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 14, 2))) = uint16(v310)
	v314 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 14, 2))))
	v316 = v314 + (v302 + v289)
	v317 = int32(2)
	v318 = v287 - v317
	if v317 < v318 {
		v285 = v285 - int32(8)
		v287 = v318
		v289 = v316
		goto L72
	} else {
		goto L74
	}
L73:
	;
	v328 = v316
	goto L66
L74:
	;
	goto L73
L75:
	;
	if v106 == v130 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	if v428 != int32(-1) {
		goto L102
	} else {
		goto L103
	}
L77:
	;
	v428 = int32(0)
	goto L76
L78:
	;
	goto L79
L79:
	;
	v348 = int32(-1)
	if v106 == int32(0) {
		v417 = v348
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v428 = v417
	goto L76
L81:
	;
	if v130 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v428 = int32(1)
	goto L76
L83:
	;
	goto L84
L84:
	;
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 1))))
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 1))))
	if base.Ui32(v355) < base.Ui32(v354) {
		v417 = v348
		goto L80
	} else {
		goto L85
	}
L85:
	;
	v357 = int32(1)
	if base.Ui32(v354) < base.Ui32(v355) {
		v417 = v357
		goto L80
	} else {
		goto L86
	}
L86:
	;
	v359 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))))
	v360 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 2))))
	if base.Ui32(v360) < base.Ui32(v359) {
		v405 = v357
		goto L87
	} else {
		goto L88
	}
L87:
	;
	if v354 == int32(1) {
		goto L99
	} else {
		goto L100
	}
L88:
	;
	if base.Ui32(v359) < base.Ui32(v360) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v405 = int32(-1)
	goto L87
L90:
	;
	v363 = int32(0)
	if v359 == v363 {
		v405 = v363
		goto L87
	} else {
		goto L91
	}
L91:
	;
	v371 = v359<<(uint(int32(2))%32) + int32(4)
	v374 = v106 + v371
	v375 = v130 + v371
	v380 = v359 + int32(1)
	goto L92
L92:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
	if base.Ui32(v382) < base.Ui32(v381) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v405 = v363
	goto L87
L94:
	;
	v405 = int32(1)
	goto L87
L95:
	;
	goto L96
L96:
	;
	if base.Ui32(v381) < base.Ui32(v382) {
		goto L89
	} else {
		goto L97
	}
L97:
	;
	v386 = int32(4)
	v391 = v380 - int32(1)
	if int32(2) <= v391 {
		v374 = v374 - v386
		v375 = v375 - v386
		v380 = v391
		goto L92
	} else {
		goto L98
	}
L98:
	;
	goto L93
L99:
	;
	v413 = int32(0) - v405
	goto L101
L100:
	;
	v413 = v405
	goto L101
L101:
	;
	v417 = v413
	goto L80
L102:
	;
	v433 = int32(-98)
	if v106 == int32(0) {
		v458 = v433
		goto L106
	} else {
		goto L107
	}
L103:
	;
	goto L104
L104:
	;
	v464 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))))
	if v464 != 0 {
		goto L41
	} else {
		goto L120
	}
L105:
	;
	if v462 != 0 {
		v466 = v462
		goto L42
	} else {
		goto L119
	}
L106:
	;
	v462 = v458
	goto L105
L107:
	;
	if v130 == int32(0) {
		v458 = v433
		goto L106
	} else {
		goto L108
	}
L108:
	;
	if v106 == int32(0) {
		v458 = v433
		goto L106
	} else {
		goto L109
	}
L109:
	;
	v440 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))))
	if v130 == v106 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	if base.Ui32(int32(512)) < base.Ui32(v440) {
		v458 = v433
		goto L106
	} else {
		goto L118
	}
L111:
	;
	if base.Ui32(int32(512)) < base.Ui32(v440) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v445 = F_sp_div_2(m, v106, v130, int32(0), v106)
	mBase = m.M
	if v445 != 0 {
		v458 = v445
		goto L106
	} else {
		goto L113
	}
L113:
	;
	v446 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))))
	if v446 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v462 = int32(0)
	goto L105
L115:
	;
	goto L116
L116:
	;
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 1))))
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 1))))
	if v451 == v452 {
		v458 = int32(0)
		goto L106
	} else {
		goto L117
	}
L117:
	;
	v454 = F_sp_add(m, v106, v130, v106)
	mBase = m.M
	v462 = v454
	goto L105
L118:
	;
	v457 = F__sp_mod(m, v106, v130, v106)
	mBase = m.M
	v458 = v457
	goto L106
L119:
	;
	goto L104
L120:
	;
	v466 = int32(-121)
	goto L42
L121:
	;
	if v482 != 0 {
		v489 = v482
		goto L31
	} else {
		goto L122
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
	v576 = int32(0)
	goto L30
L123:
	;
	v576 = v489
	goto L30
L124:
	;
	v493 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 2))))
	v495 = v493 << (uint(int32(2)) % 32)
	v496 = base.AtomicFence(m)
	v498 = l2 + int32(6216)
	if v498&int32(3) == int32(0) {
		v541 = v495
		v542 = v498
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
	v565 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v565)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4))) = v565
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 1))) = uint8(v565)
	goto L126
L128:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v541) {
		goto L140
	} else {
		goto L141
	}
L129:
	;
	if v493 == int32(0) {
		goto L127
	} else {
		goto L130
	}
L130:
	;
	v505 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 1))) = uint8(v505)
	v508 = l2 + int32(6217)
	if v508&int32(3) == v505 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v541 = v495 - int32(1)
	v542 = v508
	goto L128
L132:
	;
	goto L133
L133:
	;
	v515 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 9, 1))) = uint8(v515)
	v518 = l2 + int32(6218)
	if v518&int32(3) == v515 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v541 = v495 - int32(2)
	v542 = v518
	goto L128
L135:
	;
	goto L136
L136:
	;
	v525 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 10, 1))) = uint8(v525)
	v528 = l2 + int32(6219)
	if v528&int32(3) == v525 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v541 = v495 - int32(3)
	v542 = v528
	goto L128
L138:
	;
	goto L139
L139:
	;
	v535 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 11, 1))) = uint8(v535)
	v541 = v495 - int32(4)
	v542 = l2 + int32(6220)
	goto L128
L140:
	;
	v546 = v541 & int32(-4)
	if v546 != 0 {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	v552 = v541
	v553 = v542
	goto L142
L142:
	;
	if v552 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L143:
	;
	base.MemoryFill(m, v542, int32(0), v546)
	goto L145
L144:
	;
	goto L145
L145:
	;
	v552 = v541 & int32(3)
	v553 = v542 + v546
	goto L142
L146:
	;
	v561 = base.AtomicFence(m)
	goto L127
L147:
	;
	if v552 == int32(0) {
		goto L146
	} else {
		goto L148
	}
L148:
	;
	base.MemoryFill(m, v553, int32(0), v552)
	goto L146
L149:
	;
	v651 = v576
	goto L1
L150:
	;
	v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))))
	if v579&int32(1) != 0 {
		goto L153
	} else {
		goto L154
	}
L151:
	;
	goto L152
L152:
	;
	goto L149
L153:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v582 != 0 {
		goto L156
	} else {
		goto L157
	}
L154:
	;
	v589 = v579
	goto L155
L155:
	;
	if v589&int32(2) != 0 {
		goto L159
	} else {
		goto L160
	}
L156:
	;
	F_sp_clear(m, v582)
	mBase = m.M
	v584 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))))
	v585 = v584
	goto L158
L157:
	;
	v585 = v579
	goto L158
L158:
	;
	v587 = v585 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))) = uint8(v587)
	v589 = v587
	goto L155
L159:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v593 != 0 {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	v600 = v589
	goto L161
L161:
	;
	if v600&int32(4) != 0 {
		goto L165
	} else {
		goto L166
	}
L162:
	;
	F_sp_clear(m, v593)
	mBase = m.M
	v595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))))
	v596 = v595
	goto L164
L163:
	;
	v596 = v589
	goto L164
L164:
	;
	v598 = v596 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))) = uint8(v598)
	v600 = v598
	goto L161
L165:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v604 != 0 {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	v611 = v600
	goto L167
L167:
	;
	if v611&int32(8) != 0 {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	F_sp_clear(m, v604)
	mBase = m.M
	v606 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))))
	v607 = v606
	goto L170
L169:
	;
	v607 = v600
	goto L170
L170:
	;
	v609 = v607 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))) = uint8(v609)
	v611 = v609
	goto L167
L171:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	if v615 != 0 {
		goto L174
	} else {
		goto L175
	}
L172:
	;
	v622 = v611
	goto L173
L173:
	;
	if v622&int32(16) != 0 {
		goto L177
	} else {
		goto L178
	}
L174:
	;
	F_sp_clear(m, v615)
	mBase = m.M
	v617 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))))
	v618 = v617
	goto L176
L175:
	;
	v618 = v611
	goto L176
L176:
	;
	v620 = v618 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))) = uint8(v620)
	v622 = v620
	goto L173
L177:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	if v626 != 0 {
		goto L180
	} else {
		goto L181
	}
L178:
	;
	v633 = v622
	goto L179
L179:
	;
	if v633&int32(32) == int32(0) {
		goto L183
	} else {
		goto L184
	}
L180:
	;
	F_sp_clear(m, v626)
	mBase = m.M
	v628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))))
	v629 = v628
	goto L182
L181:
	;
	v629 = v622
	goto L182
L182:
	;
	v631 = v629 & int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))) = uint8(v631)
	v633 = v631
	goto L179
L183:
	;
	v644 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 1))) = uint8(v644)
	goto L152
L184:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	if v639 == int32(0) {
		goto L183
	} else {
		goto L185
	}
L185:
	;
	F_sp_clear(m, v639)
	mBase = m.M
	goto L183
}

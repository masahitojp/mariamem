package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_Hash_df(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v32 int32
	_ = v32
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v150 int32
	_ = v150
	var v162 int32
	_ = v162
	var v174 int32
	_ = v174
	var v186 int32
	_ = v186
	var v198 int32
	_ = v198
	var v210 int32
	_ = v210
	var v223, v223__h uint64
	_, _ = v223, v223__h
	var v226 int32
	_ = v226
	var v227, v227__h uint64
	_, _ = v227, v227__h
	var v230, v230__h uint64
	_, _ = v230, v230__h
	var v233, v233__h uint64
	_, _ = v233, v233__h
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v278, v278__h uint64
	_, _ = v278, v278__h
	var v281 int32
	_ = v281
	var v282, v282__h uint64
	_, _ = v282, v282__h
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v298, v298__h uint64
	_, _ = v298, v298__h
	var v301, v301__h uint64
	_, _ = v301, v301__h
	var v302 int32
	_ = v302
	var v304, v304__h uint64
	_, _ = v304, v304__h
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v403 int32
	_ = v403
	var v415 int32
	_ = v415
	var v427 int32
	_ = v427
	var v439 int32
	_ = v439
	var v451 int32
	_ = v451
	var v463 int32
	_ = v463
	var v475 int32
	_ = v475
	var v488, v488__h uint64
	_, _ = v488, v488__h
	var v491 int32
	_ = v491
	var v492, v492__h uint64
	_, _ = v492, v492__h
	var v495, v495__h uint64
	_, _ = v495, v495__h
	var v498, v498__h uint64
	_, _ = v498, v498__h
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v537 int32
	_ = v537
	var v547 int32
	_ = v547
	var v548, v548__h uint64
	_, _ = v548, v548__h
	var v551 int32
	_ = v551
	var v552, v552__h uint64
	_, _ = v552, v552__h
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v563, v563__h uint64
	_, _ = v563, v563__h
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	v3 = l2
	v12, v12__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 - int32(160)
	m.G0 = v15
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 159, 1))) = uint8(v3)
	v18 = int32(1)
	if l0 != 0 {
		v19 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 158, 1))) = uint8(v19)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 4))) = int32(-1207894016)
		v24 = v15 + int32(32)
		if v24 == int32(0) {
			v38 = int32(-173)
		} else {
			v28, v28__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
			base.Simd_p_v128_store(m, v24, int32(16), v28, v28__h)
			v31, v31__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
			v32 = int32(0)
			base.Simd_p_v128_store(m, v24, v32, v31, v31__h)
			v34, v34__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v24, int32(96), v34, v34__h)
			v38 = v32
		}
		if v38 != 0 {
			v558 = v18
		} else {
			v39 = int32(0)
			v43 = base.B2i32(l5 != v39) & base.B2i32(l6 != v39)
			v44 = int32(1)
			v50 = F_wc_Sha256Update(m, v15+int32(32), v15+int32(158), v44)
			mBase = m.M
			if v50 != 0 {
				v83 = v15 + int32(32)
				if v83 != 0 {
					v86 = base.AtomicFence(m)
					v88 = v83 & int32(3)
					if v88 == int32(0) {
						base.MemoryFill(m, v83, int32(0), int32(112))
					} else {
						v95 = int32(4) - v88
						if v95 != 0 {
							base.MemoryFill(m, v83, int32(0), v95)
						} else {
						}
						v98 = v83 + v95
						v99 = int32(0)
						base.MemoryFill(m, v98, v99, int32(108))
						if v88 == v99 {
						} else {
							if v88 == int32(0) {
							} else {
								base.MemoryFill(m, v98+int32(108), int32(0), v88)
							}
						}
					}
					v112 = base.AtomicFence(m)
				} else {
				}
				v289 = l1
				v291 = v44
				v292 = int32(55)
			} else {
				v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 158, 1))))
				v53 = v51 + int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 158, 1))) = uint8(v53)
				v60 = F_wc_Sha256Update(m, v15+int32(32), v15+int32(152), int32(4))
				mBase = m.M
				if v60 != 0 {
					v70 = v60
				} else {
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 159, 1))))
					if v61 == int32(4) {
						v70 = v60
					} else {
						v69 = F_wc_Sha256Update(m, v15+int32(32), v15+int32(159), int32(1))
						mBase = m.M
						v70 = v69
					}
				}
				if v70 != 0 {
					v83 = v15 + int32(32)
					if v83 != 0 {
						v86 = base.AtomicFence(m)
						v88 = v83 & int32(3)
						if v88 == int32(0) {
							base.MemoryFill(m, v83, int32(0), int32(112))
						} else {
							v95 = int32(4) - v88
							if v95 != 0 {
								base.MemoryFill(m, v83, int32(0), v95)
							} else {
							}
							v98 = v83 + v95
							v99 = int32(0)
							base.MemoryFill(m, v98, v99, int32(108))
							if v88 == v99 {
							} else {
								if v88 == int32(0) {
								} else {
									base.MemoryFill(m, v98+int32(108), int32(0), v88)
								}
							}
						}
						v112 = base.AtomicFence(m)
					} else {
					}
					v289 = l1
					v291 = v44
					v292 = int32(55)
				} else {
					v73 = F_wc_Sha256Update(m, v15+int32(32), l3, l4)
					mBase = m.M
					if v73 != 0 {
						v83 = v15 + int32(32)
						if v83 != 0 {
							v86 = base.AtomicFence(m)
							v88 = v83 & int32(3)
							if v88 == int32(0) {
								base.MemoryFill(m, v83, int32(0), int32(112))
							} else {
								v95 = int32(4) - v88
								if v95 != 0 {
									base.MemoryFill(m, v83, int32(0), v95)
								} else {
								}
								v98 = v83 + v95
								v99 = int32(0)
								base.MemoryFill(m, v98, v99, int32(108))
								if v88 == v99 {
								} else {
									if v88 == int32(0) {
									} else {
										base.MemoryFill(m, v98+int32(108), int32(0), v88)
									}
								}
							}
							v112 = base.AtomicFence(m)
						} else {
						}
						v289 = l1
						v291 = v44
						v292 = int32(55)
					} else {
						if v43 == int32(0) {
							v118 = v15 + int32(32)
							v120 = int32(-173)
							if v118 == int32(0) {
								v241 = v120
							} else {
								if v15 == int32(0) {
									v241 = v120
								} else {
									v125 = F_Sha256Final(m, v118)
									mBase = m.M
									if v125 != 0 {
										v241 = v125
									} else {
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4)))
										v127 = int32(16)
										v130 = int32(-16711936)
										v132 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4))) = int32(base.Ui32((v126^base.I32_rotr(v126, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v126, v132)
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 20, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 20, 4))) = int32(base.Ui32((v138^base.I32_rotr(v138, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v138, v132)
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 24, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 24, 4))) = int32(base.Ui32((v150^base.I32_rotr(v150, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v150, v132)
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4))) = int32(base.Ui32((v162^base.I32_rotr(v162, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v162, v132)
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(base.Ui32((v174^base.I32_rotr(v174, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v174, v132)
										v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = int32(base.Ui32((v186^base.I32_rotr(v186, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v186, v132)
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4))) = int32(base.Ui32((v198^base.I32_rotr(v198, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v198, v132)
										v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4))) = int32(base.Ui32((v210^base.I32_rotr(v210, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v210, v132)
										v226 = int32(0)
										v230, v230__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
										v233, v233__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
										v223, v223__h, v227, v227__h = base.Simd_p_fx381(m, v118, v127, v15, v226, v230, v230__h, v233, v233__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 104, 4))) = v226
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 96, 8))) = int64(0)
										v241 = v226
									}
								}
							}
							v243 = v15 + int32(32)
							if v243 != 0 {
								v246 = base.AtomicFence(m)
								v248 = v243 & int32(3)
								if v248 == int32(0) {
									base.MemoryFill(m, v243, int32(0), int32(112))
								} else {
									v255 = int32(4) - v248
									if v255 != 0 {
										base.MemoryFill(m, v243, int32(0), v255)
									} else {
									}
									v258 = v243 + v255
									v259 = int32(0)
									base.MemoryFill(m, v258, v259, int32(108))
									if v248 == v259 {
									} else {
										if v248 == int32(0) {
										} else {
											base.MemoryFill(m, v258+int32(108), int32(0), v248)
										}
									}
								}
								v272 = base.AtomicFence(m)
							} else {
							}
							if v241 != 0 {
								v289 = l1
								v291 = v44
								v292 = int32(55)
							} else {
								v277 = int32(16)
								v281 = int32(0)
								v278, v278__h, v282, v282__h = base.Simd_p_fx51(m, v15, v277, l1, v281)
								v289 = l1 + int32(32)
								v291 = v281
								v292 = int32(23)
							}
						} else {
							v78 = F_wc_Sha256Update(m, v15+int32(32), l5, l6)
							mBase = m.M
							if v78 == int32(0) {
								v118 = v15 + int32(32)
								v120 = int32(-173)
								if v118 == int32(0) {
									v241 = v120
								} else {
									if v15 == int32(0) {
										v241 = v120
									} else {
										v125 = F_Sha256Final(m, v118)
										mBase = m.M
										if v125 != 0 {
											v241 = v125
										} else {
											v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4)))
											v127 = int32(16)
											v130 = int32(-16711936)
											v132 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 16, 4))) = int32(base.Ui32((v126^base.I32_rotr(v126, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v126, v132)
											v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 20, 4))) = int32(base.Ui32((v138^base.I32_rotr(v138, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v138, v132)
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 24, 4))) = int32(base.Ui32((v150^base.I32_rotr(v150, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v150, v132)
											v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 28, 4))) = int32(base.Ui32((v162^base.I32_rotr(v162, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v162, v132)
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(base.Ui32((v174^base.I32_rotr(v174, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v174, v132)
											v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4))) = int32(base.Ui32((v186^base.I32_rotr(v186, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v186, v132)
											v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4))) = int32(base.Ui32((v198^base.I32_rotr(v198, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v198, v132)
											v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4))) = int32(base.Ui32((v210^base.I32_rotr(v210, v127))&v130)>>(uint(v132)%32)) ^ base.I32_rotr(v210, v132)
											v226 = int32(0)
											v230, v230__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
											v233, v233__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
											v223, v223__h, v227, v227__h = base.Simd_p_fx381(m, v118, v127, v15, v226, v230, v230__h, v233, v233__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 104, 4))) = v226
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 96, 8))) = int64(0)
											v241 = v226
										}
									}
								}
								v243 = v15 + int32(32)
								if v243 != 0 {
									v246 = base.AtomicFence(m)
									v248 = v243 & int32(3)
									if v248 == int32(0) {
										base.MemoryFill(m, v243, int32(0), int32(112))
									} else {
										v255 = int32(4) - v248
										if v255 != 0 {
											base.MemoryFill(m, v243, int32(0), v255)
										} else {
										}
										v258 = v243 + v255
										v259 = int32(0)
										base.MemoryFill(m, v258, v259, int32(108))
										if v248 == v259 {
										} else {
											if v248 == int32(0) {
											} else {
												base.MemoryFill(m, v258+int32(108), int32(0), v248)
											}
										}
									}
									v272 = base.AtomicFence(m)
								} else {
								}
								if v241 != 0 {
									v289 = l1
									v291 = v44
									v292 = int32(55)
								} else {
									v277 = int32(16)
									v281 = int32(0)
									v278, v278__h, v282, v282__h = base.Simd_p_fx51(m, v15, v277, l1, v281)
									v289 = l1 + int32(32)
									v291 = v281
									v292 = int32(23)
								}
							} else {
								v83 = v15 + int32(32)
								if v83 != 0 {
									v86 = base.AtomicFence(m)
									v88 = v83 & int32(3)
									if v88 == int32(0) {
										base.MemoryFill(m, v83, int32(0), int32(112))
									} else {
										v95 = int32(4) - v88
										if v95 != 0 {
											base.MemoryFill(m, v83, int32(0), v95)
										} else {
										}
										v98 = v83 + v95
										v99 = int32(0)
										base.MemoryFill(m, v98, v99, int32(108))
										if v88 == v99 {
										} else {
											if v88 == int32(0) {
											} else {
												base.MemoryFill(m, v98+int32(108), int32(0), v88)
											}
										}
									}
									v112 = base.AtomicFence(m)
								} else {
								}
								v289 = l1
								v291 = v44
								v292 = int32(55)
							}
						}
					}
				}
			}
			v294 = v15 + int32(32)
			if v294 == int32(0) {
				v308 = int32(-173)
			} else {
				v298, v298__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
				base.Simd_p_v128_store(m, v294, int32(16), v298, v298__h)
				v301, v301__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
				v302 = int32(0)
				base.Simd_p_v128_store(m, v294, v302, v301, v301__h)
				v304, v304__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v294, int32(96), v304, v304__h)
				v308 = v302
			}
			if v308 != 0 {
				v558 = int32(1)
			} else {
				v310 = int32(1)
				v316 = F_wc_Sha256Update(m, v15+int32(32), v15+int32(158), v310)
				mBase = m.M
				if v316 != 0 {
					v349 = v15 + int32(32)
					if v349 != 0 {
						v352 = base.AtomicFence(m)
						v354 = v349 & int32(3)
						if v354 == int32(0) {
							base.MemoryFill(m, v349, int32(0), int32(112))
						} else {
							v361 = int32(4) - v354
							if v361 != 0 {
								base.MemoryFill(m, v349, int32(0), v361)
							} else {
							}
							v364 = v349 + v361
							v365 = int32(0)
							base.MemoryFill(m, v364, v365, int32(108))
							if v354 == v365 {
							} else {
								if v354 == int32(0) {
								} else {
									base.MemoryFill(m, v364+int32(108), int32(0), v354)
								}
							}
						}
						v378 = base.AtomicFence(m)
					} else {
					}
					v558 = v310
				} else {
					v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 158, 1))))
					v319 = v317 + int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 158, 1))) = uint8(v319)
					v326 = F_wc_Sha256Update(m, v15+int32(32), v15+int32(152), int32(4))
					mBase = m.M
					if v326 != 0 {
						v336 = v326
					} else {
						v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 159, 1))))
						if v327 == int32(4) {
							v336 = v326
						} else {
							v335 = F_wc_Sha256Update(m, v15+int32(32), v15+int32(159), int32(1))
							mBase = m.M
							v336 = v335
						}
					}
					if v336 != 0 {
						v349 = v15 + int32(32)
						if v349 != 0 {
							v352 = base.AtomicFence(m)
							v354 = v349 & int32(3)
							if v354 == int32(0) {
								base.MemoryFill(m, v349, int32(0), int32(112))
							} else {
								v361 = int32(4) - v354
								if v361 != 0 {
									base.MemoryFill(m, v349, int32(0), v361)
								} else {
								}
								v364 = v349 + v361
								v365 = int32(0)
								base.MemoryFill(m, v364, v365, int32(108))
								if v354 == v365 {
								} else {
									if v354 == int32(0) {
									} else {
										base.MemoryFill(m, v364+int32(108), int32(0), v354)
									}
								}
							}
							v378 = base.AtomicFence(m)
						} else {
						}
						v558 = v310
					} else {
						v339 = F_wc_Sha256Update(m, v15+int32(32), l3, l4)
						mBase = m.M
						if v339 != 0 {
							v349 = v15 + int32(32)
							if v349 != 0 {
								v352 = base.AtomicFence(m)
								v354 = v349 & int32(3)
								if v354 == int32(0) {
									base.MemoryFill(m, v349, int32(0), int32(112))
								} else {
									v361 = int32(4) - v354
									if v361 != 0 {
										base.MemoryFill(m, v349, int32(0), v361)
									} else {
									}
									v364 = v349 + v361
									v365 = int32(0)
									base.MemoryFill(m, v364, v365, int32(108))
									if v354 == v365 {
									} else {
										if v354 == int32(0) {
										} else {
											base.MemoryFill(m, v364+int32(108), int32(0), v354)
										}
									}
								}
								v378 = base.AtomicFence(m)
							} else {
							}
							v558 = v310
						} else {
							if v43 == int32(0) {
								v383 = v15 + int32(32)
								v385 = int32(-173)
								if v383 == int32(0) {
									v506 = v385
								} else {
									if v15 == int32(0) {
										v506 = v385
									} else {
										v390 = F_Sha256Final(m, v383)
										mBase = m.M
										if v390 != 0 {
											v506 = v390
										} else {
											v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 16, 4)))
											v392 = int32(16)
											v395 = int32(-16711936)
											v397 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 16, 4))) = int32(base.Ui32((v391^base.I32_rotr(v391, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v391, v397)
											v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 20, 4))) = int32(base.Ui32((v403^base.I32_rotr(v403, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v403, v397)
											v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 24, 4))) = int32(base.Ui32((v415^base.I32_rotr(v415, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v415, v397)
											v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 28, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 28, 4))) = int32(base.Ui32((v427^base.I32_rotr(v427, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v427, v397)
											v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4))) = int32(base.Ui32((v439^base.I32_rotr(v439, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v439, v397)
											v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 4, 4))) = int32(base.Ui32((v451^base.I32_rotr(v451, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v451, v397)
											v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 8, 4))) = int32(base.Ui32((v463^base.I32_rotr(v463, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v463, v397)
											v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 12, 4))) = int32(base.Ui32((v475^base.I32_rotr(v475, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v475, v397)
											v491 = int32(0)
											v495, v495__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
											v498, v498__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
											v488, v488__h, v492, v492__h = base.Simd_p_fx381(m, v383, v392, v15, v491, v495, v495__h, v498, v498__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 104, 4))) = v491
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 96, 8))) = int64(0)
											v506 = v491
										}
									}
								}
								v508 = v15 + int32(32)
								if v508 != 0 {
									v511 = base.AtomicFence(m)
									v513 = v508 & int32(3)
									if v513 == int32(0) {
										base.MemoryFill(m, v508, int32(0), int32(112))
									} else {
										v520 = int32(4) - v513
										if v520 != 0 {
											base.MemoryFill(m, v508, int32(0), v520)
										} else {
										}
										v523 = v508 + v520
										v524 = int32(0)
										base.MemoryFill(m, v523, v524, int32(108))
										if v513 == v524 {
										} else {
											if v513 == int32(0) {
											} else {
												base.MemoryFill(m, v523+int32(108), int32(0), v513)
											}
										}
									}
									v537 = base.AtomicFence(m)
								} else {
								}
								if v506 != 0 {
									v558 = int32(1)
								} else {
									if v291 == int32(0) {
										if v292 == int32(0) {
										} else {
											base.MemoryCopy(m, v289, v15, v292)
										}
									} else {
										v547 = int32(16)
										v551 = int32(0)
										v548, v548__h, v552, v552__h = base.Simd_p_fx51(m, v15, v547, v289, v551)
									}
									v558 = int32(0)
								}
							} else {
								v344 = F_wc_Sha256Update(m, v15+int32(32), l5, l6)
								mBase = m.M
								if v344 == int32(0) {
									v383 = v15 + int32(32)
									v385 = int32(-173)
									if v383 == int32(0) {
										v506 = v385
									} else {
										if v15 == int32(0) {
											v506 = v385
										} else {
											v390 = F_Sha256Final(m, v383)
											mBase = m.M
											if v390 != 0 {
												v506 = v390
											} else {
												v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 16, 4)))
												v392 = int32(16)
												v395 = int32(-16711936)
												v397 = int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 16, 4))) = int32(base.Ui32((v391^base.I32_rotr(v391, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v391, v397)
												v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 20, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 20, 4))) = int32(base.Ui32((v403^base.I32_rotr(v403, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v403, v397)
												v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 24, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 24, 4))) = int32(base.Ui32((v415^base.I32_rotr(v415, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v415, v397)
												v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 28, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 28, 4))) = int32(base.Ui32((v427^base.I32_rotr(v427, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v427, v397)
												v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4))) = int32(base.Ui32((v439^base.I32_rotr(v439, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v439, v397)
												v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 4, 4))) = int32(base.Ui32((v451^base.I32_rotr(v451, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v451, v397)
												v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 8, 4))) = int32(base.Ui32((v463^base.I32_rotr(v463, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v463, v397)
												v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 12, 4))) = int32(base.Ui32((v475^base.I32_rotr(v475, v392))&v395)>>(uint(v397)%32)) ^ base.I32_rotr(v475, v397)
												v491 = int32(0)
												v495, v495__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
												v498, v498__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
												v488, v488__h, v492, v492__h = base.Simd_p_fx381(m, v383, v392, v15, v491, v495, v495__h, v498, v498__h)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 104, 4))) = v491
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 96, 8))) = int64(0)
												v506 = v491
											}
										}
									}
									v508 = v15 + int32(32)
									if v508 != 0 {
										v511 = base.AtomicFence(m)
										v513 = v508 & int32(3)
										if v513 == int32(0) {
											base.MemoryFill(m, v508, int32(0), int32(112))
										} else {
											v520 = int32(4) - v513
											if v520 != 0 {
												base.MemoryFill(m, v508, int32(0), v520)
											} else {
											}
											v523 = v508 + v520
											v524 = int32(0)
											base.MemoryFill(m, v523, v524, int32(108))
											if v513 == v524 {
											} else {
												if v513 == int32(0) {
												} else {
													base.MemoryFill(m, v523+int32(108), int32(0), v513)
												}
											}
										}
										v537 = base.AtomicFence(m)
									} else {
									}
									if v506 != 0 {
										v558 = int32(1)
									} else {
										if v291 == int32(0) {
											if v292 == int32(0) {
											} else {
												base.MemoryCopy(m, v289, v15, v292)
											}
										} else {
											v547 = int32(16)
											v551 = int32(0)
											v548, v548__h, v552, v552__h = base.Simd_p_fx51(m, v15, v547, v289, v551)
										}
										v558 = int32(0)
									}
								} else {
									v349 = v15 + int32(32)
									if v349 != 0 {
										v352 = base.AtomicFence(m)
										v354 = v349 & int32(3)
										if v354 == int32(0) {
											base.MemoryFill(m, v349, int32(0), int32(112))
										} else {
											v361 = int32(4) - v354
											if v361 != 0 {
												base.MemoryFill(m, v349, int32(0), v361)
											} else {
											}
											v364 = v349 + v361
											v365 = int32(0)
											base.MemoryFill(m, v364, v365, int32(108))
											if v354 == v365 {
											} else {
												if v354 == int32(0) {
												} else {
													base.MemoryFill(m, v364+int32(108), int32(0), v354)
												}
											}
										}
										v378 = base.AtomicFence(m)
									} else {
									}
									v558 = v310
								}
							}
						}
					}
				}
			}
		}
		v562 = base.AtomicFence(m)
		v563, v563__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v15, int32(16), v563, v563__h)
		base.Simd_p_v128_store(m, v15, int32(0), v12, v12__h)
		v568 = base.AtomicFence(m)
		v571 = v558
	} else {
		v571 = v18
	}
	m.G0 = v15 + int32(160)
	return v571
}
func F_hash_get_key_for_sp_head(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	return v6
}

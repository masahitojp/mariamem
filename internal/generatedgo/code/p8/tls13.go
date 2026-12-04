package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_BuildTls13HandshakeHmac(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v69 int64
	_ = v69
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v95 int64
	_ = v95
	var v97 int32
	_ = v97
	var v109 int32
	_ = v109
	var v121 int32
	_ = v121
	var v133 int32
	_ = v133
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179, v179__h uint64
	_, _ = v179, v179__h
	var v182 int32
	_ = v182
	var v183, v183__h uint64
	_, _ = v183, v183__h
	var v186 int32
	_ = v186
	var v187, v187__h uint64
	_, _ = v187, v187__h
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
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
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	v9 = m.G0
	v11 = v9 - int32(560)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == int32(0) {
		v354 = v13
	} else {
		if l1 == int32(0) {
			v354 = v13
		} else {
			if l2 == int32(0) {
				v354 = v13
			} else {
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
				switch v20 - int32(4) {
				case 0:
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
					v27 = v25 + int32(556)
					v30 = m.G0
					v32 = v30 - int32(112)
					m.G0 = v32
					v34 = int32(-173)
					if v27 == int32(0) {
						v152 = v34
					} else {
						if l2 == int32(0) {
							v152 = v34
						} else {
							v39 = base.AtomicFence(m)
							base.MemoryCopy(m, v32, v27, int32(112))
							v42 = F_Sha256Final(m, v32)
							mBase = m.M
							if v42 == int32(0) {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
								v46 = int32(16)
								v49 = int32(-16711936)
								v51 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(base.Ui32((v45^base.I32_rotr(v45, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v45, v51)
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = int32(base.Ui32((v57^base.I32_rotr(v57, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v57, v51)
								v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v69
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = int32(base.Ui32((v71^base.I32_rotr(v71, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v71, v51)
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = int32(base.Ui32((v83^base.I32_rotr(v83, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v83, v51)
								v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8))) = v95
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4))) = int32(base.Ui32((v97^base.I32_rotr(v97, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v97, v51)
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4))) = int32(base.Ui32((v109^base.I32_rotr(v109, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v109, v51)
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 24, 4))) = int32(base.Ui32((v121^base.I32_rotr(v121, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v121, v51)
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4))) = int32(base.Ui32((v133^base.I32_rotr(v133, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v133, v51)
								base.Simd_p_fx145(m, v32, l2)
							} else {
							}
							v150 = base.AtomicFence(m)
							v152 = v42
						}
					}
					m.G0 = v32 + int32(112)
					v195 = int32(32)
					v196 = int32(6)
					v197 = v152
					if v197 != 0 {
						v354 = v197
					} else {
						v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
						v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
						if v11 == int32(0) {
							v208 = int32(-173)
						} else {
							v203 = int32(0)
							base.MemoryFill(m, v11, v203, int32(552))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 544, 4))) = v198
							v208 = v203
						}
						if v208 == int32(0) {
							v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
							v213 = F_wc_HmacSetKey_ex(m, v11, v196, l1, v211, int32(1))
							mBase = m.M
							if v213 != 0 {
								v337 = v213
							} else {
								v215 = int32(-173)
								if v11 == int32(0) {
									v245 = v215
									v247 = v245
								} else {
									if v195 != 0 {
										v219 = l2
									} else {
										v219 = int32(1)
									}
									if v219 == int32(0) {
										v245 = v215
										v247 = v245
									} else {
										v222 = int32(0)
										if v195 == v222 {
											v245 = v222
											v247 = v245
										} else {
											v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))))
											if v225 == int32(0) {
												v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
												v231 = F_HmacKeyHashUpdate(m, v228, v11, v11+int32(224))
												mBase = m.M
												if v231 != 0 {
													v245 = v231
													v247 = v245
												} else {
													v232 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v232)
													v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
													switch v236 - int32(3) {
													case 0:
														v239 = F_wc_Md5Update(m, v11, l2, v195)
														mBase = m.M
														v247 = v239
													case 1:
														v240 = F_wc_ShaUpdate(m, v11, l2, v195)
														mBase = m.M
														v247 = v240
													case 2:
														v241 = F_wc_Sha256Update(m, v11, l2, v195)
														mBase = m.M
														v247 = v241
													case 3:
														v242 = F_wc_Sha256Update(m, v11, l2, v195)
														mBase = m.M
														v247 = v242
													case 4:
														v243 = F_wc_Sha512Update(m, v11, l2, v195)
														mBase = m.M
														v247 = v243
													case 5:
														v244 = F_wc_Sha512Update(m, v11, l2, v195)
														mBase = m.M
														v245 = v244
														v247 = v245
													default:
														v245 = int32(0)
														v247 = v245
													}
												}
											} else {
												v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
												switch v236 - int32(3) {
												case 0:
													v239 = F_wc_Md5Update(m, v11, l2, v195)
													mBase = m.M
													v247 = v239
												case 1:
													v240 = F_wc_ShaUpdate(m, v11, l2, v195)
													mBase = m.M
													v247 = v240
												case 2:
													v241 = F_wc_Sha256Update(m, v11, l2, v195)
													mBase = m.M
													v247 = v241
												case 3:
													v242 = F_wc_Sha256Update(m, v11, l2, v195)
													mBase = m.M
													v247 = v242
												case 4:
													v243 = F_wc_Sha512Update(m, v11, l2, v195)
													mBase = m.M
													v247 = v243
												case 5:
													v244 = F_wc_Sha512Update(m, v11, l2, v195)
													mBase = m.M
													v245 = v244
													v247 = v245
												default:
													v245 = int32(0)
													v247 = v245
												}
											}
										}
									}
								}
								if v247 != 0 {
									v337 = v247
								} else {
									v250 = int32(-173)
									if v11 == int32(0) {
										v335 = v250
									} else {
										if l2 == int32(0) {
											v335 = v250
										} else {
											v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))))
											if v255 == int32(0) {
												v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
												v261 = F_HmacKeyHashUpdate(m, v258, v11, v11+int32(224))
												mBase = m.M
												if v261 != 0 {
													v335 = v261
												} else {
													v262 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v262)
													v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
													switch v266 - int32(3) {
													case 0:
														v270 = v11 + int32(480)
														v271 = F_wc_Md5Final(m, v11, v270)
														mBase = m.M
														if v271 != 0 {
															v335 = v271
														} else {
															v275 = F_wc_Md5Update(m, v11, v11+int32(352), int32(64))
															mBase = m.M
															if v275 != 0 {
																v335 = v275
															} else {
																v277 = F_wc_Md5Update(m, v11, v270, int32(16))
																mBase = m.M
																if v277 != 0 {
																	v335 = v277
																} else {
																	v278 = F_wc_Md5Final(m, v11, l2)
																	mBase = m.M
																	v331 = v278
																	if v331 != 0 {
																		v335 = v331
																	} else {
																		v332 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																		v335 = v332
																	}
																}
															}
														}
													case 1:
														v280 = v11 + int32(480)
														v281 = F_wc_ShaFinal(m, v11, v280)
														mBase = m.M
														if v281 != 0 {
															v335 = v281
														} else {
															v285 = F_wc_ShaUpdate(m, v11, v11+int32(352), int32(64))
															mBase = m.M
															if v285 != 0 {
																v335 = v285
															} else {
																v287 = F_wc_ShaUpdate(m, v11, v280, int32(20))
																mBase = m.M
																if v287 != 0 {
																	v335 = v287
																} else {
																	v288 = F_wc_ShaFinal(m, v11, l2)
																	mBase = m.M
																	v331 = v288
																	if v331 != 0 {
																		v335 = v331
																	} else {
																		v332 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																		v335 = v332
																	}
																}
															}
														}
													case 2:
														v290 = v11 + int32(480)
														v291 = F_wc_Sha224Final(m, v11, v290)
														mBase = m.M
														if v291 != 0 {
															v335 = v291
														} else {
															v295 = F_wc_Sha256Update(m, v11, v11+int32(352), int32(64))
															mBase = m.M
															if v295 != 0 {
																v335 = v295
															} else {
																v297 = F_wc_Sha256Update(m, v11, v290, int32(28))
																mBase = m.M
																if v297 != 0 {
																	v335 = v297
																} else {
																	v298 = F_wc_Sha224Final(m, v11, l2)
																	mBase = m.M
																	v331 = v298
																	if v331 != 0 {
																		v335 = v331
																	} else {
																		v332 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																		v335 = v332
																	}
																}
															}
														}
													case 3:
														v300 = v11 + int32(480)
														v301 = F_wc_Sha256Final(m, v11, v300)
														mBase = m.M
														if v301 != 0 {
															v335 = v301
														} else {
															v305 = F_wc_Sha256Update(m, v11, v11+int32(352), int32(64))
															mBase = m.M
															if v305 != 0 {
																v335 = v305
															} else {
																v307 = F_wc_Sha256Update(m, v11, v300, int32(32))
																mBase = m.M
																if v307 != 0 {
																	v335 = v307
																} else {
																	v308 = F_wc_Sha256Final(m, v11, l2)
																	mBase = m.M
																	v331 = v308
																	if v331 != 0 {
																		v335 = v331
																	} else {
																		v332 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																		v335 = v332
																	}
																}
															}
														}
													case 4:
														v310 = v11 + int32(480)
														v311 = F_wc_Sha384Final(m, v11, v310)
														mBase = m.M
														if v311 != 0 {
															v335 = v311
														} else {
															v315 = F_wc_Sha512Update(m, v11, v11+int32(352), int32(128))
															mBase = m.M
															if v315 != 0 {
																v335 = v315
															} else {
																v317 = F_wc_Sha512Update(m, v11, v310, int32(48))
																mBase = m.M
																if v317 != 0 {
																	v335 = v317
																} else {
																	v318 = F_wc_Sha384Final(m, v11, l2)
																	mBase = m.M
																	v331 = v318
																	if v331 != 0 {
																		v335 = v331
																	} else {
																		v332 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																		v335 = v332
																	}
																}
															}
														}
													case 5:
														v320 = v11 + int32(480)
														v321 = F_wc_Sha512Final(m, v11, v320)
														mBase = m.M
														if v321 != 0 {
															v335 = v321
														} else {
															v325 = F_wc_Sha512Update(m, v11, v11+int32(352), int32(128))
															mBase = m.M
															if v325 != 0 {
																v335 = v325
															} else {
																v327 = F_wc_Sha512Update(m, v11, v320, int32(64))
																mBase = m.M
																if v327 != 0 {
																	v335 = v327
																} else {
																	v328 = F_wc_Sha512Final(m, v11, l2)
																	mBase = m.M
																	v331 = v328
																	if v331 != 0 {
																		v335 = v331
																	} else {
																		v332 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																		v335 = v332
																	}
																}
															}
														}
													default:
														v335 = int32(-173)
													}
												}
											} else {
												v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
												switch v266 - int32(3) {
												case 0:
													v270 = v11 + int32(480)
													v271 = F_wc_Md5Final(m, v11, v270)
													mBase = m.M
													if v271 != 0 {
														v335 = v271
													} else {
														v275 = F_wc_Md5Update(m, v11, v11+int32(352), int32(64))
														mBase = m.M
														if v275 != 0 {
															v335 = v275
														} else {
															v277 = F_wc_Md5Update(m, v11, v270, int32(16))
															mBase = m.M
															if v277 != 0 {
																v335 = v277
															} else {
																v278 = F_wc_Md5Final(m, v11, l2)
																mBase = m.M
																v331 = v278
																if v331 != 0 {
																	v335 = v331
																} else {
																	v332 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																	v335 = v332
																}
															}
														}
													}
												case 1:
													v280 = v11 + int32(480)
													v281 = F_wc_ShaFinal(m, v11, v280)
													mBase = m.M
													if v281 != 0 {
														v335 = v281
													} else {
														v285 = F_wc_ShaUpdate(m, v11, v11+int32(352), int32(64))
														mBase = m.M
														if v285 != 0 {
															v335 = v285
														} else {
															v287 = F_wc_ShaUpdate(m, v11, v280, int32(20))
															mBase = m.M
															if v287 != 0 {
																v335 = v287
															} else {
																v288 = F_wc_ShaFinal(m, v11, l2)
																mBase = m.M
																v331 = v288
																if v331 != 0 {
																	v335 = v331
																} else {
																	v332 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																	v335 = v332
																}
															}
														}
													}
												case 2:
													v290 = v11 + int32(480)
													v291 = F_wc_Sha224Final(m, v11, v290)
													mBase = m.M
													if v291 != 0 {
														v335 = v291
													} else {
														v295 = F_wc_Sha256Update(m, v11, v11+int32(352), int32(64))
														mBase = m.M
														if v295 != 0 {
															v335 = v295
														} else {
															v297 = F_wc_Sha256Update(m, v11, v290, int32(28))
															mBase = m.M
															if v297 != 0 {
																v335 = v297
															} else {
																v298 = F_wc_Sha224Final(m, v11, l2)
																mBase = m.M
																v331 = v298
																if v331 != 0 {
																	v335 = v331
																} else {
																	v332 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																	v335 = v332
																}
															}
														}
													}
												case 3:
													v300 = v11 + int32(480)
													v301 = F_wc_Sha256Final(m, v11, v300)
													mBase = m.M
													if v301 != 0 {
														v335 = v301
													} else {
														v305 = F_wc_Sha256Update(m, v11, v11+int32(352), int32(64))
														mBase = m.M
														if v305 != 0 {
															v335 = v305
														} else {
															v307 = F_wc_Sha256Update(m, v11, v300, int32(32))
															mBase = m.M
															if v307 != 0 {
																v335 = v307
															} else {
																v308 = F_wc_Sha256Final(m, v11, l2)
																mBase = m.M
																v331 = v308
																if v331 != 0 {
																	v335 = v331
																} else {
																	v332 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																	v335 = v332
																}
															}
														}
													}
												case 4:
													v310 = v11 + int32(480)
													v311 = F_wc_Sha384Final(m, v11, v310)
													mBase = m.M
													if v311 != 0 {
														v335 = v311
													} else {
														v315 = F_wc_Sha512Update(m, v11, v11+int32(352), int32(128))
														mBase = m.M
														if v315 != 0 {
															v335 = v315
														} else {
															v317 = F_wc_Sha512Update(m, v11, v310, int32(48))
															mBase = m.M
															if v317 != 0 {
																v335 = v317
															} else {
																v318 = F_wc_Sha384Final(m, v11, l2)
																mBase = m.M
																v331 = v318
																if v331 != 0 {
																	v335 = v331
																} else {
																	v332 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																	v335 = v332
																}
															}
														}
													}
												case 5:
													v320 = v11 + int32(480)
													v321 = F_wc_Sha512Final(m, v11, v320)
													mBase = m.M
													if v321 != 0 {
														v335 = v321
													} else {
														v325 = F_wc_Sha512Update(m, v11, v11+int32(352), int32(128))
														mBase = m.M
														if v325 != 0 {
															v335 = v325
														} else {
															v327 = F_wc_Sha512Update(m, v11, v320, int32(64))
															mBase = m.M
															if v327 != 0 {
																v335 = v327
															} else {
																v328 = F_wc_Sha512Final(m, v11, l2)
																mBase = m.M
																v331 = v328
																if v331 != 0 {
																	v335 = v331
																} else {
																	v332 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																	v335 = v332
																}
															}
														}
													}
												default:
													v335 = int32(-173)
												}
											}
										}
									}
									v337 = v335
								}
							}
							if v11 != 0 {
								v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
								switch v338 - int32(5) {
								case 0:
									F_wc_Sha224Free(m, v11)
									mBase = m.M
								case 1:
									F_wc_Sha224Free(m, v11)
									mBase = m.M
								case 2:
									F_wc_Sha512Free(m, v11)
									mBase = m.M
								case 3:
									F_wc_Sha512Free(m, v11)
									mBase = m.M
								default:
								}
								v345 = base.AtomicFence(m)
								base.MemoryFill(m, v11, int32(0), int32(552))
								v349 = base.AtomicFence(m)
							} else {
							}
							v350 = v337
						} else {
							v350 = v208
						}
						if l3 == int32(0) {
							v354 = v350
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v195
							v354 = v350
						}
					}
				case 1:
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
					v160 = v158 + int32(672)
					v163 = m.G0
					v165 = v163 - int32(224)
					m.G0 = v165
					v167 = int32(-173)
					if v160 == int32(0) {
						v191 = v167
					} else {
						if l2 == int32(0) {
							v191 = v167
						} else {
							v172 = base.AtomicFence(m)
							base.MemoryCopy(m, v165, v160, int32(224))
							v175 = F_Sha512Final(m, v165)
							mBase = m.M
							if v175 == int32(0) {
								v178 = int32(32)
								v182 = int32(16)
								v186 = int32(0)
								base.Simd_p_fx38(m, v165, l2)
							} else {
							}
							v190 = base.AtomicFence(m)
							v191 = v175
						}
					}
					m.G0 = v165 + int32(224)
					v195 = int32(48)
					v196 = int32(7)
					v197 = v191
					if v197 != 0 {
						v354 = v197
					} else {
						v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
						v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
						if v11 == int32(0) {
							v208 = int32(-173)
						} else {
							v203 = int32(0)
							base.MemoryFill(m, v11, v203, int32(552))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 544, 4))) = v198
							v208 = v203
						}
						if v208 == int32(0) {
							v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
							v213 = F_wc_HmacSetKey_ex(m, v11, v196, l1, v211, int32(1))
							mBase = m.M
							if v213 != 0 {
								v337 = v213
							} else {
								v215 = int32(-173)
								if v11 == int32(0) {
									v245 = v215
									v247 = v245
								} else {
									if v195 != 0 {
										v219 = l2
									} else {
										v219 = int32(1)
									}
									if v219 == int32(0) {
										v245 = v215
										v247 = v245
									} else {
										v222 = int32(0)
										if v195 == v222 {
											v245 = v222
											v247 = v245
										} else {
											v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))))
											if v225 == int32(0) {
												v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
												v231 = F_HmacKeyHashUpdate(m, v228, v11, v11+int32(224))
												mBase = m.M
												if v231 != 0 {
													v245 = v231
													v247 = v245
												} else {
													v232 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v232)
													v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
													switch v236 - int32(3) {
													case 0:
														v239 = F_wc_Md5Update(m, v11, l2, v195)
														mBase = m.M
														v247 = v239
													case 1:
														v240 = F_wc_ShaUpdate(m, v11, l2, v195)
														mBase = m.M
														v247 = v240
													case 2:
														v241 = F_wc_Sha256Update(m, v11, l2, v195)
														mBase = m.M
														v247 = v241
													case 3:
														v242 = F_wc_Sha256Update(m, v11, l2, v195)
														mBase = m.M
														v247 = v242
													case 4:
														v243 = F_wc_Sha512Update(m, v11, l2, v195)
														mBase = m.M
														v247 = v243
													case 5:
														v244 = F_wc_Sha512Update(m, v11, l2, v195)
														mBase = m.M
														v245 = v244
														v247 = v245
													default:
														v245 = int32(0)
														v247 = v245
													}
												}
											} else {
												v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
												switch v236 - int32(3) {
												case 0:
													v239 = F_wc_Md5Update(m, v11, l2, v195)
													mBase = m.M
													v247 = v239
												case 1:
													v240 = F_wc_ShaUpdate(m, v11, l2, v195)
													mBase = m.M
													v247 = v240
												case 2:
													v241 = F_wc_Sha256Update(m, v11, l2, v195)
													mBase = m.M
													v247 = v241
												case 3:
													v242 = F_wc_Sha256Update(m, v11, l2, v195)
													mBase = m.M
													v247 = v242
												case 4:
													v243 = F_wc_Sha512Update(m, v11, l2, v195)
													mBase = m.M
													v247 = v243
												case 5:
													v244 = F_wc_Sha512Update(m, v11, l2, v195)
													mBase = m.M
													v245 = v244
													v247 = v245
												default:
													v245 = int32(0)
													v247 = v245
												}
											}
										}
									}
								}
								if v247 != 0 {
									v337 = v247
								} else {
									v250 = int32(-173)
									if v11 == int32(0) {
										v335 = v250
									} else {
										if l2 == int32(0) {
											v335 = v250
										} else {
											v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))))
											if v255 == int32(0) {
												v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
												v261 = F_HmacKeyHashUpdate(m, v258, v11, v11+int32(224))
												mBase = m.M
												if v261 != 0 {
													v335 = v261
												} else {
													v262 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v262)
													v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
													switch v266 - int32(3) {
													case 0:
														v270 = v11 + int32(480)
														v271 = F_wc_Md5Final(m, v11, v270)
														mBase = m.M
														if v271 != 0 {
															v335 = v271
														} else {
															v275 = F_wc_Md5Update(m, v11, v11+int32(352), int32(64))
															mBase = m.M
															if v275 != 0 {
																v335 = v275
															} else {
																v277 = F_wc_Md5Update(m, v11, v270, int32(16))
																mBase = m.M
																if v277 != 0 {
																	v335 = v277
																} else {
																	v278 = F_wc_Md5Final(m, v11, l2)
																	mBase = m.M
																	v331 = v278
																	if v331 != 0 {
																		v335 = v331
																	} else {
																		v332 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																		v335 = v332
																	}
																}
															}
														}
													case 1:
														v280 = v11 + int32(480)
														v281 = F_wc_ShaFinal(m, v11, v280)
														mBase = m.M
														if v281 != 0 {
															v335 = v281
														} else {
															v285 = F_wc_ShaUpdate(m, v11, v11+int32(352), int32(64))
															mBase = m.M
															if v285 != 0 {
																v335 = v285
															} else {
																v287 = F_wc_ShaUpdate(m, v11, v280, int32(20))
																mBase = m.M
																if v287 != 0 {
																	v335 = v287
																} else {
																	v288 = F_wc_ShaFinal(m, v11, l2)
																	mBase = m.M
																	v331 = v288
																	if v331 != 0 {
																		v335 = v331
																	} else {
																		v332 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																		v335 = v332
																	}
																}
															}
														}
													case 2:
														v290 = v11 + int32(480)
														v291 = F_wc_Sha224Final(m, v11, v290)
														mBase = m.M
														if v291 != 0 {
															v335 = v291
														} else {
															v295 = F_wc_Sha256Update(m, v11, v11+int32(352), int32(64))
															mBase = m.M
															if v295 != 0 {
																v335 = v295
															} else {
																v297 = F_wc_Sha256Update(m, v11, v290, int32(28))
																mBase = m.M
																if v297 != 0 {
																	v335 = v297
																} else {
																	v298 = F_wc_Sha224Final(m, v11, l2)
																	mBase = m.M
																	v331 = v298
																	if v331 != 0 {
																		v335 = v331
																	} else {
																		v332 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																		v335 = v332
																	}
																}
															}
														}
													case 3:
														v300 = v11 + int32(480)
														v301 = F_wc_Sha256Final(m, v11, v300)
														mBase = m.M
														if v301 != 0 {
															v335 = v301
														} else {
															v305 = F_wc_Sha256Update(m, v11, v11+int32(352), int32(64))
															mBase = m.M
															if v305 != 0 {
																v335 = v305
															} else {
																v307 = F_wc_Sha256Update(m, v11, v300, int32(32))
																mBase = m.M
																if v307 != 0 {
																	v335 = v307
																} else {
																	v308 = F_wc_Sha256Final(m, v11, l2)
																	mBase = m.M
																	v331 = v308
																	if v331 != 0 {
																		v335 = v331
																	} else {
																		v332 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																		v335 = v332
																	}
																}
															}
														}
													case 4:
														v310 = v11 + int32(480)
														v311 = F_wc_Sha384Final(m, v11, v310)
														mBase = m.M
														if v311 != 0 {
															v335 = v311
														} else {
															v315 = F_wc_Sha512Update(m, v11, v11+int32(352), int32(128))
															mBase = m.M
															if v315 != 0 {
																v335 = v315
															} else {
																v317 = F_wc_Sha512Update(m, v11, v310, int32(48))
																mBase = m.M
																if v317 != 0 {
																	v335 = v317
																} else {
																	v318 = F_wc_Sha384Final(m, v11, l2)
																	mBase = m.M
																	v331 = v318
																	if v331 != 0 {
																		v335 = v331
																	} else {
																		v332 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																		v335 = v332
																	}
																}
															}
														}
													case 5:
														v320 = v11 + int32(480)
														v321 = F_wc_Sha512Final(m, v11, v320)
														mBase = m.M
														if v321 != 0 {
															v335 = v321
														} else {
															v325 = F_wc_Sha512Update(m, v11, v11+int32(352), int32(128))
															mBase = m.M
															if v325 != 0 {
																v335 = v325
															} else {
																v327 = F_wc_Sha512Update(m, v11, v320, int32(64))
																mBase = m.M
																if v327 != 0 {
																	v335 = v327
																} else {
																	v328 = F_wc_Sha512Final(m, v11, l2)
																	mBase = m.M
																	v331 = v328
																	if v331 != 0 {
																		v335 = v331
																	} else {
																		v332 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																		v335 = v332
																	}
																}
															}
														}
													default:
														v335 = int32(-173)
													}
												}
											} else {
												v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
												switch v266 - int32(3) {
												case 0:
													v270 = v11 + int32(480)
													v271 = F_wc_Md5Final(m, v11, v270)
													mBase = m.M
													if v271 != 0 {
														v335 = v271
													} else {
														v275 = F_wc_Md5Update(m, v11, v11+int32(352), int32(64))
														mBase = m.M
														if v275 != 0 {
															v335 = v275
														} else {
															v277 = F_wc_Md5Update(m, v11, v270, int32(16))
															mBase = m.M
															if v277 != 0 {
																v335 = v277
															} else {
																v278 = F_wc_Md5Final(m, v11, l2)
																mBase = m.M
																v331 = v278
																if v331 != 0 {
																	v335 = v331
																} else {
																	v332 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																	v335 = v332
																}
															}
														}
													}
												case 1:
													v280 = v11 + int32(480)
													v281 = F_wc_ShaFinal(m, v11, v280)
													mBase = m.M
													if v281 != 0 {
														v335 = v281
													} else {
														v285 = F_wc_ShaUpdate(m, v11, v11+int32(352), int32(64))
														mBase = m.M
														if v285 != 0 {
															v335 = v285
														} else {
															v287 = F_wc_ShaUpdate(m, v11, v280, int32(20))
															mBase = m.M
															if v287 != 0 {
																v335 = v287
															} else {
																v288 = F_wc_ShaFinal(m, v11, l2)
																mBase = m.M
																v331 = v288
																if v331 != 0 {
																	v335 = v331
																} else {
																	v332 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																	v335 = v332
																}
															}
														}
													}
												case 2:
													v290 = v11 + int32(480)
													v291 = F_wc_Sha224Final(m, v11, v290)
													mBase = m.M
													if v291 != 0 {
														v335 = v291
													} else {
														v295 = F_wc_Sha256Update(m, v11, v11+int32(352), int32(64))
														mBase = m.M
														if v295 != 0 {
															v335 = v295
														} else {
															v297 = F_wc_Sha256Update(m, v11, v290, int32(28))
															mBase = m.M
															if v297 != 0 {
																v335 = v297
															} else {
																v298 = F_wc_Sha224Final(m, v11, l2)
																mBase = m.M
																v331 = v298
																if v331 != 0 {
																	v335 = v331
																} else {
																	v332 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																	v335 = v332
																}
															}
														}
													}
												case 3:
													v300 = v11 + int32(480)
													v301 = F_wc_Sha256Final(m, v11, v300)
													mBase = m.M
													if v301 != 0 {
														v335 = v301
													} else {
														v305 = F_wc_Sha256Update(m, v11, v11+int32(352), int32(64))
														mBase = m.M
														if v305 != 0 {
															v335 = v305
														} else {
															v307 = F_wc_Sha256Update(m, v11, v300, int32(32))
															mBase = m.M
															if v307 != 0 {
																v335 = v307
															} else {
																v308 = F_wc_Sha256Final(m, v11, l2)
																mBase = m.M
																v331 = v308
																if v331 != 0 {
																	v335 = v331
																} else {
																	v332 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																	v335 = v332
																}
															}
														}
													}
												case 4:
													v310 = v11 + int32(480)
													v311 = F_wc_Sha384Final(m, v11, v310)
													mBase = m.M
													if v311 != 0 {
														v335 = v311
													} else {
														v315 = F_wc_Sha512Update(m, v11, v11+int32(352), int32(128))
														mBase = m.M
														if v315 != 0 {
															v335 = v315
														} else {
															v317 = F_wc_Sha512Update(m, v11, v310, int32(48))
															mBase = m.M
															if v317 != 0 {
																v335 = v317
															} else {
																v318 = F_wc_Sha384Final(m, v11, l2)
																mBase = m.M
																v331 = v318
																if v331 != 0 {
																	v335 = v331
																} else {
																	v332 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																	v335 = v332
																}
															}
														}
													}
												case 5:
													v320 = v11 + int32(480)
													v321 = F_wc_Sha512Final(m, v11, v320)
													mBase = m.M
													if v321 != 0 {
														v335 = v321
													} else {
														v325 = F_wc_Sha512Update(m, v11, v11+int32(352), int32(128))
														mBase = m.M
														if v325 != 0 {
															v335 = v325
														} else {
															v327 = F_wc_Sha512Update(m, v11, v320, int32(64))
															mBase = m.M
															if v327 != 0 {
																v335 = v327
															} else {
																v328 = F_wc_Sha512Final(m, v11, l2)
																mBase = m.M
																v331 = v328
																if v331 != 0 {
																	v335 = v331
																} else {
																	v332 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 549, 1))) = uint8(v332)
																	v335 = v332
																}
															}
														}
													}
												default:
													v335 = int32(-173)
												}
											}
										}
									}
									v337 = v335
								}
							}
							if v11 != 0 {
								v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 1))))
								switch v338 - int32(5) {
								case 0:
									F_wc_Sha224Free(m, v11)
									mBase = m.M
								case 1:
									F_wc_Sha224Free(m, v11)
									mBase = m.M
								case 2:
									F_wc_Sha512Free(m, v11)
									mBase = m.M
								case 3:
									F_wc_Sha512Free(m, v11)
									mBase = m.M
								default:
								}
								v345 = base.AtomicFence(m)
								base.MemoryFill(m, v11, int32(0), int32(552))
								v349 = base.AtomicFence(m)
							} else {
							}
							v350 = v337
						} else {
							v350 = v208
						}
						if l3 == int32(0) {
							v354 = v350
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v195
							v354 = v350
						}
					}
				default:
					v354 = v13
				}
			}
		}
	}
	m.G0 = v11 + int32(560)
	return v354
}
func F_SendTls13ServerHello(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206, v206__h uint64
	_, _ = v206, v206__h
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245, v245__h uint64
	_, _ = v245, v245__h
	var v250, v250__h uint64
	_, _ = v250, v250__h
	var v254 int32
	_ = v254
	var v256, v256__h uint64
	_, _ = v256, v256__h
	var v260, v260__h uint64
	_, _ = v260, v260__h
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v428 int32
	_ = v428
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	v8 = m.G0
	v10 = v8 - int32(192)
	m.G0 = v10
	if l1 == int32(6) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v10 + int32(192)
	return v492
L2:
	;
	v492 = int32(-173)
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 188, 4))) = int32(254)
	v18 = F_BuildCertHashes(m, l0, v10+int32(8))
	mBase = m.M
	if v18 != 0 {
		v47 = v18
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v55 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v55)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 100, 1))))
	v60 = v58 + int32(38)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 2))) = uint16(v60)
	v63 = v10 + int32(8)
	v64 = int32(0)
	v68 = m.G0
	v70 = v68 - int32(32)
	m.G0 = v70
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 30, 2))) = uint16(v64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 1))) = uint8(v64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 8))) = int64(0)
	switch l1 - int32(2) {
	case 0:
		goto L33
	default:
		goto L25
	case 4:
		goto L30
	case 6:
		goto L32
	case 9:
		goto L31
	}
L6:
	;
	if v47 < int32(0) {
		v492 = v47
		goto L1
	} else {
		goto L19
	}
L7:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v21 - int32(4) {
	case 0:
		goto L11
	case 1:
		v26 = v10 + int32(76)
		goto L10
	default:
		goto L9
	}
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 191, 1))) = uint8(v32)
	v34 = F_InitHandshakeHashes(m, l0)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	if v28 != 0 {
		goto L2
	} else {
		goto L12
	}
L10:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v31 = v26
	v32 = v27
	goto L8
L11:
	;
	v26 = v10 + int32(44)
	goto L10
L12:
	;
	v29 = int32(0)
	v31 = v29
	v32 = v29
	goto L8
L13:
	;
	return int32(0)
L14:
	;
	if v34 != 0 {
		v47 = v34
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v41 = F_HashRaw(m, l0, v10+int32(188), int32(4))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	if v41 != 0 {
		v47 = v41
		goto L6
	} else {
		goto L17
	}
L17:
	;
	v45 = F_HashRaw(m, l0, v31, v32&int32(255))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v47 = v45
	goto L6
L19:
	;
	goto L5
L20:
	;
	if v183 != 0 {
		v492 = v183
		goto L1
	} else {
		goto L52
	}
L21:
	;
	m.G0 = v70 + int32(32)
	goto L20
L22:
	;
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 2))))
	v180 = v178 + v179
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 2))) = uint16(v180)
	v183 = int32(0)
	goto L21
L23:
	;
	v178 = v169 + int32(2)
	goto L22
L24:
	;
	v148 = F_IsTLS(m, l0)
	mBase = m.M
	if v148 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L25:
	;
	if l1 != int32(2) {
		v145 = v64
		goto L24
	} else {
		goto L41
	}
L26:
	;
	v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 14, 2))) = uint16(v113)
	v117 = F_IsAtLeastTLSv1_3(m, v70+int32(14))
	mBase = m.M
	if v117 != 0 {
		goto L38
	} else {
		goto L39
	}
L27:
	;
	if v82 == int32(19) {
		goto L26
	} else {
		goto L37
	}
L28:
	;
	if int32(1)<<(uint(v84)%32)&int32(69633) != 0 {
		goto L26
	} else {
		goto L36
	}
L29:
	;
	if l0 == int32(0) {
		v169 = v64
		goto L23
	} else {
		goto L35
	}
L30:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 8))) = int64(-1)
	v99 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 1))) = uint8(v99)
	v101 = int32(63479)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 21, 2))) = uint16(v101)
	goto L29
L31:
	;
	v93 = int32(223)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 1))) = uint8(v93)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 17, 8))) = int64(-1)
	goto L29
L32:
	;
	v87 = int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 23, 1))) = uint8(v87)
	v89 = int32(2056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 21, 2))) = uint16(v89)
	v91 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 17, 1))) = uint8(v91)
	goto L29
L33:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(817))), 0, 1))))
	v84 = v82 - int32(192)
	if base.Ui32(v84) <= base.Ui32(int32(16)) {
		goto L28
	} else {
		goto L34
	}
L34:
	;
	goto L27
L35:
	;
	v145 = v64
	goto L24
L36:
	;
	goto L27
L37:
	;
	v111 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 17, 1))) = uint8(v111)
	goto L26
L38:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 8))) = int64(-1)
	v120 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 1))) = uint8(v120)
	v122 = int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 21, 1))) = uint8(v122)
	v126 = v122
	goto L40
L39:
	;
	v126 = int32(8)
	goto L40
L40:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 22, 1))) = uint8(v126)
	goto L25
L41:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	if v132&int32(16384) == int32(0) {
		v145 = v64
		goto L24
	} else {
		goto L42
	}
L42:
	;
	v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 2))) = uint16(v137)
	v141 = F_IsAtLeastTLSv1_3(m, v70+int32(12))
	mBase = m.M
	if v141 != 0 {
		v145 = v64
		goto L24
	} else {
		goto L43
	}
L43:
	;
	v142 = int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 30, 2))) = uint16(v142)
	v145 = v142
	goto L24
L44:
	;
	if l1 != int32(2) {
		v169 = v162
		goto L23
	} else {
		goto L50
	}
L45:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v151 != int32(254) {
		v162 = v145
		goto L44
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	v159 = F_TLSX_GetSize(m, v154, v70+int32(16), l1, v70+int32(30))
	mBase = m.M
	if v159 != 0 {
		v183 = v159
		goto L21
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	v160 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 30, 2))))
	v162 = v160
	goto L44
L50:
	;
	v165 = int32(0)
	if v162 == v165 {
		v178 = v165
		goto L22
	} else {
		goto L51
	}
L51:
	;
	v169 = v162
	goto L23
L52:
	;
	v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 2))))
	v192 = v190 + int32(9)
	v193 = F_CheckAvailableSize(m, l0, v192)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L13
	} else {
		goto L53
	}
L53:
	;
	if v193 != 0 {
		v492 = v193
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v199 = v195 + (v196 + v197)
	goto L55
L55:
	;
	v200 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 2))))
	v201 = int32(22)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v201)
	v205 = int32(0)
	v206, v206__h = base.Simd_p_v128_load8_lane(m, l0, int32(494), v205, 0x200000300, 0x0)
	v208 = v200 + int32(4)
	v209 = int32(8)
	v213 = int32(3)
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(v206, v206__h, int32(2), int32(base.Ui32(v208)>>(uint(v209)%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, v213, v208)
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v200)>>(uint(v209)%32)))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v200)
	base.Simd_p_v128_store64_lane(m, v199, int32(1), v205, __sv1, __sv1__h)
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 9, 1))) = uint8(v224)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v228&int32(4194304) != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v231 = int32(-3)
	goto L58
L57:
	;
	v231 = v213
	goto L58
L58:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 10, 1))) = uint8(v231)
	if l1 == int32(2) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	base.Simd_p_fx997(m, v199, v254)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 100, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 43, 1))) = uint8(v264)
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 100, 1))))
	if v267 != 0 {
		goto L65
	} else {
		goto L66
	}
L60:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v239 = F_wc_RNG_GenerateBlock(m, v235, v199+int32(11), int32(32))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L13
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v244 = int32(0)
	base.Simd_p_fx998(m, v199)
	goto L59
L63:
	;
	if v239 == int32(0) {
		goto L59
	} else {
		goto L64
	}
L64:
	;
	v492 = v239
	goto L1
L65:
	;
	if v267 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	v278 = int32(44)
	goto L67
L67:
	;
	v279 = v278 + v199
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 1))) = uint8(v280)
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
	v283 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 2, 1))) = uint8(v283)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 1, 1))) = uint8(v282)
	v287 = v279 + int32(3)
	v293 = m.G0
	v295 = v293 - int32(32)
	m.G0 = v295
	if l0 == v283 {
		goto L74
	} else {
		goto L75
	}
L68:
	;
	base.MemoryCopy(m, v199+int32(44), v266+int32(68), v267)
	goto L70
L69:
	;
	goto L70
L70:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 100, 1))))
	v278 = v274 + int32(44)
	goto L67
L71:
	;
	if v428 != 0 {
		v492 = v428
		goto L1
	} else {
		goto L105
	}
L72:
	;
	m.G0 = v295 + int32(32)
	goto L71
L73:
	;
	v428 = v372
	goto L72
L74:
	;
	v428 = v283
	goto L72
L75:
	;
	v300 = F_IsTLS(m, l0)
	mBase = m.M
	if v300 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v306 = base.B2i32(v303 == int32(254))
	goto L78
L77:
	;
	v306 = int32(1)
	goto L78
L78:
	;
	if v287 == int32(0) {
		goto L74
	} else {
		goto L79
	}
L79:
	;
	if v306 == int32(0) {
		goto L74
	} else {
		goto L80
	}
L80:
	;
	v311 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 24, 1))) = uint8(v311)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 16, 8))) = int64(0)
	switch l1 - int32(2) {
	case 0:
		goto L88
	default:
		goto L81
	case 4:
		goto L87
	case 6:
		goto L86
	case 9:
		goto L85
	}
L81:
	;
	v363 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 30, 2))) = uint16(v363)
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	v372 = F_TLSX_Write(m, v365, v279+int32(5), v295+int32(16), l1, v295+int32(30))
	mBase = m.M
	if v372 != 0 {
		goto L73
	} else {
		goto L95
	}
L82:
	;
	v348 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 14, 2))) = uint16(v348)
	v352 = F_IsAtLeastTLSv1_3(m, v295+int32(14))
	mBase = m.M
	if v352 != 0 {
		goto L92
	} else {
		goto L93
	}
L83:
	;
	if v319 == int32(19) {
		goto L82
	} else {
		goto L91
	}
L84:
	;
	if int32(1)<<(uint(v321)%32)&int32(69633) != 0 {
		goto L82
	} else {
		goto L90
	}
L85:
	;
	v336 = int32(223)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 16, 1))) = uint8(v336)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 17, 8))) = int64(-1)
	goto L81
L86:
	;
	v330 = int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 23, 1))) = uint8(v330)
	v332 = int32(2056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 21, 2))) = uint16(v332)
	v334 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 17, 1))) = uint8(v334)
	goto L81
L87:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 16, 8))) = int64(-1)
	v326 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 24, 1))) = uint8(v326)
	v328 = int32(63479)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 21, 2))) = uint16(v328)
	goto L81
L88:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(817))), 0, 1))))
	v321 = v319 - int32(192)
	if base.Ui32(v321) <= base.Ui32(int32(16)) {
		goto L84
	} else {
		goto L89
	}
L89:
	;
	goto L83
L90:
	;
	goto L83
L91:
	;
	v346 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 17, 1))) = uint8(v346)
	goto L82
L92:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 16, 8))) = int64(-1)
	v355 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 24, 1))) = uint8(v355)
	v357 = int32(63479)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 21, 2))) = uint16(v357)
	goto L81
L93:
	;
	goto L94
L94:
	;
	v359 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 22, 1))) = uint8(v359)
	goto L81
L95:
	;
	v374 = base.B2i32(l1 == int32(2))
	if l1 == int32(2) {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	if v374&base.B2i32(base.Ui32(v401&int32(65535)) < base.Ui32(int32(3))) != 0 {
		goto L74
	} else {
		goto L103
	}
L97:
	;
	v381 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 2))) = uint16(v381)
	v385 = F_IsAtLeastTLSv1_3(m, v295+int32(12))
	mBase = m.M
	v386 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 30, 2))))
	if v385 != 0 {
		v401 = v386
		goto L96
	} else {
		goto L102
	}
L98:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	if v377&int32(16384) != 0 {
		goto L97
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v380 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 30, 2))))
	v401 = v380
	goto L96
L101:
	;
	goto L100
L102:
	;
	v388 = int32(5888)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v386)), 0, 2))) = uint16(v388)
	v395 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+(v386+int32(2))&int32(65535))), 0, 2))) = uint16(v395)
	v401 = v386 + int32(4)
	goto L96
L103:
	;
	v408 = v401 - int32(2)
	v409 = int32(8)
	v415 = v408<<(uint(v409)%32) | int32(base.Ui32(v408&int32(65280))>>(uint(v409)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 2))) = uint16(v415)
	goto L74
L105:
	;
	if l1 == int32(6) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v434 != 0 {
		goto L111
	} else {
		goto L112
	}
L107:
	;
	goto L108
L108:
	;
	v459 = F_HashOutput(m, l0, v199, v192, int32(0))
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L13
	} else {
		goto L122
	}
L109:
	;
	v455 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 819, 2))) = uint16(v455)
	goto L108
L110:
	;
	if v446 == int32(0) {
		goto L109
	} else {
		goto L120
	}
L111:
	;
	v436 = v434
	goto L114
L112:
	;
	goto L113
L113:
	;
	v446 = int32(0)
	goto L110
L114:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
	if int32(51) == v438 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	goto L113
L116:
	;
	v446 = v436
	goto L110
L117:
	;
	goto L118
L118:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 16, 4)))
	if v440 != 0 {
		v436 = v440
		goto L114
	} else {
		goto L119
	}
L119:
	;
	goto L115
L120:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 4, 4)))
	if v449 == int32(0) {
		goto L109
	} else {
		goto L121
	}
L121:
	;
	v452 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4508, 2))) = uint16(v452)
	goto L109
L122:
	;
	if v459 != 0 {
		v492 = v459
		goto L1
	} else {
		goto L123
	}
L123:
	;
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 1))))
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
	if v462 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v468 = F_AddPacketInfo(m, l0, int32(8543017), int32(22), v199, v192, int32(1), int32(0), v467)
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L13
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v472 = base.B2i32(l1 != int32(2))
	if v472 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L127:
	;
	if v468 != 0 {
		v492 = v468
		goto L1
	} else {
		goto L128
	}
L128:
	;
	goto L126
L129:
	;
	v475 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v475)
	goto L131
L130:
	;
	goto L131
L131:
	;
	v477 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v477)
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v480 + v192
	if v472 == v477 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	if v485&int32(1024) != 0 {
		v492 = v477
		goto L1
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v488 = F_SendBuffered(m, l0)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L13
	} else {
		goto L136
	}
L135:
	;
	goto L134
L136:
	;
	v492 = v488
	goto L1
}

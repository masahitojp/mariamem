package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_d2i_ASN1_BIT_STRING(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v236 int32
	_ = v236
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v298, v298__h uint64
	_, _ = v298, v298__h
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 11, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v4
	if l1 == v4 {
		v336 = v4
		m.G0 = v11 + int32(16)
		return v336
	} else {
		if l2 == int32(0) {
			v336 = v4
			m.G0 = v11 + int32(16)
			return v336
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v23 == int32(0) {
				v336 = v4
				m.G0 = v11 + int32(16)
				return v336
			} else {
				v27 = v11 + int32(12)
				v29 = v11 + int32(11)
				v32 = int32(-173)
				if v23 == int32(0) {
					v50 = v32
				} else {
					if v27 == int32(0) {
						v50 = v32
					} else {
						if v29 == int32(0) {
							v50 = v32
						} else {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
							v42 = v40 + int32(1)
							if base.Ui32(l2) < base.Ui32(v42) {
								v50 = int32(-132)
							} else {
								v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v40)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v45)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v42
								v50 = int32(0)
							}
						}
					}
				}
				if v50 < int32(0) {
					v336 = v4
					m.G0 = v11 + int32(16)
					return v336
				} else {
					v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 11, 1))))
					if v54 != int32(3) {
						v336 = v4
						m.G0 = v11 + int32(16)
						return v336
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v59 = v11 + int32(12)
						v61 = v11 + int32(4)
						v62 = int32(0)
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v62
						v73 = int32(-132)
						v75 = v70 + int32(1)
						if base.Ui32(l2) < base.Ui32(v75) {
							v236 = v73
							v254 = v236
						} else {
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v70)), 0, 1))))
							v79 = base.I32_extend8_s(v78)
							if int32(0) <= v79 {
								v214 = v78
								v217 = v75
								if base.Ui32(l2) < base.Ui32(v214+v217) {
									v236 = int32(-132)
									v254 = v236
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v217
									if v214 == int32(0) {
										v254 = int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v214
										v236 = v214
										v254 = v236
									}
								}
							} else {
								v83 = v78 & int32(127)
								if v79 != int32(-128) {
									if v83 == int32(1) {
										v103 = v70 + int32(2)
										if base.Ui32(l2) < base.Ui32(v103) {
											v236 = v73
											v254 = v236
										} else {
											v105 = int32(128)
											v106 = v103
											v107 = int32(3)
											v108 = v78 & v107
											if base.Ui32(v107) <= base.Ui32(v83-int32(1)) {
												v115 = v78 & int32(124)
												v118 = v70 + v115 + int32(1)
												v123 = v115
												for {
													v132 = v123 - int32(4)
													if v132 != 0 {
														v123 = v132
														continue
													} else {
														break
													}
													break
												}
												v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v118-int32(4))), 0, 4)))
												v142 = int32(8)
												v146 = int32(base.Ui32((v136^base.I32_rotr(v136, int32(16)))&int32(-16711936))>>(uint(v142)%32)) ^ base.I32_rotr(v136, v142)
												if v108 == int32(0) {
													v186 = v146
												} else {
													v153 = v146
													v156 = v118
													v166 = v153
													v167 = v57 + v156
													v168 = v108
													for {
														v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
														v177 = v174 | v166<<(uint(int32(8))%32)
														v178 = int32(1)
														v181 = v168 - v178
														if v181 != 0 {
															v166 = v177
															v167 = v167 + v178
															v168 = v181
															continue
														} else {
															break
														}
														break
													}
													v186 = v177
												}
											} else {
												v153 = int32(0)
												v156 = v75
												v166 = v153
												v167 = v57 + v156
												v168 = v108
												for {
													v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
													v177 = v174 | v166<<(uint(int32(8))%32)
													v178 = int32(1)
													v181 = v168 - v178
													if v181 != 0 {
														v166 = v177
														v167 = v167 + v178
														v168 = v181
														continue
													} else {
														break
													}
													break
												}
												v186 = v177
											}
											v198 = v186
											v201 = v106
											v204 = v105
											v206 = int32(-140)
											if v198 < int32(0) {
												v236 = v206
												v254 = v236
											} else {
												if base.Ui32(v198) < base.Ui32(v204) {
													v236 = v206
													v254 = v236
												} else {
													v214 = v198
													v217 = v201
													if base.Ui32(l2) < base.Ui32(v214+v217) {
														v236 = int32(-132)
														v254 = v236
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v217
														if v214 == int32(0) {
															v254 = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v214
															v236 = v214
															v254 = v236
														}
													}
												}
											}
										}
									} else {
										if base.Ui32(int32(4)) < base.Ui32(v83) {
											v254 = int32(-140)
										} else {
											v97 = int32(1) << (uint(v83<<(uint(int32(3))%32)-int32(8)) % 32)
											v98 = v75 + v83
											if base.Ui32(l2) < base.Ui32(v98) {
												v236 = v73
												v254 = v236
											} else {
												if v83 != 0 {
													v105 = v97
													v106 = v98
													v107 = int32(3)
													v108 = v78 & v107
													if base.Ui32(v107) <= base.Ui32(v83-int32(1)) {
														v115 = v78 & int32(124)
														v118 = v70 + v115 + int32(1)
														v123 = v115
														for {
															v132 = v123 - int32(4)
															if v132 != 0 {
																v123 = v132
																continue
															} else {
																break
															}
															break
														}
														v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v118-int32(4))), 0, 4)))
														v142 = int32(8)
														v146 = int32(base.Ui32((v136^base.I32_rotr(v136, int32(16)))&int32(-16711936))>>(uint(v142)%32)) ^ base.I32_rotr(v136, v142)
														if v108 == int32(0) {
															v186 = v146
														} else {
															v153 = v146
															v156 = v118
															v166 = v153
															v167 = v57 + v156
															v168 = v108
															for {
																v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
																v177 = v174 | v166<<(uint(int32(8))%32)
																v178 = int32(1)
																v181 = v168 - v178
																if v181 != 0 {
																	v166 = v177
																	v167 = v167 + v178
																	v168 = v181
																	continue
																} else {
																	break
																}
																break
															}
															v186 = v177
														}
													} else {
														v153 = int32(0)
														v156 = v75
														v166 = v153
														v167 = v57 + v156
														v168 = v108
														for {
															v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
															v177 = v174 | v166<<(uint(int32(8))%32)
															v178 = int32(1)
															v181 = v168 - v178
															if v181 != 0 {
																v166 = v177
																v167 = v167 + v178
																v168 = v181
																continue
															} else {
																break
															}
															break
														}
														v186 = v177
													}
													v198 = v186
													v201 = v106
													v204 = v105
												} else {
													v198 = int32(0)
													v201 = v75
													v204 = v97
												}
												v206 = int32(-140)
												if v198 < int32(0) {
													v236 = v206
													v254 = v236
												} else {
													if base.Ui32(v198) < base.Ui32(v204) {
														v236 = v206
														v254 = v236
													} else {
														v214 = v198
														v217 = v201
														if base.Ui32(l2) < base.Ui32(v214+v217) {
															v236 = int32(-132)
															v254 = v236
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v217
															if v214 == int32(0) {
																v254 = int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v214
																v236 = v214
																v254 = v236
															}
														}
													}
												}
											}
										}
									}
								} else {
									v97 = v62
									v98 = v75 + v83
									if base.Ui32(l2) < base.Ui32(v98) {
										v236 = v73
										v254 = v236
									} else {
										if v83 != 0 {
											v105 = v97
											v106 = v98
											v107 = int32(3)
											v108 = v78 & v107
											if base.Ui32(v107) <= base.Ui32(v83-int32(1)) {
												v115 = v78 & int32(124)
												v118 = v70 + v115 + int32(1)
												v123 = v115
												for {
													v132 = v123 - int32(4)
													if v132 != 0 {
														v123 = v132
														continue
													} else {
														break
													}
													break
												}
												v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v118-int32(4))), 0, 4)))
												v142 = int32(8)
												v146 = int32(base.Ui32((v136^base.I32_rotr(v136, int32(16)))&int32(-16711936))>>(uint(v142)%32)) ^ base.I32_rotr(v136, v142)
												if v108 == int32(0) {
													v186 = v146
												} else {
													v153 = v146
													v156 = v118
													v166 = v153
													v167 = v57 + v156
													v168 = v108
													for {
														v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
														v177 = v174 | v166<<(uint(int32(8))%32)
														v178 = int32(1)
														v181 = v168 - v178
														if v181 != 0 {
															v166 = v177
															v167 = v167 + v178
															v168 = v181
															continue
														} else {
															break
														}
														break
													}
													v186 = v177
												}
											} else {
												v153 = int32(0)
												v156 = v75
												v166 = v153
												v167 = v57 + v156
												v168 = v108
												for {
													v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
													v177 = v174 | v166<<(uint(int32(8))%32)
													v178 = int32(1)
													v181 = v168 - v178
													if v181 != 0 {
														v166 = v177
														v167 = v167 + v178
														v168 = v181
														continue
													} else {
														break
													}
													break
												}
												v186 = v177
											}
											v198 = v186
											v201 = v106
											v204 = v105
										} else {
											v198 = int32(0)
											v201 = v75
											v204 = v97
										}
										v206 = int32(-140)
										if v198 < int32(0) {
											v236 = v206
											v254 = v236
										} else {
											if base.Ui32(v198) < base.Ui32(v204) {
												v236 = v206
												v254 = v236
											} else {
												v214 = v198
												v217 = v201
												if base.Ui32(l2) < base.Ui32(v214+v217) {
													v236 = int32(-132)
													v254 = v236
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v217
													if v214 == int32(0) {
														v254 = int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v214
														v236 = v214
														v254 = v236
													}
												}
											}
										}
									}
								}
							}
						}
						if v254 < int32(0) {
							v336 = v4
							m.G0 = v11 + int32(16)
							return v336
						} else {
							v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
							v261 = int32(-140)
							if v259 == int32(0) {
								v282 = v261
							} else {
								v264 = v257 + v258
								v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 1))))
								if base.Ui32(int32(7)) < base.Ui32(v265) {
									v282 = v261
								} else {
									v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v259-int32(1))), 0, 1))))
									if v273<<(uint(int32(8)-v265)%32)&int32(254) != 0 {
										v279 = int32(-140)
									} else {
										v279 = int32(0)
									}
									v282 = v279
								}
							}
							if v282 != 0 {
								v336 = v4
								m.G0 = v11 + int32(16)
								return v336
							} else {
								v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
								v284 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v283 + v284
								v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v287 - v284
								v292 = F_wolfSSL_Malloc(m, int32(16))
								mBase = m.M
								v295 = m.ExcPending
								if v295 != 0 {
									return int32(0)
								} else {
									if v292 == int32(0) {
										v336 = v4
										m.G0 = v11 + int32(16)
										return v336
									} else {
										v298, v298__h = 0x0, 0x0
										v299 = int32(0)
										base.Simd_p_v128_store(m, v292, v299, v298, v298__h)
										v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
										v303 = F_wolfSSL_Realloc(m, v299, v302)
										mBase = m.M
										v304 = m.ExcPending
										if v304 != 0 {
											return int32(0)
										} else {
											if v303 != 0 {
												v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
												if v302 <= v305 {
												} else {
													v307 = v302 - v305
													if v307 == int32(0) {
													} else {
														base.MemoryFill(m, v305+v303, int32(0), v307)
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4))) = v302
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 8, 4))) = v303
												v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
												if v316 != 0 {
													v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
													base.MemoryCopy(m, v303, v317+v318, v316)
												} else {
												}
												v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
												v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v321 + (v322 + v323)
												if l0 != 0 {
													v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													if v327 != 0 {
														F_wolfSSL_ASN1_BIT_STRING_free(m, v327)
														mBase = m.M
														v329 = m.ExcPending
														if v329 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v292
															v336 = v292
															m.G0 = v11 + int32(16)
															return v336
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v292
														v336 = v292
														m.G0 = v11 + int32(16)
														return v336
													}
												} else {
													v336 = v292
													m.G0 = v11 + int32(16)
													return v336
												}
											} else {
												F_wolfSSL_ASN1_BIT_STRING_free(m, v292)
												mBase = m.M
												v333 = m.ExcPending
												if v333 != 0 {
													return int32(0)
												} else {
													v336 = v4
													m.G0 = v11 + int32(16)
													return v336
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
		}
	}
}
func F_wolfSSL_d2i_ASN1_GENERALSTRING(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_d2i_ASN1_STRING(m, l0, l1, l2, int32(27))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wolfSSL_d2i_ASN1_OBJECT(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v215 int32
	_ = v215
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v359 int32
	_ = v359
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v4
	if l1 == v4 {
		v359 = v4
		m.G0 = v10 + int32(16)
		return v359
	} else {
		if l2 <= int32(0) {
			v359 = v4
			m.G0 = v10 + int32(16)
			return v359
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v20 == int32(0) {
				v359 = v4
				m.G0 = v10 + int32(16)
				return v359
			} else {
				v25 = v10 + int32(8)
				v28 = int32(0)
				v37 = int32(-140)
				if v20 == v28 {
					v234 = v37
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
					v42 = v40 + int32(1)
					if base.Ui32(l2) < base.Ui32(v42) {
						v234 = v37
					} else {
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v40)), 0, 1))))
						if v45 != int32(6) {
							v234 = v37
						} else {
							v48 = v40 + int32(2)
							if base.Ui32(l2) < base.Ui32(v48) {
								v234 = v37
							} else {
								v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v42)), 0, 1))))
								v52 = base.I32_extend8_s(v51)
								if int32(0) <= v52 {
									v196 = v51
									v198 = v48
									if base.Ui32(l2) < base.Ui32(v196+v198) {
										v234 = v37
									} else {
										if v196 != 0 {
											if base.Ui32(v196) < base.Ui32(int32(3)) {
												v234 = v37
											} else {
												v215 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v198+v196-int32(1))), 0, 1))))
												if v215 < int32(0) {
													v234 = v37
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 4))) = v196
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v198
													v234 = v196
												}
											}
										} else {
											v234 = v37
										}
									}
								} else {
									v56 = v51 & int32(127)
									if v52 != int32(-128) {
										if v56 == int32(1) {
											v75 = v40 + int32(3)
											if base.Ui32(l2) < base.Ui32(v75) {
												v234 = v37
											} else {
												v77 = int32(128)
												v78 = v75
												v79 = int32(3)
												v80 = v51 & v79
												if base.Ui32(v79) <= base.Ui32(v56-int32(1)) {
													v87 = v51 & int32(124)
													v90 = v40 + v87 + int32(2)
													v96 = v87
													for {
														v106 = v96 - int32(4)
														if v106 != 0 {
															v96 = v106
															continue
														} else {
															break
														}
														break
													}
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v90-int32(4))), 0, 4)))
													v116 = int32(8)
													v120 = int32(base.Ui32((v110^base.I32_rotr(v110, int32(16)))&int32(-16711936))>>(uint(v116)%32)) ^ base.I32_rotr(v110, v116)
													if v80 == int32(0) {
														v165 = v120
													} else {
														v128 = v120
														v130 = v90
														v143 = v128
														v144 = v20 + v130
														v149 = v80
														for {
															v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
															v155 = v152 | v143<<(uint(int32(8))%32)
															v156 = int32(1)
															v159 = v149 - v156
															if v159 != 0 {
																v143 = v155
																v144 = v144 + v156
																v149 = v159
																continue
															} else {
																break
															}
															break
														}
														v165 = v155
													}
												} else {
													v128 = int32(0)
													v130 = v48
													v143 = v128
													v144 = v20 + v130
													v149 = v80
													for {
														v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
														v155 = v152 | v143<<(uint(int32(8))%32)
														v156 = int32(1)
														v159 = v149 - v156
														if v159 != 0 {
															v143 = v155
															v144 = v144 + v156
															v149 = v159
															continue
														} else {
															break
														}
														break
													}
													v165 = v155
												}
												v179 = v165
												v181 = v78
												v184 = v77
												if v179 < int32(0) {
													v234 = v37
												} else {
													if base.Ui32(v179) < base.Ui32(v184) {
														v234 = v37
													} else {
														v196 = v179
														v198 = v181
														if base.Ui32(l2) < base.Ui32(v196+v198) {
															v234 = v37
														} else {
															if v196 != 0 {
																if base.Ui32(v196) < base.Ui32(int32(3)) {
																	v234 = v37
																} else {
																	v215 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v198+v196-int32(1))), 0, 1))))
																	if v215 < int32(0) {
																		v234 = v37
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 4))) = v196
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v198
																		v234 = v196
																	}
																}
															} else {
																v234 = v37
															}
														}
													}
												}
											}
										} else {
											if base.Ui32(int32(4)) < base.Ui32(v56) {
												v234 = v37
											} else {
												v69 = int32(1) << (uint(v56<<(uint(int32(3))%32)-int32(8)) % 32)
												v70 = v48 + v56
												if base.Ui32(l2) < base.Ui32(v70) {
													v234 = v37
												} else {
													if v56 != 0 {
														v77 = v69
														v78 = v70
														v79 = int32(3)
														v80 = v51 & v79
														if base.Ui32(v79) <= base.Ui32(v56-int32(1)) {
															v87 = v51 & int32(124)
															v90 = v40 + v87 + int32(2)
															v96 = v87
															for {
																v106 = v96 - int32(4)
																if v106 != 0 {
																	v96 = v106
																	continue
																} else {
																	break
																}
																break
															}
															v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v90-int32(4))), 0, 4)))
															v116 = int32(8)
															v120 = int32(base.Ui32((v110^base.I32_rotr(v110, int32(16)))&int32(-16711936))>>(uint(v116)%32)) ^ base.I32_rotr(v110, v116)
															if v80 == int32(0) {
																v165 = v120
															} else {
																v128 = v120
																v130 = v90
																v143 = v128
																v144 = v20 + v130
																v149 = v80
																for {
																	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
																	v155 = v152 | v143<<(uint(int32(8))%32)
																	v156 = int32(1)
																	v159 = v149 - v156
																	if v159 != 0 {
																		v143 = v155
																		v144 = v144 + v156
																		v149 = v159
																		continue
																	} else {
																		break
																	}
																	break
																}
																v165 = v155
															}
														} else {
															v128 = int32(0)
															v130 = v48
															v143 = v128
															v144 = v20 + v130
															v149 = v80
															for {
																v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
																v155 = v152 | v143<<(uint(int32(8))%32)
																v156 = int32(1)
																v159 = v149 - v156
																if v159 != 0 {
																	v143 = v155
																	v144 = v144 + v156
																	v149 = v159
																	continue
																} else {
																	break
																}
																break
															}
															v165 = v155
														}
														v179 = v165
														v181 = v78
														v184 = v77
													} else {
														v179 = int32(0)
														v181 = v48
														v184 = v69
													}
													if v179 < int32(0) {
														v234 = v37
													} else {
														if base.Ui32(v179) < base.Ui32(v184) {
															v234 = v37
														} else {
															v196 = v179
															v198 = v181
															if base.Ui32(l2) < base.Ui32(v196+v198) {
																v234 = v37
															} else {
																if v196 != 0 {
																	if base.Ui32(v196) < base.Ui32(int32(3)) {
																		v234 = v37
																	} else {
																		v215 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v198+v196-int32(1))), 0, 1))))
																		if v215 < int32(0) {
																			v234 = v37
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 4))) = v196
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v198
																			v234 = v196
																		}
																	}
																} else {
																	v234 = v37
																}
															}
														}
													}
												}
											}
										}
									} else {
										v69 = v28
										v70 = v48 + v56
										if base.Ui32(l2) < base.Ui32(v70) {
											v234 = v37
										} else {
											if v56 != 0 {
												v77 = v69
												v78 = v70
												v79 = int32(3)
												v80 = v51 & v79
												if base.Ui32(v79) <= base.Ui32(v56-int32(1)) {
													v87 = v51 & int32(124)
													v90 = v40 + v87 + int32(2)
													v96 = v87
													for {
														v106 = v96 - int32(4)
														if v106 != 0 {
															v96 = v106
															continue
														} else {
															break
														}
														break
													}
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v90-int32(4))), 0, 4)))
													v116 = int32(8)
													v120 = int32(base.Ui32((v110^base.I32_rotr(v110, int32(16)))&int32(-16711936))>>(uint(v116)%32)) ^ base.I32_rotr(v110, v116)
													if v80 == int32(0) {
														v165 = v120
													} else {
														v128 = v120
														v130 = v90
														v143 = v128
														v144 = v20 + v130
														v149 = v80
														for {
															v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
															v155 = v152 | v143<<(uint(int32(8))%32)
															v156 = int32(1)
															v159 = v149 - v156
															if v159 != 0 {
																v143 = v155
																v144 = v144 + v156
																v149 = v159
																continue
															} else {
																break
															}
															break
														}
														v165 = v155
													}
												} else {
													v128 = int32(0)
													v130 = v48
													v143 = v128
													v144 = v20 + v130
													v149 = v80
													for {
														v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
														v155 = v152 | v143<<(uint(int32(8))%32)
														v156 = int32(1)
														v159 = v149 - v156
														if v159 != 0 {
															v143 = v155
															v144 = v144 + v156
															v149 = v159
															continue
														} else {
															break
														}
														break
													}
													v165 = v155
												}
												v179 = v165
												v181 = v78
												v184 = v77
											} else {
												v179 = int32(0)
												v181 = v48
												v184 = v69
											}
											if v179 < int32(0) {
												v234 = v37
											} else {
												if base.Ui32(v179) < base.Ui32(v184) {
													v234 = v37
												} else {
													v196 = v179
													v198 = v181
													if base.Ui32(l2) < base.Ui32(v196+v198) {
														v234 = v37
													} else {
														if v196 != 0 {
															if base.Ui32(v196) < base.Ui32(int32(3)) {
																v234 = v37
															} else {
																v215 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v198+v196-int32(1))), 0, 1))))
																if v215 < int32(0) {
																	v234 = v37
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 4))) = v196
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v198
																	v234 = v196
																}
															}
														} else {
															v234 = v37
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
				}
				if v234 < int32(0) {
					v359 = v4
					m.G0 = v10 + int32(16)
					return v359
				} else {
					v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					if v238 <= int32(0) {
						v359 = v4
						m.G0 = v10 + int32(16)
						return v359
					} else {
						v242 = F_wolfSSL_Malloc(m, int32(176))
						mBase = m.M
						v245 = m.ExcPending
						if v245 != 0 {
							return int32(0)
						} else {
							if v242 == int32(0) {
								v359 = v4
								m.G0 = v10 + int32(16)
								return v359
							} else {
								v248 = int32(0)
								base.MemoryFill(m, v242, v248, int32(176))
								v251 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 1))) = uint8(v251)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 168, 4))) = v242 + int32(80)
								v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v257 == v248 {
									v276 = v251
									v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 68, 4)))
									if v277 != 0 {
										v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 32, 1))))
										if v278&int32(1) == int32(0) {
											F_wolfSSL_Free(m, v277)
											mBase = m.M
											v290 = m.ExcPending
											if v290 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 68, 4))) = int32(0)
												v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 1))))
												v295 = v293
												v296 = int32(0)
												if v295&int32(1) == v296 {
													v359 = v296
													m.G0 = v10 + int32(16)
													return v359
												} else {
													F_wolfSSL_Free(m, v242)
													mBase = m.M
													v302 = m.ExcPending
													if v302 != 0 {
														return int32(0)
													} else {
														v359 = v296
														m.G0 = v10 + int32(16)
														return v359
													}
												}
											}
										} else {
											v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 24, 4)))
											if v283 == int32(0) {
												F_wolfSSL_Free(m, v277)
												mBase = m.M
												v290 = m.ExcPending
												if v290 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 68, 4))) = int32(0)
													v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 1))))
													v295 = v293
													v296 = int32(0)
													if v295&int32(1) == v296 {
														v359 = v296
														m.G0 = v10 + int32(16)
														return v359
													} else {
														F_wolfSSL_Free(m, v242)
														mBase = m.M
														v302 = m.ExcPending
														if v302 != 0 {
															return int32(0)
														} else {
															v359 = v296
															m.G0 = v10 + int32(16)
															return v359
														}
													}
												}
											} else {
												F_wolfSSL_Free(m, v283)
												mBase = m.M
												v287 = m.ExcPending
												if v287 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v277)
													mBase = m.M
													v290 = m.ExcPending
													if v290 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 68, 4))) = int32(0)
														v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 1))))
														v295 = v293
														v296 = int32(0)
														if v295&int32(1) == v296 {
															v359 = v296
															m.G0 = v10 + int32(16)
															return v359
														} else {
															F_wolfSSL_Free(m, v242)
															mBase = m.M
															v302 = m.ExcPending
															if v302 != 0 {
																return int32(0)
															} else {
																v359 = v296
																m.G0 = v10 + int32(16)
																return v359
															}
														}
													}
												}
											}
										}
									} else {
										v295 = v276
										v296 = int32(0)
										if v295&int32(1) == v296 {
											v359 = v296
											m.G0 = v10 + int32(16)
											return v359
										} else {
											F_wolfSSL_Free(m, v242)
											mBase = m.M
											v302 = m.ExcPending
											if v302 != 0 {
												return int32(0)
											} else {
												v359 = v296
												m.G0 = v10 + int32(16)
												return v359
											}
										}
									}
								} else {
									v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									v262 = v260 + v261
									if v262 == int32(0) {
										v276 = v251
										v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 68, 4)))
										if v277 != 0 {
											v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 32, 1))))
											if v278&int32(1) == int32(0) {
												F_wolfSSL_Free(m, v277)
												mBase = m.M
												v290 = m.ExcPending
												if v290 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 68, 4))) = int32(0)
													v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 1))))
													v295 = v293
													v296 = int32(0)
													if v295&int32(1) == v296 {
														v359 = v296
														m.G0 = v10 + int32(16)
														return v359
													} else {
														F_wolfSSL_Free(m, v242)
														mBase = m.M
														v302 = m.ExcPending
														if v302 != 0 {
															return int32(0)
														} else {
															v359 = v296
															m.G0 = v10 + int32(16)
															return v359
														}
													}
												}
											} else {
												v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 24, 4)))
												if v283 == int32(0) {
													F_wolfSSL_Free(m, v277)
													mBase = m.M
													v290 = m.ExcPending
													if v290 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 68, 4))) = int32(0)
														v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 1))))
														v295 = v293
														v296 = int32(0)
														if v295&int32(1) == v296 {
															v359 = v296
															m.G0 = v10 + int32(16)
															return v359
														} else {
															F_wolfSSL_Free(m, v242)
															mBase = m.M
															v302 = m.ExcPending
															if v302 != 0 {
																return int32(0)
															} else {
																v359 = v296
																m.G0 = v10 + int32(16)
																return v359
															}
														}
													}
												} else {
													F_wolfSSL_Free(m, v283)
													mBase = m.M
													v287 = m.ExcPending
													if v287 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v277)
														mBase = m.M
														v290 = m.ExcPending
														if v290 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 68, 4))) = int32(0)
															v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 1))))
															v295 = v293
															v296 = int32(0)
															if v295&int32(1) == v296 {
																v359 = v296
																m.G0 = v10 + int32(16)
																return v359
															} else {
																F_wolfSSL_Free(m, v242)
																mBase = m.M
																v302 = m.ExcPending
																if v302 != 0 {
																	return int32(0)
																} else {
																	v359 = v296
																	m.G0 = v10 + int32(16)
																	return v359
																}
															}
														}
													}
												}
											}
										} else {
											v295 = v276
											v296 = int32(0)
											if v295&int32(1) == v296 {
												v359 = v296
												m.G0 = v10 + int32(16)
												return v359
											} else {
												F_wolfSSL_Free(m, v242)
												mBase = m.M
												v302 = m.ExcPending
												if v302 != 0 {
													return int32(0)
												} else {
													v359 = v296
													m.G0 = v10 + int32(16)
													return v359
												}
											}
										}
									} else {
										v265 = F_wolfSSL_Malloc(m, v262)
										mBase = m.M
										v266 = m.ExcPending
										if v266 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v265
											if v265 != 0 {
												if v262 != 0 {
													base.MemoryCopy(m, v265, v257, v262)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 60, 4))) = v262
												v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 1))))
												v307 = v305 | int32(2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 1))) = uint8(v307)
												v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
												v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v309 + (v310 + v311)
												if l0 != 0 {
													v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													if v315 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
														v359 = v242
														m.G0 = v10 + int32(16)
														return v359
													} else {
														v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 72, 1))))
														if v318&int32(2) != 0 {
															v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 4, 4)))
															if v321 != 0 {
																F_wolfSSL_Free(m, v321)
																mBase = m.M
																v323 = m.ExcPending
																if v323 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 4, 4))) = int32(0)
																	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 68, 4)))
																	if v327 != 0 {
																		v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 32, 1))))
																		if v328&int32(1) == int32(0) {
																			F_wolfSSL_Free(m, v327)
																			mBase = m.M
																			v340 = m.ExcPending
																			if v340 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 68, 4))) = int32(0)
																				v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 72, 1))))
																				if v344&int32(1) == int32(0) {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																					v359 = v242
																					m.G0 = v10 + int32(16)
																					return v359
																				} else {
																					F_wolfSSL_Free(m, v315)
																					mBase = m.M
																					v350 = m.ExcPending
																					if v350 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																						v359 = v242
																						m.G0 = v10 + int32(16)
																						return v359
																					}
																				}
																			}
																		} else {
																			v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 24, 4)))
																			if v333 == int32(0) {
																				F_wolfSSL_Free(m, v327)
																				mBase = m.M
																				v340 = m.ExcPending
																				if v340 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 68, 4))) = int32(0)
																					v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 72, 1))))
																					if v344&int32(1) == int32(0) {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																						v359 = v242
																						m.G0 = v10 + int32(16)
																						return v359
																					} else {
																						F_wolfSSL_Free(m, v315)
																						mBase = m.M
																						v350 = m.ExcPending
																						if v350 != 0 {
																							return int32(0)
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																							v359 = v242
																							m.G0 = v10 + int32(16)
																							return v359
																						}
																					}
																				}
																			} else {
																				F_wolfSSL_Free(m, v333)
																				mBase = m.M
																				v337 = m.ExcPending
																				if v337 != 0 {
																					return int32(0)
																				} else {
																					F_wolfSSL_Free(m, v327)
																					mBase = m.M
																					v340 = m.ExcPending
																					if v340 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 68, 4))) = int32(0)
																						v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 72, 1))))
																						if v344&int32(1) == int32(0) {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																							v359 = v242
																							m.G0 = v10 + int32(16)
																							return v359
																						} else {
																							F_wolfSSL_Free(m, v315)
																							mBase = m.M
																							v350 = m.ExcPending
																							if v350 != 0 {
																								return int32(0)
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																								v359 = v242
																								m.G0 = v10 + int32(16)
																								return v359
																							}
																						}
																					}
																				}
																			}
																		}
																	} else {
																		v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 72, 1))))
																		if v344&int32(1) == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																			v359 = v242
																			m.G0 = v10 + int32(16)
																			return v359
																		} else {
																			F_wolfSSL_Free(m, v315)
																			mBase = m.M
																			v350 = m.ExcPending
																			if v350 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																				v359 = v242
																				m.G0 = v10 + int32(16)
																				return v359
																			}
																		}
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 4, 4))) = int32(0)
																v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 68, 4)))
																if v327 != 0 {
																	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 32, 1))))
																	if v328&int32(1) == int32(0) {
																		F_wolfSSL_Free(m, v327)
																		mBase = m.M
																		v340 = m.ExcPending
																		if v340 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 68, 4))) = int32(0)
																			v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 72, 1))))
																			if v344&int32(1) == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																				v359 = v242
																				m.G0 = v10 + int32(16)
																				return v359
																			} else {
																				F_wolfSSL_Free(m, v315)
																				mBase = m.M
																				v350 = m.ExcPending
																				if v350 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																					v359 = v242
																					m.G0 = v10 + int32(16)
																					return v359
																				}
																			}
																		}
																	} else {
																		v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 24, 4)))
																		if v333 == int32(0) {
																			F_wolfSSL_Free(m, v327)
																			mBase = m.M
																			v340 = m.ExcPending
																			if v340 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 68, 4))) = int32(0)
																				v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 72, 1))))
																				if v344&int32(1) == int32(0) {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																					v359 = v242
																					m.G0 = v10 + int32(16)
																					return v359
																				} else {
																					F_wolfSSL_Free(m, v315)
																					mBase = m.M
																					v350 = m.ExcPending
																					if v350 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																						v359 = v242
																						m.G0 = v10 + int32(16)
																						return v359
																					}
																				}
																			}
																		} else {
																			F_wolfSSL_Free(m, v333)
																			mBase = m.M
																			v337 = m.ExcPending
																			if v337 != 0 {
																				return int32(0)
																			} else {
																				F_wolfSSL_Free(m, v327)
																				mBase = m.M
																				v340 = m.ExcPending
																				if v340 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 68, 4))) = int32(0)
																					v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 72, 1))))
																					if v344&int32(1) == int32(0) {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																						v359 = v242
																						m.G0 = v10 + int32(16)
																						return v359
																					} else {
																						F_wolfSSL_Free(m, v315)
																						mBase = m.M
																						v350 = m.ExcPending
																						if v350 != 0 {
																							return int32(0)
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																							v359 = v242
																							m.G0 = v10 + int32(16)
																							return v359
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 72, 1))))
																	if v344&int32(1) == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																		v359 = v242
																		m.G0 = v10 + int32(16)
																		return v359
																	} else {
																		F_wolfSSL_Free(m, v315)
																		mBase = m.M
																		v350 = m.ExcPending
																		if v350 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																			v359 = v242
																			m.G0 = v10 + int32(16)
																			return v359
																		}
																	}
																}
															}
														} else {
															v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 68, 4)))
															if v327 != 0 {
																v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 32, 1))))
																if v328&int32(1) == int32(0) {
																	F_wolfSSL_Free(m, v327)
																	mBase = m.M
																	v340 = m.ExcPending
																	if v340 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 68, 4))) = int32(0)
																		v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 72, 1))))
																		if v344&int32(1) == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																			v359 = v242
																			m.G0 = v10 + int32(16)
																			return v359
																		} else {
																			F_wolfSSL_Free(m, v315)
																			mBase = m.M
																			v350 = m.ExcPending
																			if v350 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																				v359 = v242
																				m.G0 = v10 + int32(16)
																				return v359
																			}
																		}
																	}
																} else {
																	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 24, 4)))
																	if v333 == int32(0) {
																		F_wolfSSL_Free(m, v327)
																		mBase = m.M
																		v340 = m.ExcPending
																		if v340 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 68, 4))) = int32(0)
																			v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 72, 1))))
																			if v344&int32(1) == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																				v359 = v242
																				m.G0 = v10 + int32(16)
																				return v359
																			} else {
																				F_wolfSSL_Free(m, v315)
																				mBase = m.M
																				v350 = m.ExcPending
																				if v350 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																					v359 = v242
																					m.G0 = v10 + int32(16)
																					return v359
																				}
																			}
																		}
																	} else {
																		F_wolfSSL_Free(m, v333)
																		mBase = m.M
																		v337 = m.ExcPending
																		if v337 != 0 {
																			return int32(0)
																		} else {
																			F_wolfSSL_Free(m, v327)
																			mBase = m.M
																			v340 = m.ExcPending
																			if v340 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 68, 4))) = int32(0)
																				v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 72, 1))))
																				if v344&int32(1) == int32(0) {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																					v359 = v242
																					m.G0 = v10 + int32(16)
																					return v359
																				} else {
																					F_wolfSSL_Free(m, v315)
																					mBase = m.M
																					v350 = m.ExcPending
																					if v350 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																						v359 = v242
																						m.G0 = v10 + int32(16)
																						return v359
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 72, 1))))
																if v344&int32(1) == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																	v359 = v242
																	m.G0 = v10 + int32(16)
																	return v359
																} else {
																	F_wolfSSL_Free(m, v315)
																	mBase = m.M
																	v350 = m.ExcPending
																	if v350 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v242
																		v359 = v242
																		m.G0 = v10 + int32(16)
																		return v359
																	}
																}
															}
														}
													}
												} else {
													v359 = v242
													m.G0 = v10 + int32(16)
													return v359
												}
											} else {
												v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 1))))
												if v268&int32(2) == int32(0) {
													v276 = v268
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = int32(0)
													v276 = v268
												}
												v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 68, 4)))
												if v277 != 0 {
													v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 32, 1))))
													if v278&int32(1) == int32(0) {
														F_wolfSSL_Free(m, v277)
														mBase = m.M
														v290 = m.ExcPending
														if v290 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 68, 4))) = int32(0)
															v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 1))))
															v295 = v293
															v296 = int32(0)
															if v295&int32(1) == v296 {
																v359 = v296
																m.G0 = v10 + int32(16)
																return v359
															} else {
																F_wolfSSL_Free(m, v242)
																mBase = m.M
																v302 = m.ExcPending
																if v302 != 0 {
																	return int32(0)
																} else {
																	v359 = v296
																	m.G0 = v10 + int32(16)
																	return v359
																}
															}
														}
													} else {
														v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 24, 4)))
														if v283 == int32(0) {
															F_wolfSSL_Free(m, v277)
															mBase = m.M
															v290 = m.ExcPending
															if v290 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 68, 4))) = int32(0)
																v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 1))))
																v295 = v293
																v296 = int32(0)
																if v295&int32(1) == v296 {
																	v359 = v296
																	m.G0 = v10 + int32(16)
																	return v359
																} else {
																	F_wolfSSL_Free(m, v242)
																	mBase = m.M
																	v302 = m.ExcPending
																	if v302 != 0 {
																		return int32(0)
																	} else {
																		v359 = v296
																		m.G0 = v10 + int32(16)
																		return v359
																	}
																}
															}
														} else {
															F_wolfSSL_Free(m, v283)
															mBase = m.M
															v287 = m.ExcPending
															if v287 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_Free(m, v277)
																mBase = m.M
																v290 = m.ExcPending
																if v290 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 68, 4))) = int32(0)
																	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 72, 1))))
																	v295 = v293
																	v296 = int32(0)
																	if v295&int32(1) == v296 {
																		v359 = v296
																		m.G0 = v10 + int32(16)
																		return v359
																	} else {
																		F_wolfSSL_Free(m, v242)
																		mBase = m.M
																		v302 = m.ExcPending
																		if v302 != 0 {
																			return int32(0)
																		} else {
																			v359 = v296
																			m.G0 = v10 + int32(16)
																			return v359
																		}
																	}
																}
															}
														}
													}
												} else {
													v295 = v276
													v296 = int32(0)
													if v295&int32(1) == v296 {
														v359 = v296
														m.G0 = v10 + int32(16)
														return v359
													} else {
														F_wolfSSL_Free(m, v242)
														mBase = m.M
														v302 = m.ExcPending
														if v302 != 0 {
															return int32(0)
														} else {
															v359 = v296
															m.G0 = v10 + int32(16)
															return v359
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
				}
			}
		}
	}
}
func F_wolfSSL_d2i_PrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_d2i_evp_pkey(m, l0, l1, l2, l3, int32(1))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_wolfSSL_d2i_RSAPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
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
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v220 int32
	_ = v220
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l1 == v4 {
		v249 = v4
		F_wolfSSL_RSA_free(m, v249)
		mBase = m.M
		v251 = m.ExcPending
		if v251 != 0 {
			return int32(0)
		} else {
			v252 = v4
			m.G0 = v10 + int32(16)
			return v252
		}
	} else {
		v16 = F_wolfSSL_RSA_new_ex(m, int32(0), int32(-2))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 == int32(0) {
				v249 = v4
				F_wolfSSL_RSA_free(m, v249)
				mBase = m.M
				v251 = m.ExcPending
				if v251 != 0 {
					return int32(0)
				} else {
					v252 = v4
					m.G0 = v10 + int32(16)
					return v252
				}
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v24 = F_wolfSSL_RSA_LoadDer_ex(m, v16, v22, l2, int32(1))
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					if v24 != int32(1) {
						v249 = v16
						F_wolfSSL_RSA_free(m, v249)
						mBase = m.M
						v251 = m.ExcPending
						if v251 != 0 {
							return int32(0)
						} else {
							v252 = v4
							m.G0 = v10 + int32(16)
							return v252
						}
					} else {
						if l0 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v16
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v30 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v30
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v30
							v35 = v10 + int32(8)
							v48 = int32(-140)
							if v29 == v30 {
								v235 = v48
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
								v53 = v51 + int32(1)
								if base.Ui32(l2) < base.Ui32(v53) {
									v235 = v48
								} else {
									v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v51)), 0, 1))))
									if v56 != int32(48) {
										v235 = v48
									} else {
										v60 = v51 + int32(2)
										if base.Ui32(l2) < base.Ui32(v60) {
											v235 = v48
										} else {
											v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v53)), 0, 1))))
											v64 = base.I32_extend8_s(v63)
											if int32(0) <= v64 {
												v208 = v63
												v210 = v60
												if base.Ui32(l2) < base.Ui32(v208+v210) {
													v220 = v30
												} else {
													v220 = int32(0)
												}
												if v220 != 0 {
													v235 = v48
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 4))) = v208
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v210
													v235 = v208
												}
											} else {
												v68 = v63 & int32(127)
												if v64 != int32(-128) {
													if v68 == int32(1) {
														v87 = v51 + int32(3)
														if base.Ui32(l2) < base.Ui32(v87) {
															v235 = v48
														} else {
															v89 = int32(128)
															v90 = v87
															v91 = int32(3)
															v92 = v63 & v91
															if base.Ui32(v91) <= base.Ui32(v68-int32(1)) {
																v99 = v63 & int32(124)
																v102 = v51 + v99 + int32(2)
																v108 = v99
																for {
																	v118 = v108 - int32(4)
																	if v118 != 0 {
																		v108 = v118
																		continue
																	} else {
																		break
																	}
																	break
																}
																v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v102-int32(4))), 0, 4)))
																v128 = int32(8)
																v132 = int32(base.Ui32((v122^base.I32_rotr(v122, int32(16)))&int32(-16711936))>>(uint(v128)%32)) ^ base.I32_rotr(v122, v128)
																if v92 == int32(0) {
																	v177 = v132
																} else {
																	v140 = v132
																	v142 = v102
																	v150 = v29 + v142
																	v155 = v140
																	v161 = v92
																	for {
																		v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
																		v167 = v164 | v155<<(uint(int32(8))%32)
																		v168 = int32(1)
																		v171 = v161 - v168
																		if v171 != 0 {
																			v150 = v150 + v168
																			v155 = v167
																			v161 = v171
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v177 = v167
																}
															} else {
																v140 = int32(0)
																v142 = v60
																v150 = v29 + v142
																v155 = v140
																v161 = v92
																for {
																	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
																	v167 = v164 | v155<<(uint(int32(8))%32)
																	v168 = int32(1)
																	v171 = v161 - v168
																	if v171 != 0 {
																		v150 = v150 + v168
																		v155 = v167
																		v161 = v171
																		continue
																	} else {
																		break
																	}
																	break
																}
																v177 = v167
															}
															v191 = v177
															v193 = v90
															v196 = v89
															if v191 < int32(0) {
																v235 = v48
															} else {
																if base.Ui32(v191) < base.Ui32(v196) {
																	v235 = v48
																} else {
																	v208 = v191
																	v210 = v193
																	if base.Ui32(l2) < base.Ui32(v208+v210) {
																		v220 = v30
																	} else {
																		v220 = int32(0)
																	}
																	if v220 != 0 {
																		v235 = v48
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 4))) = v208
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v210
																		v235 = v208
																	}
																}
															}
														}
													} else {
														if base.Ui32(int32(4)) < base.Ui32(v68) {
															v235 = v48
														} else {
															v81 = int32(1) << (uint(v68<<(uint(int32(3))%32)-int32(8)) % 32)
															v82 = v60 + v68
															if base.Ui32(l2) < base.Ui32(v82) {
																v235 = v48
															} else {
																if v68 != 0 {
																	v89 = v81
																	v90 = v82
																	v91 = int32(3)
																	v92 = v63 & v91
																	if base.Ui32(v91) <= base.Ui32(v68-int32(1)) {
																		v99 = v63 & int32(124)
																		v102 = v51 + v99 + int32(2)
																		v108 = v99
																		for {
																			v118 = v108 - int32(4)
																			if v118 != 0 {
																				v108 = v118
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v102-int32(4))), 0, 4)))
																		v128 = int32(8)
																		v132 = int32(base.Ui32((v122^base.I32_rotr(v122, int32(16)))&int32(-16711936))>>(uint(v128)%32)) ^ base.I32_rotr(v122, v128)
																		if v92 == int32(0) {
																			v177 = v132
																		} else {
																			v140 = v132
																			v142 = v102
																			v150 = v29 + v142
																			v155 = v140
																			v161 = v92
																			for {
																				v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
																				v167 = v164 | v155<<(uint(int32(8))%32)
																				v168 = int32(1)
																				v171 = v161 - v168
																				if v171 != 0 {
																					v150 = v150 + v168
																					v155 = v167
																					v161 = v171
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			v177 = v167
																		}
																	} else {
																		v140 = int32(0)
																		v142 = v60
																		v150 = v29 + v142
																		v155 = v140
																		v161 = v92
																		for {
																			v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
																			v167 = v164 | v155<<(uint(int32(8))%32)
																			v168 = int32(1)
																			v171 = v161 - v168
																			if v171 != 0 {
																				v150 = v150 + v168
																				v155 = v167
																				v161 = v171
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v177 = v167
																	}
																	v191 = v177
																	v193 = v90
																	v196 = v89
																} else {
																	v191 = int32(0)
																	v193 = v60
																	v196 = v81
																}
																if v191 < int32(0) {
																	v235 = v48
																} else {
																	if base.Ui32(v191) < base.Ui32(v196) {
																		v235 = v48
																	} else {
																		v208 = v191
																		v210 = v193
																		if base.Ui32(l2) < base.Ui32(v208+v210) {
																			v220 = v30
																		} else {
																			v220 = int32(0)
																		}
																		if v220 != 0 {
																			v235 = v48
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 4))) = v208
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v210
																			v235 = v208
																		}
																	}
																}
															}
														}
													}
												} else {
													v81 = v30
													v82 = v60 + v68
													if base.Ui32(l2) < base.Ui32(v82) {
														v235 = v48
													} else {
														if v68 != 0 {
															v89 = v81
															v90 = v82
															v91 = int32(3)
															v92 = v63 & v91
															if base.Ui32(v91) <= base.Ui32(v68-int32(1)) {
																v99 = v63 & int32(124)
																v102 = v51 + v99 + int32(2)
																v108 = v99
																for {
																	v118 = v108 - int32(4)
																	if v118 != 0 {
																		v108 = v118
																		continue
																	} else {
																		break
																	}
																	break
																}
																v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v102-int32(4))), 0, 4)))
																v128 = int32(8)
																v132 = int32(base.Ui32((v122^base.I32_rotr(v122, int32(16)))&int32(-16711936))>>(uint(v128)%32)) ^ base.I32_rotr(v122, v128)
																if v92 == int32(0) {
																	v177 = v132
																} else {
																	v140 = v132
																	v142 = v102
																	v150 = v29 + v142
																	v155 = v140
																	v161 = v92
																	for {
																		v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
																		v167 = v164 | v155<<(uint(int32(8))%32)
																		v168 = int32(1)
																		v171 = v161 - v168
																		if v171 != 0 {
																			v150 = v150 + v168
																			v155 = v167
																			v161 = v171
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v177 = v167
																}
															} else {
																v140 = int32(0)
																v142 = v60
																v150 = v29 + v142
																v155 = v140
																v161 = v92
																for {
																	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
																	v167 = v164 | v155<<(uint(int32(8))%32)
																	v168 = int32(1)
																	v171 = v161 - v168
																	if v171 != 0 {
																		v150 = v150 + v168
																		v155 = v167
																		v161 = v171
																		continue
																	} else {
																		break
																	}
																	break
																}
																v177 = v167
															}
															v191 = v177
															v193 = v90
															v196 = v89
														} else {
															v191 = int32(0)
															v193 = v60
															v196 = v81
														}
														if v191 < int32(0) {
															v235 = v48
														} else {
															if base.Ui32(v191) < base.Ui32(v196) {
																v235 = v48
															} else {
																v208 = v191
																v210 = v193
																if base.Ui32(l2) < base.Ui32(v208+v210) {
																	v220 = v30
																} else {
																	v220 = int32(0)
																}
																if v220 != 0 {
																	v235 = v48
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 4))) = v208
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v210
																	v235 = v208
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
							v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v241 = int32(0)
							if v241 <= v235 {
								v244 = v240
							} else {
								v244 = v241
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v237 + v238 + v244
						} else {
						}
						v252 = v16
						m.G0 = v10 + int32(16)
						return v252
					}
				}
			}
		}
	}
}
func F_wolfSSL_d2i_X509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	v4 = int32(0)
	if l1 == v4 {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v11 = F_wolfSSL_X509_d2i_ex(m, l0, v9, l2, int32(0))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			if v11 != 0 {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v15 + v17
				v20 = v11
			} else {
				v20 = v4
			}
			return v20
		}
	}
}

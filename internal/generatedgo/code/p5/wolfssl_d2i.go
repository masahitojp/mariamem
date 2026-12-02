package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_d2i_PUBKEY(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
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
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v352 int32
	_ = v352
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16528)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v4
	if l1 == v4 {
		v352 = v4
		m.G0 = v9 + int32(16528)
		return v352
	} else {
		if l2 < int32(0) {
			v352 = v4
			m.G0 = v9 + int32(16528)
			return v352
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v17 == int32(0) {
				v352 = v4
				m.G0 = v9 + int32(16528)
				return v352
			} else {
				if l0 == int32(0) {
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v22 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v22
					}
				}
				v27 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16524, 4))) = v27
				v30 = v9 + int32(16)
				base.MemoryFill(m, v30, v27, int32(16508))
				if v30 == v27 {
					v78 = int32(-173)
				} else {
					v42 = int32(0)
					base.MemoryFill(m, v30, v42, int32(16508))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16480, 4))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16488, 4))) = int32(-1)
					v49 = v9 + int32(2076)
					v54 = F_sp_init_multi(m, v30, v49, v42, v42, v42, v42)
					mBase = m.M
					if v54 != 0 {
						v73 = v54
					} else {
						v55 = int32(0)
						v68 = F_sp_init_multi(m, v9+int32(4136), v9+int32(6196), v9+int32(8256), v9+int32(10316), v9+int32(12376), v9+int32(14436))
						mBase = m.M
						if v68 == v55 {
							v73 = v55
						} else {
							F_sp_clear(m, v30)
							mBase = m.M
							F_sp_clear(m, v49)
							mBase = m.M
							v73 = v68
						}
					}
					v78 = v73
				}
				if v78 != 0 {
					v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					if l0 == int32(0) {
						v352 = v344
					} else {
						if v344 == int32(0) {
							v352 = v344
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v344
							v352 = v344
						}
					}
					m.G0 = v9 + int32(16528)
					return v352
				} else {
					v81 = int32(16)
					v82 = v9 + v81
					v83 = int32(0)
					v86 = m.G0
					v88 = v86 - v81
					m.G0 = v88
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4))) = v83
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4))) = v83
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v83
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v83
					if v82 == v83 {
						v138 = int32(-173)
					} else {
						v107 = F_wc_RsaPublicKeyDecode_ex(m, v17, v9+int32(16524), l2, v88+int32(12), v88+int32(4), v88+int32(8), v88)
						mBase = m.M
						if v107 != 0 {
							v138 = v107
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4)))
							if v108 == int32(0) {
								v138 = int32(-173)
							} else {
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4)))
								if v113 == int32(0) {
									v138 = int32(-173)
								} else {
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16488, 4))) = int32(0)
									v120 = F_sp_init(m, v82)
									mBase = m.M
									if v120 != 0 {
										v138 = int32(-110)
									} else {
										v122 = int32(-142)
										v123 = F_sp_read_unsigned_bin(m, v82, v108, v117)
										mBase = m.M
										if v123 != 0 {
											v133 = v82
											v134 = v122
											F_sp_clear(m, v133)
											mBase = m.M
											v138 = v134
										} else {
											v125 = v9 + int32(2076)
											v126 = F_sp_init(m, v125)
											mBase = m.M
											if v126 != 0 {
												v133 = v82
												v134 = int32(-110)
												F_sp_clear(m, v133)
												mBase = m.M
												v138 = v134
											} else {
												v128 = F_sp_read_unsigned_bin(m, v125, v113, v116)
												mBase = m.M
												if v128 == int32(0) {
													v138 = int32(0)
												} else {
													F_sp_clear(m, v82)
													mBase = m.M
													v133 = v125
													v134 = v122
													F_sp_clear(m, v133)
													mBase = m.M
													v138 = v134
												}
											}
										}
									}
								}
							}
						}
					}
					m.G0 = v88 + int32(16)
					v146 = F_wc_FreeRsaKey(m, v9+int32(16))
					mBase = m.M
					v149 = m.ExcPending
					if v149 != 0 {
						return int32(0)
					} else {
						if v138 == int32(0) {
							v152 = int32(0)
							v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16524, 4)))
							v156 = F_wolfSSL_RSA_new_ex(m, v152, int32(-2))
							mBase = m.M
							v157 = m.ExcPending
							if v157 != 0 {
								return int32(0)
							} else {
								if v156 != 0 {
									v159 = F_wolfSSL_RSA_LoadDer_ex(m, v156, v17, v153, int32(2))
									mBase = m.M
									v160 = m.ExcPending
									if v160 != 0 {
										return int32(0)
									} else {
										if v159 != int32(1) {
											F_wolfSSL_RSA_free(m, v156)
											mBase = m.M
											v164 = m.ExcPending
											if v164 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_RSA_free(m, int32(0))
												mBase = m.M
												v167 = m.ExcPending
												if v167 != 0 {
													return int32(0)
												} else {
													v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
													if l0 == int32(0) {
														v352 = v344
													} else {
														if v344 == int32(0) {
															v352 = v344
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v344
															v352 = v344
														}
													}
													m.G0 = v9 + int32(16528)
													return v352
												}
											}
										} else {
											v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16524, 4)))
											v172 = F_d2i_make_pkey(m, v9+int32(12), v17, v170, int32(16))
											mBase = m.M
											v173 = m.ExcPending
											if v173 != 0 {
												return int32(0)
											} else {
												if v172 != 0 {
													v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 24, 4))) = v156
													v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 90, 1))))
													v339 = v337 | int32(8)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 90, 1))) = uint8(v339)
													v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
													if l0 == int32(0) {
														v352 = v344
													} else {
														if v344 == int32(0) {
															v352 = v344
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v344
															v352 = v344
														}
													}
													m.G0 = v9 + int32(16528)
													return v352
												} else {
													v174 = v156
													F_wolfSSL_RSA_free(m, v174)
													mBase = m.M
													v176 = m.ExcPending
													if v176 != 0 {
														return int32(0)
													} else {
														v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
														if l0 == int32(0) {
															v352 = v344
														} else {
															if v344 == int32(0) {
																v352 = v344
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v344
																v352 = v344
															}
														}
														m.G0 = v9 + int32(16528)
														return v352
													}
												}
											}
										}
									}
								} else {
									v174 = v152
									F_wolfSSL_RSA_free(m, v174)
									mBase = m.M
									v176 = m.ExcPending
									if v176 != 0 {
										return int32(0)
									} else {
										v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										if l0 == int32(0) {
											v352 = v344
										} else {
											if v344 == int32(0) {
												v352 = v344
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v344
												v352 = v344
											}
										}
										m.G0 = v9 + int32(16528)
										return v352
									}
								}
							}
						} else {
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v178 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16524, 4))) = v178
							v181 = v9 + int32(16)
							base.MemoryFill(m, v181, v178, int32(8272))
							if v181 == v178 {
								v208 = int32(-173)
							} else {
								v190 = int32(0)
								base.MemoryFill(m, v181, v190, int32(8272))
								v203 = F_sp_init_multi(m, v9+int32(6224), v9+int32(40), v9+int32(2100), v9+int32(4160), v190, v190)
								mBase = m.M
								if v203 != 0 {
									v208 = int32(-125)
								} else {
									v205 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 20, 4))) = v205
									v208 = v205
								}
							}
							if v208 != 0 {
								v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								if l0 == int32(0) {
									v352 = v344
								} else {
									if v344 == int32(0) {
										v352 = v344
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v344
										v352 = v344
									}
								}
								m.G0 = v9 + int32(16528)
								return v352
							} else {
								v210 = v9 + int32(16524)
								v212 = v9 + int32(16)
								v215 = m.G0
								v217 = v215 - int32(240)
								m.G0 = v217
								v219 = int32(-173)
								if v177 == int32(0) {
									v288 = v219
								} else {
									if v210 == int32(0) {
										v288 = v219
									} else {
										if v212 == int32(0) {
											v288 = v219
										} else {
											if l2 == int32(0) {
												v288 = v219
											} else {
												v228 = int32(0)
												base.MemoryFill(m, v217, v228, int32(168))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 100, 4))) = int32(3)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 68, 4))) = int32(7)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 64, 4))) = int32(15937998)
												v237 = int32(6)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 80, 1))) = uint8(v237)
												v242 = F_GetASN_Items(m, int32(15940080), v217, v237, int32(1), v177, v210, l2)
												mBase = m.M
												if v242 == v228 {
													v263 = v217 + int32(140)
													v264 = v217 + int32(84)
													v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 25, 1))))
													if v265 == int32(0) {
														v288 = int32(-140)
													} else {
														v269 = int32(-144)
														v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 20, 4)))
														v271 = int32(0)
														v274 = F_wc_ecc_get_oid(m, v270, v271, v217+int32(236))
														mBase = m.M
														if v274 < v271 {
															v288 = v269
														} else {
															v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 236, 4)))
															if v277 == int32(0) {
																v288 = v269
															} else {
																v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 8, 4)))
																v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 12, 4)))
																v284 = F_wc_ecc_import_x963_ex(m, v282, v283, v212, v274)
																mBase = m.M
																if v284 != 0 {
																	v285 = int32(-171)
																} else {
																	v285 = int32(0)
																}
																v288 = v285
															}
														}
													}
												} else {
													base.MemoryFill(m, v217, int32(0), int32(224))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 128, 4))) = int32(3)
													v257 = F_GetASN_Items(m, int32(15940048), v217, int32(8), int32(1), v177, v210, l2)
													mBase = m.M
													if v257 != 0 {
														v288 = int32(-140)
													} else {
														v263 = v217 + int32(196)
														v264 = v217 + int32(112)
														v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 25, 1))))
														if v265 == int32(0) {
															v288 = int32(-140)
														} else {
															v269 = int32(-144)
															v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 20, 4)))
															v271 = int32(0)
															v274 = F_wc_ecc_get_oid(m, v270, v271, v217+int32(236))
															mBase = m.M
															if v274 < v271 {
																v288 = v269
															} else {
																v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 236, 4)))
																if v277 == int32(0) {
																	v288 = v269
																} else {
																	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 8, 4)))
																	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 12, 4)))
																	v284 = F_wc_ecc_import_x963_ex(m, v282, v283, v212, v274)
																	mBase = m.M
																	if v284 != 0 {
																		v285 = int32(-171)
																	} else {
																		v285 = int32(0)
																	}
																	v288 = v285
																}
															}
														}
													}
												}
											}
										}
									}
								}
								m.G0 = v217 + int32(240)
								if v9+int32(16) != 0 {
									F_sp_clear(m, v9+int32(40))
									mBase = m.M
									F_sp_clear(m, v9+int32(2100))
									mBase = m.M
									F_sp_clear(m, v9+int32(4160))
									mBase = m.M
									F_sp_forcezero(m, v9+int32(6224))
									mBase = m.M
								} else {
								}
								if v288 != 0 {
									v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									if l0 == int32(0) {
										v352 = v344
									} else {
										if v344 == int32(0) {
											v352 = v344
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v344
											v352 = v344
										}
									}
									m.G0 = v9 + int32(16528)
									return v352
								} else {
									v309 = F_wolfSSL_EC_KEY_new_ex(m, int32(0), int32(-2))
									mBase = m.M
									v310 = m.ExcPending
									if v310 != 0 {
										return int32(0)
									} else {
										if v309 == int32(0) {
											F_wolfSSL_EC_KEY_free(m, v309)
											mBase = m.M
											v334 = m.ExcPending
											if v334 != 0 {
												return int32(0)
											} else {
												v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
												if l0 == int32(0) {
													v352 = v344
												} else {
													if v344 == int32(0) {
														v352 = v344
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v344
														v352 = v344
													}
												}
												m.G0 = v9 + int32(16528)
												return v352
											}
										} else {
											v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16524, 4)))
											v315 = F_wolfSSL_EC_KEY_LoadDer_ex(m, v309, v177, v313, int32(2))
											mBase = m.M
											v316 = m.ExcPending
											if v316 != 0 {
												return int32(0)
											} else {
												if v315 != int32(1) {
													F_wolfSSL_EC_KEY_free(m, v309)
													mBase = m.M
													v334 = m.ExcPending
													if v334 != 0 {
														return int32(0)
													} else {
														v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
														if l0 == int32(0) {
															v352 = v344
														} else {
															if v344 == int32(0) {
																v352 = v344
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v344
																v352 = v344
															}
														}
														m.G0 = v9 + int32(16528)
														return v352
													}
												} else {
													v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16524, 4)))
													v323 = F_d2i_make_pkey(m, v9+int32(12), v177, v321, int32(18))
													mBase = m.M
													v324 = m.ExcPending
													if v324 != 0 {
														return int32(0)
													} else {
														if v323 == int32(0) {
															F_wolfSSL_EC_KEY_free(m, v309)
															mBase = m.M
															v334 = m.ExcPending
															if v334 != 0 {
																return int32(0)
															} else {
																v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
																if l0 == int32(0) {
																	v352 = v344
																} else {
																	if v344 == int32(0) {
																		v352 = v344
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v344
																		v352 = v344
																	}
																}
																m.G0 = v9 + int32(16528)
																return v352
															}
														} else {
															v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 28, 4))) = v309
															v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 90, 1))))
															v331 = v329 | int32(2)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 90, 1))) = uint8(v331)
															v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
															if l0 == int32(0) {
																v352 = v344
															} else {
																if v344 == int32(0) {
																	v352 = v344
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v344
																	v352 = v344
																}
															}
															m.G0 = v9 + int32(16528)
															return v352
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
func F_wolfSSL_d2i_RSAPublicKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
				v24 = F_wolfSSL_RSA_LoadDer_ex(m, v16, v22, l2, int32(2))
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

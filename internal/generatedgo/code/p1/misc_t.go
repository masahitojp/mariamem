package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TraditionalEnc_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v354 int32
	_ = v354
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	v16 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v16
	v34 = F_wc_GetKeyOID(m, l0, l1, v20+int32(4), v20, v20+int32(8), l14)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		return int32(0)
	} else {
		if v34 != int32(1) {
			v41 = v34
		} else {
			v41 = int32(0)
		}
		if v41 == int32(0) {
			v44 = int32(0)
			v46 = v20 + int32(12)
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v54 = m.G0
			v56 = v54 - int32(176)
			m.G0 = v56
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4))) = v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4))) = v44
			if v46 != 0 {
				v64 = v44
			} else {
				v64 = int32(1)
			}
			if v64 != 0 {
				v72 = int32(-173)
			} else {
				v72 = v44
			}
			v77 = int32(0)
			v78 = F_ToTraditionalInline_ex2(m, l0, v56+int32(8), l1, v56+int32(4), v77)
			mBase = m.M
			if v77 <= v78 {
				v81 = int32(-140)
			} else {
				v81 = v72
			}
			if v81 != 0 {
				v150 = v81
			} else {
				v84 = int32(0)
				base.MemoryFill(m, v56+int32(16), v84, int32(160))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 88, 4))) = v84
				v89 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 52, 1))) = uint8(v89)
				v91 = int32(9)
				if v47 <= int32(2058777634) {
					switch v47 - int32(2025223203) {
					case 0:
						v110 = v91
						v111 = int32(15940108)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 88, 4))) = v110
						v115 = v111
					case 1, 2, 3, 4:
						v115 = v44
					case 5:
						v110 = v91
						v111 = int32(15940117)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 88, 4))) = v110
						v115 = v111
					default:
						if v47 != int32(826901527) {
							v115 = v44
						} else {
							v110 = int32(7)
							v111 = int32(15940126)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 88, 4))) = v110
							v115 = v111
						}
					}
				} else {
					if v47 == int32(2058777635) {
						v110 = v91
						v111 = int32(15940136)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 88, 4))) = v110
						v115 = v111
					} else {
						if v47 != int32(2140104148) {
							v115 = v44
						} else {
							v110 = int32(3)
							v111 = int32(15940133)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 88, 4))) = v110
							v115 = v111
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 84, 4))) = v115
				if v48 == int32(0) {
					v123 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 113, 1))) = uint8(v123)
				} else {
					if v49 == int32(0) {
						v123 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 113, 1))) = uint8(v123)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 108, 4))) = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 104, 4))) = v48
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 168, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 164, 4))) = l0
				v127 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 153, 1))) = uint8(v127)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 133, 1))) = uint8(base.B2i32(v47 != int32(2025223203)))
				v138 = F_SizeASN_Items(m, int32(15940496), v56+int32(16), int32(8), v56+int32(12))
				mBase = m.M
				if v138 != 0 {
					v150 = v138
				} else {
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v139
					v150 = int32(-202)
				}
			}
			m.G0 = v56 + int32(176)
			if v150 == int32(-202) {
				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
				v161 = F_wolfSSL_Malloc(m, v160)
				mBase = m.M
				v162 = m.ExcPending
				if v162 != 0 {
					return int32(0)
				} else {
					if v161 == int32(0) {
						v363 = int32(-125)
						m.G0 = v20 + int32(16)
						return v363
					} else {
						v167 = v20 + int32(12)
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
						v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
						v171 = int32(0)
						v175 = m.G0
						v177 = v175 - int32(176)
						m.G0 = v177
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4))) = v171
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 4))) = v171
						if v167 != 0 {
							v185 = v161
						} else {
							v185 = int32(1)
						}
						if v185 != 0 {
							if l0 != 0 {
								v188 = int32(0)
							} else {
								v188 = int32(-173)
							}
							if v167 != 0 {
								v190 = v188
							} else {
								v190 = int32(-173)
							}
							if v161 != 0 {
								v192 = v190
							} else {
								v192 = int32(-173)
							}
							v193 = v192
						} else {
							v193 = v171
						}
						v198 = int32(0)
						v199 = F_ToTraditionalInline_ex2(m, l0, v177+int32(8), l1, v177+int32(4), v198)
						mBase = m.M
						if v198 <= v199 {
							v202 = int32(-140)
						} else {
							v202 = v193
						}
						if v202 != 0 {
							v271 = v202
						} else {
							v205 = int32(0)
							base.MemoryFill(m, v177+int32(16), v205, int32(160))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v205
							v210 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 52, 1))) = uint8(v210)
							v212 = int32(9)
							if v168 <= int32(2058777634) {
								switch v168 - int32(2025223203) {
								case 0:
									v231 = v212
									v232 = int32(15940108)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
									v236 = v232
								case 1, 2, 3, 4:
									v236 = v171
								case 5:
									v231 = v212
									v232 = int32(15940117)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
									v236 = v232
								default:
									if v168 != int32(826901527) {
										v236 = v171
									} else {
										v231 = int32(7)
										v232 = int32(15940126)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
										v236 = v232
									}
								}
							} else {
								if v168 == int32(2058777635) {
									v231 = v212
									v232 = int32(15940136)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
									v236 = v232
								} else {
									if v168 != int32(2140104148) {
										v236 = v171
									} else {
										v231 = int32(3)
										v232 = int32(15940133)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
										v236 = v232
									}
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 84, 4))) = v236
							if v169 == int32(0) {
								v244 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 113, 1))) = uint8(v244)
							} else {
								if v170 == int32(0) {
									v244 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 113, 1))) = uint8(v244)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 108, 4))) = v170
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 104, 4))) = v169
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 168, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 164, 4))) = l0
							v248 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 153, 1))) = uint8(v248)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 133, 1))) = uint8(base.B2i32(v168 != int32(2025223203)))
							v259 = F_SizeASN_Items(m, int32(15940496), v177+int32(16), int32(8), v177+int32(12))
							mBase = m.M
							if v259 != 0 {
								v271 = v259
							} else {
								v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = v260
								if v161 == int32(0) {
									v271 = int32(-202)
								} else {
									v269 = F_SetASN_Items(m, int32(15940496), v177+int32(16), int32(8), v161)
									mBase = m.M
									v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4)))
									v271 = v270
								}
							}
						}
						m.G0 = v177 + int32(176)
						if v271 < int32(0) {
							v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
							v282 = v279
							v283 = v271
							v284 = base.AtomicFence(m)
							if v161&int32(3) == int32(0) {
								v333 = v161
								v334 = v282
								if base.Ui32(int32(4)) <= base.Ui32(v334) {
									v339 = v334 & int32(-4)
									if v339 != 0 {
										base.MemoryFill(m, v333, int32(0), v339)
									} else {
									}
									v345 = v333 + v339
									v346 = v334 & int32(3)
								} else {
									v345 = v333
									v346 = v334
								}
								if v346 == int32(0) {
								} else {
									if v346 == int32(0) {
									} else {
										base.MemoryFill(m, v345, int32(0), v346)
									}
								}
								v354 = base.AtomicFence(m)
							} else {
								if v282 == int32(0) {
								} else {
									v291 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v291)
									v293 = int32(1)
									v294 = v282 - v293
									v296 = v161 + v293
									if v296&int32(3) == v291 {
										v333 = v296
										v334 = v294
										if base.Ui32(int32(4)) <= base.Ui32(v334) {
											v339 = v334 & int32(-4)
											if v339 != 0 {
												base.MemoryFill(m, v333, int32(0), v339)
											} else {
											}
											v345 = v333 + v339
											v346 = v334 & int32(3)
										} else {
											v345 = v333
											v346 = v334
										}
										if v346 == int32(0) {
										} else {
											if v346 == int32(0) {
											} else {
												base.MemoryFill(m, v345, int32(0), v346)
											}
										}
										v354 = base.AtomicFence(m)
									} else {
										if v294 == int32(0) {
										} else {
											v303 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 1, 1))) = uint8(v303)
											v305 = int32(2)
											v306 = v282 - v305
											v308 = v161 + v305
											if v308&int32(3) == v303 {
												v333 = v308
												v334 = v306
												if base.Ui32(int32(4)) <= base.Ui32(v334) {
													v339 = v334 & int32(-4)
													if v339 != 0 {
														base.MemoryFill(m, v333, int32(0), v339)
													} else {
													}
													v345 = v333 + v339
													v346 = v334 & int32(3)
												} else {
													v345 = v333
													v346 = v334
												}
												if v346 == int32(0) {
												} else {
													if v346 == int32(0) {
													} else {
														base.MemoryFill(m, v345, int32(0), v346)
													}
												}
												v354 = base.AtomicFence(m)
											} else {
												if v306 == int32(0) {
												} else {
													v315 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 2, 1))) = uint8(v315)
													v317 = int32(3)
													v318 = v282 - v317
													v320 = v161 + v317
													if v320&v317 == v315 {
														v333 = v320
														v334 = v318
														if base.Ui32(int32(4)) <= base.Ui32(v334) {
															v339 = v334 & int32(-4)
															if v339 != 0 {
																base.MemoryFill(m, v333, int32(0), v339)
															} else {
															}
															v345 = v333 + v339
															v346 = v334 & int32(3)
														} else {
															v345 = v333
															v346 = v334
														}
														if v346 == int32(0) {
														} else {
															if v346 == int32(0) {
															} else {
																base.MemoryFill(m, v345, int32(0), v346)
															}
														}
														v354 = base.AtomicFence(m)
													} else {
														if v318 == int32(0) {
														} else {
															v327 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 3, 1))) = uint8(v327)
															v329 = int32(4)
															v333 = v161 + v329
															v334 = v282 - v329
															if base.Ui32(int32(4)) <= base.Ui32(v334) {
																v339 = v334 & int32(-4)
																if v339 != 0 {
																	base.MemoryFill(m, v333, int32(0), v339)
																} else {
																}
																v345 = v333 + v339
																v346 = v334 & int32(3)
															} else {
																v345 = v333
																v346 = v334
															}
															if v346 == int32(0) {
															} else {
																if v346 == int32(0) {
																} else {
																	base.MemoryFill(m, v345, int32(0), v346)
																}
															}
															v354 = base.AtomicFence(m)
														}
													}
												}
											}
										}
									}
								}
							}
							F_wolfSSL_Free(m, v161)
							mBase = m.M
							v359 = m.ExcPending
							if v359 != 0 {
								return int32(0)
							} else {
								v363 = v283
								m.G0 = v20 + int32(16)
								return v363
							}
						} else {
							v280 = F_wc_EncryptPKCS8Key_ex(m, v161, v271, l2, l3, l4, l5, l6, l7, l8, l9, l10, l11, l12, l13, v20)
							mBase = m.M
							v281 = m.ExcPending
							if v281 != 0 {
								return int32(0)
							} else {
								v282 = v271
								v283 = v280
								v284 = base.AtomicFence(m)
								if v161&int32(3) == int32(0) {
									v333 = v161
									v334 = v282
									if base.Ui32(int32(4)) <= base.Ui32(v334) {
										v339 = v334 & int32(-4)
										if v339 != 0 {
											base.MemoryFill(m, v333, int32(0), v339)
										} else {
										}
										v345 = v333 + v339
										v346 = v334 & int32(3)
									} else {
										v345 = v333
										v346 = v334
									}
									if v346 == int32(0) {
									} else {
										if v346 == int32(0) {
										} else {
											base.MemoryFill(m, v345, int32(0), v346)
										}
									}
									v354 = base.AtomicFence(m)
								} else {
									if v282 == int32(0) {
									} else {
										v291 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v291)
										v293 = int32(1)
										v294 = v282 - v293
										v296 = v161 + v293
										if v296&int32(3) == v291 {
											v333 = v296
											v334 = v294
											if base.Ui32(int32(4)) <= base.Ui32(v334) {
												v339 = v334 & int32(-4)
												if v339 != 0 {
													base.MemoryFill(m, v333, int32(0), v339)
												} else {
												}
												v345 = v333 + v339
												v346 = v334 & int32(3)
											} else {
												v345 = v333
												v346 = v334
											}
											if v346 == int32(0) {
											} else {
												if v346 == int32(0) {
												} else {
													base.MemoryFill(m, v345, int32(0), v346)
												}
											}
											v354 = base.AtomicFence(m)
										} else {
											if v294 == int32(0) {
											} else {
												v303 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 1, 1))) = uint8(v303)
												v305 = int32(2)
												v306 = v282 - v305
												v308 = v161 + v305
												if v308&int32(3) == v303 {
													v333 = v308
													v334 = v306
													if base.Ui32(int32(4)) <= base.Ui32(v334) {
														v339 = v334 & int32(-4)
														if v339 != 0 {
															base.MemoryFill(m, v333, int32(0), v339)
														} else {
														}
														v345 = v333 + v339
														v346 = v334 & int32(3)
													} else {
														v345 = v333
														v346 = v334
													}
													if v346 == int32(0) {
													} else {
														if v346 == int32(0) {
														} else {
															base.MemoryFill(m, v345, int32(0), v346)
														}
													}
													v354 = base.AtomicFence(m)
												} else {
													if v306 == int32(0) {
													} else {
														v315 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 2, 1))) = uint8(v315)
														v317 = int32(3)
														v318 = v282 - v317
														v320 = v161 + v317
														if v320&v317 == v315 {
															v333 = v320
															v334 = v318
															if base.Ui32(int32(4)) <= base.Ui32(v334) {
																v339 = v334 & int32(-4)
																if v339 != 0 {
																	base.MemoryFill(m, v333, int32(0), v339)
																} else {
																}
																v345 = v333 + v339
																v346 = v334 & int32(3)
															} else {
																v345 = v333
																v346 = v334
															}
															if v346 == int32(0) {
															} else {
																if v346 == int32(0) {
																} else {
																	base.MemoryFill(m, v345, int32(0), v346)
																}
															}
															v354 = base.AtomicFence(m)
														} else {
															if v318 == int32(0) {
															} else {
																v327 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 3, 1))) = uint8(v327)
																v329 = int32(4)
																v333 = v161 + v329
																v334 = v282 - v329
																if base.Ui32(int32(4)) <= base.Ui32(v334) {
																	v339 = v334 & int32(-4)
																	if v339 != 0 {
																		base.MemoryFill(m, v333, int32(0), v339)
																	} else {
																	}
																	v345 = v333 + v339
																	v346 = v334 & int32(3)
																} else {
																	v345 = v333
																	v346 = v334
																}
																if v346 == int32(0) {
																} else {
																	if v346 == int32(0) {
																	} else {
																		base.MemoryFill(m, v345, int32(0), v346)
																	}
																}
																v354 = base.AtomicFence(m)
															}
														}
													}
												}
											}
										}
									}
								}
								F_wolfSSL_Free(m, v161)
								mBase = m.M
								v359 = m.ExcPending
								if v359 != 0 {
									return int32(0)
								} else {
									v363 = v283
									m.G0 = v20 + int32(16)
									return v363
								}
							}
						}
					}
				}
			} else {
				v158 = v150
				if v158 != 0 {
					v363 = v158
					m.G0 = v20 + int32(16)
					return v363
				} else {
					v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
					v161 = F_wolfSSL_Malloc(m, v160)
					mBase = m.M
					v162 = m.ExcPending
					if v162 != 0 {
						return int32(0)
					} else {
						if v161 == int32(0) {
							v363 = int32(-125)
							m.G0 = v20 + int32(16)
							return v363
						} else {
							v167 = v20 + int32(12)
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
							v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
							v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
							v171 = int32(0)
							v175 = m.G0
							v177 = v175 - int32(176)
							m.G0 = v177
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4))) = v171
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 4))) = v171
							if v167 != 0 {
								v185 = v161
							} else {
								v185 = int32(1)
							}
							if v185 != 0 {
								if l0 != 0 {
									v188 = int32(0)
								} else {
									v188 = int32(-173)
								}
								if v167 != 0 {
									v190 = v188
								} else {
									v190 = int32(-173)
								}
								if v161 != 0 {
									v192 = v190
								} else {
									v192 = int32(-173)
								}
								v193 = v192
							} else {
								v193 = v171
							}
							v198 = int32(0)
							v199 = F_ToTraditionalInline_ex2(m, l0, v177+int32(8), l1, v177+int32(4), v198)
							mBase = m.M
							if v198 <= v199 {
								v202 = int32(-140)
							} else {
								v202 = v193
							}
							if v202 != 0 {
								v271 = v202
							} else {
								v205 = int32(0)
								base.MemoryFill(m, v177+int32(16), v205, int32(160))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v205
								v210 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 52, 1))) = uint8(v210)
								v212 = int32(9)
								if v168 <= int32(2058777634) {
									switch v168 - int32(2025223203) {
									case 0:
										v231 = v212
										v232 = int32(15940108)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
										v236 = v232
									case 1, 2, 3, 4:
										v236 = v171
									case 5:
										v231 = v212
										v232 = int32(15940117)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
										v236 = v232
									default:
										if v168 != int32(826901527) {
											v236 = v171
										} else {
											v231 = int32(7)
											v232 = int32(15940126)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
											v236 = v232
										}
									}
								} else {
									if v168 == int32(2058777635) {
										v231 = v212
										v232 = int32(15940136)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
										v236 = v232
									} else {
										if v168 != int32(2140104148) {
											v236 = v171
										} else {
											v231 = int32(3)
											v232 = int32(15940133)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
											v236 = v232
										}
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 84, 4))) = v236
								if v169 == int32(0) {
									v244 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 113, 1))) = uint8(v244)
								} else {
									if v170 == int32(0) {
										v244 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 113, 1))) = uint8(v244)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 108, 4))) = v170
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 104, 4))) = v169
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 168, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 164, 4))) = l0
								v248 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 153, 1))) = uint8(v248)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 133, 1))) = uint8(base.B2i32(v168 != int32(2025223203)))
								v259 = F_SizeASN_Items(m, int32(15940496), v177+int32(16), int32(8), v177+int32(12))
								mBase = m.M
								if v259 != 0 {
									v271 = v259
								} else {
									v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = v260
									if v161 == int32(0) {
										v271 = int32(-202)
									} else {
										v269 = F_SetASN_Items(m, int32(15940496), v177+int32(16), int32(8), v161)
										mBase = m.M
										v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4)))
										v271 = v270
									}
								}
							}
							m.G0 = v177 + int32(176)
							if v271 < int32(0) {
								v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
								v282 = v279
								v283 = v271
								v284 = base.AtomicFence(m)
								if v161&int32(3) == int32(0) {
									v333 = v161
									v334 = v282
									if base.Ui32(int32(4)) <= base.Ui32(v334) {
										v339 = v334 & int32(-4)
										if v339 != 0 {
											base.MemoryFill(m, v333, int32(0), v339)
										} else {
										}
										v345 = v333 + v339
										v346 = v334 & int32(3)
									} else {
										v345 = v333
										v346 = v334
									}
									if v346 == int32(0) {
									} else {
										if v346 == int32(0) {
										} else {
											base.MemoryFill(m, v345, int32(0), v346)
										}
									}
									v354 = base.AtomicFence(m)
								} else {
									if v282 == int32(0) {
									} else {
										v291 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v291)
										v293 = int32(1)
										v294 = v282 - v293
										v296 = v161 + v293
										if v296&int32(3) == v291 {
											v333 = v296
											v334 = v294
											if base.Ui32(int32(4)) <= base.Ui32(v334) {
												v339 = v334 & int32(-4)
												if v339 != 0 {
													base.MemoryFill(m, v333, int32(0), v339)
												} else {
												}
												v345 = v333 + v339
												v346 = v334 & int32(3)
											} else {
												v345 = v333
												v346 = v334
											}
											if v346 == int32(0) {
											} else {
												if v346 == int32(0) {
												} else {
													base.MemoryFill(m, v345, int32(0), v346)
												}
											}
											v354 = base.AtomicFence(m)
										} else {
											if v294 == int32(0) {
											} else {
												v303 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 1, 1))) = uint8(v303)
												v305 = int32(2)
												v306 = v282 - v305
												v308 = v161 + v305
												if v308&int32(3) == v303 {
													v333 = v308
													v334 = v306
													if base.Ui32(int32(4)) <= base.Ui32(v334) {
														v339 = v334 & int32(-4)
														if v339 != 0 {
															base.MemoryFill(m, v333, int32(0), v339)
														} else {
														}
														v345 = v333 + v339
														v346 = v334 & int32(3)
													} else {
														v345 = v333
														v346 = v334
													}
													if v346 == int32(0) {
													} else {
														if v346 == int32(0) {
														} else {
															base.MemoryFill(m, v345, int32(0), v346)
														}
													}
													v354 = base.AtomicFence(m)
												} else {
													if v306 == int32(0) {
													} else {
														v315 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 2, 1))) = uint8(v315)
														v317 = int32(3)
														v318 = v282 - v317
														v320 = v161 + v317
														if v320&v317 == v315 {
															v333 = v320
															v334 = v318
															if base.Ui32(int32(4)) <= base.Ui32(v334) {
																v339 = v334 & int32(-4)
																if v339 != 0 {
																	base.MemoryFill(m, v333, int32(0), v339)
																} else {
																}
																v345 = v333 + v339
																v346 = v334 & int32(3)
															} else {
																v345 = v333
																v346 = v334
															}
															if v346 == int32(0) {
															} else {
																if v346 == int32(0) {
																} else {
																	base.MemoryFill(m, v345, int32(0), v346)
																}
															}
															v354 = base.AtomicFence(m)
														} else {
															if v318 == int32(0) {
															} else {
																v327 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 3, 1))) = uint8(v327)
																v329 = int32(4)
																v333 = v161 + v329
																v334 = v282 - v329
																if base.Ui32(int32(4)) <= base.Ui32(v334) {
																	v339 = v334 & int32(-4)
																	if v339 != 0 {
																		base.MemoryFill(m, v333, int32(0), v339)
																	} else {
																	}
																	v345 = v333 + v339
																	v346 = v334 & int32(3)
																} else {
																	v345 = v333
																	v346 = v334
																}
																if v346 == int32(0) {
																} else {
																	if v346 == int32(0) {
																	} else {
																		base.MemoryFill(m, v345, int32(0), v346)
																	}
																}
																v354 = base.AtomicFence(m)
															}
														}
													}
												}
											}
										}
									}
								}
								F_wolfSSL_Free(m, v161)
								mBase = m.M
								v359 = m.ExcPending
								if v359 != 0 {
									return int32(0)
								} else {
									v363 = v283
									m.G0 = v20 + int32(16)
									return v363
								}
							} else {
								v280 = F_wc_EncryptPKCS8Key_ex(m, v161, v271, l2, l3, l4, l5, l6, l7, l8, l9, l10, l11, l12, l13, v20)
								mBase = m.M
								v281 = m.ExcPending
								if v281 != 0 {
									return int32(0)
								} else {
									v282 = v271
									v283 = v280
									v284 = base.AtomicFence(m)
									if v161&int32(3) == int32(0) {
										v333 = v161
										v334 = v282
										if base.Ui32(int32(4)) <= base.Ui32(v334) {
											v339 = v334 & int32(-4)
											if v339 != 0 {
												base.MemoryFill(m, v333, int32(0), v339)
											} else {
											}
											v345 = v333 + v339
											v346 = v334 & int32(3)
										} else {
											v345 = v333
											v346 = v334
										}
										if v346 == int32(0) {
										} else {
											if v346 == int32(0) {
											} else {
												base.MemoryFill(m, v345, int32(0), v346)
											}
										}
										v354 = base.AtomicFence(m)
									} else {
										if v282 == int32(0) {
										} else {
											v291 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v291)
											v293 = int32(1)
											v294 = v282 - v293
											v296 = v161 + v293
											if v296&int32(3) == v291 {
												v333 = v296
												v334 = v294
												if base.Ui32(int32(4)) <= base.Ui32(v334) {
													v339 = v334 & int32(-4)
													if v339 != 0 {
														base.MemoryFill(m, v333, int32(0), v339)
													} else {
													}
													v345 = v333 + v339
													v346 = v334 & int32(3)
												} else {
													v345 = v333
													v346 = v334
												}
												if v346 == int32(0) {
												} else {
													if v346 == int32(0) {
													} else {
														base.MemoryFill(m, v345, int32(0), v346)
													}
												}
												v354 = base.AtomicFence(m)
											} else {
												if v294 == int32(0) {
												} else {
													v303 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 1, 1))) = uint8(v303)
													v305 = int32(2)
													v306 = v282 - v305
													v308 = v161 + v305
													if v308&int32(3) == v303 {
														v333 = v308
														v334 = v306
														if base.Ui32(int32(4)) <= base.Ui32(v334) {
															v339 = v334 & int32(-4)
															if v339 != 0 {
																base.MemoryFill(m, v333, int32(0), v339)
															} else {
															}
															v345 = v333 + v339
															v346 = v334 & int32(3)
														} else {
															v345 = v333
															v346 = v334
														}
														if v346 == int32(0) {
														} else {
															if v346 == int32(0) {
															} else {
																base.MemoryFill(m, v345, int32(0), v346)
															}
														}
														v354 = base.AtomicFence(m)
													} else {
														if v306 == int32(0) {
														} else {
															v315 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 2, 1))) = uint8(v315)
															v317 = int32(3)
															v318 = v282 - v317
															v320 = v161 + v317
															if v320&v317 == v315 {
																v333 = v320
																v334 = v318
																if base.Ui32(int32(4)) <= base.Ui32(v334) {
																	v339 = v334 & int32(-4)
																	if v339 != 0 {
																		base.MemoryFill(m, v333, int32(0), v339)
																	} else {
																	}
																	v345 = v333 + v339
																	v346 = v334 & int32(3)
																} else {
																	v345 = v333
																	v346 = v334
																}
																if v346 == int32(0) {
																} else {
																	if v346 == int32(0) {
																	} else {
																		base.MemoryFill(m, v345, int32(0), v346)
																	}
																}
																v354 = base.AtomicFence(m)
															} else {
																if v318 == int32(0) {
																} else {
																	v327 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 3, 1))) = uint8(v327)
																	v329 = int32(4)
																	v333 = v161 + v329
																	v334 = v282 - v329
																	if base.Ui32(int32(4)) <= base.Ui32(v334) {
																		v339 = v334 & int32(-4)
																		if v339 != 0 {
																			base.MemoryFill(m, v333, int32(0), v339)
																		} else {
																		}
																		v345 = v333 + v339
																		v346 = v334 & int32(3)
																	} else {
																		v345 = v333
																		v346 = v334
																	}
																	if v346 == int32(0) {
																	} else {
																		if v346 == int32(0) {
																		} else {
																			base.MemoryFill(m, v345, int32(0), v346)
																		}
																	}
																	v354 = base.AtomicFence(m)
																}
															}
														}
													}
												}
											}
										}
									}
									F_wolfSSL_Free(m, v161)
									mBase = m.M
									v359 = m.ExcPending
									if v359 != 0 {
										return int32(0)
									} else {
										v363 = v283
										m.G0 = v20 + int32(16)
										return v363
									}
								}
							}
						}
					}
				}
			}
		} else {
			v158 = v41
			if v158 != 0 {
				v363 = v158
				m.G0 = v20 + int32(16)
				return v363
			} else {
				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
				v161 = F_wolfSSL_Malloc(m, v160)
				mBase = m.M
				v162 = m.ExcPending
				if v162 != 0 {
					return int32(0)
				} else {
					if v161 == int32(0) {
						v363 = int32(-125)
						m.G0 = v20 + int32(16)
						return v363
					} else {
						v167 = v20 + int32(12)
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
						v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
						v171 = int32(0)
						v175 = m.G0
						v177 = v175 - int32(176)
						m.G0 = v177
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4))) = v171
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 4))) = v171
						if v167 != 0 {
							v185 = v161
						} else {
							v185 = int32(1)
						}
						if v185 != 0 {
							if l0 != 0 {
								v188 = int32(0)
							} else {
								v188 = int32(-173)
							}
							if v167 != 0 {
								v190 = v188
							} else {
								v190 = int32(-173)
							}
							if v161 != 0 {
								v192 = v190
							} else {
								v192 = int32(-173)
							}
							v193 = v192
						} else {
							v193 = v171
						}
						v198 = int32(0)
						v199 = F_ToTraditionalInline_ex2(m, l0, v177+int32(8), l1, v177+int32(4), v198)
						mBase = m.M
						if v198 <= v199 {
							v202 = int32(-140)
						} else {
							v202 = v193
						}
						if v202 != 0 {
							v271 = v202
						} else {
							v205 = int32(0)
							base.MemoryFill(m, v177+int32(16), v205, int32(160))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v205
							v210 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 52, 1))) = uint8(v210)
							v212 = int32(9)
							if v168 <= int32(2058777634) {
								switch v168 - int32(2025223203) {
								case 0:
									v231 = v212
									v232 = int32(15940108)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
									v236 = v232
								case 1, 2, 3, 4:
									v236 = v171
								case 5:
									v231 = v212
									v232 = int32(15940117)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
									v236 = v232
								default:
									if v168 != int32(826901527) {
										v236 = v171
									} else {
										v231 = int32(7)
										v232 = int32(15940126)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
										v236 = v232
									}
								}
							} else {
								if v168 == int32(2058777635) {
									v231 = v212
									v232 = int32(15940136)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
									v236 = v232
								} else {
									if v168 != int32(2140104148) {
										v236 = v171
									} else {
										v231 = int32(3)
										v232 = int32(15940133)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 4))) = v231
										v236 = v232
									}
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 84, 4))) = v236
							if v169 == int32(0) {
								v244 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 113, 1))) = uint8(v244)
							} else {
								if v170 == int32(0) {
									v244 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 113, 1))) = uint8(v244)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 108, 4))) = v170
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 104, 4))) = v169
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 168, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 164, 4))) = l0
							v248 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 153, 1))) = uint8(v248)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 133, 1))) = uint8(base.B2i32(v168 != int32(2025223203)))
							v259 = F_SizeASN_Items(m, int32(15940496), v177+int32(16), int32(8), v177+int32(12))
							mBase = m.M
							if v259 != 0 {
								v271 = v259
							} else {
								v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = v260
								if v161 == int32(0) {
									v271 = int32(-202)
								} else {
									v269 = F_SetASN_Items(m, int32(15940496), v177+int32(16), int32(8), v161)
									mBase = m.M
									v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4)))
									v271 = v270
								}
							}
						}
						m.G0 = v177 + int32(176)
						if v271 < int32(0) {
							v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
							v282 = v279
							v283 = v271
							v284 = base.AtomicFence(m)
							if v161&int32(3) == int32(0) {
								v333 = v161
								v334 = v282
								if base.Ui32(int32(4)) <= base.Ui32(v334) {
									v339 = v334 & int32(-4)
									if v339 != 0 {
										base.MemoryFill(m, v333, int32(0), v339)
									} else {
									}
									v345 = v333 + v339
									v346 = v334 & int32(3)
								} else {
									v345 = v333
									v346 = v334
								}
								if v346 == int32(0) {
								} else {
									if v346 == int32(0) {
									} else {
										base.MemoryFill(m, v345, int32(0), v346)
									}
								}
								v354 = base.AtomicFence(m)
							} else {
								if v282 == int32(0) {
								} else {
									v291 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v291)
									v293 = int32(1)
									v294 = v282 - v293
									v296 = v161 + v293
									if v296&int32(3) == v291 {
										v333 = v296
										v334 = v294
										if base.Ui32(int32(4)) <= base.Ui32(v334) {
											v339 = v334 & int32(-4)
											if v339 != 0 {
												base.MemoryFill(m, v333, int32(0), v339)
											} else {
											}
											v345 = v333 + v339
											v346 = v334 & int32(3)
										} else {
											v345 = v333
											v346 = v334
										}
										if v346 == int32(0) {
										} else {
											if v346 == int32(0) {
											} else {
												base.MemoryFill(m, v345, int32(0), v346)
											}
										}
										v354 = base.AtomicFence(m)
									} else {
										if v294 == int32(0) {
										} else {
											v303 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 1, 1))) = uint8(v303)
											v305 = int32(2)
											v306 = v282 - v305
											v308 = v161 + v305
											if v308&int32(3) == v303 {
												v333 = v308
												v334 = v306
												if base.Ui32(int32(4)) <= base.Ui32(v334) {
													v339 = v334 & int32(-4)
													if v339 != 0 {
														base.MemoryFill(m, v333, int32(0), v339)
													} else {
													}
													v345 = v333 + v339
													v346 = v334 & int32(3)
												} else {
													v345 = v333
													v346 = v334
												}
												if v346 == int32(0) {
												} else {
													if v346 == int32(0) {
													} else {
														base.MemoryFill(m, v345, int32(0), v346)
													}
												}
												v354 = base.AtomicFence(m)
											} else {
												if v306 == int32(0) {
												} else {
													v315 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 2, 1))) = uint8(v315)
													v317 = int32(3)
													v318 = v282 - v317
													v320 = v161 + v317
													if v320&v317 == v315 {
														v333 = v320
														v334 = v318
														if base.Ui32(int32(4)) <= base.Ui32(v334) {
															v339 = v334 & int32(-4)
															if v339 != 0 {
																base.MemoryFill(m, v333, int32(0), v339)
															} else {
															}
															v345 = v333 + v339
															v346 = v334 & int32(3)
														} else {
															v345 = v333
															v346 = v334
														}
														if v346 == int32(0) {
														} else {
															if v346 == int32(0) {
															} else {
																base.MemoryFill(m, v345, int32(0), v346)
															}
														}
														v354 = base.AtomicFence(m)
													} else {
														if v318 == int32(0) {
														} else {
															v327 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 3, 1))) = uint8(v327)
															v329 = int32(4)
															v333 = v161 + v329
															v334 = v282 - v329
															if base.Ui32(int32(4)) <= base.Ui32(v334) {
																v339 = v334 & int32(-4)
																if v339 != 0 {
																	base.MemoryFill(m, v333, int32(0), v339)
																} else {
																}
																v345 = v333 + v339
																v346 = v334 & int32(3)
															} else {
																v345 = v333
																v346 = v334
															}
															if v346 == int32(0) {
															} else {
																if v346 == int32(0) {
																} else {
																	base.MemoryFill(m, v345, int32(0), v346)
																}
															}
															v354 = base.AtomicFence(m)
														}
													}
												}
											}
										}
									}
								}
							}
							F_wolfSSL_Free(m, v161)
							mBase = m.M
							v359 = m.ExcPending
							if v359 != 0 {
								return int32(0)
							} else {
								v363 = v283
								m.G0 = v20 + int32(16)
								return v363
							}
						} else {
							v280 = F_wc_EncryptPKCS8Key_ex(m, v161, v271, l2, l3, l4, l5, l6, l7, l8, l9, l10, l11, l12, l13, v20)
							mBase = m.M
							v281 = m.ExcPending
							if v281 != 0 {
								return int32(0)
							} else {
								v282 = v271
								v283 = v280
								v284 = base.AtomicFence(m)
								if v161&int32(3) == int32(0) {
									v333 = v161
									v334 = v282
									if base.Ui32(int32(4)) <= base.Ui32(v334) {
										v339 = v334 & int32(-4)
										if v339 != 0 {
											base.MemoryFill(m, v333, int32(0), v339)
										} else {
										}
										v345 = v333 + v339
										v346 = v334 & int32(3)
									} else {
										v345 = v333
										v346 = v334
									}
									if v346 == int32(0) {
									} else {
										if v346 == int32(0) {
										} else {
											base.MemoryFill(m, v345, int32(0), v346)
										}
									}
									v354 = base.AtomicFence(m)
								} else {
									if v282 == int32(0) {
									} else {
										v291 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))) = uint8(v291)
										v293 = int32(1)
										v294 = v282 - v293
										v296 = v161 + v293
										if v296&int32(3) == v291 {
											v333 = v296
											v334 = v294
											if base.Ui32(int32(4)) <= base.Ui32(v334) {
												v339 = v334 & int32(-4)
												if v339 != 0 {
													base.MemoryFill(m, v333, int32(0), v339)
												} else {
												}
												v345 = v333 + v339
												v346 = v334 & int32(3)
											} else {
												v345 = v333
												v346 = v334
											}
											if v346 == int32(0) {
											} else {
												if v346 == int32(0) {
												} else {
													base.MemoryFill(m, v345, int32(0), v346)
												}
											}
											v354 = base.AtomicFence(m)
										} else {
											if v294 == int32(0) {
											} else {
												v303 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 1, 1))) = uint8(v303)
												v305 = int32(2)
												v306 = v282 - v305
												v308 = v161 + v305
												if v308&int32(3) == v303 {
													v333 = v308
													v334 = v306
													if base.Ui32(int32(4)) <= base.Ui32(v334) {
														v339 = v334 & int32(-4)
														if v339 != 0 {
															base.MemoryFill(m, v333, int32(0), v339)
														} else {
														}
														v345 = v333 + v339
														v346 = v334 & int32(3)
													} else {
														v345 = v333
														v346 = v334
													}
													if v346 == int32(0) {
													} else {
														if v346 == int32(0) {
														} else {
															base.MemoryFill(m, v345, int32(0), v346)
														}
													}
													v354 = base.AtomicFence(m)
												} else {
													if v306 == int32(0) {
													} else {
														v315 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 2, 1))) = uint8(v315)
														v317 = int32(3)
														v318 = v282 - v317
														v320 = v161 + v317
														if v320&v317 == v315 {
															v333 = v320
															v334 = v318
															if base.Ui32(int32(4)) <= base.Ui32(v334) {
																v339 = v334 & int32(-4)
																if v339 != 0 {
																	base.MemoryFill(m, v333, int32(0), v339)
																} else {
																}
																v345 = v333 + v339
																v346 = v334 & int32(3)
															} else {
																v345 = v333
																v346 = v334
															}
															if v346 == int32(0) {
															} else {
																if v346 == int32(0) {
																} else {
																	base.MemoryFill(m, v345, int32(0), v346)
																}
															}
															v354 = base.AtomicFence(m)
														} else {
															if v318 == int32(0) {
															} else {
																v327 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 3, 1))) = uint8(v327)
																v329 = int32(4)
																v333 = v161 + v329
																v334 = v282 - v329
																if base.Ui32(int32(4)) <= base.Ui32(v334) {
																	v339 = v334 & int32(-4)
																	if v339 != 0 {
																		base.MemoryFill(m, v333, int32(0), v339)
																	} else {
																	}
																	v345 = v333 + v339
																	v346 = v334 & int32(3)
																} else {
																	v345 = v333
																	v346 = v334
																}
																if v346 == int32(0) {
																} else {
																	if v346 == int32(0) {
																	} else {
																		base.MemoryFill(m, v345, int32(0), v346)
																	}
																}
																v354 = base.AtomicFence(m)
															}
														}
													}
												}
											}
										}
									}
								}
								F_wolfSSL_Free(m, v161)
								mBase = m.M
								v359 = m.ExcPending
								if v359 != 0 {
									return int32(0)
								} else {
									v363 = v283
									m.G0 = v20 + int32(16)
									return v363
								}
							}
						}
					}
				}
			}
		}
	}
}
func F___towrite(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v3 - int32(1) | v3
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v8&int32(8) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v8 | int32(32)
		return int32(-1)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v18
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v18 + v21
		return int32(0)
	}
}
func F__tr_flush_bits(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
	if v3 == int32(16) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v7 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v6 + v7
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+v10)), 0, 1))) = uint8(v12)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v14 + v7
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v18)), 0, 1))) = uint8(v20)
		v22 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v22)
		v41 = v22
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v41
	} else {
		if v3 < int32(8) {
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v27 + int32(1)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v31)), 0, 1))) = uint8(v33)
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v35)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
			v41 = v37 - int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v41
		}
	}
	return
}
func F__tr_stored_block(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	v3 = l2
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
	if int32(14) <= v7 {
		v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))))
		v12 = v10 | l3<<(uint(v7)%32)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v12)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v15 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v14 + v15
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v18)), 0, 1))) = uint8(v12)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v21 + v15
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v25)), 0, 1))) = uint8(v27)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
		v34 = int32(base.Ui32(l3&int32(65535)) >> (uint(int32(16)-v32) % 32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v34)
		v46 = v34
		v47 = v32 - int32(13)
	} else {
		v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))))
		v40 = v38 | l3<<(uint(v7)%32)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v40)
		v46 = v40
		v47 = v7 + int32(3)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v47
	if int32(9) <= v47 {
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v52 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v51 + v52
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v55)), 0, 1))) = uint8(v46)
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v58 + v52
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v62)), 0, 1))) = uint8(v64)
	} else {
		if v47 <= int32(0) {
		} else {
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v68 + int32(1)
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v72)), 0, 1))) = uint8(v46)
		}
	}
	v76 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v76)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v76
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v82 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v81 + v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5824, 4))) = (v78-v82)&int32(7) + v82
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v92)), 0, 1))) = uint8(v3)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v95 + v82
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v101 = int32(8)
	v102 = int32(base.Ui32(v3) >> (uint(v101) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v99)), 0, 1))) = uint8(v102)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v104 + v82
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v111 = v3 ^ int32(65535)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v108)), 0, 1))) = uint8(v111)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v113 + v82
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v120 = int32(base.Ui32(v111) >> (uint(v101) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v117)), 0, 1))) = uint8(v120)
	if v3 == v76 {
	} else {
		if v3 == int32(0) {
		} else {
			v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			base.MemoryCopy(m, v126+v127, l1, v3)
		}
	}
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v130 + v3
	return
}
func F_tpool_wait_begin(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v2 = m.G1
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+int32(376))), 0, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
		m.T0[v7].(func(*base.Module, int32))(m, v5)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F_truncate_io_cache(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int64
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int64
	_ = v21
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v6 = F_my_seek(m, v2, int64(0), int32(2), int32(0))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		if v6 == int64(0) {
			return
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
			v14 = F_my_chsize(m, v10, int64(0), int32(0), int32(16))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				if v14 != 0 {
					return
				} else {
					v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 150, 1))))
					if v16&int32(48) == int32(0) {
						return
					} else {
						v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
						if v21 == int64(0) {
							return
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = int64(0)
							v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999472, 0, 4)))
							v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, l0+int32(80), int32(1))
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			}
		}
	}
}

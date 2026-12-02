package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_PKCS12_PBKDF(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_wc_PKCS12_PBKDF_ex(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, l8)
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_wc_PKCS12_shroud_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v301 int32
	_ = v301
	v11 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(48)
	m.G0 = v21
	v23 = int32(-173)
	if l4 == v11 {
		v301 = v23
		m.G0 = v21 + int32(48)
		return v301
	} else {
		if l7 == int32(0) {
			v301 = v23
			m.G0 = v21 + int32(48)
			return v301
		} else {
			if l2 == int32(0) {
				v38 = int32(-6)
				v39 = int32(0)
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v33 = int32(6)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4))) = v32 - v33
				v38 = v11
				v39 = l2 + v33
			}
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if l6 < int32(0) {
				v43 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v43
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v43
				v53 = F_wc_GetKeyOID(m, l4, l5, v21+int32(16), v21+int32(12), v21+int32(8), v40)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					if v53 < int32(0) {
						v301 = v53
					} else {
						v60 = v21 + int32(44)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
						v64 = int32(0)
						v68 = m.G0
						v70 = v68 - int32(176)
						m.G0 = v70
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))) = v64
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v64
						if v60 != 0 {
							v78 = v39
						} else {
							v78 = int32(1)
						}
						if v78 != 0 {
							if l4 != 0 {
								v81 = int32(0)
							} else {
								v81 = int32(-173)
							}
							if v60 != 0 {
								v83 = v81
							} else {
								v83 = int32(-173)
							}
							if v39 != 0 {
								v85 = v83
							} else {
								v85 = int32(-173)
							}
							v86 = v85
						} else {
							v86 = v64
						}
						v91 = int32(0)
						v92 = F_ToTraditionalInline_ex2(m, l4, v70+int32(8), l5, v70+int32(4), v91)
						mBase = m.M
						if v91 <= v92 {
							v95 = int32(-140)
						} else {
							v95 = v86
						}
						if v95 != 0 {
							v164 = v95
						} else {
							v98 = int32(0)
							base.MemoryFill(m, v70+int32(16), v98, int32(160))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 88, 4))) = v98
							v103 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 52, 1))) = uint8(v103)
							v105 = int32(9)
							if v61 <= int32(2058777634) {
								switch v61 - int32(2025223203) {
								case 0:
									v124 = v105
									v125 = int32(15937980)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 88, 4))) = v124
									v129 = v125
								case 1, 2, 3, 4:
									v129 = v64
								case 5:
									v124 = v105
									v125 = int32(15937989)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 88, 4))) = v124
									v129 = v125
								default:
									if v61 != int32(826901527) {
										v129 = v64
									} else {
										v124 = int32(7)
										v125 = int32(15937998)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 88, 4))) = v124
										v129 = v125
									}
								}
							} else {
								if v61 == int32(2058777635) {
									v124 = v105
									v125 = int32(15938008)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 88, 4))) = v124
									v129 = v125
								} else {
									if v61 != int32(2140104148) {
										v129 = v64
									} else {
										v124 = int32(3)
										v125 = int32(15938005)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 88, 4))) = v124
										v129 = v125
									}
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4))) = v129
							if v62 == int32(0) {
								v137 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 113, 1))) = uint8(v137)
							} else {
								if v63 == int32(0) {
									v137 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 113, 1))) = uint8(v137)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 108, 4))) = v63
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 104, 4))) = v62
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 168, 4))) = l5
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 164, 4))) = l4
							v141 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 153, 1))) = uint8(v141)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 133, 1))) = uint8(base.B2i32(v61 != int32(2025223203)))
							v152 = F_SizeASN_Items(m, int32(15938368), v70+int32(16), int32(8), v70+int32(12))
							mBase = m.M
							if v152 != 0 {
								v164 = v152
							} else {
								v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v153
								if v39 == int32(0) {
									v164 = int32(-202)
								} else {
									v162 = F_SetASN_Items(m, int32(15938368), v70+int32(16), int32(8), v39)
									mBase = m.M
									v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
									v164 = v163
								}
							}
						}
						m.G0 = v70 + int32(176)
						v212 = v164
						v213 = int32(-202)
						if v212 == v213 {
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216 + int32(6)
							v301 = v213
						} else {
							v222 = base.B2i32(v212 < int32(0))
							if v212 < int32(0) {
								v223 = v212
							} else {
								v223 = int32(-173)
							}
							if l2 == int32(0) {
								v301 = v223
							} else {
								if v212 < int32(0) {
									v301 = v223
								} else {
									v226 = int32(0)
									v227 = l2 + v38
									if v227 == v226 {
										v232 = int32(1)
										if base.Ui32(v212) < base.Ui32(int32(128)) {
											v285 = v232
										} else {
											v246 = v232
											v247 = v226
											if base.Ui32(int32(16777215)) < base.Ui32(v212) {
												v259 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v212) {
													v259 = int32(3)
												} else {
													if base.Ui32(v212) < base.Ui32(int32(256)) {
														v258 = int32(1)
													} else {
														v258 = int32(2)
													}
													v259 = v258
												}
											}
											if v227 != 0 {
												v261 = v259 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))) = uint8(v261)
												v263 = v246
												v266 = v259
												for {
													v269 = int32(255)
													v275 = int32(base.Ui32(v212) >> (uint(v266&v269<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263+v247)), 0, 1))) = uint8(v275)
													v277 = int32(1)
													v278 = v263 + v277
													v280 = v266 - v277
													if v280&v269 != 0 {
														v263 = v278
														v266 = v280
														continue
													} else {
														break
													}
													break
												}
												v285 = v278
											} else {
												v285 = v259 + int32(1)
											}
										}
									} else {
										v235 = int32(160)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))) = uint8(v235)
										v238 = int32(1)
										v240 = v227 + v238
										if base.Ui32(int32(127)) < base.Ui32(v212) {
											v246 = v238
											v247 = v240
											if base.Ui32(int32(16777215)) < base.Ui32(v212) {
												v259 = int32(4)
											} else {
												if base.Ui32(int32(65535)) < base.Ui32(v212) {
													v259 = int32(3)
												} else {
													if base.Ui32(v212) < base.Ui32(int32(256)) {
														v258 = int32(1)
													} else {
														v258 = int32(2)
													}
													v259 = v258
												}
											}
											if v227 != 0 {
												v261 = v259 | int32(128)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))) = uint8(v261)
												v263 = v246
												v266 = v259
												for {
													v269 = int32(255)
													v275 = int32(base.Ui32(v212) >> (uint(v266&v269<<(uint(int32(3))%32)-int32(8)) % 32))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263+v247)), 0, 1))) = uint8(v275)
													v277 = int32(1)
													v278 = v263 + v277
													v280 = v266 - v277
													if v280&v269 != 0 {
														v263 = v278
														v266 = v280
														continue
													} else {
														break
													}
													break
												}
												v285 = v278
											} else {
												v285 = v259 + int32(1)
											}
										} else {
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))) = uint8(v212)
											v285 = v238
										}
									}
									v291 = v285 + int32(1)
									if v212 != 0 {
										base.MemoryCopy(m, v227+v291, l2+int32(6), v212)
									} else {
									}
									v301 = v212 + v291
								}
							}
						}
					}
					m.G0 = v21 + int32(48)
					return v301
				}
			} else {
				v172 = l6 - int32(1)
				if base.Ui32(int32(4)) < base.Ui32(v172) {
					v301 = int32(-133)
					m.G0 = v21 + int32(48)
					return v301
				} else {
					v176 = v172 << (uint(int32(2)) % 32)
					v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+int32(15986460))), 0, 4)))
					v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(15986440)+v176)), 0, 4)))
					v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(15986496)+v172)), 0, 1))))
					v189 = F_wc_RNG_GenerateBlock(m, l1, v21+int32(16), v188)
					mBase = m.M
					v190 = m.ExcPending
					if v190 != 0 {
						return int32(0)
					} else {
						if v189 < int32(0) {
							v301 = v189
							m.G0 = v21 + int32(48)
							return v301
						} else {
							v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(15986488)+v172)), 0, 1))))
							v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(15986480)+v172)), 0, 1))))
							v205 = F_TraditionalEnc_ex(m, l4, l5, v39, v21+int32(44), l7, l8, v198, v202, v179, v21+int32(16), v188, l9, v182, l1, v40)
							mBase = m.M
							v206 = m.ExcPending
							if v206 != 0 {
								return int32(0)
							} else {
								v212 = v205
								v213 = int32(-202)
								if v212 == v213 {
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216 + int32(6)
									v301 = v213
								} else {
									v222 = base.B2i32(v212 < int32(0))
									if v212 < int32(0) {
										v223 = v212
									} else {
										v223 = int32(-173)
									}
									if l2 == int32(0) {
										v301 = v223
									} else {
										if v212 < int32(0) {
											v301 = v223
										} else {
											v226 = int32(0)
											v227 = l2 + v38
											if v227 == v226 {
												v232 = int32(1)
												if base.Ui32(v212) < base.Ui32(int32(128)) {
													v285 = v232
												} else {
													v246 = v232
													v247 = v226
													if base.Ui32(int32(16777215)) < base.Ui32(v212) {
														v259 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v212) {
															v259 = int32(3)
														} else {
															if base.Ui32(v212) < base.Ui32(int32(256)) {
																v258 = int32(1)
															} else {
																v258 = int32(2)
															}
															v259 = v258
														}
													}
													if v227 != 0 {
														v261 = v259 | int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))) = uint8(v261)
														v263 = v246
														v266 = v259
														for {
															v269 = int32(255)
															v275 = int32(base.Ui32(v212) >> (uint(v266&v269<<(uint(int32(3))%32)-int32(8)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263+v247)), 0, 1))) = uint8(v275)
															v277 = int32(1)
															v278 = v263 + v277
															v280 = v266 - v277
															if v280&v269 != 0 {
																v263 = v278
																v266 = v280
																continue
															} else {
																break
															}
															break
														}
														v285 = v278
													} else {
														v285 = v259 + int32(1)
													}
												}
											} else {
												v235 = int32(160)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 1))) = uint8(v235)
												v238 = int32(1)
												v240 = v227 + v238
												if base.Ui32(int32(127)) < base.Ui32(v212) {
													v246 = v238
													v247 = v240
													if base.Ui32(int32(16777215)) < base.Ui32(v212) {
														v259 = int32(4)
													} else {
														if base.Ui32(int32(65535)) < base.Ui32(v212) {
															v259 = int32(3)
														} else {
															if base.Ui32(v212) < base.Ui32(int32(256)) {
																v258 = int32(1)
															} else {
																v258 = int32(2)
															}
															v259 = v258
														}
													}
													if v227 != 0 {
														v261 = v259 | int32(128)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))) = uint8(v261)
														v263 = v246
														v266 = v259
														for {
															v269 = int32(255)
															v275 = int32(base.Ui32(v212) >> (uint(v266&v269<<(uint(int32(3))%32)-int32(8)) % 32))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263+v247)), 0, 1))) = uint8(v275)
															v277 = int32(1)
															v278 = v263 + v277
															v280 = v266 - v277
															if v280&v269 != 0 {
																v263 = v278
																v266 = v280
																continue
															} else {
																break
															}
															break
														}
														v285 = v278
													} else {
														v285 = v259 + int32(1)
													}
												} else {
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))) = uint8(v212)
													v285 = v238
												}
											}
											v291 = v285 + int32(1)
											if v212 != 0 {
												base.MemoryCopy(m, v227+v291, l2+int32(6), v212)
											} else {
											}
											v301 = v212 + v291
										}
									}
								}
								m.G0 = v21 + int32(48)
								return v301
							}
						}
					}
				}
			}
		}
	}
}
func F_wc_PKCS12_verify_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 + int32(-64)
	m.G0 = v13
	v15 = int32(-173)
	if l0 == v4 {
		v149 = v15
		m.G0 = v13 - int32(-64)
		return v149
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v18 == int32(0) {
			v149 = v15
			m.G0 = v13 - int32(-64)
			return v149
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
			if v21 == int32(0) {
				v149 = v15
				m.G0 = v13 - int32(-64)
				return v149
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v24 == int32(0) {
					v149 = v15
					m.G0 = v13 - int32(-64)
					return v149
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
					if base.Ui32(int32(64)) < base.Ui32(v27) {
						v149 = v15
						m.G0 = v13 - int32(-64)
						return v149
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
						v31 = F_wc_PKCS12_create_mac(m, l0, v21, v30, l1, l2, v13)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							if v31 < int32(0) {
								v149 = v31
							} else {
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
								if int32(0) < v37 {
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
									v41 = int32(0)
									if base.Ui32(int32(4)) <= base.Ui32(v37) {
										v46 = v37 & int32(2147483644)
										v47 = v13
										v50 = v40
										v51, v51__h = 0x0, 0x0
										v52 = v46
										for {
											v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
											v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
											v63, v63__h = base.Simd_p_fx235(m, v57^v58, v51, v51__h)
											v64 = int32(4)
											v69 = v52 - v64
											if v69 != 0 {
												v47 = v47 + v64
												v50 = v50 + v64
												v51, v51__h = v63, v63__h
												v52 = v69
												continue
											} else {
												break
											}
											break
										}
										v72, v72__h = base.Simd_p_fx236(m, v63, v63__h)
										__sv1, __sv1__h = base.Simd_p_fx222(m, v72, v72__h)
										v77 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
										if v46 == v37 {
											v117 = v77
										} else {
											v80 = v46
											v84 = v77
											v92 = v80 + v40
											v94 = v37 - v80
											v95 = v80 + v13
											v97 = v84
											for {
												v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
												v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
												v105 = v97 | (v102 ^ v103)
												v106 = int32(1)
												v111 = v94 - v106
												if v111 != 0 {
													v92 = v92 + v106
													v94 = v111
													v95 = v95 + v106
													v97 = v105
													continue
												} else {
													break
												}
												break
											}
											v117 = v105
										}
									} else {
										v80 = v41
										v84 = v41
										v92 = v80 + v40
										v94 = v37 - v80
										v95 = v80 + v13
										v97 = v84
										for {
											v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
											v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
											v105 = v97 | (v102 ^ v103)
											v106 = int32(1)
											v111 = v94 - v106
											if v111 != 0 {
												v92 = v92 + v106
												v94 = v111
												v95 = v95 + v106
												v97 = v105
												continue
											} else {
												break
											}
											break
										}
										v117 = v105
									}
									if v117 != 0 {
										v124 = int32(-213)
									} else {
										v124 = int32(0)
									}
									v133 = v124
								} else {
									v133 = v4
								}
								v135 = base.AtomicFence(m)
								v136, v136__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v13, int32(48), v136, v136__h)
								base.Simd_p_v128_store(m, v13, int32(32), v136, v136__h)
								base.Simd_p_v128_store(m, v13, int32(16), v136, v136__h)
								base.Simd_p_v128_store(m, v13, int32(0), v136, v136__h)
								v145 = base.AtomicFence(m)
								v149 = v133
							}
							m.G0 = v13 - int32(-64)
							return v149
						}
					}
				}
			}
		}
	}
}

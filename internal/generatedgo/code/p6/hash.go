package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_HashRaw(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95, v95__h uint64
	_, _ = v95, v95__h
	var v98 int32
	_ = v98
	var v99, v99__h uint64
	_, _ = v99, v99__h
	var v102 int32
	_ = v102
	var v103, v103__h uint64
	_, _ = v103, v103__h
	var v106 int32
	_ = v106
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v291 int32
	_ = v291
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v9 == int32(0) {
		v291 = int32(-173)
		return v291
	} else {
		v15 = F_wc_ShaUpdate(m, v9+int32(360), l1, l2)
		mBase = m.M
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v18 = v16 + int32(460)
		v24 = m.G0
		v26 = v24 - int32(16)
		m.G0 = v26
		if v18 == int32(0) {
		} else {
			if l2 != 0 {
				v32 = l1
			} else {
				v32 = int32(1)
			}
			if v32 == int32(0) {
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				if base.Ui32(int32(63)) < base.Ui32(v36) {
				} else {
					if l1|l2 == int32(0) {
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
						v44 = v43 + l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v44
						if base.Ui32(v44) < base.Ui32(v43) {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v47 + int32(1)
						} else {
						}
						v52 = v16 + int32(472)
						if v36 == int32(0) {
							v80 = l1
							v81 = l2
						} else {
							v58 = int32(64) - v36
							if base.Ui32(v58) <= base.Ui32(l2) {
								v60 = int32(-1)
							} else {
								v60 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v60
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
							v68 = v62&v58 | l2&(v64^int32(-1))
							if v68 != 0 {
								base.MemoryCopy(m, v52+v36, l1, v68)
							} else {
							}
							v71 = v68 + v36
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v71
							v73 = l2 - v68
							v74 = l1 + v68
							if v71 != int32(64) {
								v80 = v74
								v81 = v73
							} else {
								F_Transform_1(m, v18, v52)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(0)
								v80 = v74
								v81 = v73
							}
						}
						if base.Ui32(int32(64)) <= base.Ui32(v81) {
							v87 = v80
							v88 = v81
							for {
								v94 = int32(48)
								v98 = int32(32)
								v102 = int32(16)
								v106 = int32(0)
								base.Simd_p_fx23(m, v87, v52)
								F_Transform_1(m, v18, v52)
								mBase = m.M
								v111 = int32(-64)
								v112 = v87 - v111
								v114 = v88 + v111
								if base.Ui32(int32(63)) < base.Ui32(v114) {
									v87 = v112
									v88 = v114
									continue
								} else {
									break
								}
								break
							}
							v118 = v112
							v119 = v114
						} else {
							v118 = v80
							v119 = v81
						}
						if v119 == int32(0) {
						} else {
							if v119 != 0 {
								base.MemoryCopy(m, v52, v118, v119)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v119
						}
					}
				}
			}
		}
		m.G0 = v26 + int32(16)
		v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v140 != int32(3) {
			return int32(0)
		} else {
			v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if base.Ui32(v143) < base.Ui32(int32(3)) {
				return int32(0)
			} else {
				v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
				v149 = F_wc_Sha256Update(m, v146+int32(556), l1, l2)
				mBase = m.M
				if v149 != 0 {
					v291 = v149
					return v291
				} else {
					v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
					v153 = F_wc_Sha512Update(m, v150+int32(672), l1, l2)
					mBase = m.M
					if v153 != 0 {
						v291 = v153
						return v291
					} else {
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
						v157 = F_wc_Sha512Update(m, v154+int32(896), l1, l2)
						mBase = m.M
						if v157 != 0 {
							v291 = v157
							return v291
						} else {
							v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 810, 1))))
							if v158&int32(128) == int32(0) {
								return int32(0)
							} else {
								v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
								v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 1124, 4)))
								v166 = F_wolfSSL_Malloc(m, v164+l2)
								mBase = m.M
								v169 = m.ExcPending
								if v169 != 0 {
									return int32(0)
								} else {
									if v166 == int32(0) {
										return int32(-125)
									} else {
										v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1120, 4)))
										if v175 == int32(0) {
											v266 = v174
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 1120, 4))) = v166
											if l2 != 0 {
												v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
												v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 1124, 4)))
												base.MemoryCopy(m, v166+v272, l1, l2)
											} else {
											}
											v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
											v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 1124, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 1128, 4))) = v276
											v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
											v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 1124, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 1124, 4))) = v279 + l2
											return int32(0)
										} else {
											v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 1124, 4)))
											if v178 != 0 {
												base.MemoryCopy(m, v166, v175, v178)
											} else {
											}
											v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 1120, 4)))
											v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 1124, 4)))
											v183 = base.AtomicFence(m)
											if v181&int32(3) == int32(0) {
												v232 = v182
												v233 = v181
												if base.Ui32(int32(4)) <= base.Ui32(v232) {
													v239 = v232 & int32(-4)
													if v239 != 0 {
														base.MemoryFill(m, v233, int32(0), v239)
													} else {
													}
													v245 = v232 & int32(3)
													v246 = v233 + v239
												} else {
													v245 = v232
													v246 = v233
												}
												if v245 == int32(0) {
												} else {
													if v245 == int32(0) {
													} else {
														base.MemoryFill(m, v246, int32(0), v245)
													}
												}
												v254 = base.AtomicFence(m)
											} else {
												if v182 == int32(0) {
												} else {
													v190 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))) = uint8(v190)
													v192 = int32(1)
													v193 = v182 - v192
													v195 = v181 + v192
													if v195&int32(3) == v190 {
														v232 = v193
														v233 = v195
														if base.Ui32(int32(4)) <= base.Ui32(v232) {
															v239 = v232 & int32(-4)
															if v239 != 0 {
																base.MemoryFill(m, v233, int32(0), v239)
															} else {
															}
															v245 = v232 & int32(3)
															v246 = v233 + v239
														} else {
															v245 = v232
															v246 = v233
														}
														if v245 == int32(0) {
														} else {
															if v245 == int32(0) {
															} else {
																base.MemoryFill(m, v246, int32(0), v245)
															}
														}
														v254 = base.AtomicFence(m)
													} else {
														if v193 == int32(0) {
														} else {
															v202 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 1, 1))) = uint8(v202)
															v204 = int32(2)
															v205 = v182 - v204
															v207 = v181 + v204
															if v207&int32(3) == v202 {
																v232 = v205
																v233 = v207
																if base.Ui32(int32(4)) <= base.Ui32(v232) {
																	v239 = v232 & int32(-4)
																	if v239 != 0 {
																		base.MemoryFill(m, v233, int32(0), v239)
																	} else {
																	}
																	v245 = v232 & int32(3)
																	v246 = v233 + v239
																} else {
																	v245 = v232
																	v246 = v233
																}
																if v245 == int32(0) {
																} else {
																	if v245 == int32(0) {
																	} else {
																		base.MemoryFill(m, v246, int32(0), v245)
																	}
																}
																v254 = base.AtomicFence(m)
															} else {
																if v205 == int32(0) {
																} else {
																	v214 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 2, 1))) = uint8(v214)
																	v216 = int32(3)
																	v217 = v182 - v216
																	v219 = v181 + v216
																	if v219&v216 == v214 {
																		v232 = v217
																		v233 = v219
																		if base.Ui32(int32(4)) <= base.Ui32(v232) {
																			v239 = v232 & int32(-4)
																			if v239 != 0 {
																				base.MemoryFill(m, v233, int32(0), v239)
																			} else {
																			}
																			v245 = v232 & int32(3)
																			v246 = v233 + v239
																		} else {
																			v245 = v232
																			v246 = v233
																		}
																		if v245 == int32(0) {
																		} else {
																			if v245 == int32(0) {
																			} else {
																				base.MemoryFill(m, v246, int32(0), v245)
																			}
																		}
																		v254 = base.AtomicFence(m)
																	} else {
																		if v217 == int32(0) {
																		} else {
																			v226 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 3, 1))) = uint8(v226)
																			v228 = int32(4)
																			v232 = v182 - v228
																			v233 = v181 + v228
																			if base.Ui32(int32(4)) <= base.Ui32(v232) {
																				v239 = v232 & int32(-4)
																				if v239 != 0 {
																					base.MemoryFill(m, v233, int32(0), v239)
																				} else {
																				}
																				v245 = v232 & int32(3)
																				v246 = v233 + v239
																			} else {
																				v245 = v232
																				v246 = v233
																			}
																			if v245 == int32(0) {
																			} else {
																				if v245 == int32(0) {
																				} else {
																					base.MemoryFill(m, v246, int32(0), v245)
																				}
																			}
																			v254 = base.AtomicFence(m)
																		}
																	}
																}
															}
														}
													}
												}
											}
											v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
											v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 1120, 4)))
											if v260 == int32(0) {
												v266 = v259
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 1120, 4))) = v166
												if l2 != 0 {
													v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
													v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 1124, 4)))
													base.MemoryCopy(m, v166+v272, l1, l2)
												} else {
												}
												v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
												v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 1124, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 1128, 4))) = v276
												v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
												v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 1124, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 1124, 4))) = v279 + l2
												return int32(0)
											} else {
												F_wolfSSL_Free(m, v260)
												mBase = m.M
												v264 = m.ExcPending
												if v264 != 0 {
													return int32(0)
												} else {
													v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
													v266 = v265
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 1120, 4))) = v166
													if l2 != 0 {
														v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
														v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 1124, 4)))
														base.MemoryCopy(m, v166+v272, l1, l2)
													} else {
													}
													v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
													v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 1124, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 1128, 4))) = v276
													v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
													v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 1124, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 1124, 4))) = v279 + l2
													return int32(0)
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

package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ecc_export_private_raw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	v8 = int32(2)
	if l0 == int32(0) {
		v64 = int32(-173)
	} else {
		v14 = int32(-170)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if base.Ui32(v15-int32(5)) < base.Ui32(int32(-6)) {
			v60 = v14
			v64 = v60
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v20 == int32(0) {
				v60 = v14
				v64 = v60
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				if l5 != 0 {
					if l6 == int32(0) {
						v64 = int32(-173)
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v27&int32(-2) != int32(2) {
							v64 = int32(-173)
						} else {
							v35 = F_wc_export_int(m, l0+int32(6208), l5, l6, v23, v8)
							mBase = m.M
							if v35 != 0 {
								v60 = v35
								v64 = v60
							} else {
								if l1 != 0 {
									if l2 == int32(0) {
										v64 = int32(-173)
									} else {
										v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										if v40 == int32(3) {
											v64 = int32(-173)
										} else {
											v46 = F_wc_export_int(m, l0+int32(24), l1, l2, v23, v8)
											mBase = m.M
											if v46 != 0 {
												v60 = v46
												v64 = v60
											} else {
												if l3 != 0 {
													if l4 == int32(0) {
														v64 = int32(-173)
													} else {
														v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														if v52 == int32(3) {
															v60 = int32(-173)
														} else {
															v57 = F_wc_export_int(m, l0+int32(2084), l3, l4, v23, v8)
															mBase = m.M
															if v57 != 0 {
																v60 = v57
															} else {
																v60 = int32(0)
															}
														}
														v64 = v60
													}
												} else {
													v60 = int32(0)
													v64 = v60
												}
											}
										}
									}
								} else {
									if l3 != 0 {
										if l4 == int32(0) {
											v64 = int32(-173)
										} else {
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											if v52 == int32(3) {
												v60 = int32(-173)
											} else {
												v57 = F_wc_export_int(m, l0+int32(2084), l3, l4, v23, v8)
												mBase = m.M
												if v57 != 0 {
													v60 = v57
												} else {
													v60 = int32(0)
												}
											}
											v64 = v60
										}
									} else {
										v60 = int32(0)
										v64 = v60
									}
								}
							}
						}
					}
				} else {
					if l1 != 0 {
						if l2 == int32(0) {
							v64 = int32(-173)
						} else {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v40 == int32(3) {
								v64 = int32(-173)
							} else {
								v46 = F_wc_export_int(m, l0+int32(24), l1, l2, v23, v8)
								mBase = m.M
								if v46 != 0 {
									v60 = v46
									v64 = v60
								} else {
									if l3 != 0 {
										if l4 == int32(0) {
											v64 = int32(-173)
										} else {
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											if v52 == int32(3) {
												v60 = int32(-173)
											} else {
												v57 = F_wc_export_int(m, l0+int32(2084), l3, l4, v23, v8)
												mBase = m.M
												if v57 != 0 {
													v60 = v57
												} else {
													v60 = int32(0)
												}
											}
											v64 = v60
										}
									} else {
										v60 = int32(0)
										v64 = v60
									}
								}
							}
						}
					} else {
						if l3 != 0 {
							if l4 == int32(0) {
								v64 = int32(-173)
							} else {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								if v52 == int32(3) {
									v60 = int32(-173)
								} else {
									v57 = F_wc_export_int(m, l0+int32(2084), l3, l4, v23, v8)
									mBase = m.M
									if v57 != 0 {
										v60 = v57
									} else {
										v60 = int32(0)
									}
								}
								v64 = v60
							}
						} else {
							v60 = int32(0)
							v64 = v60
						}
					}
				}
			}
		}
	}
	return v64
}
func F_wc_ecc_get_curve_idx(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v5 = l0 - int32(4)
	if base.Ui32(v5) <= base.Ui32(int32(12)) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5<<(uint(int32(2))%32)+int32(15954380))), 0, 4)))
		v13 = v12
	} else {
		v13 = int32(-1)
	}
	return v13
}
func F_wc_ecc_import_private_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v306 int64
	_ = v306
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v339 int64
	_ = v339
	var v340 int64
	_ = v340
	var v342 int64
	_ = v342
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int64
	_ = v349
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v373 int32
	_ = v373
	var v380 int32
	_ = v380
	var v388 int32
	_ = v388
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == int32(0) {
		v388 = v13
	} else {
		if l4 == int32(0) {
			v388 = v13
		} else {
			if l2 != 0 {
				v18 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v18
				v21 = F_wc_ecc_import_x963_ex2(m, l2, l3, l4, l5, int32(1))
				mBase = m.M
				if v21 < v18 {
					v25 = v11 + int32(12)
					v28 = m.G0
					v30 = v28 - int32(240)
					m.G0 = v30
					v32 = int32(-173)
					if l2 == int32(0) {
						v101 = v32
					} else {
						if v25 == int32(0) {
							v101 = v32
						} else {
							if l4 == int32(0) {
								v101 = v32
							} else {
								if l3 == int32(0) {
									v101 = v32
								} else {
									v41 = int32(0)
									base.MemoryFill(m, v30, v41, int32(168))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100, 4))) = int32(3)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 68, 4))) = int32(7)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 4))) = int32(15937998)
									v50 = int32(6)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 1))) = uint8(v50)
									v55 = F_GetASN_Items(m, int32(15940080), v30, v50, int32(1), l2, v25, l3)
									mBase = m.M
									if v55 == v41 {
										v76 = v30 + int32(140)
										v77 = v30 + int32(84)
										v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 25, 1))))
										if v78 == int32(0) {
											v101 = int32(-140)
										} else {
											v82 = int32(-144)
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 20, 4)))
											v84 = int32(0)
											v87 = F_wc_ecc_get_oid(m, v83, v84, v30+int32(236))
											mBase = m.M
											if v87 < v84 {
												v101 = v82
											} else {
												v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 236, 4)))
												if v90 == int32(0) {
													v101 = v82
												} else {
													v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
													v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4)))
													v97 = F_wc_ecc_import_x963_ex(m, v95, v96, l4, v87)
													mBase = m.M
													if v97 != 0 {
														v98 = int32(-171)
													} else {
														v98 = int32(0)
													}
													v101 = v98
												}
											}
										}
									} else {
										base.MemoryFill(m, v30, int32(0), int32(224))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 128, 4))) = int32(3)
										v70 = F_GetASN_Items(m, int32(15940048), v30, int32(8), int32(1), l2, v25, l3)
										mBase = m.M
										if v70 != 0 {
											v101 = int32(-140)
										} else {
											v76 = v30 + int32(196)
											v77 = v30 + int32(112)
											v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 25, 1))))
											if v78 == int32(0) {
												v101 = int32(-140)
											} else {
												v82 = int32(-144)
												v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 20, 4)))
												v84 = int32(0)
												v87 = F_wc_ecc_get_oid(m, v83, v84, v30+int32(236))
												mBase = m.M
												if v87 < v84 {
													v101 = v82
												} else {
													v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 236, 4)))
													if v90 == int32(0) {
														v101 = v82
													} else {
														v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
														v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4)))
														v97 = F_wc_ecc_import_x963_ex(m, v95, v96, l4, v87)
														mBase = m.M
														if v97 != 0 {
															v98 = int32(-171)
														} else {
															v98 = int32(0)
														}
														v101 = v98
													}
												}
											}
										}
									}
								}
							}
						}
					}
					m.G0 = v30 + int32(240)
					v105 = v101
				} else {
					v105 = v21
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2)
				v185 = v105
			} else {
				v108 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v108
				if v108 < l1 {
					if int32(66) < l1 {
						v180 = int32(-170)
					} else {
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
						if v117 != int32(-1) {
							v120 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v120
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v120
							if v120 < l5 {
								v127 = int32(-172)
								v129 = l5 - int32(4)
								if base.Ui32(int32(12)) < base.Ui32(v129) {
									v180 = v127
								} else {
									if int32(base.Ui32(int32(7177))>>(uint(v129)%32))&int32(1) == int32(0) {
										v180 = v127
									} else {
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129<<(uint(int32(2))%32)+int32(18535576))), 0, 4)))
										v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(15954432))), 0, 1))))
										v170 = v142
										v171 = v145
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v170
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v171
										v180 = int32(0)
									}
								}
							} else {
								if l1 < int32(29) {
									v170 = int32(18535264)
									v171 = v120
								} else {
									if base.Ui32(l1) < base.Ui32(int32(31)) {
										v170 = int32(18535316)
										v171 = int32(1)
									} else {
										if base.Ui32(l1) < base.Ui32(int32(33)) {
											v170 = int32(18535368)
											v171 = int32(2)
										} else {
											v164 = base.B2i32(base.Ui32(int32(48)) < base.Ui32(l1))
											if base.Ui32(int32(48)) < base.Ui32(l1) {
												v165 = int32(18535472)
											} else {
												v165 = int32(18535420)
											}
											if base.Ui32(int32(48)) < base.Ui32(l1) {
												v168 = int32(4)
											} else {
												v168 = int32(3)
											}
											v170 = v165
											v171 = v168
										}
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v170
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v171
								v180 = int32(0)
							}
						} else {
							v180 = int32(0)
						}
					}
				} else {
					if int32(0) <= l5 {
						if int32(66) < l1 {
							v180 = int32(-170)
						} else {
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
							if v117 != int32(-1) {
								v120 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v120
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v120
								if v120 < l5 {
									v127 = int32(-172)
									v129 = l5 - int32(4)
									if base.Ui32(int32(12)) < base.Ui32(v129) {
										v180 = v127
									} else {
										if int32(base.Ui32(int32(7177))>>(uint(v129)%32))&int32(1) == int32(0) {
											v180 = v127
										} else {
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129<<(uint(int32(2))%32)+int32(18535576))), 0, 4)))
											v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(15954432))), 0, 1))))
											v170 = v142
											v171 = v145
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v170
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v171
											v180 = int32(0)
										}
									}
								} else {
									if l1 < int32(29) {
										v170 = int32(18535264)
										v171 = v120
									} else {
										if base.Ui32(l1) < base.Ui32(int32(31)) {
											v170 = int32(18535316)
											v171 = int32(1)
										} else {
											if base.Ui32(l1) < base.Ui32(int32(33)) {
												v170 = int32(18535368)
												v171 = int32(2)
											} else {
												v164 = base.B2i32(base.Ui32(int32(48)) < base.Ui32(l1))
												if base.Ui32(int32(48)) < base.Ui32(l1) {
													v165 = int32(18535472)
												} else {
													v165 = int32(18535420)
												}
												if base.Ui32(int32(48)) < base.Ui32(l1) {
													v168 = int32(4)
												} else {
													v168 = int32(3)
												}
												v170 = v165
												v171 = v168
											}
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v170
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v171
									v180 = int32(0)
								}
							} else {
								v180 = int32(0)
							}
						}
					} else {
						v180 = v13
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(3)
				v185 = v180
			}
			if v185 != 0 {
				v388 = v185
			} else {
				v187 = l4 + int32(6208)
				v194 = m.G0
				v196 = v194 - int32(16)
				v197 = int32(-98)
				if v187 == int32(0) {
					v380 = v197
				} else {
					if l1 != 0 {
						v201 = l0
					} else {
						v201 = int32(1)
					}
					if v201 == int32(0) {
						v380 = v197
					} else {
						v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 2, 2))))
						if base.Ui32(v204<<(uint(int32(2))%32)) < base.Ui32(l1) {
							v380 = v197
						} else {
							v209 = l1 + int32(3)
							v211 = int32(base.Ui32(v209) >> (uint(int32(2)) % 32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 2))) = uint16(v211)
							v214 = l1 - int32(1)
							if base.Ui32(int32(4)) <= base.Ui32(l1) {
								v222 = v209
								v226 = l4 + int32(6216)
								for {
									v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v222-int32(7))), 0, 4)))
									v237 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4))) = int32(base.Ui32((v231^base.I32_rotr(v231, int32(16)))&int32(-16711936))>>(uint(v237)%32)) ^ base.I32_rotr(v231, v237)
									v243 = int32(4)
									v246 = v222 - v243
									if base.Ui32(int32(6)) < base.Ui32(v246) {
										v222 = v246
										v226 = v226 + v243
										continue
									} else {
										break
									}
									break
								}
								v256 = v246 - int32(4)
							} else {
								v256 = v214
							}
							v260 = int32(0)
							if v260 <= v256 {
								v264 = l4 + int32(6216)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v211<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
								switch v256 - int32(1) {
								case 0:
									v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v264-int32(2))), 0, 1))) = uint8(v282)
								case 1:
									v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v264-int32(3))), 0, 1))) = uint8(v277)
									v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v264-int32(2))), 0, 1))) = uint8(v282)
								default:
								}
								v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v214)), 0, 1))) = uint8(v285)
								v287 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 2))))
								v289 = v287
							} else {
								v289 = v211
							}
							v290 = int32(65535)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 14, 2))) = uint16(v290)
							v293 = v289 & v290
							if v293 == int32(0) {
								v373 = v260
							} else {
								if v289&int32(1) != 0 {
									v298 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 14, 2))))
									v302 = v293 - int32(1)
									v306 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(6216)+v302<<(uint(int32(2))%32))), 0, 4))))
									v312 = v298 & base.I32_wrap_i64(int64(base.Ui64(v306-int64(1))>>(uint(int64(32))%64)))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 14, 2))) = uint16(v312)
									v314 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 14, 2))))
									v316 = v302
									v317 = v314 + v289
								} else {
									v316 = v293
									v317 = v289
								}
								if v289&int32(65535) == int32(1) {
									v373 = v317
								} else {
									v322 = int32(2)
									v330 = v187 + v316<<(uint(v322)%32)
									v332 = v316 + v322
									v334 = v317
									for {
										v336 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 14, 2))))
										v339 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330+int32(4))), 0, 4))))
										v340 = int64(1)
										v342 = int64(32)
										v345 = v336 & base.I32_wrap_i64(int64(base.Ui64(v339-v340)>>(uint(v342)%64)))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 14, 2))) = uint16(v345)
										v347 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 14, 2))))
										v348 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 14, 2))))
										v349 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4))))
										v355 = v348 & base.I32_wrap_i64(int64(base.Ui64(v349-v340)>>(uint(v342)%64)))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 14, 2))) = uint16(v355)
										v359 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 14, 2))))
										v361 = v359 + (v347 + v334)
										v362 = int32(2)
										v363 = v332 - v362
										if v362 < v363 {
											v330 = v330 - int32(8)
											v332 = v363
											v334 = v361
											continue
										} else {
											break
										}
										break
									}
									v373 = v361
								}
							}
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 2))) = uint16(v373)
							v380 = int32(0)
						}
					}
				}
				v388 = v380
			}
		}
	}
	m.G0 = v11 + int32(16)
	return v388
}
func F_wc_ecc_rs_to_sig(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v98, v98__h uint64
	_, _ = v98, v98__h
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v114 int32
	_ = v114
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	v7 = m.G0
	v9 = v7 - int32(4128)
	m.G0 = v9
	v11 = int32(-170)
	if l0 == int32(0) {
		v190 = v11
	} else {
		if l1 == int32(0) {
			v190 = v11
		} else {
			if l2 == int32(0) {
				v190 = v11
			} else {
				if l3 == int32(0) {
					v190 = v11
				} else {
					v21 = v9 + int32(2064)
					if v21 != 0 {
						v26 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 2))) = uint16(v26)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v26
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 1))) = uint8(v26)
						v32 = int32(513)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2, 2))) = uint16(v32)
					} else {
					}
					if v9 != 0 {
						v34 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v34)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v34
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 1))) = uint8(v34)
						v40 = int32(513)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 2))) = uint16(v40)
					} else {
					}
					v78 = F_sp_read_radix(m, v9+int32(2064), l0, int32(16))
					mBase = m.M
					if v78 != 0 {
						v147 = v78
					} else {
						v80 = F_sp_read_radix(m, v9, l1, int32(16))
						mBase = m.M
						if v80 != 0 {
							v147 = v80
						} else {
							v81 = int32(-121)
							v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2064, 2))))
							if v82 == int32(0) {
								v147 = v81
							} else {
								v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
								if v85 == int32(0) {
									v147 = v81
								} else {
									v88 = int32(-111)
									v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2068, 1))))
									if v89 == int32(1) {
										v147 = v88
									} else {
										v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 1))))
										if v92 == int32(1) {
											v147 = v88
										} else {
											v98, v98__h = 0x0, 0x0
											v99 = m.G0
											v101 = v99 - int32(80)
											m.G0 = v101
											base.Simd_p_v128_store(m, v101, int32(40), v98, v98__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 72, 4))) = int32(0)
											base.Simd_p_v128_store(m, v101, int32(56), v98, v98__h)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 8))) = int64(0)
											base.Simd_p_v128_store(m, v101, int32(24), v98, v98__h)
											v114 = int32(8)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 52, 1))) = uint8(v114)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 44, 4))) = v9 + int32(2064)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 72, 1))) = uint8(v114)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 64, 4))) = v9
											v126 = F_SizeASN_Items(m, int32(15940024), v101+int32(16), int32(3), v101+int32(12))
											mBase = m.M
											if v126 != 0 {
												v142 = v126
											} else {
												v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4)))
												v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
												if base.Ui32(v128) < base.Ui32(v127) {
													v142 = int32(-132)
												} else {
													v135 = F_SetASN_Items(m, int32(15940024), v101+int32(16), int32(3), l2)
													mBase = m.M
													if v135 < int32(0) {
														v142 = v135
													} else {
														if v135 != v127 {
															v142 = int32(-192)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v127
															v142 = int32(0)
														}
													}
												}
											}
											m.G0 = v101 + int32(80)
											v147 = v142
										}
									}
								}
							}
						}
					}
					v149 = v9 + int32(2064)
					if v149 != 0 {
						v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 2))))
						if v151 == int32(0) {
						} else {
							v155 = v151 << (uint(int32(2)) % 32)
							if v155 == int32(0) {
							} else {
								base.MemoryFill(m, v9+int32(2072), int32(0), v155)
							}
						}
						v163 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 2))) = uint16(v163)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4))) = v163
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 1))) = uint8(v163)
					} else {
					}
					if v9 != 0 {
						v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
						if v171 == int32(0) {
						} else {
							v175 = v171 << (uint(int32(2)) % 32)
							if v175 == int32(0) {
							} else {
								base.MemoryFill(m, v9+int32(8), int32(0), v175)
							}
						}
						v183 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v183)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v183
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 1))) = uint8(v183)
					} else {
					}
					v190 = v147
				}
			}
		}
	}
	m.G0 = v9 + int32(4128)
	return v190
}
func F_wc_ecc_shared_secret_gen_sync(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v453 int32
	_ = v453
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v507 int32
	_ = v507
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v533 int32
	_ = v533
	var v539 int32
	_ = v539
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v571 int32
	_ = v571
	var v576 int32
	_ = v576
	var v587 int32
	_ = v587
	var v598 int32
	_ = v598
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v670 int32
	_ = v670
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v681 int32
	_ = v681
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v754 int32
	_ = v754
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v780 int32
	_ = v780
	var v784 int32
	_ = v784
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v806 int32
	_ = v806
	var v814 int32
	_ = v814
	var v818 int32
	_ = v818
	var v826 int32
	_ = v826
	var v834 int32
	_ = v834
	var v838 int32
	_ = v838
	var v846 int32
	_ = v846
	var v853 int32
	_ = v853
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v870 int32
	_ = v870
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v930 int32
	_ = v930
	var v935 int32
	_ = v935
	var v941 int32
	_ = v941
	v5 = int32(0)
	v10, v10__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(496)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 492, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v14, int32(16), v10, v10__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = v5
	base.Simd_p_v128_store(m, v14, v5, v10, v10__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v14 + int32(48)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v34 = F_wc_ecc_curve_load(m, v32, v14, int32(11))
	mBase = m.M
	if v34 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v38 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v941 = v34
	goto L3
L3:
	;
	m.G0 = v14 + int32(496)
	return v941
L4:
	;
	if v14 != 0 {
		goto L238
	} else {
		goto L239
	}
L5:
	;
	return int32(0)
L6:
	;
	if v38 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v864 = int32(-125)
	goto L4
L8:
	;
	goto L9
L9:
	;
	base.MemoryFill(m, v38, int32(0), int32(6184))
	v48 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 6180, 1))) = uint8(v48)
	v51 = v38 + int32(2060)
	v53 = v38 + int32(4120)
	if v38 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	F_wolfSSL_Free(m, v38)
	mBase = m.M
	v862 = m.ExcPending
	if v862 != 0 {
		goto L5
	} else {
		goto L236
	}
L11:
	;
	goto L31
L12:
	;
	v57 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v57)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v57
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v57)
	v63 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 2))) = uint16(v63)
	goto L14
L13:
	;
	goto L14
L14:
	;
	if v51 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v65 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v65)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = v65
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 1))) = uint8(v65)
	v71 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))) = uint16(v71)
	goto L17
L16:
	;
	goto L17
L17:
	;
	if v53 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v73 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 2))) = uint16(v73)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4))) = v73
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 1))) = uint8(v73)
	v79 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 2, 2))) = uint16(v79)
	goto L20
L19:
	;
	goto L20
L20:
	;
	goto L22
L22:
	;
	goto L23
L23:
	;
	goto L25
L25:
	;
	goto L26
L26:
	;
	goto L28
L28:
	;
	goto L29
L29:
	;
	goto L11
L31:
	;
	goto L32
L32:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8268, 4)))
	if v109 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v623
	if v38 != 0 {
		goto L163
	} else {
		goto L164
	}
L35:
	;
	v622 = int32(-236)
	v623 = v5
	goto L34
L36:
	;
	goto L37
L37:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v119 = F_wc_ecc_mulmod_ex2(m, l0+int32(6208), l1, v38, v115, v116, v117, v109, int32(0), v14)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L5
	} else {
		goto L38
	}
L38:
	;
	if v119 != 0 {
		v622 = v119
		v623 = v5
		goto L34
	} else {
		goto L39
	}
L39:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v123 = v14 + int32(492)
	v125 = int32(-98)
	if v121 == int32(0) {
		v161 = v125
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v161 != 0 {
		v622 = v161
		v623 = v5
		goto L34
	} else {
		goto L46
	}
L41:
	;
	goto L40
L42:
	;
	if v123 == int32(0) {
		v161 = v125
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 2))))
	if v130 == int32(0) {
		v161 = v125
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(8))), 0, 4)))
	if v135&int32(1) == int32(0) {
		v161 = v125
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v140 = int32(2)
	v144 = v135*int32(3) ^ v140
	v145 = v144 * v135
	v148 = int32(1)
	v149 = v148 - v145
	v150 = v149 * v149
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = (v140 - v145) * v144 * (v150 | v148) * (v150*v150 ^ int32(-1))
	v161 = int32(0)
	goto L41
L46:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 492, 4)))
	v164 = F_ecc_map_ex(m, v38, v121, v162, int32(1))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L5
	} else {
		goto L47
	}
L47:
	;
	if v164 != 0 {
		v622 = v164
		v623 = v5
		goto L34
	} else {
		goto L48
	}
L48:
	;
	v166 = int32(0)
	if v121 == v166 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v227 = int32(-132)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v228) < base.Ui32(v226) {
		v622 = v227
		v623 = v226
		goto L34
	} else {
		goto L69
	}
L50:
	;
	v226 = int32(0)
	goto L49
L51:
	;
	goto L52
L52:
	;
	v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 2))))
	if v172 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v226 = (v216 + int32(7)) >> (uint(int32(3)) % 32)
	goto L49
L54:
	;
	v216 = v166
	goto L53
L55:
	;
	goto L56
L56:
	;
	v184 = v172<<(uint(int32(2))%32) + v121 + int32(4)
	v186 = v172 << (uint(int32(5)) % 32)
	v187 = v172 + int32(1)
	goto L58
L57:
	;
	if base.Ui32(v188) <= base.Ui32(int32(65535)) {
		goto L62
	} else {
		goto L63
	}
L58:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	if v188 != 0 {
		goto L57
	} else {
		goto L60
	}
L59:
	;
	v216 = int32(0)
	goto L53
L60:
	;
	v194 = v187 - int32(1)
	if int32(2) <= v194 {
		v184 = v184 - int32(4)
		v186 = v186 - int32(32)
		v187 = v194
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	v216 = v186 - base.I32_clz(v188)
	goto L53
L63:
	;
	goto L64
L64:
	;
	if v188 < int32(0) {
		v216 = v186
		goto L53
	} else {
		goto L65
	}
L65:
	;
	v205 = v188
	v206 = v186
	goto L66
L66:
	;
	v208 = int32(1)
	v209 = v206 - v208
	v211 = v205 << (uint(v208) % 32)
	if int32(0) <= v211 {
		v205 = v211
		v206 = v209
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v216 = v209
	goto L53
L68:
	;
	goto L67
L69:
	;
	v230 = int32(0)
	if v38 == v230 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	if v226 < v290 {
		v622 = v227
		v623 = v226
		goto L34
	} else {
		goto L90
	}
L71:
	;
	v290 = int32(0)
	goto L70
L72:
	;
	goto L73
L73:
	;
	v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	if v236 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v290 = (v280 + int32(7)) >> (uint(int32(3)) % 32)
	goto L70
L75:
	;
	v280 = v230
	goto L74
L76:
	;
	goto L77
L77:
	;
	v248 = v236<<(uint(int32(2))%32) + v38 + int32(4)
	v250 = v236 << (uint(int32(5)) % 32)
	v251 = v236 + int32(1)
	goto L79
L78:
	;
	if base.Ui32(v252) <= base.Ui32(int32(65535)) {
		goto L83
	} else {
		goto L84
	}
L79:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	if v252 != 0 {
		goto L78
	} else {
		goto L81
	}
L80:
	;
	v280 = int32(0)
	goto L74
L81:
	;
	v258 = v251 - int32(1)
	if int32(2) <= v258 {
		v248 = v248 - int32(4)
		v250 = v250 - int32(32)
		v251 = v258
		goto L79
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	v280 = v250 - base.I32_clz(v252)
	goto L74
L84:
	;
	goto L85
L85:
	;
	if v252 < int32(0) {
		v280 = v250
		goto L74
	} else {
		goto L86
	}
L86:
	;
	v269 = v252
	v270 = v250
	goto L87
L87:
	;
	v272 = int32(1)
	v273 = v270 - v272
	v275 = v269 << (uint(v272) % 32)
	if int32(0) <= v275 {
		v269 = v275
		v270 = v273
		goto L87
	} else {
		goto L89
	}
L88:
	;
	v280 = v273
	goto L74
L89:
	;
	goto L88
L90:
	;
	if v226 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	base.MemoryFill(m, l2, int32(0), v226)
	goto L93
L92:
	;
	goto L93
L93:
	;
	v294 = int32(0)
	if v38 == v294 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v356 = l2 + (v226 - v354)
	v357 = int32(0)
	v369 = int32(-98)
	if v38 == v357 {
		v598 = v369
		goto L115
	} else {
		goto L116
	}
L95:
	;
	v354 = int32(0)
	goto L94
L96:
	;
	goto L97
L97:
	;
	v300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	if v300 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v354 = (v344 + int32(7)) >> (uint(int32(3)) % 32)
	goto L94
L99:
	;
	v344 = v294
	goto L98
L100:
	;
	goto L101
L101:
	;
	v312 = v300<<(uint(int32(2))%32) + v38 + int32(4)
	v314 = v300 << (uint(int32(5)) % 32)
	v315 = v300 + int32(1)
	goto L103
L102:
	;
	if base.Ui32(v316) <= base.Ui32(int32(65535)) {
		goto L107
	} else {
		goto L108
	}
L103:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	if v316 != 0 {
		goto L102
	} else {
		goto L105
	}
L104:
	;
	v344 = int32(0)
	goto L98
L105:
	;
	v322 = v315 - int32(1)
	if int32(2) <= v322 {
		v312 = v312 - int32(4)
		v314 = v314 - int32(32)
		v315 = v322
		goto L103
	} else {
		goto L106
	}
L106:
	;
	goto L104
L107:
	;
	v344 = v314 - base.I32_clz(v316)
	goto L98
L108:
	;
	goto L109
L109:
	;
	if v316 < int32(0) {
		v344 = v314
		goto L98
	} else {
		goto L110
	}
L110:
	;
	v333 = v316
	v334 = v314
	goto L111
L111:
	;
	v336 = int32(1)
	v337 = v334 - v336
	v339 = v333 << (uint(v336) % 32)
	if int32(0) <= v339 {
		v333 = v339
		v334 = v337
		goto L111
	} else {
		goto L113
	}
L112:
	;
	v344 = v337
	goto L98
L113:
	;
	goto L112
L114:
	;
	v622 = v620
	v623 = v226
	goto L34
L115:
	;
	v620 = v598
	goto L114
L116:
	;
	v372 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	if v372 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	if v356 == int32(0) {
		v598 = v369
		goto L115
	} else {
		goto L133
	}
L118:
	;
	v436 = v357
	goto L117
L119:
	;
	goto L120
L120:
	;
	v386 = v372 << (uint(int32(5)) % 32)
	v387 = v372 + int32(1)
	v388 = v372<<(uint(int32(2))%32) + v38 + int32(4)
	goto L122
L121:
	;
	if base.Ui32(v398) <= base.Ui32(int32(65535)) {
		goto L126
	} else {
		goto L127
	}
L122:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
	if v398 != 0 {
		goto L121
	} else {
		goto L124
	}
L123:
	;
	v436 = int32(0)
	goto L117
L124:
	;
	v404 = v387 - int32(1)
	if int32(2) <= v404 {
		v386 = v386 - int32(32)
		v387 = v404
		v388 = v388 - int32(4)
		goto L122
	} else {
		goto L125
	}
L125:
	;
	goto L123
L126:
	;
	v436 = v386 - base.I32_clz(v398)
	goto L117
L127:
	;
	goto L128
L128:
	;
	if v398 < int32(0) {
		v436 = v386
		goto L117
	} else {
		goto L129
	}
L129:
	;
	v416 = v386
	v419 = v398
	goto L130
L130:
	;
	v428 = int32(1)
	v429 = v416 - v428
	v431 = v419 << (uint(v428) % 32)
	if int32(0) <= v431 {
		v416 = v429
		v419 = v431
		goto L130
	} else {
		goto L132
	}
L131:
	;
	v436 = v429
	goto L117
L132:
	;
	goto L131
L133:
	;
	v453 = (v436 + int32(7)) >> (uint(int32(3)) % 32)
	if v453 < int32(0) {
		v598 = v369
		goto L115
	} else {
		goto L134
	}
L134:
	;
	if v453 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v587 = int32(0)
	if v576 == v587 {
		v598 = v587
		goto L115
	} else {
		goto L161
	}
L136:
	;
	if v453 != 0 {
		v576 = v453
		goto L135
	} else {
		goto L160
	}
L137:
	;
	if v372 == int32(0) {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356+v453-int32(1))), 0, 1))) = uint8(v464)
	v467 = int32(base.Ui32(v464) >> (uint(int32(8)) % 32))
	v468 = int32(2)
	v471 = int32(base.Ui32(v453+v468) >> (uint(v468) % 32))
	if v471 != 0 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v563 = int32(-98)
	if v553 != 0 {
		goto L154
	} else {
		goto L155
	}
L140:
	;
	v480 = int32(0)
	v484 = v480
	v486 = v467
	v487 = v464
	v488 = v480
	v490 = int32(-1)
	v491 = v356 - int32(5)
	goto L143
L141:
	;
	v539 = v467
	goto L142
L142:
	;
	v553 = v539
	v555 = v471
	goto L139
L143:
	;
	v496 = v453 + v491
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496+int32(3))), 0, 1))) = uint8(v486)
	v501 = int32(base.Ui32(v487) >> (uint(int32(16)) % 32))
	if v484 == v453-int32(2) {
		v553 = v501
		v555 = v488
		goto L139
	} else {
		goto L145
	}
L144:
	;
	v539 = v533
	goto L142
L145:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496+int32(2))), 0, 1))) = uint8(v501)
	v507 = int32(base.Ui32(v487) >> (uint(int32(24)) % 32))
	if base.Ui32(v453+v490) < base.Ui32(int32(3)) {
		v553 = v507
		v555 = v488
		goto L139
	} else {
		goto L146
	}
L146:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496+int32(1))), 0, 1))) = uint8(v507)
	if v484 == v453-int32(4) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v553 = int32(0)
	v555 = v488
	goto L139
L148:
	;
	goto L149
L149:
	;
	v517 = v488 + int32(1)
	v518 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	if base.Ui32(v518) <= base.Ui32(v517) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v576 = v453 - v484 - int32(4)
	goto L135
L151:
	;
	goto L152
L152:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+(v38+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 1))) = uint8(v524)
	v526 = int32(4)
	v533 = int32(base.Ui32(v524) >> (uint(int32(8)) % 32))
	if v517 != v471 {
		v484 = v484 + v526
		v486 = v533
		v487 = v524
		v488 = v517
		v490 = v490 - v526
		v491 = v491 - v526
		goto L143
	} else {
		goto L153
	}
L153:
	;
	goto L144
L154:
	;
	v566 = v563
	goto L156
L155:
	;
	v566 = int32(0)
	goto L156
L156:
	;
	v567 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	if base.Ui32(v555) < base.Ui32(v567-int32(1)) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v571 = v563
	goto L159
L158:
	;
	v571 = v566
	goto L159
L159:
	;
	v620 = v571
	goto L114
L160:
	;
	v620 = int32(0)
	goto L114
L161:
	;
	base.MemoryFill(m, v356, int32(0), v576)
	v598 = v587
	goto L115
L162:
	;
	if v51 != 0 {
		goto L189
	} else {
		goto L190
	}
L163:
	;
	v628 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 2))))
	v630 = v628 << (uint(int32(2)) % 32)
	v631 = base.AtomicFence(m)
	v633 = v38 + int32(8)
	if v633&int32(3) == int32(0) {
		v676 = v630
		v677 = v633
		goto L167
	} else {
		goto L168
	}
L164:
	;
	goto L165
L165:
	;
	goto L162
L166:
	;
	v700 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v700)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v700
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v700)
	goto L165
L167:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v676) {
		goto L179
	} else {
		goto L180
	}
L168:
	;
	if v628 == int32(0) {
		goto L166
	} else {
		goto L169
	}
L169:
	;
	v640 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 1))) = uint8(v640)
	v643 = v38 + int32(9)
	if v643&int32(3) == v640 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v676 = v630 - int32(1)
	v677 = v643
	goto L167
L171:
	;
	goto L172
L172:
	;
	v650 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 9, 1))) = uint8(v650)
	v653 = v38 + int32(10)
	if v653&int32(3) == v650 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v676 = v630 - int32(2)
	v677 = v653
	goto L167
L174:
	;
	goto L175
L175:
	;
	v660 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 10, 1))) = uint8(v660)
	v663 = v38 + int32(11)
	if v663&int32(3) == v660 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v676 = v630 - int32(3)
	v677 = v663
	goto L167
L177:
	;
	goto L178
L178:
	;
	v670 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 11, 1))) = uint8(v670)
	v676 = v630 - int32(4)
	v677 = v38 + int32(12)
	goto L167
L179:
	;
	v681 = v676 & int32(-4)
	if v681 != 0 {
		goto L182
	} else {
		goto L183
	}
L180:
	;
	v687 = v676
	v688 = v677
	goto L181
L181:
	;
	if v687 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L182:
	;
	base.MemoryFill(m, v677, int32(0), v681)
	goto L184
L183:
	;
	goto L184
L184:
	;
	v687 = v676 & int32(3)
	v688 = v677 + v681
	goto L181
L185:
	;
	v696 = base.AtomicFence(m)
	goto L166
L186:
	;
	if v687 == int32(0) {
		goto L185
	} else {
		goto L187
	}
L187:
	;
	base.MemoryFill(m, v688, int32(0), v687)
	goto L185
L188:
	;
	if v38 != 0 {
		goto L215
	} else {
		goto L216
	}
L189:
	;
	v712 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2, 2))))
	v714 = v712 << (uint(int32(2)) % 32)
	v715 = base.AtomicFence(m)
	v717 = v38 + int32(2068)
	if v717&int32(3) == int32(0) {
		v760 = v714
		v761 = v717
		goto L193
	} else {
		goto L194
	}
L190:
	;
	goto L191
L191:
	;
	goto L188
L192:
	;
	v784 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v784)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = v784
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 1))) = uint8(v784)
	goto L191
L193:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v760) {
		goto L205
	} else {
		goto L206
	}
L194:
	;
	if v712 == int32(0) {
		goto L192
	} else {
		goto L195
	}
L195:
	;
	v724 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 1))) = uint8(v724)
	v727 = v38 + int32(2069)
	if v727&int32(3) == v724 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v760 = v714 - int32(1)
	v761 = v727
	goto L193
L197:
	;
	goto L198
L198:
	;
	v734 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 9, 1))) = uint8(v734)
	v737 = v38 + int32(2070)
	if v737&int32(3) == v734 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v760 = v714 - int32(2)
	v761 = v737
	goto L193
L200:
	;
	goto L201
L201:
	;
	v744 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 10, 1))) = uint8(v744)
	v747 = v38 + int32(2071)
	if v747&int32(3) == v744 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v760 = v714 - int32(3)
	v761 = v747
	goto L193
L203:
	;
	goto L204
L204:
	;
	v754 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 11, 1))) = uint8(v754)
	v760 = v714 - int32(4)
	v761 = v38 + int32(2072)
	goto L193
L205:
	;
	v765 = v760 & int32(-4)
	if v765 != 0 {
		goto L208
	} else {
		goto L209
	}
L206:
	;
	v771 = v760
	v772 = v761
	goto L207
L207:
	;
	if v771 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L208:
	;
	base.MemoryFill(m, v761, int32(0), v765)
	goto L210
L209:
	;
	goto L210
L210:
	;
	v771 = v760 & int32(3)
	v772 = v761 + v765
	goto L207
L211:
	;
	v780 = base.AtomicFence(m)
	goto L192
L212:
	;
	if v771 == int32(0) {
		goto L211
	} else {
		goto L213
	}
L213:
	;
	base.MemoryFill(m, v772, int32(0), v771)
	goto L211
L214:
	;
	if v51 != 0 {
		goto L222
	} else {
		goto L223
	}
L215:
	;
	v794 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	if v794 == int32(0) {
		goto L218
	} else {
		goto L219
	}
L216:
	;
	goto L217
L217:
	;
	goto L214
L218:
	;
	v806 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v806)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v806
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v806)
	goto L217
L219:
	;
	v798 = v794 << (uint(int32(2)) % 32)
	if v798 == int32(0) {
		goto L218
	} else {
		goto L220
	}
L220:
	;
	base.MemoryFill(m, v38+int32(8), int32(0), v798)
	goto L218
L221:
	;
	if v53 != 0 {
		goto L229
	} else {
		goto L230
	}
L222:
	;
	v814 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	if v814 == int32(0) {
		goto L225
	} else {
		goto L226
	}
L223:
	;
	goto L224
L224:
	;
	goto L221
L225:
	;
	v826 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v826)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = v826
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 1))) = uint8(v826)
	goto L224
L226:
	;
	v818 = v814 << (uint(int32(2)) % 32)
	if v818 == int32(0) {
		goto L225
	} else {
		goto L227
	}
L227:
	;
	base.MemoryFill(m, v38+int32(2068), int32(0), v818)
	goto L225
L228:
	;
	v853 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 6180, 1))))
	if v853&int32(1) == int32(0) {
		v864 = v622
		goto L4
	} else {
		goto L235
	}
L229:
	;
	v834 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 2))))
	if v834 == int32(0) {
		goto L232
	} else {
		goto L233
	}
L230:
	;
	goto L231
L231:
	;
	goto L228
L232:
	;
	v846 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 2))) = uint16(v846)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4))) = v846
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 1))) = uint8(v846)
	goto L231
L233:
	;
	v838 = v834 << (uint(int32(2)) % 32)
	if v838 == int32(0) {
		goto L232
	} else {
		goto L234
	}
L234:
	;
	base.MemoryFill(m, v38+int32(4128), int32(0), v838)
	goto L232
L235:
	;
	goto L10
L236:
	;
	v864 = v622
	goto L4
L237:
	;
	v941 = v864
	goto L3
L238:
	;
	v870 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))))
	if v870&int32(1) != 0 {
		goto L241
	} else {
		goto L242
	}
L239:
	;
	goto L240
L240:
	;
	goto L237
L241:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v873 != 0 {
		goto L244
	} else {
		goto L245
	}
L242:
	;
	v880 = v870
	goto L243
L243:
	;
	if v880&int32(2) != 0 {
		goto L247
	} else {
		goto L248
	}
L244:
	;
	F_sp_clear(m, v873)
	mBase = m.M
	v875 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))))
	v876 = v875
	goto L246
L245:
	;
	v876 = v870
	goto L246
L246:
	;
	v878 = v876 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))) = uint8(v878)
	v880 = v878
	goto L243
L247:
	;
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	if v884 != 0 {
		goto L250
	} else {
		goto L251
	}
L248:
	;
	v891 = v880
	goto L249
L249:
	;
	if v891&int32(4) != 0 {
		goto L253
	} else {
		goto L254
	}
L250:
	;
	F_sp_clear(m, v884)
	mBase = m.M
	v886 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))))
	v887 = v886
	goto L252
L251:
	;
	v887 = v880
	goto L252
L252:
	;
	v889 = v887 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))) = uint8(v889)
	v891 = v889
	goto L249
L253:
	;
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v895 != 0 {
		goto L256
	} else {
		goto L257
	}
L254:
	;
	v902 = v891
	goto L255
L255:
	;
	if v902&int32(8) != 0 {
		goto L259
	} else {
		goto L260
	}
L256:
	;
	F_sp_clear(m, v895)
	mBase = m.M
	v897 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))))
	v898 = v897
	goto L258
L257:
	;
	v898 = v891
	goto L258
L258:
	;
	v900 = v898 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))) = uint8(v900)
	v902 = v900
	goto L255
L259:
	;
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v906 != 0 {
		goto L262
	} else {
		goto L263
	}
L260:
	;
	v913 = v902
	goto L261
L261:
	;
	if v913&int32(16) != 0 {
		goto L265
	} else {
		goto L266
	}
L262:
	;
	F_sp_clear(m, v906)
	mBase = m.M
	v908 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))))
	v909 = v908
	goto L264
L263:
	;
	v909 = v902
	goto L264
L264:
	;
	v911 = v909 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))) = uint8(v911)
	v913 = v911
	goto L261
L265:
	;
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	if v917 != 0 {
		goto L268
	} else {
		goto L269
	}
L266:
	;
	v924 = v913
	goto L267
L267:
	;
	if v924&int32(32) == int32(0) {
		goto L271
	} else {
		goto L272
	}
L268:
	;
	F_sp_clear(m, v917)
	mBase = m.M
	v919 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))))
	v920 = v919
	goto L270
L269:
	;
	v920 = v913
	goto L270
L270:
	;
	v922 = v920 & int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))) = uint8(v922)
	v924 = v922
	goto L267
L271:
	;
	v935 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))) = uint8(v935)
	goto L240
L272:
	;
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	if v930 == int32(0) {
		goto L271
	} else {
		goto L273
	}
L273:
	;
	F_sp_clear(m, v930)
	mBase = m.M
	goto L271
}
func F_wc_ecc_verify_hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v182 int32
	_ = v182
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v249 int32
	_ = v249
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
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
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v460 int32
	_ = v460
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v481 int32
	_ = v481
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v522 int32
	_ = v522
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v540 int32
	_ = v540
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v563 int32
	_ = v563
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v599 int32
	_ = v599
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v643 int32
	_ = v643
	var v649 int32
	_ = v649
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v689 int32
	_ = v689
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v710 int32
	_ = v710
	var v714 int32
	_ = v714
	var v718 int64
	_ = v718
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v734 int32
	_ = v734
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v751 int64
	_ = v751
	var v752 int64
	_ = v752
	var v754 int64
	_ = v754
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v761 int64
	_ = v761
	var v767 int32
	_ = v767
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v785 int32
	_ = v785
	var v792 int32
	_ = v792
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v822 int32
	_ = v822
	var v824 int32
	_ = v824
	var v831 int32
	_ = v831
	var v835 int32
	_ = v835
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v860 int32
	_ = v860
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v870 int32
	_ = v870
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v886 int32
	_ = v886
	var v890 int32
	_ = v890
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v911 int32
	_ = v911
	var v916 int32
	_ = v916
	var v926 int32
	_ = v926
	var v938 int32
	_ = v938
	var v950 int32
	_ = v950
	var v953 int32
	_ = v953
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v985 int32
	_ = v985
	var v994 int32
	_ = v994
	var v997 int32
	_ = v997
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1020 int32
	_ = v1020
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1038 int32
	_ = v1038
	var v1041 int32
	_ = v1041
	var v1043 int32
	_ = v1043
	var v1047 int32
	_ = v1047
	var v1053 int32
	_ = v1053
	var v1055 int32
	_ = v1055
	var v1061 int32
	_ = v1061
	var v1063 int32
	_ = v1063
	var v1069 int32
	_ = v1069
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1109 int32
	_ = v1109
	var v1112 int32
	_ = v1112
	var v1114 int32
	_ = v1114
	var v1118 int32
	_ = v1118
	var v1124 int32
	_ = v1124
	var v1126 int32
	_ = v1126
	var v1132 int32
	_ = v1132
	var v1134 int32
	_ = v1134
	var v1140 int32
	_ = v1140
	var v1176 int32
	_ = v1176
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1180 int32
	_ = v1180
	var v1190 int32
	_ = v1190
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1199 int32
	_ = v1199
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1214 int32
	_ = v1214
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1226 int32
	_ = v1226
	var v1227 int32
	_ = v1227
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1240 int32
	_ = v1240
	var v1243 int32
	_ = v1243
	var v1249 int32
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1254 int32
	_ = v1254
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1269 int32
	_ = v1269
	var v1270 int32
	_ = v1270
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1280 int32
	_ = v1280
	var v1289 int32
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1294 int32
	_ = v1294
	var v1300 int32
	_ = v1300
	var v1307 int32
	_ = v1307
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1333 int32
	_ = v1333
	var v1342 int32
	_ = v1342
	var v1344 int32
	_ = v1344
	var v1347 int32
	_ = v1347
	var v1350 int32
	_ = v1350
	var v1351 int32
	_ = v1351
	var v1360 int32
	_ = v1360
	var v1361 int32
	_ = v1361
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1366 int32
	_ = v1366
	var v1367 int32
	_ = v1367
	var v1374 int32
	_ = v1374
	var v1383 int32
	_ = v1383
	var v1385 int32
	_ = v1385
	var v1388 int32
	_ = v1388
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1415 int32
	_ = v1415
	var v1424 int32
	_ = v1424
	var v1426 int32
	_ = v1426
	var v1429 int32
	_ = v1429
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1437 int32
	_ = v1437
	var v1438 int32
	_ = v1438
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1446 int32
	_ = v1446
	var v1448 int32
	_ = v1448
	var v1453 int32
	_ = v1453
	var v1458 int32
	_ = v1458
	var v1463 int32
	_ = v1463
	var v1467 int32
	_ = v1467
	var v1468 int32
	_ = v1468
	var v1471 int32
	_ = v1471
	var v1472 int32
	_ = v1472
	var v1473 int32
	_ = v1473
	var v1484 int32
	_ = v1484
	var v1485 int32
	_ = v1485
	var v1486 int32
	_ = v1486
	var v1488 int32
	_ = v1488
	var v1489 int32
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1495 int32
	_ = v1495
	var v1497 int32
	_ = v1497
	var v1500 int32
	_ = v1500
	var v1502 int32
	_ = v1502
	var v1505 int32
	_ = v1505
	var v1506 int32
	_ = v1506
	var v1507 int32
	_ = v1507
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1521 int32
	_ = v1521
	var v1522 int32
	_ = v1522
	var v1523 int32
	_ = v1523
	var v1527 int32
	_ = v1527
	var v1528 int32
	_ = v1528
	var v1532 int32
	_ = v1532
	var v1535 int32
	_ = v1535
	var v1537 int32
	_ = v1537
	var v1541 int32
	_ = v1541
	var v1545 int32
	_ = v1545
	var v1550 int32
	_ = v1550
	var v1551 int32
	_ = v1551
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1555 int32
	_ = v1555
	var v1556 int32
	_ = v1556
	var v1559 int32
	_ = v1559
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1562 int32
	_ = v1562
	var v1564 int32
	_ = v1564
	var v1568 int32
	_ = v1568
	var v1570 int32
	_ = v1570
	var v1579 int32
	_ = v1579
	var v1582 int32
	_ = v1582
	var v1584 int32
	_ = v1584
	var v1585 int32
	_ = v1585
	var v1586 int32
	_ = v1586
	var v1588 int32
	_ = v1588
	var v1590 int32
	_ = v1590
	var v1595 int32
	_ = v1595
	var v1600 int32
	_ = v1600
	var v1605 int32
	_ = v1605
	var v1609 int32
	_ = v1609
	var v1610 int32
	_ = v1610
	var v1613 int32
	_ = v1613
	var v1614 int32
	_ = v1614
	var v1615 int32
	_ = v1615
	var v1626 int32
	_ = v1626
	var v1628 int32
	_ = v1628
	var v1629 int32
	_ = v1629
	var v1630 int32
	_ = v1630
	var v1632 int32
	_ = v1632
	var v1633 int32
	_ = v1633
	var v1634 int32
	_ = v1634
	var v1637 int32
	_ = v1637
	var v1644 int32
	_ = v1644
	var v1649 int32
	_ = v1649
	var v1650 int32
	_ = v1650
	var v1655 int32
	_ = v1655
	var v1656 int32
	_ = v1656
	var v1658 int32
	_ = v1658
	var v1661 int32
	_ = v1661
	var v1662 int32
	_ = v1662
	var v1666 int32
	_ = v1666
	var v1667 int32
	_ = v1667
	var v1675 int32
	_ = v1675
	var v1681 int32
	_ = v1681
	var v1682 int32
	_ = v1682
	var v1684 int32
	_ = v1684
	var v1686 int32
	_ = v1686
	var v1687 int32
	_ = v1687
	var v1690 int32
	_ = v1690
	var v1698 int32
	_ = v1698
	var v1701 int32
	_ = v1701
	var v1702 int32
	_ = v1702
	var v1707 int32
	_ = v1707
	var v1708 int32
	_ = v1708
	var v1709 int32
	_ = v1709
	var v1713 int32
	_ = v1713
	var v1718 int32
	_ = v1718
	var v1732 int32
	_ = v1732
	var v1740 int32
	_ = v1740
	var v1744 int32
	_ = v1744
	var v1755 int32
	_ = v1755
	var v1758 int32
	_ = v1758
	var v1760 int32
	_ = v1760
	var v1764 int32
	_ = v1764
	var v1768 int32
	_ = v1768
	var v1776 int32
	_ = v1776
	var v1784 int32
	_ = v1784
	var v1788 int32
	_ = v1788
	var v1796 int32
	_ = v1796
	var v1804 int32
	_ = v1804
	var v1808 int32
	_ = v1808
	var v1816 int32
	_ = v1816
	var v1823 int32
	_ = v1823
	var v1827 int32
	_ = v1827
	var v1831 int32
	_ = v1831
	var v1835 int32
	_ = v1835
	var v1843 int32
	_ = v1843
	var v1851 int32
	_ = v1851
	var v1853 int32
	_ = v1853
	var v1857 int32
	_ = v1857
	var v1865 int32
	_ = v1865
	var v1873 int32
	_ = v1873
	var v1875 int32
	_ = v1875
	var v1879 int32
	_ = v1879
	var v1887 int32
	_ = v1887
	var v1894 int32
	_ = v1894
	var v1906 int32
	_ = v1906
	var v1911 int32
	_ = v1911
	var v1916 int32
	_ = v1916
	var v1920 int32
	_ = v1920
	var v1928 int32
	_ = v1928
	var v1936 int32
	_ = v1936
	var v1940 int32
	_ = v1940
	var v1948 int32
	_ = v1948
	var v1959 int32
	_ = v1959
	var v1972 int32
	_ = v1972
	var v1979 int32
	_ = v1979
	var v1982 int32
	_ = v1982
	var v1984 int32
	_ = v1984
	var v1985 int32
	_ = v1985
	var v1987 int32
	_ = v1987
	var v1989 int32
	_ = v1989
	var v1993 int32
	_ = v1993
	var v1995 int32
	_ = v1995
	var v1996 int32
	_ = v1996
	var v1998 int32
	_ = v1998
	var v2000 int32
	_ = v2000
	var v2004 int32
	_ = v2004
	var v2006 int32
	_ = v2006
	var v2007 int32
	_ = v2007
	var v2009 int32
	_ = v2009
	var v2011 int32
	_ = v2011
	var v2015 int32
	_ = v2015
	var v2017 int32
	_ = v2017
	var v2018 int32
	_ = v2018
	var v2020 int32
	_ = v2020
	var v2022 int32
	_ = v2022
	var v2026 int32
	_ = v2026
	var v2028 int32
	_ = v2028
	var v2029 int32
	_ = v2029
	var v2031 int32
	_ = v2031
	var v2033 int32
	_ = v2033
	var v2039 int32
	_ = v2039
	var v2044 int32
	_ = v2044
	var v2054 int32
	_ = v2054
	v7 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(1152)
	m.G0 = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 8))) = int64(0)
	v22, v22__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v18, int32(16), v22, v22__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v7
	base.Simd_p_v128_store(m, v18, v7, v22, v22__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = v18 + int32(48)
	if l0 == v7 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v18 + int32(1152)
	return v2054
L2:
	;
	v2054 = int32(-170)
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l1 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v2054 = int32(-170)
	goto L1
L6:
	;
	goto L7
L7:
	;
	if l2 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v2054 = int32(-170)
	goto L1
L9:
	;
	goto L10
L10:
	;
	if l4 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v2054 = int32(-170)
	goto L1
L12:
	;
	goto L13
L13:
	;
	if l5 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v2054 = int32(-170)
	goto L1
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(l3-int32(65)) < base.Ui32(int32(-49)) {
		v2054 = int32(-279)
		goto L1
	} else {
		goto L17
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if base.Ui32(v57-int32(5)) < base.Ui32(int32(-6)) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v2054 = int32(-170)
	goto L1
L19:
	;
	goto L20
L20:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	if v64 == int32(0) {
		v2054 = int32(-170)
		goto L1
	} else {
		goto L21
	}
L21:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 976, 8))) = int64(0)
	v69, v69__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v18, int32(960), v69, v69__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 984, 4))) = int32(0)
	v75 = int32(944)
	base.Simd_p_v128_store(m, v18, v75, v69, v69__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 976, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 972, 4))) = v18 + int32(992)
	v85 = F_wc_ecc_curve_load(m, v64, v18+v75, int32(8))
	mBase = m.M
	if v85 != 0 {
		v2054 = v85
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v86 = int32(-121)
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v87 == int32(0) {
		v276 = v86
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v351 = v18 + int32(944)
	if v351 != 0 {
		goto L119
	} else {
		goto L120
	}
L24:
	;
	v278 = v18 + int32(944)
	if v278 != 0 {
		goto L82
	} else {
		goto L83
	}
L25:
	;
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v90 == int32(0) {
		v276 = v86
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v93 = int32(-98)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 960, 4)))
	if l0 == v94 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v182 != int32(-1) {
		v276 = v93
		goto L24
	} else {
		goto L53
	}
L28:
	;
	v182 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v102 = int32(-1)
	if l0 == int32(0) {
		v171 = v102
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v182 = v171
	goto L27
L32:
	;
	if v94 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v182 = int32(1)
	goto L27
L34:
	;
	goto L35
L35:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 1))))
	if base.Ui32(v109) < base.Ui32(v108) {
		v171 = v102
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v111 = int32(1)
	if base.Ui32(v108) < base.Ui32(v109) {
		v171 = v111
		goto L31
	} else {
		goto L37
	}
L37:
	;
	v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 2))))
	if base.Ui32(v114) < base.Ui32(v113) {
		v159 = v111
		goto L38
	} else {
		goto L39
	}
L38:
	;
	if v108 == int32(1) {
		goto L50
	} else {
		goto L51
	}
L39:
	;
	if base.Ui32(v113) < base.Ui32(v114) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v159 = int32(-1)
	goto L38
L41:
	;
	v117 = int32(0)
	if v113 == v117 {
		v159 = v117
		goto L38
	} else {
		goto L42
	}
L42:
	;
	v125 = v113<<(uint(int32(2))%32) + int32(4)
	v128 = l0 + v125
	v129 = v94 + v125
	v134 = v113 + int32(1)
	goto L43
L43:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	if base.Ui32(v136) < base.Ui32(v135) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v159 = v117
	goto L38
L45:
	;
	v159 = int32(1)
	goto L38
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(v135) < base.Ui32(v136) {
		goto L40
	} else {
		goto L48
	}
L48:
	;
	v140 = int32(4)
	v145 = v134 - int32(1)
	if int32(2) <= v145 {
		v128 = v128 - v140
		v129 = v129 - v140
		v134 = v145
		goto L43
	} else {
		goto L49
	}
L49:
	;
	goto L44
L50:
	;
	v167 = int32(0) - v159
	goto L52
L51:
	;
	v167 = v159
	goto L52
L52:
	;
	v171 = v167
	goto L31
L53:
	;
	if l1 == v94 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v272 == int32(-1) {
		goto L23
	} else {
		goto L80
	}
L55:
	;
	v272 = int32(0)
	goto L54
L56:
	;
	goto L57
L57:
	;
	v192 = int32(-1)
	if l1 == int32(0) {
		v261 = v192
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v272 = v261
	goto L54
L59:
	;
	if v94 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v272 = int32(1)
	goto L54
L61:
	;
	goto L62
L62:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 1))))
	if base.Ui32(v199) < base.Ui32(v198) {
		v261 = v192
		goto L58
	} else {
		goto L63
	}
L63:
	;
	v201 = int32(1)
	if base.Ui32(v198) < base.Ui32(v199) {
		v261 = v201
		goto L58
	} else {
		goto L64
	}
L64:
	;
	v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 2))))
	if base.Ui32(v204) < base.Ui32(v203) {
		v249 = v201
		goto L65
	} else {
		goto L66
	}
L65:
	;
	if v198 == int32(1) {
		goto L77
	} else {
		goto L78
	}
L66:
	;
	if base.Ui32(v203) < base.Ui32(v204) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v249 = int32(-1)
	goto L65
L68:
	;
	v207 = int32(0)
	if v203 == v207 {
		v249 = v207
		goto L65
	} else {
		goto L69
	}
L69:
	;
	v215 = v203<<(uint(int32(2))%32) + int32(4)
	v218 = l1 + v215
	v219 = v94 + v215
	v224 = v203 + int32(1)
	goto L70
L70:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	if base.Ui32(v226) < base.Ui32(v225) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v249 = v207
	goto L65
L72:
	;
	v249 = int32(1)
	goto L65
L73:
	;
	goto L74
L74:
	;
	if base.Ui32(v225) < base.Ui32(v226) {
		goto L67
	} else {
		goto L75
	}
L75:
	;
	v230 = int32(4)
	v235 = v224 - int32(1)
	if int32(2) <= v235 {
		v218 = v218 - v230
		v219 = v219 - v230
		v224 = v235
		goto L70
	} else {
		goto L76
	}
L76:
	;
	goto L71
L77:
	;
	v257 = int32(0) - v249
	goto L79
L78:
	;
	v257 = v249
	goto L79
L79:
	;
	v261 = v257
	goto L58
L80:
	;
	v276 = v93
	goto L24
L81:
	;
	v2054 = v276
	goto L1
L82:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 1))))
	if v281&int32(1) != 0 {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	goto L84
L84:
	;
	goto L81
L85:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 4)))
	if v284 != 0 {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	v291 = v281
	goto L87
L87:
	;
	if v291&int32(2) != 0 {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	F_sp_clear(m, v284)
	mBase = m.M
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 1))))
	v287 = v286
	goto L90
L89:
	;
	v287 = v281
	goto L90
L90:
	;
	v289 = v287 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 1))) = uint8(v289)
	v291 = v289
	goto L87
L91:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 4)))
	if v295 != 0 {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	v302 = v291
	goto L93
L93:
	;
	if v302&int32(4) != 0 {
		goto L97
	} else {
		goto L98
	}
L94:
	;
	F_sp_clear(m, v295)
	mBase = m.M
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 1))))
	v298 = v297
	goto L96
L95:
	;
	v298 = v291
	goto L96
L96:
	;
	v300 = v298 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 1))) = uint8(v300)
	v302 = v300
	goto L93
L97:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 12, 4)))
	if v306 != 0 {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	v313 = v302
	goto L99
L99:
	;
	if v313&int32(8) != 0 {
		goto L103
	} else {
		goto L104
	}
L100:
	;
	F_sp_clear(m, v306)
	mBase = m.M
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 1))))
	v309 = v308
	goto L102
L101:
	;
	v309 = v302
	goto L102
L102:
	;
	v311 = v309 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 1))) = uint8(v311)
	v313 = v311
	goto L99
L103:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 16, 4)))
	if v317 != 0 {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	v324 = v313
	goto L105
L105:
	;
	if v324&int32(16) != 0 {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	F_sp_clear(m, v317)
	mBase = m.M
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 1))))
	v320 = v319
	goto L108
L107:
	;
	v320 = v313
	goto L108
L108:
	;
	v322 = v320 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 1))) = uint8(v322)
	v324 = v322
	goto L105
L109:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 20, 4)))
	if v328 != 0 {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	v335 = v324
	goto L111
L111:
	;
	if v335&int32(32) == int32(0) {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	F_sp_clear(m, v328)
	mBase = m.M
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 1))))
	v331 = v330
	goto L114
L113:
	;
	v331 = v324
	goto L114
L114:
	;
	v333 = v331 & int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 1))) = uint8(v333)
	v335 = v333
	goto L111
L115:
	;
	v346 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 40, 1))) = uint8(v346)
	goto L84
L116:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 24, 4)))
	if v341 == int32(0) {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	F_sp_clear(m, v341)
	mBase = m.M
	goto L115
L118:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	v426 = F_wc_ecc_curve_load(m, v424, v18, int32(63))
	mBase = m.M
	if v423 == int32(3) {
		goto L157
	} else {
		goto L158
	}
L119:
	;
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 40, 1))))
	if v354&int32(1) != 0 {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	goto L121
L121:
	;
	goto L118
L122:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 4, 4)))
	if v357 != 0 {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	v364 = v354
	goto L124
L124:
	;
	if v364&int32(2) != 0 {
		goto L128
	} else {
		goto L129
	}
L125:
	;
	F_sp_clear(m, v357)
	mBase = m.M
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 40, 1))))
	v360 = v359
	goto L127
L126:
	;
	v360 = v354
	goto L127
L127:
	;
	v362 = v360 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 40, 1))) = uint8(v362)
	v364 = v362
	goto L124
L128:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 8, 4)))
	if v368 != 0 {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	v375 = v364
	goto L130
L130:
	;
	if v375&int32(4) != 0 {
		goto L134
	} else {
		goto L135
	}
L131:
	;
	F_sp_clear(m, v368)
	mBase = m.M
	v370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 40, 1))))
	v371 = v370
	goto L133
L132:
	;
	v371 = v364
	goto L133
L133:
	;
	v373 = v371 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 40, 1))) = uint8(v373)
	v375 = v373
	goto L130
L134:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 12, 4)))
	if v379 != 0 {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	v386 = v375
	goto L136
L136:
	;
	if v386&int32(8) != 0 {
		goto L140
	} else {
		goto L141
	}
L137:
	;
	F_sp_clear(m, v379)
	mBase = m.M
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 40, 1))))
	v382 = v381
	goto L139
L138:
	;
	v382 = v375
	goto L139
L139:
	;
	v384 = v382 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 40, 1))) = uint8(v384)
	v386 = v384
	goto L136
L140:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 16, 4)))
	if v390 != 0 {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	v397 = v386
	goto L142
L142:
	;
	if v397&int32(16) != 0 {
		goto L146
	} else {
		goto L147
	}
L143:
	;
	F_sp_clear(m, v390)
	mBase = m.M
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 40, 1))))
	v393 = v392
	goto L145
L144:
	;
	v393 = v386
	goto L145
L145:
	;
	v395 = v393 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 40, 1))) = uint8(v395)
	v397 = v395
	goto L142
L146:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 20, 4)))
	if v401 != 0 {
		goto L149
	} else {
		goto L150
	}
L147:
	;
	v408 = v397
	goto L148
L148:
	;
	if v408&int32(32) == int32(0) {
		goto L152
	} else {
		goto L153
	}
L149:
	;
	F_sp_clear(m, v401)
	mBase = m.M
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 40, 1))))
	v404 = v403
	goto L151
L150:
	;
	v404 = v397
	goto L151
L151:
	;
	v406 = v404 & int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 40, 1))) = uint8(v406)
	v408 = v406
	goto L148
L152:
	;
	v419 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 40, 1))) = uint8(v419)
	goto L121
L153:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 24, 4)))
	if v414 == int32(0) {
		goto L152
	} else {
		goto L154
	}
L154:
	;
	F_sp_clear(m, v414)
	mBase = m.M
	goto L152
L155:
	;
	if v18 != 0 {
		goto L632
	} else {
		goto L633
	}
L156:
	;
	v438 = m.G0
	v440 = v438 - int32(16)
	m.G0 = v440
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	if v442 != 0 {
		goto L167
	} else {
		goto L168
	}
L157:
	;
	if v426 != 0 {
		v2054 = v426
		goto L1
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	if v426 != 0 {
		v2054 = v426
		goto L1
	} else {
		goto L164
	}
L160:
	;
	v429 = int32(0)
	v431 = F_ecc_make_pub_ex(m, l5, v18, v429, v429)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	return int32(0)
L162:
	;
	if v431 == int32(0) {
		goto L156
	} else {
		goto L163
	}
L163:
	;
	v1972 = v431
	goto L155
L164:
	;
	goto L156
L165:
	;
	v515 = int32(-98)
	if v510 == int32(0) {
		v530 = v515
		goto L180
	} else {
		goto L181
	}
L166:
	;
	m.G0 = v500
	if v499 != 0 {
		goto L176
	} else {
		goto L177
	}
L167:
	;
	v443 = int32(12)
	v444 = int32(3)
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4)))
	v449 = v445<<(uint(v444)%32) + int32(24)
	v450 = int32(2)
	if base.Ui32(v449) < base.Ui32(int32(32)) {
		goto L170
	} else {
		goto L171
	}
L168:
	;
	goto L169
L169:
	;
	v489 = int32(160)
	v490 = v440 - v489
	m.G0 = v490
	v493 = v490 - v489
	m.G0 = v493
	base.MemoryFill(m, v493, int32(0), int32(148))
	v510 = v493
	v511 = v490
	v512 = int32(35)
	goto L165
L170:
	;
	v460 = v444
	goto L172
L171:
	;
	v460 = int32(base.Ui32(int32(base.Ui32(v449)>>(uint(v450)%32))&int32(1073741816)+v443) >> (uint(v450) % 32))
	goto L172
L172:
	;
	v467 = v440 - (v460<<(uint(int32(2))%32)+int32(15))&int32(-16)
	m.G0 = v467
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4)))
	v473 = v469<<(uint(int32(3))%32) + int32(24)
	if base.Ui32(v473) <= base.Ui32(int32(31)) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v499 = v443
	v500 = v467 - int32(16)
	goto L166
L174:
	;
	goto L175
L175:
	;
	v481 = int32(base.Ui32(v473)>>(uint(int32(2))%32)) & int32(1073741816)
	v499 = v481 + int32(12)
	v500 = v467 - (v481+int32(27))&int32(2147483632)
	goto L166
L176:
	;
	base.MemoryFill(m, v500, int32(0), v499)
	goto L178
L177:
	;
	goto L178
L178:
	;
	v510 = v500
	v511 = v467
	v512 = int32(base.Ui32(v473)>>(uint(int32(4))%32)) | int32(1)
	goto L165
L179:
	;
	if v530 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L180:
	;
	goto L179
L181:
	;
	if base.Ui32(int32(512)) < base.Ui32(v512-int32(1)) {
		v530 = v515
		goto L180
	} else {
		goto L182
	}
L182:
	;
	v522 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))) = uint16(v522)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 8, 4))) = v522
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 4, 1))) = uint8(v522)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 2, 2))) = uint16(v512)
	v530 = v522
	goto L180
L183:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	if v533 == int32(0) {
		goto L188
	} else {
		goto L189
	}
L184:
	;
	v1959 = int32(-125)
	goto L185
L185:
	;
	m.G0 = v440 + int32(16)
	v1972 = v1959
	goto L155
L186:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	if v979 != 0 {
		goto L270
	} else {
		goto L271
	}
L187:
	;
	v594 = int32(3)
	if base.Ui32(v591) < base.Ui32(l3<<(uint(v594)%32)) {
		goto L208
	} else {
		goto L209
	}
L188:
	;
	v591 = int32(0)
	goto L187
L189:
	;
	goto L190
L190:
	;
	v540 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 0, 2))))
	if v540 == int32(0) {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v591 = int32(0)
	goto L187
L192:
	;
	goto L193
L193:
	;
	v553 = v540<<(uint(int32(2))%32) + v533 + int32(4)
	v555 = v540 << (uint(int32(5)) % 32)
	v556 = v540 + int32(1)
	goto L195
L194:
	;
	if base.Ui32(v557) <= base.Ui32(int32(65535)) {
		goto L199
	} else {
		goto L200
	}
L195:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 4)))
	if v557 != 0 {
		goto L194
	} else {
		goto L197
	}
L196:
	;
	v591 = int32(0)
	goto L187
L197:
	;
	v563 = v556 - int32(1)
	if int32(2) <= v563 {
		v553 = v553 - int32(4)
		v555 = v555 - int32(32)
		v556 = v563
		goto L195
	} else {
		goto L198
	}
L198:
	;
	goto L196
L199:
	;
	v591 = v555 - base.I32_clz(v557)
	goto L187
L200:
	;
	goto L201
L201:
	;
	if int32(0) <= v557 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v574 = v557
	v575 = v555
	goto L205
L203:
	;
	v585 = v555
	goto L204
L204:
	;
	v591 = v585
	goto L187
L205:
	;
	v577 = int32(1)
	v578 = v575 - v577
	v580 = v574 << (uint(v577) % 32)
	if int32(0) <= v580 {
		v574 = v580
		v575 = v578
		goto L205
	} else {
		goto L207
	}
L206:
	;
	v585 = v578
	goto L204
L207:
	;
	goto L206
L208:
	;
	v599 = int32(base.Ui32(v591+int32(7)) >> (uint(v594) % 32))
	goto L210
L209:
	;
	v599 = l3
	goto L210
L210:
	;
	v606 = m.G0
	v608 = v606 - int32(16)
	v609 = int32(-98)
	if v510 == int32(0) {
		v792 = v609
		goto L212
	} else {
		goto L213
	}
L211:
	;
	if v792 != 0 {
		goto L186
	} else {
		goto L240
	}
L212:
	;
	goto L211
L213:
	;
	if v599 != 0 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v613 = l2
	goto L216
L215:
	;
	v613 = int32(1)
	goto L216
L216:
	;
	if v613 == int32(0) {
		v792 = v609
		goto L212
	} else {
		goto L217
	}
L217:
	;
	v616 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 2, 2))))
	if base.Ui32(v616<<(uint(int32(2))%32)) < base.Ui32(v599) {
		v792 = v609
		goto L212
	} else {
		goto L218
	}
L218:
	;
	v621 = v599 + int32(3)
	v623 = int32(base.Ui32(v621) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))) = uint16(v623)
	v626 = v599 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v599) {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	v634 = v621
	v638 = v510 + int32(8)
	goto L222
L220:
	;
	v668 = v626
	goto L221
L221:
	;
	v672 = int32(0)
	if v672 <= v668 {
		goto L225
	} else {
		goto L226
	}
L222:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v634-int32(7))), 0, 4)))
	v649 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 0, 4))) = int32(base.Ui32((v643^base.I32_rotr(v643, int32(16)))&int32(-16711936))>>(uint(v649)%32)) ^ base.I32_rotr(v643, v649)
	v655 = int32(4)
	v658 = v634 - v655
	if base.Ui32(int32(6)) < base.Ui32(v658) {
		v634 = v658
		v638 = v638 + v655
		goto L222
	} else {
		goto L224
	}
L223:
	;
	v668 = v658 - int32(4)
	goto L221
L224:
	;
	goto L223
L225:
	;
	v676 = v510 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676+v623<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v668 - int32(1) {
	case 0:
		goto L229
	case 1:
		goto L230
	default:
		goto L228
	}
L226:
	;
	v701 = v623
	goto L227
L227:
	;
	v702 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 14, 2))) = uint16(v702)
	v705 = v701 & v702
	if v705 == int32(0) {
		v785 = v672
		goto L231
	} else {
		goto L232
	}
L228:
	;
	v697 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676+v626)), 0, 1))) = uint8(v697)
	v699 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))))
	v701 = v699
	goto L227
L229:
	;
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599+v676-int32(2))), 0, 1))) = uint8(v694)
	goto L228
L230:
	;
	v689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599+v676-int32(3))), 0, 1))) = uint8(v689)
	goto L229
L231:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))) = uint16(v785)
	v792 = int32(0)
	goto L212
L232:
	;
	if v701&int32(1) != 0 {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v710 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 14, 2))))
	v714 = v705 - int32(1)
	v718 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510+int32(8)+v714<<(uint(int32(2))%32))), 0, 4))))
	v724 = v710 & base.I32_wrap_i64(int64(base.Ui64(v718-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 14, 2))) = uint16(v724)
	v726 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 14, 2))))
	v728 = v714
	v729 = v726 + v701
	goto L235
L234:
	;
	v728 = v705
	v729 = v701
	goto L235
L235:
	;
	if v701&int32(65535) == int32(1) {
		v785 = v729
		goto L231
	} else {
		goto L236
	}
L236:
	;
	v734 = int32(2)
	v742 = v510 + v728<<(uint(v734)%32)
	v744 = v728 + v734
	v746 = v729
	goto L237
L237:
	;
	v748 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 14, 2))))
	v751 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742+int32(4))), 0, 4))))
	v752 = int64(1)
	v754 = int64(32)
	v757 = v748 & base.I32_wrap_i64(int64(base.Ui64(v751-v752)>>(uint(v754)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 14, 2))) = uint16(v757)
	v759 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 14, 2))))
	v760 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 14, 2))))
	v761 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 4))))
	v767 = v760 & base.I32_wrap_i64(int64(base.Ui64(v761-v752)>>(uint(v754)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 14, 2))) = uint16(v767)
	v771 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 14, 2))))
	v773 = v771 + (v759 + v746)
	v774 = int32(2)
	v775 = v744 - v774
	if v774 < v775 {
		v742 = v742 - int32(8)
		v744 = v775
		v746 = v773
		goto L237
	} else {
		goto L239
	}
L238:
	;
	v785 = v773
	goto L231
L239:
	;
	goto L238
L240:
	;
	if base.Ui32(v599<<(uint(int32(3))%32)) <= base.Ui32(v591) {
		goto L186
	} else {
		goto L241
	}
L241:
	;
	v804 = int32(8) - v591&int32(7)
	v805 = int32(0)
	if v510 == v805 {
		goto L243
	} else {
		goto L244
	}
L242:
	;
	goto L186
L243:
	;
	goto L242
L244:
	;
	if v804 < int32(0) {
		goto L243
	} else {
		goto L245
	}
L245:
	;
	v818 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))))
	v820 = int32(base.Ui32(v804) >> (uint(int32(5)) % 32))
	v822 = v820 & int32(65535)
	if base.Ui32(v818) <= base.Ui32(v822) {
		goto L246
	} else {
		goto L247
	}
L246:
	;
	v824 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))) = uint16(v824)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 8, 4))) = v824
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 4, 1))) = uint8(v824)
	goto L242
L247:
	;
	goto L248
L248:
	;
	v831 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 2, 2))))
	if base.Ui32(v831) < base.Ui32(v818-v822) {
		goto L243
	} else {
		goto L249
	}
L249:
	;
	v835 = v804 & int32(31)
	if v835 != 0 {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	if v938&int32(65535) == int32(0) {
		goto L265
	} else {
		goto L266
	}
L251:
	;
	if (v820+int32(1))&int32(65535) != v818 {
		goto L254
	} else {
		goto L255
	}
L252:
	;
	goto L253
L253:
	;
	v908 = v818 - v820
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))) = uint16(v908)
	v911 = v510 + int32(8)
	if v510 == v510 {
		goto L260
	} else {
		goto L261
	}
L254:
	;
	v842 = int32(-1)
	v844 = int32(8)
	v856 = v510 + v844
	v857 = v510 + v822<<(uint(int32(2))%32) + v844
	v860 = v805
	goto L257
L255:
	;
	v886 = int32(0)
	v890 = v805
	goto L256
L256:
	;
	v894 = int32(2)
	v895 = v890 << (uint(v894) % 32)
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510+v822<<(uint(v894)%32)+v895)), 8, 4)))
	v902 = int32(base.Ui32(v901) >> (uint(v835) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510+v895)), 8, 4))) = v902
	v906 = v886 + base.B2i32(v902 != int32(0))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))) = uint16(v906)
	v938 = v906
	goto L250
L257:
	;
	v864 = int32(4)
	v865 = v857 + v864
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 0, 4)))
	v867 = int32(1)
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 0, 4))) = v866<<(uint(v867)%32)<<(uint(v804^v842)%32) | int32(base.Ui32(v870)>>(uint(v804)%32))
	v877 = v860 + v867
	v878 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))))
	if base.Ui32(v877) < base.Ui32((v878+(v820^v842))&int32(65535)) {
		v856 = v856 + v864
		v857 = v865
		v860 = v877
		goto L257
	} else {
		goto L259
	}
L258:
	;
	v886 = v877
	v890 = v877
	goto L256
L259:
	;
	goto L258
L260:
	;
	v916 = v908 & int32(65535) << (uint(int32(2)) % 32)
	if v916 == int32(0) {
		v938 = v908
		goto L250
	} else {
		goto L263
	}
L261:
	;
	goto L262
L262:
	;
	v926 = v908 & int32(65535) << (uint(int32(2)) % 32)
	if v926 == int32(0) {
		v938 = v908
		goto L250
	} else {
		goto L264
	}
L263:
	;
	base.MemoryCopy(m, v911, v911+v822<<(uint(int32(2))%32), v916)
	v938 = v908
	goto L250
L264:
	;
	base.MemoryCopy(m, v911, v510+v822<<(uint(int32(2))%32)+int32(8), v926)
	v938 = v908
	goto L250
L265:
	;
	v950 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 4, 1))) = uint8(v950)
	goto L242
L266:
	;
	goto L267
L267:
	;
	v953 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 4, 1))) = uint8(v953)
	goto L243
L268:
	;
	if v510 != 0 {
		goto L618
	} else {
		goto L619
	}
L269:
	;
	v1013 = int32(-98)
	if v511 == int32(0) {
		v1028 = v1013
		goto L282
	} else {
		goto L283
	}
L270:
	;
	v980 = int32(12)
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979)), 0, 4)))
	v985 = v981<<(uint(int32(3))%32) + int32(24)
	if base.Ui32(v985) < base.Ui32(int32(32)) {
		goto L273
	} else {
		goto L274
	}
L271:
	;
	goto L272
L272:
	;
	base.MemoryFill(m, v511, int32(0), int32(148))
	if v792 != 0 {
		v1911 = v792
		goto L268
	} else {
		goto L280
	}
L273:
	;
	v994 = v980
	goto L275
L274:
	;
	v994 = int32(base.Ui32(v985)>>(uint(int32(2))%32))&int32(1073741816) + v980
	goto L275
L275:
	;
	if v994 != 0 {
		goto L276
	} else {
		goto L277
	}
L276:
	;
	base.MemoryFill(m, v511, int32(0), v994)
	goto L278
L277:
	;
	goto L278
L278:
	;
	if v792 != 0 {
		v1911 = v792
		goto L268
	} else {
		goto L279
	}
L279:
	;
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979)), 0, 4)))
	v1011 = int32(base.Ui32(v997<<(uint(int32(3))%32)+int32(24))>>(uint(int32(4))%32)) | int32(1)
	goto L269
L280:
	;
	v1011 = int32(35)
	goto L269
L281:
	;
	if v1028 != 0 {
		v1911 = v1028
		goto L268
	} else {
		goto L285
	}
L282:
	;
	goto L281
L283:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1011-int32(1)) {
		v1028 = v1013
		goto L282
	} else {
		goto L284
	}
L284:
	;
	v1020 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 2))) = uint16(v1020)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 8, 4))) = v1020
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 1))) = uint8(v1020)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 2, 2))) = uint16(v1011)
	v1028 = v1020
	goto L282
L285:
	;
	v1030 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v1031 = m.ExcPending
	if v1031 != 0 {
		goto L161
	} else {
		goto L286
	}
L286:
	;
	if v1030 == int32(0) {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1911 = int32(-125)
	goto L268
L288:
	;
	goto L289
L289:
	;
	base.MemoryFill(m, v1030, int32(0), int32(6184))
	v1038 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 6180, 1))) = uint8(v1038)
	v1041 = v1030 + int32(2060)
	v1043 = v1030 + int32(4120)
	if v1030 != 0 {
		goto L292
	} else {
		goto L293
	}
L290:
	;
	F_wolfSSL_Free(m, v1758)
	mBase = m.M
	v1906 = m.ExcPending
	if v1906 != 0 {
		goto L161
	} else {
		goto L616
	}
L291:
	;
	goto L311
L292:
	;
	v1047 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 2))) = uint16(v1047)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 8, 4))) = v1047
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 4, 1))) = uint8(v1047)
	v1053 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 2, 2))) = uint16(v1053)
	goto L294
L293:
	;
	goto L294
L294:
	;
	if v1041 != 0 {
		goto L295
	} else {
		goto L296
	}
L295:
	;
	v1055 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 0, 2))) = uint16(v1055)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 8, 4))) = v1055
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 4, 1))) = uint8(v1055)
	v1061 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 2, 2))) = uint16(v1061)
	goto L297
L296:
	;
	goto L297
L297:
	;
	if v1043 != 0 {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v1063 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 0, 2))) = uint16(v1063)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 8, 4))) = v1063
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 4, 1))) = uint8(v1063)
	v1069 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 2, 2))) = uint16(v1069)
	goto L300
L299:
	;
	goto L300
L300:
	;
	goto L302
L302:
	;
	goto L303
L303:
	;
	goto L305
L305:
	;
	goto L306
L306:
	;
	goto L308
L308:
	;
	goto L309
L309:
	;
	goto L291
L311:
	;
	goto L312
L312:
	;
	v1100 = F_wolfSSL_Malloc(m, int32(6184))
	mBase = m.M
	v1101 = m.ExcPending
	if v1101 != 0 {
		goto L161
	} else {
		goto L315
	}
L314:
	;
	if v1030 != 0 {
		goto L569
	} else {
		goto L570
	}
L315:
	;
	if v1100 == int32(0) {
		goto L316
	} else {
		goto L317
	}
L316:
	;
	v1758 = int32(0)
	v1760 = int32(-125)
	goto L314
L317:
	;
	goto L318
L318:
	;
	base.MemoryFill(m, v1100, int32(0), int32(6184))
	v1109 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 6180, 1))) = uint8(v1109)
	v1112 = v1100 + int32(2060)
	v1114 = v1100 + int32(4120)
	if v1100 != 0 {
		goto L320
	} else {
		goto L321
	}
L319:
	;
	goto L339
L320:
	;
	v1118 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 0, 2))) = uint16(v1118)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 8, 4))) = v1118
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 4, 1))) = uint8(v1118)
	v1124 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 2, 2))) = uint16(v1124)
	goto L322
L321:
	;
	goto L322
L322:
	;
	if v1112 != 0 {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	v1126 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 0, 2))) = uint16(v1126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 8, 4))) = v1126
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 4, 1))) = uint8(v1126)
	v1132 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 2, 2))) = uint16(v1132)
	goto L325
L324:
	;
	goto L325
L325:
	;
	if v1114 != 0 {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1134 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 0, 2))) = uint16(v1134)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 8, 4))) = v1134
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 4, 1))) = uint8(v1134)
	v1140 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 2, 2))) = uint16(v1140)
	goto L328
L327:
	;
	goto L328
L328:
	;
	goto L330
L330:
	;
	goto L331
L331:
	;
	goto L333
L333:
	;
	goto L334
L334:
	;
	goto L336
L336:
	;
	goto L337
L337:
	;
	goto L319
L339:
	;
	goto L340
L340:
	;
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v1177 = F_sp_invmod(m, l1, v1176, v511)
	mBase = m.M
	if v1177 != 0 {
		v1758 = v1100
		v1760 = v1177
		goto L314
	} else {
		goto L345
	}
L345:
	;
	v1178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v1180 = int32(-98)
	if v510 == int32(0) {
		v1196 = v1180
		goto L347
	} else {
		goto L348
	}
L346:
	;
	if v1196 != 0 {
		v1758 = v1100
		v1760 = v1196
		goto L314
	} else {
		goto L356
	}
L347:
	;
	goto L346
L348:
	;
	if v511 == int32(0) {
		v1196 = v1180
		goto L347
	} else {
		goto L349
	}
L349:
	;
	if v1178 == int32(0) {
		v1196 = v1180
		goto L347
	} else {
		goto L350
	}
L350:
	;
	if v510 == int32(0) {
		v1196 = v1180
		goto L347
	} else {
		goto L351
	}
L351:
	;
	if v1178 != v510 {
		goto L352
	} else {
		goto L353
	}
L352:
	;
	v1190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 2, 2))))
	v1191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 2))))
	v1192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))))
	if base.Ui32(v1190) < base.Ui32(v1191+v1192) {
		v1196 = v1180
		goto L347
	} else {
		goto L355
	}
L353:
	;
	goto L354
L354:
	;
	v1195 = F__sp_mulmod(m, v510, v511, v1178, v510)
	mBase = m.M
	v1196 = v1195
	goto L347
L355:
	;
	goto L354
L356:
	;
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v1199 = int32(-98)
	if l0 == int32(0) {
		v1215 = v1199
		goto L358
	} else {
		goto L359
	}
L357:
	;
	if v1215 != 0 {
		v1758 = v1100
		v1760 = v1215
		goto L314
	} else {
		goto L367
	}
L358:
	;
	goto L357
L359:
	;
	if v511 == int32(0) {
		v1215 = v1199
		goto L358
	} else {
		goto L360
	}
L360:
	;
	if v1197 == int32(0) {
		v1215 = v1199
		goto L358
	} else {
		goto L361
	}
L361:
	;
	if v511 == int32(0) {
		v1215 = v1199
		goto L358
	} else {
		goto L362
	}
L362:
	;
	if v1197 != v511 {
		goto L363
	} else {
		goto L364
	}
L363:
	;
	v1209 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 2, 2))))
	v1210 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 2))))
	v1211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v1209) < base.Ui32(v1210+v1211) {
		v1215 = v1199
		goto L358
	} else {
		goto L366
	}
L364:
	;
	goto L365
L365:
	;
	v1214 = F__sp_mulmod(m, l0, v511, v1197, v511)
	mBase = m.M
	v1215 = v1214
	goto L358
L366:
	;
	goto L365
L367:
	;
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v1217 = int32(0)
	v1226 = base.B2i32(v1216 == v1217) | base.B2i32(v1030 == v1217)
	if v1226 != 0 {
		goto L369
	} else {
		goto L370
	}
L368:
	;
	if v1254 != 0 {
		v1758 = v1100
		v1760 = v1254
		goto L314
	} else {
		goto L384
	}
L369:
	;
	v1227 = int32(-98)
	goto L371
L370:
	;
	v1227 = v1217
	goto L371
L371:
	;
	v1229 = base.B2i32(v1216 == v1030)
	if v1216 == v1030 {
		goto L372
	} else {
		goto L373
	}
L372:
	;
	v1230 = v1227
	goto L374
L373:
	;
	v1230 = int32(-98)
	goto L374
L374:
	;
	if v1216 == v1030 {
		v1254 = v1230
		goto L375
	} else {
		goto L376
	}
L375:
	;
	goto L368
L376:
	;
	if v1226 != 0 {
		v1254 = v1230
		goto L375
	} else {
		goto L377
	}
L377:
	;
	v1232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 0, 2))))
	v1233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 2, 2))))
	if base.Ui32(v1233) < base.Ui32(v1232) {
		v1254 = int32(-98)
		goto L375
	} else {
		goto L378
	}
L378:
	;
	if v1232 == int32(0) {
		goto L380
	} else {
		goto L381
	}
L379:
	;
	v1249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 2))) = uint16(v1249)
	v1251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 4, 1))) = uint8(v1251)
	v1254 = int32(0)
	goto L375
L380:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 8, 4))) = int32(0)
	goto L379
L381:
	;
	goto L382
L382:
	;
	v1240 = v1232 << (uint(int32(2)) % 32)
	if v1240 == int32(0) {
		goto L379
	} else {
		goto L383
	}
L383:
	;
	v1243 = int32(8)
	base.MemoryCopy(m, v1030+v1243, v1216+v1243, v1240)
	goto L379
L384:
	;
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	v1257 = int32(0)
	v1266 = base.B2i32(v1256 == v1257) | base.B2i32(v1041 == v1257)
	if v1266 != 0 {
		goto L386
	} else {
		goto L387
	}
L385:
	;
	if v1294 != 0 {
		v1758 = v1100
		v1760 = v1294
		goto L314
	} else {
		goto L401
	}
L386:
	;
	v1267 = int32(-98)
	goto L388
L387:
	;
	v1267 = v1257
	goto L388
L388:
	;
	v1269 = base.B2i32(v1256 == v1041)
	if v1256 == v1041 {
		goto L389
	} else {
		goto L390
	}
L389:
	;
	v1270 = v1267
	goto L391
L390:
	;
	v1270 = int32(-98)
	goto L391
L391:
	;
	if v1256 == v1041 {
		v1294 = v1270
		goto L392
	} else {
		goto L393
	}
L392:
	;
	goto L385
L393:
	;
	if v1266 != 0 {
		v1294 = v1270
		goto L392
	} else {
		goto L394
	}
L394:
	;
	v1272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 0, 2))))
	v1273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 2, 2))))
	if base.Ui32(v1273) < base.Ui32(v1272) {
		v1294 = int32(-98)
		goto L392
	} else {
		goto L395
	}
L395:
	;
	if v1272 == int32(0) {
		goto L397
	} else {
		goto L398
	}
L396:
	;
	v1289 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 0, 2))) = uint16(v1289)
	v1291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 4, 1))) = uint8(v1291)
	v1294 = int32(0)
	goto L392
L397:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 8, 4))) = int32(0)
	goto L396
L398:
	;
	goto L399
L399:
	;
	v1280 = v1272 << (uint(int32(2)) % 32)
	if v1280 == int32(0) {
		goto L396
	} else {
		goto L400
	}
L400:
	;
	base.MemoryCopy(m, v1030+int32(2068), v1256+int32(8), v1280)
	goto L396
L401:
	;
	if v1043 == int32(0) {
		goto L403
	} else {
		goto L404
	}
L402:
	;
	if v1307 != 0 {
		v1758 = v1100
		v1760 = v1307
		goto L314
	} else {
		goto L406
	}
L403:
	;
	v1307 = int32(-98)
	goto L402
L404:
	;
	goto L405
L405:
	;
	v1300 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 4, 1))) = uint8(v1300)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 8, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 0, 2))) = uint16(int32(1))
	v1307 = v1300
	goto L402
L406:
	;
	v1309 = l5 + int32(24)
	v1310 = int32(0)
	v1319 = base.B2i32(v1309 == v1310) | base.B2i32(v1100 == v1310)
	if v1319 != 0 {
		goto L408
	} else {
		goto L409
	}
L407:
	;
	if v1347 != 0 {
		v1758 = v1100
		v1760 = v1347
		goto L314
	} else {
		goto L423
	}
L408:
	;
	v1320 = int32(-98)
	goto L410
L409:
	;
	v1320 = v1310
	goto L410
L410:
	;
	v1322 = base.B2i32(v1309 == v1100)
	if v1309 == v1100 {
		goto L411
	} else {
		goto L412
	}
L411:
	;
	v1323 = v1320
	goto L413
L412:
	;
	v1323 = int32(-98)
	goto L413
L413:
	;
	if v1309 == v1100 {
		v1347 = v1323
		goto L414
	} else {
		goto L415
	}
L414:
	;
	goto L407
L415:
	;
	if v1319 != 0 {
		v1347 = v1323
		goto L414
	} else {
		goto L416
	}
L416:
	;
	v1325 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1309)), 0, 2))))
	v1326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 2, 2))))
	if base.Ui32(v1326) < base.Ui32(v1325) {
		v1347 = int32(-98)
		goto L414
	} else {
		goto L417
	}
L417:
	;
	if v1325 == int32(0) {
		goto L419
	} else {
		goto L420
	}
L418:
	;
	v1342 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1309)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 0, 2))) = uint16(v1342)
	v1344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1309)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 4, 1))) = uint8(v1344)
	v1347 = int32(0)
	goto L414
L419:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 8, 4))) = int32(0)
	goto L418
L420:
	;
	goto L421
L421:
	;
	v1333 = v1325 << (uint(int32(2)) % 32)
	if v1333 == int32(0) {
		goto L418
	} else {
		goto L422
	}
L422:
	;
	base.MemoryCopy(m, v1100+int32(8), l5+int32(32), v1333)
	goto L418
L423:
	;
	v1350 = l5 + int32(2084)
	v1351 = int32(0)
	v1360 = base.B2i32(v1350 == v1351) | base.B2i32(v1112 == v1351)
	if v1360 != 0 {
		goto L425
	} else {
		goto L426
	}
L424:
	;
	if v1388 != 0 {
		v1758 = v1100
		v1760 = v1388
		goto L314
	} else {
		goto L440
	}
L425:
	;
	v1361 = int32(-98)
	goto L427
L426:
	;
	v1361 = v1351
	goto L427
L427:
	;
	v1363 = base.B2i32(v1350 == v1112)
	if v1350 == v1112 {
		goto L428
	} else {
		goto L429
	}
L428:
	;
	v1364 = v1361
	goto L430
L429:
	;
	v1364 = int32(-98)
	goto L430
L430:
	;
	if v1350 == v1112 {
		v1388 = v1364
		goto L431
	} else {
		goto L432
	}
L431:
	;
	goto L424
L432:
	;
	if v1360 != 0 {
		v1388 = v1364
		goto L431
	} else {
		goto L433
	}
L433:
	;
	v1366 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1350)), 0, 2))))
	v1367 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 2, 2))))
	if base.Ui32(v1367) < base.Ui32(v1366) {
		v1388 = int32(-98)
		goto L431
	} else {
		goto L434
	}
L434:
	;
	if v1366 == int32(0) {
		goto L436
	} else {
		goto L437
	}
L435:
	;
	v1383 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1350)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 0, 2))) = uint16(v1383)
	v1385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1350)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 4, 1))) = uint8(v1385)
	v1388 = int32(0)
	goto L431
L436:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 8, 4))) = int32(0)
	goto L435
L437:
	;
	goto L438
L438:
	;
	v1374 = v1366 << (uint(int32(2)) % 32)
	if v1374 == int32(0) {
		goto L435
	} else {
		goto L439
	}
L439:
	;
	base.MemoryCopy(m, v1100+int32(2068), l5+int32(2092), v1374)
	goto L435
L440:
	;
	v1391 = l5 + int32(4144)
	v1392 = int32(0)
	v1401 = base.B2i32(v1391 == v1392) | base.B2i32(v1114 == v1392)
	if v1401 != 0 {
		goto L442
	} else {
		goto L443
	}
L441:
	;
	if v1429 != 0 {
		v1758 = v1100
		v1760 = v1429
		goto L314
	} else {
		goto L457
	}
L442:
	;
	v1402 = int32(-98)
	goto L444
L443:
	;
	v1402 = v1392
	goto L444
L444:
	;
	v1404 = base.B2i32(v1391 == v1114)
	if v1391 == v1114 {
		goto L445
	} else {
		goto L446
	}
L445:
	;
	v1405 = v1402
	goto L447
L446:
	;
	v1405 = int32(-98)
	goto L447
L447:
	;
	if v1391 == v1114 {
		v1429 = v1405
		goto L448
	} else {
		goto L449
	}
L448:
	;
	goto L441
L449:
	;
	if v1401 != 0 {
		v1429 = v1405
		goto L448
	} else {
		goto L450
	}
L450:
	;
	v1407 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1391)), 0, 2))))
	v1408 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 2, 2))))
	if base.Ui32(v1408) < base.Ui32(v1407) {
		v1429 = int32(-98)
		goto L448
	} else {
		goto L451
	}
L451:
	;
	if v1407 == int32(0) {
		goto L453
	} else {
		goto L454
	}
L452:
	;
	v1424 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1391)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 0, 2))) = uint16(v1424)
	v1426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1391)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 4, 1))) = uint8(v1426)
	v1429 = int32(0)
	goto L448
L453:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 8, 4))) = int32(0)
	goto L452
L454:
	;
	goto L455
L455:
	;
	v1415 = v1407 << (uint(int32(2)) % 32)
	if v1415 == int32(0) {
		goto L452
	} else {
		goto L456
	}
L456:
	;
	base.MemoryCopy(m, v1100+int32(4128), l5+int32(4152), v1415)
	goto L452
L457:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 12, 4))) = int32(0)
	v1433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v1434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v1435 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))))
	if v1435 != 0 {
		goto L459
	} else {
		goto L460
	}
L458:
	;
	if v1628 != 0 {
		v1758 = v1100
		v1760 = v1628
		goto L314
	} else {
		goto L523
	}
L459:
	;
	v1437 = F_wc_ecc_mulmod_ex(m, v510, v1030, v1030, v1434, v1433, int32(0), v510)
	mBase = m.M
	v1438 = m.ExcPending
	if v1438 != 0 {
		goto L161
	} else {
		goto L462
	}
L460:
	;
	goto L461
L461:
	;
	v1584 = F_wc_ecc_mulmod_ex(m, v511, v1100, v1030, v1434, v1433, int32(0), v510)
	mBase = m.M
	v1585 = m.ExcPending
	if v1585 != 0 {
		goto L161
	} else {
		goto L515
	}
L462:
	;
	if v1437 != 0 {
		v1758 = v1100
		v1760 = v1437
		goto L314
	} else {
		goto L463
	}
L463:
	;
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v1440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v1442 = F_wc_ecc_mulmod_ex(m, v511, v1100, v1100, v1439, v1440, int32(0), v510)
	mBase = m.M
	v1443 = m.ExcPending
	if v1443 != 0 {
		goto L161
	} else {
		goto L464
	}
L464:
	;
	if v1442 != 0 {
		v1758 = v1100
		v1760 = v1442
		goto L314
	} else {
		goto L465
	}
L465:
	;
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v1446 = v440 + int32(12)
	v1448 = int32(-98)
	if v1444 == int32(0) {
		v1484 = v1448
		goto L467
	} else {
		goto L468
	}
L466:
	;
	if v1484 != 0 {
		v1758 = v1100
		v1760 = v1484
		goto L314
	} else {
		goto L472
	}
L467:
	;
	goto L466
L468:
	;
	if v1446 == int32(0) {
		v1484 = v1448
		goto L467
	} else {
		goto L469
	}
L469:
	;
	v1453 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1444)), 0, 2))))
	if v1453 == int32(0) {
		v1484 = v1448
		goto L467
	} else {
		goto L470
	}
L470:
	;
	v1458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1444+int32(8))), 0, 4)))
	if v1458&int32(1) == int32(0) {
		v1484 = v1448
		goto L467
	} else {
		goto L471
	}
L471:
	;
	v1463 = int32(2)
	v1467 = v1458*int32(3) ^ v1463
	v1468 = v1467 * v1458
	v1471 = int32(1)
	v1472 = v1471 - v1468
	v1473 = v1472 * v1472
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1446)), 0, 4))) = (v1463 - v1468) * v1467 * (v1473 | v1471) * (v1473*v1473 ^ int32(-1))
	v1484 = int32(0)
	goto L467
L472:
	;
	v1485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v1486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 12, 4)))
	v1488 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 0, 2))))
	if v1488 != 0 {
		goto L475
	} else {
		goto L476
	}
L473:
	;
	v1628 = v1582
	goto L458
L474:
	;
	v1582 = v1579
	goto L473
L475:
	;
	v1506 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 2))))
	if v1506 != 0 {
		goto L482
	} else {
		goto L483
	}
L476:
	;
	v1489 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 2060, 2))))
	if v1489 != 0 {
		goto L475
	} else {
		goto L477
	}
L477:
	;
	v1490 = int32(-170)
	if v1030 == int32(0) {
		v1579 = v1490
		goto L474
	} else {
		goto L478
	}
L478:
	;
	if v1030 == int32(0) {
		v1579 = v1490
		goto L474
	} else {
		goto L479
	}
L479:
	;
	v1495 = F_sp_copy(m, v1030, v1030)
	mBase = m.M
	if v1495 != 0 {
		v1579 = v1495
		goto L474
	} else {
		goto L480
	}
L480:
	;
	v1497 = v1030 + int32(2060)
	v1500 = F_sp_copy(m, v1497, v1497)
	mBase = m.M
	if v1500 != 0 {
		v1579 = v1500
		goto L474
	} else {
		goto L481
	}
L481:
	;
	v1502 = v1030 + int32(4120)
	v1505 = F_sp_copy(m, v1502, v1502)
	mBase = m.M
	v1582 = v1505
	goto L473
L482:
	;
	v1522 = F_sp_cmp(m, v1100, v1030)
	mBase = m.M
	if v1522 != 0 {
		goto L491
	} else {
		goto L492
	}
L483:
	;
	v1507 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 2060, 2))))
	if v1507 != 0 {
		goto L482
	} else {
		goto L484
	}
L484:
	;
	if v1030 == int32(0) {
		goto L485
	} else {
		goto L486
	}
L485:
	;
	v1582 = int32(-170)
	goto L473
L486:
	;
	goto L487
L487:
	;
	v1511 = F_sp_copy(m, v1100, v1030)
	mBase = m.M
	if v1511 != 0 {
		v1579 = v1511
		goto L474
	} else {
		goto L488
	}
L488:
	;
	v1512 = int32(2060)
	v1516 = F_sp_copy(m, v1100+v1512, v1030+v1512)
	mBase = m.M
	if v1516 != 0 {
		v1579 = v1516
		goto L474
	} else {
		goto L489
	}
L489:
	;
	v1517 = int32(4120)
	v1521 = F_sp_copy(m, v1100+v1517, v1030+v1517)
	mBase = m.M
	v1582 = v1521
	goto L473
L490:
	;
	v1579 = int32(0)
	goto L474
L491:
	;
	v1550 = F__ecc_projective_add_point(m, v1100, v1030, v1030, v1485, v1486)
	mBase = m.M
	if v1550 != 0 {
		v1579 = v1550
		goto L474
	} else {
		goto L501
	}
L492:
	;
	v1523 = int32(4120)
	v1527 = F_sp_cmp(m, v1100+v1523, v1030+v1523)
	mBase = m.M
	if v1527 != 0 {
		goto L491
	} else {
		goto L493
	}
L493:
	;
	v1528 = int32(2060)
	v1532 = F_sp_cmp(m, v1100+v1528, v1030+v1528)
	mBase = m.M
	if v1532 == int32(0) {
		goto L494
	} else {
		goto L495
	}
L494:
	;
	v1535 = F__ecc_projective_dbl_point(m, v1030, v1030, v1485, v1486)
	mBase = m.M
	v1582 = v1535
	goto L473
L495:
	;
	goto L496
L496:
	;
	v1537 = F_sp_set(m, v1030, int32(0))
	mBase = m.M
	if v1537 != 0 {
		v1579 = v1537
		goto L474
	} else {
		goto L497
	}
L497:
	;
	v1541 = F_sp_set(m, v1030+int32(2060), int32(0))
	mBase = m.M
	if v1541 != 0 {
		v1579 = v1541
		goto L474
	} else {
		goto L498
	}
L498:
	;
	v1545 = F_sp_set(m, v1030+int32(4120), int32(1))
	mBase = m.M
	v1579 = v1545
	goto L474
L501:
	;
	v1551 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 4120, 2))))
	if v1551 != 0 {
		goto L490
	} else {
		goto L502
	}
L502:
	;
	v1553 = v1030 + int32(4120)
	v1554 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 2))))
	if v1554 != 0 {
		goto L503
	} else {
		goto L504
	}
L503:
	;
	v1564 = F_sp_set(m, v1030, int32(0))
	mBase = m.M
	if v1564 != 0 {
		v1579 = v1564
		goto L474
	} else {
		goto L511
	}
L504:
	;
	v1555 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 2060, 2))))
	if v1555 != 0 {
		goto L503
	} else {
		goto L505
	}
L505:
	;
	v1556 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 4120, 2))))
	if v1556 == int32(0) {
		goto L506
	} else {
		goto L507
	}
L506:
	;
	v1559 = F_wc_ecc_copy_point(m, v1030, v1030)
	mBase = m.M
	if v1559 != 0 {
		v1579 = v1559
		goto L474
	} else {
		goto L509
	}
L507:
	;
	goto L508
L508:
	;
	v1562 = F__ecc_projective_dbl_point(m, v1030, v1030, v1485, v1486)
	mBase = m.M
	v1582 = v1562
	goto L473
L509:
	;
	v1560 = F_sp_mont_norm(m, v1553, v1485)
	mBase = m.M
	if v1560 != 0 {
		v1579 = v1560
		goto L474
	} else {
		goto L510
	}
L510:
	;
	v1561 = F__ecc_projective_dbl_point(m, v1030, v1030, v1485, v1486)
	mBase = m.M
	v1582 = v1561
	goto L473
L511:
	;
	v1568 = F_sp_set(m, v1030+int32(2060), int32(0))
	mBase = m.M
	if v1568 != 0 {
		v1579 = v1568
		goto L474
	} else {
		goto L512
	}
L512:
	;
	v1570 = F_sp_set(m, v1553, int32(1))
	mBase = m.M
	v1579 = v1570
	goto L474
L515:
	;
	if v1584 != 0 {
		v1758 = v1100
		v1760 = v1584
		goto L314
	} else {
		goto L516
	}
L516:
	;
	v1586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v1588 = v440 + int32(12)
	v1590 = int32(-98)
	if v1586 == int32(0) {
		v1626 = v1590
		goto L518
	} else {
		goto L519
	}
L517:
	;
	v1628 = v1626
	goto L458
L518:
	;
	goto L517
L519:
	;
	if v1588 == int32(0) {
		v1626 = v1590
		goto L518
	} else {
		goto L520
	}
L520:
	;
	v1595 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1586)), 0, 2))))
	if v1595 == int32(0) {
		v1626 = v1590
		goto L518
	} else {
		goto L521
	}
L521:
	;
	v1600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1586+int32(8))), 0, 4)))
	if v1600&int32(1) == int32(0) {
		v1626 = v1590
		goto L518
	} else {
		goto L522
	}
L522:
	;
	v1605 = int32(2)
	v1609 = v1600*int32(3) ^ v1605
	v1610 = v1609 * v1600
	v1613 = int32(1)
	v1614 = v1613 - v1610
	v1615 = v1614 * v1614
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588)), 0, 4))) = (v1605 - v1610) * v1609 * (v1615 | v1613) * (v1615*v1615 ^ int32(-1))
	v1626 = int32(0)
	goto L518
L523:
	;
	v1629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v1630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 12, 4)))
	v1632 = F_ecc_map_ex(m, v1030, v1629, v1630, int32(0))
	mBase = m.M
	v1633 = m.ExcPending
	if v1633 != 0 {
		goto L161
	} else {
		goto L524
	}
L524:
	;
	if v1632 != 0 {
		v1758 = v1100
		v1760 = v1632
		goto L314
	} else {
		goto L525
	}
L525:
	;
	v1634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	v1637 = int32(-98)
	if v1030 == int32(0) {
		v1662 = v1637
		goto L527
	} else {
		goto L528
	}
L526:
	;
	if v1666 != 0 {
		v1758 = v1100
		v1760 = v1666
		goto L314
	} else {
		goto L540
	}
L527:
	;
	v1666 = v1662
	goto L526
L528:
	;
	if v1634 == int32(0) {
		v1662 = v1637
		goto L527
	} else {
		goto L529
	}
L529:
	;
	if v511 == int32(0) {
		v1662 = v1637
		goto L527
	} else {
		goto L530
	}
L530:
	;
	v1644 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 2))))
	if v1634 == v511 {
		goto L531
	} else {
		goto L532
	}
L531:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1644) {
		v1662 = v1637
		goto L527
	} else {
		goto L539
	}
L532:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1644) {
		goto L531
	} else {
		goto L533
	}
L533:
	;
	v1649 = F_sp_div_2(m, v1030, v1634, int32(0), v511)
	mBase = m.M
	if v1649 != 0 {
		v1662 = v1649
		goto L527
	} else {
		goto L534
	}
L534:
	;
	v1650 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 2))))
	if v1650 == int32(0) {
		goto L535
	} else {
		goto L536
	}
L535:
	;
	v1666 = int32(0)
	goto L526
L536:
	;
	goto L537
L537:
	;
	v1655 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 1))))
	v1656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1634)), 4, 1))))
	if v1655 == v1656 {
		v1662 = int32(0)
		goto L527
	} else {
		goto L538
	}
L538:
	;
	v1658 = F_sp_add(m, v511, v1634, v511)
	mBase = m.M
	v1666 = v1658
	goto L526
L539:
	;
	v1661 = F__sp_mod(m, v1030, v1634, v511)
	mBase = m.M
	v1662 = v1661
	goto L527
L540:
	;
	v1667 = int32(0)
	if v511 == l0 {
		goto L542
	} else {
		goto L543
	}
L541:
	;
	if v1755 != 0 {
		v1758 = v1100
		v1760 = v1667
		goto L314
	} else {
		goto L567
	}
L542:
	;
	v1755 = int32(0)
	goto L541
L543:
	;
	goto L544
L544:
	;
	v1675 = int32(-1)
	if v511 == int32(0) {
		v1744 = v1675
		goto L545
	} else {
		goto L546
	}
L545:
	;
	v1755 = v1744
	goto L541
L546:
	;
	if l0 == int32(0) {
		goto L547
	} else {
		goto L548
	}
L547:
	;
	v1755 = int32(1)
	goto L541
L548:
	;
	goto L549
L549:
	;
	v1681 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 1))))
	v1682 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if base.Ui32(v1682) < base.Ui32(v1681) {
		v1744 = v1675
		goto L545
	} else {
		goto L550
	}
L550:
	;
	v1684 = int32(1)
	if base.Ui32(v1681) < base.Ui32(v1682) {
		v1744 = v1684
		goto L545
	} else {
		goto L551
	}
L551:
	;
	v1686 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 2))))
	v1687 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if base.Ui32(v1687) < base.Ui32(v1686) {
		v1732 = v1684
		goto L552
	} else {
		goto L553
	}
L552:
	;
	if v1681 == int32(1) {
		goto L564
	} else {
		goto L565
	}
L553:
	;
	if base.Ui32(v1686) < base.Ui32(v1687) {
		goto L554
	} else {
		goto L555
	}
L554:
	;
	v1732 = int32(-1)
	goto L552
L555:
	;
	v1690 = int32(0)
	if v1686 == v1690 {
		v1732 = v1690
		goto L552
	} else {
		goto L556
	}
L556:
	;
	v1698 = v1686<<(uint(int32(2))%32) + int32(4)
	v1701 = v511 + v1698
	v1702 = l0 + v1698
	v1707 = v1686 + int32(1)
	goto L557
L557:
	;
	v1708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701)), 0, 4)))
	v1709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 0, 4)))
	if base.Ui32(v1709) < base.Ui32(v1708) {
		goto L559
	} else {
		goto L560
	}
L558:
	;
	v1732 = v1690
	goto L552
L559:
	;
	v1732 = int32(1)
	goto L552
L560:
	;
	goto L561
L561:
	;
	if base.Ui32(v1708) < base.Ui32(v1709) {
		goto L554
	} else {
		goto L562
	}
L562:
	;
	v1713 = int32(4)
	v1718 = v1707 - int32(1)
	if int32(2) <= v1718 {
		v1701 = v1701 - v1713
		v1702 = v1702 - v1713
		v1707 = v1718
		goto L557
	} else {
		goto L563
	}
L563:
	;
	goto L558
L564:
	;
	v1740 = int32(0) - v1732
	goto L566
L565:
	;
	v1740 = v1732
	goto L566
L566:
	;
	v1744 = v1740
	goto L545
L567:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1)
	v1758 = v1100
	v1760 = v1667
	goto L314
L568:
	;
	if v1041 != 0 {
		goto L576
	} else {
		goto L577
	}
L569:
	;
	v1764 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 2))))
	if v1764 == int32(0) {
		goto L572
	} else {
		goto L573
	}
L570:
	;
	goto L571
L571:
	;
	goto L568
L572:
	;
	v1776 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 2))) = uint16(v1776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 8, 4))) = v1776
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 4, 1))) = uint8(v1776)
	goto L571
L573:
	;
	v1768 = v1764 << (uint(int32(2)) % 32)
	if v1768 == int32(0) {
		goto L572
	} else {
		goto L574
	}
L574:
	;
	base.MemoryFill(m, v1030+int32(8), int32(0), v1768)
	goto L572
L575:
	;
	if v1043 != 0 {
		goto L583
	} else {
		goto L584
	}
L576:
	;
	v1784 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 0, 2))))
	if v1784 == int32(0) {
		goto L579
	} else {
		goto L580
	}
L577:
	;
	goto L578
L578:
	;
	goto L575
L579:
	;
	v1796 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 0, 2))) = uint16(v1796)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 8, 4))) = v1796
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1041)), 4, 1))) = uint8(v1796)
	goto L578
L580:
	;
	v1788 = v1784 << (uint(int32(2)) % 32)
	if v1788 == int32(0) {
		goto L579
	} else {
		goto L581
	}
L581:
	;
	base.MemoryFill(m, v1030+int32(2068), int32(0), v1788)
	goto L579
L582:
	;
	v1823 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 6180, 1))))
	if v1823&int32(1) != 0 {
		goto L589
	} else {
		goto L590
	}
L583:
	;
	v1804 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 0, 2))))
	if v1804 == int32(0) {
		goto L586
	} else {
		goto L587
	}
L584:
	;
	goto L585
L585:
	;
	goto L582
L586:
	;
	v1816 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 0, 2))) = uint16(v1816)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 8, 4))) = v1816
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 4, 1))) = uint8(v1816)
	goto L585
L587:
	;
	v1808 = v1804 << (uint(int32(2)) % 32)
	if v1808 == int32(0) {
		goto L586
	} else {
		goto L588
	}
L588:
	;
	base.MemoryFill(m, v1030+int32(4128), int32(0), v1808)
	goto L586
L589:
	;
	F_wolfSSL_Free(m, v1030)
	mBase = m.M
	v1827 = m.ExcPending
	if v1827 != 0 {
		goto L161
	} else {
		goto L592
	}
L590:
	;
	goto L591
L591:
	;
	if v1758 == int32(0) {
		v1911 = v1760
		goto L268
	} else {
		goto L593
	}
L592:
	;
	goto L591
L593:
	;
	if v1758 != 0 {
		goto L595
	} else {
		goto L596
	}
L594:
	;
	v1851 = v1758 + int32(2060)
	if v1851 != 0 {
		goto L602
	} else {
		goto L603
	}
L595:
	;
	v1831 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 0, 2))))
	if v1831 == int32(0) {
		goto L598
	} else {
		goto L599
	}
L596:
	;
	goto L597
L597:
	;
	goto L594
L598:
	;
	v1843 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 0, 2))) = uint16(v1843)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 8, 4))) = v1843
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 4, 1))) = uint8(v1843)
	goto L597
L599:
	;
	v1835 = v1831 << (uint(int32(2)) % 32)
	if v1835 == int32(0) {
		goto L598
	} else {
		goto L600
	}
L600:
	;
	base.MemoryFill(m, v1758+int32(8), int32(0), v1835)
	goto L598
L601:
	;
	v1873 = v1758 + int32(4120)
	if v1873 != 0 {
		goto L609
	} else {
		goto L610
	}
L602:
	;
	v1853 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1851)), 0, 2))))
	if v1853 == int32(0) {
		goto L605
	} else {
		goto L606
	}
L603:
	;
	goto L604
L604:
	;
	goto L601
L605:
	;
	v1865 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1851)), 0, 2))) = uint16(v1865)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1851)), 8, 4))) = v1865
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1851)), 4, 1))) = uint8(v1865)
	goto L604
L606:
	;
	v1857 = v1853 << (uint(int32(2)) % 32)
	if v1857 == int32(0) {
		goto L605
	} else {
		goto L607
	}
L607:
	;
	base.MemoryFill(m, v1758+int32(2068), int32(0), v1857)
	goto L605
L608:
	;
	v1894 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1758)), 6180, 1))))
	if v1894&int32(1) == int32(0) {
		v1911 = v1760
		goto L268
	} else {
		goto L615
	}
L609:
	;
	v1875 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1873)), 0, 2))))
	if v1875 == int32(0) {
		goto L612
	} else {
		goto L613
	}
L610:
	;
	goto L611
L611:
	;
	goto L608
L612:
	;
	v1887 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1873)), 0, 2))) = uint16(v1887)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1873)), 8, 4))) = v1887
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1873)), 4, 1))) = uint8(v1887)
	goto L611
L613:
	;
	v1879 = v1875 << (uint(int32(2)) % 32)
	if v1879 == int32(0) {
		goto L612
	} else {
		goto L614
	}
L614:
	;
	base.MemoryFill(m, v1758+int32(4128), int32(0), v1879)
	goto L612
L615:
	;
	goto L290
L616:
	;
	v1911 = v1760
	goto L268
L617:
	;
	if v511 != 0 {
		goto L625
	} else {
		goto L626
	}
L618:
	;
	v1916 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))))
	if v1916 == int32(0) {
		goto L621
	} else {
		goto L622
	}
L619:
	;
	goto L620
L620:
	;
	goto L617
L621:
	;
	v1928 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 2))) = uint16(v1928)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 8, 4))) = v1928
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 4, 1))) = uint8(v1928)
	goto L620
L622:
	;
	v1920 = v1916 << (uint(int32(2)) % 32)
	if v1920 == int32(0) {
		goto L621
	} else {
		goto L623
	}
L623:
	;
	base.MemoryFill(m, v510+int32(8), int32(0), v1920)
	goto L621
L624:
	;
	v1959 = v1911
	goto L185
L625:
	;
	v1936 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 2))))
	if v1936 == int32(0) {
		goto L628
	} else {
		goto L629
	}
L626:
	;
	goto L627
L627:
	;
	goto L624
L628:
	;
	v1948 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 2))) = uint16(v1948)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 8, 4))) = v1948
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 1))) = uint8(v1948)
	goto L627
L629:
	;
	v1940 = v1936 << (uint(int32(2)) % 32)
	if v1940 == int32(0) {
		goto L628
	} else {
		goto L630
	}
L630:
	;
	base.MemoryFill(m, v511+int32(8), int32(0), v1940)
	goto L628
L631:
	;
	v2054 = v1972
	goto L1
L632:
	;
	v1979 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 1))))
	if v1979&int32(1) != 0 {
		goto L635
	} else {
		goto L636
	}
L633:
	;
	goto L634
L634:
	;
	goto L631
L635:
	;
	v1982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v1982 != 0 {
		goto L638
	} else {
		goto L639
	}
L636:
	;
	v1989 = v1979
	goto L637
L637:
	;
	if v1989&int32(2) != 0 {
		goto L641
	} else {
		goto L642
	}
L638:
	;
	F_sp_clear(m, v1982)
	mBase = m.M
	v1984 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 1))))
	v1985 = v1984
	goto L640
L639:
	;
	v1985 = v1979
	goto L640
L640:
	;
	v1987 = v1985 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 1))) = uint8(v1987)
	v1989 = v1987
	goto L637
L641:
	;
	v1993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v1993 != 0 {
		goto L644
	} else {
		goto L645
	}
L642:
	;
	v2000 = v1989
	goto L643
L643:
	;
	if v2000&int32(4) != 0 {
		goto L647
	} else {
		goto L648
	}
L644:
	;
	F_sp_clear(m, v1993)
	mBase = m.M
	v1995 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 1))))
	v1996 = v1995
	goto L646
L645:
	;
	v1996 = v1989
	goto L646
L646:
	;
	v1998 = v1996 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 1))) = uint8(v1998)
	v2000 = v1998
	goto L643
L647:
	;
	v2004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v2004 != 0 {
		goto L650
	} else {
		goto L651
	}
L648:
	;
	v2011 = v2000
	goto L649
L649:
	;
	if v2011&int32(8) != 0 {
		goto L653
	} else {
		goto L654
	}
L650:
	;
	F_sp_clear(m, v2004)
	mBase = m.M
	v2006 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 1))))
	v2007 = v2006
	goto L652
L651:
	;
	v2007 = v2000
	goto L652
L652:
	;
	v2009 = v2007 & int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 1))) = uint8(v2009)
	v2011 = v2009
	goto L649
L653:
	;
	v2015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	if v2015 != 0 {
		goto L656
	} else {
		goto L657
	}
L654:
	;
	v2022 = v2011
	goto L655
L655:
	;
	if v2022&int32(16) != 0 {
		goto L659
	} else {
		goto L660
	}
L656:
	;
	F_sp_clear(m, v2015)
	mBase = m.M
	v2017 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 1))))
	v2018 = v2017
	goto L658
L657:
	;
	v2018 = v2011
	goto L658
L658:
	;
	v2020 = v2018 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 1))) = uint8(v2020)
	v2022 = v2020
	goto L655
L659:
	;
	v2026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	if v2026 != 0 {
		goto L662
	} else {
		goto L663
	}
L660:
	;
	v2033 = v2022
	goto L661
L661:
	;
	if v2033&int32(32) == int32(0) {
		goto L665
	} else {
		goto L666
	}
L662:
	;
	F_sp_clear(m, v2026)
	mBase = m.M
	v2028 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 1))))
	v2029 = v2028
	goto L664
L663:
	;
	v2029 = v2022
	goto L664
L664:
	;
	v2031 = v2029 & int32(239)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 1))) = uint8(v2031)
	v2033 = v2031
	goto L661
L665:
	;
	v2044 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 1))) = uint8(v2044)
	goto L634
L666:
	;
	v2039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	if v2039 == int32(0) {
		goto L665
	} else {
		goto L667
	}
L667:
	;
	F_sp_clear(m, v2039)
	mBase = m.M
	goto L665
}

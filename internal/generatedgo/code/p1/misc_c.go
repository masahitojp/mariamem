package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_CompleteServerHello(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int64
	_ = v112
	var v113 int64
	_ = v113
	var v117 int64
	_ = v117
	var v120 int64
	_ = v120
	var v123 int64
	_ = v123
	var v124 int64
	_ = v124
	var v128 int64
	_ = v128
	var v131 int64
	_ = v131
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v202, v202__h uint64
	_, _ = v202, v202__h
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234, v234__h uint64
	_, _ = v234, v234__h
	var v238, v238__h uint64
	_, _ = v238, v238__h
	var v242, v242__h uint64
	_, _ = v242, v242__h
	var v246, v246__h uint64
	_, _ = v246, v246__h
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v345 int32
	_ = v345
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v6&int32(32768) == int32(0) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 83, 1))))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
		if l0 == int32(0) {
			v21 = int32(0)
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
			v21 = v20
		}
		if v21&int32(536870912) != 0 {
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
			v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
			if v72 != int32(3) {
				v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
				v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
				v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
				v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
				mBase = m.M
				if v316 != 0 {
				} else {
					v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
					if v317 != int32(3) {
					} else {
						v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
						if v320 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
							v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
							if v320 == int32(1) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
								if base.Ui32(v320) < base.Ui32(int32(4)) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
								}
							}
						}
					}
				}
				v345 = v316
				return v345
			} else {
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
				if v75 != int32(3) {
					v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
					v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
					v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
					v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
					mBase = m.M
					if v316 != 0 {
					} else {
						v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
						if v317 != int32(3) {
						} else {
							v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
							if v320 == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
								v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
								if v320 == int32(1) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
									if base.Ui32(v320) < base.Ui32(int32(4)) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
									}
								}
							}
						}
					}
					v345 = v316
					return v345
				} else {
					if l0 == int32(0) {
						v82 = int32(0)
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
						v82 = v81
					}
					if v82&int32(134217728) != 0 {
						v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
						v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
						v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
						v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
						mBase = m.M
						if v316 != 0 {
						} else {
							v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
							if v317 != int32(3) {
							} else {
								v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
								if v320 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
									v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
									if v320 == int32(1) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
										if base.Ui32(v320) < base.Ui32(int32(4)) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
										}
									}
								}
							}
						}
						v345 = v316
						return v345
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4)))
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(79))), 0, 4)))
						if v85^int32(1314344772)|(v90^int32(1146242894)) != 0 {
							v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
							v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
							v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
							v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
							mBase = m.M
							if v316 != 0 {
							} else {
								v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
								if v317 != int32(3) {
								} else {
									v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
									if v320 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
										v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
										if v320 == int32(1) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
											if base.Ui32(v320) < base.Ui32(int32(4)) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
											}
										}
									}
								}
							}
							v345 = v316
							return v345
						} else {
							if v12 != 0 {
								v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
								v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
								v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
								v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
								mBase = m.M
								if v316 != 0 {
								} else {
									v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
									if v317 != int32(3) {
									} else {
										v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
										if v320 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
											v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
											if v320 == int32(1) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
												if base.Ui32(v320) < base.Ui32(int32(4)) {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
												}
											}
										}
									}
								}
								v345 = v316
								return v345
							} else {
								v96 = F_SendAlert(m, l0, int32(2), int32(47))
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
									return int32(0)
								} else {
									return int32(-326)
								}
							}
						}
					}
				}
			}
		} else {
			if v16&int32(255) != int32(3) {
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
				v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
				if v72 != int32(3) {
					v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
					v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
					v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
					v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
					mBase = m.M
					if v316 != 0 {
					} else {
						v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
						if v317 != int32(3) {
						} else {
							v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
							if v320 == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
								v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
								if v320 == int32(1) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
									if base.Ui32(v320) < base.Ui32(int32(4)) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
									}
								}
							}
						}
					}
					v345 = v316
					return v345
				} else {
					v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
					if v75 != int32(3) {
						v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
						v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
						v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
						v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
						mBase = m.M
						if v316 != 0 {
						} else {
							v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
							if v317 != int32(3) {
							} else {
								v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
								if v320 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
									v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
									if v320 == int32(1) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
										if base.Ui32(v320) < base.Ui32(int32(4)) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
										}
									}
								}
							}
						}
						v345 = v316
						return v345
					} else {
						if l0 == int32(0) {
							v82 = int32(0)
						} else {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
							v82 = v81
						}
						if v82&int32(134217728) != 0 {
							v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
							v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
							v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
							v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
							mBase = m.M
							if v316 != 0 {
							} else {
								v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
								if v317 != int32(3) {
								} else {
									v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
									if v320 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
										v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
										if v320 == int32(1) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
											if base.Ui32(v320) < base.Ui32(int32(4)) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
											}
										}
									}
								}
							}
							v345 = v316
							return v345
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(79))), 0, 4)))
							if v85^int32(1314344772)|(v90^int32(1146242894)) != 0 {
								v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
								v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
								v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
								v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
								mBase = m.M
								if v316 != 0 {
								} else {
									v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
									if v317 != int32(3) {
									} else {
										v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
										if v320 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
											v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
											if v320 == int32(1) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
												if base.Ui32(v320) < base.Ui32(int32(4)) {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
												}
											}
										}
									}
								}
								v345 = v316
								return v345
							} else {
								if v12 != 0 {
									v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
									v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
									v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
									v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
									mBase = m.M
									if v316 != 0 {
									} else {
										v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
										if v317 != int32(3) {
										} else {
											v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
											if v320 == int32(0) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
												v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
												if v320 == int32(1) {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
													if base.Ui32(v320) < base.Ui32(int32(4)) {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
													}
												}
											}
										}
									}
									v345 = v316
									return v345
								} else {
									v96 = F_SendAlert(m, l0, int32(2), int32(47))
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										return int32(0)
									} else {
										return int32(-326)
									}
								}
							}
						}
					}
				}
			} else {
				if base.Ui32(v15&int32(255)) < base.Ui32(int32(4)) {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
					v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
					if v72 != int32(3) {
						v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
						v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
						v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
						v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
						mBase = m.M
						if v316 != 0 {
						} else {
							v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
							if v317 != int32(3) {
							} else {
								v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
								if v320 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
									v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
									if v320 == int32(1) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
										if base.Ui32(v320) < base.Ui32(int32(4)) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
										}
									}
								}
							}
						}
						v345 = v316
						return v345
					} else {
						v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
						if v75 != int32(3) {
							v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
							v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
							v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
							v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
							mBase = m.M
							if v316 != 0 {
							} else {
								v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
								if v317 != int32(3) {
								} else {
									v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
									if v320 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
										v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
										if v320 == int32(1) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
											if base.Ui32(v320) < base.Ui32(int32(4)) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
											}
										}
									}
								}
							}
							v345 = v316
							return v345
						} else {
							if l0 == int32(0) {
								v82 = int32(0)
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
								v82 = v81
							}
							if v82&int32(134217728) != 0 {
								v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
								v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
								v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
								v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
								mBase = m.M
								if v316 != 0 {
								} else {
									v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
									if v317 != int32(3) {
									} else {
										v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
										if v320 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
											v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
											if v320 == int32(1) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
												if base.Ui32(v320) < base.Ui32(int32(4)) {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
												}
											}
										}
									}
								}
								v345 = v316
								return v345
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4)))
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(79))), 0, 4)))
								if v85^int32(1314344772)|(v90^int32(1146242894)) != 0 {
									v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
									v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
									v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
									v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
									mBase = m.M
									if v316 != 0 {
									} else {
										v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
										if v317 != int32(3) {
										} else {
											v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
											if v320 == int32(0) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
												v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
												if v320 == int32(1) {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
													if base.Ui32(v320) < base.Ui32(int32(4)) {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
													}
												}
											}
										}
									}
									v345 = v316
									return v345
								} else {
									if v12 != 0 {
										v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
										v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
										v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
										v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
										mBase = m.M
										if v316 != 0 {
										} else {
											v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
											if v317 != int32(3) {
											} else {
												v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
												if v320 == int32(0) {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
													v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
													if v320 == int32(1) {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
														if base.Ui32(v320) < base.Ui32(int32(4)) {
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
														}
													}
												}
											}
										}
										v345 = v316
										return v345
									} else {
										v96 = F_SendAlert(m, l0, int32(2), int32(47))
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int32(0)
										} else {
											return int32(-326)
										}
									}
								}
							}
						}
					}
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(79))), 0, 4)))
					if v32^int32(1314344772)|(v37^int32(1146242894)) != 0 {
						v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
						v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
						v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
						v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
						mBase = m.M
						if v316 != 0 {
						} else {
							v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
							if v317 != int32(3) {
							} else {
								v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
								if v320 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
									v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
									if v320 == int32(1) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
										if base.Ui32(v320) < base.Ui32(int32(4)) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
										}
									}
								}
							}
						}
						v345 = v316
						return v345
					} else {
						if base.Ui32(int32(1)) < base.Ui32(v12) {
							v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
							v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
							v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
							v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
							mBase = m.M
							if v316 != 0 {
							} else {
								v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
								if v317 != int32(3) {
								} else {
									v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
									if v320 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
										v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
										if v320 == int32(1) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
											if base.Ui32(v320) < base.Ui32(int32(4)) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
											}
										}
									}
								}
							}
							v345 = v316
							return v345
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
							if v43 == int32(0) {
								v66 = F_SendAlert_ex(m, l0, int32(2), int32(47))
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									return int32(-326)
								}
							} else {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
								v49 = F_SendAlert_ex(m, l0, v43, v46)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									if v49 == int32(0) {
										v66 = F_SendAlert_ex(m, l0, int32(2), int32(47))
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											return int32(0)
										} else {
											return int32(-326)
										}
									} else {
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
										if v56 == int32(2) {
											v345 = int32(-326)
											return v345
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934639)
											return int32(-326)
										}
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		if v6&int32(262144) == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v6 & int32(-32769)
			v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
			v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
			v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
			v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
			mBase = m.M
			if v316 != 0 {
			} else {
				v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				if v317 != int32(3) {
				} else {
					v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
					if v320 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
						v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
						if v320 == int32(1) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
							if base.Ui32(v320) < base.Ui32(int32(4)) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
							}
						}
					}
				}
			}
			v345 = v316
			return v345
		} else {
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 116, 1))))
			if v105 != int32(32) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v6 & int32(-32769)
				v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
				v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
				v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
				v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
				mBase = m.M
				if v316 != 0 {
				} else {
					v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
					if v317 != int32(3) {
					} else {
						v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
						if v320 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
							v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
							if v320 == int32(1) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
								if base.Ui32(v320) < base.Ui32(int32(4)) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
								}
							}
						}
					}
				}
				v345 = v316
				return v345
			} else {
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
				v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 100, 1))))
				if v109 != int32(32) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v6 & int32(-32769)
					v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
					v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
					v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
					v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
					mBase = m.M
					if v316 != 0 {
					} else {
						v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
						if v317 != int32(3) {
						} else {
							v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
							if v320 == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
								v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
								if v320 == int32(1) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
									if base.Ui32(v320) < base.Ui32(int32(4)) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
									}
								}
							}
						}
					}
					v345 = v316
					return v345
				} else {
					v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 84, 8)))
					v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 68, 8)))
					v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(100))), 0, 8)))
					v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(84))), 0, 8)))
					v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 92, 8)))
					v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 76, 8)))
					v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(108))), 0, 8)))
					v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(92))), 0, 8)))
					if v112^v113|(v117^v120)|(v123^v124|(v128^v131)) != int64(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v6 & int32(-32769)
						v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
						v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
						v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
						v316 = F_GetCipherSpec(m, v307&int32(3), v310, v311, l0+int32(498), l0+int32(800))
						mBase = m.M
						if v316 != 0 {
						} else {
							v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
							if v317 != int32(3) {
							} else {
								v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
								if v320 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
									v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(524288)
									if v320 == int32(1) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(1572864)
										if base.Ui32(v320) < base.Ui32(int32(4)) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v325 | int32(3670016)
										}
									}
								}
							}
						}
						v345 = v316
						return v345
					} else {
						v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
						v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
						v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
						v149 = F_GetCipherSpec(m, v140&int32(3), v143, v144, l0+int32(498), l0+int32(800))
						mBase = m.M
						if v149 != 0 {
						} else {
							v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
							if v150 != int32(3) {
							} else {
								v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
								if v153 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v158 | int32(524288)
									if v153 == int32(1) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v158 | int32(1572864)
										if base.Ui32(v153) < base.Ui32(int32(4)) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v158 | int32(3670016)
										}
									}
								}
							}
						}
						if v149 != 0 {
							return int32(-500)
						} else {
							v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
							v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 4)))
							if int32(2) <= v177 {
								v180 = F_wolfSSL_SESSION_dup(m, v176)
								mBase = m.M
								v181 = m.ExcPending
								if v181 != 0 {
									return int32(0)
								} else {
									if v180 == int32(0) {
										return int32(-303)
									} else {
										v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
										F_wolfSSL_FreeSession(m, v186, v187)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4))) = v180
											v191 = v180
											v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v194, v194__h, v198, v198__h, v202, v202__h = base.Simd_p_fx214(m, v191, v192)
											v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
											if v206&int32(524288) != 0 {
												v209 = int32(0)
												v218 = m.G0
												v220 = v218 - int32(288)
												m.G0 = v220
												v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
												v223 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
												v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
												v226 = int32(224)
												base.MemoryFill(m, v220, v209, v226)
												v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												v229 = F_IsAtLeastTLSv1_2(m, l0)
												mBase = m.M
												v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
												v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
												v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
												v234, v234__h, v238, v238__h, v242, v242__h, v246, v246__h = base.Simd_p_fx215(m, v228, v220, v226)
												v261 = F_wc_PRF_TLS(m, v220, (v222+(v223+v224))<<(uint(int32(1))%32), v228+int32(165), int32(48), int32(15921696), int32(13), v220+v226, int32(64), v229, v232, v231, v230)
												mBase = m.M
												if v261 == v209 {
													v265 = F_StoreKeys(m, l0, v220, int32(3))
													mBase = m.M
													v266 = v265
												} else {
													v266 = v261
												}
												v267 = base.AtomicFence(m)
												base.MemoryFill(m, v220, int32(0), int32(224))
												v271 = base.AtomicFence(m)
												m.G0 = v220 + int32(288)
												v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
												v276 = v266
												v277 = v275
											} else {
												v276 = int32(-1)
												v277 = v206
											}
											if v277&int32(524288) == int32(0) {
												v282 = F_DeriveKeys(m, l0)
												mBase = m.M
												v283 = v282
											} else {
												v283 = v276
											}
											v284 = int32(8)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v284)
											v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
											if v283 != 0 {
												v291 = int32(0)
											} else {
												v291 = int32(2097152)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v286&int32(-2097153) | v291
											return v283
										}
									}
								}
							} else {
								v191 = v176
								v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v194, v194__h, v198, v198__h, v202, v202__h = base.Simd_p_fx214(m, v191, v192)
								v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								if v206&int32(524288) != 0 {
									v209 = int32(0)
									v218 = m.G0
									v220 = v218 - int32(288)
									m.G0 = v220
									v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
									v223 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
									v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
									v226 = int32(224)
									base.MemoryFill(m, v220, v209, v226)
									v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v229 = F_IsAtLeastTLSv1_2(m, l0)
									mBase = m.M
									v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
									v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
									v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
									v234, v234__h, v238, v238__h, v242, v242__h, v246, v246__h = base.Simd_p_fx215(m, v228, v220, v226)
									v261 = F_wc_PRF_TLS(m, v220, (v222+(v223+v224))<<(uint(int32(1))%32), v228+int32(165), int32(48), int32(15921696), int32(13), v220+v226, int32(64), v229, v232, v231, v230)
									mBase = m.M
									if v261 == v209 {
										v265 = F_StoreKeys(m, l0, v220, int32(3))
										mBase = m.M
										v266 = v265
									} else {
										v266 = v261
									}
									v267 = base.AtomicFence(m)
									base.MemoryFill(m, v220, int32(0), int32(224))
									v271 = base.AtomicFence(m)
									m.G0 = v220 + int32(288)
									v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									v276 = v266
									v277 = v275
								} else {
									v276 = int32(-1)
									v277 = v206
								}
								if v277&int32(524288) == int32(0) {
									v282 = F_DeriveKeys(m, l0)
									mBase = m.M
									v283 = v282
								} else {
									v283 = v276
								}
								v284 = int32(8)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v284)
								v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
								if v283 != 0 {
									v291 = int32(0)
								} else {
									v291 = int32(2097152)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v286&int32(-2097153) | v291
								return v283
							}
						}
					}
				}
			}
		}
	}
}
func F_CopyDecodedName(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v6 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l2 == int32(1) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	F_wolfSSL_Free(m, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l0 + int32(12)
	goto L3
L7:
	;
	return
L8:
	;
	goto L6
L9:
	;
	v20 = int32(477)
	goto L11
L10:
	;
	v20 = int32(117)
	goto L11
L11:
	;
	v21 = l1 + v20
	v22 = int32(360)
	if (v15^v21)&int32(3) != 0 {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v199 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 359, 1))) = uint8(v199)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v202 = F_strlen(m, v201)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v202 + int32(1)
	return
L13:
	;
	if v189 != 0 {
		goto L58
	} else {
		goto L59
	}
L14:
	;
	v189 = int32(0)
	v191 = v182
	goto L13
L15:
	;
	v163 = v155
	v164 = v156
	v165 = v157
	goto L52
L16:
	;
	if v145 == int32(0) {
		v182 = v146
		goto L14
	} else {
		goto L51
	}
L17:
	;
	v145 = v22
	v146 = v15
	v147 = v21
	goto L16
L18:
	;
	goto L19
L19:
	;
	if v21&int32(3) == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v109 == int32(0) {
		v182 = v107
		goto L14
	} else {
		goto L42
	}
L21:
	;
	v106 = v22
	v107 = v15
	v108 = v21
	v109 = int32(1)
	goto L20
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
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v39)
	if v39 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v189 = v22
	v191 = v15
	goto L13
L28:
	;
	goto L29
L29:
	;
	v43 = int32(1)
	v44 = v15 + v43
	v46 = int32(359)
	v50 = v21 + v43
	if v50&int32(3) == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v106 = v46
	v107 = v44
	v108 = v50
	v109 = int32(1)
	goto L20
L31:
	;
	goto L32
L32:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v57)
	if v57 == int32(0) {
		v189 = v46
		v191 = v44
		goto L13
	} else {
		goto L33
	}
L33:
	;
	v61 = int32(2)
	v62 = v15 + v61
	v64 = int32(358)
	v68 = v21 + v61
	if v68&int32(3) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v106 = v64
	v107 = v62
	v108 = v68
	v109 = int32(1)
	goto L20
L35:
	;
	goto L36
L36:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v75)
	if v75 == int32(0) {
		v189 = v64
		v191 = v62
		goto L13
	} else {
		goto L37
	}
L37:
	;
	v79 = int32(3)
	v80 = v15 + v79
	v82 = int32(357)
	v86 = v21 + v79
	if v86&v79 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v106 = v82
	v107 = v80
	v108 = v86
	v109 = int32(1)
	goto L20
L39:
	;
	goto L40
L40:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))) = uint8(v93)
	if v93 == int32(0) {
		v189 = v82
		v191 = v80
		goto L13
	} else {
		goto L41
	}
L41:
	;
	v97 = int32(4)
	v106 = int32(356)
	v107 = v15 + v97
	v108 = v21 + v97
	v109 = int32(1)
	goto L20
L42:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	if v113 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v189 = v106
	v191 = v107
	goto L13
L44:
	;
	goto L45
L45:
	;
	if base.Ui32(v106) < base.Ui32(int32(4)) {
		v145 = v106
		v146 = v107
		v147 = v108
		goto L16
	} else {
		goto L46
	}
L46:
	;
	v120 = v106
	v121 = v107
	v122 = v108
	goto L47
L47:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v130 = int32(-2139062144)
	if (int32(16843008)-v127|v127)&v130 != v130 {
		v155 = v120
		v156 = v121
		v157 = v122
		goto L15
	} else {
		goto L49
	}
L48:
	;
	v145 = v140
	v146 = v136
	v147 = v138
	goto L16
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v127
	v135 = int32(4)
	v136 = v121 + v135
	v138 = v122 + v135
	v140 = v120 - v135
	if base.Ui32(int32(3)) < base.Ui32(v140) {
		v120 = v140
		v121 = v136
		v122 = v138
		goto L47
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	v155 = v145
	v156 = v146
	v157 = v147
	goto L15
L52:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v169)
	if v169 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v182 = v174
	goto L14
L54:
	;
	v189 = v163
	v191 = v164
	goto L13
L55:
	;
	goto L56
L56:
	;
	v173 = int32(1)
	v174 = v164 + v173
	v178 = v163 - v173
	if v178 != 0 {
		v163 = v178
		v164 = v174
		v165 = v165 + v173
		goto L52
	} else {
		goto L57
	}
L57:
	;
	goto L53
L58:
	;
	base.MemoryFill(m, v191, int32(0), v189)
	goto L60
L59:
	;
	goto L60
L60:
	;
	goto L12
}
func F_CopyDecodedToX509(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v319 int32
	_ = v319
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v437, v437__h uint64
	_, _ = v437, v437__h
	var v441, v441__h uint64
	_, _ = v441, v441__h
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v677 int32
	_ = v677
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v699 int32
	_ = v699
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v773 int32
	_ = v773
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v793 int32
	_ = v793
	var v798 int32
	_ = v798
	var v802 int32
	_ = v802
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v824 int32
	_ = v824
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v832 int32
	_ = v832
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v870 int32
	_ = v870
	var v873 int32
	_ = v873
	var v879 int32
	_ = v879
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v926 int32
	_ = v926
	var v929 int32
	_ = v929
	var v939 int32
	_ = v939
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v984 int32
	_ = v984
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1006 int32
	_ = v1006
	var v1009 int32
	_ = v1009
	var v1011 int32
	_ = v1011
	var v1018 int32
	_ = v1018
	var v1022 int32
	_ = v1022
	var v1027 int32
	_ = v1027
	var v1031 int32
	_ = v1031
	var v1036 int32
	_ = v1036
	var v1040 int32
	_ = v1040
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1052 int32
	_ = v1052
	var v1055 int32
	_ = v1055
	var v1057 int32
	_ = v1057
	var v1060 int32
	_ = v1060
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1068 int32
	_ = v1068
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1087 int32
	_ = v1087
	var v1093 int32
	_ = v1093
	var v1097 int32
	_ = v1097
	var v1100 int32
	_ = v1100
	var v1105 int32
	_ = v1105
	var v1107 int32
	_ = v1107
	var v1112 int32
	_ = v1112
	var v1114 int32
	_ = v1114
	var v1117 int32
	_ = v1117
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1134 int32
	_ = v1134
	var v1137 int32
	_ = v1137
	var v1142 int32
	_ = v1142
	var v1146 int32
	_ = v1146
	var v1151 int32
	_ = v1151
	var v1153 int32
	_ = v1153
	var v1156 int32
	_ = v1156
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1172 int32
	_ = v1172
	var v1175 int32
	_ = v1175
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1184 int32
	_ = v1184
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1193 int32
	_ = v1193
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = int32(-173)
	if l0 == int32(0) {
		v1193 = v17
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v1193
L2:
	;
	if l1 == int32(0) {
		v1193 = v17
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	if v22 < int32(0) {
		v1193 = v17
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 4)))
	if v25 == int32(0) {
		v1193 = v17
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2044, 4)))
	if v28 == int32(0) {
		v1193 = v17
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v31 + int32(1)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	if v35 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	F_wolfSSL_Free(m, v25)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v45 = v25
	goto L9
L9:
	;
	v47 = l1 + int32(117)
	v48 = int32(360)
	if (v45^v47)&int32(3) != 0 {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	return int32(0)
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = int32(0)
	v43 = l0 + int32(764)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 4))) = v43
	v45 = v43
	goto L9
L12:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 4)))
	v225 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 359, 1))) = uint8(v225)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 4)))
	v228 = F_strlen(m, v227)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v228 + int32(1)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1236, 4)))
	if v232 != 0 {
		goto L61
	} else {
		goto L62
	}
L13:
	;
	if v215 != 0 {
		goto L58
	} else {
		goto L59
	}
L14:
	;
	v215 = int32(0)
	v217 = v208
	goto L13
L15:
	;
	v189 = v181
	v190 = v182
	v191 = v183
	goto L52
L16:
	;
	if v171 == int32(0) {
		v208 = v172
		goto L14
	} else {
		goto L51
	}
L17:
	;
	v171 = v48
	v172 = v45
	v173 = v47
	goto L16
L18:
	;
	goto L19
L19:
	;
	if v47&int32(3) == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v135 == int32(0) {
		v208 = v133
		goto L14
	} else {
		goto L42
	}
L21:
	;
	v132 = v48
	v133 = v45
	v134 = v47
	v135 = int32(1)
	goto L20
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
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v65)
	if v65 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v215 = v48
	v217 = v45
	goto L13
L28:
	;
	goto L29
L29:
	;
	v70 = v45 + int32(1)
	v72 = int32(359)
	v76 = l1 + int32(118)
	if v76&int32(3) == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v132 = v72
	v133 = v70
	v134 = v76
	v135 = int32(1)
	goto L20
L31:
	;
	goto L32
L32:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v83)
	if v83 == int32(0) {
		v215 = v72
		v217 = v70
		goto L13
	} else {
		goto L33
	}
L33:
	;
	v88 = v45 + int32(2)
	v90 = int32(358)
	v94 = l1 + int32(119)
	if v94&int32(3) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v132 = v90
	v133 = v88
	v134 = v94
	v135 = int32(1)
	goto L20
L35:
	;
	goto L36
L36:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v101)
	if v101 == int32(0) {
		v215 = v90
		v217 = v88
		goto L13
	} else {
		goto L37
	}
L37:
	;
	v105 = int32(3)
	v106 = v45 + v105
	v108 = int32(357)
	v112 = l1 + int32(120)
	if v112&v105 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v132 = v108
	v133 = v106
	v134 = v112
	v135 = int32(1)
	goto L20
L39:
	;
	goto L40
L40:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v119)
	if v119 == int32(0) {
		v215 = v108
		v217 = v106
		goto L13
	} else {
		goto L41
	}
L41:
	;
	v132 = int32(356)
	v133 = v45 + int32(4)
	v134 = l1 + int32(121)
	v135 = int32(1)
	goto L20
L42:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	if v139 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v215 = v132
	v217 = v133
	goto L13
L44:
	;
	goto L45
L45:
	;
	if base.Ui32(v132) < base.Ui32(int32(4)) {
		v171 = v132
		v172 = v133
		v173 = v134
		goto L16
	} else {
		goto L46
	}
L46:
	;
	v146 = v132
	v147 = v133
	v148 = v134
	goto L47
L47:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v156 = int32(-2139062144)
	if (int32(16843008)-v153|v153)&v156 != v156 {
		v181 = v146
		v182 = v147
		v183 = v148
		goto L15
	} else {
		goto L49
	}
L48:
	;
	v171 = v166
	v172 = v162
	v173 = v164
	goto L16
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v153
	v161 = int32(4)
	v162 = v147 + v161
	v164 = v148 + v161
	v166 = v146 - v161
	if base.Ui32(int32(3)) < base.Ui32(v166) {
		v146 = v166
		v147 = v162
		v148 = v164
		goto L47
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	v181 = v171
	v182 = v172
	v183 = v173
	goto L15
L52:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))) = uint8(v195)
	if v195 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v208 = v200
	goto L14
L54:
	;
	v215 = v189
	v217 = v190
	goto L13
L55:
	;
	goto L56
L56:
	;
	v199 = int32(1)
	v200 = v190 + v199
	v204 = v189 - v199
	if v204 != 0 {
		v189 = v204
		v190 = v200
		v191 = v191 + v199
		goto L52
	} else {
		goto L57
	}
L57:
	;
	goto L53
L58:
	;
	base.MemoryFill(m, v217, int32(0), v215)
	goto L60
L59:
	;
	goto L60
L60:
	;
	goto L12
L61:
	;
	v233 = F_wolfSSL_X509_set_issuer_name(m, l0, v232)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L10
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2044, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2048, 4)))
	if v237 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1668, 4))) = l0
	goto L63
L65:
	;
	if v236 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	v245 = v236
	goto L67
L67:
	;
	v247 = l1 + int32(477)
	v248 = int32(360)
	if (v245^v247)&int32(3) != 0 {
		goto L77
	} else {
		goto L78
	}
L68:
	;
	F_wolfSSL_Free(m, v236)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L10
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2048, 4))) = int32(0)
	v243 = l0 + int32(2056)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2044, 4))) = v243
	v245 = v243
	goto L67
L71:
	;
	goto L70
L72:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2044, 4)))
	v425 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 359, 1))) = uint8(v425)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2044, 4)))
	v428 = F_strlen(m, v427)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2052, 4))) = v428 + int32(1)
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1240, 4)))
	if v432 != 0 {
		goto L121
	} else {
		goto L122
	}
L73:
	;
	if v415 != 0 {
		goto L118
	} else {
		goto L119
	}
L74:
	;
	v415 = int32(0)
	v417 = v408
	goto L73
L75:
	;
	v389 = v381
	v390 = v382
	v391 = v383
	goto L112
L76:
	;
	if v371 == int32(0) {
		v408 = v372
		goto L74
	} else {
		goto L111
	}
L77:
	;
	v371 = v248
	v372 = v245
	v373 = v247
	goto L76
L78:
	;
	goto L79
L79:
	;
	if v247&int32(3) == int32(0) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	if v335 == int32(0) {
		v408 = v333
		goto L74
	} else {
		goto L102
	}
L81:
	;
	v332 = v248
	v333 = v245
	v334 = v247
	v335 = int32(1)
	goto L80
L82:
	;
	goto L83
L83:
	;
	goto L85
L85:
	;
	goto L86
L86:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v265)
	if v265 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v415 = v248
	v417 = v245
	goto L73
L88:
	;
	goto L89
L89:
	;
	v270 = v245 + int32(1)
	v272 = int32(359)
	v276 = l1 + int32(478)
	if v276&int32(3) == int32(0) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v332 = v272
	v333 = v270
	v334 = v276
	v335 = int32(1)
	goto L80
L91:
	;
	goto L92
L92:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))) = uint8(v283)
	if v283 == int32(0) {
		v415 = v272
		v417 = v270
		goto L73
	} else {
		goto L93
	}
L93:
	;
	v288 = v245 + int32(2)
	v290 = int32(358)
	v294 = l1 + int32(479)
	if v294&int32(3) == int32(0) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v332 = v290
	v333 = v288
	v334 = v294
	v335 = int32(1)
	goto L80
L95:
	;
	goto L96
L96:
	;
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))) = uint8(v301)
	if v301 == int32(0) {
		v415 = v290
		v417 = v288
		goto L73
	} else {
		goto L97
	}
L97:
	;
	v305 = int32(3)
	v306 = v245 + v305
	v308 = int32(357)
	v312 = l1 + int32(480)
	if v312&v305 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v332 = v308
	v333 = v306
	v334 = v312
	v335 = int32(1)
	goto L80
L99:
	;
	goto L100
L100:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v319)
	if v319 == int32(0) {
		v415 = v308
		v417 = v306
		goto L73
	} else {
		goto L101
	}
L101:
	;
	v332 = int32(356)
	v333 = v245 + int32(4)
	v334 = l1 + int32(481)
	v335 = int32(1)
	goto L80
L102:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))))
	if v339 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v415 = v332
	v417 = v333
	goto L73
L104:
	;
	goto L105
L105:
	;
	if base.Ui32(v332) < base.Ui32(int32(4)) {
		v371 = v332
		v372 = v333
		v373 = v334
		goto L76
	} else {
		goto L106
	}
L106:
	;
	v346 = v332
	v347 = v333
	v348 = v334
	goto L107
L107:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4)))
	v356 = int32(-2139062144)
	if (int32(16843008)-v353|v353)&v356 != v356 {
		v381 = v346
		v382 = v347
		v383 = v348
		goto L75
	} else {
		goto L109
	}
L108:
	;
	v371 = v366
	v372 = v362
	v373 = v364
	goto L76
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4))) = v353
	v361 = int32(4)
	v362 = v347 + v361
	v364 = v348 + v361
	v366 = v346 - v361
	if base.Ui32(int32(3)) < base.Ui32(v366) {
		v346 = v366
		v347 = v362
		v348 = v364
		goto L107
	} else {
		goto L110
	}
L110:
	;
	goto L108
L111:
	;
	v381 = v371
	v382 = v372
	v383 = v373
	goto L75
L112:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 1))) = uint8(v395)
	if v395 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	v408 = v400
	goto L74
L114:
	;
	v415 = v389
	v417 = v390
	goto L73
L115:
	;
	goto L116
L116:
	;
	v399 = int32(1)
	v400 = v390 + v399
	v404 = v389 - v399
	if v404 != 0 {
		v389 = v404
		v390 = v400
		v391 = v391 + v399
		goto L112
	} else {
		goto L117
	}
L117:
	;
	goto L113
L118:
	;
	base.MemoryFill(m, v417, int32(0), v415)
	goto L120
L119:
	;
	goto L120
L120:
	;
	goto L72
L121:
	;
	v433 = F_wolfSSL_X509_set_subject_name(m, l0, v432)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L10
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	base.Simd_p_fx213(m, l1, l0)
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 892, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v444
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
	if v446 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2960, 4))) = l0
	goto L123
L125:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1052, 4)))
	if int32(2) <= v464 {
		goto L133
	} else {
		goto L134
	}
L126:
	;
	v460 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 1))) = uint8(v460)
	goto L125
L127:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	if int32(359) < v449 {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v453 = l0 + int32(388)
	if v449 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	base.MemoryCopy(m, v453, v446, v449)
	goto L131
L130:
	;
	goto L131
L131:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v457 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453+v455)), 0, 1))) = uint8(v457)
	goto L125
L132:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1060, 4)))
	if int32(2) <= v498 {
		goto L141
	} else {
		goto L142
	}
L133:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1048, 4)))
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 1, 1))))
	if base.Ui32(int32(29)) < base.Ui32(v470) {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	goto L135
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
	goto L132
L136:
	;
	v473 = int32(-1)
	goto L138
L137:
	;
	v473 = int32(0)
	goto L138
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v473
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 1))))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v483 = v476&int32(30) | v470&(v479^int32(-1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v483
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v475
	if v483 == int32(0) {
		goto L132
	} else {
		goto L139
	}
L139:
	;
	base.MemoryCopy(m, l0+int32(24), v469+int32(2), v483)
	goto L132
L140:
	;
	v532 = int32(0)
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v533 == v532 {
		v553 = v532
		goto L148
	} else {
		goto L149
	}
L141:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1056, 4)))
	v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 1, 1))))
	if base.Ui32(int32(29)) < base.Ui32(v504) {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	goto L143
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(0)
	goto L140
L144:
	;
	v507 = int32(-1)
	goto L146
L145:
	;
	v507 = int32(0)
	goto L146
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v507
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 1))))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v517 = v510&int32(30) | v504&(v513^int32(-1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v517
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v509
	if v517 == int32(0) {
		goto L140
	} else {
		goto L147
	}
L147:
	;
	base.MemoryCopy(m, l0-int32(-64), v503+int32(2), v517)
	goto L140
L148:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	if v556 == int32(0) {
		v577 = v553
		goto L156
	} else {
		goto L157
	}
L149:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v536 == int32(0) {
		v553 = v532
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v539 = F_wolfSSL_Malloc(m, v536)
	mBase = m.M
	v540 = m.ExcPending
	if v540 != 0 {
		goto L10
	} else {
		goto L151
	}
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v539
	if v539 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v553 = int32(-125)
	goto L148
L153:
	;
	goto L154
L154:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v545
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v547
	if v547 == int32(0) {
		v553 = v532
		goto L148
	} else {
		goto L155
	}
L155:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	base.MemoryCopy(m, v539, v551, v547)
	v553 = v532
	goto L148
L156:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 844, 4)))
	if v580 == int32(0) {
		goto L167
	} else {
		goto L168
	}
L157:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if base.Ui32(int32(1023)) < base.Ui32(v559-int32(1)) {
		v577 = v553
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v564 = F_wolfSSL_Malloc(m, v559)
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L10
	} else {
		goto L159
	}
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v564
	if v564 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v577 = int32(-125)
	goto L156
L161:
	;
	goto L162
L162:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v570 != 0 {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	base.MemoryCopy(m, v564, v571, v570)
	goto L165
L164:
	;
	goto L165
L165:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v573
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v575
	v577 = v553
	goto L156
L166:
	;
	v607 = l0 + int32(116)
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if v610 != 0 {
		goto L173
	} else {
		goto L174
	}
L167:
	;
	v605 = v577
	goto L166
L168:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 852, 4)))
	if v583 == int32(0) {
		goto L167
	} else {
		goto L169
	}
L169:
	;
	v588 = l0 + int32(152)
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v591 = F_AllocDer(m, v588, v583, int32(0), v590)
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		goto L10
	} else {
		goto L170
	}
L170:
	;
	if v591 != 0 {
		v605 = int32(-125)
		goto L166
	} else {
		goto L171
	}
L171:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 852, 4)))
	if v593 == int32(0) {
		goto L167
	} else {
		goto L172
	}
L172:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 4)))
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 844, 4)))
	base.MemoryCopy(m, v597, v598, v593)
	goto L167
L173:
	;
	v614 = v610
	v615 = v607
	goto L176
L174:
	;
	v638 = v609
	v639 = v608
	goto L175
L175:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v645 != 0 {
		goto L183
	} else {
		goto L184
	}
L176:
	;
	v623 = F_AltNameDup(m, v614, v609)
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L10
	} else {
		goto L178
	}
L177:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v638 = v632
	v639 = v631
	goto L175
L178:
	;
	if v623 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v1193 = int32(-125)
	goto L1
L180:
	;
	goto L181
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 4))) = v608
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 0, 4))) = v623
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 0, 4)))
	if v630 != 0 {
		v614 = v630
		v615 = v623
		goto L176
	} else {
		goto L182
	}
L182:
	;
	goto L177
L183:
	;
	v648 = v645
	v650 = v607
	goto L186
L184:
	;
	v677 = v638
	goto L185
L185:
	;
	v684 = int32(-125)
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if v685 != 0 {
		goto L197
	} else {
		goto L198
	}
L186:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 4, 4)))
	if v658 == int32(1) {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v677 = v671
	goto L185
L188:
	;
	v661 = F_AltNameDup(m, v648, v638)
	mBase = m.M
	v662 = m.ExcPending
	if v662 != 0 {
		goto L10
	} else {
		goto L191
	}
L189:
	;
	v669 = v650
	goto L190
L190:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 0, 4)))
	if v670 != 0 {
		v648 = v670
		v650 = v669
		goto L186
	} else {
		goto L195
	}
L191:
	;
	if v661 == int32(0) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v1193 = int32(-125)
	goto L1
L193:
	;
	goto L194
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 0, 4))) = v639
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4))) = v661
	v669 = v661
	goto L190
L195:
	;
	goto L187
L196:
	;
	if v737 != 0 {
		v1193 = v684
		goto L1
	} else {
		goto L208
	}
L197:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 4)))
	v690 = v685
	v694 = v607
	goto L200
L198:
	;
	goto L199
L199:
	;
	v737 = int32(0)
	goto L196
L200:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 4, 4)))
	if v699 == int32(4) {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	goto L199
L202:
	;
	v703 = F_AltNameDup(m, v690, v677)
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L10
	} else {
		goto L205
	}
L203:
	;
	v710 = v694
	goto L204
L204:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4)))
	if v711 != 0 {
		v690 = v711
		v694 = v710
		goto L200
	} else {
		goto L207
	}
L205:
	;
	if v703 == int32(0) {
		v737 = int32(-125)
		goto L196
	} else {
		goto L206
	}
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 4))) = v686
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 4))) = v703
	v710 = v703
	goto L204
L207:
	;
	goto L201
L208:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v738
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v740 != 0 {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v743 = F_CopyBaseEntry(m, l0+int32(120), v740)
	mBase = m.M
	v744 = m.ExcPending
	if v744 != 0 {
		goto L10
	} else {
		goto L212
	}
L210:
	;
	goto L211
L211:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if v745 != 0 {
		goto L214
	} else {
		goto L215
	}
L212:
	;
	if v743 != 0 {
		v1193 = v684
		goto L1
	} else {
		goto L213
	}
L213:
	;
	goto L211
L214:
	;
	v748 = F_CopyBaseEntry(m, l0+int32(124), v745)
	mBase = m.M
	v749 = m.ExcPending
	if v749 != 0 {
		goto L10
	} else {
		goto L217
	}
L215:
	;
	goto L216
L216:
	;
	v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1319, 1))))
	v751 = int32(1)
	v753 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))))
	v754 = int32(254)
	v756 = v750&v751 | v753&v754
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))) = uint8(v756)
	v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 1))))
	v763 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 161, 1))))
	v766 = int32(base.Ui32(v758)>>(uint(int32(4))%32))&v751 | v763&v754
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 161, 1))) = uint8(v766)
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v769 = int32(9)
	v773 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v776 = int32(base.Ui32(v768)>>(uint(v769)%32))&int32(2048) | v773&int32(-2049)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v776)
	v778 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1004, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v778
	v780 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 1))))
	v787 = v780<<(uint(int32(3))%32)&int32(256) | v776&int32(-257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v787)
	v789 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1010, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 2))) = uint16(v789)
	v793 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 2))))
	v798 = v787&int32(-2) | int32(base.Ui32(v793)>>(uint(v769)%32))&v751
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v798)
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v807 = v798&int32(65533) | int32(base.Ui32(v802)>>(uint(int32(17))%32))&int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v807)
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 924, 4)))
	if v809 == int32(0) {
		v828 = v605
		goto L219
	} else {
		goto L220
	}
L217:
	;
	if v748 != 0 {
		v1193 = v684
		goto L1
	} else {
		goto L218
	}
L218:
	;
	goto L216
L219:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 932, 4)))
	if v829 == int32(0) {
		v848 = v828
		goto L229
	} else {
		goto L230
	}
L220:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 928, 4)))
	if v812 <= int32(0) {
		v828 = v605
		goto L219
	} else {
		goto L221
	}
L221:
	;
	v815 = F_wolfSSL_Malloc(m, v812)
	mBase = m.M
	v816 = m.ExcPending
	if v816 != 0 {
		goto L10
	} else {
		goto L222
	}
L222:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v815
	if v815 == int32(0) {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v828 = int32(-125)
	goto L219
L224:
	;
	goto L225
L225:
	;
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 928, 4)))
	if v821 != 0 {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 924, 4)))
	base.MemoryCopy(m, v815, v822, v821)
	goto L228
L227:
	;
	goto L228
L228:
	;
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 928, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v824
	v828 = v605
	goto L219
L229:
	;
	v849 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v852 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1317, 1))))
	v855 = v849&int32(-5) | v852&int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v855)
	v859 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1318, 2))))
	v860 = int32(8)
	v862 = v855&int32(65527) | v859&v860
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v862)
	v864 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1416, 1))))
	v866 = v864 & int32(127)
	v867 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 1))))
	v870 = v866 | v867&int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 1))) = uint8(v870)
	v873 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1416, 1))))
	if base.Ui32(v860) < base.Ui32(v866) {
		goto L239
	} else {
		goto L240
	}
L230:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 936, 4)))
	if v832 <= int32(0) {
		v848 = v828
		goto L229
	} else {
		goto L231
	}
L231:
	;
	v835 = F_wolfSSL_Malloc(m, v832)
	mBase = m.M
	v836 = m.ExcPending
	if v836 != 0 {
		goto L10
	} else {
		goto L232
	}
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v835
	if v835 == int32(0) {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v848 = int32(-125)
	goto L229
L234:
	;
	goto L235
L235:
	;
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 936, 4)))
	if v841 != 0 {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 932, 4)))
	base.MemoryCopy(m, v835, v842, v841)
	goto L238
L237:
	;
	goto L238
L238:
	;
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 936, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = v844
	v848 = v828
	goto L229
L239:
	;
	v879 = int32(-120)
	goto L241
L240:
	;
	v879 = v873&int32(-128) | v866
	goto L241
L241:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 1))) = uint8(v879)
	if v879&int32(127) != 0 {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v890 = l0 + int32(216)
	v891 = l1 + int32(1320)
	v892 = int32(0)
	goto L245
L243:
	;
	goto L244
L244:
	;
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 908, 4)))
	if v961 == int32(0) {
		v980 = v848
		goto L257
	} else {
		goto L258
	}
L245:
	;
	v900 = int32(8)
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890-v900)), 0, 4))) = v902
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891+v900)), 0, 4)))
	v907 = int32(4)
	v908 = v890 - v907
	v909 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 0, 4))) = v909
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 0, 4))) = v906
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891+v907)), 0, 4)))
	if v914 == v909 {
		goto L247
	} else {
		goto L248
	}
L246:
	;
	goto L244
L247:
	;
	v939 = int32(12)
	v944 = v892 + int32(1)
	v945 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 1))))
	if base.Ui32(v944) < base.Ui32(v945&int32(127)) {
		v890 = v890 + v939
		v891 = v891 + v939
		v892 = v944
		goto L245
	} else {
		goto L256
	}
L248:
	;
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 844, 4)))
	if v917 == int32(0) {
		goto L247
	} else {
		goto L249
	}
L249:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 852, 4)))
	if v920 == int32(0) {
		goto L247
	} else {
		goto L250
	}
L250:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v923 == int32(0) {
		goto L247
	} else {
		goto L251
	}
L251:
	;
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 0, 4)))
	if v926 == int32(0) {
		goto L247
	} else {
		goto L252
	}
L252:
	;
	v929 = v914 - v917
	if base.Ui32(v929) < base.Ui32(v920) {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 0, 4))) = v929 + v926
	goto L247
L254:
	;
	goto L255
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 0, 4))) = int32(0)
	goto L247
L256:
	;
	goto L246
L257:
	;
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 916, 4)))
	if v981 == int32(0) {
		v1000 = v980
		goto L267
	} else {
		goto L268
	}
L258:
	;
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 912, 4)))
	if v964 <= int32(0) {
		v980 = v848
		goto L257
	} else {
		goto L259
	}
L259:
	;
	v967 = F_wolfSSL_Malloc(m, v964)
	mBase = m.M
	v968 = m.ExcPending
	if v968 != 0 {
		goto L10
	} else {
		goto L260
	}
L260:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v967
	if v967 == int32(0) {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v980 = int32(-125)
	goto L257
L262:
	;
	goto L263
L263:
	;
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 912, 4)))
	if v973 != 0 {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 908, 4)))
	base.MemoryCopy(m, v967, v974, v973)
	goto L266
L265:
	;
	goto L266
L266:
	;
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 912, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v976
	v980 = v848
	goto L257
L267:
	;
	v1001 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 2))))
	v1002 = int32(1)
	v1006 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v1009 = int32(base.Ui32(v1001)>>(uint(v1002)%32))&int32(1024) | v1006&int32(-1025)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v1009)
	v1011 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 1))))
	v1018 = v1011<<(uint(int32(7))%32)&int32(4096) | v1009&int32(-4097)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v1018)
	v1022 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 2))))
	v1027 = v1018&int32(-8193) | int32(base.Ui32(v1022)>>(uint(int32(2))%32))&int32(8192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v1027)
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v1036 = v1027&int32(-16385) | int32(base.Ui32(v1031)>>(uint(int32(8))%32))&int32(16384)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v1036)
	v1040 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 1))))
	v1045 = v1036&int32(32767) | v1040<<(uint(int32(13))%32)&int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v1045)
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v1052 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 355, 1))))
	v1055 = int32(base.Ui32(v1047)>>(uint(int32(23))%32))&v1002 | v1052&int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 355, 1))) = uint8(v1055)
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1036, 4)))
	if v1057 == int32(0) {
		goto L278
	} else {
		goto L279
	}
L268:
	;
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 920, 4)))
	if v984 <= int32(0) {
		v1000 = v980
		goto L267
	} else {
		goto L269
	}
L269:
	;
	v987 = F_wolfSSL_Malloc(m, v984)
	mBase = m.M
	v988 = m.ExcPending
	if v988 != 0 {
		goto L10
	} else {
		goto L270
	}
L270:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v987
	if v987 == int32(0) {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1000 = int32(-125)
	goto L267
L272:
	;
	goto L273
L273:
	;
	v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 920, 4)))
	if v993 != 0 {
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 916, 4)))
	base.MemoryCopy(m, v987, v994, v993)
	goto L276
L275:
	;
	goto L276
L276:
	;
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 920, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v996
	v1000 = v980
	goto L267
L277:
	;
	v1097 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v1100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 1))))
	v1105 = v1097&int32(-129) | v1100<<(uint(int32(6))%32)&int32(128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v1105)
	v1107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1318, 2))))
	v1112 = v1107&int32(512) | v1105&int32(65023)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v1112)
	v1114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1040, 4)))
	if v1114 == int32(0) {
		v1131 = v1093
		goto L289
	} else {
		goto L290
	}
L278:
	;
	v1093 = v1000
	goto L277
L279:
	;
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 984, 4)))
	if v1060 == int32(0) {
		goto L278
	} else {
		goto L280
	}
L280:
	;
	v1063 = int32(-125)
	v1064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1028, 4)))
	if v1064 == int32(0) {
		v1093 = v1063
		goto L277
	} else {
		goto L281
	}
L281:
	;
	if base.Ui32(v1057) <= base.Ui32(v1064) {
		v1093 = v1063
		goto L277
	} else {
		goto L282
	}
L282:
	;
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1032, 4)))
	if base.Ui32(v1064+v1068) <= base.Ui32(v1057) {
		v1093 = v1063
		goto L277
	} else {
		goto L283
	}
L283:
	;
	v1071 = F_wolfSSL_Malloc(m, v1068)
	mBase = m.M
	v1072 = m.ExcPending
	if v1072 != 0 {
		goto L10
	} else {
		goto L284
	}
L284:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v1071
	if v1071 == int32(0) {
		v1093 = v1063
		goto L277
	} else {
		goto L285
	}
L285:
	;
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1032, 4)))
	if v1076 != 0 {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1028, 4)))
	base.MemoryCopy(m, v1071, v1077, v1076)
	goto L288
L287:
	;
	goto L288
L288:
	;
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v1079
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v1082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1036, 4)))
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1028, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v1081 + (v1082 - v1083)
	v1087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 984, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v1087
	goto L278
L289:
	;
	v1134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v1137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 1))))
	v1142 = v1134&int32(-17) | int32(base.Ui32(v1137)>>(uint(int32(3))%32))&int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v1142)
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v1151 = v1142&int32(65503) | int32(base.Ui32(v1146)>>(uint(int32(21))%32))&int32(32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v1151)
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1016, 4)))
	if v1153 == int32(0) {
		v1184 = v1131
		goto L299
	} else {
		goto L300
	}
L290:
	;
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 960, 4)))
	if v1117 == int32(0) {
		v1131 = v1093
		goto L289
	} else {
		goto L291
	}
L291:
	;
	v1120 = F_wolfSSL_Malloc(m, v1117)
	mBase = m.M
	v1121 = m.ExcPending
	if v1121 != 0 {
		goto L10
	} else {
		goto L292
	}
L292:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v1120
	if v1120 == int32(0) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v1131 = int32(-125)
	goto L289
L294:
	;
	goto L295
L295:
	;
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 960, 4)))
	if v1126 != 0 {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v1127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1040, 4)))
	base.MemoryCopy(m, v1120, v1127, v1126)
	goto L298
L297:
	;
	goto L298
L298:
	;
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 960, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v1129
	v1131 = v1093
	goto L289
L299:
	;
	v1187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1244, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 1))) = uint8(v1187)
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1044, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v1189
	v1193 = v1184
	goto L1
L300:
	;
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1020, 4)))
	if v1156 == int32(0) {
		v1184 = v1131
		goto L299
	} else {
		goto L301
	}
L301:
	;
	v1159 = F_wolfSSL_Malloc(m, v1156)
	mBase = m.M
	v1160 = m.ExcPending
	if v1160 != 0 {
		goto L10
	} else {
		goto L302
	}
L302:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v1159
	if v1159 == int32(0) {
		goto L303
	} else {
		goto L304
	}
L303:
	;
	v1184 = int32(-125)
	goto L299
L304:
	;
	goto L305
L305:
	;
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1020, 4)))
	if v1165 != 0 {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v1166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1016, 4)))
	base.MemoryCopy(m, v1159, v1166, v1165)
	goto L308
L307:
	;
	goto L308
L308:
	;
	v1168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1012, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 1))) = uint8(v1168)
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1020, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = v1170
	v1172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))))
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1316, 4)))
	v1180 = v1172&int32(65471) | int32(base.Ui32(v1175)>>(uint(int32(21))%32))&int32(64)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 2))) = uint16(v1180)
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = v1182
	v1184 = v1131
	goto L299
}
func F_CreateSigData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v113 int64
	_ = v113
	var v115 int32
	_ = v115
	var v127 int32
	_ = v127
	var v139 int64
	_ = v139
	var v141 int32
	_ = v141
	var v153 int32
	_ = v153
	var v165 int32
	_ = v165
	var v177 int32
	_ = v177
	var v190, v190__h uint64
	_, _ = v190, v190__h
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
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
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v8 = int64(2314885530818453536)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v8
	v27 = int32(base.Ui32(v7)>>(uint(int32(8))%32)) & int32(3)
	if v27 == base.B2i32(l3 == int32(0)) {
		v31 = int32(15930944)
		v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 15930944, 32, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 2))) = uint16(v32)
		base.Simd_p_fx228(m, l1)
	} else {
	}
	v43 = int32(1)
	if l3|v27 != 0 {
		v50 = base.B2i32(v27 == v43) & base.B2i32(l3 != int32(0))
	} else {
		v50 = v43
	}
	if v50 != 0 {
		v51 = int32(15930992)
		v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 15930992, 32, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 2))) = uint16(v52)
		base.Simd_p_fx229(m, l1)
	} else {
	}
	v64 = l1 + int32(98)
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v66 - int32(4) {
	case 0:
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v71 = v69 + int32(556)
		v74 = m.G0
		v76 = v74 - int32(112)
		m.G0 = v76
		v78 = int32(-173)
		if v71 == int32(0) {
			v196 = v78
		} else {
			if v64 == int32(0) {
				v196 = v78
			} else {
				v83 = base.AtomicFence(m)
				base.MemoryCopy(m, v76, v71, int32(112))
				v86 = F_Sha256Final(m, v76)
				mBase = m.M
				if v86 == int32(0) {
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
					v90 = int32(16)
					v93 = int32(-16711936)
					v95 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = int32(base.Ui32((v89^base.I32_rotr(v89, v90))&v93)>>(uint(v95)%32)) ^ base.I32_rotr(v89, v95)
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(base.Ui32((v101^base.I32_rotr(v101, v90))&v93)>>(uint(v95)%32)) ^ base.I32_rotr(v101, v95)
					v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8))) = v113
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = int32(base.Ui32((v115^base.I32_rotr(v115, v90))&v93)>>(uint(v95)%32)) ^ base.I32_rotr(v115, v95)
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4))) = int32(base.Ui32((v127^base.I32_rotr(v127, v90))&v93)>>(uint(v95)%32)) ^ base.I32_rotr(v127, v95)
					v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 8))) = v139
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4))) = int32(base.Ui32((v141^base.I32_rotr(v141, v90))&v93)>>(uint(v95)%32)) ^ base.I32_rotr(v141, v95)
					v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 20, 4))) = int32(base.Ui32((v153^base.I32_rotr(v153, v90))&v93)>>(uint(v95)%32)) ^ base.I32_rotr(v153, v95)
					v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 24, 4))) = int32(base.Ui32((v165^base.I32_rotr(v165, v90))&v93)>>(uint(v95)%32)) ^ base.I32_rotr(v165, v95)
					v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 28, 4))) = int32(base.Ui32((v177^base.I32_rotr(v177, v90))&v93)>>(uint(v95)%32)) ^ base.I32_rotr(v177, v95)
					base.Simd_p_fx145(m, v76, v64)
				} else {
				}
				v194 = base.AtomicFence(m)
				v196 = v86
			}
		}
		m.G0 = v76 + int32(112)
		if v196 != 0 {
			v239 = v196
			if v239 < int32(0) {
				v247 = v239
			} else {
				v242 = v239
				v244 = v242 + int32(98)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v244)
				v247 = int32(0)
			}
		} else {
			v242 = int32(32)
			v244 = v242 + int32(98)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v244)
			v247 = int32(0)
		}
	case 1:
		v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v203 = v201 + int32(672)
		v206 = m.G0
		v208 = v206 - int32(224)
		m.G0 = v208
		v210 = int32(-173)
		if v203 == int32(0) {
			v234 = v210
		} else {
			if v64 == int32(0) {
				v234 = v210
			} else {
				v215 = base.AtomicFence(m)
				base.MemoryCopy(m, v208, v203, int32(224))
				v218 = F_Sha512Final(m, v208)
				mBase = m.M
				if v218 == int32(0) {
					v221 = int32(32)
					v225 = int32(16)
					v229 = int32(0)
					base.Simd_p_fx38(m, v208, v64)
				} else {
				}
				v233 = base.AtomicFence(m)
				v234 = v218
			}
		}
		m.G0 = v208 + int32(224)
		if v234 != 0 {
			v239 = v234
			if v239 < int32(0) {
				v247 = v239
			} else {
				v242 = v239
				v244 = v242 + int32(98)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v244)
				v247 = int32(0)
			}
		} else {
			v242 = int32(48)
			v244 = v242 + int32(98)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v244)
			v247 = int32(0)
		}
	default:
		v242 = int32(0)
		v244 = v242 + int32(98)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v244)
		v247 = int32(0)
	}
	return v247
}
func F_change_partitioned_key_cache_param(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	v4 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v9 == v4 {
	} else {
		if l1 == int32(0) {
			if l2 != 0 {
				v17 = v4
				v19 = v9
				for {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v17)), 0, 4)))
					v26 = v24 + int32(108)
					v27 = F___pthread_mutex_lock(m, v26)
					mBase = m.M
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 4)))
					v31 = base.I32_div_u_s(v28*l2, int32(100))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))) = v31
					v33 = F___pthread_mutex_unlock(m, v26)
					mBase = m.M
					v37 = v19 - int32(1)
					if v37 != 0 {
						v17 = v17 + int32(4)
						v19 = v37
						continue
					} else {
						break
					}
					break
				}
			} else {
				v41 = v4
				v43 = v9
				for {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v41)), 0, 4)))
					v50 = v48 + int32(108)
					v51 = F___pthread_mutex_lock(m, v50)
					mBase = m.M
					v52 = F___pthread_mutex_unlock(m, v50)
					mBase = m.M
					v56 = v43 - int32(1)
					if v56 != 0 {
						v41 = v41 + int32(4)
						v43 = v56
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			if l2 != 0 {
				v61 = v4
				v62 = v9
				for {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v61)), 0, 4)))
					v69 = v67 + int32(108)
					v70 = F___pthread_mutex_lock(m, v69)
					mBase = m.M
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 48, 4)))
					v73 = int32(100)
					v74 = base.I32_div_u_s(v71*l2, v73)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 20, 4))) = v74
					v78 = base.I32_div_u_s(l1*v71, v73)
					v79 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4))) = v78 + v79
					v82 = F___pthread_mutex_unlock(m, v69)
					mBase = m.M
					v86 = v62 - v79
					if v86 != 0 {
						v61 = v61 + int32(4)
						v62 = v86
						continue
					} else {
						break
					}
					break
				}
			} else {
				v90 = v4
				v92 = v9
				for {
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v90)), 0, 4)))
					v99 = v97 + int32(108)
					v100 = F___pthread_mutex_lock(m, v99)
					mBase = m.M
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 48, 4)))
					v104 = base.I32_div_u_s(v101*l1, int32(100))
					v105 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4))) = v104 + v105
					v108 = F___pthread_mutex_unlock(m, v99)
					mBase = m.M
					v112 = v92 - v105
					if v112 != 0 {
						v90 = v90 + int32(4)
						v92 = v112
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	return
}
func F_clock_nanosleep(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int64
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int64
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	var v77 int32
	_ = v77
	var v83 int64
	_ = v83
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v95 int64
	_ = v95
	var v98 int64
	_ = v98
	var v105 int64
	_ = v105
	var v107 int64
	_ = v107
	var v109 int64
	_ = v109
	var v112 int64
	_ = v112
	var v115 int64
	_ = v115
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	v2 = int32(0)
	v3 = int64(0)
	v8 = m.G0
	v10 = v8 - int32(112)
	m.G0 = v10
	v13 = v10 + int32(104)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v3
	v17 = v10 + int32(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(96))), 0, 8))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(88))), 0, 8))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(72))), 0, 8))) = v3
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))) = uint16(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 8))) = v3
	v38 = int32(28)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(int32(999999999)) < base.Ui32(v39) {
		v141 = v38
	} else {
		v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		if v42 < int64(0) {
			v141 = v38
		} else {
			v45 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v45
			v48 = v10 + int32(20)
			v50 = int64(0)
			v52 = m.G0
			v54 = v52 - int32(48)
			m.G0 = v54
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v45
			if v42|int64(-9223372036854775807-1) == v50 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(1)
			} else {
				if int32(1)&base.B2i32(base.Ui64(v42) < base.Ui64(int64(2))) != 0 {
				} else {
					F___udivti3(m, v54+int32(16), int64(-1), int64(9223372036854775807), int64(1000000000))
					mBase = m.M
					v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 8)))
					v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 8)))
					if v74 == v50 {
						v77 = base.B2i32(base.Ui64(v72) < base.Ui64(v42))
					} else {
						v77 = base.B2i32(base.Ui64(v74) < base.Ui64(v50))
					}
					if v77 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(1)
					} else {
					}
				}
			}
			v83 = int64(0)
			F___multi3(m, v54, int64(1000000000), v83, v42, v83)
			mBase = m.M
			v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v86
			v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v88
			m.G0 = v54 + int32(48)
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
			v94 = int64(0)
			v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
			v98 = v94 - v95&int64(1)
			if v93|base.B2i32(v98^v95 != v94) != 0 {
				v141 = v38
			} else {
				if v98 < int64(0) {
					v141 = v38
				} else {
					v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
					v107 = v105 + base.I64_extend_i32_u(v39)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 8))) = v107
					v109 = int64(0)
					v112 = base.I64_extend_i32_u(base.B2i32(base.Ui64(v107) < base.Ui64(v105))) + v98
					v115 = v109 - v112&int64(1)
					if v115^v112 != v109 {
						v141 = v38
					} else {
						if v115 < int64(0) {
							v141 = v38
						} else {
							if v107 == int64(0) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 8))) = int64(1)
							} else {
							}
							v134 = F___wasi_poll_oneoff(m, v10-int32(-64), v10+int32(24), int32(1), v10+int32(60))
							mBase = m.M
							v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 2))))
							if (v134|v135)&int32(65535) != 0 {
								v139 = int32(58)
							} else {
								v139 = int32(0)
							}
							v141 = v139
						}
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(112)
	return v141
}
func F_cmdfunc_dhparam(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l0 == v3 {
		v109 = v3
		m.G0 = v10 + int32(16)
		return v109
	} else {
		if l1 == int32(0) {
			v109 = int32(-3)
			m.G0 = v10 + int32(16)
			return v109
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v17 != 0 {
				v21 = F_fopen(m, l1, int32(8707663))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					if v21 == int32(0) {
						v109 = v3
						m.G0 = v10 + int32(16)
						return v109
					} else {
						v28 = F_wolfSSL_BIO_new(m, int32(18532764))
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							if v28 == int32(0) {
								v32 = F_fclose(m, v21)
								mBase = m.M
								v33 = m.ExcPending
								if v33 != 0 {
									return int32(0)
								} else {
									v109 = v3
									m.G0 = v10 + int32(16)
									return v109
								}
							} else {
								v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 1))))
								if v34 != int32(6) {
									v37 = F_fclose(m, v21)
									mBase = m.M
									v38 = m.ExcPending
									if v38 != 0 {
										return int32(0)
									} else {
										v39 = F_wolfSSL_BIO_free(m, v28)
										mBase = m.M
										v40 = m.ExcPending
										if v40 != 0 {
											return int32(0)
										} else {
											v109 = v3
											m.G0 = v10 + int32(16)
											return v109
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = v21
									v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 81, 1))))
									v44 = v42 | int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 81, 1))) = uint8(v44)
									v46 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v46
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v46
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v46
									v58 = F_wolfssl_read_bio(m, v28, v10+int32(12), v10+int32(8), v10+int32(4))
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										return int32(0)
									} else {
										if v58 == int32(0) {
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
											v66 = F_wolfssl_dhparams_read_pem(m, int32(0), v63, v64, v65)
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												return int32(0)
											} else {
												if v66 != 0 {
													v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													if v72 == int32(0) {
														v84 = int32(-3)
														v85 = int32(0)
														if v85 != 0 {
															v100 = v84
															F_wolfSSL_DH_free(m, v66)
															mBase = m.M
															v104 = m.ExcPending
															if v104 != 0 {
																return int32(0)
															} else {
																v105 = F_wolfSSL_BIO_free(m, v28)
																mBase = m.M
																v106 = m.ExcPending
																if v106 != 0 {
																	return int32(0)
																} else {
																	v109 = v100
																	m.G0 = v10 + int32(16)
																	return v109
																}
															}
														} else {
															v87 = int32(-3)
															if v84 != v87 {
																v100 = v84
																F_wolfSSL_DH_free(m, v66)
																mBase = m.M
																v104 = m.ExcPending
																if v104 != 0 {
																	return int32(0)
																} else {
																	v105 = F_wolfSSL_BIO_free(m, v28)
																	mBase = m.M
																	v106 = m.ExcPending
																	if v106 != 0 {
																		return int32(0)
																	} else {
																		v109 = v100
																		m.G0 = v10 + int32(16)
																		return v109
																	}
																}
															} else {
																v92 = v87
																v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																if v93 == int32(0) {
																	v100 = v92
																	F_wolfSSL_DH_free(m, v66)
																	mBase = m.M
																	v104 = m.ExcPending
																	if v104 != 0 {
																		return int32(0)
																	} else {
																		v105 = F_wolfSSL_BIO_free(m, v28)
																		mBase = m.M
																		v106 = m.ExcPending
																		if v106 != 0 {
																			return int32(0)
																		} else {
																			v109 = v100
																			m.G0 = v10 + int32(16)
																			return v109
																		}
																	}
																} else {
																	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
																	v97 = F_wolfSSL_CTX_set_tmp_dh(m, v96, v66)
																	mBase = m.M
																	v98 = m.ExcPending
																	if v98 != 0 {
																		return int32(0)
																	} else {
																		v100 = v97
																		F_wolfSSL_DH_free(m, v66)
																		mBase = m.M
																		v104 = m.ExcPending
																		if v104 != 0 {
																			return int32(0)
																		} else {
																			v105 = F_wolfSSL_BIO_free(m, v28)
																			mBase = m.M
																			v106 = m.ExcPending
																			if v106 != 0 {
																				return int32(0)
																			} else {
																				v109 = v100
																				m.G0 = v10 + int32(16)
																				return v109
																			}
																		}
																	}
																}
															}
														}
													} else {
														v76 = F_wolfSSL_CTX_set_tmp_dh(m, v72, v66)
														mBase = m.M
														v77 = m.ExcPending
														if v77 != 0 {
															return int32(0)
														} else {
															v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															if v78 == int32(0) {
																v84 = v76
																v85 = v78
																if v85 != 0 {
																	v100 = v84
																	F_wolfSSL_DH_free(m, v66)
																	mBase = m.M
																	v104 = m.ExcPending
																	if v104 != 0 {
																		return int32(0)
																	} else {
																		v105 = F_wolfSSL_BIO_free(m, v28)
																		mBase = m.M
																		v106 = m.ExcPending
																		if v106 != 0 {
																			return int32(0)
																		} else {
																			v109 = v100
																			m.G0 = v10 + int32(16)
																			return v109
																		}
																	}
																} else {
																	v87 = int32(-3)
																	if v84 != v87 {
																		v100 = v84
																		F_wolfSSL_DH_free(m, v66)
																		mBase = m.M
																		v104 = m.ExcPending
																		if v104 != 0 {
																			return int32(0)
																		} else {
																			v105 = F_wolfSSL_BIO_free(m, v28)
																			mBase = m.M
																			v106 = m.ExcPending
																			if v106 != 0 {
																				return int32(0)
																			} else {
																				v109 = v100
																				m.G0 = v10 + int32(16)
																				return v109
																			}
																		}
																	} else {
																		v92 = v87
																		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																		if v93 == int32(0) {
																			v100 = v92
																			F_wolfSSL_DH_free(m, v66)
																			mBase = m.M
																			v104 = m.ExcPending
																			if v104 != 0 {
																				return int32(0)
																			} else {
																				v105 = F_wolfSSL_BIO_free(m, v28)
																				mBase = m.M
																				v106 = m.ExcPending
																				if v106 != 0 {
																					return int32(0)
																				} else {
																					v109 = v100
																					m.G0 = v10 + int32(16)
																					return v109
																				}
																			}
																		} else {
																			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
																			v97 = F_wolfSSL_CTX_set_tmp_dh(m, v96, v66)
																			mBase = m.M
																			v98 = m.ExcPending
																			if v98 != 0 {
																				return int32(0)
																			} else {
																				v100 = v97
																				F_wolfSSL_DH_free(m, v66)
																				mBase = m.M
																				v104 = m.ExcPending
																				if v104 != 0 {
																					return int32(0)
																				} else {
																					v105 = F_wolfSSL_BIO_free(m, v28)
																					mBase = m.M
																					v106 = m.ExcPending
																					if v106 != 0 {
																						return int32(0)
																					} else {
																						v109 = v100
																						m.G0 = v10 + int32(16)
																						return v109
																					}
																				}
																			}
																		}
																	}
																}
															} else {
																v81 = int32(1)
																if v76 == v81 {
																	v92 = v81
																	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																	if v93 == int32(0) {
																		v100 = v92
																		F_wolfSSL_DH_free(m, v66)
																		mBase = m.M
																		v104 = m.ExcPending
																		if v104 != 0 {
																			return int32(0)
																		} else {
																			v105 = F_wolfSSL_BIO_free(m, v28)
																			mBase = m.M
																			v106 = m.ExcPending
																			if v106 != 0 {
																				return int32(0)
																			} else {
																				v109 = v100
																				m.G0 = v10 + int32(16)
																				return v109
																			}
																		}
																	} else {
																		v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
																		v97 = F_wolfSSL_CTX_set_tmp_dh(m, v96, v66)
																		mBase = m.M
																		v98 = m.ExcPending
																		if v98 != 0 {
																			return int32(0)
																		} else {
																			v100 = v97
																			F_wolfSSL_DH_free(m, v66)
																			mBase = m.M
																			v104 = m.ExcPending
																			if v104 != 0 {
																				return int32(0)
																			} else {
																				v105 = F_wolfSSL_BIO_free(m, v28)
																				mBase = m.M
																				v106 = m.ExcPending
																				if v106 != 0 {
																					return int32(0)
																				} else {
																					v109 = v100
																					m.G0 = v10 + int32(16)
																					return v109
																				}
																			}
																		}
																	}
																} else {
																	v84 = v76
																	v85 = v78
																	if v85 != 0 {
																		v100 = v84
																		F_wolfSSL_DH_free(m, v66)
																		mBase = m.M
																		v104 = m.ExcPending
																		if v104 != 0 {
																			return int32(0)
																		} else {
																			v105 = F_wolfSSL_BIO_free(m, v28)
																			mBase = m.M
																			v106 = m.ExcPending
																			if v106 != 0 {
																				return int32(0)
																			} else {
																				v109 = v100
																				m.G0 = v10 + int32(16)
																				return v109
																			}
																		}
																	} else {
																		v87 = int32(-3)
																		if v84 != v87 {
																			v100 = v84
																			F_wolfSSL_DH_free(m, v66)
																			mBase = m.M
																			v104 = m.ExcPending
																			if v104 != 0 {
																				return int32(0)
																			} else {
																				v105 = F_wolfSSL_BIO_free(m, v28)
																				mBase = m.M
																				v106 = m.ExcPending
																				if v106 != 0 {
																					return int32(0)
																				} else {
																					v109 = v100
																					m.G0 = v10 + int32(16)
																					return v109
																				}
																			}
																		} else {
																			v92 = v87
																			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																			if v93 == int32(0) {
																				v100 = v92
																				F_wolfSSL_DH_free(m, v66)
																				mBase = m.M
																				v104 = m.ExcPending
																				if v104 != 0 {
																					return int32(0)
																				} else {
																					v105 = F_wolfSSL_BIO_free(m, v28)
																					mBase = m.M
																					v106 = m.ExcPending
																					if v106 != 0 {
																						return int32(0)
																					} else {
																						v109 = v100
																						m.G0 = v10 + int32(16)
																						return v109
																					}
																				}
																			} else {
																				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
																				v97 = F_wolfSSL_CTX_set_tmp_dh(m, v96, v66)
																				mBase = m.M
																				v98 = m.ExcPending
																				if v98 != 0 {
																					return int32(0)
																				} else {
																					v100 = v97
																					F_wolfSSL_DH_free(m, v66)
																					mBase = m.M
																					v104 = m.ExcPending
																					if v104 != 0 {
																						return int32(0)
																					} else {
																						v105 = F_wolfSSL_BIO_free(m, v28)
																						mBase = m.M
																						v106 = m.ExcPending
																						if v106 != 0 {
																							return int32(0)
																						} else {
																							v109 = v100
																							m.G0 = v10 + int32(16)
																							return v109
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
												} else {
													v69 = F_wolfSSL_BIO_free(m, v28)
													mBase = m.M
													v70 = m.ExcPending
													if v70 != 0 {
														return int32(0)
													} else {
														v109 = v3
														m.G0 = v10 + int32(16)
														return v109
													}
												}
											}
										} else {
											v69 = F_wolfSSL_BIO_free(m, v28)
											mBase = m.M
											v70 = m.ExcPending
											if v70 != 0 {
												return int32(0)
											} else {
												v109 = v3
												m.G0 = v10 + int32(16)
												return v109
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v18 != 0 {
					v21 = F_fopen(m, l1, int32(8707663))
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						if v21 == int32(0) {
							v109 = v3
							m.G0 = v10 + int32(16)
							return v109
						} else {
							v28 = F_wolfSSL_BIO_new(m, int32(18532764))
							mBase = m.M
							v29 = m.ExcPending
							if v29 != 0 {
								return int32(0)
							} else {
								if v28 == int32(0) {
									v32 = F_fclose(m, v21)
									mBase = m.M
									v33 = m.ExcPending
									if v33 != 0 {
										return int32(0)
									} else {
										v109 = v3
										m.G0 = v10 + int32(16)
										return v109
									}
								} else {
									v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 1))))
									if v34 != int32(6) {
										v37 = F_fclose(m, v21)
										mBase = m.M
										v38 = m.ExcPending
										if v38 != 0 {
											return int32(0)
										} else {
											v39 = F_wolfSSL_BIO_free(m, v28)
											mBase = m.M
											v40 = m.ExcPending
											if v40 != 0 {
												return int32(0)
											} else {
												v109 = v3
												m.G0 = v10 + int32(16)
												return v109
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = v21
										v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 81, 1))))
										v44 = v42 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 81, 1))) = uint8(v44)
										v46 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v46
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v46
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v46
										v58 = F_wolfssl_read_bio(m, v28, v10+int32(12), v10+int32(8), v10+int32(4))
										mBase = m.M
										v59 = m.ExcPending
										if v59 != 0 {
											return int32(0)
										} else {
											if v58 == int32(0) {
												v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
												v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
												v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
												v66 = F_wolfssl_dhparams_read_pem(m, int32(0), v63, v64, v65)
												mBase = m.M
												v67 = m.ExcPending
												if v67 != 0 {
													return int32(0)
												} else {
													if v66 != 0 {
														v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														if v72 == int32(0) {
															v84 = int32(-3)
															v85 = int32(0)
															if v85 != 0 {
																v100 = v84
																F_wolfSSL_DH_free(m, v66)
																mBase = m.M
																v104 = m.ExcPending
																if v104 != 0 {
																	return int32(0)
																} else {
																	v105 = F_wolfSSL_BIO_free(m, v28)
																	mBase = m.M
																	v106 = m.ExcPending
																	if v106 != 0 {
																		return int32(0)
																	} else {
																		v109 = v100
																		m.G0 = v10 + int32(16)
																		return v109
																	}
																}
															} else {
																v87 = int32(-3)
																if v84 != v87 {
																	v100 = v84
																	F_wolfSSL_DH_free(m, v66)
																	mBase = m.M
																	v104 = m.ExcPending
																	if v104 != 0 {
																		return int32(0)
																	} else {
																		v105 = F_wolfSSL_BIO_free(m, v28)
																		mBase = m.M
																		v106 = m.ExcPending
																		if v106 != 0 {
																			return int32(0)
																		} else {
																			v109 = v100
																			m.G0 = v10 + int32(16)
																			return v109
																		}
																	}
																} else {
																	v92 = v87
																	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																	if v93 == int32(0) {
																		v100 = v92
																		F_wolfSSL_DH_free(m, v66)
																		mBase = m.M
																		v104 = m.ExcPending
																		if v104 != 0 {
																			return int32(0)
																		} else {
																			v105 = F_wolfSSL_BIO_free(m, v28)
																			mBase = m.M
																			v106 = m.ExcPending
																			if v106 != 0 {
																				return int32(0)
																			} else {
																				v109 = v100
																				m.G0 = v10 + int32(16)
																				return v109
																			}
																		}
																	} else {
																		v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
																		v97 = F_wolfSSL_CTX_set_tmp_dh(m, v96, v66)
																		mBase = m.M
																		v98 = m.ExcPending
																		if v98 != 0 {
																			return int32(0)
																		} else {
																			v100 = v97
																			F_wolfSSL_DH_free(m, v66)
																			mBase = m.M
																			v104 = m.ExcPending
																			if v104 != 0 {
																				return int32(0)
																			} else {
																				v105 = F_wolfSSL_BIO_free(m, v28)
																				mBase = m.M
																				v106 = m.ExcPending
																				if v106 != 0 {
																					return int32(0)
																				} else {
																					v109 = v100
																					m.G0 = v10 + int32(16)
																					return v109
																				}
																			}
																		}
																	}
																}
															}
														} else {
															v76 = F_wolfSSL_CTX_set_tmp_dh(m, v72, v66)
															mBase = m.M
															v77 = m.ExcPending
															if v77 != 0 {
																return int32(0)
															} else {
																v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
																if v78 == int32(0) {
																	v84 = v76
																	v85 = v78
																	if v85 != 0 {
																		v100 = v84
																		F_wolfSSL_DH_free(m, v66)
																		mBase = m.M
																		v104 = m.ExcPending
																		if v104 != 0 {
																			return int32(0)
																		} else {
																			v105 = F_wolfSSL_BIO_free(m, v28)
																			mBase = m.M
																			v106 = m.ExcPending
																			if v106 != 0 {
																				return int32(0)
																			} else {
																				v109 = v100
																				m.G0 = v10 + int32(16)
																				return v109
																			}
																		}
																	} else {
																		v87 = int32(-3)
																		if v84 != v87 {
																			v100 = v84
																			F_wolfSSL_DH_free(m, v66)
																			mBase = m.M
																			v104 = m.ExcPending
																			if v104 != 0 {
																				return int32(0)
																			} else {
																				v105 = F_wolfSSL_BIO_free(m, v28)
																				mBase = m.M
																				v106 = m.ExcPending
																				if v106 != 0 {
																					return int32(0)
																				} else {
																					v109 = v100
																					m.G0 = v10 + int32(16)
																					return v109
																				}
																			}
																		} else {
																			v92 = v87
																			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																			if v93 == int32(0) {
																				v100 = v92
																				F_wolfSSL_DH_free(m, v66)
																				mBase = m.M
																				v104 = m.ExcPending
																				if v104 != 0 {
																					return int32(0)
																				} else {
																					v105 = F_wolfSSL_BIO_free(m, v28)
																					mBase = m.M
																					v106 = m.ExcPending
																					if v106 != 0 {
																						return int32(0)
																					} else {
																						v109 = v100
																						m.G0 = v10 + int32(16)
																						return v109
																					}
																				}
																			} else {
																				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
																				v97 = F_wolfSSL_CTX_set_tmp_dh(m, v96, v66)
																				mBase = m.M
																				v98 = m.ExcPending
																				if v98 != 0 {
																					return int32(0)
																				} else {
																					v100 = v97
																					F_wolfSSL_DH_free(m, v66)
																					mBase = m.M
																					v104 = m.ExcPending
																					if v104 != 0 {
																						return int32(0)
																					} else {
																						v105 = F_wolfSSL_BIO_free(m, v28)
																						mBase = m.M
																						v106 = m.ExcPending
																						if v106 != 0 {
																							return int32(0)
																						} else {
																							v109 = v100
																							m.G0 = v10 + int32(16)
																							return v109
																						}
																					}
																				}
																			}
																		}
																	}
																} else {
																	v81 = int32(1)
																	if v76 == v81 {
																		v92 = v81
																		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																		if v93 == int32(0) {
																			v100 = v92
																			F_wolfSSL_DH_free(m, v66)
																			mBase = m.M
																			v104 = m.ExcPending
																			if v104 != 0 {
																				return int32(0)
																			} else {
																				v105 = F_wolfSSL_BIO_free(m, v28)
																				mBase = m.M
																				v106 = m.ExcPending
																				if v106 != 0 {
																					return int32(0)
																				} else {
																					v109 = v100
																					m.G0 = v10 + int32(16)
																					return v109
																				}
																			}
																		} else {
																			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
																			v97 = F_wolfSSL_CTX_set_tmp_dh(m, v96, v66)
																			mBase = m.M
																			v98 = m.ExcPending
																			if v98 != 0 {
																				return int32(0)
																			} else {
																				v100 = v97
																				F_wolfSSL_DH_free(m, v66)
																				mBase = m.M
																				v104 = m.ExcPending
																				if v104 != 0 {
																					return int32(0)
																				} else {
																					v105 = F_wolfSSL_BIO_free(m, v28)
																					mBase = m.M
																					v106 = m.ExcPending
																					if v106 != 0 {
																						return int32(0)
																					} else {
																						v109 = v100
																						m.G0 = v10 + int32(16)
																						return v109
																					}
																				}
																			}
																		}
																	} else {
																		v84 = v76
																		v85 = v78
																		if v85 != 0 {
																			v100 = v84
																			F_wolfSSL_DH_free(m, v66)
																			mBase = m.M
																			v104 = m.ExcPending
																			if v104 != 0 {
																				return int32(0)
																			} else {
																				v105 = F_wolfSSL_BIO_free(m, v28)
																				mBase = m.M
																				v106 = m.ExcPending
																				if v106 != 0 {
																					return int32(0)
																				} else {
																					v109 = v100
																					m.G0 = v10 + int32(16)
																					return v109
																				}
																			}
																		} else {
																			v87 = int32(-3)
																			if v84 != v87 {
																				v100 = v84
																				F_wolfSSL_DH_free(m, v66)
																				mBase = m.M
																				v104 = m.ExcPending
																				if v104 != 0 {
																					return int32(0)
																				} else {
																					v105 = F_wolfSSL_BIO_free(m, v28)
																					mBase = m.M
																					v106 = m.ExcPending
																					if v106 != 0 {
																						return int32(0)
																					} else {
																						v109 = v100
																						m.G0 = v10 + int32(16)
																						return v109
																					}
																				}
																			} else {
																				v92 = v87
																				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
																				if v93 == int32(0) {
																					v100 = v92
																					F_wolfSSL_DH_free(m, v66)
																					mBase = m.M
																					v104 = m.ExcPending
																					if v104 != 0 {
																						return int32(0)
																					} else {
																						v105 = F_wolfSSL_BIO_free(m, v28)
																						mBase = m.M
																						v106 = m.ExcPending
																						if v106 != 0 {
																							return int32(0)
																						} else {
																							v109 = v100
																							m.G0 = v10 + int32(16)
																							return v109
																						}
																					}
																				} else {
																					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
																					v97 = F_wolfSSL_CTX_set_tmp_dh(m, v96, v66)
																					mBase = m.M
																					v98 = m.ExcPending
																					if v98 != 0 {
																						return int32(0)
																					} else {
																						v100 = v97
																						F_wolfSSL_DH_free(m, v66)
																						mBase = m.M
																						v104 = m.ExcPending
																						if v104 != 0 {
																							return int32(0)
																						} else {
																							v105 = F_wolfSSL_BIO_free(m, v28)
																							mBase = m.M
																							v106 = m.ExcPending
																							if v106 != 0 {
																								return int32(0)
																							} else {
																								v109 = v100
																								m.G0 = v10 + int32(16)
																								return v109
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
													} else {
														v69 = F_wolfSSL_BIO_free(m, v28)
														mBase = m.M
														v70 = m.ExcPending
														if v70 != 0 {
															return int32(0)
														} else {
															v109 = v3
															m.G0 = v10 + int32(16)
															return v109
														}
													}
												}
											} else {
												v69 = F_wolfSSL_BIO_free(m, v28)
												mBase = m.M
												v70 = m.ExcPending
												if v70 != 0 {
													return int32(0)
												} else {
													v109 = v3
													m.G0 = v10 + int32(16)
													return v109
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v109 = int32(1)
					m.G0 = v10 + int32(16)
					return v109
				}
			}
		}
	}
}
func F_compare_opcodes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v171 int32
	_ = v171
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v277 int32
	_ = v277
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v463 int32
	_ = v463
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v501 int32
	_ = v501
	var v517 int32
	_ = v517
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v556 int32
	_ = v556
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v569 int32
	_ = v569
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v596 int32
	_ = v596
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v634 int32
	_ = v634
	var v650 int32
	_ = v650
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v669 int32
	_ = v669
	var v674 int32
	_ = v674
	var v684 int32
	_ = v684
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v698 int32
	_ = v698
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v721 int32
	_ = v721
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v733 int32
	_ = v733
	var v743 int32
	_ = v743
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v766 int32
	_ = v766
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v787 int32
	_ = v787
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v824 int32
	_ = v824
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v857 int32
	_ = v857
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1045 int32
	_ = v1045
	var v1047 int32
	_ = v1047
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1085 int32
	_ = v1085
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1105 int32
	_ = v1105
	var v1106 int32
	_ = v1106
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1151 int32
	_ = v1151
	var v1158 int32
	_ = v1158
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1172 int32
	_ = v1172
	var v1181 int32
	_ = v1181
	var v1182 int32
	_ = v1182
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1206 int32
	_ = v1206
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1220 int32
	_ = v1220
	var v1225 int32
	_ = v1225
	var v1226 int32
	_ = v1226
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1234 int32
	_ = v1234
	var v1237 int32
	_ = v1237
	var v1241 int32
	_ = v1241
	var v1246 int32
	_ = v1246
	var v1250 int32
	_ = v1250
	var v1251 int32
	_ = v1251
	var v1255 int32
	_ = v1255
	var v1258 int32
	_ = v1258
	var v1262 int32
	_ = v1262
	var v1267 int32
	_ = v1267
	var v1269 int32
	_ = v1269
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1277 int32
	_ = v1277
	var v1278 int32
	_ = v1278
	var v1282 int32
	_ = v1282
	var v1285 int32
	_ = v1285
	var v1289 int32
	_ = v1289
	var v1294 int32
	_ = v1294
	var v1298 int32
	_ = v1298
	var v1304 int32
	_ = v1304
	var v1306 int32
	_ = v1306
	var v1310 int32
	_ = v1310
	var v1311 int32
	_ = v1311
	var v1314 int32
	_ = v1314
	var v1315 int32
	_ = v1315
	var v1319 int32
	_ = v1319
	var v1322 int32
	_ = v1322
	var v1326 int32
	_ = v1326
	var v1331 int32
	_ = v1331
	var v1335 int32
	_ = v1335
	var v1341 int32
	_ = v1341
	var v1343 int32
	_ = v1343
	var v1347 int32
	_ = v1347
	var v1348 int32
	_ = v1348
	var v1362 int32
	_ = v1362
	var v1367 int32
	_ = v1367
	var v1368 int32
	_ = v1368
	var v1369 int32
	_ = v1369
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1381 int32
	_ = v1381
	var v1383 int32
	_ = v1383
	var v1384 int32
	_ = v1384
	var v1392 int32
	_ = v1392
	var v1394 int32
	_ = v1394
	var v1410 int32
	_ = v1410
	var v1413 int32
	_ = v1413
	var v1423 int32
	_ = v1423
	var v1424 int32
	_ = v1424
	var v1440 int32
	_ = v1440
	var v1445 int32
	_ = v1445
	var v1455 int32
	_ = v1455
	var v1456 int32
	_ = v1456
	var v1472 int32
	_ = v1472
	var v1481 int32
	_ = v1481
	var v1483 int32
	_ = v1483
	var v1490 int32
	_ = v1490
	var v1492 int32
	_ = v1492
	var v1497 int32
	_ = v1497
	var v1499 int32
	_ = v1499
	var v1506 int32
	_ = v1506
	var v1508 int32
	_ = v1508
	var v1513 int32
	_ = v1513
	var v1515 int32
	_ = v1515
	var v1522 int32
	_ = v1522
	var v1524 int32
	_ = v1524
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1599 int32
	_ = v1599
	var v1610 int32
	_ = v1610
	var v1614 int32
	_ = v1614
	var v1616 int32
	_ = v1616
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1619 int32
	_ = v1619
	var v1629 int32
	_ = v1629
	var v1632 int32
	_ = v1632
	var v1637 int32
	_ = v1637
	var v1642 int32
	_ = v1642
	var v1645 int32
	_ = v1645
	var v1647 int32
	_ = v1647
	var v1659 int32
	_ = v1659
	var v1670 int32
	_ = v1670
	var v1673 int32
	_ = v1673
	var v1684 int32
	_ = v1684
	var v1708 int32
	_ = v1708
	var v1711 int32
	_ = v1711
	var v1715 int32
	_ = v1715
	var v1718 int32
	_ = v1718
	var v1726 int32
	_ = v1726
	var v1740 int32
	_ = v1740
	var v1756 int32
	_ = v1756
	var v1792 int32
	_ = v1792
	var v1797 int32
	_ = v1797
	var v1805 int32
	_ = v1805
	var v1806 int32
	_ = v1806
	var v1807 int32
	_ = v1807
	var v1809 int32
	_ = v1809
	var v1835 int32
	_ = v1835
	var v1836 int32
	_ = v1836
	var v1844 int32
	_ = v1844
	var v1852 int32
	_ = v1852
	var v1855 int32
	_ = v1855
	var v1856 int32
	_ = v1856
	var v1857 int32
	_ = v1857
	var v1866 int32
	_ = v1866
	var v1875 int32
	_ = v1875
	var v1893 int32
	_ = v1893
	var v1898 int32
	_ = v1898
	var v1899 int32
	_ = v1899
	var v1903 int32
	_ = v1903
	var v1914 int32
	_ = v1914
	var v1918 int32
	_ = v1918
	var v1924 int32
	_ = v1924
	var v1952 int32
	_ = v1952
	var v1954 int32
	_ = v1954
	var v1981 int32
	_ = v1981
	var v1982 int32
	_ = v1982
	var v1985 int32
	_ = v1985
	var v1986 int32
	_ = v1986
	var v1996 int32
	_ = v1996
	var v1997 int32
	_ = v1997
	var v1999 int32
	_ = v1999
	var v2002 int32
	_ = v2002
	var v2009 int32
	_ = v2009
	var v2010 int32
	_ = v2010
	var v2017 int32
	_ = v2017
	var v2018 int32
	_ = v2018
	var v2025 int32
	_ = v2025
	var v2026 int32
	_ = v2026
	var v2028 int32
	_ = v2028
	var v2040 int32
	_ = v2040
	var v2047 int32
	_ = v2047
	var v2050 int32
	_ = v2050
	var v2072 int32
	_ = v2072
	var v2075 int32
	_ = v2075
	var v2103 int32
	_ = v2103
	var v2104 int32
	_ = v2104
	var v2111 int32
	_ = v2111
	var v2114 int32
	_ = v2114
	var v2120 int32
	_ = v2120
	var v2126 int32
	_ = v2126
	var v2131 int32
	_ = v2131
	var v2134 int32
	_ = v2134
	var v2144 int32
	_ = v2144
	var v2147 int32
	_ = v2147
	var v2157 int32
	_ = v2157
	var v2161 int32
	_ = v2161
	var v2163 int32
	_ = v2163
	var v2166 int32
	_ = v2166
	var v2179 int32
	_ = v2179
	var v2182 int32
	_ = v2182
	var v2190 int32
	_ = v2190
	var v2191 int32
	_ = v2191
	var v2192 int32
	_ = v2192
	var v2200 int32
	_ = v2200
	var v2202 int32
	_ = v2202
	var v2233 int32
	_ = v2233
	var v2235 int32
	_ = v2235
	var v2260 int32
	_ = v2260
	var v2261 int32
	_ = v2261
	var v2272 int32
	_ = v2272
	var v2278 int32
	_ = v2278
	var v2280 int32
	_ = v2280
	var v2285 int32
	_ = v2285
	var v2302 int32
	_ = v2302
	var v2303 int32
	_ = v2303
	var v2312 int32
	_ = v2312
	var v2321 int32
	_ = v2321
	var v2322 int32
	_ = v2322
	var v2323 int32
	_ = v2323
	var v2324 int32
	_ = v2324
	var v2326 int32
	_ = v2326
	var v2327 int32
	_ = v2327
	var v2329 int32
	_ = v2329
	var v2344 int32
	_ = v2344
	var v2350 int32
	_ = v2350
	var v2373 int32
	_ = v2373
	var v2377 int32
	_ = v2377
	var v2386 int32
	_ = v2386
	var v2388 int32
	_ = v2388
	var v2389 int32
	_ = v2389
	var v2400 int32
	_ = v2400
	var v2406 int32
	_ = v2406
	var v2408 int32
	_ = v2408
	var v2413 int32
	_ = v2413
	var v2430 int32
	_ = v2430
	var v2431 int32
	_ = v2431
	var v2440 int32
	_ = v2440
	var v2449 int32
	_ = v2449
	var v2450 int32
	_ = v2450
	var v2451 int32
	_ = v2451
	var v2452 int32
	_ = v2452
	var v2454 int32
	_ = v2454
	var v2455 int32
	_ = v2455
	var v2457 int32
	_ = v2457
	var v2478 int32
	_ = v2478
	var v2494 int32
	_ = v2494
	var v2500 int32
	_ = v2500
	var v2505 int32
	_ = v2505
	var v2510 int32
	_ = v2510
	var v2513 int32
	_ = v2513
	var v2517 int32
	_ = v2517
	var v2547 int32
	_ = v2547
	var v2550 int32
	_ = v2550
	var v2554 int32
	_ = v2554
	var v2555 int32
	_ = v2555
	var v2558 int32
	_ = v2558
	var v2559 int32
	_ = v2559
	var v2562 int32
	_ = v2562
	var v2565 int32
	_ = v2565
	var v2566 int32
	_ = v2566
	var v2568 int32
	_ = v2568
	var v2571 int32
	_ = v2571
	var v2576 int32
	_ = v2576
	var v2577 int32
	_ = v2577
	var v2579 int32
	_ = v2579
	var v2580 int32
	_ = v2580
	var v2583 int32
	_ = v2583
	var v2586 int32
	_ = v2586
	var v2587 int32
	_ = v2587
	var v2588 int32
	_ = v2588
	var v2593 int32
	_ = v2593
	var v2594 int32
	_ = v2594
	var v2607 int32
	_ = v2607
	var v2624 int32
	_ = v2624
	var v2626 int32
	_ = v2626
	var v2646 int32
	_ = v2646
	var v2648 int32
	_ = v2648
	var v2652 int32
	_ = v2652
	var v2656 int32
	_ = v2656
	var v2657 int32
	_ = v2657
	var v2661 int32
	_ = v2661
	var v2670 int32
	_ = v2670
	var v2671 int32
	_ = v2671
	var v2674 int32
	_ = v2674
	var v2677 int32
	_ = v2677
	var v2678 int32
	_ = v2678
	var v2681 int32
	_ = v2681
	var v2683 int32
	_ = v2683
	var v2686 int32
	_ = v2686
	var v2689 int32
	_ = v2689
	var v2690 int32
	_ = v2690
	var v2691 int32
	_ = v2691
	var v2694 int32
	_ = v2694
	var v2695 int32
	_ = v2695
	var v2706 int32
	_ = v2706
	var v2722 int32
	_ = v2722
	var v2723 int32
	_ = v2723
	var v2747 int32
	_ = v2747
	var v2751 int32
	_ = v2751
	var v2756 int32
	_ = v2756
	var v2760 int32
	_ = v2760
	var v2773 int32
	_ = v2773
	var v2823 int32
	_ = v2823
	var v2826 int32
	_ = v2826
	var v2827 int32
	_ = v2827
	var v2830 int32
	_ = v2830
	var v2831 int32
	_ = v2831
	var v2832 int32
	_ = v2832
	var v2835 int32
	_ = v2835
	var v2836 int32
	_ = v2836
	var v2844 int32
	_ = v2844
	var v2852 int32
	_ = v2852
	var v2856 int32
	_ = v2856
	var v2859 int32
	_ = v2859
	var v2860 int32
	_ = v2860
	var v2865 int32
	_ = v2865
	var v2870 int32
	_ = v2870
	var v2877 int32
	_ = v2877
	var v2884 int32
	_ = v2884
	var v2890 int32
	_ = v2890
	var v2894 int32
	_ = v2894
	var v2895 int32
	_ = v2895
	var v2900 int32
	_ = v2900
	var v2901 int32
	_ = v2901
	var v2912 int32
	_ = v2912
	var v2918 int32
	_ = v2918
	var v2946 int32
	_ = v2946
	var v2949 int32
	_ = v2949
	var v2950 int32
	_ = v2950
	var v2995 int32
	_ = v2995
	v8 = int32(0)
	v26 = m.G0
	v28 = v26 - int32(32)
	m.G0 = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v30 - int32(1)
	if v30 < int32(2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v28 + int32(32)
	return v2995
L2:
	;
	v2995 = v8
	goto L1
L3:
	;
	goto L4
L4:
	;
	v36 = int32(12)
	v37 = l4 + v36
	v38 = int32(8)
	v39 = l4 + v38
	v43 = v28 | v38
	v44 = l0
	v65 = v8
	goto L5
L5:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	switch v69 - int32(119) {
	case 0:
		goto L10
	case 1:
		goto L9
	case 2:
		goto L8
	default:
		v115 = v44
		v123 = v69
		goto L7
	}
L6:
	;
	v2995 = int32(1)
	goto L1
L7:
	;
	switch v123 - int32(122) {
	case 0, 3:
		goto L17
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 16, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30:
		goto L14
	case 13, 15, 17:
		goto L16
	case 31, 32:
		goto L15
	default:
		goto L18
	}
L8:
	;
	v81 = v44
	goto L11
L9:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 6, 1))))
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 5, 1))))
	v44 = v75 + (v44 + v76<<(uint(int32(8))%32))
	goto L5
L10:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16075351, 0, 1))))
	v44 = v44 + v73
	goto L5
L11:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 2, 1))))
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 1, 1))))
	v111 = v106 + (v81 + v107<<(uint(int32(8))%32))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	if v112 == int32(121) {
		v81 = v111
		goto L11
	} else {
		goto L13
	}
L12:
	;
	v115 = v111
	v123 = v112
	goto L7
L13:
	;
	goto L12
L14:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v318
	v323 = v115 + int32(1)
	if base.Ui32(int32(64)) < base.Ui32((v318-int32(33))&int32(255)) {
		v389 = v318
		v390 = v323
		goto L58
	} else {
		goto L59
	}
L15:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 1, 1))))
	v259 = v257 - int32(135)
	if base.Ui32(int32(4)) < base.Ui32(v259) {
		v2995 = v8
		goto L1
	} else {
		goto L39
	}
L16:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 1, 1))))
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2, 1))))
	v211 = int32(1)
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16075232, 1))))
	v213 = v115 + v212
	v214 = v115 + v206<<(uint(int32(8))%32) + v210
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	if v215 != int32(121) {
		v44 = v213
		v65 = v211
		goto L5
	} else {
		goto L32
	}
L17:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if v145 == int32(0) {
		v2995 = v8
		goto L1
	} else {
		goto L20
	}
L18:
	;
	if v123 != 0 {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v2995 = base.B2i32(v142 != int32(0))
	goto L1
L20:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2, 1))))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 1, 1))))
	v153 = v115 - (v148 | v149<<(uint(int32(8))%32))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	switch v154 - int32(128) {
	case 0, 1, 7:
		goto L24
	case 2, 3:
		goto L23
	case 4, 5:
		v2995 = v8
		goto L1
	default:
		goto L21
	case 8:
		goto L25
	case 11, 12, 16, 17:
		goto L22
	}
L21:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16075232, 1))))
	v44 = v115 + v204
	goto L5
L22:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 220, 4)))
	if v203 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L31
	}
L23:
	;
	v171 = v153
	goto L27
L24:
	;
	v2995 = base.B2i32(v65 == int32(0))
	goto L1
L25:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if base.Ui32(v157-int32(29)) < base.Ui32(int32(2)) {
		goto L21
	} else {
		goto L26
	}
L26:
	;
	v2995 = v8
	goto L1
L27:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 3, 1))))
	if v189 == int32(127) {
		v2995 = v8
		goto L1
	} else {
		goto L29
	}
L28:
	;
	v2995 = base.B2i32(v65 == int32(0))
	goto L1
L29:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2, 1))))
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 1, 1))))
	v197 = v192 + (v171 + v193<<(uint(int32(8))%32))
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	if v198 == int32(121) {
		v171 = v197
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	goto L21
L32:
	;
	v225 = v214
	v226 = v213
	goto L33
L33:
	;
	v243 = F_compare_opcodes(m, v226, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	if v243 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v44 = v247
	v65 = v211
	goto L5
L35:
	;
	v2995 = v8
	goto L1
L36:
	;
	goto L37
L37:
	;
	v247 = v225 + int32(3)
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 2, 1))))
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1, 1))))
	v253 = v248 + (v225 + v249<<(uint(int32(8))%32))
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 1))))
	if v254 == int32(121) {
		v225 = v253
		v226 = v247
		goto L33
	} else {
		goto L38
	}
L38:
	;
	goto L34
L39:
	;
	if int32(1)<<(uint(v259)%32)&int32(21) == int32(0) {
		v2995 = v8
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v277 = v115 + int32(1)
	goto L41
L41:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 2, 1))))
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 1, 1))))
	v300 = v295 + (v277 + v296<<(uint(int32(8))%32))
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	if v301 == int32(121) {
		v277 = v300
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v306 = F_compare_opcodes(m, v300+int32(3), l1, l2, l3, l4, l5, l6)
	mBase = m.M
	if v306 == int32(0) {
		v2995 = v8
		goto L1
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16075232, 1))))
	v44 = v115 + v309
	goto L5
L45:
	;
	if v805 == int32(0) {
		v2995 = v8
		goto L1
	} else {
		goto L141
	}
L46:
	;
	v792 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 2, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v792
	v794 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 3, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v794
	v805 = v712
	goto L45
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v787 - v759
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v787 - v390
	v805 = v787
	goto L45
L48:
	;
	v783 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v783
	v787 = v759 + v783
	goto L47
L49:
	;
	v805 = v782
	goto L45
L50:
	;
	v782 = int32(0)
	goto L49
L51:
	;
	if v389&int32(254) == int32(112) {
		goto L133
	} else {
		goto L134
	}
L52:
	;
	v698 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 1))))
	if v698 != int32(9) {
		goto L119
	} else {
		goto L120
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v533
	v542 = v535 + int32(1)
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 1))))
	if l1 == int32(0) {
		v657 = v543
		v661 = v542
		goto L94
	} else {
		goto L95
	}
L54:
	;
	v533 = int32(29)
	v535 = v390
	goto L53
L55:
	;
	v409 = v403 + int32(1)
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	if l1 == int32(0) {
		v526 = v410
		v528 = v409
		goto L79
	} else {
		goto L80
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v399
	v403 = v362
	goto L55
L57:
	;
	v399 = int32(31)
	goto L56
L58:
	;
	switch v389 - int32(6) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		v782 = v390
		goto L49
	default:
		goto L50
	case 9, 10:
		goto L52
	case 23, 25:
		v403 = v390
		goto L55
	case 24:
		goto L54
	case 26:
		v533 = int32(31)
		v535 = v390
		goto L53
	case 104, 105, 106, 107:
		goto L51
	}
L59:
	;
	if base.Ui32(int32(84)) < base.Ui32(v318) {
		v344 = int32(85)
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v364 = v349 - int32(35)
	if base.Ui32(v364) <= base.Ui32(int32(6)) {
		goto L71
	} else {
		goto L72
	}
L61:
	;
	v347 = v318 - v344 + int32(33)
	v349 = v347 & int32(255)
	v351 = v349 - int32(39)
	if base.Ui32(int32(6)) < base.Ui32(v351) {
		v362 = v323
		goto L60
	} else {
		goto L68
	}
L62:
	;
	if base.Ui32(int32(71)) < base.Ui32(v318) {
		v344 = int32(72)
		goto L61
	} else {
		goto L63
	}
L63:
	;
	if base.Ui32(int32(58)) < base.Ui32(v318) {
		v344 = int32(59)
		goto L61
	} else {
		goto L64
	}
L64:
	;
	v340 = int32(46)
	if base.Ui32(v318) < base.Ui32(v340) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v343 = int32(33)
	goto L67
L66:
	;
	v343 = v340
	goto L67
L67:
	;
	v344 = v343
	goto L61
L68:
	;
	if int32(1)<<(uint(v351)%32)&int32(71) == int32(0) {
		v362 = v323
		goto L60
	} else {
		goto L69
	}
L69:
	;
	v362 = v115 + int32(3)
	goto L60
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v376
	v378 = int32(29)
	switch v344 - int32(46) {
	case 0:
		v533 = v378
		v535 = v362
		goto L53
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		v389 = v318
		v390 = v362
		goto L58
	case 13:
		goto L57
	case 26:
		goto L76
	case 39:
		goto L75
	default:
		goto L77
	}
L71:
	;
	if int32(1)<<(uint(v364)%32)&int32(67) != 0 {
		v376 = int32(0)
		goto L70
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v376 = base.B2i32(v347&int32(255) != int32(43))
	goto L70
L74:
	;
	goto L73
L75:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v384
	v389 = v384
	v390 = v362 + int32(1)
	goto L58
L76:
	;
	v533 = int32(31)
	v535 = v362
	goto L53
L77:
	;
	if v344 != int32(33) {
		v389 = v318
		v390 = v362
		goto L58
	} else {
		goto L78
	}
L78:
	;
	v399 = v378
	goto L56
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v526
	v805 = v528
	goto L45
L80:
	;
	if base.Ui32(v410) < base.Ui32(int32(192)) {
		v526 = v410
		v528 = v409
		goto L79
	} else {
		goto L81
	}
L81:
	;
	if v410&int32(32) == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 1, 1))))
	v526 = v410<<(uint(int32(6))%32)&int32(1984) | v423&int32(63)
	v528 = v403 + int32(2)
	goto L79
L83:
	;
	goto L84
L84:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))))
	v431 = v429 & int32(63)
	if v410&int32(16) == int32(0) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 2, 1))))
	v526 = v436&int32(63) | (v410<<(uint(int32(12))%32)&int32(61440) | v431<<(uint(int32(6))%32))
	v528 = v403 + int32(3)
	goto L79
L86:
	;
	goto L87
L87:
	;
	if v410&int32(8) == int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 3, 1))))
	v454 = int32(63)
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 2, 1))))
	v526 = v453&v454 | (v410<<(uint(int32(18))%32)&int32(1835008) | v431<<(uint(int32(12))%32) | v463&v454<<(uint(int32(6))%32))
	v528 = v403 + int32(4)
	goto L79
L89:
	;
	goto L90
L90:
	;
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 4, 1))))
	v473 = int32(63)
	v474 = v472 & v473
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 3, 1))))
	v477 = v475 & v473
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 2, 1))))
	v480 = v478 & v473
	if v410&int32(4) == int32(0) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v526 = v410<<(uint(int32(24))%32)&int32(50331648) | v431<<(uint(int32(18))%32) | v480<<(uint(int32(12))%32) | v477<<(uint(int32(6))%32) | v474
	v528 = v403 + int32(5)
	goto L79
L92:
	;
	goto L93
L93:
	;
	v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 5, 1))))
	v517 = int32(6)
	v526 = v501&int32(63) | (v410<<(uint(int32(30))%32)&int32(1073741824) | v431<<(uint(int32(24))%32) | v480<<(uint(int32(18))%32) | v477<<(uint(int32(12))%32) | v474<<(uint(v517)%32))
	v528 = v403 + v517
	goto L79
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v657
	if base.Ui32(int32(128)) <= base.Ui32(v657) {
		goto L111
	} else {
		goto L112
	}
L95:
	;
	if base.Ui32(v543) < base.Ui32(int32(192)) {
		v657 = v543
		v661 = v542
		goto L94
	} else {
		goto L96
	}
L96:
	;
	if v543&int32(32) == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 1, 1))))
	v657 = v543<<(uint(int32(6))%32)&int32(1984) | v556&int32(63)
	v661 = v535 + int32(2)
	goto L94
L98:
	;
	goto L99
L99:
	;
	v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 1))))
	v564 = v562 & int32(63)
	if v543&int32(16) == int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 2, 1))))
	v657 = v569&int32(63) | (v543<<(uint(int32(12))%32)&int32(61440) | v564<<(uint(int32(6))%32))
	v661 = v535 + int32(3)
	goto L94
L101:
	;
	goto L102
L102:
	;
	if v543&int32(8) == int32(0) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 3, 1))))
	v587 = int32(63)
	v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 2, 1))))
	v657 = v586&v587 | (v543<<(uint(int32(18))%32)&int32(1835008) | v564<<(uint(int32(12))%32) | v596&v587<<(uint(int32(6))%32))
	v661 = v535 + int32(4)
	goto L94
L104:
	;
	goto L105
L105:
	;
	v605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 4, 1))))
	v606 = int32(63)
	v607 = v605 & v606
	v608 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 3, 1))))
	v610 = v608 & v606
	v611 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 2, 1))))
	v613 = v611 & v606
	if v543&int32(4) == int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v657 = v543<<(uint(int32(24))%32)&int32(50331648) | v564<<(uint(int32(18))%32) | v613<<(uint(int32(12))%32) | v610<<(uint(int32(6))%32) | v607
	v661 = v535 + int32(5)
	goto L94
L107:
	;
	goto L108
L108:
	;
	v634 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 5, 1))))
	v650 = int32(6)
	v657 = v634&int32(63) | (v543<<(uint(int32(30))%32)&int32(1073741824) | v564<<(uint(int32(24))%32) | v613<<(uint(int32(18))%32) | v610<<(uint(int32(12))%32) | v607<<(uint(v650)%32))
	v661 = v535 + v650
	goto L94
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v691
	if v691 == v657 {
		goto L116
	} else {
		goto L117
	}
L110:
	;
	v674 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v657)>>(uint(int32(6))%32))&int32(33554430))), 16106256, 2))))
	v684 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674<<(uint(int32(8))%32)+int32(16123664)+v657&int32(127)<<(uint(int32(1))%32))), 0, 2))))
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684*int32(12)+int32(16087488))), 4, 4)))
	v691 = v689 + v657
	goto L109
L111:
	;
	if l1|l2 != 0 {
		goto L110
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	v669 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311+v657)), 0, 1))))
	v691 = v669
	goto L109
L114:
	;
	if base.Ui32(int32(255)) < base.Ui32(v657) {
		goto L110
	} else {
		goto L115
	}
L115:
	;
	goto L113
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = int32(-1)
	v805 = v661
	goto L45
L117:
	;
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = int32(-1)
	v805 = v661
	goto L45
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v698
	v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v702
	v805 = v390 + int32(2)
	goto L45
L120:
	;
	goto L121
L121:
	;
	v706 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 1, 1))))
	v707 = int32(2)
	v708 = v706 << (uint(v707) % 32)
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 16082896, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v709
	v712 = v390 + v707
	if v709 == int32(-1) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	if v389 == int32(16) {
		goto L129
	} else {
		goto L130
	}
L123:
	;
	v716 = v708 + int32(16082896)
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = v717
	if v717 == int32(-1) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v721
	if v721 == int32(-1) {
		goto L122
	} else {
		goto L125
	}
L125:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = v725
	if v725 == int32(-1) {
		goto L122
	} else {
		goto L126
	}
L126:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = v729
	if v729 == int32(-1) {
		goto L122
	} else {
		goto L127
	}
L127:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4))) = v733
	if v733 != int32(-1) {
		goto L46
	} else {
		goto L128
	}
L128:
	;
	goto L122
L129:
	;
	v743 = int32(29)
	goto L131
L130:
	;
	v743 = int32(31)
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v743
	v805 = v712
	goto L45
L132:
	;
	v760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 1))))
	v762 = v760 - int32(98)
	if base.Ui32(int32(11)) < base.Ui32(v762) {
		v787 = v759
		goto L47
	} else {
		goto L136
	}
L133:
	;
	v749 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 1, 1))))
	v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 1))))
	v759 = v749 + (v390 + v750<<(uint(int32(8))%32)) - int32(1)
	goto L132
L134:
	;
	goto L135
L135:
	;
	v759 = v390 + int32(32)
	goto L132
L136:
	;
	v766 = int32(1) << (uint(v762) % 32)
	if v766&int32(1331) != 0 {
		goto L48
	} else {
		goto L137
	}
L137:
	;
	if v766&int32(524) != 0 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v787 = v759 + int32(1)
	goto L47
L139:
	;
	goto L140
L140:
	;
	v773 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 2, 1))))
	v774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = base.B2i32(v773|v774 == int32(0))
	v787 = v759 + int32(5)
	goto L47
L141:
	;
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v808 == int32(29) {
		v1375 = v39
		v1377 = v43
		v1378 = v28
		v1379 = v28 | v36
		goto L144
	} else {
		goto L145
	}
L142:
	;
	goto L6
L143:
	;
	if v2950 == int32(3) {
		v44 = v805
		goto L5
	} else {
		goto L670
	}
L144:
	;
	if v28 == v1378 {
		goto L328
	} else {
		goto L329
	}
L145:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v811 == int32(29) {
		v1375 = v43
		v1377 = v39
		v1378 = l4
		v1379 = v37
		goto L144
	} else {
		goto L146
	}
L146:
	;
	v815 = base.B2i32(v808 == int32(110))
	if v808 == int32(110) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	if base.Ui32(v808-int32(15)) <= base.Ui32(int32(1)) {
		goto L247
	} else {
		goto L248
	}
L148:
	;
	if v815 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L149:
	;
	if v811 == int32(110) {
		goto L148
	} else {
		goto L150
	}
L150:
	;
	if l1 != 0 {
		goto L147
	} else {
		goto L151
	}
L151:
	;
	if v808 == int32(111) {
		goto L148
	} else {
		goto L152
	}
L152:
	;
	if v811 != int32(111) {
		goto L147
	} else {
		goto L153
	}
L153:
	;
	goto L148
L154:
	;
	v841 = int32(0)
	switch v838 - int32(6) {
	case 0:
		goto L172
	case 1:
		v865 = v841
		goto L171
	case 2:
		goto L170
	case 3:
		v870 = v841
		goto L169
	case 4:
		goto L168
	case 5:
		v873 = v841
		goto L167
	default:
		goto L173
	}
L155:
	;
	if l4 == v28 {
		goto L160
	} else {
		goto L161
	}
L156:
	;
	v824 = int32(0)
	if base.B2i32(l1 == v824)&base.B2i32(v808 == int32(111)) == v824 {
		goto L155
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v837 = l5 - v831
	v838 = v811
	v839 = v805
	v840 = v43
	goto L154
L159:
	;
	goto L158
L160:
	;
	v834 = v805
	goto L162
L161:
	;
	v834 = l5
	goto L162
L162:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	v837 = v805 - v835
	v838 = v808
	v839 = v834
	v840 = v39
	goto L154
L163:
	;
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v1151 != 0 {
		v44 = v805
		goto L5
	} else {
		goto L245
	}
L164:
	;
	v1051 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 1))))
	v1052 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 0, 1))))
	if v1051&v1052 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L213
	}
L165:
	;
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4)))
	v1047 = v839 - v1045
	goto L164
L166:
	;
	if v877 == int32(0) {
		v1047 = v880
		goto L164
	} else {
		goto L180
	}
L167:
	;
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v877 = v873
	v880 = v874 + int32(160)
	goto L166
L168:
	;
	v873 = int32(1)
	goto L167
L169:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v877 = v870
	v880 = v871
	goto L166
L170:
	;
	v870 = int32(1)
	goto L169
L171:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v877 = v865
	v880 = v866 - int32(-64)
	goto L166
L172:
	;
	v865 = int32(1)
	goto L171
L173:
	;
	switch v838 - int32(110) {
	case 0, 1:
		goto L165
	case 2:
		goto L174
	default:
		v2995 = v8
		goto L1
	}
L174:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4)))
	v849 = v839 - v848
	v850 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 2, 1))))
	if v850&int32(4) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L175
	}
L175:
	;
	if v850&int32(2) == int32(0) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v857 != 0 {
		v44 = v805
		goto L5
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	v1047 = v849 + int32(3)
	goto L164
L179:
	;
	v2995 = (v850 ^ int32(-1)) & int32(1)
	goto L1
L180:
	;
	v883 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 0, 1))))
	v884 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 0, 1))))
	if v883&(v884^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L181
	}
L181:
	;
	v888 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 1, 1))))
	v889 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 1, 1))))
	if v888&(v889^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L182
	}
L182:
	;
	v893 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 2, 1))))
	v894 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 2, 1))))
	if v893&(v894^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L183
	}
L183:
	;
	v898 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 3, 1))))
	v899 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 3, 1))))
	if v898&(v899^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L184
	}
L184:
	;
	v903 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 4, 1))))
	v904 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 4, 1))))
	if v903&(v904^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L185
	}
L185:
	;
	v908 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 5, 1))))
	v909 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 5, 1))))
	if v908&(v909^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L186
	}
L186:
	;
	v913 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 6, 1))))
	v914 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 6, 1))))
	if v913&(v914^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L187
	}
L187:
	;
	v918 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 7, 1))))
	v919 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 7, 1))))
	if v918&(v919^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L188
	}
L188:
	;
	v923 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 8, 1))))
	v924 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 8, 1))))
	if v923&(v924^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L189
	}
L189:
	;
	v928 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 9, 1))))
	v929 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 9, 1))))
	if v928&(v929^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L190
	}
L190:
	;
	v933 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 10, 1))))
	v934 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 10, 1))))
	if v933&(v934^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L191
	}
L191:
	;
	v938 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 11, 1))))
	v939 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 11, 1))))
	if v938&(v939^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L192
	}
L192:
	;
	v943 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 12, 1))))
	v944 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 12, 1))))
	if v943&(v944^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L193
	}
L193:
	;
	v948 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 13, 1))))
	v949 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 13, 1))))
	if v948&(v949^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L194
	}
L194:
	;
	v953 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 14, 1))))
	v954 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 14, 1))))
	if v953&(v954^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L195
	}
L195:
	;
	v958 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 15, 1))))
	v959 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 15, 1))))
	if v958&(v959^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L196
	}
L196:
	;
	v963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 16, 1))))
	v964 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 16, 1))))
	if v963&(v964^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L197
	}
L197:
	;
	v968 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 17, 1))))
	v969 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 17, 1))))
	if v968&(v969^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L198
	}
L198:
	;
	v973 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 18, 1))))
	v974 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 18, 1))))
	if v973&(v974^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L199
	}
L199:
	;
	v978 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 19, 1))))
	v979 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 19, 1))))
	if v978&(v979^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L200
	}
L200:
	;
	v983 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 20, 1))))
	v984 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 20, 1))))
	if v983&(v984^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L201
	}
L201:
	;
	v988 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 21, 1))))
	v989 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 21, 1))))
	if v988&(v989^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L202
	}
L202:
	;
	v993 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 22, 1))))
	v994 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 22, 1))))
	if v993&(v994^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L203
	}
L203:
	;
	v998 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 23, 1))))
	v999 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 23, 1))))
	if v998&(v999^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L204
	}
L204:
	;
	v1003 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 24, 1))))
	v1004 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 24, 1))))
	if v1003&(v1004^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L205
	}
L205:
	;
	v1008 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 25, 1))))
	v1009 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 25, 1))))
	if v1008&(v1009^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L206
	}
L206:
	;
	v1013 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 26, 1))))
	v1014 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 26, 1))))
	if v1013&(v1014^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L207
	}
L207:
	;
	v1018 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 27, 1))))
	v1019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 27, 1))))
	if v1018&(v1019^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L208
	}
L208:
	;
	v1023 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 28, 1))))
	v1024 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 28, 1))))
	if v1023&(v1024^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L209
	}
L209:
	;
	v1028 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 29, 1))))
	v1029 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 29, 1))))
	if v1028&(v1029^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L210
	}
L210:
	;
	v1033 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 30, 1))))
	v1034 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 30, 1))))
	if v1033&(v1034^int32(-1)) != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L211
	}
L211:
	;
	v1038 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 31, 1))))
	v1039 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 31, 1))))
	if v1038&(v1039^int32(-1)) == int32(0) {
		goto L163
	} else {
		goto L212
	}
L212:
	;
	v2995 = v8
	goto L1
L213:
	;
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 1, 1))))
	v1055 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 1, 1))))
	if v1054&v1055 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L214
	}
L214:
	;
	v1057 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 2, 1))))
	v1058 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 2, 1))))
	if v1057&v1058 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L215
	}
L215:
	;
	v1060 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 3, 1))))
	v1061 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 3, 1))))
	if v1060&v1061 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L216
	}
L216:
	;
	v1063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 4, 1))))
	v1064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 4, 1))))
	if v1063&v1064 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L217
	}
L217:
	;
	v1066 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 5, 1))))
	v1067 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 5, 1))))
	if v1066&v1067 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L218
	}
L218:
	;
	v1069 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 6, 1))))
	v1070 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 6, 1))))
	if v1069&v1070 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L219
	}
L219:
	;
	v1072 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 7, 1))))
	v1073 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 7, 1))))
	if v1072&v1073 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L220
	}
L220:
	;
	v1075 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 8, 1))))
	v1076 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 8, 1))))
	if v1075&v1076 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L221
	}
L221:
	;
	v1078 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 9, 1))))
	v1079 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 9, 1))))
	if v1078&v1079 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L222
	}
L222:
	;
	v1081 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 10, 1))))
	v1082 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 10, 1))))
	if v1081&v1082 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L223
	}
L223:
	;
	v1084 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 11, 1))))
	v1085 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 11, 1))))
	if v1084&v1085 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L224
	}
L224:
	;
	v1087 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 12, 1))))
	v1088 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 12, 1))))
	if v1087&v1088 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L225
	}
L225:
	;
	v1090 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 13, 1))))
	v1091 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 13, 1))))
	if v1090&v1091 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L226
	}
L226:
	;
	v1093 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 14, 1))))
	v1094 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 14, 1))))
	if v1093&v1094 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L227
	}
L227:
	;
	v1096 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 15, 1))))
	v1097 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 15, 1))))
	if v1096&v1097 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L228
	}
L228:
	;
	v1099 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 16, 1))))
	v1100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 16, 1))))
	if v1099&v1100 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L229
	}
L229:
	;
	v1102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 17, 1))))
	v1103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 17, 1))))
	if v1102&v1103 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L230
	}
L230:
	;
	v1105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 18, 1))))
	v1106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 18, 1))))
	if v1105&v1106 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L231
	}
L231:
	;
	v1108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 19, 1))))
	v1109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 19, 1))))
	if v1108&v1109 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L232
	}
L232:
	;
	v1111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 20, 1))))
	v1112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 20, 1))))
	if v1111&v1112 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L233
	}
L233:
	;
	v1114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 21, 1))))
	v1115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 21, 1))))
	if v1114&v1115 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L234
	}
L234:
	;
	v1117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 22, 1))))
	v1118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 22, 1))))
	if v1117&v1118 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L235
	}
L235:
	;
	v1120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 23, 1))))
	v1121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 23, 1))))
	if v1120&v1121 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L236
	}
L236:
	;
	v1123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 24, 1))))
	v1124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 24, 1))))
	if v1123&v1124 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L237
	}
L237:
	;
	v1126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 25, 1))))
	v1127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 25, 1))))
	if v1126&v1127 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L238
	}
L238:
	;
	v1129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 26, 1))))
	v1130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 26, 1))))
	if v1129&v1130 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L239
	}
L239:
	;
	v1132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 27, 1))))
	v1133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 27, 1))))
	if v1132&v1133 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L240
	}
L240:
	;
	v1135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 28, 1))))
	v1136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 28, 1))))
	if v1135&v1136 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L241
	}
L241:
	;
	v1138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 29, 1))))
	v1139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 29, 1))))
	if v1138&v1139 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L242
	}
L242:
	;
	v1141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 30, 1))))
	v1142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 30, 1))))
	if v1141&v1142 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L243
	}
L243:
	;
	v1144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 31, 1))))
	v1145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 31, 1))))
	if v1144&v1145 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L244
	}
L244:
	;
	goto L163
L245:
	;
	goto L142
L246:
	;
	if v1369 != v1166 {
		v2995 = v8
		goto L1
	} else {
		goto L324
	}
L247:
	;
	if v811 == int32(24) {
		goto L250
	} else {
		goto L251
	}
L248:
	;
	goto L249
L249:
	;
	if base.Ui32(int32(16)) < base.Ui32(v808-int32(6)) {
		v2995 = v8
		goto L1
	} else {
		goto L318
	}
L250:
	;
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v1158 != 0 {
		v44 = v805
		goto L5
	} else {
		goto L253
	}
L251:
	;
	goto L252
L252:
	;
	if base.Ui32(int32(1)) < base.Ui32(v811-int32(15)) {
		v2995 = v8
		goto L1
	} else {
		goto L254
	}
L253:
	;
	goto L142
L254:
	;
	v1163 = int32(16)
	v1164 = base.B2i32(v811 == v1163)
	v1166 = base.B2i32(v808 == v1163)
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v1172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167+v1168*int32(13))), 16204640, 1))))
	switch v1172 - int32(1) {
	case 0:
		goto L263
	case 1:
		goto L262
	case 2:
		goto L261
	case 3:
		goto L260
	case 4:
		goto L259
	case 5, 6, 7:
		goto L258
	case 8, 9, 10:
		goto L257
	case 11, 12, 13:
		goto L256
	case 14, 15, 16:
		goto L255
	default:
		v2995 = v8
		goto L1
	}
L255:
	;
	if v808 != int32(16) {
		v2995 = v8
		goto L1
	} else {
		goto L309
	}
L256:
	;
	if v811 != int32(16) {
		v2995 = v8
		goto L1
	} else {
		goto L300
	}
L257:
	;
	if v808 != int32(16) {
		v2995 = v8
		goto L1
	} else {
		goto L291
	}
L258:
	;
	if v811 != int32(16) {
		v2995 = v8
		goto L1
	} else {
		goto L287
	}
L259:
	;
	if v808 != int32(16) {
		v2995 = v8
		goto L1
	} else {
		goto L282
	}
L260:
	;
	if v811 != int32(16) {
		v2995 = v8
		goto L1
	} else {
		goto L277
	}
L261:
	;
	if v808 == v811 {
		v2995 = v8
		goto L1
	} else {
		goto L273
	}
L262:
	;
	v1184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	if base.B2i32(v808 == v811)^base.B2i32(v1184 == v1185) == int32(0) {
		v2995 = v8
		goto L1
	} else {
		goto L269
	}
L263:
	;
	if v808 != int32(16) {
		v2995 = v8
		goto L1
	} else {
		goto L264
	}
L264:
	;
	if v1164 == int32(0) {
		v2995 = v8
		goto L1
	} else {
		goto L265
	}
L265:
	;
	v1181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v1181 != 0 {
		goto L266
	} else {
		goto L267
	}
L266:
	;
	v1182 = int32(3)
	goto L268
L267:
	;
	v1182 = int32(1)
	goto L268
L268:
	;
	v2950 = v1182
	goto L143
L269:
	;
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v1192 != 0 {
		goto L270
	} else {
		goto L271
	}
L270:
	;
	v1193 = int32(3)
	goto L272
L271:
	;
	v1193 = int32(1)
	goto L272
L272:
	;
	v2950 = v1193
	goto L143
L273:
	;
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v1197 != 0 {
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v1198 = int32(3)
	goto L276
L275:
	;
	v1198 = int32(1)
	goto L276
L276:
	;
	v2950 = v1198
	goto L143
L277:
	;
	v1201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v1206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1201+v1202*int32(30))), 16204048, 1))))
	if v1206 != base.B2i32(v808 == v811) {
		v2995 = v8
		goto L1
	} else {
		goto L278
	}
L278:
	;
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v1211 != 0 {
		goto L279
	} else {
		goto L280
	}
L279:
	;
	v1212 = int32(3)
	goto L281
L280:
	;
	v1212 = int32(1)
	goto L281
L281:
	;
	v2950 = v1212
	goto L143
L282:
	;
	v1215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	v1220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215+v1216*int32(30))), 16204048, 1))))
	if v1220 != base.B2i32(v808 == v811) {
		v2995 = v8
		goto L1
	} else {
		goto L283
	}
L283:
	;
	v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v1225 != 0 {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	v1226 = int32(3)
	goto L286
L285:
	;
	v1226 = int32(1)
	goto L286
L286:
	;
	v2950 = v1226
	goto L143
L287:
	;
	v1229 = int32(0)
	v1230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	v1234 = v1172<<(uint(int32(2))%32) + int32(16204258)
	v1237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1234-int32(24))), 0, 1))))
	if v1230 == v1237 {
		v1369 = v1229
		goto L246
	} else {
		goto L288
	}
L288:
	;
	v1241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1234-int32(23))), 0, 1))))
	if v1230 == v1241 {
		v1369 = v1229
		goto L246
	} else {
		goto L289
	}
L289:
	;
	v1246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1234-int32(22))), 0, 1))))
	if v1230 != v1246 {
		v1369 = int32(1)
		goto L246
	} else {
		goto L290
	}
L290:
	;
	v2995 = v8
	goto L1
L291:
	;
	v1250 = int32(0)
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v1255 = v1172<<(uint(int32(2))%32) + int32(16204258)
	v1258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255-int32(36))), 0, 1))))
	if v1251 == v1258 {
		v1269 = v1250
		goto L292
	} else {
		goto L293
	}
L292:
	;
	if v1269 != v1164 {
		v2995 = v8
		goto L1
	} else {
		goto L296
	}
L293:
	;
	v1262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255-int32(35))), 0, 1))))
	if v1251 == v1262 {
		v1269 = v1250
		goto L292
	} else {
		goto L294
	}
L294:
	;
	v1267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255-int32(34))), 0, 1))))
	if v1251 != v1267 {
		v1269 = int32(1)
		goto L292
	} else {
		goto L295
	}
L295:
	;
	v2995 = v8
	goto L1
L296:
	;
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v1273 != 0 {
		goto L297
	} else {
		goto L298
	}
L297:
	;
	v1274 = int32(3)
	goto L299
L298:
	;
	v1274 = int32(1)
	goto L299
L299:
	;
	v2950 = v1274
	goto L143
L300:
	;
	v1277 = int32(0)
	v1278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	v1282 = v1172<<(uint(int32(2))%32) + int32(16204258)
	v1285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282-int32(48))), 0, 1))))
	v1289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1278+v1285*int32(30))), 16204048, 1))))
	if v1289 == v1277 {
		v1306 = v1277
		goto L301
	} else {
		goto L302
	}
L301:
	;
	if v1306 != v1166 {
		v2995 = v8
		goto L1
	} else {
		goto L305
	}
L302:
	;
	v1294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282-int32(47))), 0, 1))))
	v1298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294*int32(30)+v1278)), 16204048, 1))))
	if v1298 == int32(0) {
		v1306 = v1277
		goto L301
	} else {
		goto L303
	}
L303:
	;
	v1304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282-int32(45))), 0, 1))))
	if v1278 != v1304 {
		v1306 = int32(1)
		goto L301
	} else {
		goto L304
	}
L304:
	;
	v2995 = v8
	goto L1
L305:
	;
	v1310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v1310 != 0 {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v1311 = int32(3)
	goto L308
L307:
	;
	v1311 = int32(1)
	goto L308
L308:
	;
	v2950 = v1311
	goto L143
L309:
	;
	v1314 = int32(0)
	v1315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v1319 = v1172<<(uint(int32(2))%32) + int32(16204258)
	v1322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319-int32(60))), 0, 1))))
	v1326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1315+v1322*int32(30))), 16204048, 1))))
	if v1326 == v1314 {
		v1343 = v1314
		goto L310
	} else {
		goto L311
	}
L310:
	;
	if v1343 != v1164 {
		v2995 = v8
		goto L1
	} else {
		goto L314
	}
L311:
	;
	v1331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319-int32(59))), 0, 1))))
	v1335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331*int32(30)+v1315)), 16204048, 1))))
	if v1335 == int32(0) {
		v1343 = v1314
		goto L310
	} else {
		goto L312
	}
L312:
	;
	v1341 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1319-int32(57))), 0, 1))))
	if v1315 != v1341 {
		v1343 = int32(1)
		goto L310
	} else {
		goto L313
	}
L313:
	;
	v2995 = v8
	goto L1
L314:
	;
	v1347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v1347 != 0 {
		goto L315
	} else {
		goto L316
	}
L315:
	;
	v1348 = int32(3)
	goto L317
L316:
	;
	v1348 = int32(1)
	goto L317
L317:
	;
	v2950 = v1348
	goto L143
L318:
	;
	if base.Ui32(int32(20)) < base.Ui32(v811-int32(6)) {
		v2995 = v8
		goto L1
	} else {
		goto L319
	}
L319:
	;
	v1362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808*int32(21)+v811+int32(16204140))), 0, 1))))
	if v1362 == int32(0) {
		v2995 = v8
		goto L1
	} else {
		goto L320
	}
L320:
	;
	v1367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v1367 != 0 {
		goto L321
	} else {
		goto L322
	}
L321:
	;
	v1368 = int32(3)
	goto L323
L322:
	;
	v1368 = int32(1)
	goto L323
L323:
	;
	v2950 = v1368
	goto L143
L324:
	;
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v1373 != 0 {
		goto L325
	} else {
		goto L326
	}
L325:
	;
	v1374 = int32(3)
	goto L327
L326:
	;
	v1374 = int32(1)
	goto L327
L327:
	;
	v2950 = v1374
	goto L143
L328:
	;
	v1381 = v805
	goto L330
L329:
	;
	v1381 = l5
	goto L330
L330:
	;
	v1383 = v1377 + int32(4)
	v1384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1375)), 0, 4)))
	v1392 = v1384
	v1394 = v1375
	goto L331
L331:
	;
	v1410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1378)), 0, 4)))
	switch v1410 - int32(6) {
	case 0:
		goto L349
	case 1:
		goto L350
	case 2:
		goto L347
	case 3:
		goto L348
	case 4:
		goto L345
	case 5:
		goto L346
	default:
		v2995 = v8
		goto L1
	case 9, 10:
		goto L339
	case 11, 15:
		goto L342
	case 12:
		goto L343
	case 13:
		goto L344
	case 14:
		goto L341
	case 17, 19:
		goto L340
	case 18:
		goto L333
	case 23:
		goto L352
	case 25:
		goto L351
	case 104:
		goto L337
	case 105:
		goto L338
	case 106:
		goto L335
	case 107:
		goto L334
	}
L332:
	;
	v2949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v2949 != 0 {
		v44 = v805
		goto L5
	} else {
		goto L669
	}
L333:
	;
	v2946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 4, 4)))
	if v2946 != int32(-1) {
		v1392 = v2946
		v1394 = v1394 + int32(4)
		goto L331
	} else {
		goto L668
	}
L334:
	;
	v2826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 0, 4)))
	v2827 = v1381 - v2826
	v2830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 0, 4)))
	v2831 = v1381 - v2830
	v2832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v2835 = v2827 + int32(3)
	v2836 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2827+int32(2))), 0, 1))))
	if v2836&int32(1) != 0 {
		goto L648
	} else {
		goto L649
	}
L335:
	;
	v1805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 0, 4)))
	v1806 = v1381 - v1805
	v1807 = int32(2)
	v1809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v1835 = v1806 + int32(3)
	v1836 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1806+v1807)), 0, 1))))
	if v1836&v1807 != 0 {
		goto L459
	} else {
		goto L460
	}
L336:
	;
	v1792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 0, 4)))
	v1797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381-v1792+int32(base.Ui32(v1392)>>(uint(int32(3))%32)))), 0, 1))))
	if int32(base.Ui32(v1797)>>(uint(v1392&int32(7))%32))&int32(1) == int32(0) {
		goto L333
	} else {
		goto L457
	}
L337:
	;
	if base.Ui32(int32(255)) < base.Ui32(v1392) {
		goto L333
	} else {
		goto L456
	}
L338:
	;
	if base.Ui32(v1392) <= base.Ui32(int32(255)) {
		goto L336
	} else {
		goto L455
	}
L339:
	;
	v1594 = base.I32_div_s(v1392, int32(128))
	v1595 = int32(1)
	v1599 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594<<(uint(v1595)%32)+int32(16106256))), 0, 2))))
	v1610 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1599<<(uint(int32(8))%32)+int32(16123664)+(v1392-v1594<<(uint(int32(7))%32))<<(uint(v1595)%32))), 0, 2))))
	v1614 = v1610*int32(12) + int32(16087488)
	v1616 = base.B2i32(v1410 == int32(15))
	v1617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 0, 4)))
	v1618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 0, 4)))
	switch v1618 {
	case 0:
		goto L420
	case 1:
		goto L419
	case 2:
		goto L418
	case 3:
		goto L417
	case 4:
		goto L416
	case 5:
		goto L415
	case 6, 7:
		goto L414
	case 8:
		goto L413
	case 9:
		goto L412
	default:
		v2995 = v8
		goto L1
	}
L340:
	;
	if base.Ui32(v1392-int32(10)) < base.Ui32(int32(4)) {
		v2995 = v8
		goto L1
	} else {
		goto L408
	}
L341:
	;
	if base.Ui32(v1392-int32(10)) < base.Ui32(int32(4)) {
		goto L333
	} else {
		goto L405
	}
L342:
	;
	if base.Ui32(v1392-int32(10)) < base.Ui32(int32(4)) {
		v2995 = v8
		goto L1
	} else {
		goto L402
	}
L343:
	;
	if v1392 <= int32(6157) {
		goto L389
	} else {
		goto L390
	}
L344:
	;
	if v1392 <= int32(6157) {
		goto L376
	} else {
		goto L377
	}
L345:
	;
	if base.Ui32(int32(255)) < base.Ui32(v1392) {
		v2995 = v8
		goto L1
	} else {
		goto L374
	}
L346:
	;
	if base.Ui32(int32(254)) < base.Ui32(v1392) {
		goto L333
	} else {
		goto L372
	}
L347:
	;
	if base.Ui32(int32(255)) < base.Ui32(v1392) {
		v2995 = v8
		goto L1
	} else {
		goto L370
	}
L348:
	;
	if base.Ui32(int32(255)) < base.Ui32(v1392) {
		goto L333
	} else {
		goto L368
	}
L349:
	;
	if base.Ui32(int32(255)) < base.Ui32(v1392) {
		v2995 = v8
		goto L1
	} else {
		goto L366
	}
L350:
	;
	if base.Ui32(int32(255)) < base.Ui32(v1392) {
		goto L333
	} else {
		goto L364
	}
L351:
	;
	v1445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 0, 4)))
	v1455 = v1445
	v1456 = v1383
	goto L357
L352:
	;
	v1413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 0, 4)))
	v1423 = v1413
	v1424 = v1383
	goto L353
L353:
	;
	if v1392 == v1423 {
		v2995 = v8
		goto L1
	} else {
		goto L355
	}
L354:
	;
	goto L333
L355:
	;
	v1440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1424)), 0, 4)))
	if v1440 != int32(-1) {
		v1423 = v1440
		v1424 = v1424 + int32(4)
		goto L353
	} else {
		goto L356
	}
L356:
	;
	goto L354
L357:
	;
	if v1392 != v1455 {
		goto L359
	} else {
		goto L360
	}
L358:
	;
	if v1392 != int32(-1) {
		goto L333
	} else {
		goto L363
	}
L359:
	;
	v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1456)), 0, 4)))
	if v1472 != int32(-1) {
		v1455 = v1472
		v1456 = v1456 + int32(4)
		goto L357
	} else {
		goto L362
	}
L360:
	;
	goto L361
L361:
	;
	goto L358
L362:
	;
	v2995 = v8
	goto L1
L363:
	;
	v2995 = v8
	goto L1
L364:
	;
	v1481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v1483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1481+v1392)), 0, 1))))
	if v1483&int32(8) == int32(0) {
		goto L333
	} else {
		goto L365
	}
L365:
	;
	v2995 = v8
	goto L1
L366:
	;
	v1490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v1492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490+v1392)), 0, 1))))
	if v1492&int32(8) != 0 {
		goto L333
	} else {
		goto L367
	}
L367:
	;
	v2995 = v8
	goto L1
L368:
	;
	v1497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v1499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1497+v1392)), 0, 1))))
	if v1499&int32(1) == int32(0) {
		goto L333
	} else {
		goto L369
	}
L369:
	;
	v2995 = v8
	goto L1
L370:
	;
	v1506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v1508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1506+v1392)), 0, 1))))
	if v1508&int32(1) != 0 {
		goto L333
	} else {
		goto L371
	}
L371:
	;
	v2995 = v8
	goto L1
L372:
	;
	v1513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v1515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513+v1392)), 0, 1))))
	if v1515&int32(16) == int32(0) {
		goto L333
	} else {
		goto L373
	}
L373:
	;
	v2995 = v8
	goto L1
L374:
	;
	v1522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v1524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1522+v1392)), 0, 1))))
	if v1524&int32(16) != 0 {
		goto L333
	} else {
		goto L375
	}
L375:
	;
	v2995 = v8
	goto L1
L376:
	;
	if v1392 <= int32(159) {
		goto L379
	} else {
		goto L380
	}
L377:
	;
	goto L378
L378:
	;
	switch v1392 + int32(-8192) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 47, 95:
		v2995 = v8
		goto L1
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto L333
	default:
		goto L386
	}
L379:
	;
	if v1392 == int32(9) {
		v2995 = v8
		goto L1
	} else {
		goto L382
	}
L380:
	;
	goto L381
L381:
	;
	if v1392 == int32(160) {
		v2995 = v8
		goto L1
	} else {
		goto L384
	}
L382:
	;
	if v1392 != int32(32) {
		goto L333
	} else {
		goto L383
	}
L383:
	;
	v2995 = v8
	goto L1
L384:
	;
	if v1392 != int32(5760) {
		goto L333
	} else {
		goto L385
	}
L385:
	;
	v2995 = v8
	goto L1
L386:
	;
	if v1392 == int32(6158) {
		v2995 = v8
		goto L1
	} else {
		goto L387
	}
L387:
	;
	if v1392 != int32(12288) {
		goto L333
	} else {
		goto L388
	}
L388:
	;
	v2995 = v8
	goto L1
L389:
	;
	if v1392 <= int32(159) {
		goto L392
	} else {
		goto L393
	}
L390:
	;
	goto L391
L391:
	;
	switch v1392 + int32(-8192) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 47, 95:
		goto L333
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		v2995 = v8
		goto L1
	default:
		goto L399
	}
L392:
	;
	if v1392 == int32(9) {
		goto L333
	} else {
		goto L395
	}
L393:
	;
	goto L394
L394:
	;
	if v1392 == int32(160) {
		goto L333
	} else {
		goto L397
	}
L395:
	;
	if v1392 == int32(32) {
		goto L333
	} else {
		goto L396
	}
L396:
	;
	v2995 = v8
	goto L1
L397:
	;
	if v1392 == int32(5760) {
		goto L333
	} else {
		goto L398
	}
L398:
	;
	v2995 = v8
	goto L1
L399:
	;
	if v1392 == int32(6158) {
		goto L333
	} else {
		goto L400
	}
L400:
	;
	if v1392 == int32(12288) {
		goto L333
	} else {
		goto L401
	}
L401:
	;
	v2995 = v8
	goto L1
L402:
	;
	if base.Ui32(v1392-int32(8232)) < base.Ui32(int32(2)) {
		v2995 = v8
		goto L1
	} else {
		goto L403
	}
L403:
	;
	if v1392 != int32(133) {
		goto L333
	} else {
		goto L404
	}
L404:
	;
	v2995 = v8
	goto L1
L405:
	;
	if base.Ui32(v1392-int32(8232)) < base.Ui32(int32(2)) {
		goto L333
	} else {
		goto L406
	}
L406:
	;
	if v1392 == int32(133) {
		goto L333
	} else {
		goto L407
	}
L407:
	;
	v2995 = v8
	goto L1
L408:
	;
	if base.Ui32(v1392-int32(8232)) < base.Ui32(int32(2)) {
		v2995 = v8
		goto L1
	} else {
		goto L409
	}
L409:
	;
	if v1392 != int32(133) {
		goto L333
	} else {
		goto L410
	}
L410:
	;
	v2995 = v8
	goto L1
L411:
	;
	if v1410 == int32(15) {
		goto L333
	} else {
		goto L454
	}
L412:
	;
	v1726 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 3, 1))))
	v1740 = v1726<<(uint(int32(2))%32) + int32(16082896)
	goto L447
L413:
	;
	v1715 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 1, 1))))
	v1718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1715<<(uint(int32(2))%32))), 16075744, 4)))
	switch v1718 - int32(1) {
	case 0, 2:
		goto L411
	default:
		goto L445
	}
L414:
	;
	if v1392 <= int32(6157) {
		goto L430
	} else {
		goto L431
	}
L415:
	;
	v1670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 1, 1))))
	v1673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670<<(uint(int32(2))%32))), 16075744, 4)))
	if base.B2i32(v1410 == int32(15))^base.B2i32(v1673&int32(-3) != int32(1)) != 0 {
		goto L333
	} else {
		goto L428
	}
L416:
	;
	v1645 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 0, 1))))
	if v1617 == v1645 {
		goto L411
	} else {
		goto L426
	}
L417:
	;
	v1642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 0, 1))))
	if base.B2i32(v1410 == int32(15))^base.B2i32(v1617 != v1642) != 0 {
		goto L333
	} else {
		goto L425
	}
L418:
	;
	v1637 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 1, 1))))
	if base.B2i32(v1410 == int32(15))^base.B2i32(v1617 != v1637) != 0 {
		goto L333
	} else {
		goto L424
	}
L419:
	;
	v1629 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 1, 1))))
	v1632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1629<<(uint(int32(2))%32))), 16075744, 4)))
	if base.B2i32(v1410 == int32(15))^base.B2i32(v1617 != v1632) != 0 {
		goto L333
	} else {
		goto L423
	}
L420:
	;
	v1619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 1, 1))))
	switch v1619 - int32(5) {
	case 0, 4:
		goto L411
	default:
		goto L421
	}
L421:
	;
	if base.B2i32(v1410 == int32(15))^base.B2i32(v1619 != int32(8)) != 0 {
		goto L333
	} else {
		goto L422
	}
L422:
	;
	v2995 = v8
	goto L1
L423:
	;
	v2995 = v8
	goto L1
L424:
	;
	v2995 = v8
	goto L1
L425:
	;
	v2995 = v8
	goto L1
L426:
	;
	v1647 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 8, 2))))
	v1659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1647&int32(1023)<<(uint(int32(2))%32)+int32(16084048)+int32(base.Ui32(v1617)>>(uint(int32(3))%32))&int32(536870908))), 0, 4)))
	if (int32(base.Ui32(v1659)>>(uint(v1617)%32))^base.B2i32(v1410 == int32(15))^int32(-1))&int32(1) != 0 {
		goto L333
	} else {
		goto L427
	}
L427:
	;
	v2995 = v8
	goto L1
L428:
	;
	v2995 = v8
	goto L1
L429:
	;
	v1708 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 1, 1))))
	v1711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1708<<(uint(int32(2))%32))), 16075744, 4)))
	if base.B2i32(v1410 == int32(15))^base.B2i32(v1711 != int32(6)) != 0 {
		goto L333
	} else {
		goto L444
	}
L430:
	;
	if v1392 <= int32(132) {
		goto L433
	} else {
		goto L434
	}
L431:
	;
	goto L432
L432:
	;
	switch v1392 + int32(-8192) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		goto L411
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto L429
	default:
		goto L441
	}
L433:
	;
	v1684 = v1392 - int32(9)
	if base.Ui32(int32(23)) < base.Ui32(v1684) {
		goto L429
	} else {
		goto L436
	}
L434:
	;
	goto L435
L435:
	;
	if v1392 == int32(133) {
		goto L411
	} else {
		goto L438
	}
L436:
	;
	if int32(1)<<(uint(v1684)%32)&int32(8388639) == int32(0) {
		goto L429
	} else {
		goto L437
	}
L437:
	;
	goto L411
L438:
	;
	if v1392 == int32(160) {
		goto L411
	} else {
		goto L439
	}
L439:
	;
	if v1392 != int32(5760) {
		goto L429
	} else {
		goto L440
	}
L440:
	;
	goto L411
L441:
	;
	if v1392 == int32(6158) {
		goto L411
	} else {
		goto L442
	}
L442:
	;
	if v1392 == int32(12288) {
		goto L411
	} else {
		goto L443
	}
L443:
	;
	goto L429
L444:
	;
	v2995 = v8
	goto L1
L445:
	;
	if base.B2i32(v1410 == int32(15))^base.B2i32(v1392 != int32(95)) != 0 {
		goto L333
	} else {
		goto L446
	}
L446:
	;
	v2995 = v8
	goto L1
L447:
	;
	v1756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740)), 0, 4)))
	if base.Ui32(v1392) < base.Ui32(v1756) {
		goto L449
	} else {
		goto L450
	}
L448:
	;
	goto L411
L449:
	;
	if v1616 == int32(0) {
		goto L333
	} else {
		goto L452
	}
L450:
	;
	goto L451
L451:
	;
	if v1392 != v1756 {
		v1740 = v1740 + int32(4)
		goto L447
	} else {
		goto L453
	}
L452:
	;
	v2995 = v8
	goto L1
L453:
	;
	goto L448
L454:
	;
	v2995 = v8
	goto L1
L455:
	;
	v2995 = v8
	goto L1
L456:
	;
	goto L336
L457:
	;
	v2995 = v8
	goto L1
L458:
	;
	if v2823 == int32(0) {
		goto L333
	} else {
		goto L646
	}
L459:
	;
	if base.Ui32(v1392) <= base.Ui32(int32(255)) {
		goto L462
	} else {
		goto L463
	}
L460:
	;
	v1852 = v1835
	goto L461
L461:
	;
	v1855 = int32(1)
	v1856 = (v1836 ^ int32(-1)) & v1855
	v1857 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1852)), 0, 1))))
	if base.Ui32((v1857-int32(3))&int32(255)) <= base.Ui32(v1855) {
		goto L466
	} else {
		goto L467
	}
L462:
	;
	v1844 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1835+int32(base.Ui32(v1392)>>(uint(int32(3))%32)))), 0, 1))))
	v2823 = int32(base.Ui32(v1844)>>(uint(v1392&int32(7))%32)) & int32(1)
	goto L458
L463:
	;
	goto L464
L464:
	;
	v1852 = v1806 + int32(35)
	goto L461
L465:
	;
	v2823 = v2773
	goto L458
L466:
	;
	v1866 = int32(-6)
	v1875 = int32(-10)
	v1893 = base.B2i32(base.Ui32(v1392-int32(8298)) < base.Ui32(int32(-4)))
	v1898 = base.I32_div_s(v1392, int32(128))
	v1899 = int32(1)
	v1903 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1898<<(uint(v1899)%32)+int32(16106256))), 0, 2))))
	v1914 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1903<<(uint(int32(8))%32)+int32(16123664)+(v1392-v1898<<(uint(int32(7))%32))<<(uint(v1899)%32))), 0, 2))))
	v1918 = v1914*int32(12) + int32(16087488)
	v1924 = v1392 - int32(9)
	v1952 = v1857
	v1954 = v1852
	goto L469
L467:
	;
	v2200 = v1857
	v2202 = v1852
	goto L468
L468:
	;
	if base.Ui32(v2200&int32(255)) <= base.Ui32(int32(15)) {
		goto L553
	} else {
		goto L554
	}
L469:
	;
	v1981 = base.B2i32(v1952&int32(255) == int32(3))
	v1982 = int32(0)
	v1985 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954+int32(1))), 0, 1))))
	switch v1985 {
	case 0:
		goto L487
	case 1:
		goto L486
	case 2:
		goto L485
	case 3:
		goto L484
	case 4:
		goto L483
	case 5:
		goto L482
	case 6, 7:
		goto L481
	case 8:
		goto L480
	default:
		v2773 = v1982
		goto L465
	case 10:
		goto L479
	case 11:
		goto L478
	case 12:
		goto L477
	case 14:
		goto L476
	case 15:
		goto L475
	case 16:
		goto L474
	case 17:
		goto L473
	}
L470:
	;
	v2200 = v2192
	v2202 = v2191
	goto L468
L471:
	;
	v2190 = int32(3)
	v2191 = v1954 + v2190
	v2192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2191)), 0, 1))))
	if base.Ui32((v2192-v2190)&int32(255)) < base.Ui32(int32(2)) {
		v1952 = v2192
		v1954 = v2191
		goto L469
	} else {
		goto L552
	}
L472:
	;
	v2179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 1, 1))))
	v2182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2179<<(uint(int32(2))%32))), 16075744, 4)))
	if v1981^base.B2i32(v2182 != int32(6)) == int32(0) {
		goto L471
	} else {
		goto L551
	}
L473:
	;
	if v1981^base.B2i32(base.Ui32(v1392-int32(65319)) < base.Ui32(v1866))&base.B2i32(base.Ui32(v1392-int32(65351)) < base.Ui32(v1866))&(base.B2i32(base.Ui32(v1392-int32(58)) < base.Ui32(v1875))&base.B2i32(base.Ui32(v1392&int32(-33)-int32(71)) < base.Ui32(v1866))&base.B2i32(base.Ui32(v1392-int32(65306)) < base.Ui32(v1875))) == int32(0) {
		goto L471
	} else {
		goto L550
	}
L474:
	;
	v2163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 1, 1))))
	v2166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2163<<(uint(int32(2))%32))), 16075744, 4)))
	if base.B2i32(v2166 != int32(4))&(base.B2i32(base.Ui32(int32(127)) < base.Ui32(v1392))|base.B2i32(v2166 != int32(5)))^v1981 == int32(0) {
		goto L471
	} else {
		goto L549
	}
L475:
	;
	v2147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 1, 1))))
	if base.Ui32(int32(253)) < base.Ui32((v2147-int32(29))&int32(255)) {
		v2161 = int32(0)
		goto L545
	} else {
		goto L546
	}
L476:
	;
	v2131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 1, 1))))
	v2134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2131<<(uint(int32(2))%32))), 16075744, 4)))
	switch v2134 {
	case 0:
		goto L540
	default:
		goto L539
	case 6:
		v2144 = v1982
		goto L538
	}
L477:
	;
	v2111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 10, 2))))
	v2114 = int32(2)
	v2120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954+v2114)), 0, 1))))
	v2126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2111&int32(4095)<<(uint(v2114)%32)+int32(16085952)+int32(base.Ui32(v2120)>>(uint(int32(3))%32))&int32(28))), 0, 4)))
	if (v1981^int32(base.Ui32(v2126)>>(uint(v2120)%32)))&int32(1) != 0 {
		goto L471
	} else {
		goto L537
	}
L478:
	;
	v2103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954+int32(2))), 0, 1))))
	v2104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 8, 2))))
	if v1981^base.B2i32(v2103 != int32(base.Ui32(v2104)>>(uint(int32(11))%32))) == int32(0) {
		goto L471
	} else {
		goto L536
	}
L479:
	;
	if base.B2i32(base.Ui32(int32(159)) < base.Ui32(v1392)) == int32(0) {
		goto L527
	} else {
		goto L528
	}
L480:
	;
	v2072 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 1, 1))))
	v2075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2072<<(uint(int32(2))%32))), 16075744, 4)))
	if v2075 == int32(1) {
		goto L521
	} else {
		goto L522
	}
L481:
	;
	if base.B2i32(int32(6157) < v1392) == int32(0) {
		goto L506
	} else {
		goto L507
	}
L482:
	;
	v2047 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 1, 1))))
	v2050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2047<<(uint(int32(2))%32))), 16075744, 4)))
	if v2050 != int32(1) {
		goto L500
	} else {
		goto L501
	}
L483:
	;
	v2025 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954+int32(2))), 0, 1))))
	v2026 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 0, 1))))
	if v2025 != v2026 {
		goto L495
	} else {
		goto L496
	}
L484:
	;
	v2017 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954+int32(2))), 0, 1))))
	v2018 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 0, 1))))
	if v1981^base.B2i32(v2017 != v2018) == int32(0) {
		goto L471
	} else {
		goto L494
	}
L485:
	;
	v2009 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954+int32(2))), 0, 1))))
	v2010 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 1, 1))))
	if v1981^base.B2i32(v2009 != v2010) == int32(0) {
		goto L471
	} else {
		goto L493
	}
L486:
	;
	v1996 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 1, 1))))
	v1997 = int32(2)
	v1999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1996<<(uint(v1997)%32))), 16075744, 4)))
	v2002 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954+v1997)), 0, 1))))
	if v1981^base.B2i32(v1999 != v2002) == int32(0) {
		goto L471
	} else {
		goto L492
	}
L487:
	;
	v1986 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 1, 1))))
	switch v1986 - int32(5) {
	case 0, 4:
		goto L488
	default:
		goto L489
	}
L488:
	;
	if v1981 == int32(0) {
		goto L471
	} else {
		goto L491
	}
L489:
	;
	if v1981^base.B2i32(v1986 != int32(8)) == int32(0) {
		goto L471
	} else {
		goto L490
	}
L490:
	;
	v2823 = v1856
	goto L458
L491:
	;
	v2823 = v1856
	goto L458
L492:
	;
	v2823 = v1856
	goto L458
L493:
	;
	v2823 = v1856
	goto L458
L494:
	;
	v2823 = v1856
	goto L458
L495:
	;
	v2028 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 8, 2))))
	v2040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2028&int32(1023)<<(uint(int32(2))%32)+int32(16084048)+int32(base.Ui32(v2025)>>(uint(int32(3))%32))&int32(28))), 0, 4)))
	if (v1981^int32(base.Ui32(v2040)>>(uint(v2025)%32)))&int32(1) != 0 {
		goto L471
	} else {
		goto L498
	}
L496:
	;
	goto L497
L497:
	;
	if v1981 == int32(0) {
		goto L471
	} else {
		goto L499
	}
L498:
	;
	v2823 = v1856
	goto L458
L499:
	;
	v2823 = v1856
	goto L458
L500:
	;
	if v1981^base.B2i32(v2050 != int32(3)) == int32(0) {
		goto L471
	} else {
		goto L503
	}
L501:
	;
	goto L502
L502:
	;
	if v1981 == int32(0) {
		goto L471
	} else {
		goto L504
	}
L503:
	;
	v2823 = v1856
	goto L458
L504:
	;
	v2823 = v1856
	goto L458
L505:
	;
	if v1981 == int32(0) {
		goto L471
	} else {
		goto L520
	}
L506:
	;
	if base.B2i32(int32(132) < v1392) == int32(0) {
		goto L509
	} else {
		goto L510
	}
L507:
	;
	goto L508
L508:
	;
	switch v1392 + int32(-8192) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		goto L505
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto L472
	default:
		goto L517
	}
L509:
	;
	if base.Ui32(int32(23)) < base.Ui32(v1924) {
		goto L472
	} else {
		goto L512
	}
L510:
	;
	goto L511
L511:
	;
	if v1392 == int32(133) {
		goto L505
	} else {
		goto L514
	}
L512:
	;
	if int32(1)<<(uint(v1924)%32)&int32(8388639) != 0 {
		goto L505
	} else {
		goto L513
	}
L513:
	;
	goto L472
L514:
	;
	if v1392 == int32(160) {
		goto L505
	} else {
		goto L515
	}
L515:
	;
	if base.B2i32(v1392 == int32(5760)) == int32(0) {
		goto L472
	} else {
		goto L516
	}
L516:
	;
	goto L505
L517:
	;
	if v1392 == int32(12288) {
		goto L505
	} else {
		goto L518
	}
L518:
	;
	if v1392 != int32(6158) {
		goto L472
	} else {
		goto L519
	}
L519:
	;
	goto L505
L520:
	;
	v2823 = v1856
	goto L458
L521:
	;
	if v1981 == int32(0) {
		goto L471
	} else {
		goto L526
	}
L522:
	;
	if v2072 == int32(12) {
		goto L521
	} else {
		goto L523
	}
L523:
	;
	if v2075 == int32(3) {
		goto L521
	} else {
		goto L524
	}
L524:
	;
	if v1981^base.B2i32(v2072 != int32(16)) == int32(0) {
		goto L471
	} else {
		goto L525
	}
L525:
	;
	v2823 = v1856
	goto L458
L526:
	;
	v2823 = v1856
	goto L458
L527:
	;
	if v1392 == int32(36) {
		goto L530
	} else {
		goto L531
	}
L528:
	;
	goto L529
L529:
	;
	if v1981^base.B2i32(v1392&int32(-2048) == int32(55296)) == int32(0) {
		goto L471
	} else {
		goto L535
	}
L530:
	;
	if v1981 == int32(0) {
		goto L471
	} else {
		goto L534
	}
L531:
	;
	if v1392 == int32(64) {
		goto L530
	} else {
		goto L532
	}
L532:
	;
	if v1981^base.B2i32(v1392 != int32(96)) == int32(0) {
		goto L471
	} else {
		goto L533
	}
L533:
	;
	v2823 = v1856
	goto L458
L534:
	;
	v2823 = v1856
	goto L458
L535:
	;
	v2823 = v1856
	goto L458
L536:
	;
	v2823 = v1856
	goto L458
L537:
	;
	v2823 = v1856
	goto L458
L538:
	;
	if v1981 != v2144 {
		goto L471
	} else {
		goto L544
	}
L539:
	;
	v2144 = int32(1)
	goto L538
L540:
	;
	if v2131&int32(255) != int32(1) {
		v2144 = v1982
		goto L538
	} else {
		goto L541
	}
L541:
	;
	if v1392 == int32(1564) {
		v2144 = v1982
		goto L538
	} else {
		goto L542
	}
L542:
	;
	if v1392 == int32(6158) {
		v2144 = v1982
		goto L538
	} else {
		goto L543
	}
L543:
	;
	v2144 = v1893
	goto L538
L544:
	;
	v2823 = v1856
	goto L458
L545:
	;
	if v2161 != v1981 {
		goto L471
	} else {
		goto L548
	}
L546:
	;
	v2157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2147<<(uint(int32(2))%32))), 16075744, 4)))
	if v2157 != 0 {
		v2161 = int32(1)
		goto L545
	} else {
		goto L547
	}
L547:
	;
	v2161 = base.B2i32(v2147 == int32(1)) & (v1893 & base.B2i32(v1392 != int32(1564)))
	goto L545
L548:
	;
	v2823 = v1856
	goto L458
L549:
	;
	v2823 = v1856
	goto L458
L550:
	;
	v2823 = v1856
	goto L458
L551:
	;
	v2823 = v1856
	goto L458
L552:
	;
	goto L470
L553:
	;
	if v2200&int32(255) != 0 {
		goto L556
	} else {
		goto L557
	}
L554:
	;
	goto L555
L555:
	;
	v2547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2202)), 3, 1))))
	v2550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2202)), 2, 1))))
	v2554 = v1809 - (v2547<<(uint(int32(1))%32) | v2550<<(uint(int32(9))%32))
	v2555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2202)), 1, 1))))
	if base.Ui32(int32(32768)) <= base.Ui32(v1392) {
		goto L604
	} else {
		goto L605
	}
L556:
	;
	v2233 = v2200
	v2235 = v2202
	goto L559
L557:
	;
	goto L558
L558:
	;
	v2823 = v1836 & int32(1)
	goto L458
L559:
	;
	v2260 = v2235 + int32(2)
	v2261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2235)), 1, 1))))
	if base.Ui32(v2261) < base.Ui32(int32(192)) {
		v2373 = v2261
		v2377 = v2260
		goto L561
	} else {
		goto L562
	}
L560:
	;
	goto L558
L561:
	;
	if v2233&int32(255) == int32(1) {
		goto L576
	} else {
		goto L577
	}
L562:
	;
	if v2261&int32(32) == int32(0) {
		goto L563
	} else {
		goto L564
	}
L563:
	;
	v2272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2235)), 2, 1))))
	v2373 = v2261<<(uint(int32(6))%32)&int32(1984) | v2272&int32(63)
	v2377 = v2235 + int32(3)
	goto L561
L564:
	;
	goto L565
L565:
	;
	v2278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2260)), 0, 1))))
	v2280 = v2278 & int32(63)
	if v2261&int32(16) == int32(0) {
		goto L566
	} else {
		goto L567
	}
L566:
	;
	v2285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2235)), 3, 1))))
	v2373 = v2285&int32(63) | (v2261<<(uint(int32(12))%32)&int32(61440) | v2280<<(uint(int32(6))%32))
	v2377 = v2235 + int32(4)
	goto L561
L567:
	;
	goto L568
L568:
	;
	if v2261&int32(8) == int32(0) {
		goto L569
	} else {
		goto L570
	}
L569:
	;
	v2302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2235)), 4, 1))))
	v2303 = int32(63)
	v2312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2235)), 3, 1))))
	v2373 = v2302&v2303 | (v2261<<(uint(int32(18))%32)&int32(1835008) | v2280<<(uint(int32(12))%32) | v2312&v2303<<(uint(int32(6))%32))
	v2377 = v2235 + int32(5)
	goto L561
L570:
	;
	goto L571
L571:
	;
	v2321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2235)), 5, 1))))
	v2322 = int32(63)
	v2323 = v2321 & v2322
	v2324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2235)), 4, 1))))
	v2326 = v2324 & v2322
	v2327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2235)), 3, 1))))
	v2329 = v2327 & v2322
	if v2261&int32(4) == int32(0) {
		goto L572
	} else {
		goto L573
	}
L572:
	;
	v2344 = int32(6)
	v2373 = v2261<<(uint(int32(24))%32)&int32(50331648) | v2280<<(uint(int32(18))%32) | v2329<<(uint(int32(12))%32) | v2326<<(uint(v2344)%32) | v2323
	v2377 = v2235 + v2344
	goto L561
L573:
	;
	goto L574
L574:
	;
	v2350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2235)), 6, 1))))
	v2373 = v2350&int32(63) | (v2261<<(uint(int32(30))%32)&int32(1073741824) | v2280<<(uint(int32(24))%32) | v2329<<(uint(int32(18))%32) | v2326<<(uint(int32(12))%32) | v2323<<(uint(int32(6))%32))
	v2377 = v2235 + int32(7)
	goto L561
L575:
	;
	v2517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 0, 1))))
	if v2517 != 0 {
		v2233 = v2517
		v2235 = v2513
		goto L559
	} else {
		goto L601
	}
L576:
	;
	if base.Ui32(v2373) < base.Ui32(v1392) {
		v2513 = v2377
		goto L575
	} else {
		goto L579
	}
L577:
	;
	goto L578
L578:
	;
	v2388 = v2377 + int32(1)
	v2389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2377)), 0, 1))))
	if base.Ui32(v2389) < base.Ui32(int32(192)) {
		v2500 = v2389
		v2505 = v2388
		goto L583
	} else {
		goto L584
	}
L579:
	;
	if v1392 == v2373 {
		goto L580
	} else {
		goto L581
	}
L580:
	;
	v2386 = v1856
	goto L582
L581:
	;
	v2386 = v1836 & int32(1)
	goto L582
L582:
	;
	v2823 = v2386
	goto L458
L583:
	;
	if base.Ui32(v2500) < base.Ui32(v1392) {
		v2513 = v2505
		goto L575
	} else {
		goto L597
	}
L584:
	;
	if v2389&int32(32) == int32(0) {
		goto L585
	} else {
		goto L586
	}
L585:
	;
	v2400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2377)), 1, 1))))
	v2500 = v2389<<(uint(int32(6))%32)&int32(1984) | v2400&int32(63)
	v2505 = v2377 + int32(2)
	goto L583
L586:
	;
	goto L587
L587:
	;
	v2406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2388)), 0, 1))))
	v2408 = v2406 & int32(63)
	if v2389&int32(16) == int32(0) {
		goto L588
	} else {
		goto L589
	}
L588:
	;
	v2413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2377)), 2, 1))))
	v2500 = v2413&int32(63) | (v2389<<(uint(int32(12))%32)&int32(61440) | v2408<<(uint(int32(6))%32))
	v2505 = v2377 + int32(3)
	goto L583
L589:
	;
	goto L590
L590:
	;
	if v2389&int32(8) == int32(0) {
		goto L591
	} else {
		goto L592
	}
L591:
	;
	v2430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2377)), 3, 1))))
	v2431 = int32(63)
	v2440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2377)), 2, 1))))
	v2500 = v2430&v2431 | (v2389<<(uint(int32(18))%32)&int32(1835008) | v2408<<(uint(int32(12))%32) | v2440&v2431<<(uint(int32(6))%32))
	v2505 = v2377 + int32(4)
	goto L583
L592:
	;
	goto L593
L593:
	;
	v2449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2377)), 4, 1))))
	v2450 = int32(63)
	v2451 = v2449 & v2450
	v2452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2377)), 3, 1))))
	v2454 = v2452 & v2450
	v2455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2377)), 2, 1))))
	v2457 = v2455 & v2450
	if v2389&int32(4) == int32(0) {
		goto L594
	} else {
		goto L595
	}
L594:
	;
	v2500 = v2389<<(uint(int32(24))%32)&int32(50331648) | v2408<<(uint(int32(18))%32) | v2457<<(uint(int32(12))%32) | v2454<<(uint(int32(6))%32) | v2451
	v2505 = v2377 + int32(5)
	goto L583
L595:
	;
	goto L596
L596:
	;
	v2478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2377)), 5, 1))))
	v2494 = int32(6)
	v2500 = v2478&int32(63) | (v2389<<(uint(int32(30))%32)&int32(1073741824) | v2408<<(uint(int32(24))%32) | v2457<<(uint(int32(18))%32) | v2454<<(uint(int32(12))%32) | v2451<<(uint(v2494)%32))
	v2505 = v2377 + v2494
	goto L583
L597:
	;
	if base.Ui32(v1392) < base.Ui32(v2373) {
		goto L598
	} else {
		goto L599
	}
L598:
	;
	v2510 = v1836 & int32(1)
	goto L600
L599:
	;
	v2510 = v1856
	goto L600
L600:
	;
	v2823 = v2510
	goto L458
L601:
	;
	goto L560
L602:
	;
	v2670 = int32(3)
	v2671 = v2568 & v2670
	if v2671 != v2670 {
		goto L626
	} else {
		goto L627
	}
L603:
	;
	if v2586 != 0 {
		goto L613
	} else {
		goto L614
	}
L604:
	;
	v2558 = int32(3)
	v2559 = v2555 & v2558
	if v2559 != v2558 {
		goto L607
	} else {
		goto L608
	}
L605:
	;
	v2576 = v2555
	v2577 = v2554
	goto L606
L606:
	;
	v2579 = int32(3)
	v2580 = v2576 & v2579
	if v2580 != v2579 {
		v2586 = v2580
		v2587 = v2577
		goto L603
	} else {
		goto L611
	}
L607:
	;
	v2565 = v2559
	v2566 = v2554
	goto L609
L608:
	;
	v2562 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2554)), 0, 2))))
	v2565 = v2562
	v2566 = v2554 + int32(2)
	goto L609
L609:
	;
	v2568 = int32(base.Ui32(v2555) >> (uint(int32(3)) % 32))
	v2571 = v2566 + v2565<<(uint(int32(1))%32)
	if base.Ui32(int32(65535)) < base.Ui32(v1392) {
		goto L602
	} else {
		goto L610
	}
L610:
	;
	v2576 = v2568
	v2577 = v2571
	goto L606
L611:
	;
	v2583 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2577)), 0, 2))))
	v2586 = v2583
	v2587 = v2577 + int32(2)
	goto L603
L612:
	;
	v2607 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2587+v2586<<(uint(int32(1))%32)-int32(2))), 0, 2))))
	if base.Ui32(v2607) <= base.Ui32(v2593) {
		goto L617
	} else {
		goto L618
	}
L613:
	;
	v2588 = int32(1)
	v2593 = v1392<<(uint(v2588)%32)&int32(65534) | v2588
	v2594 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2587)), 0, 2))))
	if base.Ui32(v2594) <= base.Ui32(v2593) {
		goto L612
	} else {
		goto L616
	}
L614:
	;
	goto L615
L615:
	;
	v2823 = base.B2i32(int32(base.Ui32(v2576)>>(uint(int32(2))%32))&int32(1) == v1856)
	goto L458
L616:
	;
	goto L615
L617:
	;
	v2823 = base.B2i32(v1856 == base.B2i32(v2607&int32(1) == int32(0))|base.B2i32(v2607 == v2593))
	goto L458
L618:
	;
	goto L619
L619:
	;
	v2624 = int32(0)
	v2626 = v2586 - int32(2)
	goto L620
L620:
	;
	v2646 = v2624 + v2626
	v2648 = int32(base.Ui32(v2646) >> (uint(int32(1)) % 32))
	v2652 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2587+v2646&int32(-2))), 0, 2))))
	if base.Ui32(v2593) < base.Ui32(v2652) {
		goto L622
	} else {
		goto L623
	}
L621:
	;
	v2823 = base.B2i32(v1856 == base.B2i32(v2652&int32(1) == int32(0))|base.B2i32(v2652 == v2593))
	goto L458
L622:
	;
	v2626 = v2648 - int32(1)
	goto L620
L623:
	;
	goto L624
L624:
	;
	v2656 = int32(1)
	v2657 = v2648 + v2656
	v2661 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2587+v2657<<(uint(v2656)%32))), 0, 2))))
	if base.Ui32(v2661) <= base.Ui32(v2593) {
		v2624 = v2657
		goto L620
	} else {
		goto L625
	}
L625:
	;
	goto L621
L626:
	;
	v2677 = v2671
	v2678 = v2571
	goto L628
L627:
	;
	v2674 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2571)), 0, 2))))
	v2677 = v2674
	v2678 = v2571 + int32(2)
	goto L628
L628:
	;
	v2681 = v2678 + v2677<<(uint(int32(1))%32)
	v2683 = int32(base.Ui32(v2555) >> (uint(int32(6)) % 32))
	if v2683 != int32(3) {
		goto L629
	} else {
		goto L630
	}
L629:
	;
	v2689 = v2683
	v2690 = v2681
	goto L631
L630:
	;
	v2686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2681)), 0, 4)))
	v2689 = v2686
	v2690 = v2681 + int32(4)
	goto L631
L631:
	;
	if v2689 != 0 {
		goto L633
	} else {
		goto L634
	}
L632:
	;
	v2706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2690+v2689<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	if base.Ui32(v2706) <= base.Ui32(v2694) {
		goto L637
	} else {
		goto L638
	}
L633:
	;
	v2691 = int32(1)
	v2694 = v1392<<(uint(v2691)%32) | v2691
	v2695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2690)), 0, 4)))
	if base.Ui32(v2695) <= base.Ui32(v2694) {
		goto L632
	} else {
		goto L636
	}
L634:
	;
	goto L635
L635:
	;
	v2823 = base.B2i32(v1856 == v2200&int32(1))
	goto L458
L636:
	;
	goto L635
L637:
	;
	v2823 = base.B2i32(v1856 == base.B2i32(v2706&int32(1) == int32(0))|base.B2i32(v2694 == v2706))
	goto L458
L638:
	;
	goto L639
L639:
	;
	v2722 = int32(0)
	v2723 = v2689 - int32(2)
	goto L640
L640:
	;
	v2747 = int32(base.Ui32(v2722+v2723) >> (uint(int32(1)) % 32))
	v2751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2690+v2747<<(uint(int32(2))%32))), 0, 4)))
	if base.Ui32(v2694) < base.Ui32(v2751) {
		goto L642
	} else {
		goto L643
	}
L641:
	;
	v2773 = base.B2i32(v1856 == base.B2i32(v2751&int32(1) == int32(0))|base.B2i32(v2694 == v2751))
	goto L465
L642:
	;
	v2723 = v2747 - int32(1)
	goto L640
L643:
	;
	goto L644
L644:
	;
	v2756 = v2747 + int32(1)
	v2760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2690+v2756<<(uint(int32(2))%32))), 0, 4)))
	if base.Ui32(v2760) <= base.Ui32(v2694) {
		v2722 = v2756
		goto L640
	} else {
		goto L645
	}
L645:
	;
	goto L641
L646:
	;
	v2995 = v8
	goto L1
L647:
	;
	if v2918 != 0 {
		v2995 = v8
		goto L1
	} else {
		goto L667
	}
L648:
	;
	if base.Ui32(v1392) <= base.Ui32(int32(255)) {
		goto L651
	} else {
		goto L652
	}
L649:
	;
	v2852 = v2835
	goto L650
L650:
	;
	if base.Ui32(v2852) < base.Ui32(v2831) {
		goto L654
	} else {
		goto L655
	}
L651:
	;
	v2844 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2835+int32(base.Ui32(v1392)>>(uint(int32(3))%32)))), 0, 1))))
	v2918 = int32(base.Ui32(v2844)>>(uint(v1392&int32(7))%32)) & int32(1)
	goto L647
L652:
	;
	goto L653
L653:
	;
	v2852 = v2827 + int32(35)
	goto L650
L654:
	;
	v2856 = int32(0)
	v2859 = v2852
	goto L658
L655:
	;
	v2912 = int32(0)
	goto L656
L656:
	;
	v2918 = v2912
	goto L647
L657:
	;
	v2912 = int32(0)
	goto L656
L658:
	;
	v2860 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2859)), 0, 1))))
	switch v2860 - int32(1) {
	case 0:
		goto L665
	case 1:
		goto L664
	case 2:
		goto L663
	case 3:
		goto L662
	case 4:
		goto L661
	default:
		goto L657
	}
L659:
	;
	v2918 = v2900 & int32(1)
	goto L647
L660:
	;
	if base.Ui32(v2901) < base.Ui32(v2831) {
		v2856 = v2900
		v2859 = v2901
		goto L658
	} else {
		goto L666
	}
L661:
	;
	v2890 = F__pcre2_xclass_8(m, v1392, v2859+int32(3), v2832)
	mBase = m.M
	v2894 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2859)), 2, 1))))
	v2895 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2859)), 1, 1))))
	v2900 = v2890 | v2856<<(uint(int32(1))%32)
	v2901 = v2894 + (v2859 + v2895<<(uint(int32(8))%32))
	goto L660
L662:
	;
	v2884 = int32(1)
	v2900 = v2856 ^ v2884
	v2901 = v2859 + v2884
	goto L660
L663:
	;
	v2877 = int32(1)
	v2900 = v2856&v2877 ^ int32(base.Ui32(v2856)>>(uint(v2877)%32))
	v2901 = v2859 + v2877
	goto L660
L664:
	;
	v2870 = int32(1)
	v2900 = v2856&v2870 | int32(base.Ui32(v2856)>>(uint(v2870)%32))
	v2901 = v2859 + v2870
	goto L660
L665:
	;
	v2865 = int32(1)
	v2900 = (v2856 | int32(-2)) & int32(base.Ui32(v2856)>>(uint(v2865)%32))
	v2901 = v2859 + v2865
	goto L660
L666:
	;
	goto L659
L667:
	;
	goto L333
L668:
	;
	goto L332
L669:
	;
	goto L142
L670:
	;
	goto L142
}
func F_copy_uca_collation(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v7
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 102, 1))))
	if base.Ui32(v10) <= base.Ui32(int32(1)) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
		v14 = v13
	} else {
		v14 = int32(4)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v24 | int32(712)
	return
}
func F_cos(m *base.Module, l0 float64) float64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v24 float64
	_ = v24
	var v25 float64
	_ = v25
	var v27 float64
	_ = v27
	var v28 float64
	_ = v28
	var v40 float64
	_ = v40
	var v59 int32
	_ = v59
	var v60 float64
	_ = v60
	var v61 float64
	_ = v61
	var v69 float64
	_ = v69
	var v70 float64
	_ = v70
	var v72 float64
	_ = v72
	var v73 float64
	_ = v73
	var v85 float64
	_ = v85
	var v105 float64
	_ = v105
	var v121 float64
	_ = v121
	var v144 float64
	_ = v144
	var v145 float64
	_ = v145
	var v147 float64
	_ = v147
	var v148 float64
	_ = v148
	var v160 float64
	_ = v160
	var v181 float64
	_ = v181
	var v197 float64
	_ = v197
	var v219 float64
	_ = v219
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v14 = base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(l0))>>(uint(int64(32))%64))) & int32(2147483647)
	if base.Ui32(v14) <= base.Ui32(int32(1072243195)) {
		if base.Ui32(v14) < base.Ui32(int32(1044816030)) {
			v219 = float64(1)
		} else {
			v24 = float64(1)
			v25 = base.F64_mul(l0, l0)
			v27 = base.F64_mul(v25, float64(0.5))
			v28 = base.F64_sub(v24, v27)
			v40 = base.F64_mul(v25, v25)
			v219 = base.F64_add(v28, base.F64_add(base.F64_sub(base.F64_sub(v24, v28), v27), base.F64_sub(base.F64_mul(v25, base.F64_add(base.F64_mul(v25, base.F64_add(base.F64_mul(v25, base.F64_add(base.F64_mul(v25, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(v40, v40), base.F64_add(base.F64_mul(v25, base.F64_add(base.F64_mul(v25, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, float64(0)))))
		}
	} else {
		if base.Ui32(int32(2146435072)) <= base.Ui32(v14) {
			v219 = base.F64_sub(l0, l0)
		} else {
			v59 = F___rem_pio2(m, l0, v7)
			mBase = m.M
			v60 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
			v61 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
			switch v59&int32(3) - int32(1) {
			case 0:
				v105 = base.F64_mul(v61, v61)
				v121 = base.F64_mul(v61, v105)
				v219 = base.F64_neg(base.F64_sub(v61, base.F64_add(base.F64_sub(base.F64_mul(v105, base.F64_sub(base.F64_mul(v60, float64(0.5)), base.F64_mul(v121, base.F64_add(base.F64_mul(base.F64_mul(v105, base.F64_mul(v105, v105)), base.F64_add(base.F64_mul(v105, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(v105, base.F64_add(base.F64_mul(v105, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), v60), base.F64_mul(v121, float64(0.16666666666666632)))))
			case 1:
				v144 = float64(1)
				v145 = base.F64_mul(v61, v61)
				v147 = base.F64_mul(v145, float64(0.5))
				v148 = base.F64_sub(v144, v147)
				v160 = base.F64_mul(v145, v145)
				v219 = base.F64_neg(base.F64_add(v148, base.F64_add(base.F64_sub(base.F64_sub(v144, v148), v147), base.F64_sub(base.F64_mul(v145, base.F64_add(base.F64_mul(v145, base.F64_add(base.F64_mul(v145, base.F64_add(base.F64_mul(v145, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(v160, v160), base.F64_add(base.F64_mul(v145, base.F64_add(base.F64_mul(v145, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(v61, v60)))))
			case 2:
				v181 = base.F64_mul(v61, v61)
				v197 = base.F64_mul(v61, v181)
				v219 = base.F64_sub(v61, base.F64_add(base.F64_sub(base.F64_mul(v181, base.F64_sub(base.F64_mul(v60, float64(0.5)), base.F64_mul(v197, base.F64_add(base.F64_mul(base.F64_mul(v181, base.F64_mul(v181, v181)), base.F64_add(base.F64_mul(v181, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(v181, base.F64_add(base.F64_mul(v181, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), v60), base.F64_mul(v197, float64(0.16666666666666632))))
			default:
				v69 = float64(1)
				v70 = base.F64_mul(v61, v61)
				v72 = base.F64_mul(v70, float64(0.5))
				v73 = base.F64_sub(v69, v72)
				v85 = base.F64_mul(v70, v70)
				v219 = base.F64_add(v73, base.F64_add(base.F64_sub(base.F64_sub(v69, v73), v72), base.F64_sub(base.F64_mul(v70, base.F64_add(base.F64_mul(v70, base.F64_add(base.F64_mul(v70, base.F64_add(base.F64_mul(v70, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(v85, v85), base.F64_add(base.F64_mul(v70, base.F64_add(base.F64_mul(v70, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(v61, v60))))
			}
		}
	}
	m.G0 = v7 + int32(16)
	return v219
}

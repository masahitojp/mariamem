package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ExtractDate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v47 int32
	_ = v47
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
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
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	v6 = int32(0)
	v8, v8__h = 0x0, 0x0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if l1 == int32(23) {
		if l4 < v10+int32(13) {
			v334 = v6
		} else {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v10+int32(12))), 0, 1))))
			if v19 != int32(90) {
				v334 = v6
			} else {
				v22, v22__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l2, int32(32), v22, v22__h)
				base.Simd_p_v128_store(m, l2, int32(16), v8, v8__h)
				base.Simd_p_v128_store(m, l2, int32(0), v8, v8__h)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v29)), 0, 1))))
				if base.Ui32(int32(250)) < base.Ui32((v31-int32(53))&int32(255)) {
					v96 = int32(2000)
				} else {
					v96 = int32(1900)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v96
				v98 = int32(0)
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v100 = l0 + v99
				v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
				if base.Ui32((v101-int32(58))&int32(255)) < base.Ui32(int32(246)) {
					v334 = v98
				} else {
					v109 = v100 + int32(1)
					v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
					if base.Ui32((v110-int32(58))&int32(255)) < base.Ui32(int32(246)) {
						v334 = v98
					} else {
						v121 = v101*int32(10) + v96 - int32(480)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v121
						v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v121 + v123 - int32(48)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v99 + int32(2)
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v131 - int32(1900)
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v136 = l0 + v135
						v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
						if base.Ui32((v137-int32(58))&int32(255)) < base.Ui32(int32(246)) {
							v334 = v98
						} else {
							v145 = v136 + int32(1)
							v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
							if base.Ui32((v146-int32(58))&int32(255)) < base.Ui32(int32(246)) {
								v334 = v98
							} else {
								v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
								v158 = v153 + v137*int32(10) - int32(480)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v158
								v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v158 + v160 - int32(48)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v135 + int32(2)
								v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v168 - int32(1)
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v173 = l0 + v172
								v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
								if base.Ui32((v174-int32(58))&int32(255)) < base.Ui32(int32(246)) {
									v334 = v98
								} else {
									v182 = v173 + int32(1)
									v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
									if base.Ui32((v183-int32(58))&int32(255)) < base.Ui32(int32(246)) {
										v334 = v98
									} else {
										v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
										v195 = v190 + v174*int32(10) - int32(480)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v195
										v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v195 + v197 - int32(48)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v172 + int32(2)
										v206 = l2 + int32(8)
										v210 = int32(-140)
										v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
										v212 = l0 + v211
										v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))))
										if base.Ui32((v213-int32(58))&int32(255)) < base.Ui32(int32(246)) {
											v246 = v210
										} else {
											v221 = v212 + int32(1)
											v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
											if base.Ui32((v222-int32(58))&int32(255)) < base.Ui32(int32(246)) {
												v246 = v210
											} else {
												v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
												v234 = v229 + v213*int32(10) - int32(480)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v234
												v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v234 + v236 - int32(48)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v211 + int32(2)
												v246 = int32(0)
											}
										}
										if v246 != 0 {
											v334 = v98
										} else {
											v248 = l2 + int32(4)
											v252 = int32(-140)
											v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											v254 = l0 + v253
											v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
											if base.Ui32((v255-int32(58))&int32(255)) < base.Ui32(int32(246)) {
												v288 = v252
											} else {
												v263 = v254 + int32(1)
												v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
												if base.Ui32((v264-int32(58))&int32(255)) < base.Ui32(int32(246)) {
													v288 = v252
												} else {
													v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
													v276 = v271 + v255*int32(10) - int32(480)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = v276
													v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = v276 + v278 - int32(48)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v253 + int32(2)
													v288 = int32(0)
												}
											}
											if v288 != 0 {
												v334 = v98
											} else {
												v292 = int32(-140)
												v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
												v294 = l0 + v293
												v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 1))))
												if base.Ui32((v295-int32(58))&int32(255)) < base.Ui32(int32(246)) {
													v328 = v292
												} else {
													v303 = v294 + int32(1)
													v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))))
													if base.Ui32((v304-int32(58))&int32(255)) < base.Ui32(int32(246)) {
														v328 = v292
													} else {
														v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v316 = v311 + v295*int32(10) - int32(480)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v316
														v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v316 + v318 - int32(48)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v293 + int32(2)
														v328 = int32(0)
													}
												}
												v334 = base.B2i32(v328 == int32(0))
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
		if l1 != int32(24) {
			v334 = v6
		} else {
			if l4 < v10+int32(15) {
				v334 = v6
			} else {
				v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v10+int32(14))), 0, 1))))
				if v47 != int32(90) {
					v334 = v6
				} else {
					v50, v50__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l2, int32(32), v50, v50__h)
					base.Simd_p_v128_store(m, l2, int32(16), v8, v8__h)
					base.Simd_p_v128_store(m, l2, int32(0), v8, v8__h)
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					v58 = l0 + v57
					v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
					if base.Ui32((v59-int32(58))&int32(255)) < base.Ui32(int32(246)) {
						v334 = v6
					} else {
						v67 = v58 + int32(1)
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
						if base.Ui32((v68-int32(58))&int32(255)) < base.Ui32(int32(246)) {
							v334 = v6
						} else {
							v76 = v59 * int32(10)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v76 - int32(480)
							v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v76 + v80 - int32(528)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v57 + int32(2)
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
							v96 = v88 * int32(100)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v96
							v98 = int32(0)
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							v100 = l0 + v99
							v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
							if base.Ui32((v101-int32(58))&int32(255)) < base.Ui32(int32(246)) {
								v334 = v98
							} else {
								v109 = v100 + int32(1)
								v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
								if base.Ui32((v110-int32(58))&int32(255)) < base.Ui32(int32(246)) {
									v334 = v98
								} else {
									v121 = v101*int32(10) + v96 - int32(480)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v121
									v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v121 + v123 - int32(48)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v99 + int32(2)
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v131 - int32(1900)
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									v136 = l0 + v135
									v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
									if base.Ui32((v137-int32(58))&int32(255)) < base.Ui32(int32(246)) {
										v334 = v98
									} else {
										v145 = v136 + int32(1)
										v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
										if base.Ui32((v146-int32(58))&int32(255)) < base.Ui32(int32(246)) {
											v334 = v98
										} else {
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
											v158 = v153 + v137*int32(10) - int32(480)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v158
											v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v158 + v160 - int32(48)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v135 + int32(2)
											v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v168 - int32(1)
											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											v173 = l0 + v172
											v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
											if base.Ui32((v174-int32(58))&int32(255)) < base.Ui32(int32(246)) {
												v334 = v98
											} else {
												v182 = v173 + int32(1)
												v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
												if base.Ui32((v183-int32(58))&int32(255)) < base.Ui32(int32(246)) {
													v334 = v98
												} else {
													v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
													v195 = v190 + v174*int32(10) - int32(480)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v195
													v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v195 + v197 - int32(48)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v172 + int32(2)
													v206 = l2 + int32(8)
													v210 = int32(-140)
													v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													v212 = l0 + v211
													v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))))
													if base.Ui32((v213-int32(58))&int32(255)) < base.Ui32(int32(246)) {
														v246 = v210
													} else {
														v221 = v212 + int32(1)
														v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
														if base.Ui32((v222-int32(58))&int32(255)) < base.Ui32(int32(246)) {
															v246 = v210
														} else {
															v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
															v234 = v229 + v213*int32(10) - int32(480)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v234
															v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v234 + v236 - int32(48)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v211 + int32(2)
															v246 = int32(0)
														}
													}
													if v246 != 0 {
														v334 = v98
													} else {
														v248 = l2 + int32(4)
														v252 = int32(-140)
														v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
														v254 = l0 + v253
														v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
														if base.Ui32((v255-int32(58))&int32(255)) < base.Ui32(int32(246)) {
															v288 = v252
														} else {
															v263 = v254 + int32(1)
															v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
															if base.Ui32((v264-int32(58))&int32(255)) < base.Ui32(int32(246)) {
																v288 = v252
															} else {
																v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
																v276 = v271 + v255*int32(10) - int32(480)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = v276
																v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = v276 + v278 - int32(48)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v253 + int32(2)
																v288 = int32(0)
															}
														}
														if v288 != 0 {
															v334 = v98
														} else {
															v292 = int32(-140)
															v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
															v294 = l0 + v293
															v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 1))))
															if base.Ui32((v295-int32(58))&int32(255)) < base.Ui32(int32(246)) {
																v328 = v292
															} else {
																v303 = v294 + int32(1)
																v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))))
																if base.Ui32((v304-int32(58))&int32(255)) < base.Ui32(int32(246)) {
																	v328 = v292
																} else {
																	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																	v316 = v311 + v295*int32(10) - int32(480)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v316
																	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v316 + v318 - int32(48)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v293 + int32(2)
																	v328 = int32(0)
																}
															}
															v334 = base.B2i32(v328 == int32(0))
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
	return v334
}
func F__Exit(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	m.Wasix_32v1.Proc_exit2(m, l0)
	mBase = m.M
	v3 = m.G1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(8))), 0, 4)))
	v9 = v3 + v6*int32(-156)
	v11 = v9 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11
	{
		m.ExcTag = uint32(int32(0))
		m.ExcVals[0] = uint64(uint32(v9 + int32(180)))
		m.ExcPending = 1
	}
	return
}
func F_ec_group_set_nid(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	v7 = l1 - int32(1)
	if base.Ui32(v7) <= base.Ui32(int32(26)) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return
L2:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18535264, 0, 4)))
	if v63 == int32(0) {
		goto L1
	} else {
		goto L38
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(-1)
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7<<(uint(int32(1))%32)+int32(15928232))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v16
	v61 = l1
	goto L2
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	switch l1 - int32(704) {
	case 0:
		goto L28
	case 1:
		goto L27
	case 2:
		goto L26
	case 3:
		goto L25
	case 4:
		goto L19
	case 5:
		goto L24
	case 6:
		goto L23
	case 7:
		goto L18
	case 8:
		goto L17
	case 9:
		goto L22
	case 10:
		goto L16
	case 11:
		goto L21
	case 12:
		goto L20
	default:
		goto L29
	}
L6:
	;
	if v58 == int32(-1) {
		goto L1
	} else {
		goto L37
	}
L7:
	;
	v58 = v56
	goto L6
L8:
	;
	v56 = int32(-1)
	goto L7
L9:
	;
	v58 = int32(27)
	goto L6
L10:
	;
	v58 = int32(26)
	goto L6
L11:
	;
	v58 = int32(25)
	goto L6
L12:
	;
	v58 = int32(24)
	goto L6
L13:
	;
	v58 = int32(23)
	goto L6
L14:
	;
	v58 = int32(22)
	goto L6
L15:
	;
	v58 = int32(21)
	goto L6
L16:
	;
	v58 = int32(20)
	goto L6
L17:
	;
	v58 = int32(19)
	goto L6
L18:
	;
	v58 = int32(18)
	goto L6
L19:
	;
	v58 = int32(17)
	goto L6
L20:
	;
	v58 = int32(16)
	goto L6
L21:
	;
	v58 = int32(15)
	goto L6
L22:
	;
	v58 = int32(14)
	goto L6
L23:
	;
	v58 = int32(13)
	goto L6
L24:
	;
	v58 = int32(12)
	goto L6
L25:
	;
	v58 = int32(11)
	goto L6
L26:
	;
	v58 = int32(10)
	goto L6
L27:
	;
	v58 = int32(9)
	goto L6
L28:
	;
	v58 = int32(8)
	goto L6
L29:
	;
	switch l1 - int32(409) {
	case 0:
		v56 = int32(1)
		goto L7
	case 1:
		goto L35
	case 2:
		goto L34
	case 3:
		goto L33
	case 4:
		goto L32
	case 5, 7, 8:
		goto L8
	case 6:
		goto L30
	case 9:
		goto L31
	default:
		goto L36
	}
L30:
	;
	v58 = int32(7)
	goto L6
L31:
	;
	v58 = int32(6)
	goto L6
L32:
	;
	v58 = int32(5)
	goto L6
L33:
	;
	v58 = int32(4)
	goto L6
L34:
	;
	v58 = int32(3)
	goto L6
L35:
	;
	v58 = int32(2)
	goto L6
L36:
	;
	switch l1 - int32(921) {
	case 0:
		goto L15
	default:
		goto L8
	case 2:
		goto L14
	case 4:
		goto L13
	case 6:
		goto L12
	case 8:
		goto L11
	case 10:
		goto L10
	case 12:
		goto L9
	}
L37:
	;
	v61 = v58
	goto L2
L38:
	;
	v69 = int32(44)
	v70 = int32(0)
	goto L39
L39:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(18535224))), 0, 4)))
	if v61 == v75 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L1
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v70
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(18535264))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v80
	return
L42:
	;
	goto L43
L43:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(18535272))), 0, 4)))
	if v90 != 0 {
		v69 = v69 + int32(52)
		v70 = v70 + int32(1)
		goto L39
	} else {
		goto L44
	}
L44:
	;
	goto L40
}
func F_escape_string_for_mysql(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	v6 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v6)
	if l3 == v6 {
		v244 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v251 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))) = uint8(v251)
	return v244 - l1
L2:
	;
	v19 = l1 + l3<<(uint(int32(1))%32)
	v20 = l2 + l3
	v23 = l2
	v26 = l1
	goto L3
L3:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int32, int32) int32)(m, l0, v23, v20)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v237 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v237)
	v244 = v26
	goto L1
L5:
	;
	goto L4
L6:
	;
	v233 = v222 + int32(1)
	if base.Ui32(v233) < base.Ui32(v20) {
		v23 = v233
		v26 = v225
		goto L3
	} else {
		goto L49
	}
L7:
	;
	v215 = v26 + int32(2)
	if base.Ui32(v19) < base.Ui32(v215) {
		goto L5
	} else {
		goto L48
	}
L8:
	;
	v222 = v50 - int32(1)
	v225 = v51
	goto L6
L9:
	;
	return int32(0)
L10:
	;
	if int32(2) <= v35 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	if base.Ui32(v19) < base.Ui32(v26+v35) {
		goto L5
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v35 == int32(1) {
		goto L39
	} else {
		goto L40
	}
L14:
	;
	if base.Ui32(v35) < base.Ui32(int32(16)) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v92 = v83 & int32(7)
	if v92 != 0 {
		goto L26
	} else {
		goto L27
	}
L16:
	;
	v80 = v23
	v82 = v26
	v83 = v35
	goto L15
L17:
	;
	goto L18
L18:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v23-v26) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v80 = v23
	v82 = v26
	v83 = v35
	goto L15
L20:
	;
	goto L21
L21:
	;
	v49 = v35 & int32(2147483632)
	v50 = v23 + v49
	v51 = v26 + v49
	v54 = v23
	v57 = v26
	v59 = v49
	goto L22
L22:
	;
	v64 = int32(0)
	base.Simd_p_fx0(m, v54, v57)
	v68 = int32(16)
	v73 = v59 - v68
	if v73 != 0 {
		v54 = v54 + v68
		v57 = v57 + v68
		v59 = v73
		goto L22
	} else {
		goto L24
	}
L23:
	;
	if v35 == v49 {
		goto L8
	} else {
		goto L25
	}
L24:
	;
	goto L23
L25:
	;
	v80 = v50
	v82 = v51
	v83 = v35 & int32(15)
	goto L15
L26:
	;
	v97 = v92
	v98 = v80
	v100 = v82
	goto L29
L27:
	;
	v119 = v92
	v120 = v80
	v122 = v82
	v123 = v83
	goto L28
L28:
	;
	if base.Ui32(v83-int32(1)) < base.Ui32(int32(7)) {
		v222 = v119
		v225 = v122
		goto L6
	} else {
		goto L32
	}
L29:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))) = uint8(v107)
	v109 = int32(1)
	v110 = v100 + v109
	v112 = v98 + v109
	v114 = v97 - v109
	if v114 != 0 {
		v97 = v114
		v98 = v112
		v100 = v110
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v119 = v112 - int32(1)
	v120 = v112
	v122 = v110
	v123 = v83 & int32(-8)
	goto L28
L31:
	;
	goto L30
L32:
	;
	v135 = v120 - int32(1)
	v138 = v122
	v139 = v123
	goto L33
L33:
	;
	v145 = int32(1)
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v145)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))) = uint8(v147)
	v151 = int32(2)
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v151)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v145)), 0, 1))) = uint8(v153)
	v157 = int32(3)
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v157)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v151)), 0, 1))) = uint8(v159)
	v163 = int32(4)
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v163)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v157)), 0, 1))) = uint8(v165)
	v169 = int32(5)
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v169)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v163)), 0, 1))) = uint8(v171)
	v175 = int32(6)
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v175)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v169)), 0, 1))) = uint8(v177)
	v181 = int32(7)
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v181)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v175)), 0, 1))) = uint8(v183)
	v187 = int32(8)
	v188 = v135 + v187
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v181)), 0, 1))) = uint8(v189)
	v192 = v138 + v187
	v194 = v139 - v187
	if v194 != 0 {
		v135 = v188
		v138 = v192
		v139 = v194
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v222 = v188
	v225 = v192
	goto L6
L35:
	;
	goto L34
L36:
	;
	v208 = v26 + int32(1)
	if base.Ui32(v19) < base.Ui32(v208) {
		goto L5
	} else {
		goto L47
	}
L37:
	;
	if v195 == int32(92) {
		v213 = v195
		goto L7
	} else {
		goto L46
	}
L38:
	;
	v213 = int32(110)
	goto L7
L39:
	;
	switch v195 {
	case 0:
		v213 = int32(48)
		goto L7
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		v205 = v195
		goto L36
	case 10:
		goto L38
	case 13:
		goto L44
	case 26:
		goto L42
	case 34, 39:
		goto L43
	default:
		goto L37
	}
L40:
	;
	goto L41
L41:
	;
	if v195 != 0 {
		v213 = v195
		goto L7
	} else {
		goto L45
	}
L42:
	;
	v213 = int32(90)
	goto L7
L43:
	;
	v213 = v195
	goto L7
L44:
	;
	v213 = int32(114)
	goto L7
L45:
	;
	v205 = int32(0)
	goto L36
L46:
	;
	v205 = v195
	goto L36
L47:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v205)
	v222 = v23
	v225 = v208
	goto L6
L48:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v213)
	v218 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v218)
	v222 = v23
	v225 = v215
	goto L6
L49:
	;
	v244 = v225
	goto L1
}
func F_extent_to_bitmap_blocks(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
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
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int64
	_ = v92
	var v93 int64
	_ = v93
	var v103 int64
	_ = v103
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v111 int64
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v177 int32
	_ = v177
	var v198 int32
	_ = v198
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = l0 + int32(484)
	v24 = F_allocate_dynamic(m, v21, l3+int32(2))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v24 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(1)
L4:
	;
	goto L5
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v31 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l3 + v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v30
	v35 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v35)
	v37 = int32(65283)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 2))) = uint16(v37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v31
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = l2
	if l3 == v35 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	return v198
L7:
	;
	v177 = base.I32_div_s(v160-v162, int32(24))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 16, 4))) = v177
	v198 = int32(0)
	goto L6
L8:
	;
	v160 = v30 + int32(24)
	v162 = v30
	goto L7
L9:
	;
	goto L10
L10:
	;
	v46 = int32(24)
	v51 = v19 + int32(1920)
	v53 = v19 + int32(1824)
	v59 = l4
	v63 = int32(0)
	v65 = v30
	v66 = int32(1)
	goto L12
L11:
	;
	v160 = v156
	v162 = v89
	goto L7
L12:
	;
	v73 = v30 + v63
	v75 = v73 + int32(24)
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(5))), 0, 2))))
	if v78&int32(16384) != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v156 = v30 + v145 + int32(24)
	goto L11
L14:
	;
	v84 = base.I32_div_s(v63+(v30+v46)-v65, int32(24))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4))) = v84
	v88 = v78 & int32(49151)
	v89 = v75
	goto L16
L15:
	;
	v88 = v78
	v89 = v65
	goto L16
L16:
	;
	v92 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(4))), 0, 1))))
	v93 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(40))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(32))), 0, 4))) = v88
	v103 = v93 | v92<<(uint(int64(32))%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8))) = v103
	if v88 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(44))), 0, 1))) = uint8(v136)
	v145 = v63 + int32(24)
	if l3*v46 != v145 {
		v59 = v59 + int32(7)
		v63 = v145
		v65 = v89
		v66 = v66 + int32(1)
		goto L12
	} else {
		goto L33
	}
L18:
	;
	v129 = F___pthread_mutex_lock(m, v51)
	mBase = m.M
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
	v131 = F__ma_bitmap_set_full_page_bits(m, l0, v53, v130, v88)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L1
	} else {
		goto L31
	}
L19:
	;
	if v103 == int64(0) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v66
	v156 = v73 + int32(24)
	goto L11
L22:
	;
	return int32(1)
L23:
	;
	goto L24
L24:
	;
	v109 = int32(1)
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 8)))
	v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1464, 4))))
	v114 = base.B2i32(base.Ui32(v88) < base.Ui32(int32(32768)))
	if base.Ui32(v88) < base.Ui32(int32(32768)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v115 = v88
	goto L27
L26:
	;
	v115 = v109
	goto L27
L27:
	;
	if base.Ui64(v110) < base.Ui64(v111*(v103+base.I64_extend_i32_u(v115))) {
		v198 = v109
		goto L6
	} else {
		goto L28
	}
L28:
	;
	if base.Ui32(v88) < base.Ui32(int32(32768)) {
		goto L18
	} else {
		goto L29
	}
L29:
	;
	v122 = F__ma_bitmap_get_page_bits(m, l0, v53, v103)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(45))), 0, 1))) = uint8(v122)
	v136 = int32(7)
	goto L17
L31:
	;
	v133 = F___pthread_mutex_unlock(m, v51)
	mBase = m.M
	v134 = int32(1)
	if v131 != 0 {
		v198 = v134
		goto L6
	} else {
		goto L32
	}
L32:
	;
	v136 = v134
	goto L17
L33:
	;
	goto L13
}

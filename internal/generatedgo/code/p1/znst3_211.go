package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__211__money_putIwE13__gather_infoEbbRKNS_6localeERNS_10money_base7patternERwS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERNS9_IwNSA_IwEENSC_IwEEEESJ_Ri(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v120 int64
	_ = v120
	var v122 int64
	_ = v122
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int64
	_ = v161
	var v163 int64
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v192 int64
	_ = v192
	var v194 int64
	_ = v194
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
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
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v264 int64
	_ = v264
	var v266 int64
	_ = v266
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v303 int64
	_ = v303
	var v305 int64
	_ = v305
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v344 int64
	_ = v344
	var v346 int64
	_ = v346
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v375 int64
	_ = v375
	var v377 int64
	_ = v377
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v397 int32
	_ = v397
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if l0 != 0 {
		v17 = int32(27462288)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v17
		v21 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(0), 4)))))
		if v21 != int32(-1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v14 + int32(24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v14 + int32(12)
			F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462288), v14+int32(28), int32(6967))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462292, 0, 4)))
				v39 = v37 - int32(1)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
				if base.Ui32((v40-v41)>>(uint(int32(2))%32)) <= base.Ui32(v39) {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v397 = m.ExcPending
					if v397 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v39<<(uint(int32(2))%32))), 0, 4)))
					if v49 == int32(0) {
						F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
						mBase = m.M
						v397 = m.ExcPending
						if v397 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if l1 != 0 {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 44, 4)))
							m.T0[v55].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v58
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 32, 4)))
								m.T0[v63].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return
								} else {
									v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 11, 1))))
									if v66 < int32(0) {
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4)))
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
										if v70 == int32(0) {
										} else {
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v74 == int32(0) {
											} else {
												v78 = F_malloc_usable_size(m, v70)
												mBase = m.M
												v81 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v78))
											}
										}
										F_dlfree(m, v70)
										mBase = m.M
									} else {
									}
									v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8))) = v83
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+int32(8))), 0, 4))) = v89
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 4)))
									v132 = m.T0[v131].(func(*base.Module, int32) int32)(m, v49)
									mBase = m.M
									v133 = m.ExcPending
									if v133 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v132
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4)))
										v137 = m.T0[v136].(func(*base.Module, int32) int32)(m, v49)
										mBase = m.M
										v138 = m.ExcPending
										if v138 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v137
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 20, 4)))
											m.T0[v143].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
											mBase = m.M
											v145 = m.ExcPending
											if v145 != 0 {
												return
											} else {
												v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
												if v146 < int32(0) {
													v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
													if v150 == int32(0) {
													} else {
														v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v154 == int32(0) {
														} else {
															v158 = F_malloc_usable_size(m, v150)
															mBase = m.M
															v161 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v158))
														}
													}
													F_dlfree(m, v150)
													mBase = m.M
												} else {
												}
												v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v163
												v168 = v14 + int32(20)
												v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+int32(8))), 0, 4))) = v169
												v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
												v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 24, 4)))
												m.T0[v174].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
												mBase = m.M
												v176 = m.ExcPending
												if v176 != 0 {
													return
												} else {
													v177 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 11, 1))))
													if v177 < int32(0) {
														v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4)))
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
														if v181 == int32(0) {
														} else {
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v185 == int32(0) {
															} else {
																v189 = F_malloc_usable_size(m, v181)
																mBase = m.M
																v192 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v189))
															}
														}
														F_dlfree(m, v181)
														mBase = m.M
													} else {
													}
													v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v194
													v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+int32(8))), 0, 4))) = v198
													v384 = v49
													v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
													v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 36, 4)))
													v388 = m.T0[v387].(func(*base.Module, int32) int32)(m, v384)
													mBase = m.M
													v389 = m.ExcPending
													if v389 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v388
														m.G0 = v14 + int32(32)
														return
													}
												}
											}
										}
									}
								}
							}
						} else {
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 40, 4)))
							m.T0[v94].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								return
							} else {
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v97
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 28, 4)))
								m.T0[v102].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return
								} else {
									v105 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 11, 1))))
									if v105 < int32(0) {
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4)))
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
										if v109 == int32(0) {
										} else {
											v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v113 == int32(0) {
											} else {
												v117 = F_malloc_usable_size(m, v109)
												mBase = m.M
												v120 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v117))
											}
										}
										F_dlfree(m, v109)
										mBase = m.M
									} else {
									}
									v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8))) = v122
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+int32(8))), 0, 4))) = v128
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 4)))
									v132 = m.T0[v131].(func(*base.Module, int32) int32)(m, v49)
									mBase = m.M
									v133 = m.ExcPending
									if v133 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v132
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4)))
										v137 = m.T0[v136].(func(*base.Module, int32) int32)(m, v49)
										mBase = m.M
										v138 = m.ExcPending
										if v138 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v137
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 20, 4)))
											m.T0[v143].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
											mBase = m.M
											v145 = m.ExcPending
											if v145 != 0 {
												return
											} else {
												v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
												if v146 < int32(0) {
													v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
													if v150 == int32(0) {
													} else {
														v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v154 == int32(0) {
														} else {
															v158 = F_malloc_usable_size(m, v150)
															mBase = m.M
															v161 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v158))
														}
													}
													F_dlfree(m, v150)
													mBase = m.M
												} else {
												}
												v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v163
												v168 = v14 + int32(20)
												v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+int32(8))), 0, 4))) = v169
												v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
												v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 24, 4)))
												m.T0[v174].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
												mBase = m.M
												v176 = m.ExcPending
												if v176 != 0 {
													return
												} else {
													v177 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 11, 1))))
													if v177 < int32(0) {
														v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4)))
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
														if v181 == int32(0) {
														} else {
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v185 == int32(0) {
															} else {
																v189 = F_malloc_usable_size(m, v181)
																mBase = m.M
																v192 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v189))
															}
														}
														F_dlfree(m, v181)
														mBase = m.M
													} else {
													}
													v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v194
													v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+int32(8))), 0, 4))) = v198
													v384 = v49
													v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
													v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 36, 4)))
													v388 = m.T0[v387].(func(*base.Module, int32) int32)(m, v384)
													mBase = m.M
													v389 = m.ExcPending
													if v389 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v388
														m.G0 = v14 + int32(32)
														return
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
		} else {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462292, 0, 4)))
			v39 = v37 - int32(1)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
			if base.Ui32((v40-v41)>>(uint(int32(2))%32)) <= base.Ui32(v39) {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v397 = m.ExcPending
				if v397 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v39<<(uint(int32(2))%32))), 0, 4)))
				if v49 == int32(0) {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v397 = m.ExcPending
					if v397 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if l1 != 0 {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 44, 4)))
						m.T0[v55].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v58
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 32, 4)))
							m.T0[v63].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return
							} else {
								v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 11, 1))))
								if v66 < int32(0) {
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4)))
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
									if v70 == int32(0) {
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v74 == int32(0) {
										} else {
											v78 = F_malloc_usable_size(m, v70)
											mBase = m.M
											v81 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v78))
										}
									}
									F_dlfree(m, v70)
									mBase = m.M
								} else {
								}
								v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8))) = v83
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+int32(8))), 0, 4))) = v89
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 4)))
								v132 = m.T0[v131].(func(*base.Module, int32) int32)(m, v49)
								mBase = m.M
								v133 = m.ExcPending
								if v133 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v132
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4)))
									v137 = m.T0[v136].(func(*base.Module, int32) int32)(m, v49)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v137
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
										v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 20, 4)))
										m.T0[v143].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											return
										} else {
											v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
											if v146 < int32(0) {
												v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
												if v150 == int32(0) {
												} else {
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v154 == int32(0) {
													} else {
														v158 = F_malloc_usable_size(m, v150)
														mBase = m.M
														v161 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v158))
													}
												}
												F_dlfree(m, v150)
												mBase = m.M
											} else {
											}
											v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v163
											v168 = v14 + int32(20)
											v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+int32(8))), 0, 4))) = v169
											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 24, 4)))
											m.T0[v174].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
											mBase = m.M
											v176 = m.ExcPending
											if v176 != 0 {
												return
											} else {
												v177 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 11, 1))))
												if v177 < int32(0) {
													v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4)))
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
													if v181 == int32(0) {
													} else {
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v185 == int32(0) {
														} else {
															v189 = F_malloc_usable_size(m, v181)
															mBase = m.M
															v192 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v189))
														}
													}
													F_dlfree(m, v181)
													mBase = m.M
												} else {
												}
												v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v194
												v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+int32(8))), 0, 4))) = v198
												v384 = v49
												v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
												v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 36, 4)))
												v388 = m.T0[v387].(func(*base.Module, int32) int32)(m, v384)
												mBase = m.M
												v389 = m.ExcPending
												if v389 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v388
													m.G0 = v14 + int32(32)
													return
												}
											}
										}
									}
								}
							}
						}
					} else {
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 40, 4)))
						m.T0[v94].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							return
						} else {
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v97
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 28, 4)))
							m.T0[v102].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								return
							} else {
								v105 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 11, 1))))
								if v105 < int32(0) {
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4)))
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
									if v109 == int32(0) {
									} else {
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v113 == int32(0) {
										} else {
											v117 = F_malloc_usable_size(m, v109)
											mBase = m.M
											v120 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v117))
										}
									}
									F_dlfree(m, v109)
									mBase = m.M
								} else {
								}
								v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8))) = v122
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+int32(8))), 0, 4))) = v128
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 4)))
								v132 = m.T0[v131].(func(*base.Module, int32) int32)(m, v49)
								mBase = m.M
								v133 = m.ExcPending
								if v133 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v132
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4)))
									v137 = m.T0[v136].(func(*base.Module, int32) int32)(m, v49)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v137
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
										v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 20, 4)))
										m.T0[v143].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											return
										} else {
											v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
											if v146 < int32(0) {
												v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
												v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
												if v150 == int32(0) {
												} else {
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v154 == int32(0) {
													} else {
														v158 = F_malloc_usable_size(m, v150)
														mBase = m.M
														v161 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v158))
													}
												}
												F_dlfree(m, v150)
												mBase = m.M
											} else {
											}
											v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v163
											v168 = v14 + int32(20)
											v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+int32(8))), 0, 4))) = v169
											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 24, 4)))
											m.T0[v174].(func(*base.Module, int32, int32))(m, v14+int32(12), v49)
											mBase = m.M
											v176 = m.ExcPending
											if v176 != 0 {
												return
											} else {
												v177 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 11, 1))))
												if v177 < int32(0) {
													v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4)))
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
													if v181 == int32(0) {
													} else {
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v185 == int32(0) {
														} else {
															v189 = F_malloc_usable_size(m, v181)
															mBase = m.M
															v192 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v189))
														}
													}
													F_dlfree(m, v181)
													mBase = m.M
												} else {
												}
												v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v194
												v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+int32(8))), 0, 4))) = v198
												v384 = v49
												v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
												v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 36, 4)))
												v388 = m.T0[v387].(func(*base.Module, int32) int32)(m, v384)
												mBase = m.M
												v389 = m.ExcPending
												if v389 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v388
													m.G0 = v14 + int32(32)
													return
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
	} else {
		v200 = int32(27462280)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v200
		v204 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v200, int32(0), 4)))))
		if v204 != int32(-1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v14 + int32(24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v14 + int32(12)
			F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27462280), v14+int32(28), int32(6967))
			mBase = m.M
			v218 = m.ExcPending
			if v218 != 0 {
				return
			} else {
				v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462284, 0, 4)))
				v222 = v220 - int32(1)
				v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
				v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
				if base.Ui32((v223-v224)>>(uint(int32(2))%32)) <= base.Ui32(v222) {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v397 = m.ExcPending
					if v397 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v222<<(uint(int32(2))%32))), 0, 4)))
					if v232 == int32(0) {
						F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
						mBase = m.M
						v397 = m.ExcPending
						if v397 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if l1 != 0 {
							v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
							v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 44, 4)))
							m.T0[v238].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
							mBase = m.M
							v240 = m.ExcPending
							if v240 != 0 {
								return
							} else {
								v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241
								v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
								v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 32, 4)))
								m.T0[v246].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
								mBase = m.M
								v248 = m.ExcPending
								if v248 != 0 {
									return
								} else {
									v249 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 11, 1))))
									if v249 < int32(0) {
										v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4)))
										v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
										if v253 == int32(0) {
										} else {
											v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v257 == int32(0) {
											} else {
												v261 = F_malloc_usable_size(m, v253)
												mBase = m.M
												v264 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v261))
											}
										}
										F_dlfree(m, v253)
										mBase = m.M
									} else {
									}
									v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8))) = v266
									v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+int32(8))), 0, 4))) = v272
									v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
									v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 12, 4)))
									v315 = m.T0[v314].(func(*base.Module, int32) int32)(m, v232)
									mBase = m.M
									v316 = m.ExcPending
									if v316 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v315
										v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
										v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 16, 4)))
										v320 = m.T0[v319].(func(*base.Module, int32) int32)(m, v232)
										mBase = m.M
										v321 = m.ExcPending
										if v321 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v320
											v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
											v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 20, 4)))
											m.T0[v326].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
											mBase = m.M
											v328 = m.ExcPending
											if v328 != 0 {
												return
											} else {
												v329 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
												if v329 < int32(0) {
													v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
													v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
													if v333 == int32(0) {
													} else {
														v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v337 == int32(0) {
														} else {
															v341 = F_malloc_usable_size(m, v333)
															mBase = m.M
															v344 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v341))
														}
													}
													F_dlfree(m, v333)
													mBase = m.M
												} else {
												}
												v346 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v346
												v351 = v14 + int32(20)
												v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+int32(8))), 0, 4))) = v352
												v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
												v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 24, 4)))
												m.T0[v357].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
												mBase = m.M
												v359 = m.ExcPending
												if v359 != 0 {
													return
												} else {
													v360 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 11, 1))))
													if v360 < int32(0) {
														v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4)))
														v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
														if v364 == int32(0) {
														} else {
															v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v368 == int32(0) {
															} else {
																v372 = F_malloc_usable_size(m, v364)
																mBase = m.M
																v375 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v372))
															}
														}
														F_dlfree(m, v364)
														mBase = m.M
													} else {
													}
													v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v377
													v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+int32(8))), 0, 4))) = v381
													v384 = v232
													v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
													v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 36, 4)))
													v388 = m.T0[v387].(func(*base.Module, int32) int32)(m, v384)
													mBase = m.M
													v389 = m.ExcPending
													if v389 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v388
														m.G0 = v14 + int32(32)
														return
													}
												}
											}
										}
									}
								}
							}
						} else {
							v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
							v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 40, 4)))
							m.T0[v277].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
							mBase = m.M
							v279 = m.ExcPending
							if v279 != 0 {
								return
							} else {
								v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v280
								v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
								v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 28, 4)))
								m.T0[v285].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
								mBase = m.M
								v287 = m.ExcPending
								if v287 != 0 {
									return
								} else {
									v288 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 11, 1))))
									if v288 < int32(0) {
										v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4)))
										v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
										if v292 == int32(0) {
										} else {
											v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v296 == int32(0) {
											} else {
												v300 = F_malloc_usable_size(m, v292)
												mBase = m.M
												v303 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v300))
											}
										}
										F_dlfree(m, v292)
										mBase = m.M
									} else {
									}
									v305 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8))) = v305
									v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+int32(8))), 0, 4))) = v311
									v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
									v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 12, 4)))
									v315 = m.T0[v314].(func(*base.Module, int32) int32)(m, v232)
									mBase = m.M
									v316 = m.ExcPending
									if v316 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v315
										v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
										v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 16, 4)))
										v320 = m.T0[v319].(func(*base.Module, int32) int32)(m, v232)
										mBase = m.M
										v321 = m.ExcPending
										if v321 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v320
											v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
											v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 20, 4)))
											m.T0[v326].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
											mBase = m.M
											v328 = m.ExcPending
											if v328 != 0 {
												return
											} else {
												v329 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
												if v329 < int32(0) {
													v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
													v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
													if v333 == int32(0) {
													} else {
														v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v337 == int32(0) {
														} else {
															v341 = F_malloc_usable_size(m, v333)
															mBase = m.M
															v344 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v341))
														}
													}
													F_dlfree(m, v333)
													mBase = m.M
												} else {
												}
												v346 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v346
												v351 = v14 + int32(20)
												v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+int32(8))), 0, 4))) = v352
												v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
												v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 24, 4)))
												m.T0[v357].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
												mBase = m.M
												v359 = m.ExcPending
												if v359 != 0 {
													return
												} else {
													v360 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 11, 1))))
													if v360 < int32(0) {
														v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4)))
														v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
														if v364 == int32(0) {
														} else {
															v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v368 == int32(0) {
															} else {
																v372 = F_malloc_usable_size(m, v364)
																mBase = m.M
																v375 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v372))
															}
														}
														F_dlfree(m, v364)
														mBase = m.M
													} else {
													}
													v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v377
													v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+int32(8))), 0, 4))) = v381
													v384 = v232
													v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
													v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 36, 4)))
													v388 = m.T0[v387].(func(*base.Module, int32) int32)(m, v384)
													mBase = m.M
													v389 = m.ExcPending
													if v389 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v388
														m.G0 = v14 + int32(32)
														return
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
		} else {
			v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462284, 0, 4)))
			v222 = v220 - int32(1)
			v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
			v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
			if base.Ui32((v223-v224)>>(uint(int32(2))%32)) <= base.Ui32(v222) {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v397 = m.ExcPending
				if v397 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v222<<(uint(int32(2))%32))), 0, 4)))
				if v232 == int32(0) {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v397 = m.ExcPending
					if v397 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if l1 != 0 {
						v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
						v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 44, 4)))
						m.T0[v238].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
						mBase = m.M
						v240 = m.ExcPending
						if v240 != 0 {
							return
						} else {
							v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v241
							v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
							v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 32, 4)))
							m.T0[v246].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
							mBase = m.M
							v248 = m.ExcPending
							if v248 != 0 {
								return
							} else {
								v249 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 11, 1))))
								if v249 < int32(0) {
									v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4)))
									v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
									if v253 == int32(0) {
									} else {
										v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v257 == int32(0) {
										} else {
											v261 = F_malloc_usable_size(m, v253)
											mBase = m.M
											v264 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v261))
										}
									}
									F_dlfree(m, v253)
									mBase = m.M
								} else {
								}
								v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8))) = v266
								v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+int32(8))), 0, 4))) = v272
								v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
								v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 12, 4)))
								v315 = m.T0[v314].(func(*base.Module, int32) int32)(m, v232)
								mBase = m.M
								v316 = m.ExcPending
								if v316 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v315
									v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
									v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 16, 4)))
									v320 = m.T0[v319].(func(*base.Module, int32) int32)(m, v232)
									mBase = m.M
									v321 = m.ExcPending
									if v321 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v320
										v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
										v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 20, 4)))
										m.T0[v326].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
										mBase = m.M
										v328 = m.ExcPending
										if v328 != 0 {
											return
										} else {
											v329 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
											if v329 < int32(0) {
												v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
												v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
												if v333 == int32(0) {
												} else {
													v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v337 == int32(0) {
													} else {
														v341 = F_malloc_usable_size(m, v333)
														mBase = m.M
														v344 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v341))
													}
												}
												F_dlfree(m, v333)
												mBase = m.M
											} else {
											}
											v346 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v346
											v351 = v14 + int32(20)
											v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+int32(8))), 0, 4))) = v352
											v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
											v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 24, 4)))
											m.T0[v357].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
											mBase = m.M
											v359 = m.ExcPending
											if v359 != 0 {
												return
											} else {
												v360 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 11, 1))))
												if v360 < int32(0) {
													v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4)))
													v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
													if v364 == int32(0) {
													} else {
														v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v368 == int32(0) {
														} else {
															v372 = F_malloc_usable_size(m, v364)
															mBase = m.M
															v375 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v372))
														}
													}
													F_dlfree(m, v364)
													mBase = m.M
												} else {
												}
												v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v377
												v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+int32(8))), 0, 4))) = v381
												v384 = v232
												v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
												v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 36, 4)))
												v388 = m.T0[v387].(func(*base.Module, int32) int32)(m, v384)
												mBase = m.M
												v389 = m.ExcPending
												if v389 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v388
													m.G0 = v14 + int32(32)
													return
												}
											}
										}
									}
								}
							}
						}
					} else {
						v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
						v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 40, 4)))
						m.T0[v277].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
						mBase = m.M
						v279 = m.ExcPending
						if v279 != 0 {
							return
						} else {
							v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v280
							v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
							v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 28, 4)))
							m.T0[v285].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
							mBase = m.M
							v287 = m.ExcPending
							if v287 != 0 {
								return
							} else {
								v288 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 11, 1))))
								if v288 < int32(0) {
									v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4)))
									v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
									if v292 == int32(0) {
									} else {
										v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v296 == int32(0) {
										} else {
											v300 = F_malloc_usable_size(m, v292)
											mBase = m.M
											v303 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v300))
										}
									}
									F_dlfree(m, v292)
									mBase = m.M
								} else {
								}
								v305 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 8))) = v305
								v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(20))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+int32(8))), 0, 4))) = v311
								v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
								v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 12, 4)))
								v315 = m.T0[v314].(func(*base.Module, int32) int32)(m, v232)
								mBase = m.M
								v316 = m.ExcPending
								if v316 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v315
									v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
									v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 16, 4)))
									v320 = m.T0[v319].(func(*base.Module, int32) int32)(m, v232)
									mBase = m.M
									v321 = m.ExcPending
									if v321 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v320
										v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
										v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 20, 4)))
										m.T0[v326].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
										mBase = m.M
										v328 = m.ExcPending
										if v328 != 0 {
											return
										} else {
											v329 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 11, 1))))
											if v329 < int32(0) {
												v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
												v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
												if v333 == int32(0) {
												} else {
													v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v337 == int32(0) {
													} else {
														v341 = F_malloc_usable_size(m, v333)
														mBase = m.M
														v344 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v341))
													}
												}
												F_dlfree(m, v333)
												mBase = m.M
											} else {
											}
											v346 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v346
											v351 = v14 + int32(20)
											v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+int32(8))), 0, 4))) = v352
											v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
											v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 24, 4)))
											m.T0[v357].(func(*base.Module, int32, int32))(m, v14+int32(12), v232)
											mBase = m.M
											v359 = m.ExcPending
											if v359 != 0 {
												return
											} else {
												v360 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 11, 1))))
												if v360 < int32(0) {
													v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4)))
													v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
													if v364 == int32(0) {
													} else {
														v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v368 == int32(0) {
														} else {
															v372 = F_malloc_usable_size(m, v364)
															mBase = m.M
															v375 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v372))
														}
													}
													F_dlfree(m, v364)
													mBase = m.M
												} else {
												}
												v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v377
												v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+int32(8))), 0, 4))) = v381
												v384 = v232
												v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
												v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 36, 4)))
												v388 = m.T0[v387].(func(*base.Module, int32) int32)(m, v384)
												mBase = m.M
												v389 = m.ExcPending
												if v389 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v388
													m.G0 = v14 + int32(32)
													return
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
func F__ZNSt3__211__money_putIwE8__formatEPwRS2_S3_jPKwS5_RKNS_5ctypeIwEEbRKNS_10money_base7patternEwwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERKNSE_IwNSF_IwEENSH_IwEEEESQ_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v118 int32
	_ = v118
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v154 int32
	_ = v154
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v258 int32
	_ = v258
	var v271 int32
	_ = v271
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v300 int32
	_ = v300
	var v317 int32
	_ = v317
	var v328 int32
	_ = v328
	var v351 int32
	_ = v351
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v370 int32
	_ = v370
	var v378 int32
	_ = v378
	var v407 int32
	_ = v407
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v529 int32
	_ = v529
	var v537 int32
	_ = v537
	var v546 int32
	_ = v546
	var v555 int32
	_ = v555
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v602 int32
	_ = v602
	var v614 int32
	_ = v614
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v651 int32
	_ = v651
	v16 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0
	if l7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v29 = int32(4)
	goto L3
L2:
	;
	v29 = v16
	goto L3
L3:
	;
	v36 = l4
	v48 = l0
	v53 = v16
	goto L4
L4:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+v53)), 0, 1))))
	switch v58 {
	case 0:
		goto L11
	case 1:
		goto L10
	case 2:
		goto L8
	case 3:
		goto L9
	case 4:
		goto L7
	default:
		v602 = v36
		v614 = v48
		goto L6
	}
L5:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l13)), 4, 4)))
	v628 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l13)), 11, 1))))
	v630 = base.B2i32(v628 < int32(0))
	if v628 < int32(0) {
		goto L103
	} else {
		goto L104
	}
L6:
	;
	v624 = v53 + int32(1)
	if v624 != int32(4) {
		v36 = v602
		v48 = v614
		v53 = v624
		goto L4
	} else {
		goto L102
	}
L7:
	;
	v101 = v36 + v29
	if base.Ui32(l5) <= base.Ui32(v101) {
		v154 = v101
		goto L32
	} else {
		goto L33
	}
L8:
	;
	if l3&int32(512) == int32(0) {
		v602 = v36
		v614 = v48
		goto L6
	} else {
		goto L21
	}
L9:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l13)), 4, 4)))
	v72 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l13)), 11, 1))))
	v74 = base.B2i32(v72 < int32(0))
	if v72 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v48
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 44, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32) int32)(m, l6, int32(32))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v48
	v602 = v36
	v614 = v48
	goto L6
L12:
	;
	return
L13:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v64
	v69 = v66 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69
	v602 = v36
	v614 = v69
	goto L6
L14:
	;
	v75 = v71
	goto L16
L15:
	;
	v75 = v72
	goto L16
L16:
	;
	if v75 == int32(0) {
		v602 = v36
		v614 = v48
		goto L6
	} else {
		goto L17
	}
L17:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l13)), 0, 4)))
	v80 = v48 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v80
	if v72 < int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v82 = v78
	goto L20
L19:
	;
	v82 = l13
	goto L20
L20:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v83
	v602 = v36
	v614 = v80
	goto L6
L21:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 4, 4)))
	v88 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 11, 1))))
	v90 = base.B2i32(v88 < int32(0))
	if v88 < int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v91 = v87
	goto L24
L23:
	;
	v91 = v88
	goto L24
L24:
	;
	if v91 == int32(0) {
		v602 = v36
		v614 = v48
		goto L6
	} else {
		goto L25
	}
L25:
	;
	v95 = v91 << (uint(int32(2)) % 32)
	if v95 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 0, 4)))
	if v88 < int32(0) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v99 = v95 + v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v99
	v602 = v36
	v614 = v99
	goto L6
L29:
	;
	v97 = v96
	goto L31
L30:
	;
	v97 = l12
	goto L31
L31:
	;
	base.MemoryCopy(m, v48, v97, v95)
	goto L28
L32:
	;
	if int32(0) < l14 {
		goto L39
	} else {
		goto L40
	}
L33:
	;
	v118 = v101
	goto L34
L34:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32, int32, int32) int32)(m, l6, int32(64), v129)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L12
	} else {
		goto L36
	}
L35:
	;
	v154 = v137
	goto L32
L36:
	;
	if v132 == int32(0) {
		v154 = v118
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v137 = v118 + int32(4)
	if base.Ui32(v137) < base.Ui32(l5) {
		v118 = v137
		goto L34
	} else {
		goto L38
	}
L38:
	;
	goto L35
L39:
	;
	if base.Ui32(v154) <= base.Ui32(v101) {
		goto L44
	} else {
		goto L45
	}
L40:
	;
	v407 = v154
	goto L41
L41:
	;
	if v101 == v407 {
		goto L67
	} else {
		goto L68
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4))) = l9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v370 + int32(4)
	v407 = v378
	goto L41
L43:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 44, 4)))
	v240 = m.T0[v239].(func(*base.Module, int32, int32) int32)(m, l6, int32(48))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L12
	} else {
		goto L53
	}
L44:
	;
	v227 = v154
	v230 = l14
	goto L43
L45:
	;
	goto L46
L46:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v177 = v169
	v185 = v154 - int32(4)
	v188 = l14
	goto L47
L47:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v195
	v197 = int32(4)
	v198 = v185 - v197
	v200 = v188 - int32(1)
	v202 = v177 + v197
	if base.Ui32(v185) <= base.Ui32(v101) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v202
	v209 = v198 + int32(4)
	if v188 == int32(1) {
		v370 = v202
		v378 = v209
		goto L42
	} else {
		goto L52
	}
L49:
	;
	goto L48
L50:
	;
	if v188 != int32(1) {
		v177 = v202
		v185 = v198
		v188 = v200
		goto L47
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v227 = v209
	v230 = v200
	goto L43
L53:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v230 <= int32(0) {
		v370 = v242
		v378 = v227
		goto L42
	} else {
		goto L54
	}
L54:
	;
	v246 = v230 & int32(7)
	if v246 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if base.Ui32(v230) < base.Ui32(int32(8)) {
		v370 = v288
		v378 = v227
		goto L42
	} else {
		goto L62
	}
L56:
	;
	v288 = v242
	v300 = v230
	goto L55
L57:
	;
	goto L58
L58:
	;
	v258 = v242
	v271 = v246
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v240
	v278 = v258 + int32(4)
	v280 = v271 - int32(1)
	if v280 != 0 {
		v258 = v278
		v271 = v280
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v288 = v278
	v300 = v230 & int32(-8)
	goto L55
L61:
	;
	goto L60
L62:
	;
	v317 = v288
	v328 = v300 - int32(1)
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317+int32(28))), 0, 4))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317+int32(24))), 0, 4))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317+int32(20))), 0, 4))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317+int32(16))), 0, 4))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317+int32(12))), 0, 4))) = v240
	v351 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317+v351)), 0, 4))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317+int32(4))), 0, 4))) = v240
	v358 = v317 + int32(32)
	v360 = v328 - v351
	if base.Ui32(v360) < base.Ui32(int32(-2)) {
		v317 = v358
		v328 = v360
		goto L63
	} else {
		goto L65
	}
L64:
	;
	v370 = v358
	v378 = v227
	goto L42
L65:
	;
	goto L64
L66:
	;
	if v48 == v529 {
		goto L96
	} else {
		goto L97
	}
L67:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 44, 4)))
	v421 = m.T0[v420].(func(*base.Module, int32, int32) int32)(m, l6, int32(48))
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L12
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l11)), 4, 4)))
	v429 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l11)), 11, 1))))
	v431 = base.B2i32(v429 < int32(0))
	if v429 < int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4))) = v421
	v426 = v423 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v426
	v529 = v426
	goto L66
L71:
	;
	v432 = v428
	goto L73
L72:
	;
	v432 = v429
	goto L73
L73:
	;
	if v432 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l11)), 0, 4)))
	if v429 < int32(0) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	v437 = int32(-1)
	goto L76
L76:
	;
	v438 = int32(0)
	v455 = v407
	v457 = v438
	v458 = v437
	v460 = v438
	goto L80
L77:
	;
	v434 = v433
	goto L79
L78:
	;
	v434 = l11
	goto L79
L79:
	;
	v435 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))))
	v437 = v435
	goto L76
L80:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v457 != v458 {
		v494 = v465
		v495 = v457
		v496 = v458
		v498 = v460
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v529 = v501
	goto L66
L82:
	;
	v500 = int32(4)
	v501 = v494 + v500
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v501
	v504 = v455 - v500
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4))) = v505
	if v101 != v504 {
		v455 = v504
		v457 = v495 + int32(1)
		v458 = v496
		v460 = v498
		goto L80
	} else {
		goto L95
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 4))) = l10
	v469 = v465 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v469
	v471 = int32(0)
	v473 = v460 + int32(1)
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l11)), 4, 4)))
	v475 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l11)), 11, 1))))
	if v475 < v471 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v478 = v474
	goto L86
L85:
	;
	v478 = v475
	goto L86
L86:
	;
	if base.Ui32(v478) <= base.Ui32(v473) {
		v494 = v469
		v495 = v471
		v496 = v458
		v498 = v473
		goto L82
	} else {
		goto L87
	}
L87:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l11)), 0, 4)))
	if v475 < int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v484 = v481
	goto L90
L89:
	;
	v484 = l11
	goto L90
L90:
	;
	v486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+v473)), 0, 1))))
	if v486 == int32(127) {
		v494 = v469
		v495 = v471
		v496 = int32(-1)
		v498 = v473
		goto L82
	} else {
		goto L91
	}
L91:
	;
	if v475 < int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v491 = v481
	goto L94
L93:
	;
	v491 = l11
	goto L94
L94:
	;
	v493 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491+v473)), 0, 1))))
	v494 = v469
	v495 = v471
	v496 = v493
	v498 = v473
	goto L82
L95:
	;
	goto L81
L96:
	;
	v602 = v101
	v614 = v529
	goto L6
L97:
	;
	v537 = v529 - int32(4)
	if base.Ui32(v537) <= base.Ui32(v48) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v546 = v537
	v555 = v48
	goto L99
L99:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4))) = v565
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 4))) = v564
	v568 = int32(4)
	v569 = v555 + v568
	v571 = v546 - v568
	if base.Ui32(v569) < base.Ui32(v571) {
		v546 = v571
		v555 = v569
		goto L99
	} else {
		goto L101
	}
L100:
	;
	goto L96
L101:
	;
	goto L100
L102:
	;
	goto L5
L103:
	;
	v631 = v627
	goto L105
L104:
	;
	v631 = v628
	goto L105
L105:
	;
	if base.Ui32(int32(1)) < base.Ui32(v631) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v637 = v631<<(uint(int32(2))%32) - int32(4)
	if v637 != 0 {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	v646 = v614
	goto L108
L108:
	;
	switch l3&int32(176) - int32(16) {
	case 0:
		goto L115
	default:
		goto L117
	case 16:
		v651 = v646
		goto L116
	}
L109:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l13)), 0, 4)))
	if v628 < int32(0) {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	goto L111
L111:
	;
	v643 = v637 + v614
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v643
	v646 = v643
	goto L108
L112:
	;
	v639 = v638
	goto L114
L113:
	;
	v639 = l13
	goto L114
L114:
	;
	base.MemoryCopy(m, v614, v639+int32(4), v637)
	goto L111
L115:
	;
	return
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v651
	goto L115
L117:
	;
	v651 = l0
	goto L116
}

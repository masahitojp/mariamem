package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int64
	_ = v95
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int64
	_ = v131
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v224 int64
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int64
	_ = v329
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	v10 = m.G0
	v12 = v10 - int32(144)
	m.G0 = v12
	v15 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
	if v15&int32(-1610612737) != 0 {
		v21 = base.B2i32(v15 != int32(3))
	} else {
		v21 = int32(0)
	}
	if v21 != 0 {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895117), int32(8701809), int32(1018))
		mBase = m.M
		v102 = m.ExcPending
		if v102 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v23 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4)))))
		if v23 != 0 {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895117), int32(8701809), int32(1018))
			mBase = m.M
			v102 = m.ExcPending
			if v102 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v25 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(32), 4)))))
			if v25 != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895117), int32(8701809), int32(1018))
				mBase = m.M
				v102 = m.ExcPending
				if v102 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				F__ZL20buf_LRU_remove_blockP10buf_page_t(m, l0)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
					if v32 == int32(0) {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v37 = v35 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v37
						if v37 != 0 {
						} else {
							v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))))
							v41 = v39 + int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))) = uint16(v41)
						}
						v143 = l1
						for {
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
							if l0 != v149 {
								v143 = v149 + int32(8)
								continue
							} else {
								break
							}
							break
						}
						v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
						v155 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v155
						v158 = l1 & int32(-64)
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
						if v159 == v155 {
							v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
							if v162 == int32(0) {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8709771), int32(8701809), int32(1084))
								mBase = m.M
								v305 = m.ExcPending
								if v305 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v166 = base.AtomicLoad32_16u(m, l0, int32(178))
								if v166&int32(7) == int32(0) {
									F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895065), int32(8701809), int32(1085))
									mBase = m.M
									v310 = m.ExcPending
									if v310 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v172 = int32(0)
									v173 = base.AtomicRmwSub32(m, v158, v172, int32(-2147483648))
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
									v178 = base.AtomicLoad32_16u(m, l0, int32(178))
									v180 = v178 & int32(7)
									if v180 != 0 {
										v183 = int32(512) << (uint(v180) % 32)
									} else {
										v183 = v172
									}
									if base.Ui32(int32(1025)) <= base.Ui32(v183) {
										v190 = v172
										v191 = int32(1024)
										for {
											v196 = int32(1)
											v197 = v190 + v196
											v199 = v191 << (uint(v196) % 32)
											if base.Ui32(v199) < base.Ui32(v183) {
												v190 = v197
												v191 = v199
												continue
											} else {
												break
											}
											break
										}
										v204 = v197
									} else {
										v204 = v172
									}
									F__Z18buf_buddy_free_lowPvm(m, v174, v204)
									mBase = m.M
									v211 = m.ExcPending
									if v211 != 0 {
										return int32(0)
									} else {
										F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(32))
										mBase = m.M
										v213 = m.ExcPending
										if v213 != 0 {
											return int32(0)
										} else {
											if l0 == int32(0) {
											} else {
												v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v217 == int32(0) {
												} else {
													v221 = F_malloc_usable_size(m, l0)
													mBase = m.M
													v224 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v221))
												}
											}
											F_dlfree(m, l0)
											mBase = m.M
											m.G0 = v12 + int32(144)
											return base.B2i32(v159 != int32(0))
										}
									}
								}
							}
						} else {
							v226 = int32(-1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v226
							v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 34, 4))) = v226
							v231 = int32(2)
							atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v231))
							if l2 == int32(0) {
								m.G0 = v12 + int32(144)
								return base.B2i32(v159 != int32(0))
							} else {
								v237 = int32(0)
								v238 = base.AtomicRmwSub32(m, v158, v237, int32(-2147483648))
								v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
								if v239 == v237 {
									m.G0 = v12 + int32(144)
									return base.B2i32(v159 != int32(0))
								} else {
									v242 = int32(178)
									v243 = base.AtomicLoad32_16u(m, l0, v242)
									v244 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v244)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v244
									base.AtomicStore32_16(m, l0, v242, v244)
									v254 = v243 & int32(7)
									if v254 != 0 {
										v257 = int32(512) << (uint(v254) % 32)
									} else {
										v257 = v244
									}
									if base.Ui32(int32(1025)) <= base.Ui32(v257) {
										v264 = v244
										v265 = int32(1024)
										for {
											v270 = int32(1)
											v271 = v264 + v270
											v273 = v265 << (uint(v270) % 32)
											if base.Ui32(v273) < base.Ui32(v257) {
												v264 = v271
												v265 = v273
												continue
											} else {
												break
											}
											break
										}
										v278 = v271
									} else {
										v278 = v244
									}
									F__Z18buf_buddy_free_lowPvm(m, v239, v278)
									mBase = m.M
									v285 = m.ExcPending
									if v285 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(144)
										return base.B2i32(v159 != int32(0))
									}
								}
							}
						}
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
						if v43 != 0 {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v46 = v44 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v46
							if v46 == int32(0) {
								v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))))
								v52 = v50 + int32(1)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))) = uint16(v52)
							} else {
							}
							if l2 != 0 {
								v55 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
								if v55 != int64(0) {
									F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8894724), int32(8701809), int32(1032))
									mBase = m.M
									v107 = m.ExcPending
									if v107 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v59 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
									if base.Ui32(v59) < base.Ui32(int32(1073741824)) {
										v143 = l1
										for {
											v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
											if l0 != v149 {
												v143 = v149 + int32(8)
												continue
											} else {
												break
											}
											break
										}
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
										v155 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v155
										v158 = l1 & int32(-64)
										v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
										if v159 == v155 {
											v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
											if v162 == int32(0) {
												F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8709771), int32(8701809), int32(1084))
												mBase = m.M
												v305 = m.ExcPending
												if v305 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v166 = base.AtomicLoad32_16u(m, l0, int32(178))
												if v166&int32(7) == int32(0) {
													F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895065), int32(8701809), int32(1085))
													mBase = m.M
													v310 = m.ExcPending
													if v310 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v172 = int32(0)
													v173 = base.AtomicRmwSub32(m, v158, v172, int32(-2147483648))
													v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
													v178 = base.AtomicLoad32_16u(m, l0, int32(178))
													v180 = v178 & int32(7)
													if v180 != 0 {
														v183 = int32(512) << (uint(v180) % 32)
													} else {
														v183 = v172
													}
													if base.Ui32(int32(1025)) <= base.Ui32(v183) {
														v190 = v172
														v191 = int32(1024)
														for {
															v196 = int32(1)
															v197 = v190 + v196
															v199 = v191 << (uint(v196) % 32)
															if base.Ui32(v199) < base.Ui32(v183) {
																v190 = v197
																v191 = v199
																continue
															} else {
																break
															}
															break
														}
														v204 = v197
													} else {
														v204 = v172
													}
													F__Z18buf_buddy_free_lowPvm(m, v174, v204)
													mBase = m.M
													v211 = m.ExcPending
													if v211 != 0 {
														return int32(0)
													} else {
														F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(32))
														mBase = m.M
														v213 = m.ExcPending
														if v213 != 0 {
															return int32(0)
														} else {
															if l0 == int32(0) {
															} else {
																v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																if v217 == int32(0) {
																} else {
																	v221 = F_malloc_usable_size(m, l0)
																	mBase = m.M
																	v224 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v221))
																}
															}
															F_dlfree(m, l0)
															mBase = m.M
															m.G0 = v12 + int32(144)
															return base.B2i32(v159 != int32(0))
														}
													}
												}
											}
										} else {
											v226 = int32(-1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v226
											v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 34, 4))) = v226
											v231 = int32(2)
											atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v231))
											if l2 == int32(0) {
												m.G0 = v12 + int32(144)
												return base.B2i32(v159 != int32(0))
											} else {
												v237 = int32(0)
												v238 = base.AtomicRmwSub32(m, v158, v237, int32(-2147483648))
												v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
												if v239 == v237 {
													m.G0 = v12 + int32(144)
													return base.B2i32(v159 != int32(0))
												} else {
													v242 = int32(178)
													v243 = base.AtomicLoad32_16u(m, l0, v242)
													v244 = int32(0)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v244)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v244
													base.AtomicStore32_16(m, l0, v242, v244)
													v254 = v243 & int32(7)
													if v254 != 0 {
														v257 = int32(512) << (uint(v254) % 32)
													} else {
														v257 = v244
													}
													if base.Ui32(int32(1025)) <= base.Ui32(v257) {
														v264 = v244
														v265 = int32(1024)
														for {
															v270 = int32(1)
															v271 = v264 + v270
															v273 = v265 << (uint(v270) % 32)
															if base.Ui32(v273) < base.Ui32(v257) {
																v264 = v271
																v265 = v273
																continue
															} else {
																break
															}
															break
														}
														v278 = v271
													} else {
														v278 = v244
													}
													F__Z18buf_buddy_free_lowPvm(m, v239, v278)
													mBase = m.M
													v285 = m.ExcPending
													if v285 != 0 {
														return int32(0)
													} else {
														m.G0 = v12 + int32(144)
														return base.B2i32(v159 != int32(0))
													}
												}
											}
										}
									} else {
										v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 2))))
										v63 = int32(8)
										v69 = (v62<<(uint(v63)%32) | int32(base.Ui32(v62)>>(uint(v63)%32))) & int32(65535)
										if base.Ui32(int32(12)) < base.Ui32(v69) {
											if base.Ui32(v69-int32(17854)) < base.Ui32(int32(2)) {
												v143 = l1
												for {
													v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
													if l0 != v149 {
														v143 = v149 + int32(8)
														continue
													} else {
														break
													}
													break
												}
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
												v155 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v155
												v158 = l1 & int32(-64)
												v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
												if v159 == v155 {
													v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
													if v162 == int32(0) {
														F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8709771), int32(8701809), int32(1084))
														mBase = m.M
														v305 = m.ExcPending
														if v305 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v166 = base.AtomicLoad32_16u(m, l0, int32(178))
														if v166&int32(7) == int32(0) {
															F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895065), int32(8701809), int32(1085))
															mBase = m.M
															v310 = m.ExcPending
															if v310 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v172 = int32(0)
															v173 = base.AtomicRmwSub32(m, v158, v172, int32(-2147483648))
															v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
															v178 = base.AtomicLoad32_16u(m, l0, int32(178))
															v180 = v178 & int32(7)
															if v180 != 0 {
																v183 = int32(512) << (uint(v180) % 32)
															} else {
																v183 = v172
															}
															if base.Ui32(int32(1025)) <= base.Ui32(v183) {
																v190 = v172
																v191 = int32(1024)
																for {
																	v196 = int32(1)
																	v197 = v190 + v196
																	v199 = v191 << (uint(v196) % 32)
																	if base.Ui32(v199) < base.Ui32(v183) {
																		v190 = v197
																		v191 = v199
																		continue
																	} else {
																		break
																	}
																	break
																}
																v204 = v197
															} else {
																v204 = v172
															}
															F__Z18buf_buddy_free_lowPvm(m, v174, v204)
															mBase = m.M
															v211 = m.ExcPending
															if v211 != 0 {
																return int32(0)
															} else {
																F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(32))
																mBase = m.M
																v213 = m.ExcPending
																if v213 != 0 {
																	return int32(0)
																} else {
																	if l0 == int32(0) {
																	} else {
																		v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																		if v217 == int32(0) {
																		} else {
																			v221 = F_malloc_usable_size(m, l0)
																			mBase = m.M
																			v224 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v221))
																		}
																	}
																	F_dlfree(m, l0)
																	mBase = m.M
																	m.G0 = v12 + int32(144)
																	return base.B2i32(v159 != int32(0))
																}
															}
														}
													}
												} else {
													v226 = int32(-1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v226
													v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 34, 4))) = v226
													v231 = int32(2)
													atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v231))
													if l2 == int32(0) {
														m.G0 = v12 + int32(144)
														return base.B2i32(v159 != int32(0))
													} else {
														v237 = int32(0)
														v238 = base.AtomicRmwSub32(m, v158, v237, int32(-2147483648))
														v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
														if v239 == v237 {
															m.G0 = v12 + int32(144)
															return base.B2i32(v159 != int32(0))
														} else {
															v242 = int32(178)
															v243 = base.AtomicLoad32_16u(m, l0, v242)
															v244 = int32(0)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v244)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v244
															base.AtomicStore32_16(m, l0, v242, v244)
															v254 = v243 & int32(7)
															if v254 != 0 {
																v257 = int32(512) << (uint(v254) % 32)
															} else {
																v257 = v244
															}
															if base.Ui32(int32(1025)) <= base.Ui32(v257) {
																v264 = v244
																v265 = int32(1024)
																for {
																	v270 = int32(1)
																	v271 = v264 + v270
																	v273 = v265 << (uint(v270) % 32)
																	if base.Ui32(v273) < base.Ui32(v257) {
																		v264 = v271
																		v265 = v273
																		continue
																	} else {
																		break
																	}
																	break
																}
																v278 = v271
															} else {
																v278 = v244
															}
															F__Z18buf_buddy_free_lowPvm(m, v239, v278)
															mBase = m.M
															v285 = m.ExcPending
															if v285 != 0 {
																return int32(0)
															} else {
																m.G0 = v12 + int32(144)
																return base.B2i32(v159 != int32(0))
															}
														}
													}
												}
											} else {
												base.MemoryFill(m, v12, int32(0), int32(140))
												v122 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v12)
												mBase = m.M
												v123 = m.ExcPending
												if v123 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = int32(8808352)
													v128 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v122, v12+int32(140))
													mBase = m.M
													v129 = m.ExcPending
													if v129 != 0 {
														v130 = int32(m.ExcTag)
														v131 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v12
														F__ZN2ib5errorD2Ev(m, v122)
														mBase = m.M
														v135 = m.ExcPending
														if v135 != 0 {
														} else {
															{
																m.ExcTag = uint32(v130)
																m.ExcVals[0] = uint64(v131)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														F__ZN2ib5errorD2Ev(m, v122)
														mBase = m.M
														v312 = m.ExcPending
														if v312 != 0 {
															return int32(0)
														} else {
															v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
															v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
															F__Z12ut_print_bufP8_IO_FILEPKvm(m, v314, v43, v316)
															mBase = m.M
															v318 = m.ExcPending
															if v318 != 0 {
																return int32(0)
															} else {
																base.MemoryFill(m, v12, int32(0), int32(140))
																v322 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v12)
																mBase = m.M
																v323 = m.ExcPending
																if v323 != 0 {
																	v327 = v43
																	v328 = int32(m.ExcTag)
																	v329 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v12
																	F__ZN2ib5errorD2Ev(m, v327)
																	mBase = m.M
																	v333 = m.ExcPending
																	if v333 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v328)
																			m.ExcVals[0] = uint64(v329)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m, v322, int32(8808878))
																	mBase = m.M
																	v326 = m.ExcPending
																	if v326 != 0 {
																		v327 = v322
																		v328 = int32(m.ExcTag)
																		v329 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v12
																		F__ZN2ib5errorD2Ev(m, v327)
																		mBase = m.M
																		v333 = m.ExcPending
																		if v333 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v328)
																				m.ExcVals[0] = uint64(v329)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		F__ZN2ib5errorD2Ev(m, v322)
																		mBase = m.M
																		v336 = m.ExcPending
																		if v336 != 0 {
																			return int32(0)
																		} else {
																			v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
																			v340 = base.AtomicLoad32_16u(m, l0, int32(178))
																			v342 = v340 & int32(7)
																			if v342 != 0 {
																				v345 = int32(512) << (uint(v342) % 32)
																			} else {
																				v345 = int32(0)
																			}
																			F__Z12ut_print_bufP8_IO_FILEPKvm(m, v314, v337, v345)
																			mBase = m.M
																			v347 = m.ExcPending
																			if v347 != 0 {
																				return int32(0)
																			} else {
																				F_fputc(m, int32(10), v314)
																				mBase = m.M
																				v350 = m.ExcPending
																				if v350 != 0 {
																					return int32(0)
																				} else {
																					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701809), int32(1071))
																					mBase = m.M
																					v355 = m.ExcPending
																					if v355 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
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
										} else {
											v73 = int32(1) << (uint(v69) % 32)
											if v73&int32(809) == int32(0) {
												if v73&int32(6144) == int32(0) {
													if base.Ui32(v69-int32(17854)) < base.Ui32(int32(2)) {
														v143 = l1
														for {
															v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
															if l0 != v149 {
																v143 = v149 + int32(8)
																continue
															} else {
																break
															}
															break
														}
														v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
														v155 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v155
														v158 = l1 & int32(-64)
														v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
														if v159 == v155 {
															v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
															if v162 == int32(0) {
																F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8709771), int32(8701809), int32(1084))
																mBase = m.M
																v305 = m.ExcPending
																if v305 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v166 = base.AtomicLoad32_16u(m, l0, int32(178))
																if v166&int32(7) == int32(0) {
																	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895065), int32(8701809), int32(1085))
																	mBase = m.M
																	v310 = m.ExcPending
																	if v310 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v172 = int32(0)
																	v173 = base.AtomicRmwSub32(m, v158, v172, int32(-2147483648))
																	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
																	v178 = base.AtomicLoad32_16u(m, l0, int32(178))
																	v180 = v178 & int32(7)
																	if v180 != 0 {
																		v183 = int32(512) << (uint(v180) % 32)
																	} else {
																		v183 = v172
																	}
																	if base.Ui32(int32(1025)) <= base.Ui32(v183) {
																		v190 = v172
																		v191 = int32(1024)
																		for {
																			v196 = int32(1)
																			v197 = v190 + v196
																			v199 = v191 << (uint(v196) % 32)
																			if base.Ui32(v199) < base.Ui32(v183) {
																				v190 = v197
																				v191 = v199
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v204 = v197
																	} else {
																		v204 = v172
																	}
																	F__Z18buf_buddy_free_lowPvm(m, v174, v204)
																	mBase = m.M
																	v211 = m.ExcPending
																	if v211 != 0 {
																		return int32(0)
																	} else {
																		F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(32))
																		mBase = m.M
																		v213 = m.ExcPending
																		if v213 != 0 {
																			return int32(0)
																		} else {
																			if l0 == int32(0) {
																			} else {
																				v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																				if v217 == int32(0) {
																				} else {
																					v221 = F_malloc_usable_size(m, l0)
																					mBase = m.M
																					v224 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v221))
																				}
																			}
																			F_dlfree(m, l0)
																			mBase = m.M
																			m.G0 = v12 + int32(144)
																			return base.B2i32(v159 != int32(0))
																		}
																	}
																}
															}
														} else {
															v226 = int32(-1)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v226
															v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 34, 4))) = v226
															v231 = int32(2)
															atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v231))
															if l2 == int32(0) {
																m.G0 = v12 + int32(144)
																return base.B2i32(v159 != int32(0))
															} else {
																v237 = int32(0)
																v238 = base.AtomicRmwSub32(m, v158, v237, int32(-2147483648))
																v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
																if v239 == v237 {
																	m.G0 = v12 + int32(144)
																	return base.B2i32(v159 != int32(0))
																} else {
																	v242 = int32(178)
																	v243 = base.AtomicLoad32_16u(m, l0, v242)
																	v244 = int32(0)
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v244)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v244
																	base.AtomicStore32_16(m, l0, v242, v244)
																	v254 = v243 & int32(7)
																	if v254 != 0 {
																		v257 = int32(512) << (uint(v254) % 32)
																	} else {
																		v257 = v244
																	}
																	if base.Ui32(int32(1025)) <= base.Ui32(v257) {
																		v264 = v244
																		v265 = int32(1024)
																		for {
																			v270 = int32(1)
																			v271 = v264 + v270
																			v273 = v265 << (uint(v270) % 32)
																			if base.Ui32(v273) < base.Ui32(v257) {
																				v264 = v271
																				v265 = v273
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v278 = v271
																	} else {
																		v278 = v244
																	}
																	F__Z18buf_buddy_free_lowPvm(m, v239, v278)
																	mBase = m.M
																	v285 = m.ExcPending
																	if v285 != 0 {
																		return int32(0)
																	} else {
																		m.G0 = v12 + int32(144)
																		return base.B2i32(v159 != int32(0))
																	}
																}
															}
														}
													} else {
														base.MemoryFill(m, v12, int32(0), int32(140))
														v122 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v12)
														mBase = m.M
														v123 = m.ExcPending
														if v123 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = int32(8808352)
															v128 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v122, v12+int32(140))
															mBase = m.M
															v129 = m.ExcPending
															if v129 != 0 {
																v130 = int32(m.ExcTag)
																v131 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v12
																F__ZN2ib5errorD2Ev(m, v122)
																mBase = m.M
																v135 = m.ExcPending
																if v135 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v130)
																		m.ExcVals[0] = uint64(v131)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																F__ZN2ib5errorD2Ev(m, v122)
																mBase = m.M
																v312 = m.ExcPending
																if v312 != 0 {
																	return int32(0)
																} else {
																	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
																	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
																	F__Z12ut_print_bufP8_IO_FILEPKvm(m, v314, v43, v316)
																	mBase = m.M
																	v318 = m.ExcPending
																	if v318 != 0 {
																		return int32(0)
																	} else {
																		base.MemoryFill(m, v12, int32(0), int32(140))
																		v322 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v12)
																		mBase = m.M
																		v323 = m.ExcPending
																		if v323 != 0 {
																			v327 = v43
																			v328 = int32(m.ExcTag)
																			v329 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v12
																			F__ZN2ib5errorD2Ev(m, v327)
																			mBase = m.M
																			v333 = m.ExcPending
																			if v333 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v328)
																					m.ExcVals[0] = uint64(v329)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m, v322, int32(8808878))
																			mBase = m.M
																			v326 = m.ExcPending
																			if v326 != 0 {
																				v327 = v322
																				v328 = int32(m.ExcTag)
																				v329 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v12
																				F__ZN2ib5errorD2Ev(m, v327)
																				mBase = m.M
																				v333 = m.ExcPending
																				if v333 != 0 {
																				} else {
																					{
																						m.ExcTag = uint32(v328)
																						m.ExcVals[0] = uint64(v329)
																						m.ExcPending = 1
																					}
																				}
																				return int32(0)
																			} else {
																				F__ZN2ib5errorD2Ev(m, v322)
																				mBase = m.M
																				v336 = m.ExcPending
																				if v336 != 0 {
																					return int32(0)
																				} else {
																					v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
																					v340 = base.AtomicLoad32_16u(m, l0, int32(178))
																					v342 = v340 & int32(7)
																					if v342 != 0 {
																						v345 = int32(512) << (uint(v342) % 32)
																					} else {
																						v345 = int32(0)
																					}
																					F__Z12ut_print_bufP8_IO_FILEPKvm(m, v314, v337, v345)
																					mBase = m.M
																					v347 = m.ExcPending
																					if v347 != 0 {
																						return int32(0)
																					} else {
																						F_fputc(m, int32(10), v314)
																						mBase = m.M
																						v350 = m.ExcPending
																						if v350 != 0 {
																							return int32(0)
																						} else {
																							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701809), int32(1071))
																							mBase = m.M
																							v355 = m.ExcPending
																							if v355 != 0 {
																								return int32(0)
																							} else {
																								base.Wasm_trap_unreachable()
																								for {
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
												} else {
													v143 = l1
													for {
														v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
														if l0 != v149 {
															v143 = v149 + int32(8)
															continue
														} else {
															break
														}
														break
													}
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
													v155 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v155
													v158 = l1 & int32(-64)
													v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
													if v159 == v155 {
														v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
														if v162 == int32(0) {
															F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8709771), int32(8701809), int32(1084))
															mBase = m.M
															v305 = m.ExcPending
															if v305 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v166 = base.AtomicLoad32_16u(m, l0, int32(178))
															if v166&int32(7) == int32(0) {
																F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895065), int32(8701809), int32(1085))
																mBase = m.M
																v310 = m.ExcPending
																if v310 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v172 = int32(0)
																v173 = base.AtomicRmwSub32(m, v158, v172, int32(-2147483648))
																v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
																v178 = base.AtomicLoad32_16u(m, l0, int32(178))
																v180 = v178 & int32(7)
																if v180 != 0 {
																	v183 = int32(512) << (uint(v180) % 32)
																} else {
																	v183 = v172
																}
																if base.Ui32(int32(1025)) <= base.Ui32(v183) {
																	v190 = v172
																	v191 = int32(1024)
																	for {
																		v196 = int32(1)
																		v197 = v190 + v196
																		v199 = v191 << (uint(v196) % 32)
																		if base.Ui32(v199) < base.Ui32(v183) {
																			v190 = v197
																			v191 = v199
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v204 = v197
																} else {
																	v204 = v172
																}
																F__Z18buf_buddy_free_lowPvm(m, v174, v204)
																mBase = m.M
																v211 = m.ExcPending
																if v211 != 0 {
																	return int32(0)
																} else {
																	F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(32))
																	mBase = m.M
																	v213 = m.ExcPending
																	if v213 != 0 {
																		return int32(0)
																	} else {
																		if l0 == int32(0) {
																		} else {
																			v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																			if v217 == int32(0) {
																			} else {
																				v221 = F_malloc_usable_size(m, l0)
																				mBase = m.M
																				v224 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v221))
																			}
																		}
																		F_dlfree(m, l0)
																		mBase = m.M
																		m.G0 = v12 + int32(144)
																		return base.B2i32(v159 != int32(0))
																	}
																}
															}
														}
													} else {
														v226 = int32(-1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v226
														v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 34, 4))) = v226
														v231 = int32(2)
														atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v231))
														if l2 == int32(0) {
															m.G0 = v12 + int32(144)
															return base.B2i32(v159 != int32(0))
														} else {
															v237 = int32(0)
															v238 = base.AtomicRmwSub32(m, v158, v237, int32(-2147483648))
															v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
															if v239 == v237 {
																m.G0 = v12 + int32(144)
																return base.B2i32(v159 != int32(0))
															} else {
																v242 = int32(178)
																v243 = base.AtomicLoad32_16u(m, l0, v242)
																v244 = int32(0)
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v244)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v244
																base.AtomicStore32_16(m, l0, v242, v244)
																v254 = v243 & int32(7)
																if v254 != 0 {
																	v257 = int32(512) << (uint(v254) % 32)
																} else {
																	v257 = v244
																}
																if base.Ui32(int32(1025)) <= base.Ui32(v257) {
																	v264 = v244
																	v265 = int32(1024)
																	for {
																		v270 = int32(1)
																		v271 = v264 + v270
																		v273 = v265 << (uint(v270) % 32)
																		if base.Ui32(v273) < base.Ui32(v257) {
																			v264 = v271
																			v265 = v273
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v278 = v271
																} else {
																	v278 = v244
																}
																F__Z18buf_buddy_free_lowPvm(m, v239, v278)
																mBase = m.M
																v285 = m.ExcPending
																if v285 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v12 + int32(144)
																	return base.B2i32(v159 != int32(0))
																}
															}
														}
													}
												}
											} else {
												if l2 != 0 {
												} else {
													v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
													v85 = base.AtomicLoad32_16u(m, l0, int32(178))
													v87 = v85 & int32(7)
													if v87 != 0 {
														v90 = int32(512) << (uint(v87) % 32)
													} else {
														v90 = int32(0)
													}
													if v90 == int32(0) {
													} else {
														base.MemoryCopy(m, v82, v43, v90)
													}
												}
												v143 = l1
												for {
													v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
													if l0 != v149 {
														v143 = v149 + int32(8)
														continue
													} else {
														break
													}
													break
												}
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
												v155 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v155
												v158 = l1 & int32(-64)
												v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
												if v159 == v155 {
													v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
													if v162 == int32(0) {
														F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8709771), int32(8701809), int32(1084))
														mBase = m.M
														v305 = m.ExcPending
														if v305 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v166 = base.AtomicLoad32_16u(m, l0, int32(178))
														if v166&int32(7) == int32(0) {
															F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895065), int32(8701809), int32(1085))
															mBase = m.M
															v310 = m.ExcPending
															if v310 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v172 = int32(0)
															v173 = base.AtomicRmwSub32(m, v158, v172, int32(-2147483648))
															v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
															v178 = base.AtomicLoad32_16u(m, l0, int32(178))
															v180 = v178 & int32(7)
															if v180 != 0 {
																v183 = int32(512) << (uint(v180) % 32)
															} else {
																v183 = v172
															}
															if base.Ui32(int32(1025)) <= base.Ui32(v183) {
																v190 = v172
																v191 = int32(1024)
																for {
																	v196 = int32(1)
																	v197 = v190 + v196
																	v199 = v191 << (uint(v196) % 32)
																	if base.Ui32(v199) < base.Ui32(v183) {
																		v190 = v197
																		v191 = v199
																		continue
																	} else {
																		break
																	}
																	break
																}
																v204 = v197
															} else {
																v204 = v172
															}
															F__Z18buf_buddy_free_lowPvm(m, v174, v204)
															mBase = m.M
															v211 = m.ExcPending
															if v211 != 0 {
																return int32(0)
															} else {
																F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(32))
																mBase = m.M
																v213 = m.ExcPending
																if v213 != 0 {
																	return int32(0)
																} else {
																	if l0 == int32(0) {
																	} else {
																		v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																		if v217 == int32(0) {
																		} else {
																			v221 = F_malloc_usable_size(m, l0)
																			mBase = m.M
																			v224 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v221))
																		}
																	}
																	F_dlfree(m, l0)
																	mBase = m.M
																	m.G0 = v12 + int32(144)
																	return base.B2i32(v159 != int32(0))
																}
															}
														}
													}
												} else {
													v226 = int32(-1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v226
													v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 34, 4))) = v226
													v231 = int32(2)
													atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v231))
													if l2 == int32(0) {
														m.G0 = v12 + int32(144)
														return base.B2i32(v159 != int32(0))
													} else {
														v237 = int32(0)
														v238 = base.AtomicRmwSub32(m, v158, v237, int32(-2147483648))
														v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
														if v239 == v237 {
															m.G0 = v12 + int32(144)
															return base.B2i32(v159 != int32(0))
														} else {
															v242 = int32(178)
															v243 = base.AtomicLoad32_16u(m, l0, v242)
															v244 = int32(0)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v244)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v244
															base.AtomicStore32_16(m, l0, v242, v244)
															v254 = v243 & int32(7)
															if v254 != 0 {
																v257 = int32(512) << (uint(v254) % 32)
															} else {
																v257 = v244
															}
															if base.Ui32(int32(1025)) <= base.Ui32(v257) {
																v264 = v244
																v265 = int32(1024)
																for {
																	v270 = int32(1)
																	v271 = v264 + v270
																	v273 = v265 << (uint(v270) % 32)
																	if base.Ui32(v273) < base.Ui32(v257) {
																		v264 = v271
																		v265 = v273
																		continue
																	} else {
																		break
																	}
																	break
																}
																v278 = v271
															} else {
																v278 = v244
															}
															F__Z18buf_buddy_free_lowPvm(m, v239, v278)
															mBase = m.M
															v285 = m.ExcPending
															if v285 != 0 {
																return int32(0)
															} else {
																m.G0 = v12 + int32(144)
																return base.B2i32(v159 != int32(0))
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								v59 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
								if base.Ui32(v59) < base.Ui32(int32(1073741824)) {
									v143 = l1
									for {
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
										if l0 != v149 {
											v143 = v149 + int32(8)
											continue
										} else {
											break
										}
										break
									}
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
									v155 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v155
									v158 = l1 & int32(-64)
									v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
									if v159 == v155 {
										v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
										if v162 == int32(0) {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8709771), int32(8701809), int32(1084))
											mBase = m.M
											v305 = m.ExcPending
											if v305 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v166 = base.AtomicLoad32_16u(m, l0, int32(178))
											if v166&int32(7) == int32(0) {
												F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895065), int32(8701809), int32(1085))
												mBase = m.M
												v310 = m.ExcPending
												if v310 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v172 = int32(0)
												v173 = base.AtomicRmwSub32(m, v158, v172, int32(-2147483648))
												v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
												v178 = base.AtomicLoad32_16u(m, l0, int32(178))
												v180 = v178 & int32(7)
												if v180 != 0 {
													v183 = int32(512) << (uint(v180) % 32)
												} else {
													v183 = v172
												}
												if base.Ui32(int32(1025)) <= base.Ui32(v183) {
													v190 = v172
													v191 = int32(1024)
													for {
														v196 = int32(1)
														v197 = v190 + v196
														v199 = v191 << (uint(v196) % 32)
														if base.Ui32(v199) < base.Ui32(v183) {
															v190 = v197
															v191 = v199
															continue
														} else {
															break
														}
														break
													}
													v204 = v197
												} else {
													v204 = v172
												}
												F__Z18buf_buddy_free_lowPvm(m, v174, v204)
												mBase = m.M
												v211 = m.ExcPending
												if v211 != 0 {
													return int32(0)
												} else {
													F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(32))
													mBase = m.M
													v213 = m.ExcPending
													if v213 != 0 {
														return int32(0)
													} else {
														if l0 == int32(0) {
														} else {
															v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
															if v217 == int32(0) {
															} else {
																v221 = F_malloc_usable_size(m, l0)
																mBase = m.M
																v224 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v221))
															}
														}
														F_dlfree(m, l0)
														mBase = m.M
														m.G0 = v12 + int32(144)
														return base.B2i32(v159 != int32(0))
													}
												}
											}
										}
									} else {
										v226 = int32(-1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v226
										v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 34, 4))) = v226
										v231 = int32(2)
										atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v231))
										if l2 == int32(0) {
											m.G0 = v12 + int32(144)
											return base.B2i32(v159 != int32(0))
										} else {
											v237 = int32(0)
											v238 = base.AtomicRmwSub32(m, v158, v237, int32(-2147483648))
											v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
											if v239 == v237 {
												m.G0 = v12 + int32(144)
												return base.B2i32(v159 != int32(0))
											} else {
												v242 = int32(178)
												v243 = base.AtomicLoad32_16u(m, l0, v242)
												v244 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v244)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v244
												base.AtomicStore32_16(m, l0, v242, v244)
												v254 = v243 & int32(7)
												if v254 != 0 {
													v257 = int32(512) << (uint(v254) % 32)
												} else {
													v257 = v244
												}
												if base.Ui32(int32(1025)) <= base.Ui32(v257) {
													v264 = v244
													v265 = int32(1024)
													for {
														v270 = int32(1)
														v271 = v264 + v270
														v273 = v265 << (uint(v270) % 32)
														if base.Ui32(v273) < base.Ui32(v257) {
															v264 = v271
															v265 = v273
															continue
														} else {
															break
														}
														break
													}
													v278 = v271
												} else {
													v278 = v244
												}
												F__Z18buf_buddy_free_lowPvm(m, v239, v278)
												mBase = m.M
												v285 = m.ExcPending
												if v285 != 0 {
													return int32(0)
												} else {
													m.G0 = v12 + int32(144)
													return base.B2i32(v159 != int32(0))
												}
											}
										}
									}
								} else {
									v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 2))))
									v63 = int32(8)
									v69 = (v62<<(uint(v63)%32) | int32(base.Ui32(v62)>>(uint(v63)%32))) & int32(65535)
									if base.Ui32(int32(12)) < base.Ui32(v69) {
										if base.Ui32(v69-int32(17854)) < base.Ui32(int32(2)) {
											v143 = l1
											for {
												v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
												if l0 != v149 {
													v143 = v149 + int32(8)
													continue
												} else {
													break
												}
												break
											}
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
											v155 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v155
											v158 = l1 & int32(-64)
											v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
											if v159 == v155 {
												v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
												if v162 == int32(0) {
													F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8709771), int32(8701809), int32(1084))
													mBase = m.M
													v305 = m.ExcPending
													if v305 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v166 = base.AtomicLoad32_16u(m, l0, int32(178))
													if v166&int32(7) == int32(0) {
														F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895065), int32(8701809), int32(1085))
														mBase = m.M
														v310 = m.ExcPending
														if v310 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v172 = int32(0)
														v173 = base.AtomicRmwSub32(m, v158, v172, int32(-2147483648))
														v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
														v178 = base.AtomicLoad32_16u(m, l0, int32(178))
														v180 = v178 & int32(7)
														if v180 != 0 {
															v183 = int32(512) << (uint(v180) % 32)
														} else {
															v183 = v172
														}
														if base.Ui32(int32(1025)) <= base.Ui32(v183) {
															v190 = v172
															v191 = int32(1024)
															for {
																v196 = int32(1)
																v197 = v190 + v196
																v199 = v191 << (uint(v196) % 32)
																if base.Ui32(v199) < base.Ui32(v183) {
																	v190 = v197
																	v191 = v199
																	continue
																} else {
																	break
																}
																break
															}
															v204 = v197
														} else {
															v204 = v172
														}
														F__Z18buf_buddy_free_lowPvm(m, v174, v204)
														mBase = m.M
														v211 = m.ExcPending
														if v211 != 0 {
															return int32(0)
														} else {
															F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(32))
															mBase = m.M
															v213 = m.ExcPending
															if v213 != 0 {
																return int32(0)
															} else {
																if l0 == int32(0) {
																} else {
																	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																	if v217 == int32(0) {
																	} else {
																		v221 = F_malloc_usable_size(m, l0)
																		mBase = m.M
																		v224 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v221))
																	}
																}
																F_dlfree(m, l0)
																mBase = m.M
																m.G0 = v12 + int32(144)
																return base.B2i32(v159 != int32(0))
															}
														}
													}
												}
											} else {
												v226 = int32(-1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v226
												v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 34, 4))) = v226
												v231 = int32(2)
												atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v231))
												if l2 == int32(0) {
													m.G0 = v12 + int32(144)
													return base.B2i32(v159 != int32(0))
												} else {
													v237 = int32(0)
													v238 = base.AtomicRmwSub32(m, v158, v237, int32(-2147483648))
													v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
													if v239 == v237 {
														m.G0 = v12 + int32(144)
														return base.B2i32(v159 != int32(0))
													} else {
														v242 = int32(178)
														v243 = base.AtomicLoad32_16u(m, l0, v242)
														v244 = int32(0)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v244)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v244
														base.AtomicStore32_16(m, l0, v242, v244)
														v254 = v243 & int32(7)
														if v254 != 0 {
															v257 = int32(512) << (uint(v254) % 32)
														} else {
															v257 = v244
														}
														if base.Ui32(int32(1025)) <= base.Ui32(v257) {
															v264 = v244
															v265 = int32(1024)
															for {
																v270 = int32(1)
																v271 = v264 + v270
																v273 = v265 << (uint(v270) % 32)
																if base.Ui32(v273) < base.Ui32(v257) {
																	v264 = v271
																	v265 = v273
																	continue
																} else {
																	break
																}
																break
															}
															v278 = v271
														} else {
															v278 = v244
														}
														F__Z18buf_buddy_free_lowPvm(m, v239, v278)
														mBase = m.M
														v285 = m.ExcPending
														if v285 != 0 {
															return int32(0)
														} else {
															m.G0 = v12 + int32(144)
															return base.B2i32(v159 != int32(0))
														}
													}
												}
											}
										} else {
											base.MemoryFill(m, v12, int32(0), int32(140))
											v122 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v12)
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = int32(8808352)
												v128 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v122, v12+int32(140))
												mBase = m.M
												v129 = m.ExcPending
												if v129 != 0 {
													v130 = int32(m.ExcTag)
													v131 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v12
													F__ZN2ib5errorD2Ev(m, v122)
													mBase = m.M
													v135 = m.ExcPending
													if v135 != 0 {
													} else {
														{
															m.ExcTag = uint32(v130)
															m.ExcVals[0] = uint64(v131)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													F__ZN2ib5errorD2Ev(m, v122)
													mBase = m.M
													v312 = m.ExcPending
													if v312 != 0 {
														return int32(0)
													} else {
														v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
														v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
														F__Z12ut_print_bufP8_IO_FILEPKvm(m, v314, v43, v316)
														mBase = m.M
														v318 = m.ExcPending
														if v318 != 0 {
															return int32(0)
														} else {
															base.MemoryFill(m, v12, int32(0), int32(140))
															v322 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v12)
															mBase = m.M
															v323 = m.ExcPending
															if v323 != 0 {
																v327 = v43
																v328 = int32(m.ExcTag)
																v329 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v12
																F__ZN2ib5errorD2Ev(m, v327)
																mBase = m.M
																v333 = m.ExcPending
																if v333 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v328)
																		m.ExcVals[0] = uint64(v329)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m, v322, int32(8808878))
																mBase = m.M
																v326 = m.ExcPending
																if v326 != 0 {
																	v327 = v322
																	v328 = int32(m.ExcTag)
																	v329 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v12
																	F__ZN2ib5errorD2Ev(m, v327)
																	mBase = m.M
																	v333 = m.ExcPending
																	if v333 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v328)
																			m.ExcVals[0] = uint64(v329)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	F__ZN2ib5errorD2Ev(m, v322)
																	mBase = m.M
																	v336 = m.ExcPending
																	if v336 != 0 {
																		return int32(0)
																	} else {
																		v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
																		v340 = base.AtomicLoad32_16u(m, l0, int32(178))
																		v342 = v340 & int32(7)
																		if v342 != 0 {
																			v345 = int32(512) << (uint(v342) % 32)
																		} else {
																			v345 = int32(0)
																		}
																		F__Z12ut_print_bufP8_IO_FILEPKvm(m, v314, v337, v345)
																		mBase = m.M
																		v347 = m.ExcPending
																		if v347 != 0 {
																			return int32(0)
																		} else {
																			F_fputc(m, int32(10), v314)
																			mBase = m.M
																			v350 = m.ExcPending
																			if v350 != 0 {
																				return int32(0)
																			} else {
																				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701809), int32(1071))
																				mBase = m.M
																				v355 = m.ExcPending
																				if v355 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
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
									} else {
										v73 = int32(1) << (uint(v69) % 32)
										if v73&int32(809) == int32(0) {
											if v73&int32(6144) == int32(0) {
												if base.Ui32(v69-int32(17854)) < base.Ui32(int32(2)) {
													v143 = l1
													for {
														v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
														if l0 != v149 {
															v143 = v149 + int32(8)
															continue
														} else {
															break
														}
														break
													}
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
													v155 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v155
													v158 = l1 & int32(-64)
													v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
													if v159 == v155 {
														v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
														if v162 == int32(0) {
															F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8709771), int32(8701809), int32(1084))
															mBase = m.M
															v305 = m.ExcPending
															if v305 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v166 = base.AtomicLoad32_16u(m, l0, int32(178))
															if v166&int32(7) == int32(0) {
																F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895065), int32(8701809), int32(1085))
																mBase = m.M
																v310 = m.ExcPending
																if v310 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v172 = int32(0)
																v173 = base.AtomicRmwSub32(m, v158, v172, int32(-2147483648))
																v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
																v178 = base.AtomicLoad32_16u(m, l0, int32(178))
																v180 = v178 & int32(7)
																if v180 != 0 {
																	v183 = int32(512) << (uint(v180) % 32)
																} else {
																	v183 = v172
																}
																if base.Ui32(int32(1025)) <= base.Ui32(v183) {
																	v190 = v172
																	v191 = int32(1024)
																	for {
																		v196 = int32(1)
																		v197 = v190 + v196
																		v199 = v191 << (uint(v196) % 32)
																		if base.Ui32(v199) < base.Ui32(v183) {
																			v190 = v197
																			v191 = v199
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v204 = v197
																} else {
																	v204 = v172
																}
																F__Z18buf_buddy_free_lowPvm(m, v174, v204)
																mBase = m.M
																v211 = m.ExcPending
																if v211 != 0 {
																	return int32(0)
																} else {
																	F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(32))
																	mBase = m.M
																	v213 = m.ExcPending
																	if v213 != 0 {
																		return int32(0)
																	} else {
																		if l0 == int32(0) {
																		} else {
																			v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																			if v217 == int32(0) {
																			} else {
																				v221 = F_malloc_usable_size(m, l0)
																				mBase = m.M
																				v224 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v221))
																			}
																		}
																		F_dlfree(m, l0)
																		mBase = m.M
																		m.G0 = v12 + int32(144)
																		return base.B2i32(v159 != int32(0))
																	}
																}
															}
														}
													} else {
														v226 = int32(-1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v226
														v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 34, 4))) = v226
														v231 = int32(2)
														atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v231))
														if l2 == int32(0) {
															m.G0 = v12 + int32(144)
															return base.B2i32(v159 != int32(0))
														} else {
															v237 = int32(0)
															v238 = base.AtomicRmwSub32(m, v158, v237, int32(-2147483648))
															v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
															if v239 == v237 {
																m.G0 = v12 + int32(144)
																return base.B2i32(v159 != int32(0))
															} else {
																v242 = int32(178)
																v243 = base.AtomicLoad32_16u(m, l0, v242)
																v244 = int32(0)
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v244)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v244
																base.AtomicStore32_16(m, l0, v242, v244)
																v254 = v243 & int32(7)
																if v254 != 0 {
																	v257 = int32(512) << (uint(v254) % 32)
																} else {
																	v257 = v244
																}
																if base.Ui32(int32(1025)) <= base.Ui32(v257) {
																	v264 = v244
																	v265 = int32(1024)
																	for {
																		v270 = int32(1)
																		v271 = v264 + v270
																		v273 = v265 << (uint(v270) % 32)
																		if base.Ui32(v273) < base.Ui32(v257) {
																			v264 = v271
																			v265 = v273
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v278 = v271
																} else {
																	v278 = v244
																}
																F__Z18buf_buddy_free_lowPvm(m, v239, v278)
																mBase = m.M
																v285 = m.ExcPending
																if v285 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v12 + int32(144)
																	return base.B2i32(v159 != int32(0))
																}
															}
														}
													}
												} else {
													base.MemoryFill(m, v12, int32(0), int32(140))
													v122 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v12)
													mBase = m.M
													v123 = m.ExcPending
													if v123 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 140, 4))) = int32(8808352)
														v128 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v122, v12+int32(140))
														mBase = m.M
														v129 = m.ExcPending
														if v129 != 0 {
															v130 = int32(m.ExcTag)
															v131 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v12
															F__ZN2ib5errorD2Ev(m, v122)
															mBase = m.M
															v135 = m.ExcPending
															if v135 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v130)
																	m.ExcVals[0] = uint64(v131)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															F__ZN2ib5errorD2Ev(m, v122)
															mBase = m.M
															v312 = m.ExcPending
															if v312 != 0 {
																return int32(0)
															} else {
																v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
																v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
																F__Z12ut_print_bufP8_IO_FILEPKvm(m, v314, v43, v316)
																mBase = m.M
																v318 = m.ExcPending
																if v318 != 0 {
																	return int32(0)
																} else {
																	base.MemoryFill(m, v12, int32(0), int32(140))
																	v322 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v12)
																	mBase = m.M
																	v323 = m.ExcPending
																	if v323 != 0 {
																		v327 = v43
																		v328 = int32(m.ExcTag)
																		v329 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v12
																		F__ZN2ib5errorD2Ev(m, v327)
																		mBase = m.M
																		v333 = m.ExcPending
																		if v333 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v328)
																				m.ExcVals[0] = uint64(v329)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m, v322, int32(8808878))
																		mBase = m.M
																		v326 = m.ExcPending
																		if v326 != 0 {
																			v327 = v322
																			v328 = int32(m.ExcTag)
																			v329 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v12
																			F__ZN2ib5errorD2Ev(m, v327)
																			mBase = m.M
																			v333 = m.ExcPending
																			if v333 != 0 {
																			} else {
																				{
																					m.ExcTag = uint32(v328)
																					m.ExcVals[0] = uint64(v329)
																					m.ExcPending = 1
																				}
																			}
																			return int32(0)
																		} else {
																			F__ZN2ib5errorD2Ev(m, v322)
																			mBase = m.M
																			v336 = m.ExcPending
																			if v336 != 0 {
																				return int32(0)
																			} else {
																				v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
																				v340 = base.AtomicLoad32_16u(m, l0, int32(178))
																				v342 = v340 & int32(7)
																				if v342 != 0 {
																					v345 = int32(512) << (uint(v342) % 32)
																				} else {
																					v345 = int32(0)
																				}
																				F__Z12ut_print_bufP8_IO_FILEPKvm(m, v314, v337, v345)
																				mBase = m.M
																				v347 = m.ExcPending
																				if v347 != 0 {
																					return int32(0)
																				} else {
																					F_fputc(m, int32(10), v314)
																					mBase = m.M
																					v350 = m.ExcPending
																					if v350 != 0 {
																						return int32(0)
																					} else {
																						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701809), int32(1071))
																						mBase = m.M
																						v355 = m.ExcPending
																						if v355 != 0 {
																							return int32(0)
																						} else {
																							base.Wasm_trap_unreachable()
																							for {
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
											} else {
												v143 = l1
												for {
													v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
													if l0 != v149 {
														v143 = v149 + int32(8)
														continue
													} else {
														break
													}
													break
												}
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
												v155 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v155
												v158 = l1 & int32(-64)
												v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
												if v159 == v155 {
													v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
													if v162 == int32(0) {
														F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8709771), int32(8701809), int32(1084))
														mBase = m.M
														v305 = m.ExcPending
														if v305 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v166 = base.AtomicLoad32_16u(m, l0, int32(178))
														if v166&int32(7) == int32(0) {
															F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895065), int32(8701809), int32(1085))
															mBase = m.M
															v310 = m.ExcPending
															if v310 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v172 = int32(0)
															v173 = base.AtomicRmwSub32(m, v158, v172, int32(-2147483648))
															v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
															v178 = base.AtomicLoad32_16u(m, l0, int32(178))
															v180 = v178 & int32(7)
															if v180 != 0 {
																v183 = int32(512) << (uint(v180) % 32)
															} else {
																v183 = v172
															}
															if base.Ui32(int32(1025)) <= base.Ui32(v183) {
																v190 = v172
																v191 = int32(1024)
																for {
																	v196 = int32(1)
																	v197 = v190 + v196
																	v199 = v191 << (uint(v196) % 32)
																	if base.Ui32(v199) < base.Ui32(v183) {
																		v190 = v197
																		v191 = v199
																		continue
																	} else {
																		break
																	}
																	break
																}
																v204 = v197
															} else {
																v204 = v172
															}
															F__Z18buf_buddy_free_lowPvm(m, v174, v204)
															mBase = m.M
															v211 = m.ExcPending
															if v211 != 0 {
																return int32(0)
															} else {
																F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(32))
																mBase = m.M
																v213 = m.ExcPending
																if v213 != 0 {
																	return int32(0)
																} else {
																	if l0 == int32(0) {
																	} else {
																		v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																		if v217 == int32(0) {
																		} else {
																			v221 = F_malloc_usable_size(m, l0)
																			mBase = m.M
																			v224 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v221))
																		}
																	}
																	F_dlfree(m, l0)
																	mBase = m.M
																	m.G0 = v12 + int32(144)
																	return base.B2i32(v159 != int32(0))
																}
															}
														}
													}
												} else {
													v226 = int32(-1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v226
													v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 34, 4))) = v226
													v231 = int32(2)
													atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v231))
													if l2 == int32(0) {
														m.G0 = v12 + int32(144)
														return base.B2i32(v159 != int32(0))
													} else {
														v237 = int32(0)
														v238 = base.AtomicRmwSub32(m, v158, v237, int32(-2147483648))
														v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
														if v239 == v237 {
															m.G0 = v12 + int32(144)
															return base.B2i32(v159 != int32(0))
														} else {
															v242 = int32(178)
															v243 = base.AtomicLoad32_16u(m, l0, v242)
															v244 = int32(0)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v244)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v244
															base.AtomicStore32_16(m, l0, v242, v244)
															v254 = v243 & int32(7)
															if v254 != 0 {
																v257 = int32(512) << (uint(v254) % 32)
															} else {
																v257 = v244
															}
															if base.Ui32(int32(1025)) <= base.Ui32(v257) {
																v264 = v244
																v265 = int32(1024)
																for {
																	v270 = int32(1)
																	v271 = v264 + v270
																	v273 = v265 << (uint(v270) % 32)
																	if base.Ui32(v273) < base.Ui32(v257) {
																		v264 = v271
																		v265 = v273
																		continue
																	} else {
																		break
																	}
																	break
																}
																v278 = v271
															} else {
																v278 = v244
															}
															F__Z18buf_buddy_free_lowPvm(m, v239, v278)
															mBase = m.M
															v285 = m.ExcPending
															if v285 != 0 {
																return int32(0)
															} else {
																m.G0 = v12 + int32(144)
																return base.B2i32(v159 != int32(0))
															}
														}
													}
												}
											}
										} else {
											if l2 != 0 {
											} else {
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
												v85 = base.AtomicLoad32_16u(m, l0, int32(178))
												v87 = v85 & int32(7)
												if v87 != 0 {
													v90 = int32(512) << (uint(v87) % 32)
												} else {
													v90 = int32(0)
												}
												if v90 == int32(0) {
												} else {
													base.MemoryCopy(m, v82, v43, v90)
												}
											}
											v143 = l1
											for {
												v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
												if l0 != v149 {
													v143 = v149 + int32(8)
													continue
												} else {
													break
												}
												break
											}
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
											v155 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v155
											v158 = l1 & int32(-64)
											v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
											if v159 == v155 {
												v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
												if v162 == int32(0) {
													F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8709771), int32(8701809), int32(1084))
													mBase = m.M
													v305 = m.ExcPending
													if v305 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v166 = base.AtomicLoad32_16u(m, l0, int32(178))
													if v166&int32(7) == int32(0) {
														F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895065), int32(8701809), int32(1085))
														mBase = m.M
														v310 = m.ExcPending
														if v310 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v172 = int32(0)
														v173 = base.AtomicRmwSub32(m, v158, v172, int32(-2147483648))
														v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
														v178 = base.AtomicLoad32_16u(m, l0, int32(178))
														v180 = v178 & int32(7)
														if v180 != 0 {
															v183 = int32(512) << (uint(v180) % 32)
														} else {
															v183 = v172
														}
														if base.Ui32(int32(1025)) <= base.Ui32(v183) {
															v190 = v172
															v191 = int32(1024)
															for {
																v196 = int32(1)
																v197 = v190 + v196
																v199 = v191 << (uint(v196) % 32)
																if base.Ui32(v199) < base.Ui32(v183) {
																	v190 = v197
																	v191 = v199
																	continue
																} else {
																	break
																}
																break
															}
															v204 = v197
														} else {
															v204 = v172
														}
														F__Z18buf_buddy_free_lowPvm(m, v174, v204)
														mBase = m.M
														v211 = m.ExcPending
														if v211 != 0 {
															return int32(0)
														} else {
															F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(32))
															mBase = m.M
															v213 = m.ExcPending
															if v213 != 0 {
																return int32(0)
															} else {
																if l0 == int32(0) {
																} else {
																	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
																	if v217 == int32(0) {
																	} else {
																		v221 = F_malloc_usable_size(m, l0)
																		mBase = m.M
																		v224 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v221))
																	}
																}
																F_dlfree(m, l0)
																mBase = m.M
																m.G0 = v12 + int32(144)
																return base.B2i32(v159 != int32(0))
															}
														}
													}
												}
											} else {
												v226 = int32(-1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v226
												v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 34, 4))) = v226
												v231 = int32(2)
												atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v231))
												if l2 == int32(0) {
													m.G0 = v12 + int32(144)
													return base.B2i32(v159 != int32(0))
												} else {
													v237 = int32(0)
													v238 = base.AtomicRmwSub32(m, v158, v237, int32(-2147483648))
													v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
													if v239 == v237 {
														m.G0 = v12 + int32(144)
														return base.B2i32(v159 != int32(0))
													} else {
														v242 = int32(178)
														v243 = base.AtomicLoad32_16u(m, l0, v242)
														v244 = int32(0)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v244)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v244
														base.AtomicStore32_16(m, l0, v242, v244)
														v254 = v243 & int32(7)
														if v254 != 0 {
															v257 = int32(512) << (uint(v254) % 32)
														} else {
															v257 = v244
														}
														if base.Ui32(int32(1025)) <= base.Ui32(v257) {
															v264 = v244
															v265 = int32(1024)
															for {
																v270 = int32(1)
																v271 = v264 + v270
																v273 = v265 << (uint(v270) % 32)
																if base.Ui32(v273) < base.Ui32(v257) {
																	v264 = v271
																	v265 = v273
																	continue
																} else {
																	break
																}
																break
															}
															v278 = v271
														} else {
															v278 = v244
														}
														F__Z18buf_buddy_free_lowPvm(m, v239, v278)
														mBase = m.M
														v285 = m.ExcPending
														if v285 != 0 {
															return int32(0)
														} else {
															m.G0 = v12 + int32(144)
															return base.B2i32(v159 != int32(0))
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v95 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
							if v95 != int64(0) {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8894732), int32(8701809), int32(1074))
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v143 = l1
								for {
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
									if l0 != v149 {
										v143 = v149 + int32(8)
										continue
									} else {
										break
									}
									break
								}
								v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = v153
								v155 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v155
								v158 = l1 & int32(-64)
								v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
								if v159 == v155 {
									v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
									if v162 == int32(0) {
										F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8709771), int32(8701809), int32(1084))
										mBase = m.M
										v305 = m.ExcPending
										if v305 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v166 = base.AtomicLoad32_16u(m, l0, int32(178))
										if v166&int32(7) == int32(0) {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895065), int32(8701809), int32(1085))
											mBase = m.M
											v310 = m.ExcPending
											if v310 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v172 = int32(0)
											v173 = base.AtomicRmwSub32(m, v158, v172, int32(-2147483648))
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
											v178 = base.AtomicLoad32_16u(m, l0, int32(178))
											v180 = v178 & int32(7)
											if v180 != 0 {
												v183 = int32(512) << (uint(v180) % 32)
											} else {
												v183 = v172
											}
											if base.Ui32(int32(1025)) <= base.Ui32(v183) {
												v190 = v172
												v191 = int32(1024)
												for {
													v196 = int32(1)
													v197 = v190 + v196
													v199 = v191 << (uint(v196) % 32)
													if base.Ui32(v199) < base.Ui32(v183) {
														v190 = v197
														v191 = v199
														continue
													} else {
														break
													}
													break
												}
												v204 = v197
											} else {
												v204 = v172
											}
											F__Z18buf_buddy_free_lowPvm(m, v174, v204)
											mBase = m.M
											v211 = m.ExcPending
											if v211 != 0 {
												return int32(0)
											} else {
												F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m, l0+int32(32))
												mBase = m.M
												v213 = m.ExcPending
												if v213 != 0 {
													return int32(0)
												} else {
													if l0 == int32(0) {
													} else {
														v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v217 == int32(0) {
														} else {
															v221 = F_malloc_usable_size(m, l0)
															mBase = m.M
															v224 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v221))
														}
													}
													F_dlfree(m, l0)
													mBase = m.M
													m.G0 = v12 + int32(144)
													return base.B2i32(v159 != int32(0))
												}
											}
										}
									}
								} else {
									v226 = int32(-1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v226
									v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 34, 4))) = v226
									v231 = int32(2)
									atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4))), uint32(v231))
									if l2 == int32(0) {
										m.G0 = v12 + int32(144)
										return base.B2i32(v159 != int32(0))
									} else {
										v237 = int32(0)
										v238 = base.AtomicRmwSub32(m, v158, v237, int32(-2147483648))
										v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
										if v239 == v237 {
											m.G0 = v12 + int32(144)
											return base.B2i32(v159 != int32(0))
										} else {
											v242 = int32(178)
											v243 = base.AtomicLoad32_16u(m, l0, v242)
											v244 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 2))) = uint16(v244)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v244
											base.AtomicStore32_16(m, l0, v242, v244)
											v254 = v243 & int32(7)
											if v254 != 0 {
												v257 = int32(512) << (uint(v254) % 32)
											} else {
												v257 = v244
											}
											if base.Ui32(int32(1025)) <= base.Ui32(v257) {
												v264 = v244
												v265 = int32(1024)
												for {
													v270 = int32(1)
													v271 = v264 + v270
													v273 = v265 << (uint(v270) % 32)
													if base.Ui32(v273) < base.Ui32(v257) {
														v264 = v271
														v265 = v273
														continue
													} else {
														break
													}
													break
												}
												v278 = v271
											} else {
												v278 = v244
											}
											F__Z18buf_buddy_free_lowPvm(m, v239, v278)
											mBase = m.M
											v285 = m.ExcPending
											if v285 != 0 {
												return int32(0)
											} else {
												m.G0 = v12 + int32(144)
												return base.B2i32(v159 != int32(0))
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
func F__ZL27i_s_innodb_buffer_page_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v134 int64
	_ = v134
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int64
	_ = v200
	var v201 int64
	_ = v201
	var v203 int64
	_ = v203
	var v205 int64
	_ = v205
	var v208 int64
	_ = v208
	var v210 int64
	_ = v210
	var v212 int64
	_ = v212
	var v214 int64
	_ = v214
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v256 int64
	_ = v256
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int64
	_ = v268
	var v270 int64
	_ = v270
	var v272 int64
	_ = v272
	var v275 int64
	_ = v275
	var v277 int64
	_ = v277
	var v279 int64
	_ = v279
	var v281 int64
	_ = v281
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v356 int32
	_ = v356
	var v371 int32
	_ = v371
	var v380 int32
	_ = v380
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v420 int32
	_ = v420
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int64
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v448 int64
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int64
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int64
	_ = v496
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int64
	_ = v505
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int64
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v525 int64
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v534 int64
	_ = v534
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v622 int32
	_ = v622
	var v633 int64
	_ = v633
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v645 int64
	_ = v645
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v664 int64
	_ = v664
	var v666 int32
	_ = v666
	var v670 int32
	_ = v670
	var v676 int32
	_ = v676
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v749 int32
	_ = v749
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v808 int32
	_ = v808
	var v809 int64
	_ = v809
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v822 int64
	_ = v822
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v865 int64
	_ = v865
	var v868 int64
	_ = v868
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v875 int64
	_ = v875
	var v876 int64
	_ = v876
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v905 int32
	_ = v905
	var v925 int32
	_ = v925
	var v928 int32
	_ = v928
	v4 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(672)
	m.G0 = v20
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746558, 0, 1))))
	if v24 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v20 + int32(672)
	return v928
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v27
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682909), v20)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v38 = F_my_malloc(m, int32(560000), int32(16))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return int32(0)
L6:
	;
	v928 = v4
	goto L1
L7:
	;
	if v38 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v928 = int32(1)
	goto L1
L9:
	;
	goto L10
L10:
	;
	v59 = v4
	goto L11
L11:
	;
	base.MemoryFill(m, v38, int32(0), int32(560000))
	v66 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	v67 = int32(10000)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
	if base.Ui32(v67) <= base.Ui32(v69) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	F_my_free(m, v38)
	mBase = m.M
	v925 = m.ExcPending
	if v925 != 0 {
		goto L5
	} else {
		goto L225
	}
L13:
	;
	v72 = v67
	goto L15
L14:
	;
	v72 = v69
	goto L15
L15:
	;
	v73 = base.B2i32(base.Ui32(v59) < base.Ui32(v69))
	if v69 == int32(0) {
		v398 = v73
		v401 = v59
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v405 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	if v69 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L17:
	;
	if base.Ui32(v69) <= base.Ui32(v59) {
		v398 = v73
		v401 = v59
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v80 = v38
	v84 = int32(1)
	goto L20
L19:
	;
	v398 = base.B2i32(base.Ui32(v97) < base.Ui32(v69))
	v401 = v371 + v59 - int32(1)
	goto L16
L20:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742016, 0, 4)))
	v97 = v84 + v59
	v99 = v97 - int32(1)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101<<(uint(int32(2))%32)+int32(16876944))), 0, 4)))
	v107 = base.I32_div_u_s(v99, v106)
	v115 = v96 + (v99-v107*v106)*int32(224) + v107<<(uint(int32(21))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v99
	v118 = v80 + int32(20)
	v120 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v115, int32(180), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = v120
	if base.Ui32(v120) <= base.Ui32(int32(1073741823)) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8616798), int32(8703020), int32(3833))
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L5
	} else {
		goto L52
	}
L22:
	;
	goto L21
L23:
	;
	v371 = v84 + int32(1)
	if base.Ui32(v72) <= base.Ui32(v84) {
		goto L19
	} else {
		goto L50
	}
L24:
	;
	v125 = v80 + int32(24)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v126&int32(-993) | int32(832)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(8))), 0, 8))) = v134
	v138 = int32(16)
	v139 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v115, int32(16), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(40))), 0, 8))) = v139
	v144 = base.AtomicLoad32_16u(m, v115, int32(30))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v138)), 0, 4))) = v144
	v147 = v80 + int32(24)
	v149 = base.AtomicLoad32_16u(m, v115, int32(178))
	v152 = int32(2)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v162 = int32(base.Ui32(v149)>>(uint(int32(4))%32))&v152 | (v154&int32(-31) | v149<<(uint(v152)%32)&int32(28))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v162
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	if v164 <= int32(-1073741825) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(32))), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v162&int32(-961) | int32(832)
	goto L23
L28:
	;
	goto L29
L29:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 168, 4)))
	if v180 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v181 = int32(0)
	goto L32
L31:
	;
	v181 = int32(32)
	goto L32
L32:
	;
	v182 = v162&int32(-33) | v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v182
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 168, 4)))
	if v184 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 8)))
	v201 = int64(56)
	v203 = int64(65280)
	v205 = int64(40)
	v208 = int64(16711680)
	v210 = int64(24)
	v212 = int64(4278190080)
	v214 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(32))), 0, 8))) = v200<<(uint(v201)%64) | v200&v203<<(uint(v205)%64) | (v200&v208<<(uint(v210)%64) | v200&v212<<(uint(v214)%64)) | (int64(base.Ui64(v200)>>(uint(v214)%64))&v212 | int64(base.Ui64(v200)>>(uint(v210)%64))&v208 | (int64(base.Ui64(v200)>>(uint(v205)%64))&v203 | int64(base.Ui64(v200)>>(uint(v201)%64))))
	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 24, 2))))
	v238 = int32(8)
	v244 = (v237<<(uint(v238)%32) | int32(base.Ui32(v237)>>(uint(v238)%32))) & int32(65535)
	if base.B2i32(base.Ui32(int32(2)) <= base.Ui32(v244-int32(17854)))&base.B2i32(v244 != int32(18)) == int32(0) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v186 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v115, int32(216), 4)))))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v192 = v187&int32(-2) | base.B2i32(v186 != int32(0))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v192
	v196 = v192
	v197 = v184
	goto L33
L35:
	;
	goto L36
L36:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 172, 4)))
	v196 = v182
	v197 = v194
	goto L33
L37:
	;
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+int32(66))), 0, 8)))
	if v237 == int32(48709) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(int32(14)) <= base.Ui32(v244) {
		goto L46
	} else {
		goto L47
	}
L40:
	;
	v263 = int32(896)
	goto L42
L41:
	;
	v263 = int32(64)
	goto L42
L42:
	;
	v264 = v196&int32(-961) | v263
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v264
	v268 = int64(56)
	v270 = int64(65280)
	v272 = int64(40)
	v275 = int64(16711680)
	v277 = int64(24)
	v279 = int64(4278190080)
	v281 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(48))), 0, 8))) = v256<<(uint(v268)%64) | v256&v270<<(uint(v272)%64) | (v256&v275<<(uint(v277)%64) | v256&v279<<(uint(v281)%64)) | (int64(base.Ui64(v256)>>(uint(v281)%64))&v279 | int64(base.Ui64(v256)>>(uint(v277)%64))&v275 | (int64(base.Ui64(v256)>>(uint(v272)%64))&v270 | int64(base.Ui64(v256)>>(uint(v268)%64))))
	v308 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+int32(40))), 0, 2))))
	v309 = int32(8)
	v316 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 42, 1))))
	if int32(0) <= v316 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v319 = int32(-125)
	goto L45
L44:
	;
	v319 = int32(-120)
	goto L45
L45:
	;
	v323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+int32(46))), 0, 2))))
	v324 = int32(8)
	v329 = v308<<(uint(v309)%32) | int32(base.Ui32(v308)>>(uint(v309)%32)) + v319 - (v323<<(uint(v324)%32) | int32(base.Ui32(v323)>>(uint(v324)%32)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(28))), 0, 2))) = uint16(v329)
	v335 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+int32(54))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v264&int32(-16776193) | (v335<<(uint(v324)%32)|int32(base.Ui32(v335)>>(uint(v324)%32)))&int32(16383)<<(uint(int32(10))%32)
	goto L23
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v196&int32(-961) | int32(832)
	goto L23
L47:
	;
	goto L48
L48:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244<<(uint(int32(3))%32))), 16879252, 4)))
	if v356 != v244 {
		goto L22
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = v196&int32(-961) | v244<<(uint(int32(6))%32)
	goto L23
L50:
	;
	if base.Ui32(v97) < base.Ui32(v69) {
		v80 = v80 + int32(56)
		v84 = v371
		goto L20
	} else {
		goto L51
	}
L51:
	;
	goto L19
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L53:
	;
	if v398 != 0 {
		v59 = v401
		goto L11
	} else {
		goto L224
	}
L54:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(148))), 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 116, 4)))
	v420 = int32(0)
	goto L55
L55:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 72, 4)))
	v435 = m.T0[v434].(func(*base.Module, int32, int64, int32) int32)(m, v430, int64(0), int32(1))
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L5
	} else {
		goto L58
	}
L56:
	;
	F_my_free(m, v38)
	mBase = m.M
	v905 = m.ExcPending
	if v905 != 0 {
		goto L5
	} else {
		goto L223
	}
L57:
	;
	goto L56
L58:
	;
	if v435 != 0 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 4, 4)))
	v438 = v420 + v38
	v439 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4))))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 72, 4)))
	v443 = m.T0[v442].(func(*base.Module, int32, int64, int32) int32)(m, v437, v439, int32(1))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L5
	} else {
		goto L60
	}
L60:
	;
	if v443 != 0 {
		goto L57
	} else {
		goto L61
	}
L61:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 8, 4)))
	v448 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+int32(12))), 0, 4))))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 72, 4)))
	v452 = m.T0[v451].(func(*base.Module, int32, int64, int32) int32)(m, v445, v448, int32(1))
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L5
	} else {
		goto L62
	}
L62:
	;
	if v452 != 0 {
		goto L57
	} else {
		goto L63
	}
L63:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 12, 4)))
	v457 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+int32(8))), 0, 4))))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 72, 4)))
	v461 = m.T0[v460].(func(*base.Module, int32, int64, int32) int32)(m, v454, v457, int32(1))
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L5
	} else {
		goto L64
	}
L64:
	;
	if v461 != 0 {
		goto L57
	} else {
		goto L65
	}
L65:
	;
	v464 = v438 + int32(24)
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v465)>>(uint(int32(3))%32))&int32(120))), 16879248, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 16, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 8, 4)))
	if v472 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 1))))
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 102, 1))))
	v477 = v473 & (v474 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 1))) = uint8(v477)
	goto L68
L67:
	;
	goto L68
L68:
	;
	v479 = F_strlen(m, v470)
	mBase = m.M
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 48, 4)))
	v484 = m.T0[v483].(func(*base.Module, int32, int32, int32, int32) int32)(m, v471, v470, v479, v481)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L5
	} else {
		goto L69
	}
L69:
	;
	if v484 != 0 {
		goto L57
	} else {
		goto L70
	}
L70:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 20, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 72, 4)))
	v491 = m.T0[v490].(func(*base.Module, int32, int64, int32) int32)(m, v486, int64(0), int32(1))
	mBase = m.M
	v492 = m.ExcPending
	if v492 != 0 {
		goto L5
	} else {
		goto L71
	}
L71:
	;
	if v491 != 0 {
		goto L57
	} else {
		goto L72
	}
L72:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 24, 4)))
	v495 = v438 + int32(20)
	v496 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4))))
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 72, 4)))
	v502 = m.T0[v501].(func(*base.Module, int32, int64, int32) int32)(m, v493, v496&int64(536870911), int32(1))
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L5
	} else {
		goto L73
	}
L73:
	;
	if v502 != 0 {
		goto L57
	} else {
		goto L74
	}
L74:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 28, 4)))
	v505 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4))))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 72, 4)))
	v511 = m.T0[v510].(func(*base.Module, int32, int64, int32) int32)(m, v504, v505&int64(1), int32(1))
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L5
	} else {
		goto L75
	}
L75:
	;
	if v511 != 0 {
		goto L57
	} else {
		goto L76
	}
L76:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 32, 4)))
	v516 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+int32(32))), 0, 8)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 72, 4)))
	v520 = m.T0[v519].(func(*base.Module, int32, int64, int32) int32)(m, v513, v516, int32(1))
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L5
	} else {
		goto L77
	}
L77:
	;
	if v520 != 0 {
		goto L57
	} else {
		goto L78
	}
L78:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 36, 4)))
	v525 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+int32(40))), 0, 8)))
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 72, 4)))
	v529 = m.T0[v528].(func(*base.Module, int32, int64, int32) int32)(m, v522, v525, int32(1))
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L5
	} else {
		goto L79
	}
L79:
	;
	if v529 != 0 {
		goto L57
	} else {
		goto L80
	}
L80:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 40, 4)))
	v534 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+int32(16))), 0, 4))))
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 72, 4)))
	v538 = m.T0[v537].(func(*base.Module, int32, int64, int32) int32)(m, v531, v534, int32(1))
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L5
	} else {
		goto L81
	}
L81:
	;
	if v538 != 0 {
		goto L57
	} else {
		goto L82
	}
L82:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 44, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 8, 4)))
	if v541 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 1))))
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 102, 1))))
	v544 = v542 | v543
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 1))) = uint8(v544)
	goto L85
L84:
	;
	goto L85
L85:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 48, 4)))
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 8, 4)))
	if v547 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v548 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 1))))
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 102, 1))))
	v550 = v548 | v549
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 1))) = uint8(v550)
	goto L88
L87:
	;
	goto L88
L88:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4)))
	if v552&int32(960) != int32(64) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 52, 4)))
	v809 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4))))
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 0, 4)))
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 72, 4)))
	v817 = m.T0[v816].(func(*base.Module, int32, int64, int32) int32)(m, v808, int64(base.Ui64(v809)>>(uint(int64(10))%64))&int64(16383), int32(1))
	mBase = m.M
	v818 = m.ExcPending
	if v818 != 0 {
		goto L5
	} else {
		goto L194
	}
L90:
	;
	goto L91
L91:
	;
	v557 = int32(18741824)
	v560 = F___pthread_rwlock_tryrdlock(m, v557)
	mBase = m.M
	if v560 != int32(10) {
		goto L95
	} else {
		goto L96
	}
L92:
	;
	v633 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+int32(48))), 0, 8)))
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741904, 0, 4)))
	if v637 != 0 {
		goto L123
	} else {
		goto L124
	}
L94:
	;
	goto L92
L95:
	;
	goto L94
L96:
	;
	v565 = int32(-100)
	goto L97
L97:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v567 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v580 = F___pthread_rwlock_tryrdlock(m, v557)
	mBase = m.M
	if v580 != int32(10) {
		goto L95
	} else {
		goto L105
	}
L99:
	;
	goto L98
L100:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v570 != 0 {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v571 = base.AtomicFence(m)
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v572 == int32(0) {
		goto L99
	} else {
		goto L102
	}
L102:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v575 != 0 {
		goto L99
	} else {
		goto L103
	}
L103:
	;
	v576 = base.AtomicFence(m)
	v578 = v565 + int32(2)
	if v578 != 0 {
		v565 = v578
		goto L97
	} else {
		goto L104
	}
L104:
	;
	goto L99
L105:
	;
	goto L106
L106:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v587 = int32(2147483647)
	if v586&v587 != v587 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	goto L95
L108:
	;
	v622 = F___pthread_rwlock_tryrdlock(m, v557)
	mBase = m.M
	if v622 == int32(10) {
		goto L106
	} else {
		goto L118
	}
L109:
	;
	goto L110
L110:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v598 = base.AtomicRmwCmpxchg32(m, v557, int32(4), v594, v594+int32(1))
	if v594 != v598 {
		goto L110
	} else {
		goto L112
	}
L111:
	;
	v600 = int32(-1)
	v602 = base.AtomicRmwCmpxchg32(m, v557, int32(0), v586, v600)
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 8, 4)))
	v605 = F___timedwait(m, v557, v600)
	mBase = m.M
	goto L113
L112:
	;
	goto L111
L113:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v613 = base.AtomicRmwCmpxchg32(m, v557, int32(4), v609, v609-int32(1))
	if v609 != v613 {
		goto L113
	} else {
		goto L115
	}
L114:
	;
	if v605 == int32(0) {
		goto L108
	} else {
		goto L116
	}
L115:
	;
	goto L114
L116:
	;
	if v605 != int32(27) {
		goto L95
	} else {
		goto L117
	}
L117:
	;
	goto L108
L118:
	;
	goto L107
L119:
	;
	if v712 != 0 {
		goto L57
	} else {
		goto L188
	}
L120:
	;
	goto L172
L121:
	;
	if v676 != 0 {
		goto L149
	} else {
		goto L150
	}
L122:
	;
	goto L121
L123:
	;
	v640 = v637
	goto L126
L124:
	;
	goto L125
L125:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741920, 0, 4)))
	if v656 != 0 {
		goto L136
	} else {
		goto L137
	}
L126:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 92, 4)))
	if v641 != 0 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	goto L125
L128:
	;
	v643 = v641
	goto L131
L129:
	;
	goto L130
L130:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 156, 4)))
	if v651 != 0 {
		v640 = v651
		goto L126
	} else {
		goto L135
	}
L131:
	;
	v645 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 8)))
	if v633 == v645 {
		v676 = v643
		goto L122
	} else {
		goto L133
	}
L132:
	;
	goto L130
L133:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 60, 4)))
	if v647 != 0 {
		v643 = v647
		goto L131
	} else {
		goto L134
	}
L134:
	;
	goto L132
L135:
	;
	goto L127
L136:
	;
	v659 = v656
	goto L139
L137:
	;
	goto L138
L138:
	;
	v676 = int32(0)
	goto L122
L139:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 92, 4)))
	if v660 != 0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	goto L138
L141:
	;
	v662 = v660
	goto L144
L142:
	;
	goto L143
L143:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 156, 4)))
	if v670 != 0 {
		v659 = v670
		goto L139
	} else {
		goto L148
	}
L144:
	;
	v664 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 8)))
	if v633 == v664 {
		v676 = v662
		goto L122
	} else {
		goto L146
	}
L145:
	;
	goto L143
L146:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 60, 4)))
	if v666 != 0 {
		v662 = v666
		goto L144
	} else {
		goto L147
	}
L147:
	;
	goto L145
L148:
	;
	goto L140
L149:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 16, 4)))
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 12, 4)))
	v683 = F_strlen(m, v682)
	mBase = m.M
	v684 = F__Z21innobase_convert_namePcmPKcmP3THD(m, v20+int32(16), int32(655), v682, v683, l0)
	mBase = m.M
	v685 = m.ExcPending
	if v685 != 0 {
		goto L5
	} else {
		goto L152
	}
L150:
	;
	v712 = int32(0)
	goto L151
L151:
	;
	goto L156
L152:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 44, 4)))
	v688 = v20 + int32(16)
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 0, 4)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 48, 4)))
	v696 = m.T0[v695].(func(*base.Module, int32, int32, int32, int32) int32)(m, v686, v688, v684-v688, v693)
	mBase = m.M
	v697 = m.ExcPending
	if v697 != 0 {
		goto L5
	} else {
		goto L153
	}
L153:
	;
	if v696 != 0 {
		goto L120
	} else {
		goto L154
	}
L154:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 48, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 12, 4)))
	v700 = F_strlen(m, v699)
	mBase = m.M
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 4)))
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 48, 4)))
	v705 = m.T0[v704].(func(*base.Module, int32, int32, int32, int32) int32)(m, v698, v699, v700, v702)
	mBase = m.M
	v706 = m.ExcPending
	if v706 != 0 {
		goto L5
	} else {
		goto L155
	}
L155:
	;
	v712 = base.B2i32(v705 != int32(0))
	goto L151
L156:
	;
	v713 = int32(18741824)
	goto L160
L159:
	;
	goto L119
L160:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v725 = int32(1)
	v729 = v724 & int32(2147483647)
	if v729 != v725 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	if v736 != 0 {
		goto L169
	} else {
		goto L170
	}
L162:
	;
	v732 = v724 - v725
	goto L164
L163:
	;
	v732 = int32(0)
	goto L164
L164:
	;
	if v729 != int32(2147483647) {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v736 = v732
	goto L167
L166:
	;
	v736 = int32(0)
	goto L167
L167:
	;
	v738 = base.AtomicRmwCmpxchg32(m, v713, int32(0), v724, v736)
	if v738 != v724 {
		goto L160
	} else {
		goto L168
	}
L168:
	;
	goto L161
L169:
	;
	goto L159
L170:
	;
	v740 = int32(0)
	if base.B2i32(v723 == v740)&base.B2i32(v740 <= v724) != 0 {
		goto L169
	} else {
		goto L171
	}
L171:
	;
	F___wasilibc_futex_wake_wasix(m, v713, v729)
	mBase = m.M
	goto L169
L172:
	;
	v749 = int32(18741824)
	goto L176
L175:
	;
	goto L57
L176:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v761 = int32(1)
	v765 = v760 & int32(2147483647)
	if v765 != v761 {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	if v772 != 0 {
		goto L185
	} else {
		goto L186
	}
L178:
	;
	v768 = v760 - v761
	goto L180
L179:
	;
	v768 = int32(0)
	goto L180
L180:
	;
	if v765 != int32(2147483647) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v772 = v768
	goto L183
L182:
	;
	v772 = int32(0)
	goto L183
L183:
	;
	v774 = base.AtomicRmwCmpxchg32(m, v749, int32(0), v760, v772)
	if v774 != v760 {
		goto L176
	} else {
		goto L184
	}
L184:
	;
	goto L177
L185:
	;
	goto L175
L186:
	;
	v776 = int32(0)
	if base.B2i32(v759 == v776)&base.B2i32(v776 <= v760) != 0 {
		goto L185
	} else {
		goto L187
	}
L187:
	;
	F___wasilibc_futex_wake_wasix(m, v749, v765)
	mBase = m.M
	goto L185
L188:
	;
	if v676 == int32(0) {
		goto L89
	} else {
		goto L189
	}
L189:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 44, 4)))
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 8, 4)))
	if v788 != 0 {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v789 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 0, 1))))
	v790 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 102, 1))))
	v793 = v789 & (v790 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 0, 1))) = uint8(v793)
	goto L192
L191:
	;
	goto L192
L192:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 48, 4)))
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 8, 4)))
	if v796 == int32(0) {
		goto L89
	} else {
		goto L193
	}
L193:
	;
	v799 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 1))))
	v800 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 102, 1))))
	v803 = v799 & (v800 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 1))) = uint8(v803)
	goto L89
L194:
	;
	if v817 != 0 {
		goto L57
	} else {
		goto L195
	}
L195:
	;
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 56, 4)))
	v822 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+int32(28))), 0, 2))))
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 4)))
	v825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 72, 4)))
	v826 = m.T0[v825].(func(*base.Module, int32, int64, int32) int32)(m, v819, v822, int32(1))
	mBase = m.M
	v827 = m.ExcPending
	if v827 != 0 {
		goto L5
	} else {
		goto L196
	}
L196:
	;
	if v826 != 0 {
		goto L57
	} else {
		goto L197
	}
L197:
	;
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 60, 4)))
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4)))
	v834 = int32(base.Ui32(v830)>>(uint(int32(2))%32)) & int32(7)
	if v834 != 0 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v837 = int32(512) << (uint(v834) % 32)
	goto L200
L199:
	;
	v837 = int32(0)
	goto L200
L200:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 0, 4)))
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 72, 4)))
	v842 = m.T0[v841].(func(*base.Module, int32, int64, int32) int32)(m, v828, base.I64_extend_i32_u(v837), int32(1))
	mBase = m.M
	v843 = m.ExcPending
	if v843 != 0 {
		goto L5
	} else {
		goto L201
	}
L201:
	;
	if v842 != 0 {
		goto L57
	} else {
		goto L202
	}
L202:
	;
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 64, 4)))
	v845 = int32(3)
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	if base.Ui32(v845) <= base.Ui32(v846) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v849 = v845
	goto L205
L204:
	;
	v849 = v846
	goto L205
L205:
	;
	v850 = int32(1)
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 0, 4)))
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 72, 4)))
	v856 = m.T0[v855].(func(*base.Module, int32, int64, int32) int32)(m, v844, base.I64_extend_i32_u(v849+v850), v850)
	mBase = m.M
	v857 = m.ExcPending
	if v857 != 0 {
		goto L5
	} else {
		goto L206
	}
L206:
	;
	if v856 != 0 {
		goto L57
	} else {
		goto L207
	}
L207:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 68, 4)))
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	if v862 < int32(-1610612736) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v865 = int64(2)
	goto L210
L209:
	;
	v865 = int64(3)
	goto L210
L210:
	;
	if int32(0) <= v862 {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v868 = int64(1)
	goto L213
L212:
	;
	v868 = v865
	goto L213
L213:
	;
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 0, 4)))
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 72, 4)))
	v872 = m.T0[v871].(func(*base.Module, int32, int64, int32) int32)(m, v858, v868, int32(1))
	mBase = m.M
	v873 = m.ExcPending
	if v873 != 0 {
		goto L5
	} else {
		goto L214
	}
L214:
	;
	if v872 != 0 {
		goto L57
	} else {
		goto L215
	}
L215:
	;
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 72, 4)))
	v875 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4))))
	v876 = int64(1)
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874)), 0, 4)))
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 72, 4)))
	v883 = m.T0[v882].(func(*base.Module, int32, int64, int32) int32)(m, v874, int64(base.Ui64(v875)>>(uint(v876)%64))&v876, int32(1))
	mBase = m.M
	v884 = m.ExcPending
	if v884 != 0 {
		goto L5
	} else {
		goto L216
	}
L216:
	;
	if v883 != 0 {
		goto L57
	} else {
		goto L217
	}
L217:
	;
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 76, 4)))
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 0, 4)))
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 72, 4)))
	v890 = m.T0[v889].(func(*base.Module, int32, int64, int32) int32)(m, v885, int64(0), int32(1))
	mBase = m.M
	v891 = m.ExcPending
	if v891 != 0 {
		goto L5
	} else {
		goto L218
	}
L218:
	;
	if v890 != 0 {
		goto L57
	} else {
		goto L219
	}
L219:
	;
	v892 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v408)
	mBase = m.M
	v893 = m.ExcPending
	if v893 != 0 {
		goto L5
	} else {
		goto L220
	}
L220:
	;
	if v892 != 0 {
		goto L57
	} else {
		goto L221
	}
L221:
	;
	v895 = v420 + int32(56)
	if v895 != v72*int32(56) {
		v420 = v895
		goto L55
	} else {
		goto L222
	}
L222:
	;
	goto L53
L223:
	;
	v928 = int32(1)
	goto L1
L224:
	;
	goto L12
L225:
	;
	v928 = int32(0)
	goto L1
}
func F__ZL27innobase_fts_retrieve_docidP14st_ft_info_ext(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v15 int64
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 1))))
	if v4&int32(8) != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(16))), 0, 8)))
		return v11
	} else {
		v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(88))), 0, 8)))
		return v15
	}
}
func F__ZL27recalculate_thread_id_rangePyS_(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v133 int64
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int64
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int64
	_ = v241
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int64
	_ = v256
	var v257 int64
	_ = v257
	var v264 int64
	_ = v264
	var v265 int64
	_ = v265
	var v270 int64
	_ = v270
	var v272 int64
	_ = v272
	var v273 int64
	_ = v273
	var v275 int32
	_ = v275
	var v276 int64
	_ = v276
	var v277 int64
	_ = v277
	var v282 int64
	_ = v282
	var v284 int64
	_ = v284
	var v285 int64
	_ = v285
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v297 int64
	_ = v297
	var v298 int64
	_ = v298
	var v307 int32
	_ = v307
	var v308 int64
	_ = v308
	var v309 int64
	_ = v309
	var v314 int64
	_ = v314
	var v320 int64
	_ = v320
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v358 int32
	_ = v358
	var v359 int64
	_ = v359
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v372 int64
	_ = v372
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v385 int64
	_ = v385
	var v391 int32
	_ = v391
	v5 = int64(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	goto L4
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	F_abort(m)
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L111
	} else {
		goto L116
	}
L3:
	;
	if v117 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L4:
	;
	v18 = F__Znwm(m, int32(8))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		v348 = int32(0)
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v358 = int32(m.ExcTag)
	v359 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	if v348 != 0 {
		goto L104
	} else {
		goto L105
	}
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = int64(0)
	v23 = F__Znwm(m, int32(16))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		v348 = v18
		goto L6
	} else {
		goto L8
	}
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8))) = int64(4294967295)
	if v18 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v42 = v23 + int32(16)
	v43 = int32(27402808)
	v46 = F___pthread_rwlock_tryrdlock(m, v43)
	mBase = m.M
	if v46 != int32(10) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	F_dlfree(m, v18)
	mBase = m.M
	goto L9
L11:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v32 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v36 = F_malloc_usable_size(m, v18)
	mBase = m.M
	v39 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v36))
	goto L10
L13:
	;
	v115 = v42
	v116 = int32(27402792)
	v117 = v23
	v118 = v42
	goto L38
L14:
	;
	goto L13
L15:
	;
	v51 = int32(-100)
	goto L16
L16:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	if v53 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v66 = F___pthread_rwlock_tryrdlock(m, v43)
	mBase = m.M
	if v66 != int32(10) {
		goto L14
	} else {
		goto L24
	}
L18:
	;
	goto L17
L19:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	if v56 != 0 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v57 = base.AtomicFence(m)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	if v58 == int32(0) {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	if v61 != 0 {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	v62 = base.AtomicFence(m)
	v64 = v51 + int32(2)
	if v64 != 0 {
		v51 = v64
		goto L16
	} else {
		goto L23
	}
L23:
	;
	goto L18
L24:
	;
	goto L25
L25:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	v73 = int32(2147483647)
	if v72&v73 != v73 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L14
L27:
	;
	v108 = F___pthread_rwlock_tryrdlock(m, v43)
	mBase = m.M
	if v108 == int32(10) {
		goto L25
	} else {
		goto L37
	}
L28:
	;
	goto L29
L29:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v84 = base.AtomicRmwCmpxchg32(m, v43, int32(4), v80, v80+int32(1))
	if v80 != v84 {
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v86 = int32(-1)
	v88 = base.AtomicRmwCmpxchg32(m, v43, int32(0), v72, v86)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 8, 4)))
	v91 = F___timedwait(m, v43, v86)
	mBase = m.M
	goto L32
L31:
	;
	goto L30
L32:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v99 = base.AtomicRmwCmpxchg32(m, v43, int32(4), v95, v95-int32(1))
	if v95 != v99 {
		goto L32
	} else {
		goto L34
	}
L33:
	;
	if v91 == int32(0) {
		goto L27
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	if v91 != int32(27) {
		goto L14
	} else {
		goto L36
	}
L36:
	;
	goto L27
L37:
	;
	goto L26
L38:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	if v127 == int32(27402796) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v191 = int32(27402808)
	goto L70
L40:
	;
	goto L39
L41:
	;
	if v127 == int32(0) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	if base.Ui32(v115) < base.Ui32(v118) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v187 = int32(8)
	v115 = v181 + v187
	v116 = v127 + v187
	v117 = v182
	v118 = v183
	goto L38
L44:
	;
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8))) = v133
	v181 = v115
	v182 = v117
	v183 = v118
	goto L43
L45:
	;
	goto L46
L46:
	;
	v135 = v115 - v117
	v137 = v135 >> (uint(int32(3)) % 32)
	v139 = v137 + int32(1)
	if base.Ui32(int32(536870912)) <= base.Ui32(v139) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		v348 = v117
		goto L6
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v145 = v118 - v117
	v147 = v145 >> (uint(int32(2)) % 32)
	if base.Ui32(v139) < base.Ui32(v147) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L1
L51:
	;
	v149 = v147
	goto L53
L52:
	;
	v149 = v139
	goto L53
L53:
	;
	if base.Ui32(int32(2147483640)) <= base.Ui32(v145) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v152 = int32(536870911)
	goto L56
L55:
	;
	v152 = v149
	goto L56
L56:
	;
	if base.Ui32(int32(536870912)) <= base.Ui32(v152) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		v348 = v117
		goto L6
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v158 = v152 << (uint(int32(3)) % 32)
	v159 = F__Znwm(m, v158)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		v348 = v117
		goto L6
	} else {
		goto L61
	}
L60:
	;
	goto L1
L61:
	;
	v161 = v159 + v135
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 8))) = v162
	v166 = v161 - v137<<(uint(int32(3))%32)
	if v135 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	base.MemoryCopy(m, v166, v117, v135)
	goto L64
L63:
	;
	goto L64
L64:
	;
	if v117 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v181 = v161
	v182 = v166
	v183 = v159 + v158
	goto L43
L66:
	;
	F_dlfree(m, v117)
	mBase = m.M
	goto L65
L67:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v171 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v175 = F_malloc_usable_size(m, v117)
	mBase = m.M
	v178 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v175))
	goto L66
L69:
	;
	v231 = int32(1)
	F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m, v117, v115, int32(62)-base.I32_clz((v115-v117)>>(uint(int32(3))%32))<<(uint(v231)%32), v231)
	mBase = m.M
	goto L82
L70:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	v203 = int32(1)
	v207 = v202 & int32(2147483647)
	if v207 != v203 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	if v214 != 0 {
		goto L79
	} else {
		goto L80
	}
L72:
	;
	v210 = v202 - v203
	goto L74
L73:
	;
	v210 = int32(0)
	goto L74
L74:
	;
	if v207 != int32(2147483647) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v214 = v210
	goto L77
L76:
	;
	v214 = int32(0)
	goto L77
L77:
	;
	v216 = base.AtomicRmwCmpxchg32(m, v191, int32(0), v202, v214)
	if v216 != v202 {
		goto L70
	} else {
		goto L78
	}
L78:
	;
	goto L71
L79:
	;
	goto L69
L80:
	;
	v218 = int32(0)
	if base.B2i32(v201 == v218)&base.B2i32(v218 <= v202) != 0 {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	F___wasilibc_futex_wake_wasix(m, v191, v207)
	mBase = m.M
	goto L79
L82:
	;
	v236 = v115 - v117
	v240 = v236>>(uint(int32(3))%32) - int32(1)
	if v240 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 8)))
	if v236 == int32(16) {
		goto L88
	} else {
		goto L89
	}
L84:
	;
	goto L85
L85:
	;
	F__Z15sql_print_errorPKcz(m, int32(8853762), int32(0))
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		v348 = v117
		goto L6
	} else {
		goto L103
	}
L86:
	;
	if base.Ui64(int64(2)) <= base.Ui64(v320) {
		goto L3
	} else {
		goto L102
	}
L87:
	;
	v307 = v117 + v294<<(uint(int32(3))%32)
	v308 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 8, 8)))
	v309 = v308 - v298
	if base.Ui64(v309) <= base.Ui64(v297) {
		v320 = v297
		goto L86
	} else {
		goto L101
	}
L88:
	;
	v294 = int32(0)
	v297 = v5
	v298 = v241
	goto L87
L89:
	;
	goto L90
L90:
	;
	v252 = v117 + int32(8)
	v253 = int32(0)
	v256 = v5
	v257 = v241
	goto L91
L91:
	;
	v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 8)))
	v265 = v264 - v257
	if base.Ui64(v256) < base.Ui64(v265) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	if v240&int32(1) == int32(0) {
		v320 = v284
		goto L86
	} else {
		goto L100
	}
L93:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27398360, 0, 8))) = v257
	v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18550264, 0, 8))) = v270
	v272 = v265
	v273 = v270
	goto L95
L94:
	;
	v272 = v256
	v273 = v264
	goto L95
L95:
	;
	v275 = v252 + int32(8)
	v276 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 8)))
	v277 = v276 - v273
	if base.Ui64(v272) < base.Ui64(v277) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27398360, 0, 8))) = v273
	v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18550264, 0, 8))) = v282
	v284 = v277
	v285 = v282
	goto L98
L97:
	;
	v284 = v272
	v285 = v276
	goto L98
L98:
	;
	v289 = v253 + int32(2)
	if v240&int32(-2) != v289 {
		v252 = v252 + int32(16)
		v253 = v289
		v256 = v284
		v257 = v285
		goto L91
	} else {
		goto L99
	}
L99:
	;
	goto L92
L100:
	;
	v294 = v289
	v297 = v284
	v298 = v285
	goto L87
L101:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27398360, 0, 8))) = v298
	v314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18550264, 0, 8))) = v314
	v320 = v309
	goto L86
L102:
	;
	goto L85
L103:
	;
	goto L2
L104:
	;
	if v348 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L105:
	;
	goto L106
L106:
	;
	{
		m.ExcTag = uint32(v358)
		m.ExcVals[0] = uint64(v359)
		m.ExcPending = 1
	}
	goto L111
L107:
	;
	goto L106
L108:
	;
	F_dlfree(m, v348)
	mBase = m.M
	goto L107
L109:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v365 == int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v369 = F_malloc_usable_size(m, v348)
	mBase = m.M
	v372 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v369))
	goto L108
L111:
	;
	return
L112:
	;
	m.G0 = v15 + int32(16)
	return
L113:
	;
	F_dlfree(m, v117)
	mBase = m.M
	goto L112
L114:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v378 == int32(0) {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v382 = F_malloc_usable_size(m, v117)
	mBase = m.M
	v385 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v382))
	goto L113
L116:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL27srv_undo_tablespaces_reinitv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v103 int64
	_ = v103
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v136 int64
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int64
	_ = v173
	var v175 int32
	_ = v175
	var v176, v176__h uint64
	_, _ = v176, v176__h
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v277 int64
	_ = v277
	var v280 int64
	_ = v280
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v319 int32
	_ = v319
	var v323 int64
	_ = v323
	var v324 int32
	_ = v324
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v351 int32
	_ = v351
	var v356 int64
	_ = v356
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v391 int64
	_ = v391
	var v394 int64
	_ = v394
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v433 int32
	_ = v433
	var v437 int64
	_ = v437
	var v438 int32
	_ = v438
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v465 int32
	_ = v465
	var v470 int64
	_ = v470
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v511 int32
	_ = v511
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v527 int64
	_ = v527
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v549 int32
	_ = v549
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v579 int64
	_ = v579
	var v580 int64
	_ = v580
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v623 int32
	_ = v623
	var v639 int32
	_ = v639
	var v654 int32
	_ = v654
	var v657 int64
	_ = v657
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v728 int32
	_ = v728
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v773 int32
	_ = v773
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v806 int32
	_ = v806
	var v819 int32
	_ = v819
	var v820 int64
	_ = v820
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	v13 = m.G0
	v15 = v13 - int32(736)
	m.G0 = v15
	goto L2
L1:
	;
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	F__ZN5mtr_tD2Ev(m, v18)
	mBase = m.M
	v849 = m.ExcPending
	if v849 != 0 {
		goto L160
	} else {
		goto L164
	}
L2:
	;
	goto L5
L3:
	;
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v828 != 0 {
		goto L1
	} else {
		goto L162
	}
L4:
	;
	v819 = int32(m.ExcTag)
	v820 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN5mtr_tD2Ev(m, v18)
	mBase = m.M
	v826 = m.ExcPending
	if v826 != 0 {
		goto L160
	} else {
		goto L161
	}
L5:
	;
	v18 = v15 + int32(16)
	v19 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 688, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 160, 4))) = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v15 + int32(48)
	v34 = v15 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 176, 4))) = v34
	v37 = v15 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 168, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 164, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 172, 4))) = v34
	goto L8
L6:
	;
	v41 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 688, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 160, 4))) = v41
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 2))) = uint16(v41)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 712, 4))) = v41
	v58 = v15 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 176, 4))) = v58
	v61 = v15 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 168, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 164, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 172, 4))) = v58
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))))
	v67 = v65 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))) = uint8(v67)
	goto L9
L8:
	;
	goto L6
L9:
	;
	v75 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, int64(7), int32(2), int32(0), int32(10), v18, v15+int32(12))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L4
	} else {
		goto L11
	}
L10:
	;
	F__ZN5mtr_t6commitEv(m, v18)
	mBase = m.M
	v806 = m.ExcPending
	if v806 != 0 {
		goto L4
	} else {
		goto L159
	}
L11:
	;
	if v75 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 168, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 62, 4)))
	v86 = int32(8)
	v90 = int32(base.Ui32((v80^base.I32_rotr(v80, int32(16)))&int32(-16711936))>>(uint(v86)%32)) ^ base.I32_rotr(v80, v86)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621208, 0, 4)))
	if base.Ui32(int32(-15)) <= base.Ui32(v90+v92) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(11)
	F__Z15sql_print_errorPKcz(m, int32(8668005), int32(0))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L4
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v103 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18656612, 0, 4))))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18656576, 0, 4)))
	v106 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 32, 4))))
	v115 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v103|v106<<(uint(int64(32))%64), int32(2), int32(0), int32(10), v18, v15+int32(12))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L4
	} else {
		goto L17
	}
L16:
	;
	goto L10
L17:
	;
	if v115 == int32(0) {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 168, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 38, 4)))
	if v120 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	F__Z23trx_rseg_format_upgradeP11buf_block_tP5mtr_t(m, v115, v18)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L4
	} else {
		goto L22
	}
L20:
	;
	v124 = v119
	goto L21
L21:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v136 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639744), int32(0), 8)))))
	F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m, v18, v115, v124+int32(base.Ui32(v126)>>(uint(int32(2))%32))&int32(1073741820)+int32(72), v136-int64(1))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L4
	} else {
		goto L23
	}
L22:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 168, 4)))
	v124 = v123
	goto L21
L23:
	;
	v141 = m.G0
	v143 = v141 - int32(48)
	m.G0 = v143
	v145 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 44, 4))) = v145
	v153 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, int64(5), int32(2), v145, int32(10), v18, v143+int32(44))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L4
	} else {
		goto L25
	}
L24:
	;
	m.G0 = v143 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v549
	if v549 != 0 {
		goto L10
	} else {
		goto L111
	}
L25:
	;
	if v153 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 44, 4)))
	v549 = v157
	goto L24
L27:
	;
	goto L28
L28:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 46, 4)))
	if v160 != 0 {
		v549 = int32(37)
		goto L24
	} else {
		goto L29
	}
L29:
	;
	v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 54, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 40, 2))) = uint16(v161)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 50, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 36, 4))) = v163
	v165 = int32(27621280)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v167 = v159 + v166
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167-int32(190))), 0, 4)))
	v172 = v167 - int32(200)
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 14, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 14, 8))) = v173
	v175 = int32(0)
	base.Simd_p_fx0(m, v172, v143)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v183 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	F__ZN5mtr_t4initEP11buf_block_t(m, v18, v153)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L4
	} else {
		goto L43
	}
L31:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	base.MemoryFill(m, v184, int32(0), v183)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 8)))
	v189 = base.I32_wrap_i64(v188)
	v190 = int32(16)
	v193 = int32(-16711936)
	v195 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4))) = int32(base.Ui32((v189^base.I32_rotr(v189, v190))&v193)>>(uint(v195)%32)) ^ base.I32_rotr(v189, v195)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 8))) = int64(-1)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	v207 = base.I32_wrap_i64(int64(base.Ui64(v188) >> (uint(int64(32)) % 64)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 34, 4))) = int32(base.Ui32((v207^base.I32_rotr(v207, v190))&v193)>>(uint(v195)%32)) ^ base.I32_rotr(v207, v195)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 172, 4)))
	if v219 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v222 = base.AtomicLoad32_16u(m, v153, int32(178))
	v224 = v222 & int32(7)
	if v224 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	goto L30
L37:
	;
	v227 = int32(512) << (uint(v224) % 32)
	goto L39
L38:
	;
	v227 = int32(0)
	goto L39
L39:
	;
	if v227 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	base.MemoryFill(m, v219, int32(0), v227)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 172, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4))) = v232
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 172, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 8, 8))) = int64(-1)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 172, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 34, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 34, 4))) = v239
	goto L36
L43:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m, v18, v153, v244+int32(24), int32(7))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L4
	} else {
		goto L44
	}
L44:
	;
	v250 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 40, 2))))
	if v250 == int32(12336) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, v18, v153, v253+int32(50), v143+int32(36), int32(6))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L4
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	v265 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v18, v153, v261+int32(60), int32(6))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L4
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	base.MemoryFill(m, v267-int32(-64), int32(255), int32(2032))
	v277 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v277) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))))
	if v351&int32(1) == int32(0) {
		goto L68
	} else {
		goto L69
	}
L51:
	;
	v280 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v153, int32(16), 8))), uint64(v280))
	goto L50
L52:
	;
	goto L53
L53:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))))
	v285 = v283 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))) = uint8(v285)
	if v283&int32(3) == int32(1) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	goto L50
L55:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	if v291 == int32(0) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v299 = v296
	v300 = v291 << (uint(int32(3)) % 32)
	goto L57
L57:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	if v303 != v153 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L54
L59:
	;
	v335 = int32(8)
	v338 = v300 - v335
	if v338 != 0 {
		v299 = v299 + v335
		v300 = v338
		goto L57
	} else {
		goto L67
	}
L60:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(4))), 0, 4)))
	if v307&int32(6) == int32(0) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	if v307&int32(16) != 0 {
		goto L54
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+int32(4))), 0, 4))) = v307 | int32(16)
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))))
	if v319&int32(8) != 0 {
		goto L54
	} else {
		goto L63
	}
L63:
	;
	v323 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v153, int32(16), 8)))))
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))))
	if base.Ui64(v323) < base.Ui64(int64(2)) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v331 = int32(8)
	goto L66
L65:
	;
	v331 = int32(0)
	goto L66
L66:
	;
	v332 = v324&int32(247) | v331
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))) = uint8(v332)
	goto L50
L67:
	;
	goto L58
L68:
	;
	v356 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 8)))
	v359 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, v18, v356, v153, int32(3), int32(64))
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L4
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	if v170 == int32(1606287135) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v361 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 2, 1))) = uint8(v361)
	v363 = int32(28807)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 2))) = uint16(v363)
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 516, 4))) = v359 - v365 - int32(5)
	v370 = int32(2096)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 2))) = uint16(v370)
	goto L70
L72:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, v18, v153, v376+v378-int32(200), v143, int32(22))
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L4
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v549 = int32(0)
	goto L24
L75:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v391 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v391) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))))
	if v465&int32(1) == int32(0) {
		goto L94
	} else {
		goto L95
	}
L77:
	;
	v394 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v153, int32(16), 8))), uint64(v394))
	goto L76
L78:
	;
	goto L79
L79:
	;
	v397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))))
	v399 = v397 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))) = uint8(v399)
	if v397&int32(3) == int32(1) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	goto L76
L81:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	if v405 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v413 = v410
	v414 = v405 << (uint(int32(3)) % 32)
	goto L83
L83:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	if v417 != v153 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L80
L85:
	;
	v449 = int32(8)
	v452 = v414 - v449
	if v452 != 0 {
		v413 = v413 + v449
		v414 = v452
		goto L83
	} else {
		goto L93
	}
L86:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+int32(4))), 0, 4)))
	if v421&int32(6) == int32(0) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	if v421&int32(16) != 0 {
		goto L80
	} else {
		goto L88
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+int32(4))), 0, 4))) = v421 | int32(16)
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))))
	if v433&int32(8) != 0 {
		goto L80
	} else {
		goto L89
	}
L89:
	;
	v437 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v153, int32(16), 8)))))
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))))
	if base.Ui64(v437) < base.Ui64(int64(2)) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v445 = int32(8)
	goto L92
L91:
	;
	v445 = int32(0)
	goto L92
L92:
	;
	v446 = v438&int32(247) | v445
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))) = uint8(v446)
	goto L76
L93:
	;
	goto L84
L94:
	;
	v470 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 8)))
	v477 = v386 - int32(178)
	if base.Ui32(v477) < base.Ui32(v386-int32(190)) {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L96
L96:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	v518 = int32(27621280)
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v520 = v517 + v519
	v522 = v520 - int32(178)
	v524 = v520 - int32(190)
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 8, 4))) = v525
	v527 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 8))) = v527
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 168, 4)))
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v536 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v18, v153, v529+v531-int32(166), int32(1783657386))
	mBase = m.M
	v537 = m.ExcPending
	if v537 != 0 {
		goto L4
	} else {
		goto L110
	}
L97:
	;
	v481 = int32(-24)
	goto L99
L98:
	;
	v481 = int32(25)
	goto L99
L99:
	;
	v483 = v481 - int32(2)
	if base.Ui32(v483) < base.Ui32(int32(16512)) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v486 = int32(3)
	goto L102
L101:
	;
	v486 = int32(4)
	goto L102
L102:
	;
	v488 = base.B2i32(base.Ui32(v483) < base.Ui32(int32(128)))
	if base.Ui32(v483) < base.Ui32(int32(128)) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v489 = int32(2)
	goto L105
L104:
	;
	v489 = v486
	goto L105
L105:
	;
	v490 = F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm(m, v18, v470, v153, v489, v477)
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L4
	} else {
		goto L106
	}
L106:
	;
	v492 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 1))) = uint8(v492)
	if base.Ui32(v483) < base.Ui32(int32(128)) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v502 = v483
	v503 = v490 + int32(1)
	goto L109
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 1, 4))) = int32(-1075843088)
	v502 = v481 - int32(270549122)
	v503 = v490 + int32(5)
	goto L109
L109:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 1))) = uint8(v502)
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 516, 4))) = v503 - v505 - int32(7)
	v511 = v386 - int32(166)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 2))) = uint16(v511)
	goto L96
L110:
	;
	goto L74
L111:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4)))
	if v555 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v639 = int32(1)
	goto L126
L113:
	;
	v559 = int32(1)
	goto L114
L114:
	;
	v570 = v559 << (uint(int32(7)) % 32)
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570+int32(18639744))), 16832, 4)))
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	if v573 == v575 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	goto L112
L116:
	;
	v579 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570+int32(18656576))), 36, 4))))
	v580 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 32, 4))))
	v585 = int32(0)
	v588 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v579|v580<<(uint(int64(32))%64), int32(2), v585, int32(10), v18, v585)
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L4
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v623 = v559 + int32(1)
	if v623 != int32(128) {
		v559 = v623
		goto L114
	} else {
		goto L125
	}
L119:
	;
	if v588 == int32(0) {
		goto L112
	} else {
		goto L120
	}
L120:
	;
	goto L121
L121:
	;
	v606 = F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb(m, v588, int32(62), v18, int32(0))
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L4
	} else {
		goto L123
	}
L122:
	;
	goto L118
L123:
	;
	if v606 == int32(0) {
		goto L121
	} else {
		goto L124
	}
L124:
	;
	goto L122
L125:
	;
	goto L115
L126:
	;
	if base.Ui32(int32(128)) <= base.Ui32(v639) {
		goto L129
	} else {
		goto L130
	}
L127:
	;
	v741 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 688, 4))) = v741
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 160, 4))) = v741
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 2))) = uint16(v741)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v741
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v741
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 712, 4))) = v741
	v758 = v15 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 176, 4))) = v758
	v761 = v15 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 168, 4))) = v761
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 164, 4))) = v761
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 172, 4))) = v758
	v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))))
	v767 = v765 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 1))) = uint8(v767)
	goto L150
L128:
	;
	goto L127
L129:
	;
	v654 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18673088, 0, 1))))
	if v654 != 0 {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	goto L131
L131:
	;
	v732 = v639<<(uint(int32(7))%32) + int32(18656576)
	F__ZN10trx_rseg_t7destroyEv(m, v732)
	mBase = m.M
	v734 = m.ExcPending
	if v734 != 0 {
		goto L4
	} else {
		goto L148
	}
L132:
	;
	v657 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18673080, 0, 8)))
	F__Z29trx_rseg_update_binlog_offsetP11buf_block_tPKcyP5mtr_t(m, v115, int32(18673088), v657, v18)
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L4
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v662 = base.AtomicRmwAdd32(m, v75, int32(180), int32(1))
	F__ZN5mtr_t6commitEv(m, v18)
	mBase = m.M
	v664 = m.ExcPending
	if v664 != 0 {
		goto L4
	} else {
		goto L136
	}
L135:
	;
	goto L134
L136:
	;
	F__Z19log_make_checkpointv(m)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L4
	} else {
		goto L137
	}
L137:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621208, 0, 4)))
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v670
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v668
	F__Z21sql_print_informationPKcz(m, int32(8430293), v15)
	mBase = m.M
	v675 = m.ExcPending
	if v675 != 0 {
		goto L4
	} else {
		goto L138
	}
L138:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4)))
	if v677 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v679 = int32(0)
	goto L142
L140:
	;
	goto L141
L141:
	;
	F__Z19log_make_checkpointv(m)
	mBase = m.M
	v714 = m.ExcPending
	if v714 != 0 {
		goto L4
	} else {
		goto L146
	}
L142:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4)))
	F__Z20fil_close_tablespacej(m, v679+v692)
	mBase = m.M
	v695 = m.ExcPending
	if v695 != 0 {
		goto L4
	} else {
		goto L144
	}
L143:
	;
	goto L141
L144:
	;
	v697 = v679 + int32(1)
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4)))
	if base.Ui32(v697) < base.Ui32(v699) {
		v679 = v697
		goto L142
	} else {
		goto L145
	}
L145:
	;
	goto L143
L146:
	;
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621208, 0, 4)))
	if v716 != 0 {
		goto L128
	} else {
		goto L147
	}
L147:
	;
	v718 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4))) = v718
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4))) = v718
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621216, 0, 4))) = v718
	v728 = base.AtomicRmwSub32(m, v75, int32(180), int32(1))
	goto L1
L148:
	;
	F__ZN10trx_rseg_t4initEP11fil_space_tj(m, v732, int32(0), int32(-1))
	mBase = m.M
	v738 = m.ExcPending
	if v738 != 0 {
		goto L4
	} else {
		goto L149
	}
L149:
	;
	v639 = v639 + int32(1)
	goto L126
L150:
	;
	F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb(m, v75+int32(32), int32(0))
	mBase = m.M
	v773 = m.ExcPending
	if v773 != 0 {
		goto L4
	} else {
		goto L151
	}
L151:
	;
	F__ZN5mtr_t9memo_pushEP11buf_block_t15mtr_memo_type_t(m, v18, v75, int32(2))
	mBase = m.M
	v776 = m.ExcPending
	if v776 != 0 {
		goto L4
	} else {
		goto L152
	}
L152:
	;
	v777 = int32(27746552)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4))) = v90
	v780 = F__Z23fil_assign_new_space_idPj(m, v777)
	mBase = m.M
	v781 = m.ExcPending
	if v781 != 0 {
		goto L4
	} else {
		goto L153
	}
L153:
	;
	if v780 != 0 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 168, 4)))
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4)))
	v787 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v18, v75, v782+int32(62), v786)
	mBase = m.M
	v788 = m.ExcPending
	if v788 != 0 {
		goto L4
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	v790 = F__Z25srv_undo_tablespaces_initbP5mtr_t(m, int32(1), v18)
	mBase = m.M
	v791 = m.ExcPending
	if v791 != 0 {
		goto L4
	} else {
		goto L158
	}
L157:
	;
	goto L156
L158:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v790
	goto L10
L159:
	;
	goto L3
L160:
	;
	return int32(0)
L161:
	;
	{
		m.ExcTag = uint32(v819)
		m.ExcVals[0] = uint64(v820)
		m.ExcPending = 1
	}
	goto L160
L162:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621208, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621216, 0, 4))) = v831
	F__Z19log_make_checkpointv(m)
	mBase = m.M
	v834 = m.ExcPending
	if v834 != 0 {
		goto L160
	} else {
		goto L163
	}
L163:
	;
	goto L1
L164:
	;
	m.G0 = v15 + int32(736)
	return v847
}

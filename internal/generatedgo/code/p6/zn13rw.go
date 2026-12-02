package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN13rw_trx_hash_t24eliminate_duplicates_argI27trx_roll_count_callback_argEC2EmPFcP21rw_trx_hash_element_tPS1_ES5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v122 int64
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v169 int64
	_ = v169
	v5 = int32(0)
	v13 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	if l1 == v5 {
		return l0
	} else {
		if base.Ui32(int32(536870912)) <= base.Ui32(l1) {
			F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				v28 = int32(m.ExcTag)
				v29 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v13
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v32 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v32
					if v32 == int32(0) {
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v37 == int32(0) {
						} else {
							v41 = F_malloc_usable_size(m, v32)
							mBase = m.M
							v44 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v41))
						}
					}
					F_dlfree(m, v32)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v28)
					m.ExcVals[0] = uint64(v29)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v26 = F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m, l1)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				v28 = int32(m.ExcTag)
				v29 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v13
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v32 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v32
					if v32 == int32(0) {
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v37 == int32(0) {
						} else {
							v41 = F_malloc_usable_size(m, v32)
							mBase = m.M
							v44 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v41))
						}
					}
					F_dlfree(m, v32)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v28)
					m.ExcVals[0] = uint64(v29)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v55 = v26 + (v52 - v53)
				if v52 != v53 {
					v59 = v53 - v52 - int32(8)
					if base.Ui32(v59) < base.Ui32(int32(56)) {
						v99 = v52
						v101 = v55
						v111 = v99
						v113 = v101
						for {
							v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v122
							v124 = int32(8)
							v127 = v111 + v124
							if v127 != v53 {
								v111 = v127
								v113 = v113 + v124
								continue
							} else {
								break
							}
							break
						}
					} else {
						if base.Ui32(int32(-16)) < base.Ui32(v53-v26) {
							v99 = v52
							v101 = v55
							v111 = v99
							v113 = v101
							for {
								v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v122
								v124 = int32(8)
								v127 = v111 + v124
								if v127 != v53 {
									v111 = v127
									v113 = v113 + v124
									continue
								} else {
									break
								}
								break
							}
						} else {
							v65 = int32(3)
							v68 = int32(base.Ui32(v59)>>(uint(v65)%32)) + int32(1)
							v70 = v68 & int32(1073741822)
							v72 = v70 << (uint(v65) % 32)
							v77 = v52
							v79 = v55
							v84 = v70
							for {
								v87 = int32(0)
								base.Simd_p_fx0(m, v77, v79)
								v91 = int32(16)
								v96 = v84 - int32(2)
								if v96 != 0 {
									v77 = v77 + v91
									v79 = v79 + v91
									v84 = v96
									continue
								} else {
									break
								}
								break
							}
							if v70 == v68 {
							} else {
								v99 = v72 + v52
								v101 = v55 + v72
								v111 = v99
								v113 = v101
								for {
									v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = v122
									v124 = int32(8)
									v127 = v111 + v124
									if v127 != v53 {
										v111 = v127
										v113 = v113 + v124
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v144 = v141
				} else {
					v144 = v52
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v26 + l1<<(uint(int32(3))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v55
				if v144 == int32(0) {
				} else {
					if v144 == int32(0) {
					} else {
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v162 == int32(0) {
						} else {
							v166 = F_malloc_usable_size(m, v144)
							mBase = m.M
							v169 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v166))
						}
					}
					F_dlfree(m, v144)
					mBase = m.M
				}
				return l0
			}
		}
	}
}
func F__ZN13rw_trx_vector12register_trxEP5trx_t(m *base.Module, l0 int32) {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int64
	_ = v41
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v102 int32
	_ = v102
	var v107 int64
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v147 int64
	_ = v147
	var v153 int32
	_ = v153
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v258, v258__h uint64
	_, _ = v258, v258__h
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v343 int64
	_ = v343
	var v351 int32
	_ = v351
	var v359 int32
	_ = v359
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	v13 = m.G0
	v16 = int32(0)
	v20 = base.AtomicRmwCmpxchg32(m, int32(18637760), v16, v16, int32(2147483647))
	if v20 != 0 {
		F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(18637760))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637700, 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637696, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = (v29 - v31) >> (uint(int32(4)) % 32)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637700, 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637704, 0, 4)))
			if base.Ui32(v37) < base.Ui32(v39) {
				v41 = int64(-1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 8))) = v41
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8))) = v41
				v153 = v37 + int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637700, 0, 4))) = v153
				v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4)))
				v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637716, 0, 4)))
				if base.Ui32(v164) < base.Ui32(v166) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = l0
					v351 = v164 + int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4))) = v351
					v359 = int32(18637760)
					for {
						v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 4, 4)))
						v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 0, 4)))
						v371 = int32(1)
						v375 = v370 & int32(2147483647)
						if v375 != v371 {
							v378 = v370 - v371
						} else {
							v378 = int32(0)
						}
						if v375 != int32(2147483647) {
							v382 = v378
						} else {
							v382 = int32(0)
						}
						v384 = base.AtomicRmwCmpxchg32(m, v359, int32(0), v370, v382)
						if v384 != v370 {
							continue
						} else {
							break
						}
						break
					}
					if v382 != 0 {
					} else {
						v386 = int32(0)
						if base.B2i32(v369 == v386)&base.B2i32(v386 <= v370) != 0 {
						} else {
							F___wasilibc_futex_wake_wasix(m, v359, v375)
							mBase = m.M
						}
					}
					return
				} else {
					v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4)))
					v173 = v164 - v172
					v177 = v173>>(uint(int32(2))%32) + int32(1)
					if base.Ui32(int32(1073741824)) <= base.Ui32(v177) {
						F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
						mBase = m.M
						v181 = m.ExcPending
						if v181 != 0 {
							m.ExcPending = 0
							m.G0 = v13
							F__ZSt9terminatev(m)
							mBase = m.M
							v210 = m.ExcPending
							if v210 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v183 = v166 - v172
						v185 = v183 >> (uint(int32(1)) % 32)
						if base.Ui32(v177) < base.Ui32(v185) {
							v187 = v185
						} else {
							v187 = v177
						}
						if base.Ui32(int32(2147483644)) <= base.Ui32(v183) {
							v190 = int32(1073741823)
						} else {
							v190 = v187
						}
						v191 = F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m, v190)
						mBase = m.M
						v192 = m.ExcPending
						if v192 != 0 {
							m.ExcPending = 0
							m.G0 = v13
							F__ZSt9terminatev(m)
							mBase = m.M
							v210 = m.ExcPending
							if v210 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v211 = v191 + v173
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = l0
							v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4)))
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4)))
							v218 = v211 + (v214 - v216)
							v220 = v211 + int32(4)
							if v216 != v214 {
								v227 = v216 - v214 - int32(4)
								if base.Ui32(v227) < base.Ui32(int32(44)) {
									v269 = v214
									v270 = v218
									v281 = v269
									v282 = v270
									for {
										v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v292
										v294 = int32(4)
										v297 = v281 + v294
										if v297 != v216 {
											v281 = v297
											v282 = v282 + v294
											continue
										} else {
											break
										}
										break
									}
								} else {
									if base.Ui32(int32(-16)) < base.Ui32(v216+v172-(v164+v191)) {
										v269 = v214
										v270 = v218
										v281 = v269
										v282 = v270
										for {
											v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v292
											v294 = int32(4)
											v297 = v281 + v294
											if v297 != v216 {
												v281 = v297
												v282 = v282 + v294
												continue
											} else {
												break
											}
											break
										}
									} else {
										v235 = int32(2)
										v238 = int32(base.Ui32(v227)>>(uint(v235)%32)) + int32(1)
										v240 = v238 & int32(2147483644)
										v242 = v240 << (uint(v235) % 32)
										v248 = v214
										v249 = v218
										v250 = v240
										for {
											v257 = int32(0)
											v258, v258__h = base.Simd_p_fx119(m, v248, v257, v249)
											v261 = int32(16)
											v266 = v250 - int32(4)
											if v266 != 0 {
												v248 = v248 + v261
												v249 = v249 + v261
												v250 = v266
												continue
											} else {
												break
											}
											break
										}
										if v240 == v238 {
										} else {
											v269 = v242 + v214
											v270 = v218 + v242
											v281 = v269
											v282 = v270
											for {
												v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v292
												v294 = int32(4)
												v297 = v281 + v294
												if v297 != v216 {
													v281 = v297
													v282 = v282 + v294
													continue
												} else {
													break
												}
												break
											}
										}
									}
								}
								v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4)))
								v316 = v312
							} else {
								v316 = v214
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637716, 0, 4))) = v191 + v190<<(uint(int32(2))%32)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4))) = v220
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4))) = v218
							if v316 == int32(0) {
								v351 = v220
							} else {
								if v316 == int32(0) {
								} else {
									v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v336 == int32(0) {
									} else {
										v340 = F_malloc_usable_size(m, v316)
										mBase = m.M
										v343 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v340))
									}
								}
								F_dlfree(m, v316)
								mBase = m.M
								v351 = v220
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4))) = v351
							v359 = int32(18637760)
							for {
								v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 4, 4)))
								v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 0, 4)))
								v371 = int32(1)
								v375 = v370 & int32(2147483647)
								if v375 != v371 {
									v378 = v370 - v371
								} else {
									v378 = int32(0)
								}
								if v375 != int32(2147483647) {
									v382 = v378
								} else {
									v382 = int32(0)
								}
								v384 = base.AtomicRmwCmpxchg32(m, v359, int32(0), v370, v382)
								if v384 != v370 {
									continue
								} else {
									break
								}
								break
							}
							if v382 != 0 {
							} else {
								v386 = int32(0)
								if base.B2i32(v369 == v386)&base.B2i32(v386 <= v370) != 0 {
								} else {
									F___wasilibc_futex_wake_wasix(m, v359, v375)
									mBase = m.M
								}
							}
							return
						}
					}
				}
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637696, 0, 4)))
				v49 = v37 - v48
				v53 = v49>>(uint(int32(4))%32) + int32(1)
				if base.Ui32(int32(268435456)) <= base.Ui32(v53) {
					F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						m.ExcPending = 0
						m.G0 = v13
						F__ZSt9terminatev(m)
						mBase = m.M
						v210 = m.ExcPending
						if v210 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v59 = v39 - v48
					v61 = v59 >> (uint(int32(3)) % 32)
					if base.Ui32(v53) < base.Ui32(v61) {
						v63 = v61
					} else {
						v63 = v53
					}
					if base.Ui32(int32(2147483632)) <= base.Ui32(v59) {
						v66 = int32(268435455)
					} else {
						v66 = v63
					}
					v67 = F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb(m, v66)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						m.ExcPending = 0
						m.G0 = v13
						F__ZSt9terminatev(m)
						mBase = m.M
						v210 = m.ExcPending
						if v210 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v69 = v67 + v49
						v70 = int64(-1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 8))) = v70
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 8))) = v70
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637696, 0, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637700, 0, 4)))
						v79 = v69 + (v75 - v77)
						v81 = v69 + int32(16)
						if v75 != v77 {
							v87 = v75
							v88 = v79
							for {
								__spinGuard++
								if __spinGuard&16383 == 0 {
									base.SpinRelax()
								}
								v98 = int32(0)
								v99 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v87, int32(0), 8)))))
								atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v88, int32(0), 8))), uint64(v99))
								v102 = int32(8)
								v107 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v87+v102, int32(0), 8)))))
								atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v88+v102, int32(0), 8))), uint64(v107))
								v110 = int32(16)
								v113 = v87 + v110
								if v113 != v77 {
									v87 = v113
									v88 = v88 + v110
									continue
								} else {
									break
								}
								break
							}
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637696, 0, 4)))
							v118 = v116
						} else {
							v118 = v75
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637704, 0, 4))) = v67 + v66<<(uint(int32(4))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637700, 0, 4))) = v81
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637696, 0, 4))) = v79
						if v118 == int32(0) {
							v153 = v81
						} else {
							if v118 == int32(0) {
							} else {
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v140 == int32(0) {
								} else {
									v144 = F_malloc_usable_size(m, v118)
									mBase = m.M
									v147 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v144))
								}
							}
							F_dlfree(m, v118)
							mBase = m.M
							v153 = v81
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637700, 0, 4))) = v153
						v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4)))
						v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637716, 0, 4)))
						if base.Ui32(v164) < base.Ui32(v166) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = l0
							v351 = v164 + int32(4)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4))) = v351
							v359 = int32(18637760)
							for {
								v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 4, 4)))
								v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 0, 4)))
								v371 = int32(1)
								v375 = v370 & int32(2147483647)
								if v375 != v371 {
									v378 = v370 - v371
								} else {
									v378 = int32(0)
								}
								if v375 != int32(2147483647) {
									v382 = v378
								} else {
									v382 = int32(0)
								}
								v384 = base.AtomicRmwCmpxchg32(m, v359, int32(0), v370, v382)
								if v384 != v370 {
									continue
								} else {
									break
								}
								break
							}
							if v382 != 0 {
							} else {
								v386 = int32(0)
								if base.B2i32(v369 == v386)&base.B2i32(v386 <= v370) != 0 {
								} else {
									F___wasilibc_futex_wake_wasix(m, v359, v375)
									mBase = m.M
								}
							}
							return
						} else {
							v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4)))
							v173 = v164 - v172
							v177 = v173>>(uint(int32(2))%32) + int32(1)
							if base.Ui32(int32(1073741824)) <= base.Ui32(v177) {
								F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
								mBase = m.M
								v181 = m.ExcPending
								if v181 != 0 {
									m.ExcPending = 0
									m.G0 = v13
									F__ZSt9terminatev(m)
									mBase = m.M
									v210 = m.ExcPending
									if v210 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v183 = v166 - v172
								v185 = v183 >> (uint(int32(1)) % 32)
								if base.Ui32(v177) < base.Ui32(v185) {
									v187 = v185
								} else {
									v187 = v177
								}
								if base.Ui32(int32(2147483644)) <= base.Ui32(v183) {
									v190 = int32(1073741823)
								} else {
									v190 = v187
								}
								v191 = F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m, v190)
								mBase = m.M
								v192 = m.ExcPending
								if v192 != 0 {
									m.ExcPending = 0
									m.G0 = v13
									F__ZSt9terminatev(m)
									mBase = m.M
									v210 = m.ExcPending
									if v210 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v211 = v191 + v173
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = l0
									v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4)))
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4)))
									v218 = v211 + (v214 - v216)
									v220 = v211 + int32(4)
									if v216 != v214 {
										v227 = v216 - v214 - int32(4)
										if base.Ui32(v227) < base.Ui32(int32(44)) {
											v269 = v214
											v270 = v218
											v281 = v269
											v282 = v270
											for {
												v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v292
												v294 = int32(4)
												v297 = v281 + v294
												if v297 != v216 {
													v281 = v297
													v282 = v282 + v294
													continue
												} else {
													break
												}
												break
											}
										} else {
											if base.Ui32(int32(-16)) < base.Ui32(v216+v172-(v164+v191)) {
												v269 = v214
												v270 = v218
												v281 = v269
												v282 = v270
												for {
													v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v292
													v294 = int32(4)
													v297 = v281 + v294
													if v297 != v216 {
														v281 = v297
														v282 = v282 + v294
														continue
													} else {
														break
													}
													break
												}
											} else {
												v235 = int32(2)
												v238 = int32(base.Ui32(v227)>>(uint(v235)%32)) + int32(1)
												v240 = v238 & int32(2147483644)
												v242 = v240 << (uint(v235) % 32)
												v248 = v214
												v249 = v218
												v250 = v240
												for {
													v257 = int32(0)
													v258, v258__h = base.Simd_p_fx119(m, v248, v257, v249)
													v261 = int32(16)
													v266 = v250 - int32(4)
													if v266 != 0 {
														v248 = v248 + v261
														v249 = v249 + v261
														v250 = v266
														continue
													} else {
														break
													}
													break
												}
												if v240 == v238 {
												} else {
													v269 = v242 + v214
													v270 = v218 + v242
													v281 = v269
													v282 = v270
													for {
														v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v292
														v294 = int32(4)
														v297 = v281 + v294
														if v297 != v216 {
															v281 = v297
															v282 = v282 + v294
															continue
														} else {
															break
														}
														break
													}
												}
											}
										}
										v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4)))
										v316 = v312
									} else {
										v316 = v214
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637716, 0, 4))) = v191 + v190<<(uint(int32(2))%32)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4))) = v220
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4))) = v218
									if v316 == int32(0) {
										v351 = v220
									} else {
										if v316 == int32(0) {
										} else {
											v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v336 == int32(0) {
											} else {
												v340 = F_malloc_usable_size(m, v316)
												mBase = m.M
												v343 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v340))
											}
										}
										F_dlfree(m, v316)
										mBase = m.M
										v351 = v220
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4))) = v351
									v359 = int32(18637760)
									for {
										v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 4, 4)))
										v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 0, 4)))
										v371 = int32(1)
										v375 = v370 & int32(2147483647)
										if v375 != v371 {
											v378 = v370 - v371
										} else {
											v378 = int32(0)
										}
										if v375 != int32(2147483647) {
											v382 = v378
										} else {
											v382 = int32(0)
										}
										v384 = base.AtomicRmwCmpxchg32(m, v359, int32(0), v370, v382)
										if v384 != v370 {
											continue
										} else {
											break
										}
										break
									}
									if v382 != 0 {
									} else {
										v386 = int32(0)
										if base.B2i32(v369 == v386)&base.B2i32(v386 <= v370) != 0 {
										} else {
											F___wasilibc_futex_wake_wasix(m, v359, v375)
											mBase = m.M
										}
									}
									return
								}
							}
						}
					}
				}
			}
		}
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637700, 0, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637696, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = (v29 - v31) >> (uint(int32(4)) % 32)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637700, 0, 4)))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637704, 0, 4)))
		if base.Ui32(v37) < base.Ui32(v39) {
			v41 = int64(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 8))) = v41
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8))) = v41
			v153 = v37 + int32(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637700, 0, 4))) = v153
			v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4)))
			v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637716, 0, 4)))
			if base.Ui32(v164) < base.Ui32(v166) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = l0
				v351 = v164 + int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4))) = v351
				v359 = int32(18637760)
				for {
					v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 4, 4)))
					v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 0, 4)))
					v371 = int32(1)
					v375 = v370 & int32(2147483647)
					if v375 != v371 {
						v378 = v370 - v371
					} else {
						v378 = int32(0)
					}
					if v375 != int32(2147483647) {
						v382 = v378
					} else {
						v382 = int32(0)
					}
					v384 = base.AtomicRmwCmpxchg32(m, v359, int32(0), v370, v382)
					if v384 != v370 {
						continue
					} else {
						break
					}
					break
				}
				if v382 != 0 {
				} else {
					v386 = int32(0)
					if base.B2i32(v369 == v386)&base.B2i32(v386 <= v370) != 0 {
					} else {
						F___wasilibc_futex_wake_wasix(m, v359, v375)
						mBase = m.M
					}
				}
				return
			} else {
				v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4)))
				v173 = v164 - v172
				v177 = v173>>(uint(int32(2))%32) + int32(1)
				if base.Ui32(int32(1073741824)) <= base.Ui32(v177) {
					F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v181 = m.ExcPending
					if v181 != 0 {
						m.ExcPending = 0
						m.G0 = v13
						F__ZSt9terminatev(m)
						mBase = m.M
						v210 = m.ExcPending
						if v210 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v183 = v166 - v172
					v185 = v183 >> (uint(int32(1)) % 32)
					if base.Ui32(v177) < base.Ui32(v185) {
						v187 = v185
					} else {
						v187 = v177
					}
					if base.Ui32(int32(2147483644)) <= base.Ui32(v183) {
						v190 = int32(1073741823)
					} else {
						v190 = v187
					}
					v191 = F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m, v190)
					mBase = m.M
					v192 = m.ExcPending
					if v192 != 0 {
						m.ExcPending = 0
						m.G0 = v13
						F__ZSt9terminatev(m)
						mBase = m.M
						v210 = m.ExcPending
						if v210 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v211 = v191 + v173
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = l0
						v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4)))
						v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4)))
						v218 = v211 + (v214 - v216)
						v220 = v211 + int32(4)
						if v216 != v214 {
							v227 = v216 - v214 - int32(4)
							if base.Ui32(v227) < base.Ui32(int32(44)) {
								v269 = v214
								v270 = v218
								v281 = v269
								v282 = v270
								for {
									v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v292
									v294 = int32(4)
									v297 = v281 + v294
									if v297 != v216 {
										v281 = v297
										v282 = v282 + v294
										continue
									} else {
										break
									}
									break
								}
							} else {
								if base.Ui32(int32(-16)) < base.Ui32(v216+v172-(v164+v191)) {
									v269 = v214
									v270 = v218
									v281 = v269
									v282 = v270
									for {
										v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v292
										v294 = int32(4)
										v297 = v281 + v294
										if v297 != v216 {
											v281 = v297
											v282 = v282 + v294
											continue
										} else {
											break
										}
										break
									}
								} else {
									v235 = int32(2)
									v238 = int32(base.Ui32(v227)>>(uint(v235)%32)) + int32(1)
									v240 = v238 & int32(2147483644)
									v242 = v240 << (uint(v235) % 32)
									v248 = v214
									v249 = v218
									v250 = v240
									for {
										v257 = int32(0)
										v258, v258__h = base.Simd_p_fx119(m, v248, v257, v249)
										v261 = int32(16)
										v266 = v250 - int32(4)
										if v266 != 0 {
											v248 = v248 + v261
											v249 = v249 + v261
											v250 = v266
											continue
										} else {
											break
										}
										break
									}
									if v240 == v238 {
									} else {
										v269 = v242 + v214
										v270 = v218 + v242
										v281 = v269
										v282 = v270
										for {
											v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v292
											v294 = int32(4)
											v297 = v281 + v294
											if v297 != v216 {
												v281 = v297
												v282 = v282 + v294
												continue
											} else {
												break
											}
											break
										}
									}
								}
							}
							v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4)))
							v316 = v312
						} else {
							v316 = v214
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637716, 0, 4))) = v191 + v190<<(uint(int32(2))%32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4))) = v220
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4))) = v218
						if v316 == int32(0) {
							v351 = v220
						} else {
							if v316 == int32(0) {
							} else {
								v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v336 == int32(0) {
								} else {
									v340 = F_malloc_usable_size(m, v316)
									mBase = m.M
									v343 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v340))
								}
							}
							F_dlfree(m, v316)
							mBase = m.M
							v351 = v220
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4))) = v351
						v359 = int32(18637760)
						for {
							v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 4, 4)))
							v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 0, 4)))
							v371 = int32(1)
							v375 = v370 & int32(2147483647)
							if v375 != v371 {
								v378 = v370 - v371
							} else {
								v378 = int32(0)
							}
							if v375 != int32(2147483647) {
								v382 = v378
							} else {
								v382 = int32(0)
							}
							v384 = base.AtomicRmwCmpxchg32(m, v359, int32(0), v370, v382)
							if v384 != v370 {
								continue
							} else {
								break
							}
							break
						}
						if v382 != 0 {
						} else {
							v386 = int32(0)
							if base.B2i32(v369 == v386)&base.B2i32(v386 <= v370) != 0 {
							} else {
								F___wasilibc_futex_wake_wasix(m, v359, v375)
								mBase = m.M
							}
						}
						return
					}
				}
			}
		} else {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637696, 0, 4)))
			v49 = v37 - v48
			v53 = v49>>(uint(int32(4))%32) + int32(1)
			if base.Ui32(int32(268435456)) <= base.Ui32(v53) {
				F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					m.ExcPending = 0
					m.G0 = v13
					F__ZSt9terminatev(m)
					mBase = m.M
					v210 = m.ExcPending
					if v210 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v59 = v39 - v48
				v61 = v59 >> (uint(int32(3)) % 32)
				if base.Ui32(v53) < base.Ui32(v61) {
					v63 = v61
				} else {
					v63 = v53
				}
				if base.Ui32(int32(2147483632)) <= base.Ui32(v59) {
					v66 = int32(268435455)
				} else {
					v66 = v63
				}
				v67 = F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb(m, v66)
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					m.ExcPending = 0
					m.G0 = v13
					F__ZSt9terminatev(m)
					mBase = m.M
					v210 = m.ExcPending
					if v210 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v69 = v67 + v49
					v70 = int64(-1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 8))) = v70
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 8))) = v70
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637696, 0, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637700, 0, 4)))
					v79 = v69 + (v75 - v77)
					v81 = v69 + int32(16)
					if v75 != v77 {
						v87 = v75
						v88 = v79
						for {
							__spinGuard++
							if __spinGuard&16383 == 0 {
								base.SpinRelax()
							}
							v98 = int32(0)
							v99 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v87, int32(0), 8)))))
							atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v88, int32(0), 8))), uint64(v99))
							v102 = int32(8)
							v107 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v87+v102, int32(0), 8)))))
							atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v88+v102, int32(0), 8))), uint64(v107))
							v110 = int32(16)
							v113 = v87 + v110
							if v113 != v77 {
								v87 = v113
								v88 = v88 + v110
								continue
							} else {
								break
							}
							break
						}
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637696, 0, 4)))
						v118 = v116
					} else {
						v118 = v75
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637704, 0, 4))) = v67 + v66<<(uint(int32(4))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637700, 0, 4))) = v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637696, 0, 4))) = v79
					if v118 == int32(0) {
						v153 = v81
					} else {
						if v118 == int32(0) {
						} else {
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v140 == int32(0) {
							} else {
								v144 = F_malloc_usable_size(m, v118)
								mBase = m.M
								v147 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v144))
							}
						}
						F_dlfree(m, v118)
						mBase = m.M
						v153 = v81
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637700, 0, 4))) = v153
					v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4)))
					v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637716, 0, 4)))
					if base.Ui32(v164) < base.Ui32(v166) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = l0
						v351 = v164 + int32(4)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4))) = v351
						v359 = int32(18637760)
						for {
							v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 4, 4)))
							v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 0, 4)))
							v371 = int32(1)
							v375 = v370 & int32(2147483647)
							if v375 != v371 {
								v378 = v370 - v371
							} else {
								v378 = int32(0)
							}
							if v375 != int32(2147483647) {
								v382 = v378
							} else {
								v382 = int32(0)
							}
							v384 = base.AtomicRmwCmpxchg32(m, v359, int32(0), v370, v382)
							if v384 != v370 {
								continue
							} else {
								break
							}
							break
						}
						if v382 != 0 {
						} else {
							v386 = int32(0)
							if base.B2i32(v369 == v386)&base.B2i32(v386 <= v370) != 0 {
							} else {
								F___wasilibc_futex_wake_wasix(m, v359, v375)
								mBase = m.M
							}
						}
						return
					} else {
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4)))
						v173 = v164 - v172
						v177 = v173>>(uint(int32(2))%32) + int32(1)
						if base.Ui32(int32(1073741824)) <= base.Ui32(v177) {
							F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
							mBase = m.M
							v181 = m.ExcPending
							if v181 != 0 {
								m.ExcPending = 0
								m.G0 = v13
								F__ZSt9terminatev(m)
								mBase = m.M
								v210 = m.ExcPending
								if v210 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v183 = v166 - v172
							v185 = v183 >> (uint(int32(1)) % 32)
							if base.Ui32(v177) < base.Ui32(v185) {
								v187 = v185
							} else {
								v187 = v177
							}
							if base.Ui32(int32(2147483644)) <= base.Ui32(v183) {
								v190 = int32(1073741823)
							} else {
								v190 = v187
							}
							v191 = F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m, v190)
							mBase = m.M
							v192 = m.ExcPending
							if v192 != 0 {
								m.ExcPending = 0
								m.G0 = v13
								F__ZSt9terminatev(m)
								mBase = m.M
								v210 = m.ExcPending
								if v210 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v211 = v191 + v173
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = l0
								v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4)))
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4)))
								v218 = v211 + (v214 - v216)
								v220 = v211 + int32(4)
								if v216 != v214 {
									v227 = v216 - v214 - int32(4)
									if base.Ui32(v227) < base.Ui32(int32(44)) {
										v269 = v214
										v270 = v218
										v281 = v269
										v282 = v270
										for {
											v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v292
											v294 = int32(4)
											v297 = v281 + v294
											if v297 != v216 {
												v281 = v297
												v282 = v282 + v294
												continue
											} else {
												break
											}
											break
										}
									} else {
										if base.Ui32(int32(-16)) < base.Ui32(v216+v172-(v164+v191)) {
											v269 = v214
											v270 = v218
											v281 = v269
											v282 = v270
											for {
												v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v292
												v294 = int32(4)
												v297 = v281 + v294
												if v297 != v216 {
													v281 = v297
													v282 = v282 + v294
													continue
												} else {
													break
												}
												break
											}
										} else {
											v235 = int32(2)
											v238 = int32(base.Ui32(v227)>>(uint(v235)%32)) + int32(1)
											v240 = v238 & int32(2147483644)
											v242 = v240 << (uint(v235) % 32)
											v248 = v214
											v249 = v218
											v250 = v240
											for {
												v257 = int32(0)
												v258, v258__h = base.Simd_p_fx119(m, v248, v257, v249)
												v261 = int32(16)
												v266 = v250 - int32(4)
												if v266 != 0 {
													v248 = v248 + v261
													v249 = v249 + v261
													v250 = v266
													continue
												} else {
													break
												}
												break
											}
											if v240 == v238 {
											} else {
												v269 = v242 + v214
												v270 = v218 + v242
												v281 = v269
												v282 = v270
												for {
													v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))) = v292
													v294 = int32(4)
													v297 = v281 + v294
													if v297 != v216 {
														v281 = v297
														v282 = v282 + v294
														continue
													} else {
														break
													}
													break
												}
											}
										}
									}
									v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4)))
									v316 = v312
								} else {
									v316 = v214
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637716, 0, 4))) = v191 + v190<<(uint(int32(2))%32)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4))) = v220
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637708, 0, 4))) = v218
								if v316 == int32(0) {
									v351 = v220
								} else {
									if v316 == int32(0) {
									} else {
										v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v336 == int32(0) {
										} else {
											v340 = F_malloc_usable_size(m, v316)
											mBase = m.M
											v343 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v340))
										}
									}
									F_dlfree(m, v316)
									mBase = m.M
									v351 = v220
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637712, 0, 4))) = v351
								v359 = int32(18637760)
								for {
									v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 4, 4)))
									v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637760, 0, 4)))
									v371 = int32(1)
									v375 = v370 & int32(2147483647)
									if v375 != v371 {
										v378 = v370 - v371
									} else {
										v378 = int32(0)
									}
									if v375 != int32(2147483647) {
										v382 = v378
									} else {
										v382 = int32(0)
									}
									v384 = base.AtomicRmwCmpxchg32(m, v359, int32(0), v370, v382)
									if v384 != v370 {
										continue
									} else {
										break
									}
									break
								}
								if v382 != 0 {
								} else {
									v386 = int32(0)
									if base.B2i32(v369 == v386)&base.B2i32(v386 <= v370) != 0 {
									} else {
										F___wasilibc_futex_wake_wasix(m, v359, v375)
										mBase = m.M
									}
								}
								return
							}
						}
					}
				}
			}
		}
	}
}

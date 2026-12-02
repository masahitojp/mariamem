package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__217moneypunct_bynameIwLb0EE4initEPKc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int64
	_ = v75
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v375 int32
	_ = v375
	var v377 int64
	_ = v377
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int64
	_ = v410
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v428 int64
	_ = v428
	var v434 int32
	_ = v434
	var v435 int64
	_ = v435
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v458 int64
	_ = v458
	v7 = m.G0
	v9 = v7 - int32(432)
	m.G0 = v9
	v11 = F___newlocale(m, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 428, 4))) = v11
		if v11 == int32(0) {
			v18 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v9+int32(416), l1)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				v434 = int32(m.ExcTag)
				v435 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
				mBase = m.M
				v441 = m.ExcPending
				if v441 != 0 {
				} else {
					{
						m.ExcTag = uint32(v434)
						m.ExcVals[0] = uint64(v435)
						m.ExcPending = 1
					}
				}
				return
			} else {
				F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m, v9+int32(16), int32(8918195), v18)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					v56 = int32(m.ExcTag)
					v57 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 11, 1))))
					if v60 < int32(0) {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
						if v64 == int32(0) {
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v68 == int32(0) {
							} else {
								v72 = F_malloc_usable_size(m, v64)
								mBase = m.M
								v75 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v72))
							}
						}
						F_dlfree(m, v64)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v56)
						m.ExcVals[0] = uint64(v57)
						m.ExcPending = 1
					}
					v434 = int32(m.ExcTag)
					v435 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
					mBase = m.M
					v441 = m.ExcPending
					if v441 != 0 {
					} else {
						{
							m.ExcTag = uint32(v434)
							m.ExcVals[0] = uint64(v435)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
					v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 27, 1))))
					if v28 < int32(0) {
						v31 = v25
					} else {
						v31 = v9 + int32(16)
					}
					F__ZNSt3__221__throw_runtime_errorEPKc(m, v31)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						v34 = int32(m.ExcTag)
						v35 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v38 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 27, 1))))
						if v38 < int32(0) {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
							if v42 == int32(0) {
							} else {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v46 == int32(0) {
								} else {
									v50 = F_malloc_usable_size(m, v42)
									mBase = m.M
									v53 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v50))
								}
							}
							F_dlfree(m, v42)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v34)
							m.ExcVals[0] = uint64(v35)
							m.ExcPending = 1
						}
						v56 = int32(m.ExcTag)
						v57 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 11, 1))))
						if v60 < int32(0) {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
							if v64 == int32(0) {
							} else {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v68 == int32(0) {
								} else {
									v72 = F_malloc_usable_size(m, v64)
									mBase = m.M
									v75 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v72))
								}
							}
							F_dlfree(m, v64)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v56)
							m.ExcVals[0] = uint64(v57)
							m.ExcPending = 1
						}
						v434 = int32(m.ExcTag)
						v435 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
						mBase = m.M
						v441 = m.ExcPending
						if v441 != 0 {
						} else {
							{
								m.ExcTag = uint32(v434)
								m.ExcVals[0] = uint64(v435)
								m.ExcPending = 1
							}
						}
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		} else {
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
			if v11 != 0 {
				if v11 == int32(-1) {
					v85 = int32(18769992)
				} else {
					v85 = v11
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v85
			} else {
			}
			v87 = int32(-1)
			if v80 != 0 {
				v89 = v80
			} else {
				v89 = v87
			}
			if v89 == int32(18769992) {
				v92 = v87
			} else {
				v92 = v89
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v92
			if v92 != 0 {
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
				if v92 != 0 {
					if v92 == int32(-1) {
						v101 = int32(18769992)
					} else {
						v101 = v92
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v101
				} else {
				}
			} else {
			}
			v113 = l0 + int32(8)
			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499620, 0, 4)))
			v116 = F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct(m, v113, v115, v11)
			mBase = m.M
			v117 = m.ExcPending
			if v117 != 0 {
				v434 = int32(m.ExcTag)
				v435 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
				mBase = m.M
				v441 = m.ExcPending
				if v441 != 0 {
				} else {
					{
						m.ExcTag = uint32(v434)
						m.ExcVals[0] = uint64(v435)
						m.ExcPending = 1
					}
				}
				return
			} else {
				if v116 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = int32(2147483647)
				} else {
				}
				v123 = l0 + int32(12)
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499624, 0, 4)))
				v126 = F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct(m, v123, v125, v11)
				mBase = m.M
				v127 = m.ExcPending
				if v127 != 0 {
					v434 = int32(m.ExcTag)
					v435 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
					mBase = m.M
					v441 = m.ExcPending
					if v441 != 0 {
					} else {
						{
							m.ExcTag = uint32(v434)
							m.ExcVals[0] = uint64(v435)
							m.ExcPending = 1
						}
					}
					return
				} else {
					if v126 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = int32(2147483647)
					} else {
					}
					v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499628, 0, 4)))
					v136 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m, l0+int32(16), v135)
					mBase = m.M
					v137 = m.ExcPending
					if v137 != 0 {
						v434 = int32(m.ExcTag)
						v435 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
						mBase = m.M
						v441 = m.ExcPending
						if v441 != 0 {
						} else {
							{
								m.ExcTag = uint32(v434)
								m.ExcVals[0] = uint64(v435)
								m.ExcPending = 1
							}
						}
						return
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499616, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v141
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
						if v11 != 0 {
							if v11 == int32(-1) {
								v150 = int32(18769992)
							} else {
								v150 = v11
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v150
						} else {
						}
						v152 = int32(-1)
						if v145 != 0 {
							v154 = v145
						} else {
							v154 = v152
						}
						if v154 == int32(18769992) {
							v157 = v152
						} else {
							v157 = v154
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4))) = v157
						v166 = F_mbsrtowcs(m, v9+int32(16), v9+int32(4), int32(100), v9+int32(8))
						mBase = m.M
						if v157 != 0 {
							v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
							if v157 != 0 {
								if v157 == int32(-1) {
									v177 = int32(18769992)
								} else {
									v177 = v157
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v177
							} else {
							}
						} else {
						}
						if v166 == int32(-1) {
							F__ZNSt3__221__throw_runtime_errorEPKc(m, int32(8670873))
							mBase = m.M
							v192 = m.ExcPending
							if v192 != 0 {
								v434 = int32(m.ExcTag)
								v435 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
								mBase = m.M
								v441 = m.ExcPending
								if v441 != 0 {
								} else {
									{
										m.ExcTag = uint32(v434)
										m.ExcVals[0] = uint64(v435)
										m.ExcPending = 1
									}
								}
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v194 = l0 + int32(28)
							v196 = v9 + int32(16)
							F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m(m, v194, v196, v196+v166<<(uint(int32(2))%32), v166)
							mBase = m.M
							v203 = m.ExcPending
							if v203 != 0 {
								v434 = int32(m.ExcTag)
								v435 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
								mBase = m.M
								v441 = m.ExcPending
								if v441 != 0 {
								} else {
									{
										m.ExcTag = uint32(v434)
										m.ExcVals[0] = uint64(v435)
										m.ExcPending = 1
									}
								}
								return
							} else {
								v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16499641, 0, 1))))
								if v205 != int32(127) {
									v209 = v205
								} else {
									v209 = int32(0)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = base.I32_extend8_s(v209)
								v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16499646, 0, 1))))
								if v213 == int32(0) {
									v220 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, l0+int32(40), int32(16501728), int32(2))
									mBase = m.M
									v221 = m.ExcPending
									if v221 != 0 {
										v434 = int32(m.ExcTag)
										v435 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
										mBase = m.M
										v441 = m.ExcPending
										if v441 != 0 {
										} else {
											{
												m.ExcTag = uint32(v434)
												m.ExcVals[0] = uint64(v435)
												m.ExcPending = 1
											}
										}
										return
									} else {
										v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16499647, 0, 1))))
										if v291 == int32(0) {
											v298 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, l0+int32(52), int32(16501728), int32(2))
											mBase = m.M
											v299 = m.ExcPending
											if v299 != 0 {
												v434 = int32(m.ExcTag)
												v435 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v9
												F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
												mBase = m.M
												v441 = m.ExcPending
												if v441 != 0 {
												} else {
													{
														m.ExcTag = uint32(v434)
														m.ExcVals[0] = uint64(v435)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v368 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
												if int32(0) <= v368 {
													v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(36))), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(424))), 0, 4))) = v375
													v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 8))) = v377
													v391 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499642, 0, 1))))
													v393 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499643, 0, 1))))
													v395 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499646, 0, 1))))
													F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v9+int32(416), int32(0), v391, v393, v395)
													mBase = m.M
													v397 = m.ExcPending
													if v397 != 0 {
														v409 = int32(m.ExcTag)
														v410 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v9
														v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
														if v413 < int32(0) {
															v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
															v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
															if v417 == int32(0) {
															} else {
																v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v421 == int32(0) {
																} else {
																	v425 = F_malloc_usable_size(m, v417)
																	mBase = m.M
																	v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																}
															}
															F_dlfree(m, v417)
															mBase = m.M
														} else {
														}
														{
															m.ExcTag = uint32(v409)
															m.ExcVals[0] = uint64(v410)
															m.ExcPending = 1
														}
														v434 = int32(m.ExcTag)
														v435 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v9
														F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
														mBase = m.M
														v441 = m.ExcPending
														if v441 != 0 {
														} else {
															{
																m.ExcTag = uint32(v434)
																m.ExcVals[0] = uint64(v435)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v402 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499644, 0, 1))))
														v404 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499645, 0, 1))))
														v406 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499647, 0, 1))))
														F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(72), v194, int32(0), v402, v404, v406)
														mBase = m.M
														v408 = m.ExcPending
														if v408 != 0 {
															v409 = int32(m.ExcTag)
															v410 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
															if v413 < int32(0) {
																v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																if v417 == int32(0) {
																} else {
																	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v421 == int32(0) {
																	} else {
																		v425 = F_malloc_usable_size(m, v417)
																		mBase = m.M
																		v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																	}
																}
																F_dlfree(m, v417)
																mBase = m.M
															} else {
															}
															{
																m.ExcTag = uint32(v409)
																m.ExcVals[0] = uint64(v410)
																m.ExcPending = 1
															}
															v434 = int32(m.ExcTag)
															v435 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
															mBase = m.M
															v441 = m.ExcPending
															if v441 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v434)
																	m.ExcVals[0] = uint64(v435)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v443 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
															if v443 < int32(0) {
																v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																if v447 == int32(0) {
																} else {
																	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v451 == int32(0) {
																	} else {
																		v455 = F_malloc_usable_size(m, v447)
																		mBase = m.M
																		v458 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v455))
																	}
																}
																F_dlfree(m, v447)
																mBase = m.M
															} else {
															}
															if base.B2i32(v11 != int32(0))&base.B2i32(v11 != int32(8960504))&base.B2i32(v11 != int32(8960528))&base.B2i32(v11 != int32(27462128))&base.B2i32(v11 != int32(27462152)) != 0 {
																F_dlfree(m, v11)
																mBase = m.M
															} else {
															}
															m.G0 = v9 + int32(432)
															return
														}
													}
												} else {
													v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
													v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
													F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm(m, v9+int32(416), v381, v382)
													mBase = m.M
													v384 = m.ExcPending
													if v384 != 0 {
														v434 = int32(m.ExcTag)
														v435 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v9
														F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
														mBase = m.M
														v441 = m.ExcPending
														if v441 != 0 {
														} else {
															{
																m.ExcTag = uint32(v434)
																m.ExcVals[0] = uint64(v435)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v391 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499642, 0, 1))))
														v393 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499643, 0, 1))))
														v395 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499646, 0, 1))))
														F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v9+int32(416), int32(0), v391, v393, v395)
														mBase = m.M
														v397 = m.ExcPending
														if v397 != 0 {
															v409 = int32(m.ExcTag)
															v410 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
															if v413 < int32(0) {
																v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																if v417 == int32(0) {
																} else {
																	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v421 == int32(0) {
																	} else {
																		v425 = F_malloc_usable_size(m, v417)
																		mBase = m.M
																		v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																	}
																}
																F_dlfree(m, v417)
																mBase = m.M
															} else {
															}
															{
																m.ExcTag = uint32(v409)
																m.ExcVals[0] = uint64(v410)
																m.ExcPending = 1
															}
															v434 = int32(m.ExcTag)
															v435 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
															mBase = m.M
															v441 = m.ExcPending
															if v441 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v434)
																	m.ExcVals[0] = uint64(v435)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v402 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499644, 0, 1))))
															v404 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499645, 0, 1))))
															v406 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499647, 0, 1))))
															F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(72), v194, int32(0), v402, v404, v406)
															mBase = m.M
															v408 = m.ExcPending
															if v408 != 0 {
																v409 = int32(m.ExcTag)
																v410 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																if v413 < int32(0) {
																	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																	if v417 == int32(0) {
																	} else {
																		v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																		if v421 == int32(0) {
																		} else {
																			v425 = F_malloc_usable_size(m, v417)
																			mBase = m.M
																			v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																		}
																	}
																	F_dlfree(m, v417)
																	mBase = m.M
																} else {
																}
																{
																	m.ExcTag = uint32(v409)
																	m.ExcVals[0] = uint64(v410)
																	m.ExcPending = 1
																}
																v434 = int32(m.ExcTag)
																v435 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
																mBase = m.M
																v441 = m.ExcPending
																if v441 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v434)
																		m.ExcVals[0] = uint64(v435)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																v443 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																if v443 < int32(0) {
																	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																	if v447 == int32(0) {
																	} else {
																		v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																		if v451 == int32(0) {
																		} else {
																			v455 = F_malloc_usable_size(m, v447)
																			mBase = m.M
																			v458 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v455))
																		}
																	}
																	F_dlfree(m, v447)
																	mBase = m.M
																} else {
																}
																if base.B2i32(v11 != int32(0))&base.B2i32(v11 != int32(8960504))&base.B2i32(v11 != int32(8960528))&base.B2i32(v11 != int32(27462128))&base.B2i32(v11 != int32(27462152)) != 0 {
																	F_dlfree(m, v11)
																	mBase = m.M
																} else {
																}
																m.G0 = v9 + int32(432)
																return
															}
														}
													}
												}
											}
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
											v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499636, 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v303
											v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
											if v11 != 0 {
												if v11 == int32(-1) {
													v312 = int32(18769992)
												} else {
													v312 = v11
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v312
											} else {
											}
											v314 = int32(-1)
											if v307 != 0 {
												v316 = v307
											} else {
												v316 = v314
											}
											if v316 == int32(18769992) {
												v319 = v314
											} else {
												v319 = v316
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4))) = v319
											v328 = F_mbsrtowcs(m, v9+int32(16), v9+int32(4), int32(100), v9+int32(8))
											mBase = m.M
											if v319 != 0 {
												v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
												if v319 != 0 {
													if v319 == int32(-1) {
														v339 = int32(18769992)
													} else {
														v339 = v319
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v339
												} else {
												}
											} else {
											}
											if v328 == int32(-1) {
												F__ZNSt3__221__throw_runtime_errorEPKc(m, int32(8670873))
												mBase = m.M
												v354 = m.ExcPending
												if v354 != 0 {
													v434 = int32(m.ExcTag)
													v435 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v9
													F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
													mBase = m.M
													v441 = m.ExcPending
													if v441 != 0 {
													} else {
														{
															m.ExcTag = uint32(v434)
															m.ExcVals[0] = uint64(v435)
															m.ExcPending = 1
														}
													}
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v358 = v9 + int32(16)
												F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m(m, l0+int32(52), v358, v358+v328<<(uint(int32(2))%32), v328)
												mBase = m.M
												v365 = m.ExcPending
												if v365 != 0 {
													v434 = int32(m.ExcTag)
													v435 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v9
													F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
													mBase = m.M
													v441 = m.ExcPending
													if v441 != 0 {
													} else {
														{
															m.ExcTag = uint32(v434)
															m.ExcVals[0] = uint64(v435)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v368 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
													if int32(0) <= v368 {
														v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(36))), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(424))), 0, 4))) = v375
														v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 8))) = v377
														v391 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499642, 0, 1))))
														v393 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499643, 0, 1))))
														v395 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499646, 0, 1))))
														F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v9+int32(416), int32(0), v391, v393, v395)
														mBase = m.M
														v397 = m.ExcPending
														if v397 != 0 {
															v409 = int32(m.ExcTag)
															v410 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
															if v413 < int32(0) {
																v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																if v417 == int32(0) {
																} else {
																	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v421 == int32(0) {
																	} else {
																		v425 = F_malloc_usable_size(m, v417)
																		mBase = m.M
																		v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																	}
																}
																F_dlfree(m, v417)
																mBase = m.M
															} else {
															}
															{
																m.ExcTag = uint32(v409)
																m.ExcVals[0] = uint64(v410)
																m.ExcPending = 1
															}
															v434 = int32(m.ExcTag)
															v435 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
															mBase = m.M
															v441 = m.ExcPending
															if v441 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v434)
																	m.ExcVals[0] = uint64(v435)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v402 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499644, 0, 1))))
															v404 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499645, 0, 1))))
															v406 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499647, 0, 1))))
															F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(72), v194, int32(0), v402, v404, v406)
															mBase = m.M
															v408 = m.ExcPending
															if v408 != 0 {
																v409 = int32(m.ExcTag)
																v410 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																if v413 < int32(0) {
																	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																	if v417 == int32(0) {
																	} else {
																		v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																		if v421 == int32(0) {
																		} else {
																			v425 = F_malloc_usable_size(m, v417)
																			mBase = m.M
																			v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																		}
																	}
																	F_dlfree(m, v417)
																	mBase = m.M
																} else {
																}
																{
																	m.ExcTag = uint32(v409)
																	m.ExcVals[0] = uint64(v410)
																	m.ExcPending = 1
																}
																v434 = int32(m.ExcTag)
																v435 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
																mBase = m.M
																v441 = m.ExcPending
																if v441 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v434)
																		m.ExcVals[0] = uint64(v435)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																v443 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																if v443 < int32(0) {
																	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																	if v447 == int32(0) {
																	} else {
																		v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																		if v451 == int32(0) {
																		} else {
																			v455 = F_malloc_usable_size(m, v447)
																			mBase = m.M
																			v458 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v455))
																		}
																	}
																	F_dlfree(m, v447)
																	mBase = m.M
																} else {
																}
																if base.B2i32(v11 != int32(0))&base.B2i32(v11 != int32(8960504))&base.B2i32(v11 != int32(8960528))&base.B2i32(v11 != int32(27462128))&base.B2i32(v11 != int32(27462152)) != 0 {
																	F_dlfree(m, v11)
																	mBase = m.M
																} else {
																}
																m.G0 = v9 + int32(432)
																return
															}
														}
													} else {
														v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
														v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
														F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm(m, v9+int32(416), v381, v382)
														mBase = m.M
														v384 = m.ExcPending
														if v384 != 0 {
															v434 = int32(m.ExcTag)
															v435 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
															mBase = m.M
															v441 = m.ExcPending
															if v441 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v434)
																	m.ExcVals[0] = uint64(v435)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v391 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499642, 0, 1))))
															v393 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499643, 0, 1))))
															v395 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499646, 0, 1))))
															F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v9+int32(416), int32(0), v391, v393, v395)
															mBase = m.M
															v397 = m.ExcPending
															if v397 != 0 {
																v409 = int32(m.ExcTag)
																v410 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																if v413 < int32(0) {
																	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																	if v417 == int32(0) {
																	} else {
																		v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																		if v421 == int32(0) {
																		} else {
																			v425 = F_malloc_usable_size(m, v417)
																			mBase = m.M
																			v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																		}
																	}
																	F_dlfree(m, v417)
																	mBase = m.M
																} else {
																}
																{
																	m.ExcTag = uint32(v409)
																	m.ExcVals[0] = uint64(v410)
																	m.ExcPending = 1
																}
																v434 = int32(m.ExcTag)
																v435 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
																mBase = m.M
																v441 = m.ExcPending
																if v441 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v434)
																		m.ExcVals[0] = uint64(v435)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																v402 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499644, 0, 1))))
																v404 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499645, 0, 1))))
																v406 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499647, 0, 1))))
																F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(72), v194, int32(0), v402, v404, v406)
																mBase = m.M
																v408 = m.ExcPending
																if v408 != 0 {
																	v409 = int32(m.ExcTag)
																	v410 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v9
																	v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																	if v413 < int32(0) {
																		v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																		v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																		if v417 == int32(0) {
																		} else {
																			v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																			if v421 == int32(0) {
																			} else {
																				v425 = F_malloc_usable_size(m, v417)
																				mBase = m.M
																				v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																			}
																		}
																		F_dlfree(m, v417)
																		mBase = m.M
																	} else {
																	}
																	{
																		m.ExcTag = uint32(v409)
																		m.ExcVals[0] = uint64(v410)
																		m.ExcPending = 1
																	}
																	v434 = int32(m.ExcTag)
																	v435 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v9
																	F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
																	mBase = m.M
																	v441 = m.ExcPending
																	if v441 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v434)
																			m.ExcVals[0] = uint64(v435)
																			m.ExcPending = 1
																		}
																	}
																	return
																} else {
																	v443 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																	if v443 < int32(0) {
																		v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																		v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																		if v447 == int32(0) {
																		} else {
																			v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																			if v451 == int32(0) {
																			} else {
																				v455 = F_malloc_usable_size(m, v447)
																				mBase = m.M
																				v458 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v455))
																			}
																		}
																		F_dlfree(m, v447)
																		mBase = m.M
																	} else {
																	}
																	if base.B2i32(v11 != int32(0))&base.B2i32(v11 != int32(8960504))&base.B2i32(v11 != int32(8960528))&base.B2i32(v11 != int32(27462128))&base.B2i32(v11 != int32(27462152)) != 0 {
																		F_dlfree(m, v11)
																		mBase = m.M
																	} else {
																	}
																	m.G0 = v9 + int32(432)
																	return
																}
															}
														}
													}
												}
											}
										}
									}
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
									v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499632, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v225
									v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
									if v11 != 0 {
										if v11 == int32(-1) {
											v234 = int32(18769992)
										} else {
											v234 = v11
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v234
									} else {
									}
									v236 = int32(-1)
									if v229 != 0 {
										v238 = v229
									} else {
										v238 = v236
									}
									if v238 == int32(18769992) {
										v241 = v236
									} else {
										v241 = v238
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4))) = v241
									v250 = F_mbsrtowcs(m, v9+int32(16), v9+int32(4), int32(100), v9+int32(8))
									mBase = m.M
									if v241 != 0 {
										v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
										if v241 != 0 {
											if v241 == int32(-1) {
												v261 = int32(18769992)
											} else {
												v261 = v241
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v261
										} else {
										}
									} else {
									}
									if v250 == int32(-1) {
										F__ZNSt3__221__throw_runtime_errorEPKc(m, int32(8670873))
										mBase = m.M
										v276 = m.ExcPending
										if v276 != 0 {
											v434 = int32(m.ExcTag)
											v435 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
											mBase = m.M
											v441 = m.ExcPending
											if v441 != 0 {
											} else {
												{
													m.ExcTag = uint32(v434)
													m.ExcVals[0] = uint64(v435)
													m.ExcPending = 1
												}
											}
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v280 = v9 + int32(16)
										F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m(m, l0+int32(40), v280, v280+v250<<(uint(int32(2))%32), v250)
										mBase = m.M
										v287 = m.ExcPending
										if v287 != 0 {
											v434 = int32(m.ExcTag)
											v435 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
											mBase = m.M
											v441 = m.ExcPending
											if v441 != 0 {
											} else {
												{
													m.ExcTag = uint32(v434)
													m.ExcVals[0] = uint64(v435)
													m.ExcPending = 1
												}
											}
											return
										} else {
											v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16499647, 0, 1))))
											if v291 == int32(0) {
												v298 = F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m, l0+int32(52), int32(16501728), int32(2))
												mBase = m.M
												v299 = m.ExcPending
												if v299 != 0 {
													v434 = int32(m.ExcTag)
													v435 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v9
													F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
													mBase = m.M
													v441 = m.ExcPending
													if v441 != 0 {
													} else {
														{
															m.ExcTag = uint32(v434)
															m.ExcVals[0] = uint64(v435)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v368 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
													if int32(0) <= v368 {
														v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(36))), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(424))), 0, 4))) = v375
														v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 8))) = v377
														v391 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499642, 0, 1))))
														v393 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499643, 0, 1))))
														v395 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499646, 0, 1))))
														F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v9+int32(416), int32(0), v391, v393, v395)
														mBase = m.M
														v397 = m.ExcPending
														if v397 != 0 {
															v409 = int32(m.ExcTag)
															v410 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
															if v413 < int32(0) {
																v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																if v417 == int32(0) {
																} else {
																	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																	if v421 == int32(0) {
																	} else {
																		v425 = F_malloc_usable_size(m, v417)
																		mBase = m.M
																		v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																	}
																}
																F_dlfree(m, v417)
																mBase = m.M
															} else {
															}
															{
																m.ExcTag = uint32(v409)
																m.ExcVals[0] = uint64(v410)
																m.ExcPending = 1
															}
															v434 = int32(m.ExcTag)
															v435 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
															mBase = m.M
															v441 = m.ExcPending
															if v441 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v434)
																	m.ExcVals[0] = uint64(v435)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v402 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499644, 0, 1))))
															v404 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499645, 0, 1))))
															v406 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499647, 0, 1))))
															F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(72), v194, int32(0), v402, v404, v406)
															mBase = m.M
															v408 = m.ExcPending
															if v408 != 0 {
																v409 = int32(m.ExcTag)
																v410 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																if v413 < int32(0) {
																	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																	if v417 == int32(0) {
																	} else {
																		v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																		if v421 == int32(0) {
																		} else {
																			v425 = F_malloc_usable_size(m, v417)
																			mBase = m.M
																			v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																		}
																	}
																	F_dlfree(m, v417)
																	mBase = m.M
																} else {
																}
																{
																	m.ExcTag = uint32(v409)
																	m.ExcVals[0] = uint64(v410)
																	m.ExcPending = 1
																}
																v434 = int32(m.ExcTag)
																v435 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
																mBase = m.M
																v441 = m.ExcPending
																if v441 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v434)
																		m.ExcVals[0] = uint64(v435)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																v443 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																if v443 < int32(0) {
																	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																	if v447 == int32(0) {
																	} else {
																		v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																		if v451 == int32(0) {
																		} else {
																			v455 = F_malloc_usable_size(m, v447)
																			mBase = m.M
																			v458 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v455))
																		}
																	}
																	F_dlfree(m, v447)
																	mBase = m.M
																} else {
																}
																if base.B2i32(v11 != int32(0))&base.B2i32(v11 != int32(8960504))&base.B2i32(v11 != int32(8960528))&base.B2i32(v11 != int32(27462128))&base.B2i32(v11 != int32(27462152)) != 0 {
																	F_dlfree(m, v11)
																	mBase = m.M
																} else {
																}
																m.G0 = v9 + int32(432)
																return
															}
														}
													} else {
														v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
														v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
														F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm(m, v9+int32(416), v381, v382)
														mBase = m.M
														v384 = m.ExcPending
														if v384 != 0 {
															v434 = int32(m.ExcTag)
															v435 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
															mBase = m.M
															v441 = m.ExcPending
															if v441 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v434)
																	m.ExcVals[0] = uint64(v435)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v391 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499642, 0, 1))))
															v393 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499643, 0, 1))))
															v395 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499646, 0, 1))))
															F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v9+int32(416), int32(0), v391, v393, v395)
															mBase = m.M
															v397 = m.ExcPending
															if v397 != 0 {
																v409 = int32(m.ExcTag)
																v410 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																if v413 < int32(0) {
																	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																	if v417 == int32(0) {
																	} else {
																		v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																		if v421 == int32(0) {
																		} else {
																			v425 = F_malloc_usable_size(m, v417)
																			mBase = m.M
																			v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																		}
																	}
																	F_dlfree(m, v417)
																	mBase = m.M
																} else {
																}
																{
																	m.ExcTag = uint32(v409)
																	m.ExcVals[0] = uint64(v410)
																	m.ExcPending = 1
																}
																v434 = int32(m.ExcTag)
																v435 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
																mBase = m.M
																v441 = m.ExcPending
																if v441 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v434)
																		m.ExcVals[0] = uint64(v435)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																v402 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499644, 0, 1))))
																v404 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499645, 0, 1))))
																v406 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499647, 0, 1))))
																F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(72), v194, int32(0), v402, v404, v406)
																mBase = m.M
																v408 = m.ExcPending
																if v408 != 0 {
																	v409 = int32(m.ExcTag)
																	v410 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v9
																	v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																	if v413 < int32(0) {
																		v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																		v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																		if v417 == int32(0) {
																		} else {
																			v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																			if v421 == int32(0) {
																			} else {
																				v425 = F_malloc_usable_size(m, v417)
																				mBase = m.M
																				v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																			}
																		}
																		F_dlfree(m, v417)
																		mBase = m.M
																	} else {
																	}
																	{
																		m.ExcTag = uint32(v409)
																		m.ExcVals[0] = uint64(v410)
																		m.ExcPending = 1
																	}
																	v434 = int32(m.ExcTag)
																	v435 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v9
																	F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
																	mBase = m.M
																	v441 = m.ExcPending
																	if v441 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v434)
																			m.ExcVals[0] = uint64(v435)
																			m.ExcPending = 1
																		}
																	}
																	return
																} else {
																	v443 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																	if v443 < int32(0) {
																		v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																		v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																		if v447 == int32(0) {
																		} else {
																			v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																			if v451 == int32(0) {
																			} else {
																				v455 = F_malloc_usable_size(m, v447)
																				mBase = m.M
																				v458 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v455))
																			}
																		}
																		F_dlfree(m, v447)
																		mBase = m.M
																	} else {
																	}
																	if base.B2i32(v11 != int32(0))&base.B2i32(v11 != int32(8960504))&base.B2i32(v11 != int32(8960528))&base.B2i32(v11 != int32(27462128))&base.B2i32(v11 != int32(27462152)) != 0 {
																		F_dlfree(m, v11)
																		mBase = m.M
																	} else {
																	}
																	m.G0 = v9 + int32(432)
																	return
																}
															}
														}
													}
												}
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
												v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16499636, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v303
												v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
												if v11 != 0 {
													if v11 == int32(-1) {
														v312 = int32(18769992)
													} else {
														v312 = v11
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v312
												} else {
												}
												v314 = int32(-1)
												if v307 != 0 {
													v316 = v307
												} else {
													v316 = v314
												}
												if v316 == int32(18769992) {
													v319 = v314
												} else {
													v319 = v316
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4))) = v319
												v328 = F_mbsrtowcs(m, v9+int32(16), v9+int32(4), int32(100), v9+int32(8))
												mBase = m.M
												if v319 != 0 {
													v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
													if v319 != 0 {
														if v319 == int32(-1) {
															v339 = int32(18769992)
														} else {
															v339 = v319
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v339
													} else {
													}
												} else {
												}
												if v328 == int32(-1) {
													F__ZNSt3__221__throw_runtime_errorEPKc(m, int32(8670873))
													mBase = m.M
													v354 = m.ExcPending
													if v354 != 0 {
														v434 = int32(m.ExcTag)
														v435 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v9
														F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
														mBase = m.M
														v441 = m.ExcPending
														if v441 != 0 {
														} else {
															{
																m.ExcTag = uint32(v434)
																m.ExcVals[0] = uint64(v435)
																m.ExcPending = 1
															}
														}
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v358 = v9 + int32(16)
													F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m(m, l0+int32(52), v358, v358+v328<<(uint(int32(2))%32), v328)
													mBase = m.M
													v365 = m.ExcPending
													if v365 != 0 {
														v434 = int32(m.ExcTag)
														v435 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v9
														F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
														mBase = m.M
														v441 = m.ExcPending
														if v441 != 0 {
														} else {
															{
																m.ExcTag = uint32(v434)
																m.ExcVals[0] = uint64(v435)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v368 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
														if int32(0) <= v368 {
															v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(36))), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(424))), 0, 4))) = v375
															v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 8))) = v377
															v391 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499642, 0, 1))))
															v393 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499643, 0, 1))))
															v395 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499646, 0, 1))))
															F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v9+int32(416), int32(0), v391, v393, v395)
															mBase = m.M
															v397 = m.ExcPending
															if v397 != 0 {
																v409 = int32(m.ExcTag)
																v410 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																if v413 < int32(0) {
																	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																	if v417 == int32(0) {
																	} else {
																		v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																		if v421 == int32(0) {
																		} else {
																			v425 = F_malloc_usable_size(m, v417)
																			mBase = m.M
																			v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																		}
																	}
																	F_dlfree(m, v417)
																	mBase = m.M
																} else {
																}
																{
																	m.ExcTag = uint32(v409)
																	m.ExcVals[0] = uint64(v410)
																	m.ExcPending = 1
																}
																v434 = int32(m.ExcTag)
																v435 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
																mBase = m.M
																v441 = m.ExcPending
																if v441 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v434)
																		m.ExcVals[0] = uint64(v435)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																v402 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499644, 0, 1))))
																v404 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499645, 0, 1))))
																v406 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499647, 0, 1))))
																F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(72), v194, int32(0), v402, v404, v406)
																mBase = m.M
																v408 = m.ExcPending
																if v408 != 0 {
																	v409 = int32(m.ExcTag)
																	v410 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v9
																	v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																	if v413 < int32(0) {
																		v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																		v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																		if v417 == int32(0) {
																		} else {
																			v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																			if v421 == int32(0) {
																			} else {
																				v425 = F_malloc_usable_size(m, v417)
																				mBase = m.M
																				v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																			}
																		}
																		F_dlfree(m, v417)
																		mBase = m.M
																	} else {
																	}
																	{
																		m.ExcTag = uint32(v409)
																		m.ExcVals[0] = uint64(v410)
																		m.ExcPending = 1
																	}
																	v434 = int32(m.ExcTag)
																	v435 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v9
																	F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
																	mBase = m.M
																	v441 = m.ExcPending
																	if v441 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v434)
																			m.ExcVals[0] = uint64(v435)
																			m.ExcPending = 1
																		}
																	}
																	return
																} else {
																	v443 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																	if v443 < int32(0) {
																		v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																		v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																		if v447 == int32(0) {
																		} else {
																			v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																			if v451 == int32(0) {
																			} else {
																				v455 = F_malloc_usable_size(m, v447)
																				mBase = m.M
																				v458 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v455))
																			}
																		}
																		F_dlfree(m, v447)
																		mBase = m.M
																	} else {
																	}
																	if base.B2i32(v11 != int32(0))&base.B2i32(v11 != int32(8960504))&base.B2i32(v11 != int32(8960528))&base.B2i32(v11 != int32(27462128))&base.B2i32(v11 != int32(27462152)) != 0 {
																		F_dlfree(m, v11)
																		mBase = m.M
																	} else {
																	}
																	m.G0 = v9 + int32(432)
																	return
																}
															}
														} else {
															v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
															v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
															F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm(m, v9+int32(416), v381, v382)
															mBase = m.M
															v384 = m.ExcPending
															if v384 != 0 {
																v434 = int32(m.ExcTag)
																v435 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
																mBase = m.M
																v441 = m.ExcPending
																if v441 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v434)
																		m.ExcVals[0] = uint64(v435)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																v391 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499642, 0, 1))))
																v393 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499643, 0, 1))))
																v395 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499646, 0, 1))))
																F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(68), v9+int32(416), int32(0), v391, v393, v395)
																mBase = m.M
																v397 = m.ExcPending
																if v397 != 0 {
																	v409 = int32(m.ExcTag)
																	v410 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v9
																	v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																	if v413 < int32(0) {
																		v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																		v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																		if v417 == int32(0) {
																		} else {
																			v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																			if v421 == int32(0) {
																			} else {
																				v425 = F_malloc_usable_size(m, v417)
																				mBase = m.M
																				v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																			}
																		}
																		F_dlfree(m, v417)
																		mBase = m.M
																	} else {
																	}
																	{
																		m.ExcTag = uint32(v409)
																		m.ExcVals[0] = uint64(v410)
																		m.ExcPending = 1
																	}
																	v434 = int32(m.ExcTag)
																	v435 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v9
																	F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
																	mBase = m.M
																	v441 = m.ExcPending
																	if v441 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v434)
																			m.ExcVals[0] = uint64(v435)
																			m.ExcPending = 1
																		}
																	}
																	return
																} else {
																	v402 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499644, 0, 1))))
																	v404 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499645, 0, 1))))
																	v406 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 16499647, 0, 1))))
																	F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m, l0+int32(72), v194, int32(0), v402, v404, v406)
																	mBase = m.M
																	v408 = m.ExcPending
																	if v408 != 0 {
																		v409 = int32(m.ExcTag)
																		v410 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v9
																		v413 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																		if v413 < int32(0) {
																			v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																			v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																			if v417 == int32(0) {
																			} else {
																				v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																				if v421 == int32(0) {
																				} else {
																					v425 = F_malloc_usable_size(m, v417)
																					mBase = m.M
																					v428 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v425))
																				}
																			}
																			F_dlfree(m, v417)
																			mBase = m.M
																		} else {
																		}
																		{
																			m.ExcTag = uint32(v409)
																			m.ExcVals[0] = uint64(v410)
																			m.ExcPending = 1
																		}
																		v434 = int32(m.ExcTag)
																		v435 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v9
																		F__ZNSt3__222__libcpp_unique_localeD2Ev(m, v9+int32(428))
																		mBase = m.M
																		v441 = m.ExcPending
																		if v441 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v434)
																				m.ExcVals[0] = uint64(v435)
																				m.ExcPending = 1
																			}
																		}
																		return
																	} else {
																		v443 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 427, 1))))
																		if v443 < int32(0) {
																			v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
																			v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 416, 4)))
																			if v447 == int32(0) {
																			} else {
																				v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																				if v451 == int32(0) {
																				} else {
																					v455 = F_malloc_usable_size(m, v447)
																					mBase = m.M
																					v458 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v455))
																				}
																			}
																			F_dlfree(m, v447)
																			mBase = m.M
																		} else {
																		}
																		if base.B2i32(v11 != int32(0))&base.B2i32(v11 != int32(8960504))&base.B2i32(v11 != int32(8960528))&base.B2i32(v11 != int32(27462128))&base.B2i32(v11 != int32(27462152)) != 0 {
																			F_dlfree(m, v11)
																			mBase = m.M
																		} else {
																		}
																		m.G0 = v9 + int32(432)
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
				}
			}
		}
	}
}
func F__ZNSt3__217moneypunct_bynameIwLb1EED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16507992)
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 63, 1))))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		F___wrap_free(m, v8)
		mBase = m.M
	} else {
	}
	v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 51, 1))))
	if v10 < int32(0) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		F___wrap_free(m, v14)
		mBase = m.M
	} else {
	}
	v16 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
	if v16 < int32(0) {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		F___wrap_free(m, v20)
		mBase = m.M
	} else {
	}
	v22 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))))
	if v22 < int32(0) {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		F___wrap_free(m, v26)
		mBase = m.M
	} else {
	}
	if l0 == int32(0) {
	} else {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
		if v31 == int32(0) {
		} else {
			v35 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v38 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v35))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}

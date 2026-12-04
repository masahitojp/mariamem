package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL13check_charsetP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int64
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	v9 = m.G0
	v11 = v9 - int32(688)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v13 == int32(0) {
		v195 = int32(0)
		m.G0 = v11 + int32(688)
		return v195
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v13)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 4)))
			v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, v18)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				if v24 == int32(0) {
					v28 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 584, 4))) = v28
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 576, 8))) = int64(343597383760)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 2))) = uint16(v28)
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 568, 4))) = v35
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4))) = v11 + int32(592)
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 148, 4)))
					v45 = m.T0[v44].(func(*base.Module, int32, int32) int32)(m, v40, v11+int32(568))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						v104 = int32(m.ExcTag)
						v105 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))))
						if v108 == int32(1) {
							v111 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))) = uint8(v111)
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4)))
							F_my_free(m, v113)
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v104)
									m.ExcVals[0] = uint64(v105)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v104)
								m.ExcVals[0] = uint64(v105)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v45 == int32(0) {
							v49 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v49
							v179 = v49
							v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))))
							if v180 != int32(1) {
								v195 = v179
								m.G0 = v11 + int32(688)
								return v195
							} else {
								v183 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))) = uint8(v183)
								v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4)))
								F_my_free(m, v185)
								mBase = m.M
								v187 = m.ExcPending
								if v187 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v193 = m.ExcPending
									if v193 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v195 = v179
									m.G0 = v11 + int32(688)
									return v195
								}
							}
						} else {
							v53 = v11 + int32(44)
							v55 = int32(512)
							base.MemoryFill(m, v53, int32(0), v55)
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4))) = v57
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = int32(16060348)
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 560, 4))) = v61
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 564, 4))) = v63
							v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1888, 8)))
							v67 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v53, v55, v57, v61, v63)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								v104 = int32(m.ExcTag)
								v105 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))))
								if v108 == int32(1) {
									v111 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))) = uint8(v111)
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4)))
									F_my_free(m, v113)
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v121 = m.ExcPending
										if v121 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v104)
											m.ExcVals[0] = uint64(v105)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v104)
										m.ExcVals[0] = uint64(v105)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v67
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v53
								v77 = F_get_charset_by_csname(m, v53, int32(32), base.I32_wrap_i64(v65)<<(uint(int32(7))%32)&int32(1024))
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									v104 = int32(m.ExcTag)
									v105 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))))
									if v108 == int32(1) {
										v111 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))) = uint8(v111)
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4)))
										F_my_free(m, v113)
										mBase = m.M
										v115 = m.ExcPending
										if v115 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v121 = m.ExcPending
											if v121 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v104)
												m.ExcVals[0] = uint64(v105)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v104)
											m.ExcVals[0] = uint64(v105)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v77
									if v77 != 0 {
										v179 = int32(0)
										v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))))
										if v180 != int32(1) {
											v195 = v179
											m.G0 = v11 + int32(688)
											return v195
										} else {
											v183 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))) = uint8(v183)
											v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4)))
											F_my_free(m, v185)
											mBase = m.M
											v187 = m.ExcPending
											if v187 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v193 = m.ExcPending
												if v193 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v195 = v179
												m.G0 = v11 + int32(688)
												return v195
											}
										}
									} else {
										v82 = F__Z23get_old_charset_by_nameRK25st_mysql_const_lex_string(m, v11+int32(32))
										mBase = m.M
										v83 = m.ExcPending
										if v83 != 0 {
											v104 = int32(m.ExcTag)
											v105 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v11
											v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))))
											if v108 == int32(1) {
												v111 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))) = uint8(v111)
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4)))
												F_my_free(m, v113)
												mBase = m.M
												v115 = m.ExcPending
												if v115 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v121 = m.ExcPending
													if v121 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v104)
														m.ExcVals[0] = uint64(v105)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												{
													m.ExcTag = uint32(v104)
													m.ExcVals[0] = uint64(v105)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v82
											if v82 != 0 {
												v179 = int32(0)
												v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))))
												if v180 != int32(1) {
													v195 = v179
													m.G0 = v11 + int32(688)
													return v195
												} else {
													v183 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))) = uint8(v183)
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4)))
													F_my_free(m, v185)
													mBase = m.M
													v187 = m.ExcPending
													if v187 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v193 = m.ExcPending
														if v193 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v195 = v179
														m.G0 = v11 + int32(688)
														return v195
													}
												}
											} else {
												v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
												v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
												m.T0[v90].(func(*base.Module, int32, int32))(m, v11+int32(680), v11+int32(40))
												mBase = m.M
												v92 = m.ExcPending
												if v92 != 0 {
													v104 = int32(m.ExcTag)
													v105 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v11
													v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))))
													if v108 == int32(1) {
														v111 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))) = uint8(v111)
														v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4)))
														F_my_free(m, v113)
														mBase = m.M
														v115 = m.ExcPending
														if v115 != 0 {
															m.ExcPending = 0
															m.G0 = v11
															F__ZSt9terminatev(m)
															mBase = m.M
															v121 = m.ExcPending
															if v121 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															{
																m.ExcTag = uint32(v104)
																m.ExcVals[0] = uint64(v105)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														{
															m.ExcTag = uint32(v104)
															m.ExcVals[0] = uint64(v105)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 680, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v93
													F_my_error(m, int32(1115), int32(0), v11)
													mBase = m.M
													v98 = m.ExcPending
													if v98 != 0 {
														v104 = int32(m.ExcTag)
														v105 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v11
														v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))))
														if v108 == int32(1) {
															v111 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))) = uint8(v111)
															v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4)))
															F_my_free(m, v113)
															mBase = m.M
															v115 = m.ExcPending
															if v115 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v121 = m.ExcPending
																if v121 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v104)
																	m.ExcVals[0] = uint64(v105)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															{
																m.ExcTag = uint32(v104)
																m.ExcVals[0] = uint64(v105)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														v179 = int32(1)
														v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))))
														if v180 != int32(1) {
															v195 = v179
															m.G0 = v11 + int32(688)
															return v195
														} else {
															v183 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 1))) = uint8(v183)
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 4)))
															F_my_free(m, v185)
															mBase = m.M
															v187 = m.ExcPending
															if v187 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v193 = m.ExcPending
																if v193 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v195 = v179
																m.G0 = v11 + int32(688)
																return v195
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
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 132, 4)))
					v128 = m.T0[v127].(func(*base.Module, int32) int64)(m, v125)
					mBase = m.M
					v129 = m.ExcPending
					if v129 != 0 {
						return int32(0)
					} else {
						v132 = F_get_charset(m, base.I32_wrap_i64(v128), int32(0))
						mBase = m.M
						v133 = m.ExcPending
						if v133 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v132
							if v132 == int32(0) {
								v159 = v11 + int32(592)
								v161 = F_longlong10_to_str(m, base.I64_extend32_s(v128), v159, int32(-10))
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v159
								F_my_error(m, int32(1115), int32(0), v11+int32(16))
								mBase = m.M
								v168 = m.ExcPending
								if v168 != 0 {
									return int32(0)
								} else {
									v195 = int32(1)
									m.G0 = v11 + int32(688)
									return v195
								}
							} else {
								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4)))
								if v137&int32(32) != 0 {
									v195 = int32(0)
									m.G0 = v11 + int32(688)
									return v195
								} else {
									v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2460, 1))))
									if v140 == int32(0) {
										v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
										if v143 != int32(1) {
											v159 = v11 + int32(592)
											v161 = F_longlong10_to_str(m, base.I64_extend32_s(v128), v159, int32(-10))
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v159
											F_my_error(m, int32(1115), int32(0), v11+int32(16))
											mBase = m.M
											v168 = m.ExcPending
											if v168 != 0 {
												return int32(0)
											} else {
												v195 = int32(1)
												m.G0 = v11 + int32(688)
												return v195
											}
										} else {
											v146 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v146)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v132
											v151 = F__ZNK38Lex_exact_charset_opt_extended_collate31find_compiled_default_collationEv(m, v11+int32(40))
											mBase = m.M
											v152 = m.ExcPending
											if v152 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v151
												if v151 != 0 {
													v195 = int32(0)
													m.G0 = v11 + int32(688)
													return v195
												} else {
													v159 = v11 + int32(592)
													v161 = F_longlong10_to_str(m, base.I64_extend32_s(v128), v159, int32(-10))
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v159
													F_my_error(m, int32(1115), int32(0), v11+int32(16))
													mBase = m.M
													v168 = m.ExcPending
													if v168 != 0 {
														return int32(0)
													} else {
														v195 = int32(1)
														m.G0 = v11 + int32(688)
														return v195
													}
												}
											}
										}
									} else {
										v146 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v146)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v132
										v151 = F__ZNK38Lex_exact_charset_opt_extended_collate31find_compiled_default_collationEv(m, v11+int32(40))
										mBase = m.M
										v152 = m.ExcPending
										if v152 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v151
											if v151 != 0 {
												v195 = int32(0)
												m.G0 = v11 + int32(688)
												return v195
											} else {
												v159 = v11 + int32(592)
												v161 = F_longlong10_to_str(m, base.I64_extend32_s(v128), v159, int32(-10))
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v159
												F_my_error(m, int32(1115), int32(0), v11+int32(16))
												mBase = m.M
												v168 = m.ExcPending
												if v168 != 0 {
													return int32(0)
												} else {
													v195 = int32(1)
													m.G0 = v11 + int32(688)
													return v195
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
func F__ZL13compress_zlibP3THDPcPKcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v131 int32
	_ = v131
	v4 = l3
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	if base.Ui32(v4) < base.Ui32(int32(2)) {
		v131 = int32(0)
		m.G0 = v14 - int32(-64)
		return v131
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2428, 4)))
		if v18 == int32(0) {
			v131 = int32(0)
			m.G0 = v14 - int32(-64)
			return v131
		} else {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2456, 1))))
			if v23 != 0 {
				v24 = int32(15)
			} else {
				v24 = int32(-15)
			}
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2124, 4)))
			if base.Ui32(v4) <= base.Ui32(int32(255)) {
				if v23 != 0 {
					v30 = int32(-127)
				} else {
					v30 = int32(-119)
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v30)
				v75 = int32(1)
				v78 = v4
			} else {
				if base.Ui32(v4) <= base.Ui32(int32(65535)) {
					if v23 != 0 {
						v37 = int32(-126)
					} else {
						v37 = int32(-118)
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v37)
					v67 = int32(2)
					v68 = int64(8)
					v70 = v4
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v4) {
						v46 = int32(4)
					} else {
						v46 = int32(3)
					}
					if v23 != 0 {
						v49 = int32(0)
					} else {
						v49 = int32(8)
					}
					v52 = v46 | v49 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v52)
					if base.Ui32(v4) < base.Ui32(int32(16777216)) {
						v62 = int64(16)
						v63 = int32(8)
						v64 = v4
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v4)
						v62 = int64(24)
						v63 = int32(16)
						v64 = int32(base.Ui32(v4) >> (uint(int32(8)) % 32))
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v64)
					v67 = v46
					v68 = v62
					v70 = int32(base.Ui32(v4) >> (uint(v63) % 32))
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v70)
				v75 = v67
				v78 = base.I32_wrap_i64(int64(base.Ui64(base.I64_extend_i32_u(v4)) >> (uint(v68) % 64)))
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v78)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v4
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v4 + (v75 ^ int32(-1))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v75 + l1 + int32(1)
			v97 = F_deflateInit2_(m, v12+int32(-56), v18, v24, int32(8), v25)
			mBase = m.M
			v100 = m.ExcPending
			if v100 != 0 {
				return int32(0)
			} else {
				if v97 != 0 {
					v131 = int32(0)
					m.G0 = v14 - int32(-64)
					return v131
				} else {
					v104 = F_deflate(m, v12+int32(-56), int32(4))
					mBase = m.M
					v105 = m.ExcPending
					if v105 != 0 {
						return int32(0)
					} else {
						v108 = F_deflateEnd(m, v12+int32(-56))
						mBase = m.M
						v109 = m.ExcPending
						if v109 != 0 {
							return int32(0)
						} else {
							if v108 != 0 {
								v131 = int32(0)
							} else {
								if v104 != int32(1) {
									v131 = int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
									v131 = v112 - l1
								}
							}
							m.G0 = v14 - int32(-64)
							return v131
						}
					}
				}
			}
		}
	}
}
func F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = F___pthread_mutex_lock(m, int32(27500920))
	mBase = m.M
	v14 = F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m, l1, v8+int32(12))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		if v14 == int32(0) {
			v21 = int32(0)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v26 = F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m, v22, v21, l0+int32(4))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v26 != 0 {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
					v42 = int32(27500952)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v43
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v18
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
					if v47 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v41
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v41
					}
					if v41 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = v47
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(1)
					v58 = F___pthread_mutex_unlock(m, int32(27500920))
					mBase = m.M
					v62 = int32(1)
				} else {
					v29 = F___pthread_mutex_unlock(m, int32(27500920))
					mBase = m.M
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v30
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v18
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v18
					v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))))
					v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 2))))
					v36 = v34 | v35
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v36)
					v62 = v21
				}
				m.G0 = v8 + int32(16)
				return v62
			}
		} else {
			if v18 == int32(0) {
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
				v42 = int32(27500952)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v43
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v18
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
				if v47 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v41
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v41
				}
				if v41 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = v47
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(1)
			}
			v58 = F___pthread_mutex_unlock(m, int32(27500920))
			mBase = m.M
			v62 = int32(1)
			m.G0 = v8 + int32(16)
			return v62
		}
	}
}
func F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v28 int32
	_ = v28
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int64
	_ = v255
	var v259 int32
	_ = v259
	var v271 int32
	_ = v271
	var v274 int64
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	if l3 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v28 = l3
	goto L3
L3:
	;
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 8)))
	if v40 != l4 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v49 = int32(base.Ui32(l6) >> (uint(int32(3)) % 32))
	v52 = l6 & int32(7)
	v55 = int32(1) << (uint(v52) % 32)
	v59 = v28
	goto L11
L5:
	;
	goto L4
L6:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	if v47 != 0 {
		v28 = v47
		goto L3
	} else {
		goto L10
	}
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 4)))
	if base.Ui32(v42) <= base.Ui32(l6) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(base.Ui32(l6)>>(uint(int32(3))%32)))), 64, 1))))
	if int32(1)<<(uint(l6&int32(7))%32)&v45 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	goto L6
L10:
	;
	goto L1
L11:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 56, 4)))
	if v71&int32(256) != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 56, 4))) = v71 & int32(-257)
	goto L15
L14:
	;
	goto L15
L15:
	;
	goto L16
L16:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v79 = v77 + int32(88)
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	if v86&int32(15) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	if v227 != 0 {
		goto L66
	} else {
		goto L67
	}
L19:
	;
	goto L17
L20:
	;
	v92 = int32(10)
	v94 = base.AtomicRmwCmpxchg32(m, v79, int32(4), int32(0), v92)
	v227 = v94 & v92
	goto L19
L21:
	;
	goto L22
L22:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	v100 = v98 & int32(1073741823)
	v101 = m.G1
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(4))), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 20, 4)))
	if v100 != v105 {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	v227 = v220
	goto L19
L24:
	;
	v220 = v214
	goto L23
L25:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 4))) = v190
	v193 = v104 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4))) = v193
	v196 = v77 + int32(104)
	if v190 != v193 {
		goto L62
	} else {
		goto L63
	}
L26:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	if v177 == int32(0) {
		v187 = v174
		goto L25
	} else {
		goto L58
	}
L27:
	;
	v130 = int32(56)
	if v100 == int32(1073741822) {
		v214 = v130
		goto L24
	} else {
		goto L34
	}
L28:
	;
	if v97&int32(8) == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	if v97&int32(3) != int32(1) {
		goto L27
	} else {
		goto L32
	}
L30:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 20, 4)))
	if int32(0) <= v111 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 20, 4))) = int32(0)
	v174 = v98 & int32(1073741824)
	goto L26
L32:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v123) {
		v214 = int32(6)
		goto L24
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 20, 4))) = v123 + int32(1)
	v220 = int32(0)
	goto L23
L34:
	;
	if v100 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if v97&int32(128) != 0 {
		goto L41
	} else {
		goto L42
	}
L36:
	;
	if v98 == int32(0) {
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v220 = int32(10)
	goto L23
L39:
	;
	if v97&int32(4) != 0 {
		goto L35
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 76, 4)))
	if v142 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v155 = v105
	goto L43
L43:
	;
	v160 = base.AtomicRmwCmpxchg32(m, v79, int32(4), v98, v155|v98&int32(1073741824))
	if v98 != v160 {
		goto L50
	} else {
		goto L51
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 76, 4))) = int32(-12)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 80, 4))) = v77 + int32(104)
	if v147 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v153 = v105 | int32(-2147483648)
	goto L49
L48:
	;
	v153 = v105
	goto L49
L49:
	;
	v155 = v153
	goto L43
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 80, 4))) = int32(0)
	v164 = int32(12)
	if v97&v164 == v164 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	if v97&int32(8) == int32(0) {
		v187 = v98
		goto L25
	} else {
		goto L57
	}
L53:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	if v168 != 0 {
		v214 = v130
		goto L24
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v220 = int32(10)
	goto L23
L56:
	;
	goto L55
L57:
	;
	v174 = v98
	goto L26
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 80, 4))) = int32(0)
	if v97&int32(4) != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v186 = int32(56)
	goto L61
L60:
	;
	v186 = int32(10)
	goto L61
L61:
	;
	v220 = v186
	goto L23
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190-int32(4))), 0, 4))) = v196
	goto L64
L63:
	;
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 72, 4))) = v196
	v202 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 80, 4))) = v202
	if v187 == v202 {
		v214 = v202
		goto L24
	} else {
		goto L65
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 20, 4))) = int32(0)
	v214 = int32(62)
	goto L24
L66:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v79)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	v233 = v59 + v49
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 64, 1))))
	v235 = v234 & base.I32_rotl(int32(-2), v52)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 64, 1))) = uint8(v235)
	if v234&v55 != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	return
L70:
	;
	goto L68
L71:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 1328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 1328, 4))) = v239 - int32(1)
	goto L73
L72:
	;
	goto L73
L73:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m, int32(16874696), v71, v245, l2, v246, l5, v247, v77, int32(1))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L69
	} else {
		goto L74
	}
L74:
	;
	goto L75
L75:
	;
	v251 = F___pthread_mutex_unlock(m, v79)
	mBase = m.M
	goto L76
L76:
	;
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 40, 8)))
	v259 = v59
	goto L78
L78:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 16, 4)))
	if v271 == int32(0) {
		goto L1
	} else {
		goto L80
	}
L79:
	;
	v59 = v271
	goto L11
L80:
	;
	v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 40, 8)))
	if v274 != v255 {
		v259 = v271
		goto L78
	} else {
		goto L81
	}
L81:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 48, 4)))
	if base.Ui32(v276) <= base.Ui32(l6) {
		v259 = v271
		goto L78
	} else {
		goto L82
	}
L82:
	;
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v49)), 64, 1))))
	if v55&v279 == int32(0) {
		v259 = v271
		goto L78
	} else {
		goto L83
	}
L83:
	;
	goto L79
}
func F__ZL13pars_func_lowiPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(24))), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(36))), 0, 4)))
	v18 = v16 - int32(-64)
	if base.Ui32(v13) < base.Ui32(v18) {
		v21 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v9, int32(64))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(36))), 0, 4)))
			v30 = v21
			v31 = v27
			v32 = v27 - int32(-64)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(36))), 0, 4))) = v32
			v36 = v30 + v31
			v37 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(18)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4))) = v37
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 1))))
			v48 = v46 & int32(254)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 1))) = uint8(v48)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 44, 4))) = l1
			switch l0 - int32(263) {
			case 0, 1, 2:
				v74 = int32(2)
			case 3, 4, 5:
				v74 = int32(3)
			case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50:
				v74 = int32(6)
			case 21:
				v74 = int32(5)
			case 51, 52, 53, 54, 55, 56:
				v74 = int32(4)
			default:
				v54 = l0 - int32(42)
				if base.Ui32(int32(20)) < base.Ui32(v54) {
					v74 = int32(6)
				} else {
					v57 = int32(1)
					v59 = v57 << (uint(v54) % 32)
					if v59&int32(43) != 0 {
						v74 = v57
					} else {
						if v59&int32(1835008) == int32(0) {
							v74 = int32(6)
						} else {
							v74 = int32(3)
						}
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4))) = v74
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 48, 4)))
			v79 = v36 + v78
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = int32(0)
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v82
			if v82 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v82)), 4, 4))) = v36
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 4))) = v36
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 40, 4)))
			if v87 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 40, 4))) = v36
			} else {
			}
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 36, 4))) = v91 + int32(1)
			return v36
		}
	} else {
		v30 = v10
		v31 = v16
		v32 = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(36))), 0, 4))) = v32
		v36 = v30 + v31
		v37 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = v37
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(18)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 4))) = l0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4))) = v37
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4))) = v37
		v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 1))))
		v48 = v46 & int32(254)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 1))) = uint8(v48)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 44, 4))) = l1
		switch l0 - int32(263) {
		case 0, 1, 2:
			v74 = int32(2)
		case 3, 4, 5:
			v74 = int32(3)
		case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50:
			v74 = int32(6)
		case 21:
			v74 = int32(5)
		case 51, 52, 53, 54, 55, 56:
			v74 = int32(4)
		default:
			v54 = l0 - int32(42)
			if base.Ui32(int32(20)) < base.Ui32(v54) {
				v74 = int32(6)
			} else {
				v57 = int32(1)
				v59 = v57 << (uint(v54) % 32)
				if v59&int32(43) != 0 {
					v74 = v57
				} else {
					if v59&int32(1835008) == int32(0) {
						v74 = int32(6)
					} else {
						v74 = int32(3)
					}
				}
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4))) = v74
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
		v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 48, 4)))
		v79 = v36 + v78
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = int32(0)
		v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v82
		if v82 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v82)), 4, 4))) = v36
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 4))) = v36
		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 40, 4)))
		if v87 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 40, 4))) = v36
		} else {
		}
		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 36, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 36, 4))) = v91 + int32(1)
		return v36
	}
}
func F__ZL13recv_scan_logbPKPFN10recv_sys_t16parse_mtr_resultEbE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v48 int64
	_ = v48
	var v51 int64
	_ = v51
	var v55 int32
	_ = v55
	var v57 int64
	_ = v57
	var v59 int64
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v94 int64
	_ = v94
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v116 int64
	_ = v116
	var v118 int64
	_ = v118
	var v121 int64
	_ = v121
	var v123 int64
	_ = v123
	var v126 int64
	_ = v126
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v170 int64
	_ = v170
	var v173 int32
	_ = v173
	var v174 int64
	_ = v174
	var v176 int64
	_ = v176
	var v182 int64
	_ = v182
	var v189 int64
	_ = v189
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v243 int64
	_ = v243
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v255 int64
	_ = v255
	var v258 int64
	_ = v258
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v289 int64
	_ = v289
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v307 int32
	_ = v307
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v339 int64
	_ = v339
	var v342 int32
	_ = v342
	var v343 int64
	_ = v343
	var v345 int64
	_ = v345
	var v351 int64
	_ = v351
	var v358 int64
	_ = v358
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v393 int64
	_ = v393
	var v395 int32
	_ = v395
	var v396 int64
	_ = v396
	var v401 int64
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v412 int32
	_ = v412
	var v419 int64
	_ = v419
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v462 int64
	_ = v462
	var v473 int64
	_ = v473
	var v481 int32
	_ = v481
	var v485 int64
	_ = v485
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v507 int64
	_ = v507
	var v509 int64
	_ = v509
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v547 int64
	_ = v547
	var v559 int32
	_ = v559
	var v561 int64
	_ = v561
	var v566 int64
	_ = v566
	var v578 int64
	_ = v578
	var v583 int32
	_ = v583
	var v588 int32
	_ = v588
	var v595 int64
	_ = v595
	var v605 int32
	_ = v605
	var v610 int64
	_ = v610
	var v612 int64
	_ = v612
	var v614 int64
	_ = v614
	var v615 int32
	_ = v615
	var v618 int64
	_ = v618
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v636 int64
	_ = v636
	var v638 int32
	_ = v638
	var v647 int32
	_ = v647
	var v660 int32
	_ = v660
	var v682 int32
	_ = v682
	v4 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(112)
	m.G0 = v22
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746400, 0, 4)))
	v27 = F___pthread_mutex_lock(m, int32(18739328))
	mBase = m.M
	if l0 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__ZN10recv_sys_t5clearEv(m)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v35 = v25 - int32(1)
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739400, 0, 8)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4)))
	if v39 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L3
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4))) = v66
	v80 = int32(0) - v25
	v90 = base.B2i32(v37 != int64(0))
	v94 = int64(0)
	goto L13
L7:
	;
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746392, 0, 8)))
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
	v51 = base.I64_rem_u_s(v43-v45, v48-int64(12288))
	v55 = base.I32_wrap_i64(v48)
	v65 = v55
	v66 = base.I32_wrap_i64(v51) + int32(12288)
	v68 = v55
	goto L6
L8:
	;
	goto L9
L9:
	;
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746392, 0, 8)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746200, 0, 4)))
	v65 = v4
	v66 = v35 & base.I32_wrap_i64(v57-v59)
	v68 = v64
	goto L6
L10:
	;
	m.G0 = v22 + int32(112)
	return v682
L11:
	;
	v660 = F___pthread_mutex_unlock(m, int32(18739328))
	mBase = m.M
	v682 = v647 ^ int32(1)
	goto L10
L12:
	;
	if l0 != 0 {
		goto L120
	} else {
		goto L121
	}
L13:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
	if v68 == v103 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if base.Ui64(int64(1)) < base.Ui64(v561) {
		v588 = v559
		v595 = v566
		goto L12
	} else {
		goto L118
	}
L15:
	;
	v163 = m.G0
	v165 = v163 - int32(16)
	m.G0 = v165
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 8))) = int64(0)
	v170 = int64(1000000000)
	v173 = F___wasi_clock_time_get(m, int32(0), v170, v165+int32(8))
	mBase = m.M
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 8)))
	v176 = base.I64_div_u_s(v174, v170)
	goto L28
L16:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 104, 4))) = v106 + v103
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746392, 0, 8)))
	v118 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4))))
	v121 = int64(12288)
	v123 = base.I64_rem_u_s(v112+base.I64_extend_i32_u(v103)-(v116+v118), v110-v121)
	v126 = (v123 + v121) & base.I64_extend_i32_u(v80)
	v129 = v68 - v103
	if base.Ui64(v110) < base.Ui64(v126+base.I64_extend_i32_u(v129)) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v133 = base.I32_wrap_i64(v110 - v126)
	goto L19
L18:
	;
	v133 = v129
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 108, 4))) = v133
	v137 = F__ZN10log_file_t4readEyN3st_4spanIhEE(m, int32(27746356), v126, v22+int32(104))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	if v137 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v139 = F__Z9ut_strerr7dberr_t(m, v137)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L4
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v151 = int32(18739360)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4))) = v153 + v133
	goto L15
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 4))) = v139
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 80, 8))) = v126
	F__Z15sql_print_errorPKcz(m, int32(8512675), v22+int32(80))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v149 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739356, 0, 1))) = uint8(v149)
	goto L15
L26:
	;
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739408, 0, 8)))
	if int64(15) <= v176-v182 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	m.G0 = v165 + int32(16)
	goto L26
L30:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739408, 0, 8))) = v176
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 8))) = v189
	F__Z21sql_print_informationPKcz(m, int32(8425371), v22-int32(-64))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L4
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27618788, 0, 1))))
	if v197 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L33:
	;
	goto L32
L34:
	;
	goto L14
L35:
	;
	if v540 != 0 {
		v90 = v543
		v94 = v547
		goto L13
	} else {
		goto L117
	}
L36:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4)))
	if v494 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L37:
	;
	if v454 == int32(1) {
		goto L97
	} else {
		goto L98
	}
L38:
	;
	goto L93
L39:
	;
	v298 = m.T0[l2].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L4
	} else {
		goto L66
	}
L40:
	;
	v289 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746344), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8))) = v289
	F__Z21sql_print_informationPKcz(m, int32(8425283), v22+int32(32))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L4
	} else {
		goto L65
	}
L41:
	;
	if v90&int32(1) == int32(0) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	if v90&int32(1) != 0 {
		goto L39
	} else {
		goto L64
	}
L44:
	;
	goto L47
L45:
	;
	goto L46
L46:
	;
	v270 = m.T0[l2].(func(*base.Module, int32) int32)(m, int32(0))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L4
	} else {
		goto L62
	}
L47:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
	v228 = m.T0[l1].(func(*base.Module, int32) int32)(m, int32(0))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L4
	} else {
		goto L50
	}
L48:
	;
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739400, 0, 8)))
	if v243 != int64(0) {
		goto L57
	} else {
		goto L58
	}
L49:
	;
	goto L48
L50:
	;
	if v228 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	if v228 != int32(1) {
		goto L49
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v226)), 0, 1))))
	if v234 == int32(250) {
		goto L47
	} else {
		goto L55
	}
L54:
	;
	v481 = int32(0)
	v485 = v94
	goto L36
L55:
	;
	if v234&int32(240) == int32(176) {
		goto L47
	} else {
		goto L56
	}
L56:
	;
	goto L49
L57:
	;
	v266 = F___pthread_mutex_unlock(m, int32(18739328))
	mBase = m.M
	v682 = int32(1)
	goto L10
L58:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739357, 0, 1))))
	if v247&int32(1) != 0 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v251 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739356, 0, 1))) = uint8(v251)
	v255 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746344), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8))) = v255
	v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 8))) = v258
	F__Z15sql_print_errorPKcz(m, int32(8425558), v22+int32(48))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L4
	} else {
		goto L60
	}
L60:
	;
	goto L57
L61:
	;
	v275 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27618788, 0, 1))) = uint8(v275)
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v278 == int32(0) {
		goto L40
	} else {
		goto L63
	}
L62:
	;
	switch v270 - int32(1) {
	case 0:
		v481 = int32(1)
		v485 = v94
		goto L36
	case 1:
		goto L39
	default:
		goto L61
	}
L63:
	;
	v282 = F___pthread_mutex_unlock(m, int32(18739328))
	mBase = m.M
	v682 = int32(0)
	goto L10
L64:
	;
	v412 = int32(0)
	v419 = v94
	goto L38
L65:
	;
	goto L39
L66:
	;
	if v298 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v307 = int32(0)
	goto L70
L68:
	;
	v376 = v298
	goto L69
L69:
	;
	v393 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	v395 = base.B2i32(v376 != int32(3))
	if v376 != int32(3) {
		goto L82
	} else {
		goto L83
	}
L70:
	;
	v322 = int32(65535)
	v325 = v307&v322 + int32(1)
	if v325&v322 == v325 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v376 = v369
	goto L69
L72:
	;
	v369 = m.T0[l2].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L4
	} else {
		goto L80
	}
L73:
	;
	v332 = m.G0
	v334 = v332 - int32(16)
	m.G0 = v334
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 8, 8))) = int64(0)
	v339 = int64(1000000000)
	v342 = F___wasi_clock_time_get(m, int32(0), v339, v334+int32(8))
	mBase = m.M
	v343 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 8, 8)))
	v345 = base.I64_div_u_s(v343, v339)
	goto L76
L74:
	;
	v351 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739408, 0, 8)))
	if v345-v351 < int64(15) {
		goto L72
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	m.G0 = v334 + int32(16)
	goto L74
L78:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739408, 0, 8))) = v345
	v358 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 8))) = v358
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739424, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v361
	F__Z21sql_print_informationPKcz(m, int32(8497238), v22+int32(16))
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L4
	} else {
		goto L79
	}
L79:
	;
	goto L72
L80:
	;
	if v369 == int32(0) {
		v307 = v325
		goto L70
	} else {
		goto L81
	}
L81:
	;
	goto L71
L82:
	;
	v396 = v94
	goto L84
L83:
	;
	v396 = v393
	goto L84
L84:
	;
	v401 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739392, 0, 8)))
	if base.Ui64(v401) < base.Ui64(int64(2)) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v404 = int32(35)
	goto L87
L86:
	;
	v404 = int32(44)
	goto L87
L87:
	;
	if v376 != int32(3) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v405 = int32(0)
	goto L90
L89:
	;
	v405 = v404
	goto L90
L90:
	;
	if v405 == int32(35) {
		v412 = v395
		v419 = v396
		goto L38
	} else {
		goto L91
	}
L91:
	;
	if v405 != 0 {
		v540 = v395
		v543 = v395
		v547 = v396
		goto L35
	} else {
		goto L92
	}
L92:
	;
	v454 = v376
	v455 = v395
	v462 = v396
	goto L37
L93:
	;
	v447 = m.T0[l1].(func(*base.Module, int32) int32)(m, int32(0))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L4
	} else {
		goto L95
	}
L94:
	;
	v454 = v447
	v455 = v412
	v462 = v419
	goto L37
L95:
	;
	if v447 == int32(0) {
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v481 = v455
	v485 = v462
	goto L36
L98:
	;
	goto L99
L99:
	;
	v473 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739392, 0, 8)))
	v559 = v455
	v561 = v473
	v566 = v462
	goto L34
L100:
	;
	v588 = v481
	v595 = v485
	goto L12
L101:
	;
	goto L102
L102:
	;
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739356, 0, 1))))
	if v498&int32(1) != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v588 = v481
	v595 = v485
	goto L12
L104:
	;
	goto L105
L105:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746400, 0, 4)))
	if base.Ui32(v504) <= base.Ui32(v502) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
	if base.Ui32(v502) <= base.Ui32(int32(base.Ui32(v68)>>(uint(int32(2))%32))) {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	v507 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	v509 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739392, 0, 8)))
	if v507 != v509 {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v559 = v481
	v561 = v507
	v566 = v485
	goto L34
L109:
	;
	v515 = int32(1)
	if base.Ui32(v502) <= base.Ui32(v35) {
		v540 = v515
		v543 = v481
		v547 = v485
		goto L35
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v519 = v502 & v80
	v520 = v513 - v519
	if v520 != 0 {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	if base.Ui32(v513) < base.Ui32(v68+int32(-1048576)) {
		v540 = v515
		v543 = v481
		v547 = v485
		goto L35
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
	base.MemoryCopy(m, v522, v519+v522, v520)
	goto L116
L115:
	;
	goto L116
L116:
	;
	v526 = int32(18739360)
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4))) = v528 - v519
	v531 = int32(18739364)
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4))) = v533 & v35
	v90 = v481
	v94 = v485
	goto L13
L117:
	;
	v647 = v543
	goto L11
L118:
	;
	v578 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739392, 0, 8))) = v578
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8))) = v578
	F__Z21sql_print_informationPKcz(m, int32(8425340), v22)
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L4
	} else {
		goto L119
	}
L119:
	;
	v588 = v559
	v595 = v566
	goto L12
L120:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746400, 0, 4)))
	v610 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	v612 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746392, 0, 8)))
	v614 = base.I64_extend_i32_u(v605-int32(1)) & (v610 - v612)
	v615 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8))), uint64(v614))
	v618 = v610 - v614
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8))), uint64(v618))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8))), uint64(v610))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746320, 0, 8))) = v610
	F__Z18binlog_recover_endy(m)
	mBase = m.M
	v627 = m.ExcPending
	if v627 != 0 {
		goto L4
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	if v595 != int64(0) {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v647 = v588
	goto L11
L124:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8))) = v595
	v647 = v588
	goto L11
L125:
	;
	goto L126
L126:
	;
	v632 = int32(0)
	if v588 == v632 {
		v647 = v632
		goto L11
	} else {
		goto L127
	}
L127:
	;
	v636 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	F__Z18binlog_recover_endy(m)
	mBase = m.M
	v638 = m.ExcPending
	if v638 != 0 {
		goto L4
	} else {
		goto L128
	}
L128:
	;
	v647 = int32(1)
	goto L11
}

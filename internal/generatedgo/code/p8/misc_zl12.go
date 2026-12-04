package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL12check_localeP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int64
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v212 int32
	_ = v212
	v8 = m.G0
	v10 = v8 - int32(672)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v12)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v15)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				if v21 == int32(2) {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4)))
					v28 = m.T0[v27].(func(*base.Module, int32) int64)(m, v25)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						v30 = base.I32_wrap_i64(v28)
						if base.Ui32(v30) <= base.Ui32(int32(137)) {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30<<(uint(int32(2))%32))), 18602800, 4)))
							v37 = v35
						} else {
							v37 = int32(0)
						}
						if v37 == int32(0) {
							v42 = v10 + int32(592)
							v44 = F_longlong10_to_str(m, base.I64_extend32_s(v28), v42, int32(-10))
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v42
							F_my_error(m, int32(1649), int32(0), v10)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								v212 = int32(1)
								m.G0 = v10 + int32(672)
								return v212
							}
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							if v51 == int32(0) {
								v166 = v37
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v166
								v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 60, 4)))
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
								if v171 != 0 {
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4))) = v200 + int32(1)
									v212 = int32(0)
									m.G0 = v10 + int32(672)
									return v212
								} else {
									v173 = F___pthread_mutex_lock(m, int32(27406472))
									mBase = m.M
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 60, 4)))
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
									if v175 == int32(0) {
										v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
										v181 = F__Z10read_textsPKcS0_PPPS0_(m, v178, v174+int32(4))
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
											return int32(0)
										} else {
											v184 = F___pthread_mutex_unlock(m, int32(27406472))
											mBase = m.M
											if v181 == int32(0) {
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4))) = v200 + int32(1)
												v212 = int32(0)
												m.G0 = v10 + int32(672)
												return v212
											} else {
												v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v187
												v189 = int32(1)
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v189, int32(1105), int32(8909179), v10+int32(16))
												mBase = m.M
												v196 = m.ExcPending
												if v196 != 0 {
													return int32(0)
												} else {
													v212 = v189
													m.G0 = v10 + int32(672)
													return v212
												}
											}
										}
									} else {
										v198 = F___pthread_mutex_unlock(m, int32(27406472))
										mBase = m.M
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4))) = v200 + int32(1)
										v212 = int32(0)
										m.G0 = v10 + int32(672)
										return v212
									}
								}
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 348, 4)))
								v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, v51)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									if v57 != 0 {
										v212 = int32(1)
										m.G0 = v10 + int32(672)
										return v212
									} else {
										v166 = v37
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v166
										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 60, 4)))
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
										if v171 != 0 {
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4))) = v200 + int32(1)
											v212 = int32(0)
											m.G0 = v10 + int32(672)
											return v212
										} else {
											v173 = F___pthread_mutex_lock(m, int32(27406472))
											mBase = m.M
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 60, 4)))
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
											if v175 == int32(0) {
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
												v181 = F__Z10read_textsPKcS0_PPPS0_(m, v178, v174+int32(4))
												mBase = m.M
												v182 = m.ExcPending
												if v182 != 0 {
													return int32(0)
												} else {
													v184 = F___pthread_mutex_unlock(m, int32(27406472))
													mBase = m.M
													if v181 == int32(0) {
														v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4))) = v200 + int32(1)
														v212 = int32(0)
														m.G0 = v10 + int32(672)
														return v212
													} else {
														v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v187
														v189 = int32(1)
														F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v189, int32(1105), int32(8909179), v10+int32(16))
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
															return int32(0)
														} else {
															v212 = v189
															m.G0 = v10 + int32(672)
															return v212
														}
													}
												}
											} else {
												v198 = F___pthread_mutex_unlock(m, int32(27406472))
												mBase = m.M
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4))) = v200 + int32(1)
												v212 = int32(0)
												m.G0 = v10 + int32(672)
												return v212
											}
										}
									}
								}
							}
						}
					}
				} else {
					v59 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 584, 4))) = v59
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 576, 8))) = int64(343597383760)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 2))) = uint16(v59)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 568, 4))) = v66
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 572, 4))) = v10 + int32(592)
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 148, 4)))
					v76 = m.T0[v75].(func(*base.Module, int32, int32) int32)(m, v71, v10+int32(568))
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						v113 = int32(m.ExcTag)
						v114 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))))
						if v117 == int32(1) {
							v120 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))) = uint8(v120)
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 572, 4)))
							F_my_free(m, v122)
							mBase = m.M
							v124 = m.ExcPending
							if v124 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v130 = m.ExcPending
								if v130 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v113)
									m.ExcVals[0] = uint64(v114)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v113)
								m.ExcVals[0] = uint64(v114)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v76 == int32(0) {
							v150 = int32(1)
							v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))))
							if v151 != v150 {
								v212 = v150
								m.G0 = v10 + int32(672)
								return v212
							} else {
								v154 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))) = uint8(v154)
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 572, 4)))
								F_my_free(m, v156)
								mBase = m.M
								v158 = m.ExcPending
								if v158 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v164 = m.ExcPending
									if v164 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v212 = v150
									m.G0 = v10 + int32(672)
									return v212
								}
							}
						} else {
							v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v80
							v84 = F__Z17my_locale_by_nameRK25st_mysql_const_lex_string(m, v10+int32(40))
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								v113 = int32(m.ExcTag)
								v114 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))))
								if v117 == int32(1) {
									v120 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))) = uint8(v120)
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 572, 4)))
									F_my_free(m, v122)
									mBase = m.M
									v124 = m.ExcPending
									if v124 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v130 = m.ExcPending
										if v130 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v113)
											m.ExcVals[0] = uint64(v114)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v113)
										m.ExcVals[0] = uint64(v114)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v84 != 0 {
									v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))))
									if v132 != int32(1) {
										v166 = v84
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v166
										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 60, 4)))
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
										if v171 != 0 {
											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4))) = v200 + int32(1)
											v212 = int32(0)
											m.G0 = v10 + int32(672)
											return v212
										} else {
											v173 = F___pthread_mutex_lock(m, int32(27406472))
											mBase = m.M
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 60, 4)))
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
											if v175 == int32(0) {
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
												v181 = F__Z10read_textsPKcS0_PPPS0_(m, v178, v174+int32(4))
												mBase = m.M
												v182 = m.ExcPending
												if v182 != 0 {
													return int32(0)
												} else {
													v184 = F___pthread_mutex_unlock(m, int32(27406472))
													mBase = m.M
													if v181 == int32(0) {
														v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4))) = v200 + int32(1)
														v212 = int32(0)
														m.G0 = v10 + int32(672)
														return v212
													} else {
														v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v187
														v189 = int32(1)
														F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v189, int32(1105), int32(8909179), v10+int32(16))
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
															return int32(0)
														} else {
															v212 = v189
															m.G0 = v10 + int32(672)
															return v212
														}
													}
												}
											} else {
												v198 = F___pthread_mutex_unlock(m, int32(27406472))
												mBase = m.M
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4))) = v200 + int32(1)
												v212 = int32(0)
												m.G0 = v10 + int32(672)
												return v212
											}
										}
									} else {
										v135 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))) = uint8(v135)
										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 572, 4)))
										F_my_free(m, v137)
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v145 = m.ExcPending
											if v145 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v166 = v84
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v166
											v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 60, 4)))
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
											if v171 != 0 {
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4))) = v200 + int32(1)
												v212 = int32(0)
												m.G0 = v10 + int32(672)
												return v212
											} else {
												v173 = F___pthread_mutex_lock(m, int32(27406472))
												mBase = m.M
												v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 60, 4)))
												v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
												if v175 == int32(0) {
													v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
													v181 = F__Z10read_textsPKcS0_PPPS0_(m, v178, v174+int32(4))
													mBase = m.M
													v182 = m.ExcPending
													if v182 != 0 {
														return int32(0)
													} else {
														v184 = F___pthread_mutex_unlock(m, int32(27406472))
														mBase = m.M
														if v181 == int32(0) {
															v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4))) = v200 + int32(1)
															v212 = int32(0)
															m.G0 = v10 + int32(672)
															return v212
														} else {
															v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v187
															v189 = int32(1)
															F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, v189, int32(1105), int32(8909179), v10+int32(16))
															mBase = m.M
															v196 = m.ExcPending
															if v196 != 0 {
																return int32(0)
															} else {
																v212 = v189
																m.G0 = v10 + int32(672)
																return v212
															}
														}
													}
												} else {
													v198 = F___pthread_mutex_unlock(m, int32(27406472))
													mBase = m.M
													v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3700, 4))) = v200 + int32(1)
													v212 = int32(0)
													m.G0 = v10 + int32(672)
													return v212
												}
											}
										}
									}
								} else {
									v87 = v10 + int32(44)
									v89 = int32(512)
									base.MemoryFill(m, v87, int32(0), v89)
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 556, 4))) = v91
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(16060348)
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 560, 4))) = v95
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 564, 4))) = v97
									v100 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v87, v89, v91, v95, v97)
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
										v113 = int32(m.ExcTag)
										v114 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))))
										if v117 == int32(1) {
											v120 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))) = uint8(v120)
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 572, 4)))
											F_my_free(m, v122)
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v130 = m.ExcPending
												if v130 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v113)
													m.ExcVals[0] = uint64(v114)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v113)
												m.ExcVals[0] = uint64(v114)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v87
										F_my_error(m, int32(1649), int32(0), v10+int32(32))
										mBase = m.M
										v108 = m.ExcPending
										if v108 != 0 {
											v113 = int32(m.ExcTag)
											v114 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))))
											if v117 == int32(1) {
												v120 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))) = uint8(v120)
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 572, 4)))
												F_my_free(m, v122)
												mBase = m.M
												v124 = m.ExcPending
												if v124 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v130 = m.ExcPending
													if v130 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v113)
														m.ExcVals[0] = uint64(v114)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												{
													m.ExcTag = uint32(v113)
													m.ExcVals[0] = uint64(v114)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											v150 = int32(1)
											v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))))
											if v151 != v150 {
												v212 = v150
												m.G0 = v10 + int32(672)
												return v212
											} else {
												v154 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 588, 1))) = uint8(v154)
												v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 572, 4)))
												F_my_free(m, v156)
												mBase = m.M
												v158 = m.ExcPending
												if v158 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v164 = m.ExcPending
													if v164 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v212 = v150
													m.G0 = v10 + int32(672)
													return v212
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
		v212 = int32(0)
		m.G0 = v10 + int32(672)
		return v212
	}
}
func F__ZL12create_pointPc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16766468)
	return l0
}
func F__ZL12do_auth_onceP3THDPK25st_mysql_const_lex_stringP9MPVIO_EXT(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v119 int64
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127, v127__h uint64
	_, _ = v127, v127__h
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v184 int64
	_ = v184
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int64
	_ = v215
	var v220 int32
	_ = v220
	v11 = m.G0
	v13 = v11 - int32(608)
	m.G0 = v13
	if l0 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v13 + int32(608)
	return v220
L2:
	;
	v195 = v13 + int32(16)
	base.MemoryFill(m, v195, int32(0), int32(84))
	goto L54
L3:
	;
	v29 = F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m, l0, l1, int32(7))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 1))))
	if v15 != 0 {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18561952, 0, 4)))
	if base.B2i32(v16 != v18)&base.B2i32(v16 != int32(8660399)) != 0 {
		goto L3
	} else {
		goto L8
	}
L7:
	;
	goto L6
L8:
	;
	v23 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1076, 4))) = v23
	goto L2
L9:
	;
	return int32(0)
L10:
	;
	v33 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1076, 4))) = v29
	if v29 == v33 {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	switch v41>>(uint(int32(8))%32) - int32(1) {
	case 0:
		goto L13
	case 1:
		goto L14
	default:
		v186 = int32(-1)
		goto L12
	}
L12:
	;
	F__Z13plugin_unlockP3THDP13st_plugin_int(m, l0, v29)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L9
	} else {
		goto L53
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(0)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v53
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v55
	v58 = v13 + int32(32)
	v60 = l2 + int32(28)
	goto L18
L14:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32, int32) int32)(m, l2, l2+int32(12))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v186 = v49
	goto L12
L16:
	;
	v88 = v13 + int32(81)
	v90 = l2 + int32(541)
	goto L27
L17:
	;
	goto L16
L18:
	;
	v63 = v58
	v64 = v60
	v65 = int32(48)
	goto L21
L20:
	;
	v81 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v81)
	goto L17
L21:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v67)
	if v67 == int32(0) {
		goto L17
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	v71 = int32(1)
	v72 = v63 + v71
	v76 = v65 - v71
	if v76 != 0 {
		v63 = v72
		v64 = v64 + v71
		v65 = v76
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1056, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 596, 4))) = v117
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1060, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 600, 8))) = v119
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	v124 = m.T0[v123].(func(*base.Module, int32, int32) int32)(m, l2, v13+int32(16))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L9
	} else {
		goto L34
	}
L26:
	;
	goto L25
L27:
	;
	v93 = v88
	v94 = v90
	v95 = int32(511)
	goto L30
L29:
	;
	v111 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v111)
	goto L26
L30:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))) = uint8(v97)
	if v97 == int32(0) {
		goto L26
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	v101 = int32(1)
	v102 = v93 + v101
	v106 = v95 - v101
	if v106 != 0 {
		v93 = v102
		v94 = v94 + v101
		v95 = v106
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v127, v127__h = base.Simd_p_v128_load(m, v13, int32(16))
	base.Simd_p_v128_store(m, l2, int32(12), v127, v127__h)
	goto L37
L35:
	;
	goto L46
L36:
	;
	goto L35
L37:
	;
	v132 = v60
	v133 = v58
	v134 = int32(512)
	goto L40
L39:
	;
	v150 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))) = uint8(v150)
	goto L36
L40:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))) = uint8(v136)
	if v136 == int32(0) {
		goto L36
	} else {
		goto L42
	}
L41:
	;
	goto L39
L42:
	;
	v140 = int32(1)
	v141 = v132 + v140
	v145 = v134 - v140
	if v145 != 0 {
		v132 = v141
		v133 = v133 + v140
		v134 = v145
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 596, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1056, 4))) = v182
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 600, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1060, 8))) = v184
	v186 = v124
	goto L12
L45:
	;
	goto L44
L46:
	;
	v158 = v90
	v159 = v88
	v160 = int32(512)
	goto L49
L48:
	;
	v176 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))) = uint8(v176)
	goto L45
L49:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))) = uint8(v162)
	if v162 == int32(0) {
		goto L45
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	v166 = int32(1)
	v167 = v158 + v166
	v171 = v160 - v166
	if v171 != 0 {
		v158 = v167
		v159 = v159 + v166
		v160 = v171
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	v220 = v186
	goto L1
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 36, 4))) = int32(1)
	goto L55
L55:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1068, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 7160, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 8, 4)))
	F__Z15inc_host_errorsPKcP11Host_errors(m, v203, v195)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v220 = v208
	goto L1
L57:
	;
	v214 = int32(m.ExcTag)
	v215 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	{
		m.ExcTag = uint32(v214)
		m.ExcVals[0] = uint64(v215)
		m.ExcPending = 1
	}
	goto L9
L58:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v206
	v208 = int32(0)
	F_my_error(m, int32(1524), v208, v13)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	goto L56
}
func F__ZL12fts_ptr2_cmpPKvS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if base.Ui32(v5) < base.Ui32(v7) {
		v10 = int32(-1)
	} else {
		v10 = base.B2i32(base.Ui32(v7) < base.Ui32(v5))
	}
	return v10
}
func F__ZL12reap_pluginsv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	v1 = int32(0)
	v7 = m.G0
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27479216, 0, 1))))
	if v9 == v1 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v7
	return
L2:
	;
	v13 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27479216, 0, 1))) = uint8(v13)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27478416, 0, 4)))
	v23 = v7 - (v16<<(uint(int32(2))%32)+int32(19))&int32(-16)
	m.G0 = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v13
	v31 = v23 + int32(4)
	v33 = v1
	goto L3
L3:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33<<(uint(int32(2))%32))), 16828368, 4)))
	v39 = v37 << (uint(int32(6)) % 32)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(27478460))), 0, 4)))
	if v42 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v86 = F___pthread_mutex_unlock(m, int32(27478212))
	mBase = m.M
	v88 = v77 - int32(4)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if v89 != 0 {
		goto L19
	} else {
		goto L20
	}
L5:
	;
	v44 = v39 + int32(27478448)
	v46 = int32(0)
	v48 = v31
	goto L8
L6:
	;
	v77 = v31
	goto L7
L7:
	;
	v82 = v33 + int32(1)
	if v82 != int32(12) {
		v31 = v77
		v33 = v82
		goto L3
	} else {
		goto L18
	}
L8:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	if base.Ui32(v46) < base.Ui32(v53) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v77 = v70
	goto L7
L10:
	;
	v72 = v46 + int32(1)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	if base.Ui32(v72) < base.Ui32(v73) {
		v46 = v72
		v48 = v70
		goto L8
	} else {
		goto L17
	}
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
	if v61 != int32(2) {
		v70 = v48
		goto L10
	} else {
		goto L15
	}
L12:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v46*int32(12))), 8, 4)))
	v60 = v59
	goto L14
L13:
	;
	v60 = int32(0)
	goto L14
L14:
	;
	goto L11
L15:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 28, 4)))
	if v64 != 0 {
		v70 = v48
		goto L10
	} else {
		goto L16
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v60
	v70 = v48 + int32(4)
	goto L10
L17:
	;
	goto L9
L18:
	;
	goto L4
L19:
	;
	v92 = v89
	v93 = v77 - int32(8)
	goto L22
L20:
	;
	goto L21
L21:
	;
	v111 = F___pthread_mutex_lock(m, int32(27478212))
	mBase = m.M
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if v112 == int32(0) {
		goto L1
	} else {
		goto L27
	}
L22:
	;
	F__ZL19plugin_deinitializeP13st_plugin_intb(m, v92, int32(1))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L21
L24:
	;
	return
L25:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	if v101 != 0 {
		v92 = v101
		v93 = v93 - int32(4)
		goto L22
	} else {
		goto L26
	}
L26:
	;
	goto L23
L27:
	;
	v117 = v112
	v118 = v77 - int32(8)
	goto L28
L28:
	;
	F__ZL10plugin_delP13st_plugin_intj(m, v117, int32(0))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L24
	} else {
		goto L30
	}
L29:
	;
	goto L1
L30:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	if v126 != 0 {
		v117 = v126
		v118 = v118 - int32(4)
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
}

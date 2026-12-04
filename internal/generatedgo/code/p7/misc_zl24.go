package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL24check_collation_not_nullP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	v9 = m.G0
	v11 = v9 - int32(672)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v13 == int32(0) {
		v183 = int32(0)
		m.G0 = v11 + int32(672)
		return v183
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1888, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v13)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4)))
			v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v20)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v26 == int32(0) {
					v30 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 568, 4))) = v30
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 560, 8))) = int64(343597383760)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 2))) = uint16(v30)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 552, 4))) = v37
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4))) = v11 + int32(576)
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 148, 4)))
					v47 = m.T0[v46].(func(*base.Module, int32, int32) int32)(m, v42, v11+int32(552))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						v94 = int32(m.ExcTag)
						v95 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
						if v98 == int32(1) {
							v101 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v101)
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
							F_my_free(m, v103)
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v94)
									m.ExcVals[0] = uint64(v95)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v94)
								m.ExcVals[0] = uint64(v95)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v47 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = int32(0)
							v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
							if v155 != int32(1) {
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
								if v174 == int32(0) {
									v183 = int32(0)
									m.G0 = v11 + int32(672)
									return v183
								} else {
									v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
									v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 348, 4)))
									v180 = m.T0[v179].(func(*base.Module, int32) int32)(m, v174)
									mBase = m.M
									v181 = m.ExcPending
									if v181 != 0 {
										return int32(0)
									} else {
										v183 = v180
										m.G0 = v11 + int32(672)
										return v183
									}
								}
							} else {
								v158 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v158)
								v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
								F_my_free(m, v160)
								mBase = m.M
								v162 = m.ExcPending
								if v162 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v168 = m.ExcPending
									if v168 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
									if v174 == int32(0) {
										v183 = int32(0)
										m.G0 = v11 + int32(672)
										return v183
									} else {
										v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
										v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 348, 4)))
										v180 = m.T0[v179].(func(*base.Module, int32) int32)(m, v174)
										mBase = m.M
										v181 = m.ExcPending
										if v181 != 0 {
											return int32(0)
										} else {
											v183 = v180
											m.G0 = v11 + int32(672)
											return v183
										}
									}
								}
							}
						} else {
							v54 = v11 + int32(28)
							v56 = int32(512)
							base.MemoryFill(m, v54, int32(0), v56)
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v58
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = int32(16060348)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 544, 4))) = v62
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 4))) = v64
							v67 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v54, v56, v58, v62, v64)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								v94 = int32(m.ExcTag)
								v95 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
								if v98 == int32(1) {
									v101 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v101)
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
									F_my_free(m, v103)
									mBase = m.M
									v105 = m.ExcPending
									if v105 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v111 = m.ExcPending
										if v111 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v94)
											m.ExcVals[0] = uint64(v95)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v94)
										m.ExcVals[0] = uint64(v95)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v73 = F_get_charset_by_name(m, v54, v17<<(uint(int32(7))%32)&int32(1024))
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									v94 = int32(m.ExcTag)
									v95 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
									if v98 == int32(1) {
										v101 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v101)
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
										F_my_free(m, v103)
										mBase = m.M
										v105 = m.ExcPending
										if v105 != 0 {
											m.ExcPending = 0
											m.G0 = v11
											F__ZSt9terminatev(m)
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v94)
												m.ExcVals[0] = uint64(v95)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v94)
											m.ExcVals[0] = uint64(v95)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v73
									if v73 != 0 {
										v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
										if v155 != int32(1) {
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
											if v174 == int32(0) {
												v183 = int32(0)
												m.G0 = v11 + int32(672)
												return v183
											} else {
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
												v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 348, 4)))
												v180 = m.T0[v179].(func(*base.Module, int32) int32)(m, v174)
												mBase = m.M
												v181 = m.ExcPending
												if v181 != 0 {
													return int32(0)
												} else {
													v183 = v180
													m.G0 = v11 + int32(672)
													return v183
												}
											}
										} else {
											v158 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v158)
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
											F_my_free(m, v160)
											mBase = m.M
											v162 = m.ExcPending
											if v162 != 0 {
												m.ExcPending = 0
												m.G0 = v11
												F__ZSt9terminatev(m)
												mBase = m.M
												v168 = m.ExcPending
												if v168 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
												if v174 == int32(0) {
													v183 = int32(0)
													m.G0 = v11 + int32(672)
													return v183
												} else {
													v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
													v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 348, 4)))
													v180 = m.T0[v179].(func(*base.Module, int32) int32)(m, v174)
													mBase = m.M
													v181 = m.ExcPending
													if v181 != 0 {
														return int32(0)
													} else {
														v183 = v180
														m.G0 = v11 + int32(672)
														return v183
													}
												}
											}
										}
									} else {
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
										m.T0[v81].(func(*base.Module, int32, int32))(m, v11+int32(664), v11+int32(24))
										mBase = m.M
										v83 = m.ExcPending
										if v83 != 0 {
											v94 = int32(m.ExcTag)
											v95 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v11
											v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
											if v98 == int32(1) {
												v101 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v101)
												v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
												F_my_free(m, v103)
												mBase = m.M
												v105 = m.ExcPending
												if v105 != 0 {
													m.ExcPending = 0
													m.G0 = v11
													F__ZSt9terminatev(m)
													mBase = m.M
													v111 = m.ExcPending
													if v111 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v94)
														m.ExcVals[0] = uint64(v95)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												{
													m.ExcTag = uint32(v94)
													m.ExcVals[0] = uint64(v95)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 664, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v84
											F_my_error(m, int32(1273), int32(0), v11)
											mBase = m.M
											v89 = m.ExcPending
											if v89 != 0 {
												v94 = int32(m.ExcTag)
												v95 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v11
												v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
												if v98 == int32(1) {
													v101 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v101)
													v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
													F_my_free(m, v103)
													mBase = m.M
													v105 = m.ExcPending
													if v105 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v111 = m.ExcPending
														if v111 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v94)
															m.ExcVals[0] = uint64(v95)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													{
														m.ExcTag = uint32(v94)
														m.ExcVals[0] = uint64(v95)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												v136 = int32(1)
												v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))))
												if v137 != v136 {
													v183 = v136
													m.G0 = v11 + int32(672)
													return v183
												} else {
													v140 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 572, 1))) = uint8(v140)
													v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 4)))
													F_my_free(m, v142)
													mBase = m.M
													v144 = m.ExcPending
													if v144 != 0 {
														m.ExcPending = 0
														m.G0 = v11
														F__ZSt9terminatev(m)
														mBase = m.M
														v150 = m.ExcPending
														if v150 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v183 = v136
														m.G0 = v11 + int32(672)
														return v183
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
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 132, 4)))
					v116 = m.T0[v115].(func(*base.Module, int32) int64)(m, v113)
					mBase = m.M
					v117 = m.ExcPending
					if v117 != 0 {
						return int32(0)
					} else {
						v120 = F_get_charset(m, base.I32_wrap_i64(v116), int32(0))
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v120
							if v120 != 0 {
								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
								if v174 == int32(0) {
									v183 = int32(0)
									m.G0 = v11 + int32(672)
									return v183
								} else {
									v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
									v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 348, 4)))
									v180 = m.T0[v179].(func(*base.Module, int32) int32)(m, v174)
									mBase = m.M
									v181 = m.ExcPending
									if v181 != 0 {
										return int32(0)
									} else {
										v183 = v180
										m.G0 = v11 + int32(672)
										return v183
									}
								}
							} else {
								v125 = v11 + int32(576)
								v127 = F_longlong10_to_str(m, base.I64_extend32_s(v116), v125, int32(-10))
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v125
								F_my_error(m, int32(1273), int32(0), v11+int32(16))
								mBase = m.M
								v134 = m.ExcPending
								if v134 != 0 {
									return int32(0)
								} else {
									v183 = int32(1)
									m.G0 = v11 + int32(672)
									return v183
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL24create_json_schema_constP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(280))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v16)
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v18
			v20 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 8))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16747804)
		} else {
		}
		return v6
	}
}
func F__ZL24get_table_engine_for_i_sP3THDPcP10TABLE_LISTPK25st_mysql_const_lex_stringS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	v7 = m.G0
	v9 = v7 - int32(528)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 524, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 520, 4))) = l1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	if v15 != int32(1286) {
		m.G0 = v9 + int32(528)
		return
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
		v23 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v9, int32(511), v19, v20, int32(27401568), int32(0))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return
		} else {
			v28 = F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string(m, l0, v9, v9+int32(520), int32(0))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				if v28 != int32(1) {
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 520, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v32
				}
				m.G0 = v9 + int32(528)
				return
			}
		}
	}
}
func F__ZL24row_merge_write_fts_wordP16fts_psort_insertP20fts_tokenizer_word_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	var v56 int64
	_ = v56
	var v58 int64
	_ = v58
	var v61 int64
	_ = v61
	var v63 int64
	_ = v63
	var v65 int64
	_ = v65
	var v67 int64
	_ = v67
	var v90 int64
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int64
	_ = v202
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v223 int64
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	v11 = m.G0
	v13 = v11 - int32(208)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(8))), 0, 4)))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = v15
	v28 = int32(0)
	goto L4
L2:
	;
	v239 = v15
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(8))), 0, 4))) = int32(0)
	m.G0 = v13 + int32(208)
	return
L4:
	;
	v29 = int32(4)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v29)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v31
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 1))))
	v40 = int32(254)
	v41 = v39 & v40
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 1))) = uint8(v41)
	v44 = v32 + v33*v28
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	v47 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 4))) = v47
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 1))))
	v51 = v49 & v40
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 1))) = uint8(v51)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = v13
	v54 = int64(56)
	v56 = int64(65280)
	v58 = int64(40)
	v61 = int64(16711680)
	v63 = int64(24)
	v65 = int64(4278190080)
	v67 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v45<<(uint(v54)%64) | v45&v56<<(uint(v58)%64) | (v45&v61<<(uint(v63)%64) | v45&v65<<(uint(v67)%64)) | (int64(base.Ui64(v45)>>(uint(v67)%64))&v65 | int64(base.Ui64(v45)>>(uint(v63)%64))&v61 | (int64(base.Ui64(v45)>>(uint(v58)%64))&v56 | int64(base.Ui64(v45)>>(uint(v54)%64))))
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 8)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 84, 1))))
	v94 = v92 & v40
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 84, 1))) = uint8(v94)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 88, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 80, 4))) = v13 + int32(144)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 8))) = v90<<(uint(v54)%64) | v90&v56<<(uint(v58)%64) | (v90&v61<<(uint(v63)%64) | v90&v65<<(uint(v67)%64)) | (int64(base.Ui64(v90)>>(uint(v67)%64))&v65 | int64(base.Ui64(v90)>>(uint(v63)%64))&v61 | (int64(base.Ui64(v90)>>(uint(v58)%64))&v56 | int64(base.Ui64(v90)>>(uint(v54)%64))))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 104, 1))))
	v141 = v139 & v40
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 104, 1))) = uint8(v141)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 108, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 100, 4))) = v13 + int32(140)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 140, 4))) = int32(base.Ui32((v137^base.I32_rotr(v137, int32(16)))&int32(-16711936))>>(uint(v47)%32)) ^ base.I32_rotr(v137, v47)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 124, 1))))
	v164 = v162 & v40
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 124, 1))) = uint8(v164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 120, 4))) = v160
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 128, 4))) = v159
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v170 = F__ZN7BtrBulk6insertEP8dtuple_tm(m, v168, v34, int32(0))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v239 = v229
	goto L3
L6:
	;
	return
L7:
	;
	if v170 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	base.MemoryFill(m, v13, int32(0), int32(140))
	v175 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v13)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	if v212 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 4))) = int32(8923635)
	goto L12
L12:
	;
	v181 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v175, v13+int32(144))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	F__ZN2ib5errorD2Ev(m, v175)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L6
	} else {
		goto L20
	}
L14:
	;
	v201 = int32(m.ExcTag)
	v202 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZN2ib5errorD2Ev(m, v175)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L6
	} else {
		goto L19
	}
L15:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 16, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 140, 4))) = v186
	v190 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v181, v13+int32(140))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 4))) = int32(8919635)
	v196 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v190, v13+int32(144))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v198 = F__ZN2ib6loggerlsE7dberr_t(m, v196, v170)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	goto L13
L19:
	;
	{
		m.ExcTag = uint32(v201)
		m.ExcVals[0] = uint64(v202)
		m.ExcPending = 1
	}
	goto L6
L20:
	;
	goto L10
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4))) = int32(0)
	v228 = v28 + int32(1)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+int32(8))), 0, 4)))
	if base.Ui32(v228) < base.Ui32(v232) {
		v24 = v229
		v28 = v228
		goto L4
	} else {
		goto L25
	}
L22:
	;
	F_dlfree(m, v212)
	mBase = m.M
	goto L21
L23:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v216 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v220 = F_malloc_usable_size(m, v212)
	mBase = m.M
	v223 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v220))
	goto L22
L25:
	;
	goto L5
}
func F__ZL24server_mpvio_read_packetP13st_plugin_vioPPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v94 int64
	_ = v94
	var v97 int64
	_ = v97
	var v101 int64
	_ = v101
	var v105 int64
	_ = v105
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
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
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int64
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int64
	_ = v198
	var v203 int64
	_ = v203
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int64
	_ = v231
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v277 int64
	_ = v277
	var v289 int64
	_ = v289
	var v295 int64
	_ = v295
	var v298 int64
	_ = v298
	var v309 int64
	_ = v309
	var v317 int64
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int64
	_ = v443
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	v13 = m.G0
	v15 = v13 - int32(432)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4)))
	if v17 == int32(2) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v15 + int32(432)
	return v528
L2:
	;
	v512 = int32(-1)
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4)))
	if v513 != int32(1) {
		v528 = v512
		goto L1
	} else {
		goto L130
	}
L3:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 7160, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v457
	v459 = F_strlen(m, v457)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v459
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 4)))
	v463 = v461 * int32(24)
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 132, 4)))
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463+v465)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v467
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 132, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469+v463)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v471
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 20, 4)))
	goto L123
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v23 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v69 = F_my_net_read_packet(m, v65+int32(576), int32(0))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L12
	} else {
		goto L17
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4))) = int32(1)
	v28 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v28
	v452 = v28
	goto L3
L8:
	;
	goto L9
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1096, 4)))
	if v31 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v59 = int32(0)
	v61 = F__ZL25server_mpvio_write_packetP13st_plugin_vioPKhi(m, l0, v59, v59)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L12
	} else {
		goto L15
	}
L11:
	;
	v35 = F_strlen(m, v23)
	mBase = m.M
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1088, 8)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v23, v35, base.I32_wrap_i64(v36), base.I32_wrap_i64(int64(base.Ui64(v36)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	if v45 != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v49 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1100, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1096, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v52
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 4))) = v54 + v49
	v452 = v51
	goto L3
L15:
	;
	if v61 != 0 {
		goto L2
	} else {
		goto L16
	}
L16:
	;
	goto L6
L17:
	;
	if v69 == int32(-1) {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 4))) = v73 + int32(1)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	if v73 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 572, 1))))
	if v81 != int32(1) {
		v452 = int32(0)
		goto L3
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 592, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v449
	v452 = v69
	goto L3
L22:
	;
	if base.Ui32(v69) < base.Ui32(int32(6)) {
		goto L2
	} else {
		goto L23
	}
L23:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 592, 4)))
	v87 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 2))))
	if v87&int64(512) == int64(0) {
		v105 = v87
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 7192, 8)))
	v108 = v107 & v105
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 7192, 8))) = v108
	if v108&int64(2048) != int64(0) {
		goto L2
	} else {
		goto L30
	}
L25:
	;
	if base.Ui32(v69) < base.Ui32(int32(32)) {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	v94 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 2, 2))))
	v97 = v94<<(uint(int64(16))%64) | v87
	if base.I32_wrap_i64(v87)&int32(1) != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v105 = v97
	goto L24
L28:
	;
	goto L29
L29:
	;
	v101 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 28, 4))))
	v105 = v101<<(uint(int64(32))%64) | v97
	goto L24
L30:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397916, 0, 1))))
	if v115 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 658, 1))))
	if v150&int32(12) != 0 {
		goto L40
	} else {
		goto L41
	}
L32:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 576, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 128, 4)))
	if base.Ui32(int32(-4)) < base.Ui32(v119-int32(5)) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v125 = v15 + int32(32)
	base.MemoryFill(m, v125, int32(0), int32(84))
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 60, 4))) = int32(1)
	goto L35
L35:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 7160, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4)))
	F__Z15inc_host_errorsPKcP11Host_errors(m, v133, v125)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v145 = int32(m.ExcTag)
	v146 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	{
		m.ExcTag = uint32(v145)
		m.ExcVals[0] = uint64(v146)
		m.ExcPending = 1
	}
	goto L12
L38:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 3764, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 3764, 4))) = v136 + int32(1)
	v141 = int32(0)
	F_my_error(m, int32(3159), v141, v141)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	goto L2
L40:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 7128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v153
	if v150&int32(8) != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 592, 4)))
	if v105&int64(512) != int64(0) {
		goto L51
	} else {
		goto L52
	}
L43:
	;
	v159 = int32(1129)
	goto L45
L44:
	;
	v159 = int32(1130)
	goto L45
L45:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403360, 0, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v163) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v166 = int32(64)
	goto L48
L47:
	;
	v166 = int32(0)
	goto L48
L48:
	;
	F_my_error(m, v159, v166, v15)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L12
	} else {
		goto L49
	}
L49:
	;
	goto L2
L50:
	;
	if base.Ui32(v192+v69+int32(2)) <= base.Ui32(v193) {
		goto L2
	} else {
		goto L56
	}
L51:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 7200, 4))) = v174
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 8, 1))))
	v177 = F__Z23thd_init_client_charsetP3THDj(m, v77, v176)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L12
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 2, 2))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+int32(4))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 7200, 4))) = v182 | v185<<(uint(int32(16))%32)
	v192 = v169
	v193 = v169 + int32(5)
	goto L50
L54:
	;
	if v177 != 0 {
		goto L2
	} else {
		goto L55
	}
L55:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 592, 4)))
	v192 = v179
	v193 = v179 + int32(32)
	goto L50
L56:
	;
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 7192, 8)))
	if v198&int64(256) != int64(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1880, 8))) = v203 | int64(8)
	goto L59
L58:
	;
	goto L59
L59:
	;
	if v198&int64(1024) != int64(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2180, 4))) = v211
	goto L62
L61:
	;
	goto L62
L62:
	;
	if v198&int64(8192) == int64(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v226 = F_strlen(m, v193)
	mBase = m.M
	v227 = v226 + v193
	goto L66
L64:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397840, 0, 1))))
	if v218&int32(1) == int32(0) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 648, 4))) = v77 + int32(10340)
	goto L63
L66:
	;
	v229 = v227 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 428, 4))) = v229
	v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 7192, 8)))
	if v231&int64(32768) == int64(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 592, 4)))
	if base.Ui32(v339+v69) < base.Ui32(v333+v334+base.B2i32(v331 != int32(0))) {
		goto L2
	} else {
		goto L96
	}
L68:
	;
	v237 = F_strlen(m, v229)
	mBase = m.M
	if v231&int64(8) == int64(0) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	if v231&int64(2097152) == int64(0) {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	v245 = int32(0)
	goto L73
L72:
	;
	v245 = v229 + v237 + int32(1)
	goto L73
L73:
	;
	v331 = v245
	v333 = v229
	v334 = v237
	goto L67
L74:
	;
	v251 = v227 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 428, 4))) = v251
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 1, 1))))
	if v231&int64(8) == int64(0) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L76
L76:
	;
	v262 = v15 + int32(428)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 592, 4)))
	v265 = v263 + v69 - v229
	if v265 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L77:
	;
	v260 = int32(0)
	goto L79
L78:
	;
	v260 = v251 + v254
	goto L79
L79:
	;
	v331 = v260
	v333 = v251
	v334 = v254
	goto L67
L80:
	;
	if base.Ui64(base.I64_extend_i32_u(v69)) < base.Ui64(v317) {
		goto L2
	} else {
		goto L94
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = int32(0)
	v317 = int64(0)
	goto L80
L82:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
	if base.Ui32(v271) <= base.Ui32(int32(250)) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v270 + int32(1)
	v277 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
	v317 = v277
	goto L80
L84:
	;
	goto L85
L85:
	;
	switch v271 - int32(251) {
	case 0:
		goto L89
	case 1:
		goto L88
	case 2:
		goto L87
	default:
		goto L86
	}
L86:
	;
	if base.Ui32(v265) < base.Ui32(int32(9)) {
		goto L81
	} else {
		goto L92
	}
L87:
	;
	if base.Ui32(v265) < base.Ui32(int32(4)) {
		goto L81
	} else {
		goto L91
	}
L88:
	;
	if base.Ui32(v265) < base.Ui32(int32(3)) {
		goto L81
	} else {
		goto L90
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v270 + int32(1)
	v317 = int64(4294967295)
	goto L80
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v270 + int32(3)
	v289 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 1, 2))))
	v317 = v289
	goto L80
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v270 + int32(4)
	v295 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 1, 2))))
	v298 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+int32(3))), 0, 1))))
	v317 = v295 | v298<<(uint(int64(16))%64)
	goto L80
L92:
	;
	if v271 != int32(254) {
		goto L81
	} else {
		goto L93
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v270 + int32(9)
	v309 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 1, 8)))
	v317 = v309
	goto L80
L94:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 428, 4)))
	if v320 == int32(0) {
		goto L2
	} else {
		goto L95
	}
L95:
	;
	v323 = base.I32_wrap_i64(v317)
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 7192, 1))))
	v331 = (v320 + v323) & (v325 << (uint(int32(28)) % 32) >> (uint(int32(31)) % 32))
	v333 = v320
	v334 = v323
	goto L67
L96:
	;
	if v331 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2484, 4)))
	v369 = F__ZNK3THD15copy_with_errorEPK15charset_info_stP19st_mysql_lex_stringS2_PKcm(m, v77, v365, l0+int32(1080), v368, v360, v363)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L12
	} else {
		goto L104
	}
L98:
	;
	v360 = int32(8953159)
	v363 = int32(0)
	goto L97
L99:
	;
	goto L100
L100:
	;
	v345 = F_strlen(m, v331)
	mBase = m.M
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2484, 4)))
	v347 = v331 + v345
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 104, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 8, 4)))
	v351 = m.T0[v350].(func(*base.Module, int32, int32, int32, int32) int32)(m, v346, v331, v347, int32(202))
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L12
	} else {
		goto L101
	}
L101:
	;
	if base.Ui32(v345) < base.Ui32(v351) {
		v360 = v331
		v363 = v345
		goto L97
	} else {
		goto L102
	}
L102:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2484, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 104, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 8, 4)))
	v358 = m.T0[v357].(func(*base.Module, int32, int32, int32, int32) int32)(m, v354, v331, v347, int32(202))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L12
	} else {
		goto L103
	}
L103:
	;
	v360 = v331
	v363 = v358
	goto L97
L104:
	;
	if v369 != 0 {
		goto L2
	} else {
		goto L105
	}
L105:
	;
	v372 = v15 + int32(32)
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2484, 4)))
	v384 = F_my_convert(m, v372, int32(384), v377, v193, v229+(v193^int32(-1)), v381, v15+int32(28))
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L12
	} else {
		goto L107
	}
L106:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18556464, 0, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 104, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 92, 4)))
	v414 = m.T0[v413].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v406, v403, v403+v404, v409, v15+int32(16))
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L12
	} else {
		goto L111
	}
L107:
	;
	if base.Ui32(v384) < base.Ui32(int32(2)) {
		v403 = v372
		v404 = v384
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))))
	if v388 != int32(39) {
		v403 = v372
		v404 = v384
		goto L106
	} else {
		goto L109
	}
L109:
	;
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+v15+int32(31))), 0, 1))))
	if v394 != int32(39) {
		v403 = v372
		v404 = v384
		goto L106
	} else {
		goto L110
	}
L110:
	;
	v403 = v15 + int32(32) | int32(1)
	v404 = v384 - int32(2)
	goto L106
L111:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v417 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 1))) = uint8(v417)
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 7160, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 4, 4)))
	F_my_free(m, v420)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L12
	} else {
		goto L112
	}
L112:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414696, 0, 4)))
	v427 = F_my_strndup(m, v403, v416-v403, int32(16))
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L12
	} else {
		goto L113
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 4, 4))) = v427
	if v427 == int32(0) {
		goto L2
	} else {
		goto L114
	}
L114:
	;
	v432 = int32(16786520)
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 100, 4)))
	if v434 == v435 {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4))) = int32(0)
	goto L2
L116:
	;
	goto L115
L117:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 4, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 104, 4)))
	if v437 == v438 {
		goto L116
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	v441 = v77 + int32(5216)
	v442 = F___pthread_mutex_lock(m, v441)
	mBase = m.M
	v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 100, 8))) = v443
	v445 = F___pthread_mutex_unlock(m, v441)
	mBase = m.M
	goto L116
L120:
	;
	goto L119
L121:
	;
	v528 = v452
	goto L1
L122:
	;
	goto L121
L123:
	;
	v478 = l0 + int32(28)
	v479 = v475
	v480 = int32(512)
	goto L126
L125:
	;
	v496 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 1))) = uint8(v496)
	goto L122
L126:
	;
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 1))) = uint8(v482)
	if v482 == int32(0) {
		goto L122
	} else {
		goto L128
	}
L127:
	;
	goto L125
L128:
	;
	v486 = int32(1)
	v487 = v478 + v486
	v491 = v480 - v486
	if v491 != 0 {
		v478 = v487
		v479 = v479 + v486
		v480 = v491
		goto L126
	} else {
		goto L129
	}
L129:
	;
	goto L127
L130:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 16248, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 556, 4)))
	if v518 == int32(5) {
		v528 = v512
		goto L1
	} else {
		goto L131
	}
L131:
	;
	v522 = int32(0)
	F_my_error(m, int32(1043), v522, v522)
	mBase = m.M
	v525 = m.ExcPending
	if v525 != 0 {
		goto L12
	} else {
		goto L132
	}
L132:
	;
	v528 = v512
	goto L1
}
func F__ZL24trans_xa_get_backup_lockP3THDP11MDL_request(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v5 = int32(8953159)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, l1, int32(0), v5, v5, int32(13), int32(2), int32(8706244), int32(533))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
		v19 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, l0+int32(296), l1, base.F64_convert_i32_u(v17))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v19 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4))) = l1
			} else {
			}
			return v19
		}
	}
}

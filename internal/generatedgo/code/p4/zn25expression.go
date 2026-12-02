package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN25Expression_cache_tmptable4initEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int64
	_ = v84
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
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
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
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
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(16948616)
	v18 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 1))) = uint8(v18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v2
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16948528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v25 == v2 {
		m.G0 = v9 + int32(32)
		return
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
		v29 = m.G1
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(372))), 0, 4)))
		v34 = F_thd_alloc(m, v32, int32(8))
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v34 != 0 {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = v28
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v42
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				if v11 == v45 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v34
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v34
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v49 + int32(1)
			} else {
			}
			v55 = l0 + int32(8)
			v56 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 72, 4))) = v56
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 64, 8))) = int64(0)
			v60, v60__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v55, int32(80), v60, v60__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 104, 4))) = v56
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 96, 4))) = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 113, 2))) = uint16(v56)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 109, 2))) = uint16(v56)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 28, 4))) = int32(8642653)
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v74
			v76 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 122, 1))) = uint8(v76)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v74
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v81 = int32(0)
			v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 1904, 8)))
			v92 = F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb(m, v80, v55, v73, v81, v81, v76, v84&int64(-4294971393)|int64(4096), int64(-1), v9, v76, v81)
			mBase = m.M
			v93 = m.ExcPending
			if v93 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v92
				if v92 == int32(0) {
					m.G0 = v9 + int32(32)
					return
				} else {
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
					v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 727, 1))))
					if v98 != 0 {
						v107 = v76
					} else {
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 432, 4)))
						if v99 == int32(0) {
							v107 = int32(0)
						} else {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(36))), 0, 4)))
							v107 = v105
						}
					}
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395716, 0, 4)))
					if v107 != v109 {
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 404, 4)))
						if v172 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 388, 4))) = int32(64)
							v175 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 404, 4))) = v175
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 352, 4))) = v175
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 332, 4))) = v175
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
							v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 636, 4)))
							v183 = m.T0[v182].(func(*base.Module, int32) int32)(m, v171)
							mBase = m.M
							v184 = m.ExcPending
							if v184 != 0 {
								return
							} else {
								v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
								v186 = v185
								v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
								F__Z14free_tmp_tableP3THDP5TABLE(m, v187, v186)
								mBase = m.M
								v189 = m.ExcPending
								if v189 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
									v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4)))
									m.T0[v193].(func(*base.Module, int32))(m, l0)
									mBase = m.M
									v195 = m.ExcPending
									if v195 != 0 {
										return
									} else {
										v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
										if v196 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(0)
										}
										m.G0 = v9 + int32(32)
										return
									}
								}
							}
						} else {
							v186 = v170
							v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
							F__Z14free_tmp_tableP3THDP5TABLE(m, v187, v186)
							mBase = m.M
							v189 = m.ExcPending
							if v189 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
								v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4)))
								m.T0[v193].(func(*base.Module, int32))(m, l0)
								mBase = m.M
								v195 = m.ExcPending
								if v195 != 0 {
									return
								} else {
									v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
									if v196 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(0)
									}
									m.G0 = v9 + int32(32)
									return
								}
							}
						}
					} else {
						v111 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v111
						v114 = F__ZN5TABLE10alloc_keysEj(m, v92, v111)
						mBase = m.M
						v115 = m.ExcPending
						if v115 != 0 {
							return
						} else {
							if v114 != 0 {
								v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 404, 4)))
								if v172 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 388, 4))) = int32(64)
									v175 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 404, 4))) = v175
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 352, 4))) = v175
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 332, 4))) = v175
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
									v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 636, 4)))
									v183 = m.T0[v182].(func(*base.Module, int32) int32)(m, v171)
									mBase = m.M
									v184 = m.ExcPending
									if v184 != 0 {
										return
									} else {
										v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
										v186 = v185
										v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
										F__Z14free_tmp_tableP3THDP5TABLE(m, v187, v186)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
											v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4)))
											m.T0[v193].(func(*base.Module, int32))(m, l0)
											mBase = m.M
											v195 = m.ExcPending
											if v195 != 0 {
												return
											} else {
												v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
												if v196 == int32(0) {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(0)
												}
												m.G0 = v9 + int32(32)
												return
											}
										}
									}
								} else {
									v186 = v170
									v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
									F__Z14free_tmp_tableP3THDP5TABLE(m, v187, v186)
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
										v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4)))
										m.T0[v193].(func(*base.Module, int32))(m, l0)
										mBase = m.M
										v195 = m.ExcPending
										if v195 != 0 {
											return
										} else {
											v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
											if v196 == int32(0) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(0)
											}
											m.G0 = v9 + int32(32)
											return
										}
									}
								}
							} else {
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4)))
								v120 = int32(1)
								v126 = F__ZN5TABLE11add_tmp_keyEjjPFjPhES0_b(m, v116, int32(0), v119-v120, int32(15222), v9+int32(8), v120)
								mBase = m.M
								v127 = m.ExcPending
								if v127 != 0 {
									return
								} else {
									if v126 != 0 {
										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
										v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 404, 4)))
										if v172 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 388, 4))) = int32(64)
											v175 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 404, 4))) = v175
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 352, 4))) = v175
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 332, 4))) = v175
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
											v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 636, 4)))
											v183 = m.T0[v182].(func(*base.Module, int32) int32)(m, v171)
											mBase = m.M
											v184 = m.ExcPending
											if v184 != 0 {
												return
											} else {
												v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
												v186 = v185
												v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
												F__Z14free_tmp_tableP3THDP5TABLE(m, v187, v186)
												mBase = m.M
												v189 = m.ExcPending
												if v189 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
													v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4)))
													m.T0[v193].(func(*base.Module, int32))(m, l0)
													mBase = m.M
													v195 = m.ExcPending
													if v195 != 0 {
														return
													} else {
														v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
														if v196 == int32(0) {
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(0)
														}
														m.G0 = v9 + int32(32)
														return
													}
												}
											}
										} else {
											v186 = v170
											v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
											F__Z14free_tmp_tableP3THDP5TABLE(m, v187, v186)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
												v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4)))
												m.T0[v193].(func(*base.Module, int32))(m, l0)
												mBase = m.M
												v195 = m.ExcPending
												if v195 != 0 {
													return
												} else {
													v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
													if v196 == int32(0) {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(0)
													}
													m.G0 = v9 + int32(32)
													return
												}
											}
										}
									} else {
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 112, 4)))
										v135 = int32(1)
										v137 = F__ZN12st_table_ref27tmp_table_index_lookup_initEP3THDP6st_keyR13Item_iteratorbj(m, l0+int32(144), v130, v132, v9+int32(12), v135, v135)
										mBase = m.M
										v138 = m.ExcPending
										if v138 != 0 {
											return
										} else {
											if v137 != 0 {
												v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
												v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
												v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 404, 4)))
												if v172 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 388, 4))) = int32(64)
													v175 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 404, 4))) = v175
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 352, 4))) = v175
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 332, 4))) = v175
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
													v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 636, 4)))
													v183 = m.T0[v182].(func(*base.Module, int32) int32)(m, v171)
													mBase = m.M
													v184 = m.ExcPending
													if v184 != 0 {
														return
													} else {
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
														v186 = v185
														v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
														F__Z14free_tmp_tableP3THDP5TABLE(m, v187, v186)
														mBase = m.M
														v189 = m.ExcPending
														if v189 != 0 {
															return
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
															v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4)))
															m.T0[v193].(func(*base.Module, int32))(m, l0)
															mBase = m.M
															v195 = m.ExcPending
															if v195 != 0 {
																return
															} else {
																v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
																if v196 == int32(0) {
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(0)
																}
																m.G0 = v9 + int32(32)
																return
															}
														}
													}
												} else {
													v186 = v170
													v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
													F__Z14free_tmp_tableP3THDP5TABLE(m, v187, v186)
													mBase = m.M
													v189 = m.ExcPending
													if v189 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
														v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4)))
														m.T0[v193].(func(*base.Module, int32))(m, l0)
														mBase = m.M
														v195 = m.ExcPending
														if v195 != 0 {
															return
														} else {
															v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
															if v196 == int32(0) {
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(0)
															}
															m.G0 = v9 + int32(32)
															return
														}
													}
												}
											} else {
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
												v141 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 644, 4))) = v141
												v143 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 1))) = uint8(v143)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v143
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v141
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8))) = int64(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 145, 1))) = uint8(v143)
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
												v154 = F__Z14open_tmp_tableP5TABLE(m, v153)
												mBase = m.M
												v155 = m.ExcPending
												if v155 != 0 {
													return
												} else {
													if v154 != 0 {
														v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
														v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
														v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 404, 4)))
														if v172 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 388, 4))) = int32(64)
															v175 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 404, 4))) = v175
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 352, 4))) = v175
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 332, 4))) = v175
															v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
															v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 636, 4)))
															v183 = m.T0[v182].(func(*base.Module, int32) int32)(m, v171)
															mBase = m.M
															v184 = m.ExcPending
															if v184 != 0 {
																return
															} else {
																v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																v186 = v185
																v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
																F__Z14free_tmp_tableP3THDP5TABLE(m, v187, v186)
																mBase = m.M
																v189 = m.ExcPending
																if v189 != 0 {
																	return
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
																	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4)))
																	m.T0[v193].(func(*base.Module, int32))(m, l0)
																	mBase = m.M
																	v195 = m.ExcPending
																	if v195 != 0 {
																		return
																	} else {
																		v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
																		if v196 == int32(0) {
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(0)
																		}
																		m.G0 = v9 + int32(32)
																		return
																	}
																}
															}
														} else {
															v186 = v170
															v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
															F__Z14free_tmp_tableP3THDP5TABLE(m, v187, v186)
															mBase = m.M
															v189 = m.ExcPending
															if v189 != 0 {
																return
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
																v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4)))
																m.T0[v193].(func(*base.Module, int32))(m, l0)
																mBase = m.M
																v195 = m.ExcPending
																if v195 != 0 {
																	return
																} else {
																	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
																	if v196 == int32(0) {
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(0)
																	}
																	m.G0 = v9 + int32(32)
																	return
																}
															}
														}
													} else {
														v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
														v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 20, 4)))
														v159 = F_alloc_root(m, v157, int32(176))
														mBase = m.M
														v160 = m.ExcPending
														if v160 != 0 {
															m.ExcPending = 0
															m.G0 = v9
															F__ZSt9terminatev(m)
															mBase = m.M
															v166 = m.ExcPending
															if v166 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v159 != 0 {
																v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
																v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 116, 4)))
																v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
																v205 = F__ZN10Item_fieldC2EP3THDP5Field(m, v159, v201, v204)
																mBase = m.M
																v206 = m.ExcPending
																if v206 != 0 {
																	return
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v205
																	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 28, 4)))
																	m.T0[v209].(func(*base.Module, int32))(m, l0)
																	mBase = m.M
																	v211 = m.ExcPending
																	if v211 != 0 {
																		return
																	} else {
																		m.G0 = v9 + int32(32)
																		return
																	}
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = int32(0)
																v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
																v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 404, 4)))
																if v172 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 388, 4))) = int32(64)
																	v175 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 404, 4))) = v175
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 352, 4))) = v175
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 332, 4))) = v175
																	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
																	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 636, 4)))
																	v183 = m.T0[v182].(func(*base.Module, int32) int32)(m, v171)
																	mBase = m.M
																	v184 = m.ExcPending
																	if v184 != 0 {
																		return
																	} else {
																		v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																		v186 = v185
																		v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
																		F__Z14free_tmp_tableP3THDP5TABLE(m, v187, v186)
																		mBase = m.M
																		v189 = m.ExcPending
																		if v189 != 0 {
																			return
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
																			v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																			v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4)))
																			m.T0[v193].(func(*base.Module, int32))(m, l0)
																			mBase = m.M
																			v195 = m.ExcPending
																			if v195 != 0 {
																				return
																			} else {
																				v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
																				if v196 == int32(0) {
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(0)
																				}
																				m.G0 = v9 + int32(32)
																				return
																			}
																		}
																	}
																} else {
																	v186 = v170
																	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
																	F__Z14free_tmp_tableP3THDP5TABLE(m, v187, v186)
																	mBase = m.M
																	v189 = m.ExcPending
																	if v189 != 0 {
																		return
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
																		v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																		v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 28, 4)))
																		m.T0[v193].(func(*base.Module, int32))(m, l0)
																		mBase = m.M
																		v195 = m.ExcPending
																		if v195 != 0 {
																			return
																		} else {
																			v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
																			if v196 == int32(0) {
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = int32(0)
																			}
																			m.G0 = v9 + int32(32)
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
}
func F__ZN25Expression_cache_tmptableD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	v7 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16948496)
	v10 = int32(27749176)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749176, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749176, 0, 4))) = v11 + v13
	v16 = int32(27749180)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749180, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749180, 0, 4))) = v17 + v19
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v22 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v79 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L2:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v72 == int32(0) {
		goto L1
	} else {
		goto L20
	}
L3:
	;
	goto L6
L4:
	;
	goto L5
L5:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v57 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 404, 4)))
	if v24 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L15
	} else {
		goto L16
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 388, 4))) = int32(64)
	v27 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 404, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 352, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 332, 4))) = v27
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 636, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	v38 = v22
	goto L11
L11:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	F__Z14free_tmp_tableP3THDP5TABLE(m, v39, v38)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L8
	} else {
		goto L13
	}
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v38 = v37
	goto L11
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(0)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
	m.T0[v45].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	goto L2
L15:
	;
	return int32(0)
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(0)
	goto L1
L18:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4))) = v17
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v64 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(0)
	goto L17
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(0)
	goto L1
L21:
	;
	return l0
L22:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79-int32(4))), 0, 4)))
	if v84 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v90 = v84 * int32(76)
	goto L24
L24:
	;
	v95 = v90 + v79
	v97 = v95 - int32(12)
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	if v98 == int32(1) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L21
L26:
	;
	v101 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))) = uint8(v101)
	goto L29
L27:
	;
	goto L28
L28:
	;
	v115 = v90 - int32(76)
	if v115 != 0 {
		v90 = v115
		goto L24
	} else {
		goto L34
	}
L29:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(28))), 0, 4)))
	F_my_free(m, v105)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L28
L31:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L15
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	goto L25
}

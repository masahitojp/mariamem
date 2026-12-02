package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Item_datefunc8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v57 float64
	_ = v57
	v5 = m.G0
	v7 = v5 - int32(80)
	m.G0 = v7
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1880, 4)))
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(44), v14, l0, v15&int32(58720256)|int32(32))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return float64(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
		if v24 == int32(1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4))) = int32(0)
			v29, v29__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(56), v29, v29__h)
		} else {
		}
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v32
		base.Simd_p_fx128(m, v7)
		if v32 == int32(0) {
			v45 = v7 + int32(8)
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
			v57 = base.F64_convert_i64_s(base.I64_extend_i32_u(v46 + (v47*int32(100) + v50*int32(10000))))
		} else {
			v57 = float64(0)
		}
		m.G0 = v7 + int32(80)
		return v57
	}
}
func F__ZN13Item_datetime5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v42 int32
	_ = v42
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int64
	_ = v126
	var v131 int64
	_ = v131
	var v132 int64
	_ = v132
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v201 int64
	_ = v201
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	v7 = m.G0
	v9 = v7 - int32(80)
	m.G0 = v9
	v13 = m.G1
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1880, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1884, 1))))
	if v22&int32(4) != 0 {
		v25 = int32(64)
	} else {
		v25 = int32(32)
	}
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v9+int32(40), v16, l0, v17&int32(58720256)|v25)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
		if v29 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = int32(1)
		} else {
		}
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v34
		v42 = int32(0)
		base.Simd_p_fx656(m, v9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(18519724)
		v46, v46__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v9, int32(44), v46, v46__h)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 2))) = uint16(v42)
		if v34 != int32(1) {
			v145 = int32(39)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 79, 1))) = uint8(v145)
			v150 = F__ZN6String6appendEPKcm(m, l1, v9+int32(79), int32(1))
			mBase = m.M
			v151 = m.ExcPending
			if v151 != 0 {
				v200 = int32(m.ExcTag)
				v201 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
				if v204 == int32(1) {
					v207 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v207)
					v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
					F_my_free(m, v209)
					mBase = m.M
					v211 = m.ExcPending
					if v211 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v217 = m.ExcPending
						if v217 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v200)
							m.ExcVals[0] = uint64(v201)
							m.ExcPending = 1
						}
						return
					}
				} else {
					{
						m.ExcTag = uint32(v200)
						m.ExcVals[0] = uint64(v201)
						m.ExcPending = 1
					}
					return
				}
			} else {
				v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
				if v152 == int32(0) {
					v189 = int32(39)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 79, 1))) = uint8(v189)
					v194 = F__ZN6String6appendEPKcm(m, l1, v9+int32(79), int32(1))
					mBase = m.M
					v195 = m.ExcPending
					if v195 != 0 {
						v200 = int32(m.ExcTag)
						v201 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
						if v204 == int32(1) {
							v207 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v207)
							v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
							F_my_free(m, v209)
							mBase = m.M
							v211 = m.ExcPending
							if v211 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v217 = m.ExcPending
								if v217 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v200)
									m.ExcVals[0] = uint64(v201)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v200)
								m.ExcVals[0] = uint64(v201)
								m.ExcPending = 1
							}
							return
						}
					} else {
						v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
						if v219 == int32(1) {
							v222 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v222)
							v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
							F_my_free(m, v224)
							mBase = m.M
							v226 = m.ExcPending
							if v226 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v232 = m.ExcPending
								if v232 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v9 + int32(80)
								return
							}
						} else {
							m.G0 = v9 + int32(80)
							return
						}
					}
				} else {
					v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v157 = v156 + v152
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					if base.Ui32(v158) <= base.Ui32(v157) {
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						if base.Ui32(v160) <= base.Ui32(int32(4095)) {
							v166 = v160<<(uint(int32(1))%32) + int32(128)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v166
							v168 = v166
						} else {
							v168 = v160
						}
						v172 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v157+v168)
						mBase = m.M
						v173 = m.ExcPending
						if v173 != 0 {
							v200 = int32(m.ExcTag)
							v201 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
							if v204 == int32(1) {
								v207 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v207)
								v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
								F_my_free(m, v209)
								mBase = m.M
								v211 = m.ExcPending
								if v211 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v217 = m.ExcPending
									if v217 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v200)
										m.ExcVals[0] = uint64(v201)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v200)
									m.ExcVals[0] = uint64(v201)
									m.ExcPending = 1
								}
								return
							}
						} else {
							if v172 != 0 {
							} else {
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v177 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v157)), 0, 1))) = uint8(v177)
								if v152 != 0 {
									v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									base.MemoryCopy(m, v179+v180, v155, v152)
								} else {
								}
								v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v183 + v152
							}
							v189 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 79, 1))) = uint8(v189)
							v194 = F__ZN6String6appendEPKcm(m, l1, v9+int32(79), int32(1))
							mBase = m.M
							v195 = m.ExcPending
							if v195 != 0 {
								v200 = int32(m.ExcTag)
								v201 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
								if v204 == int32(1) {
									v207 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v207)
									v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
									F_my_free(m, v209)
									mBase = m.M
									v211 = m.ExcPending
									if v211 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v217 = m.ExcPending
										if v217 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v200)
											m.ExcVals[0] = uint64(v201)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v200)
										m.ExcVals[0] = uint64(v201)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
								if v219 == int32(1) {
									v222 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v222)
									v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
									F_my_free(m, v224)
									mBase = m.M
									v226 = m.ExcPending
									if v226 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v232 = m.ExcPending
										if v232 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(80)
										return
									}
								} else {
									m.G0 = v9 + int32(80)
									return
								}
							}
						}
					} else {
						v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v177 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v157)), 0, 1))) = uint8(v177)
						if v152 != 0 {
							v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							base.MemoryCopy(m, v179+v180, v155, v152)
						} else {
						}
						v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v183 + v152
						v189 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 79, 1))) = uint8(v189)
						v194 = F__ZN6String6appendEPKcm(m, l1, v9+int32(79), int32(1))
						mBase = m.M
						v195 = m.ExcPending
						if v195 != 0 {
							v200 = int32(m.ExcTag)
							v201 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
							if v204 == int32(1) {
								v207 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v207)
								v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
								F_my_free(m, v209)
								mBase = m.M
								v211 = m.ExcPending
								if v211 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v217 = m.ExcPending
									if v217 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v200)
										m.ExcVals[0] = uint64(v201)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v200)
									m.ExcVals[0] = uint64(v201)
									m.ExcPending = 1
								}
								return
							}
						} else {
							v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
							if v219 == int32(1) {
								v222 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v222)
								v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
								F_my_free(m, v224)
								mBase = m.M
								v226 = m.ExcPending
								if v226 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v232 = m.ExcPending
									if v232 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(80)
									return
								}
							} else {
								m.G0 = v9 + int32(80)
								return
							}
						}
					}
				}
			}
		} else {
			v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(18519836)
			v59 = F__ZN13Binary_string10real_allocEm(m, v9+int32(44), int32(30))
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				v200 = int32(m.ExcTag)
				v201 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
				if v204 == int32(1) {
					v207 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v207)
					v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
					F_my_free(m, v209)
					mBase = m.M
					v211 = m.ExcPending
					if v211 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v217 = m.ExcPending
						if v217 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v200)
							m.ExcVals[0] = uint64(v201)
							m.ExcPending = 1
						}
						return
					}
				} else {
					{
						m.ExcTag = uint32(v200)
						m.ExcVals[0] = uint64(v201)
						m.ExcPending = 1
					}
					return
				}
			} else {
				if v59 != 0 {
				} else {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
					v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
					v65 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 1))) = uint8(v65)
					v67 = int32(100)
					v68 = base.I32_div_u_s(v64, v67)
					v71 = int32(1)
					v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68&int32(255)<<(uint(v71)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))) = uint16(v73)
					v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v64-v68*v67)&int32(65535)<<(uint(v71)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 2, 2))) = uint16(v82)
					v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 7, 1))) = uint8(v65)
					v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84<<(uint(v71)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 5, 2))) = uint16(v89)
					v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 1))))
					v92 = int32(32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 10, 1))) = uint8(v92)
					v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91<<(uint(v71)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 2))) = uint16(v96)
					v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))))
					v99 = int32(58)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 13, 1))) = uint8(v99)
					v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(v71)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 11, 2))) = uint16(v103)
					if v53 == int32(39) {
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
						if v109 != 0 {
							v110 = int32(6)
						} else {
							v110 = int32(0)
						}
						v111 = v110
					} else {
						v111 = v53
					}
					v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 1))))
					v113 = int32(58)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 1))) = uint8(v113)
					v115 = int32(1)
					v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112<<(uint(v115)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 14, 2))) = uint16(v117)
					v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
					v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(v115)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 17, 2))) = uint16(v122)
					if v111 != 0 {
						v124 = int32(46)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 19, 1))) = uint8(v124)
						v126 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))))
						v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v111)<<(uint(int32(3))%32))), 18548192, 8)))
						v132 = base.I64_div_s(v126, v131)
						v136 = F_fmt_usec(m, base.I32_wrap_i64(v132), v61+int32(20), v111)
						mBase = m.M
						v139 = v136
					} else {
						v139 = v61 + int32(19)
					}
					v140 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))) = uint8(v140)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4))) = v139 - v61
				}
				v145 = int32(39)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 79, 1))) = uint8(v145)
				v150 = F__ZN6String6appendEPKcm(m, l1, v9+int32(79), int32(1))
				mBase = m.M
				v151 = m.ExcPending
				if v151 != 0 {
					v200 = int32(m.ExcTag)
					v201 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
					if v204 == int32(1) {
						v207 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v207)
						v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
						F_my_free(m, v209)
						mBase = m.M
						v211 = m.ExcPending
						if v211 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v217 = m.ExcPending
							if v217 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v200)
								m.ExcVals[0] = uint64(v201)
								m.ExcPending = 1
							}
							return
						}
					} else {
						{
							m.ExcTag = uint32(v200)
							m.ExcVals[0] = uint64(v201)
							m.ExcPending = 1
						}
						return
					}
				} else {
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
					if v152 == int32(0) {
						v189 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 79, 1))) = uint8(v189)
						v194 = F__ZN6String6appendEPKcm(m, l1, v9+int32(79), int32(1))
						mBase = m.M
						v195 = m.ExcPending
						if v195 != 0 {
							v200 = int32(m.ExcTag)
							v201 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
							if v204 == int32(1) {
								v207 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v207)
								v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
								F_my_free(m, v209)
								mBase = m.M
								v211 = m.ExcPending
								if v211 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v217 = m.ExcPending
									if v217 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v200)
										m.ExcVals[0] = uint64(v201)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v200)
									m.ExcVals[0] = uint64(v201)
									m.ExcPending = 1
								}
								return
							}
						} else {
							v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
							if v219 == int32(1) {
								v222 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v222)
								v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
								F_my_free(m, v224)
								mBase = m.M
								v226 = m.ExcPending
								if v226 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v232 = m.ExcPending
									if v232 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(80)
									return
								}
							} else {
								m.G0 = v9 + int32(80)
								return
							}
						}
					} else {
						v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v157 = v156 + v152
						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						if base.Ui32(v158) <= base.Ui32(v157) {
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							if base.Ui32(v160) <= base.Ui32(int32(4095)) {
								v166 = v160<<(uint(int32(1))%32) + int32(128)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v166
								v168 = v166
							} else {
								v168 = v160
							}
							v172 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v157+v168)
							mBase = m.M
							v173 = m.ExcPending
							if v173 != 0 {
								v200 = int32(m.ExcTag)
								v201 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
								if v204 == int32(1) {
									v207 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v207)
									v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
									F_my_free(m, v209)
									mBase = m.M
									v211 = m.ExcPending
									if v211 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v217 = m.ExcPending
										if v217 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v200)
											m.ExcVals[0] = uint64(v201)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v200)
										m.ExcVals[0] = uint64(v201)
										m.ExcPending = 1
									}
									return
								}
							} else {
								if v172 != 0 {
								} else {
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v177 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v157)), 0, 1))) = uint8(v177)
									if v152 != 0 {
										v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										base.MemoryCopy(m, v179+v180, v155, v152)
									} else {
									}
									v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v183 + v152
								}
								v189 = int32(39)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 79, 1))) = uint8(v189)
								v194 = F__ZN6String6appendEPKcm(m, l1, v9+int32(79), int32(1))
								mBase = m.M
								v195 = m.ExcPending
								if v195 != 0 {
									v200 = int32(m.ExcTag)
									v201 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
									if v204 == int32(1) {
										v207 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v207)
										v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
										F_my_free(m, v209)
										mBase = m.M
										v211 = m.ExcPending
										if v211 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v217 = m.ExcPending
											if v217 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v200)
												m.ExcVals[0] = uint64(v201)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v200)
											m.ExcVals[0] = uint64(v201)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
									if v219 == int32(1) {
										v222 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v222)
										v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
										F_my_free(m, v224)
										mBase = m.M
										v226 = m.ExcPending
										if v226 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v232 = m.ExcPending
											if v232 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v9 + int32(80)
											return
										}
									} else {
										m.G0 = v9 + int32(80)
										return
									}
								}
							}
						} else {
							v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v177 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v157)), 0, 1))) = uint8(v177)
							if v152 != 0 {
								v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								base.MemoryCopy(m, v179+v180, v155, v152)
							} else {
							}
							v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v183 + v152
							v189 = int32(39)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 79, 1))) = uint8(v189)
							v194 = F__ZN6String6appendEPKcm(m, l1, v9+int32(79), int32(1))
							mBase = m.M
							v195 = m.ExcPending
							if v195 != 0 {
								v200 = int32(m.ExcTag)
								v201 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
								if v204 == int32(1) {
									v207 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v207)
									v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
									F_my_free(m, v209)
									mBase = m.M
									v211 = m.ExcPending
									if v211 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v217 = m.ExcPending
										if v217 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v200)
											m.ExcVals[0] = uint64(v201)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v200)
										m.ExcVals[0] = uint64(v201)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))))
								if v219 == int32(1) {
									v222 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 1))) = uint8(v222)
									v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
									F_my_free(m, v224)
									mBase = m.M
									v226 = m.ExcPending
									if v226 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v232 = m.ExcPending
										if v232 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(80)
										return
									}
								} else {
									m.G0 = v9 + int32(80)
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
func F__ZN13Item_dec_func18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(23)
	v5 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v5)
	v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v9 = v7 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v9)
	return int32(0)
}
func F__ZN13Item_func_abs18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 100, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v7)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 692, 4)))
			v17 = m.T0[v16].(func(*base.Module, int32, int32) int32)(m, v13, l0)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				return v17
			}
		}
	}
}
func F__ZN13Item_func_exp8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 float64
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v27 int32
	_ = v27
	var v48 float64
	_ = v48
	var v51 float64
	_ = v51
	var v52 int32
	_ = v52
	var v54 float64
	_ = v54
	var v57 float64
	_ = v57
	var v58 float64
	_ = v58
	var v59 float64
	_ = v59
	var v61 float64
	_ = v61
	var v64 float64
	_ = v64
	var v67 float64
	_ = v67
	var v68 float64
	_ = v68
	var v71 float64
	_ = v71
	var v74 float64
	_ = v74
	var v78 float64
	_ = v78
	var v81 float64
	_ = v81
	var v84 int64
	_ = v84
	var v89 int32
	_ = v89
	var v90 float64
	_ = v90
	var v93 float64
	_ = v93
	var v96 int64
	_ = v96
	var v99 int64
	_ = v99
	var v108 float64
	_ = v108
	var v115 float64
	_ = v115
	var v116 float64
	_ = v116
	var v117 float64
	_ = v117
	var v120 float64
	_ = v120
	var v121 float64
	_ = v121
	var v132 float64
	_ = v132
	var v139 float64
	_ = v139
	var v140 float64
	_ = v140
	var v151 float64
	_ = v151
	var v159 int32
	_ = v159
	var v162 float64
	_ = v162
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) float64)(m, v11)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return float64(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v20)
		if v20 != 0 {
			v162 = float64(0)
			return v162
		} else {
			v22 = base.I64_reinterpret_f64(v14)
			v27 = base.I32_wrap_i64(int64(base.Ui64(v22)>>(uint(int64(52))%64))) & int32(2047)
			if base.Ui32(v27-int32(969)) < base.Ui32(int32(63)) {
				v52 = v27
				v54 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947672, 0, 8)))
				v57 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947680, 0, 8)))
				v58 = base.F64_add(base.F64_mul(v14, v54), v57)
				v59 = base.F64_sub(v58, v57)
				v61 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947696, 0, 8)))
				v64 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947688, 0, 8)))
				v67 = base.F64_add(base.F64_mul(v59, v61), base.F64_add(base.F64_mul(v59, v64), v14))
				v68 = base.F64_mul(v67, v67)
				v71 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947728, 0, 8)))
				v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947720, 0, 8)))
				v78 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947712, 0, 8)))
				v81 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947704, 0, 8)))
				v84 = base.I64_reinterpret_f64(v58)
				v89 = base.I32_wrap_i64(v84) << (uint(int32(4)) % 32) & int32(2032)
				v90 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 15947784, 8)))
				v93 = base.F64_add(base.F64_mul(base.F64_mul(v68, v68), base.F64_add(base.F64_mul(v67, v71), v74)), base.F64_add(base.F64_mul(v68, base.F64_add(base.F64_mul(v67, v78), v81)), base.F64_add(v90, v67)))
				v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(15947792))), 0, 8)))
				v99 = v96 + v84<<(uint(int64(45))%64)
				if v52 == int32(0) {
					if v84&int64(2147483648) == int64(0) {
						v108 = base.F64_reinterpret_i64(v99 - int64(4544132024016830464))
						v139 = base.F64_mul(base.F64_add(base.F64_mul(v108, v93), v108), float64(5.486124068793689e+303))
					} else {
						v115 = base.F64_reinterpret_i64(v99 + int64(4602678819172646912))
						v116 = base.F64_mul(v115, v93)
						v117 = base.F64_add(v116, v115)
						if base.F64_lt(v117, float64(1)) != 0 {
							v120 = float64(1)
							v121 = base.F64_add(v117, v120)
							v132 = base.F64_add(base.F64_add(v121, base.F64_add(base.F64_add(v116, base.F64_sub(v115, v117)), base.F64_add(v117, base.F64_sub(v120, v121)))), float64(-1))
						} else {
							v132 = v117
						}
						v139 = base.F64_mul(v132, float64(2.2250738585072014e-308))
					}
					v151 = v139
				} else {
					v140 = base.F64_reinterpret_i64(v99)
					v151 = base.F64_add(base.F64_mul(v140, v93), v140)
				}
			} else {
				if base.Ui32(v27) < base.Ui32(int32(969)) {
					v151 = float64(1)
				} else {
					if base.Ui32(v27) < base.Ui32(int32(1033)) {
						v52 = int32(0)
						v54 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947672, 0, 8)))
						v57 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947680, 0, 8)))
						v58 = base.F64_add(base.F64_mul(v14, v54), v57)
						v59 = base.F64_sub(v58, v57)
						v61 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947696, 0, 8)))
						v64 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947688, 0, 8)))
						v67 = base.F64_add(base.F64_mul(v59, v61), base.F64_add(base.F64_mul(v59, v64), v14))
						v68 = base.F64_mul(v67, v67)
						v71 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947728, 0, 8)))
						v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947720, 0, 8)))
						v78 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947712, 0, 8)))
						v81 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 15947704, 0, 8)))
						v84 = base.I64_reinterpret_f64(v58)
						v89 = base.I32_wrap_i64(v84) << (uint(int32(4)) % 32) & int32(2032)
						v90 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 15947784, 8)))
						v93 = base.F64_add(base.F64_mul(base.F64_mul(v68, v68), base.F64_add(base.F64_mul(v67, v71), v74)), base.F64_add(base.F64_mul(v68, base.F64_add(base.F64_mul(v67, v78), v81)), base.F64_add(v90, v67)))
						v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(15947792))), 0, 8)))
						v99 = v96 + v84<<(uint(int64(45))%64)
						if v52 == int32(0) {
							if v84&int64(2147483648) == int64(0) {
								v108 = base.F64_reinterpret_i64(v99 - int64(4544132024016830464))
								v139 = base.F64_mul(base.F64_add(base.F64_mul(v108, v93), v108), float64(5.486124068793689e+303))
							} else {
								v115 = base.F64_reinterpret_i64(v99 + int64(4602678819172646912))
								v116 = base.F64_mul(v115, v93)
								v117 = base.F64_add(v116, v115)
								if base.F64_lt(v117, float64(1)) != 0 {
									v120 = float64(1)
									v121 = base.F64_add(v117, v120)
									v132 = base.F64_add(base.F64_add(v121, base.F64_add(base.F64_add(v116, base.F64_sub(v115, v117)), base.F64_add(v117, base.F64_sub(v120, v121)))), float64(-1))
								} else {
									v132 = v117
								}
								v139 = base.F64_mul(v132, float64(2.2250738585072014e-308))
							}
							v151 = v139
						} else {
							v140 = base.F64_reinterpret_i64(v99)
							v151 = base.F64_add(base.F64_mul(v140, v93), v140)
						}
					} else {
						if v22 == int64(-4503599627370496) {
							v151 = float64(0)
						} else {
							if v27 == int32(2047) {
								v151 = base.F64_add(v14, float64(1))
							} else {
								if v22 < int64(0) {
									v48 = F___math_xflow(m, int32(0), float64(1.2882297539194267e-231))
									mBase = m.M
									v151 = v48
								} else {
									v51 = F___math_xflow(m, int32(0), float64(3.105036184601418e+231))
									mBase = m.M
									v151 = v51
								}
							}
						}
					}
				}
			}
			if base.Ui64(base.I64_reinterpret_f64(v151)<<(uint(int64(1))%64)) < base.Ui64(int64(-9007199254740992)) {
				v162 = v151
				return v162
			} else {
				F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8779917))
				mBase = m.M
				v159 = m.ExcPending
				if v159 != 0 {
					return float64(0)
				} else {
					v162 = float64(0)
					return v162
				}
			}
		}
	}
}
func F__ZN13Item_func_hexD0Ev(m *base.Module, l0 int32) {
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
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16342660)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16340816)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v38 == int32(1) {
						v41 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v43)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					} else {
						return
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					return
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16340816)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					return
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v38 == int32(1) {
				v41 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v43)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	}
}
func F__ZN13Item_func_hexD2Ev(m *base.Module, l0 int32) int32 {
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
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16342660)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16340816)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v40 == int32(1) {
						v43 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v43)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v45)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return l0
						}
					} else {
						return l0
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v40 == int32(1) {
					v43 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v43)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v45)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16340816)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v40 == int32(1) {
					v43 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v43)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v45)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v40 == int32(1) {
				v43 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v43)
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v45)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	}
}
func F__ZN13Item_func_maxD0Ev(m *base.Module, l0 int32) {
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
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16394912)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN13Item_func_mul6int_opEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v44 int64
	_ = v44
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v61 int64
	_ = v61
	var v64 int64
	_ = v64
	var v66 int64
	_ = v66
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	var v92 int64
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v104 int64
	_ = v104
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v131 int64
	_ = v131
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int64)(m, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int64(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10, 1))))
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 74, 1))))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 132, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32) int64)(m, v22)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int64(0)
		} else {
			if v20 == int32(0) {
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 10, 1))))
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
				if v30 != 0 {
					v131 = int64(0)
					return v131
				} else {
					v33 = v15 >> (uint(int64(63)) % 64)
					if v19&int32(1) != 0 {
						v38 = v15
					} else {
						v38 = v15 ^ v33 - v33
					}
					v40 = int64(base.Ui64(v38) >> (uint(int64(32)) % 64))
					v44 = v25 >> (uint(int64(63)) % 64)
					if v29&int32(1) != 0 {
						v49 = v25
					} else {
						v49 = v25 ^ v44 - v44
					}
					v51 = int64(base.Ui64(v49) >> (uint(int64(32)) % 64))
					if base.B2i32(v40 != int64(0))&base.B2i32(v51 != int64(0)) != 0 {
						v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
						if v75 != 0 {
							v76 = int32(8792778)
						} else {
							v76 = int32(8725797)
						}
						F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v76)
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int64(0)
						} else {
							return int64(0)
						}
					} else {
						v55 = int64(4294967295)
						v56 = v49 & v55
						v59 = v38 & v55
						v61 = v56*v40 + v51*v59
						if base.Ui64(v55) < base.Ui64(v61) {
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
							if v75 != 0 {
								v76 = int32(8792778)
							} else {
								v76 = int32(8725797)
							}
							F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v76)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int64(0)
							} else {
								return int64(0)
							}
						} else {
							v64 = v59 * v56
							v66 = v61 << (uint(int64(32)) % 64)
							if base.Ui64(v64) <= base.Ui64(v66^int64(-1)) {
								v81 = int32(-1)
								v83 = int64(0)
								v92 = v66 + v64
								v95 = ((v19^v81)&base.B2i32(v15 < v83) ^ (v29^v81)&base.B2i32(v25 < v83)) & base.B2i32(v92 != v83)
								v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
								if v96 == int32(1) {
									if v95 == int32(0) {
										v131 = v92
										return v131
									} else {
										v119 = int32(8792778)
										F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v119)
										mBase = m.M
										v121 = m.ExcPending
										if v121 != 0 {
											return int64(0)
										} else {
											v131 = int64(0)
											return v131
										}
									}
								} else {
									if v95 != 0 {
										if v92 < int64(0) {
											v104 = int64(-9223372036854775807 - 1)
											if base.B2i32(v92 == v104) == int32(0) {
												v119 = int32(8725797)
												F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v119)
												mBase = m.M
												v121 = m.ExcPending
												if v121 != 0 {
													return int64(0)
												} else {
													v131 = int64(0)
													return v131
												}
											} else {
												v131 = v104
												return v131
											}
										} else {
											return int64(0) - v92
										}
									} else {
										if int64(0) <= v92 {
											v131 = v92
											return v131
										} else {
											v119 = int32(8725797)
											F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v119)
											mBase = m.M
											v121 = m.ExcPending
											if v121 != 0 {
												return int64(0)
											} else {
												v131 = int64(0)
												return v131
											}
										}
									}
								}
							} else {
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
								if v75 != 0 {
									v76 = int32(8792778)
								} else {
									v76 = int32(8725797)
								}
								F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, v76)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int64(0)
								} else {
									return int64(0)
								}
							}
						}
					}
				}
			} else {
				v122 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v122)
				v131 = int64(0)
				return v131
			}
		}
	}
}
func F__ZN13Item_func_mulC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v7 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = int32(0)
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v12)
	v14 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 8))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 120, 8))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4))) = v7 + int32(88)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))))
	v27 = v25 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))) = uint16(v27)
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	v31 = v29 | v30
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))) = uint16(v31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(128))), 0, 4))) = int32(18767672)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16370676)
	return v7
}
func F__ZN13Item_func_ordD0Ev(m *base.Module, l0 int32) {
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
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16402332)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN13Item_func_pow8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 float64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 float64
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
	var v28 float64
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 float64
	_ = v43
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) float64)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return float64(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) float64)(m, v15)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return float64(0)
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 74, 1))))
			if v22 == int32(0) {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v26)
				if v26 != 0 {
					v43 = float64(0)
					return v43
				} else {
					v28 = F_pow(m, v10, v18)
					mBase = m.M
					if base.Ui64(base.I64_reinterpret_f64(v28)<<(uint(int64(1))%64)) < base.Ui64(int64(-9007199254740992)) {
						v43 = v28
						return v43
					} else {
						F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8779917))
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return float64(0)
						} else {
							v43 = float64(0)
							return v43
						}
					}
				}
			} else {
				v37 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v37)
				v43 = float64(0)
				return v43
			}
		}
	}
}
func F__ZN13Item_func_xor22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v22 int32
	_ = v22
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(18767576)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
	F__ZN9Item_args22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL(m, l0+int32(84), l1, v7+int32(4), l3)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return l0
	}
}
func F__ZN13Item_proc_int3setEx(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = l1
	return
}
func F__ZN13Item_sum_rankC2EP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int64
	_ = v8
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	v3 = int32(0)
	v5 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v6 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v6)
	v8 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 104, 8))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 8))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 156, 4))) = v3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 144, 1))) = uint8(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16610892)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 148, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 152, 4))) = v5 + int32(148)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v27 = v25 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))) = uint16(v27)
	v29 = int32(0)
	v30 = F__current_thd(m)
	mBase = m.M
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2320, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 596, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 596, 4))) = v33 + int32(1)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 496, 4)))
	v38 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 496, 4))) = v37 | v38
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v29)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 122, 1))) = uint8(v29)
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))))
	v49 = v45&int32(65523) | v38
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))) = uint16(v49)
	v54 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 116, 4))) = v54
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 120, 2))) = uint16(v54)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 192, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(17015160)
	return v5
}

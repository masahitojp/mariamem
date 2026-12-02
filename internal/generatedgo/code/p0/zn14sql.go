package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Sql_cmd_delete12get_dml_statERyS0_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v6
	return
}
func F__ZN14Sql_cmd_signal7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int64
	_ = v141
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int64
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	v3 = int32(0)
	v4, v4__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(304)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = int64(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))))
	v15 = int32(18483248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(8589934592)
	base.Simd_p_v128_store(m, v9, int32(24), v4, v4__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v15
	base.Simd_p_v128_store(m, v9, int32(48), v4, v4__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v15
	base.Simd_p_v128_store(m, v9, int32(72), v4, v4__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = v15
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 2))) = uint16(v3)
	base.Simd_p_v128_store(m, v9, int32(96), v4, v4__h)
	if v14 != 0 {
		v43 = v13
	} else {
		v43 = v3
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	base.Simd_p_v128_store(m, v9, int32(120), v4, v4__h)
	v48 = int32(18483248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 4))) = v48
	v50 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 2))) = uint16(v50)
	base.Simd_p_v128_store(m, v9, int32(144), v4, v4__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v48
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 2))) = uint16(v50)
	base.Simd_p_v128_store(m, v9, int32(168), v4, v4__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 164, 4))) = v48
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 2))) = uint16(v50)
	base.Simd_p_v128_store(m, v9, int32(192), v4, v4__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 188, 4))) = v48
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 208, 2))) = uint16(v50)
	base.Simd_p_v128_store(m, v9, int32(216), v4, v4__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 212, 4))) = v48
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 232, 2))) = uint16(v50)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 236, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 260, 4))) = v50
	base.Simd_p_v128_store(m, v9, int32(240), v4, v4__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 256, 2))) = uint16(v50)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 284, 2))) = uint16(v50)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 264, 4))) = int32(18519724)
	base.Simd_p_v128_store(m, v9, int32(268), v4, v4__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 296, 4))) = v45
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v92 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 544, 8))) = v92
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 8))) = v92
	v96 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 17, 2))) = uint16(v96)
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 564, 1))))
	if v98 == v96 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 552, 4))) = int32(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 536, 8))) = int64(0)
	} else {
	}
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 688, 4)))
	v106 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 80, 4))) = v106
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 1))) = uint8(v106)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 560, 4)))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 564, 1))))
	if v112 != 0 {
		v113 = v110
	} else {
		v113 = v106
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 556, 4))) = v113
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10064, 8))) = int64(0)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 688, 4)))
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8)))
	F__ZN12Warning_info5clearEy(m, v118, v119)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		v183 = int32(m.ExcTag)
		v184 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		F__ZN13Sql_conditionD2Ev(m, v9)
		mBase = m.M
		v190 = m.ExcPending
		if v190 != 0 {
		} else {
			{
				m.ExcTag = uint32(v183)
				m.ExcVals[0] = uint64(v184)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		F__ZN13Sql_condition15assign_defaultsEP3THDPK15Sql_state_errno(m, v9, l1, v122)
		mBase = m.M
		v124 = m.ExcPending
		if v124 != 0 {
			v183 = int32(m.ExcTag)
			v184 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			F__ZN13Sql_conditionD2Ev(m, v9)
			mBase = m.M
			v190 = m.ExcPending
			if v190 != 0 {
			} else {
				{
					m.ExcTag = uint32(v183)
					m.ExcVals[0] = uint64(v184)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v125 = F__ZN21Sql_cmd_common_signal24eval_signal_informationsEP3THDP13Sql_condition(m, l0, l1, v9)
			mBase = m.M
			v126 = m.ExcPending
			if v126 != 0 {
				v183 = int32(m.ExcTag)
				v184 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				F__ZN13Sql_conditionD2Ev(m, v9)
				mBase = m.M
				v190 = m.ExcPending
				if v190 != 0 {
				} else {
					{
						m.ExcTag = uint32(v183)
						m.ExcVals[0] = uint64(v184)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v127 = int32(1)
				if v125 != 0 {
					v192 = v127
					v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 284, 1))))
					if v194 == int32(1) {
						v197 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 284, 1))) = uint8(v197)
						v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 268, 4)))
						F_my_free(m, v199)
						mBase = m.M
						v201 = m.ExcPending
						if v201 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v207 = m.ExcPending
							if v207 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F__ZN19Sql_condition_itemsD2Ev(m, v9+int32(20))
							mBase = m.M
							v211 = m.ExcPending
							if v211 != 0 {
								return int32(0)
							} else {
								m.G0 = v9 + int32(304)
								return v192
							}
						}
					} else {
						F__ZN19Sql_condition_itemsD2Ev(m, v9+int32(20))
						mBase = m.M
						v211 = m.ExcPending
						if v211 != 0 {
							return int32(0)
						} else {
							m.G0 = v9 + int32(304)
							return v192
						}
					}
				} else {
					F__ZN3THD15raise_conditionEPK13Sql_condition(m, l1, v9)
					mBase = m.M
					v129 = m.ExcPending
					if v129 != 0 {
						v183 = int32(m.ExcTag)
						v184 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZN13Sql_conditionD2Ev(m, v9)
						mBase = m.M
						v190 = m.ExcPending
						if v190 != 0 {
						} else {
							{
								m.ExcTag = uint32(v183)
								m.ExcVals[0] = uint64(v184)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						if base.Ui32(int32(1)) < base.Ui32(v130) {
							v192 = v127
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10064, 8))) = int64(0)
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
							if v136 != 0 {
								v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 564, 1))))
								if v138 != 0 {
									v192 = int32(0)
								} else {
									v141 = int64(0)
									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 556, 4)))
									switch v145 - int32(3) {
									case 0:
										v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 688, 4)))
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 60, 4)))
										v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 536, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 536, 8))) = v150 + v141
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 552, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 552, 4))) = v149 + v153
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 544, 8))) = v141
										v175 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(18))), 0, 1))) = uint8(v175)
									default:
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 688, 4)))
										v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 60, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 552, 4))) = v157
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 536, 8))) = v141
										v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 564, 1))))
										if v162 != 0 {
											v163 = int32(3)
										} else {
											v163 = int32(1)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 556, 4))) = v163
										if v162 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 560, 4))) = int32(3)
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 544, 8))) = v141
										v175 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(18))), 0, 1))) = uint8(v175)
									case 2, 3:
									}
									v192 = int32(0)
								}
							} else {
								v141 = int64(0)
								v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 556, 4)))
								switch v145 - int32(3) {
								case 0:
									v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 688, 4)))
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 60, 4)))
									v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 536, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 536, 8))) = v150 + v141
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 552, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 552, 4))) = v149 + v153
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 544, 8))) = v141
									v175 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(18))), 0, 1))) = uint8(v175)
								default:
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 688, 4)))
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 60, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 552, 4))) = v157
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 536, 8))) = v141
									v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 564, 1))))
									if v162 != 0 {
										v163 = int32(3)
									} else {
										v163 = int32(1)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 556, 4))) = v163
									if v162 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 560, 4))) = int32(3)
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 544, 8))) = v141
									v175 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(18))), 0, 1))) = uint8(v175)
								case 2, 3:
								}
								v192 = int32(0)
							}
						}
						v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 284, 1))))
						if v194 == int32(1) {
							v197 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 284, 1))) = uint8(v197)
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 268, 4)))
							F_my_free(m, v199)
							mBase = m.M
							v201 = m.ExcPending
							if v201 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v207 = m.ExcPending
								if v207 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F__ZN19Sql_condition_itemsD2Ev(m, v9+int32(20))
								mBase = m.M
								v211 = m.ExcPending
								if v211 != 0 {
									return int32(0)
								} else {
									m.G0 = v9 + int32(304)
									return v192
								}
							}
						} else {
							F__ZN19Sql_condition_itemsD2Ev(m, v9+int32(20))
							mBase = m.M
							v211 = m.ExcPending
							if v211 != 0 {
								return int32(0)
							} else {
								m.G0 = v9 + int32(304)
								return v192
							}
						}
					}
				}
			}
		}
	}
}

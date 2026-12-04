package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK29Type_handler_timestamp_common13Item_const_eqEPK10Item_constS2_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	v5 = int32(0)
	if l1 == v5 {
		v41 = v5
		return v41
	} else {
		v11 = F___dynamic_cast(m, l1, int32(16276924), int32(16287884), int32(80))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			if l2 == int32(0) {
				v41 = v5
				return v41
			} else {
				if v11 == int32(0) {
					v41 = v5
					return v41
				} else {
					v22 = F___dynamic_cast(m, l2, int32(16276924), int32(16287884), int32(80))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						if v22 == int32(0) {
							v41 = v5
							return v41
						} else {
							v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 104, 1))))
							v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 1))))
							if v27 == int32(1) {
								return base.B2i32(v26 != int32(0))
							} else {
								if v26&int32(1) != 0 {
									v41 = v5
								} else {
									v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 8)))
									v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 8)))
									if v35 != v36 {
										v41 = v5
									} else {
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4)))
										v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4)))
										v41 = base.B2i32(v38 == v39)
									}
								}
								return v41
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK29Type_handler_timestamp_common18Item_save_in_fieldEP4ItemP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v5
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 2))) = uint16(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 1))) = uint8(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = int64(34359738368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v8 + int32(22)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4)))
	v25 = F__ZNK29Type_handler_timestamp_common31Item_val_native_with_conversionEP3THDP4ItemP6Native(m, v8, v22, l1, v8+int32(4))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		v27 = int32(m.ExcTag)
		v28 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
		if v31 == int32(1) {
			v34 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v34)
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
			F_my_free(m, v36)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v27)
					m.ExcVals[0] = uint64(v28)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v27)
				m.ExcVals[0] = uint64(v28)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v25 != 0 {
			v48 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 1))) = uint8(v48)
			v53 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l2, l3)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				v60 = int32(m.ExcTag)
				v61 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
				if v64 == int32(1) {
					v67 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v67)
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					F_my_free(m, v69)
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v60)
							m.ExcVals[0] = uint64(v61)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v60)
						m.ExcVals[0] = uint64(v61)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v79 = v53
				v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
				if v80 == int32(1) {
					v83 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v83)
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					F_my_free(m, v85)
					mBase = m.M
					v87 = m.ExcPending
					if v87 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v8 + int32(32)
						return v79
					}
				} else {
					m.G0 = v8 + int32(32)
					return v79
				}
			}
		} else {
			v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 30, 1))))
			if v50 != int32(1) {
				v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
				v58 = F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj(m, v8+int32(4), l2, v57)
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					v60 = int32(m.ExcTag)
					v61 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
					if v64 == int32(1) {
						v67 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v67)
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						F_my_free(m, v69)
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v60)
							m.ExcVals[0] = uint64(v61)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v79 = v58
					v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
					if v80 == int32(1) {
						v83 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v83)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						F_my_free(m, v85)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(32)
							return v79
						}
					} else {
						m.G0 = v8 + int32(32)
						return v79
					}
				}
			} else {
				v53 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l2, l3)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v60 = int32(m.ExcTag)
					v61 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
					if v64 == int32(1) {
						v67 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v67)
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						F_my_free(m, v69)
						mBase = m.M
						v71 = m.ExcPending
						if v71 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v60)
							m.ExcVals[0] = uint64(v61)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v79 = v53
					v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))))
					if v80 == int32(1) {
						v83 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 1))) = uint8(v83)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						F_my_free(m, v85)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 + int32(32)
							return v79
						}
					} else {
						m.G0 = v8 + int32(32)
						return v79
					}
				}
			}
		}
	}
}
func F__ZNK29Type_handler_timestamp_common31Item_val_native_with_conversionEP3THDP4ItemP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v84, v84__h uint64
	_, _ = v84, v84__h
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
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
	var v180 int32
	_ = v180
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
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	v9 = m.G0
	v11 = v9 - int32(80)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v15)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v21 == int32(18769956) {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 152, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, l2, l1, l3)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					v201 = v27
					m.G0 = v11 + int32(80)
					return v201
				}
			} else {
				v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
				if v31&int64(17179869184) == int64(0) {
					v36 = int32(8388640)
				} else {
					v36 = int32(8388672)
				}
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 92, 4)))
				v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, l2)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 4)))
					v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, v41)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						if v45 == int32(11) {
							v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1888, 1))))
							if v50&int32(4) == int32(0) {
								v56 = int32(16951912)
							} else {
								v56 = int32(16951908)
							}
						} else {
							v56 = int32(16951908)
						}
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 332, 4)))
						v61 = m.T0[v60].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l1, v11+int32(8), v36|v57)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							if v61 != 0 {
								v90 = int32(-2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v90
								v92 = v90
								v93 = int32(1)
								if v92 != v93 {
									v201 = v93
									m.G0 = v11 + int32(80)
									return v201
								} else {
									v98 = v11 + int32(8)
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									if v99|v100 != 0 {
										v105 = int32(1)
									} else {
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
										v105 = base.B2i32(v102 != int32(0))
									}
									v108 = v11 + int32(44)
									v109 = int32(0)
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 32, 4)))
									if v112 == int32(2) {
										v174 = v109
									} else {
										if v105 != 0 {
											v119 = int32(2)
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
											if v120 == int32(0) {
												v166 = v119
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
												v174 = int32(1)
											} else {
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
												if v123 == int32(0) {
													v166 = v119
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
													v174 = int32(1)
												} else {
													v127 = int32(2)
													v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 28, 1))))
													if v128 != 0 {
														v166 = v127
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
														v174 = int32(1)
													} else {
														v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
														if v133 == int32(0) {
															v174 = v109
														} else {
															v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
															v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+int32(18550527))), 0, 1))))
															if base.Ui32(v136) <= base.Ui32(v139) {
																v174 = v109
															} else {
																if v133 != int32(2) {
																	v166 = v127
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																	v174 = int32(1)
																} else {
																	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
																	if v143&int32(3) != 0 {
																		v166 = v127
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																		v174 = int32(1)
																	} else {
																		v147 = base.I32_rem_u_s(v143, int32(100))
																		if v147 == int32(0) {
																			v151 = base.I32_rem_u_s(v143, int32(400))
																			if v136 != int32(29) {
																				v166 = v127
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																				v174 = int32(1)
																			} else {
																				if v143 == int32(0) {
																					v166 = v127
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																					v174 = int32(1)
																				} else {
																					if v151 != 0 {
																						v166 = v127
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																						v174 = int32(1)
																					} else {
																						v174 = v109
																					}
																				}
																			}
																		} else {
																			if v136 != int32(29) {
																				v166 = v127
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																				v174 = int32(1)
																			} else {
																				v174 = v109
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
											v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
											v166 = v162 | int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
											v174 = int32(1)
										}
									}
									if v174 != 0 {
										v201 = v93
										m.G0 = v11 + int32(80)
										return v201
									} else {
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 284, 4)))
										v178 = m.T0[v177].(func(*base.Module, int32) int32)(m, l2)
										mBase = m.M
										v179 = m.ExcPending
										if v179 != 0 {
											return int32(0)
										} else {
											if v178 != 0 {
												v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 92, 4)))
												v182 = m.T0[v181].(func(*base.Module, int32) int32)(m, l2)
												mBase = m.M
												v183 = m.ExcPending
												if v183 != 0 {
													return int32(0)
												} else {
													v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 260, 4)))
													v186 = m.T0[v185].(func(*base.Module, int32, int32, int32) int32)(m, v182, l1, l2)
													mBase = m.M
													v187 = m.ExcPending
													if v187 != 0 {
														return int32(0)
													} else {
														v195 = v186
														v198 = F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej(m, l1, v11+int32(8), l3, v195)
														mBase = m.M
														v199 = m.ExcPending
														if v199 != 0 {
															return int32(0)
														} else {
															v201 = v198
															m.G0 = v11 + int32(80)
															return v201
														}
													}
												}
											} else {
												v188 = int32(6)
												v189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
												if base.Ui32(v188) <= base.Ui32(v189) {
													v192 = v188
												} else {
													v192 = v189
												}
												v195 = v192
												v198 = F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej(m, l1, v11+int32(8), l3, v195)
												mBase = m.M
												v199 = m.ExcPending
												if v199 != 0 {
													return int32(0)
												} else {
													v201 = v198
													m.G0 = v11 + int32(80)
													return v201
												}
											}
										}
									}
								}
							} else {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
								if v64 != int32(2) {
									v87 = v64
									if v87 != 0 {
										v92 = v87
									} else {
										v90 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v90
										v92 = v90
									}
									v93 = int32(1)
									if v92 != v93 {
										v201 = v93
										m.G0 = v11 + int32(80)
										return v201
									} else {
										v98 = v11 + int32(8)
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
										if v99|v100 != 0 {
											v105 = int32(1)
										} else {
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
											v105 = base.B2i32(v102 != int32(0))
										}
										v108 = v11 + int32(44)
										v109 = int32(0)
										v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 32, 4)))
										if v112 == int32(2) {
											v174 = v109
										} else {
											if v105 != 0 {
												v119 = int32(2)
												v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
												if v120 == int32(0) {
													v166 = v119
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
													v174 = int32(1)
												} else {
													v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
													if v123 == int32(0) {
														v166 = v119
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
														v174 = int32(1)
													} else {
														v127 = int32(2)
														v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 28, 1))))
														if v128 != 0 {
															v166 = v127
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
															v174 = int32(1)
														} else {
															v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
															if v133 == int32(0) {
																v174 = v109
															} else {
																v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
																v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+int32(18550527))), 0, 1))))
																if base.Ui32(v136) <= base.Ui32(v139) {
																	v174 = v109
																} else {
																	if v133 != int32(2) {
																		v166 = v127
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																		v174 = int32(1)
																	} else {
																		v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
																		if v143&int32(3) != 0 {
																			v166 = v127
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																			v174 = int32(1)
																		} else {
																			v147 = base.I32_rem_u_s(v143, int32(100))
																			if v147 == int32(0) {
																				v151 = base.I32_rem_u_s(v143, int32(400))
																				if v136 != int32(29) {
																					v166 = v127
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																					v174 = int32(1)
																				} else {
																					if v143 == int32(0) {
																						v166 = v127
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																						v174 = int32(1)
																					} else {
																						if v151 != 0 {
																							v166 = v127
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																							v174 = int32(1)
																						} else {
																							v174 = v109
																						}
																					}
																				}
																			} else {
																				if v136 != int32(29) {
																					v166 = v127
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																					v174 = int32(1)
																				} else {
																					v174 = v109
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
												v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
												v166 = v162 | int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
												v174 = int32(1)
											}
										}
										if v174 != 0 {
											v201 = v93
											m.G0 = v11 + int32(80)
											return v201
										} else {
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 284, 4)))
											v178 = m.T0[v177].(func(*base.Module, int32) int32)(m, l2)
											mBase = m.M
											v179 = m.ExcPending
											if v179 != 0 {
												return int32(0)
											} else {
												if v178 != 0 {
													v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 92, 4)))
													v182 = m.T0[v181].(func(*base.Module, int32) int32)(m, l2)
													mBase = m.M
													v183 = m.ExcPending
													if v183 != 0 {
														return int32(0)
													} else {
														v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
														v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 260, 4)))
														v186 = m.T0[v185].(func(*base.Module, int32, int32, int32) int32)(m, v182, l1, l2)
														mBase = m.M
														v187 = m.ExcPending
														if v187 != 0 {
															return int32(0)
														} else {
															v195 = v186
															v198 = F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej(m, l1, v11+int32(8), l3, v195)
															mBase = m.M
															v199 = m.ExcPending
															if v199 != 0 {
																return int32(0)
															} else {
																v201 = v198
																m.G0 = v11 + int32(80)
																return v201
															}
														}
													}
												} else {
													v188 = int32(6)
													v189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
													if base.Ui32(v188) <= base.Ui32(v189) {
														v192 = v188
													} else {
														v192 = v189
													}
													v195 = v192
													v198 = F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej(m, l1, v11+int32(8), l3, v195)
													mBase = m.M
													v199 = m.ExcPending
													if v199 != 0 {
														return int32(0)
													} else {
														v201 = v198
														m.G0 = v11 + int32(80)
														return v201
													}
												}
											}
										}
									}
								} else {
									v72 = F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t(m, l1, v11+int32(8), v11+int32(44), int32(8388608))
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										if v72 != 0 {
											v74 = int32(-2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v74
											v87 = v74
										} else {
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v77
											base.Simd_p_fx128(m, v11)
											v87 = v77
										}
										if v87 != 0 {
											v92 = v87
										} else {
											v90 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v90
											v92 = v90
										}
										v93 = int32(1)
										if v92 != v93 {
											v201 = v93
											m.G0 = v11 + int32(80)
											return v201
										} else {
											v98 = v11 + int32(8)
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
											if v99|v100 != 0 {
												v105 = int32(1)
											} else {
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
												v105 = base.B2i32(v102 != int32(0))
											}
											v108 = v11 + int32(44)
											v109 = int32(0)
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 32, 4)))
											if v112 == int32(2) {
												v174 = v109
											} else {
												if v105 != 0 {
													v119 = int32(2)
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
													if v120 == int32(0) {
														v166 = v119
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
														v174 = int32(1)
													} else {
														v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
														if v123 == int32(0) {
															v166 = v119
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
															v174 = int32(1)
														} else {
															v127 = int32(2)
															v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 28, 1))))
															if v128 != 0 {
																v166 = v127
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																v174 = int32(1)
															} else {
																v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
																if v133 == int32(0) {
																	v174 = v109
																} else {
																	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 4)))
																	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+int32(18550527))), 0, 1))))
																	if base.Ui32(v136) <= base.Ui32(v139) {
																		v174 = v109
																	} else {
																		if v133 != int32(2) {
																			v166 = v127
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																			v174 = int32(1)
																		} else {
																			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
																			if v143&int32(3) != 0 {
																				v166 = v127
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																				v174 = int32(1)
																			} else {
																				v147 = base.I32_rem_u_s(v143, int32(100))
																				if v147 == int32(0) {
																					v151 = base.I32_rem_u_s(v143, int32(400))
																					if v136 != int32(29) {
																						v166 = v127
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																						v174 = int32(1)
																					} else {
																						if v143 == int32(0) {
																							v166 = v127
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																							v174 = int32(1)
																						} else {
																							if v151 != 0 {
																								v166 = v127
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																								v174 = int32(1)
																							} else {
																								v174 = v109
																							}
																						}
																					}
																				} else {
																					if v136 != int32(29) {
																						v166 = v127
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
																						v174 = int32(1)
																					} else {
																						v174 = v109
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
													v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
													v166 = v162 | int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v166
													v174 = int32(1)
												}
											}
											if v174 != 0 {
												v201 = v93
												m.G0 = v11 + int32(80)
												return v201
											} else {
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 284, 4)))
												v178 = m.T0[v177].(func(*base.Module, int32) int32)(m, l2)
												mBase = m.M
												v179 = m.ExcPending
												if v179 != 0 {
													return int32(0)
												} else {
													if v178 != 0 {
														v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 92, 4)))
														v182 = m.T0[v181].(func(*base.Module, int32) int32)(m, l2)
														mBase = m.M
														v183 = m.ExcPending
														if v183 != 0 {
															return int32(0)
														} else {
															v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 260, 4)))
															v186 = m.T0[v185].(func(*base.Module, int32, int32, int32) int32)(m, v182, l1, l2)
															mBase = m.M
															v187 = m.ExcPending
															if v187 != 0 {
																return int32(0)
															} else {
																v195 = v186
																v198 = F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej(m, l1, v11+int32(8), l3, v195)
																mBase = m.M
																v199 = m.ExcPending
																if v199 != 0 {
																	return int32(0)
																} else {
																	v201 = v198
																	m.G0 = v11 + int32(80)
																	return v201
																}
															}
														}
													} else {
														v188 = int32(6)
														v189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
														if base.Ui32(v188) <= base.Ui32(v189) {
															v192 = v188
														} else {
															v192 = v189
														}
														v195 = v192
														v198 = F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej(m, l1, v11+int32(8), l3, v195)
														mBase = m.M
														v199 = m.ExcPending
														if v199 != 0 {
															return int32(0)
														} else {
															v201 = v198
															m.G0 = v11 + int32(80)
															return v201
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
func F__ZNK29Type_handler_timestamp_common38Item_val_native_with_conversion_resultEP3THDP4ItemP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int64
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v14)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v20 == int32(18769956) {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 156, 4)))
				v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, l2, l1, l3)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v67 = v26
					m.G0 = v10 + int32(48)
					return v67
				}
			} else {
				v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
				if v33&int64(17179869184) == int64(0) {
					v38 = int32(8388640)
				} else {
					v38 = int32(8388672)
				}
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 344, 4)))
				v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l1, v10+int32(12), v38)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					if v41 != 0 {
						v67 = int32(1)
						m.G0 = v10 + int32(48)
						return v67
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 284, 4)))
						v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, l2)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							if v45 != 0 {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
								v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, l2)
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 260, 4)))
									v53 = m.T0[v52].(func(*base.Module, int32, int32, int32) int32)(m, v49, l1, l2)
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										return int32(0)
									} else {
										v62 = v53
										v65 = F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej(m, l1, v10+int32(12), l3, v62)
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											return int32(0)
										} else {
											v67 = v65
											m.G0 = v10 + int32(48)
											return v67
										}
									}
								}
							} else {
								v55 = int32(6)
								v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
								if base.Ui32(v55) <= base.Ui32(v56) {
									v59 = v55
								} else {
									v59 = v56
								}
								v62 = v59
								v65 = F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej(m, l1, v10+int32(12), l3, v62)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									v67 = v65
									m.G0 = v10 + int32(48)
									return v67
								}
							}
						}
					}
				}
			}
		}
	}
}

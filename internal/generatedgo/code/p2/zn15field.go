package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Field_timestamp19store_timestamp_decERK10my_timevalj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v80 int64
	_ = v80
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int64
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	v6 = m.G0
	v8 = v6 - int32(560)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4))) = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
		v18 = v13
	} else {
		v14 = m.G1
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(372))), 0, 4)))
		v18 = v17
	}
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1884, 1))))
	if v21&int32(4) != 0 {
		v24 = int32(64)
	} else {
		v24 = int32(32)
	}
	base.Simd_p_fx149(m, l1, v8)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 304, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		return int32(0)
	} else {
		if v24 != int32(64) {
			if v24 != int32(32) {
				if v24 != 0 {
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v31)<<(uint(int32(3))%32))), 18548192, 4)))
					v45 = base.I32_rem_s(v39, v44)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v39 - v45
				}
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v31)<<(uint(int32(3))%32))), 18548192, 4)))
				v54 = base.I32_rem_s(v48, v53)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v48 - v54
			}
		} else {
			v58 = v8 + int32(8)
			v60 = v8 + int32(556)
			if v31 == int32(6) {
			} else {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31<<(uint(int32(2))%32))), 16949776, 4)))
				v72 = base.I32_div_u_s(v68+int32(500), int32(1000))
				v73 = v65 + v72
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4))) = v73
				if base.Ui32(v73) < base.Ui32(int32(1000000)) {
				} else {
					v78 = base.I32_rem_u_s(v73, int32(1000000))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4))) = v78
					v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = v80 + int64(1)
					if v80 < int64(2147483647) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4))) = int32(999999)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8))) = int64(2147483647)
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v90 | int32(2)
					}
				}
			}
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v31)<<(uint(int32(3))%32))), 18548192, 4)))
			v102 = base.I32_rem_s(v96, v101)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4))) = v96 - v102
		}
		v108 = int32(536)
		base.Simd_p_fx408(m, v8)
		v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 584, 4)))
		m.T0[v113].(func(*base.Module, int32, int32))(m, l0, v8+v108)
		mBase = m.M
		v115 = m.ExcPending
		if v115 != 0 {
			return int32(0)
		} else {
			v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 536, 8)))
			if v116 != int64(0) {
				v141 = int32(0)
				v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4)))
				if v142 == v141 {
					v174 = v141
					m.G0 = v8 + int32(560)
					return v174
				} else {
					v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v145 != 0 {
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 4)))
						v151 = v146
					} else {
						v147 = m.G1
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+int32(372))), 0, 4)))
						v151 = v150
					}
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 10364, 4)))
					if v152 < int32(2) {
						v174 = v141
						m.G0 = v8 + int32(560)
						return v174
					} else {
						v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 10072, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 10072, 8))) = v155 + int64(1)
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 2516, 4)))
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 1056, 4)))
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 16248, 4)))
						v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 688, 4)))
						v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v165
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v162
						F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v151, int32(1), int32(1264), v161, v8)
						mBase = m.M
						v171 = m.ExcPending
						if v171 != 0 {
							return int32(0)
						} else {
							v174 = v141
							m.G0 = v8 + int32(560)
							return v174
						}
					}
				}
			} else {
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 544, 4)))
				if v119 != 0 {
					v141 = int32(0)
					v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4)))
					if v142 == v141 {
						v174 = v141
						m.G0 = v8 + int32(560)
						return v174
					} else {
						v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v145 != 0 {
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 4)))
							v151 = v146
						} else {
							v147 = m.G1
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+int32(372))), 0, 4)))
							v151 = v150
						}
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 10364, 4)))
						if v152 < int32(2) {
							v174 = v141
							m.G0 = v8 + int32(560)
							return v174
						} else {
							v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 10072, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 10072, 8))) = v155 + int64(1)
							v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 2516, 4)))
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 1056, 4)))
							v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 16248, 4)))
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 688, 4)))
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 64, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v165
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v162
							F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v151, int32(1), int32(1264), v161, v8)
							mBase = m.M
							v171 = m.ExcPending
							if v171 != 0 {
								return int32(0)
							} else {
								v174 = v141
								m.G0 = v8 + int32(560)
								return v174
							}
						}
					}
				} else {
					v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
					base.MemoryFill(m, v8+int32(12), int32(0), int32(512))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 532, 4))) = v121
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 528, 4))) = int32(26)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 524, 4))) = int32(8820583)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(16058220)
					F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, int32(1264), v8+int32(8), int32(8634776))
					mBase = m.M
					v140 = m.ExcPending
					if v140 != 0 {
						return int32(0)
					} else {
						v174 = int32(1)
						m.G0 = v8 + int32(560)
						return v174
					}
				}
			}
		}
	}
}
func F__ZN15Field_timestamp5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v43 int64
	_ = v43
	var v46 int64
	_ = v46
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	v3 = l2
	v9 = m.G0
	v11 = v9 - int32(592)
	m.G0 = v11
	base.MemoryFill(m, v11+int32(48), int32(0), int32(516))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 576, 1))) = uint8(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 568, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = int32(16058420)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v22 != 0 {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
		v28 = v23
	} else {
		v24 = m.G1
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(372))), 0, 4)))
		v28 = v27
	}
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1880, 8)))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1884, 1))))
	if v32&int32(4) != 0 {
		v35 = int32(64)
	} else {
		v35 = int32(32)
	}
	if int64(0) <= l1 {
		v43 = l1 >> (uint(int64(63)) % 64)
		if v3 != 0 {
			v46 = l1
		} else {
			v46 = l1 ^ v43 - v43
		}
		v61 = F_number_to_datetime_or_date(m, v46, int32(0), v11+int32(12), base.I64_extend_i32_u(base.I32_wrap_i64(v29)&int32(16777216)|v35&int32(50331648)|int32(8388608)), v11+int32(588))
		mBase = m.M
		if v61 == int64(-1) {
			v67 = int32(-2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v67
		} else {
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
			if v64 != 0 {
			} else {
				v67 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v67
			}
		}
	} else {
		if v3 != 0 {
			v43 = l1 >> (uint(int64(63)) % 64)
			if v3 != 0 {
				v46 = l1
			} else {
				v46 = l1 ^ v43 - v43
			}
			v61 = F_number_to_datetime_or_date(m, v46, int32(0), v11+int32(12), base.I64_extend_i32_u(base.I32_wrap_i64(v29)&int32(16777216)|v35&int32(50331648)|int32(8388608)), v11+int32(588))
			mBase = m.M
			if v61 == int64(-1) {
				v67 = int32(-2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v67
			} else {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
				if v64 != 0 {
				} else {
					v67 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v67
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 4))) = int32(2)
			v67 = int32(-2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v67
		}
	}
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 4)))
	v75 = F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m, l0, v28, v11+int32(12), v11+int32(48), v74)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		return int32(0)
	} else {
		m.G0 = v11 + int32(592)
		return v75
	}
}
func F__ZN15Field_varstring7val_intEv(m *base.Module, l0 int32) int64 {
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
		v19 = v14
	} else {
		v15 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
		v19 = v18
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10447, 1))))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v23 == int32(1) {
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
		v28 = v26
	} else {
		v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))))
		v28 = v27
	}
	v29 = v20 + v23
	v32 = v11 + int32(16)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 64, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, v21, v29, v28, int32(10), v32, v32|int32(4))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		return int64(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = v39
		v49 = (v22 ^ int32(1)) & int32(255) * int32(257)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 46, 2))) = uint16(v49)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v49)
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
		v57 = base.B2i32(v29 == v52) | base.B2i32(v54 != int32(0))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v57)
		F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v11+int32(16), v19, v11+int32(14), int32(8744223), v21, v29, v28)
		mBase = m.M
		v65 = m.ExcPending
		if v65 != 0 {
			return int64(0)
		} else {
			v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8)))
			m.G0 = v11 + int32(48)
			return v66
		}
	}
}
func F__ZN15field_ulonglong11get_max_argEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519684, 0, 4)))
	v7 = F__ZN6String7set_intExbPK15charset_info_st(m, l1, v3, int32(1), v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return l1
	}
}

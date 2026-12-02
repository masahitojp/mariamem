package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5Field13do_field_dateEPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v16 int32
	_ = v16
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 428, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32) int32)(m, v9, v7+int32(12), int32(32))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		if v15 != 0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 192, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v17)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				m.G0 = v7 + int32(48)
				return
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 304, 4)))
			v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v24)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 80, 4)))
				v31 = m.T0[v30].(func(*base.Module, int32, int32, int32) int32)(m, v17, v7+int32(12), v27)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return
				} else {
					m.G0 = v7 + int32(48)
					return
				}
			}
		}
	}
}
func F__ZN5Field17cmp_binary_offsetEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 272, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v4, l1+v4, int32(-1))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F__ZN5Field17store_field_valueEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	if l2 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		base.MemoryCopy(m, v4, l1, l2)
	} else {
	}
	return
}
func F__ZN5Field18do_field_timestampEPK10Copy_field(m *base.Module, l0 int32) {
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
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 32, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32) int32)(m, v3, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		return
	}
}
func F__ZN5Field19load_data_set_valueEPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v6 != 0 {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
		v11 = v7 & (v8 ^ int32(-1))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v11)
	} else {
	}
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4)))
	if v14 == l0 {
		v16 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 524, 1))) = uint8(v16)
	} else {
	}
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 352, 4)))
		v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
		v29 = v23 + int32(base.Ui32(v24)>>(uint(int32(3))%32))&int32(8184)
		v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = v30 | int64(1)<<(uint(base.I64_extend_i32_u(v24))%64)
		return
	}
}
func F__ZN5Field19store_timestamp_decERK10my_timevalj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
		v18 = v13
	} else {
		v14 = m.G1
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(372))), 0, 4)))
		v18 = v17
	}
	v19 = F__ZN8DatetimeC2EP3THDRK10my_timeval(m, v8+int32(12), v18, l1)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 80, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32, int32, int32) int32)(m, l0, v19, l2)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			m.G0 = v8 + int32(48)
			return v25
		}
	}
}
func F__ZN5Field26save_in_field_ignore_valueEb(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 48, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	switch v7 - int32(5) {
	case 0, 1, 25, 35, 36:
		v10 = F__ZN5Field27save_in_field_default_valueEb(m, l0, l1)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			v14 = v10
			return v14
		}
	default:
		v14 = int32(0)
		return v14
	}
}
func F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int64
	_ = v106
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v157 int64
	_ = v157
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v204 int64
	_ = v204
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v244 int64
	_ = v244
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	v5 = int32(0)
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	v16 = F_alloc_root(m, v12, v13+int32(1))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 == int32(0) {
			v265 = v5
			return v265
		} else {
			if v11 != 0 {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v24 != 0 {
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
					v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
					v31 = base.B2i32(v25&v26 != int32(0))
				} else {
					v31 = int32(0)
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v31)
			} else {
			}
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 2))))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 396, 4)))
			v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v16+base.B2i32(v11 != int32(0)), v35, v36, v37)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				switch l3 {
				case 0, 1:
					v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
					v227 = F_alloc_root(m, v225, int32(64))
					mBase = m.M
					v228 = m.ExcPending
					if v228 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v234 = m.ExcPending
						if v234 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v227 == int32(0) {
							v265 = v5
						} else {
							v237 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 2, 1))) = uint8(v237)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 2))) = uint16(v237)
							v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 56, 8))) = int64(4294967299)
							v244 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 48, 8))) = v244
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 36, 8))) = v244
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 24, 4))) = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 20, 4))) = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 16, 4))) = l0
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 8, 8))) = int64(4294967297)
							v253 = int32(18558896)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 32, 4))) = v253
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 28, 4))) = v253
							v257 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 6, 2))) = uint16(v257)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 1))) = uint8(base.B2i32(v241 != v237))
							v265 = v227
						}
						return v265
					}
				case 2:
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
					v89 = F_alloc_root(m, v87, int32(64))
					mBase = m.M
					v90 = m.ExcPending
					if v90 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v89 == int32(0) {
							v265 = v5
							return v265
						} else {
							v99 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 2, 1))) = uint8(v99)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 2))) = uint16(v99)
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 56, 8))) = int64(4294967299)
							v106 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 48, 8))) = v106
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 36, 8))) = v106
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 24, 4))) = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 4))) = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4))) = l0
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 8))) = int64(4294967297)
							v115 = int32(18558896)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 32, 4))) = v115
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 28, 4))) = v115
							v119 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 6, 2))) = uint16(v119)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 1))) = uint8(base.B2i32(v103 != v99))
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v124 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 20, 4))) = int32(18558960)
								v129 = int32(4)
							} else {
								v129 = int32(1)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v129)
							v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
							if v131&int32(4) != 0 {
								return v89
							} else {
								v135 = int32(8)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 1, 1))) = uint8(v135)
								return v89
							}
						}
					}
				case 3:
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
					v44 = F_alloc_root(m, v42, int32(64))
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v44 == int32(0) {
							v265 = v5
							return v265
						} else {
							v54 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2, 1))) = uint8(v54)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 2))) = uint16(v54)
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 56, 8))) = int64(4294967299)
							v61 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 8))) = v61
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 8))) = v61
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4))) = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))) = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4))) = l0
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 8))) = int64(4294967297)
							v70 = int32(18558896)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4))) = v70
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4))) = v70
							v74 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 6, 2))) = uint16(v74)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 1))) = uint8(base.B2i32(v58 != v54))
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v79 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))) = int32(18558960)
								v84 = int32(4)
							} else {
								v84 = int32(1)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v84)
							return v44
						}
					}
				case 4:
					v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
					v187 = F_alloc_root(m, v185, int32(64))
					mBase = m.M
					v188 = m.ExcPending
					if v188 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v194 = m.ExcPending
						if v194 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v187 == int32(0) {
							v265 = v5
							return v265
						} else {
							v197 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 2, 1))) = uint8(v197)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 2))) = uint16(v197)
							v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 56, 8))) = int64(4294967299)
							v204 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 48, 8))) = v204
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 36, 8))) = v204
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 24, 4))) = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 20, 4))) = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 16, 4))) = l0
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 8))) = int64(4294967297)
							v213 = int32(18558896)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 32, 4))) = v213
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 28, 4))) = v213
							v217 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 6, 2))) = uint16(v217)
							v219 = int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 1, 1))) = uint8(v219)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 1))) = uint8(base.B2i32(v201 != v197))
							return v187
						}
					}
				case 5:
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
					v140 = F_alloc_root(m, v138, int32(64))
					mBase = m.M
					v141 = m.ExcPending
					if v141 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v147 = m.ExcPending
						if v147 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v140 == int32(0) {
							v265 = v5
							return v265
						} else {
							v150 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 2, 1))) = uint8(v150)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 2))) = uint16(v150)
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 56, 8))) = int64(4294967299)
							v157 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 48, 8))) = v157
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 36, 8))) = v157
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 24, 4))) = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 20, 4))) = v16
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4))) = l0
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 8))) = int64(4294967297)
							v166 = int32(18558896)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 32, 4))) = v166
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 28, 4))) = v166
							v170 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 6, 2))) = uint16(v170)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 1))) = uint8(base.B2i32(v154 != v150))
							v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
							if v175&int32(4) == v150 {
								v180 = int32(4)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))) = uint8(v180)
							} else {
							}
							v182 = int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 1, 1))) = uint8(v182)
							return v140
						}
					}
				default:
					v265 = v5
					return v265
				}
			}
		}
	}
}
func F__ZN5Field33store_to_statistical_minmax_fieldEPS_P6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 132, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
		if base.Ui32(v20) < base.Ui32(v21) {
			v23 = v20
		} else {
			v23 = v21
		}
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4)))
		v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v18, v19, v19+v23, v23, v10+int32(4))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 48, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v31, v32-v19, int32(18519724))
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				m.G0 = v10 + int32(16)
				return v37
			}
		}
	}
}
func F__ZN5Field5resetEv(m *base.Module, l0 int32) int32 {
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
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 152, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			base.MemoryFill(m, v3, int32(0), v6)
		} else {
		}
		return int32(0)
	}
}
func F__ZN5Field9set_imageEPKhjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	if l2 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		base.MemoryCopy(m, v5, l1, l2)
	} else {
	}
	return
}
func F__ZN5FieldC2EPhjS0_hNS_5utypeEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v17 int64
	_ = v17
	v5 = l4
	v6 = l5
	v8, v8__h = 0x0, 0x0
	v9 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16038456)
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v17
	base.Simd_p_v128_store(m, l0, int32(40), v8, v8__h)
	base.Simd_p_v128_store(m, l0, int32(56), v8, v8__h)
	base.Simd_p_v128_store(m, l0, int32(72), v8, v8__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 103, 1))) = uint8(v9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 89, 1))) = uint8(v9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 1))) = uint8(v6)
	base.Simd_p_v128_store(m, l0, int32(116), v8, v8__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = base.B2i32(l3 == v9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(4607182418800017408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))) = uint16(v9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(8951523)
	return l0
}
func F__ZN5MyCTX4initEPKciPKhjS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v8 == int32(0) {
		return int32(-101)
	} else {
		if l1 == int32(0) {
			return int32(-102)
		} else {
			v18 = int32(0)
			v20 = F_wolfSSL_EVP_CipherInit_ex(m, v8, l1, v18, l3, l5, l2)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				if v20 != int32(1) {
					v26 = int32(-101)
				} else {
					v26 = v18
				}
				return v26
			}
		}
	}
}
func F__ZN5MyCTX6finishEPhPj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = F_wolfSSL_EVP_CipherFinal(m, v6, l1, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != int32(1) {
			v13 = int32(-100)
		} else {
			v13 = int32(0)
		}
		return v13
	}
}
func F__ZN5TABLE10alloc_keysEj(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v17 int32
	_ = v17
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 648, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(16))), 0, 4))) = int32(0)
	v17 = l1 + v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v17 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v17 * int32(120)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v9 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v9 + int32(28)
	v32 = F_multi_alloc_root(m, l0+int32(560), v9)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		return int32(0)
	} else {
		if v32 != 0 {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 648, 4)))
			if v37 != 0 {
				v39 = v37 * int32(120)
				if v39 != 0 {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 260, 4)))
					base.MemoryCopy(m, v40, v41, v39)
				} else {
				}
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 648, 4)))
				v46 = v44 << (uint(int32(2)) % 32)
				if v46 != 0 {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 412, 4)))
					base.MemoryCopy(m, v47, v48, v46)
				} else {
				}
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v51 = v50
			} else {
				v51 = v36
			}
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 260, 4))) = v53
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 412, 4))) = v56
			v59 = l1 << (uint(int32(2)) % 32)
			if v59 != 0 {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 648, 4)))
				base.MemoryFill(m, v56+v61<<(uint(int32(2))%32), int32(0), v59)
			} else {
			}
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 648, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v68 + l1
		} else {
		}
		m.G0 = v9 + int32(32)
		return base.B2i32(v32 == int32(0))
	}
}
func F__ZN5TABLE10delete_rowILb0EEEib(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int64
	_ = v112
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v116 int32
	_ = v116
	var v118 int64
	_ = v118
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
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
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if l1 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v230 = F__ZN7handler13ha_delete_rowEPKh(m, v229, v8)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L5
	} else {
		goto L60
	}
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4692, 1))))
	if v13&int32(2) != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 776, 4)))
	if v17 == int32(2) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 782, 2))))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v21<<(uint(int32(2))%32))), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32, int32) int32)(m, v25, v8+(v26-v28))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v33 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 340, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32, int32) int32)(m, v39, int32(18))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L5
	} else {
		goto L9
	}
L8:
	;
	m.G0 = v7
	return v222
L9:
	;
	if v43 != 0 {
		v222 = v43
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 424, 4)))
	if v46 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	base.MemoryCopy(m, v47, v48, v46)
	goto L13
L12:
	;
	goto L13
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v51 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 596, 4)))
	v60 = v7 - (v53*int32(24)+int32(15))&int32(-16)
	m.G0 = v60
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v65 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v134 = int32(0)
	goto L16
L16:
	;
	F__ZN5TABLE15vers_update_endEv(m, l0)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L5
	} else {
		goto L35
	}
L17:
	;
	v134 = v60
	goto L16
L18:
	;
	goto L17
L19:
	;
	goto L21
L21:
	;
	goto L22
L22:
	;
	v105 = v65
	v106 = v60
	v107 = v64 + int32(4)
	goto L29
L29:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 96, 1))))
	if v109&int32(16) != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L18
L31:
	;
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 8))) = v112
	v116 = int32(0)
	base.Simd_p_fx324(m, v105, v106)
	v118 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 156, 8))) = v118
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 164, 8))) = v118
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 172, 2))) = uint16(v116)
	v126 = v106 + int32(24)
	goto L33
L32:
	;
	v126 = v106
	goto L33
L33:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v127 != 0 {
		v105 = v127
		v106 = v126
		v107 = v107 + int32(4)
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L30
L35:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 780, 2))))
	v140 = int32(2)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v139<<(uint(v140)%32))), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
	v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 782, 2))))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v145<<(uint(v140)%32))), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 268, 4)))
	v153 = m.T0[v152].(func(*base.Module, int32, int32, int32) int32)(m, v143, v144, v150)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L5
	} else {
		goto L38
	}
L36:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 340, 4)))
	v178 = m.T0[v177].(func(*base.Module, int32, int32) int32)(m, v174, int32(19))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L5
	} else {
		goto L45
	}
L37:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v171 = F__ZN7handler13ha_delete_rowEPKh(m, v169, v170)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L5
	} else {
		goto L44
	}
L38:
	;
	if int32(0) < v153 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v160 = F__ZN7handler13ha_update_rowEPKhS1_(m, v157, v158, v159)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L5
	} else {
		goto L40
	}
L40:
	;
	if v160 == int32(121) {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	if v160 == int32(163) {
		goto L37
	} else {
		goto L42
	}
L42:
	;
	if v160 != int32(141) {
		v173 = v160
		goto L36
	} else {
		goto L43
	}
L43:
	;
	goto L37
L44:
	;
	v173 = v171
	goto L36
L45:
	;
	if v134 == int32(0) {
		v222 = v173
		goto L8
	} else {
		goto L46
	}
L46:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v183 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v186 = v183
	v187 = v134
	v189 = v182 + int32(4)
	goto L50
L48:
	;
	goto L49
L49:
	;
	v222 = v173
	goto L8
L50:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 96, 1))))
	if v192&int32(16) != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L49
L52:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 20, 1))))
	if v195 == int32(1) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	v210 = v187
	goto L54
L54:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	if v211 != 0 {
		v186 = v211
		v187 = v210
		v189 = v189 + int32(4)
		goto L50
	} else {
		goto L59
	}
L55:
	;
	v198 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 20, 1))) = uint8(v198)
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
	F_my_free(m, v200)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L5
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v205, v205__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v187+int32(4), int32(0), v205, v205__h)
	v210 = v187 + int32(24)
	goto L54
L58:
	;
	goto L57
L59:
	;
	goto L51
L60:
	;
	m.G0 = v7
	return v230
}
func F__ZN5TABLE20remember_blob_valuesEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v30 int32
	_ = v30
	var v32 int64
	_ = v32
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v57 int32
	_ = v57
	var v59 int64
	_ = v59
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	if v6 == int32(0) {
	} else {
		if l2 == int32(0) {
			v13 = v6
			v14 = l1
			v16 = v5 + int32(4)
			for {
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 1))))
				if v17&int32(16) == int32(0) {
					v40 = v14
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
					if v23 == int32(1) {
						v40 = v14
					} else {
						v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = v26
						v30 = int32(0)
						base.Simd_p_fx324(m, v13, v14)
						v32 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 156, 8))) = v32
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 8))) = v32
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 2))) = uint16(v30)
						v40 = v14 + int32(24)
					}
				}
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				if v43 != 0 {
					v13 = v43
					v14 = v40
					v16 = v16 + int32(4)
					continue
				} else {
					break
				}
				break
			}
		} else {
			v46 = v6
			v47 = l1
			v48 = v5 + int32(4)
			for {
				v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 96, 1))))
				if v50&int32(16) != 0 {
					v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 168, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 8))) = v53
					v57 = int32(0)
					base.Simd_p_fx324(m, v46, v47)
					v59 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 156, 8))) = v59
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 164, 8))) = v59
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 172, 2))) = uint16(v57)
					v67 = v47 + int32(24)
				} else {
					v67 = v47
				}
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
				if v68 != 0 {
					v46 = v68
					v47 = v67
					v48 = v48 + int32(4)
					continue
				} else {
					break
				}
				break
			}
		}
	}
	return
}
func F__ZN5TABLE21vers_switch_partitionEP3THDP10TABLE_LISTP18Open_table_context(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v154 int64
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v174 int32
	_ = v174
	var v177 int64
	_ = v177
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int64
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int64
	_ = v211
	var v213 int64
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v229 int64
	_ = v229
	var v232 int32
	_ = v232
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v263 int64
	_ = v263
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v304 int64
	_ = v304
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v320 int64
	_ = v320
	var v322 int32
	_ = v322
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int64
	_ = v335
	var v338 int64
	_ = v338
	var v346 int32
	_ = v346
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int64
	_ = v395
	var v396 int64
	_ = v396
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v426 int64
	_ = v426
	var v427 int64
	_ = v427
	var v428 int64
	_ = v428
	var v429 int64
	_ = v429
	var v430 int64
	_ = v430
	var v431 int64
	_ = v431
	var v432 int64
	_ = v432
	var v442 int64
	_ = v442
	var v450 int64
	_ = v450
	var v452 int32
	_ = v452
	var v453 int64
	_ = v453
	var v455 int32
	_ = v455
	var v458 int64
	_ = v458
	var v459 int64
	_ = v459
	var v460 int64
	_ = v460
	var v461 int64
	_ = v461
	var v462 int64
	_ = v462
	var v463 int64
	_ = v463
	var v464 int64
	_ = v464
	var v474 int64
	_ = v474
	var v482 int64
	_ = v482
	var v484 int32
	_ = v484
	var v485 int64
	_ = v485
	var v493 int64
	_ = v493
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v522 int64
	_ = v522
	var v523 int64
	_ = v523
	var v524 int64
	_ = v524
	var v525 int64
	_ = v525
	var v526 int64
	_ = v526
	var v527 int64
	_ = v527
	var v528 int64
	_ = v528
	var v538 int64
	_ = v538
	var v546 int64
	_ = v546
	var v548 int32
	_ = v548
	var v549 int64
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v591 int32
	_ = v591
	var v626 int32
	_ = v626
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v701 int32
	_ = v701
	v5 = int32(0)
	v8 = int64(0)
	v23 = m.G0
	v25 = v23 - int32(16)
	m.G0 = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	if v27 == v5 {
		v701 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v25 + int32(16)
	return v701
L2:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 316, 4)))
	if v30 != int32(4) {
		v701 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1200, 1))))
	if v33&int32(2) != 0 {
		v701 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	if v37 == int32(0) {
		v701 = v5
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 556, 4)))
	if v40 < int32(7) {
		v701 = v5
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 756, 4)))
	if v43 < int32(4) {
		v701 = v5
		goto L1
	} else {
		goto L7
	}
L7:
	;
	if v43 == int32(9) {
		v701 = v5
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 652, 4)))
	if v48 == int32(1) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1180, 4)))
	if v87 != 0 {
		goto L24
	} else {
		goto L25
	}
L10:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	switch v52 - int32(4) {
	case 0, 3, 28, 36, 37, 67, 68:
		goto L9
	case 1, 2:
		goto L13
	default:
		goto L11
	case 26:
		goto L12
	}
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 508, 4)))
	if v61 == int32(0) {
		goto L9
	} else {
		goto L16
	}
L12:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4080, 4)))
	if v58 == int32(1) {
		goto L9
	} else {
		goto L15
	}
L13:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4080, 4)))
	if v55 == int32(2) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v701 = v5
	goto L1
L15:
	;
	v701 = v5
	goto L1
L16:
	;
	if v52 != int32(162) {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 40, 4)))
	if v66 == int32(0) {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v66)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return int32(0)
L20:
	;
	v76 = v71 - int32(24)
	if base.Ui32(int32(8)) < base.Ui32(v76) {
		v701 = v5
		goto L1
	} else {
		goto L21
	}
L21:
	;
	if int32(1)<<(uint(v76)%32)&int32(387) == int32(0) {
		v701 = v5
		goto L1
	} else {
		goto L22
	}
L22:
	;
	goto L9
L23:
	;
	v701 = int32(1)
	goto L1
L24:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 344, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v89
	F_my_error(m, int32(1726), int32(0), v25)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L19
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 672, 8)))
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 672, 8))) = v98
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	v101 = m.G0
	v103 = v101 - int32(112)
	m.G0 = v103
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4)))
	v107 = l3 + int32(32)
	if v97 != v98 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L23
L28:
	;
	v110 = v107
	goto L30
L29:
	;
	v110 = int32(0)
	goto L30
L30:
	;
	if v110 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 72, 1))))
	v113 = v111
	goto L33
L32:
	;
	v113 = int32(0)
	goto L33
L33:
	;
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 64, 8)))
	if v114 != int64(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	m.G0 = v103 + int32(112)
	if v626 != 0 {
		goto L23
	} else {
		goto L111
	}
L35:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 272, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 80, 4))) = v120
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 76, 4)))
	if v123 == v125 {
		v301 = v124
		v304 = v8
		v310 = v123
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 56, 4)))
	if int32(19) < v331 {
		v626 = v5
		goto L34
	} else {
		goto L71
	}
L38:
	;
	v319 = int32(0)
	v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 64, 8)))
	if base.Ui64(v304) < base.Ui64(v320) {
		v626 = v319
		goto L34
	} else {
		goto L66
	}
L39:
	;
	v127 = int32(1)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1316, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 332, 4)))
	if base.Ui32(v129) <= base.Ui32(v127) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v132 = v127
	goto L42
L41:
	;
	v132 = v129
	goto L42
L42:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 96, 4)))
	v134 = v132 * v133
	v135 = v132 + v134
	if base.Ui32(v135) <= base.Ui32(v134) {
		v301 = v124
		v304 = v8
		v310 = v123
		goto L38
	} else {
		goto L43
	}
L43:
	;
	v142 = v135
	v147 = v134
	v150 = v123
	v154 = v8
	v156 = v122
	goto L44
L44:
	;
	v159 = v142 - v147
	if v159 == int32(1) {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	v301 = v284
	v304 = v263
	v310 = v283
	goto L38
L46:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4)))
	if v263 == int64(0) {
		goto L58
	} else {
		goto L59
	}
L47:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1296, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+v232<<(uint(int32(2))%32))), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 320, 4)))
	v252 = m.T0[v251].(func(*base.Module, int32, int32) int32)(m, v248, int32(274))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L19
	} else {
		goto L57
	}
L48:
	;
	v229 = int64(0)
	v232 = v147
	goto L47
L49:
	;
	goto L50
L50:
	;
	v174 = v147 << (uint(int32(2)) % 32)
	v177 = int64(0)
	v180 = v147
	v182 = v159 & int32(-2)
	goto L51
L51:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1296, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v174)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 320, 4)))
	v198 = m.T0[v197].(func(*base.Module, int32, int32) int32)(m, v194, int32(274))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L19
	} else {
		goto L53
	}
L52:
	;
	if v159&int32(1) == int32(0) {
		v263 = v213
		goto L46
	} else {
		goto L56
	}
L53:
	;
	v200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 192, 8)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1296, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201+v174+int32(4))), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 320, 4)))
	v209 = m.T0[v208].(func(*base.Module, int32, int32) int32)(m, v205, int32(274))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L19
	} else {
		goto L54
	}
L54:
	;
	v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 192, 8)))
	v213 = v211 + (v177 + v200)
	v216 = int32(2)
	v217 = v180 + v216
	v219 = v182 - v216
	if v219 != 0 {
		v174 = v174 + int32(8)
		v177 = v213
		v180 = v217
		v182 = v219
		goto L51
	} else {
		goto L55
	}
L55:
	;
	goto L52
L56:
	;
	v229 = v213
	v232 = v217
	goto L47
L57:
	;
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 192, 8)))
	v263 = v254 + v229
	goto L46
L58:
	;
	v301 = v278
	v304 = v154
	v310 = v150
	goto L38
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 80, 4))) = v150
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 76, 4)))
	if v283 == v285 {
		v301 = v284
		v304 = v263
		v310 = v283
		goto L38
	} else {
		goto L61
	}
L61:
	;
	v287 = int32(1)
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1316, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 332, 4)))
	if base.Ui32(v289) <= base.Ui32(v287) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v292 = v287
	goto L64
L63:
	;
	v292 = v289
	goto L64
L64:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 96, 4)))
	v294 = v292 * v293
	v295 = v292 + v294
	if base.Ui32(v294) < base.Ui32(v295) {
		v142 = v295
		v147 = v294
		v150 = v283
		v154 = v263
		v156 = v282
		goto L44
	} else {
		goto L65
	}
L65:
	;
	goto L45
L66:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 76, 4)))
	if v322 == v310 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	if v113&int32(1) == int32(0) {
		v626 = v319
		goto L34
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 80, 4))) = v310
	v626 = v319
	goto L34
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(1)
	v626 = v319
	goto L34
L71:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 80, 4)))
	v335 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 48, 8)))
	if int64(2147483646) < v335 {
		v626 = v5
		goto L34
	} else {
		goto L72
	}
L72:
	;
	v338 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7416, 4))))
	if v338 < v335 {
		v626 = v5
		goto L34
	} else {
		goto L73
	}
L73:
	;
	v346 = v100 + int32(16)
	goto L74
L74:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 4, 4)))
	if v365 != v334 {
		v346 = v364
		goto L74
	} else {
		goto L76
	}
L75:
	;
	v371 = v364
	goto L77
L76:
	;
	goto L75
L77:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 4, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 76, 4)))
	if v390 != v392 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v113&int32(1) != 0 {
		goto L84
	} else {
		goto L85
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 80, 4))) = v390
	v395 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 48, 8)))
	v396 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7416, 4))))
	if v395 <= v396 {
		v371 = v389
		goto L77
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	goto L78
L82:
	;
	v626 = v5
	goto L34
L83:
	;
	v626 = v5
	goto L34
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(0)
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630824, 0, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 80, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 48, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 4, 4)))
	m.T0[v410].(func(*base.Module, int32, int32, int32))(m, v403, v103+int32(76), v408)
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L19
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 272, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 4)))
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 344, 4)))
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 352, 4)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 80, 4)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 28, 4))) = int32(8762267)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 24, 4))) = v580
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 20, 4))) = v578
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 16, 4))) = v577
	F_my_error(m, int32(4114), int32(2112), v103+int32(16))
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L19
	} else {
		goto L110
	}
L87:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630824, 0, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7416, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 4, 4)))
	m.T0[v419].(func(*base.Module, int32, int32, int32))(m, v414, v103+int32(40), v417)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L19
	} else {
		goto L88
	}
L88:
	;
	v423 = v103 + int32(40)
	v426 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 24, 4))))
	v427 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 20, 4))))
	v428 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 16, 4))))
	v429 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 12, 4))))
	v430 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 8, 4))))
	v431 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 4, 4))))
	v432 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4))))
	v442 = int64(60)
	v450 = v426 + (v427+(v428+(v429+(v430+(v431+v432*int64(13))<<(uint(int64(5))%64))*int64(24))*v442)*v442)*int64(1000000)
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 28, 1))))
	if v452 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v455 = v103 + int32(76)
	v458 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 24, 4))))
	v459 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 20, 4))))
	v460 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 16, 4))))
	v461 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 12, 4))))
	v462 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 8, 4))))
	v463 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 4, 4))))
	v464 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4))))
	v474 = int64(60)
	v482 = v458 + (v459+(v460+(v461+(v462+(v463+v464*int64(13))<<(uint(int64(5))%64))*int64(24))*v474)*v474)*int64(1000000)
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 28, 1))))
	if v484 != 0 {
		goto L94
	} else {
		goto L95
	}
L90:
	;
	v453 = int64(0) - v450
	goto L92
L91:
	;
	v453 = v450
	goto L92
L92:
	;
	goto L89
L93:
	;
	v493 = v485
	goto L98
L94:
	;
	v485 = int64(0) - v482
	goto L96
L95:
	;
	v485 = v482
	goto L96
L96:
	;
	goto L93
L97:
	;
	v626 = int32(1)
	goto L34
L98:
	;
	if v453 < v493 {
		goto L83
	} else {
		goto L100
	}
L99:
	;
	F_my_error(m, int32(1499), int32(2048), int32(0))
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L19
	} else {
		goto L108
	}
L100:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 224, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 56, 4)))
	v516 = F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m, l1, v103+int32(76), v512, v511+int32(8), int32(1))
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L19
	} else {
		goto L101
	}
L101:
	;
	if v516 != 0 {
		goto L97
	} else {
		goto L102
	}
L102:
	;
	v519 = v103 + int32(76)
	v522 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 24, 4))))
	v523 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 20, 4))))
	v524 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 16, 4))))
	v525 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 12, 4))))
	v526 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 8, 4))))
	v527 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 4, 4))))
	v528 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 4))))
	v538 = int64(60)
	v546 = v522 + (v523+(v524+(v525+(v526+(v527+v528*int64(13))<<(uint(int64(5))%64))*int64(24))*v538)*v538)*int64(1000000)
	v548 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 28, 1))))
	if v548 != 0 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v552 = v550 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v552
	if v552 != int32(8190) {
		v493 = v549
		goto L98
	} else {
		goto L107
	}
L104:
	;
	v549 = int64(0) - v546
	goto L106
L105:
	;
	v549 = v546
	goto L106
L106:
	;
	goto L103
L107:
	;
	goto L99
L108:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 272, 4)))
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 4)))
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 344, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4))) = v564
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = v563
	F_my_error(m, int32(4189), int32(0), v103)
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L19
	} else {
		goto L109
	}
L109:
	;
	goto L97
L110:
	;
	goto L83
L111:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v639 == int32(0) {
		v701 = v5
		goto L1
	} else {
		goto L112
	}
L112:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v645 = F___pthread_mutex_lock(m, v642+int32(176))
	mBase = m.M
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v647 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 828, 1))))
	if v647 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v664 = F___pthread_mutex_unlock(m, v661+int32(176))
	mBase = m.M
	F__ZN18Open_table_context22request_backoff_actionENS_22enum_open_table_actionEP10TABLE_LIST(m, l3, v660, v659)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L19
	} else {
		goto L117
	}
L114:
	;
	v650 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 828, 1))) = uint8(v650)
	v659 = l2
	v660 = int32(5)
	goto L113
L115:
	;
	goto L116
L116:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 672, 8))) = int64(0)
	v655 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v655
	v659 = v655
	v660 = int32(2)
	goto L113
L117:
	;
	goto L23
}
func F__ZN5TABLE22is_filled_at_executionEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v4 = int32(1)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v5 == int32(0) {
		v19 = v4
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4)))
		if v8 != 0 {
			v19 = v4
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 108, 4)))
			if v9 != 0 {
				v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 1))))
				v12 = v10
			} else {
				v12 = int32(0)
			}
			if v12&int32(1) != 0 {
				v19 = v4
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4)))
				v19 = base.B2i32(v16 != int32(0))
			}
		}
	}
	return v19
}
func F__ZN5TABLE30mark_virtual_columns_for_writeEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int64
	_ = v48
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v65 int64
	_ = v65
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int64
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v145 int64
	_ = v145
	var v146 int64
	_ = v146
	var v147 int32
	_ = v147
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	var v171 int64
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v190 int32
	_ = v190
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264, v264__h uint64
	_, _ = v264, v264__h
	var v266, v266__h uint64
	_, _ = v266, v266__h
	var v267, v267__h uint64
	_, _ = v267, v267__h
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v299 int64
	_ = v299
	var v300 int64
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v318 int64
	_ = v318
	var v319 int64
	_ = v319
	var v322 int32
	_ = v322
	var v325 int64
	_ = v325
	var v330 int64
	_ = v330
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v359 int32
	_ = v359
	var v361 int64
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v369 int64
	_ = v369
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v382 int64
	_ = v382
	var v384 int64
	_ = v384
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int64
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v435 int64
	_ = v435
	var v437 int64
	_ = v437
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int64
	_ = v447
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v498 int32
	_ = v498
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v18 == v3 {
		v498 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(48)
	return v498
L2:
	;
	if l1 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v467&int32(1) == int32(0) {
		v498 = v3
		goto L1
	} else {
		goto L86
	}
L4:
	;
	v24 = l0 + int32(240)
	v29 = int32(0)
	v30 = v18
	v31 = v17 + int32(4)
	goto L7
L5:
	;
	goto L6
L6:
	;
	v347 = int32(0)
	v348 = v18
	v349 = v17 + int32(4)
	goto L67
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100, 2))))
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(base.Ui32(v42)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v48)>>(uint(base.I64_extend_i32_u(v42))%64))&int64(1)) != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v467 = v335
	goto L3
L9:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v342 != 0 {
		v29 = v335
		v30 = v342
		v31 = v31 + int32(4)
		goto L7
	} else {
		goto L66
	}
L10:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v62 = v57 + int32(base.Ui32(v42)>>(uint(int32(3))%32))&int32(536870904)
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8)))
	v65 = base.I64_extend_i32_u(v42)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8))) = v63 | int64(1)<<(uint(v65)%64)
	v72 = base.I32_wrap_i64(int64(base.Ui64(v63)>>(uint(v65)%64))) & int32(1)
	goto L13
L11:
	;
	goto L12
L12:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 124, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	if v97 != int32(1) {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	if v72 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 124, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4)))
	v77 = int64(4294967784)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 8))) = v77
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 8))) = v77
	v87 = m.T0[v80].(func(*base.Module, int32, int32, int32, int32) int32)(m, v76, v15+int32(32), int32(0), int32(1))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v335 = v29 | base.B2i32(v72 != int32(0))
	goto L9
L17:
	;
	return int32(0)
L18:
	;
	goto L16
L19:
	;
	v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 97, 2))))
	if v100&int32(6208) == int32(0) {
		v335 = v29
		goto L9
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v113 = int32(base.Ui32(v107+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v113 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L21
L23:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	base.MemoryFill(m, v114, int32(0), v113)
	goto L25
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v24
	v118 = int64(4294967784)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 8))) = v118
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = v118
	v128 = m.T0[v121].(func(*base.Module, int32, int32, int32, int32) int32)(m, v106, v15+int32(24), int32(0), int32(1))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L17
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v105
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v138 = v137
	v139 = v136
	goto L28
L27:
	;
	if v159 == int32(0) {
		v335 = v29
		goto L9
	} else {
		goto L34
	}
L28:
	;
	if base.Ui32(v135) < base.Ui32(v138) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v159 = int32(1)
	goto L27
L30:
	;
	v159 = int32(0)
	goto L27
L31:
	;
	goto L32
L32:
	;
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8)))
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 8)))
	v147 = int32(8)
	if v145&v146 == int64(0) {
		v138 = v138 + v147
		v139 = v139 + v147
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L29
L34:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100, 2))))
	v165 = int32(3)
	v167 = int32(8184)
	v169 = v163 + int32(base.Ui32(v164)>>(uint(v165)%32))&v167
	v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 8)))
	v171 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 8))) = v170 | v171<<(uint(base.I64_extend_i32_u(v164))%64)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 100, 2))))
	v183 = v177 + int32(base.Ui32(v178)>>(uint(v165)%32))&v167
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8))) = v184 | v171<<(uint(base.I64_extend_i32_u(v178))%64)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 16, 4)))
	v202 = int32(63)
	v204 = int32(6)
	v205 = int32(base.Ui32(v201+v202) >> (uint(v204) % 32))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	v210 = int32(base.Ui32(v206+v202) >> (uint(v204) % 32))
	if base.Ui32(v205) < base.Ui32(v210) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v335 = int32(1)
	goto L9
L36:
	;
	v318 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 8)))
	v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 8)))
	if base.Ui32(v201) < base.Ui32(v206) {
		goto L60
	} else {
		goto L61
	}
L37:
	;
	v212 = v205
	goto L39
L38:
	;
	v212 = v210
	goto L39
L39:
	;
	if base.Ui32(v212) < base.Ui32(int32(2)) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v308 = v200
	v309 = v199
	goto L36
L41:
	;
	goto L42
L42:
	;
	v216 = v199 ^ int32(-1)
	v219 = v199 + v212<<(uint(int32(3))%32)
	v220 = int32(8)
	v221 = v219 - v220
	v223 = v199 + v220
	if base.Ui32(v223) < base.Ui32(v221) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v289 = v279
	v290 = v280
	goto L57
L44:
	;
	v279 = v200
	v280 = v199
	goto L43
L45:
	;
	v225 = v221
	goto L47
L46:
	;
	v225 = v223
	goto L47
L47:
	;
	v226 = v216 + v225
	if base.Ui32(v226) < base.Ui32(int32(152)) {
		goto L44
	} else {
		goto L48
	}
L48:
	;
	v230 = v219 - int32(8)
	if base.Ui32(v223) < base.Ui32(v230) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v232 = v230
	goto L51
L50:
	;
	v232 = v223
	goto L51
L51:
	;
	v237 = (v232+v216)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v199) < base.Ui32(v200+v237))&base.B2i32(base.Ui32(v200) < base.Ui32(v237+v199)) != 0 {
		goto L44
	} else {
		goto L52
	}
L52:
	;
	v243 = int32(3)
	v246 = int32(base.Ui32(v226)>>(uint(v243)%32)) + int32(1)
	v248 = v246 & int32(1073741822)
	v250 = v248 << (uint(v243) % 32)
	v251 = v200 + v250
	v252 = v250 + v199
	v255 = v199
	v256 = v200
	v257 = v248
	goto L53
L53:
	;
	v263 = int32(0)
	base.Simd_p_fx108(m, v255, v256)
	v270 = int32(16)
	v275 = v257 - int32(2)
	if v275 != 0 {
		v255 = v255 + v270
		v256 = v256 + v270
		v257 = v275
		goto L53
	} else {
		goto L55
	}
L54:
	;
	if v248 == v246 {
		v308 = v251
		v309 = v252
		goto L36
	} else {
		goto L56
	}
L55:
	;
	goto L54
L56:
	;
	v279 = v251
	v280 = v252
	goto L43
L57:
	;
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 8)))
	v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 8))) = v299 | v300
	v303 = int32(8)
	v304 = v289 + v303
	v306 = v290 + v303
	if base.Ui32(v306) < base.Ui32(v221) {
		v289 = v304
		v290 = v306
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v308 = v304
	v309 = v306
	goto L36
L59:
	;
	goto L58
L60:
	;
	v322 = v201
	goto L62
L61:
	;
	v322 = v206
	goto L62
L62:
	;
	v325 = int64(-1)
	if v322&int32(63) != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v330 = int64(-1)<<(uint(base.I64_extend_i32_u(v322))%64) ^ v325
	goto L65
L64:
	;
	v330 = v325
	goto L65
L65:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 8))) = v318 | v319&v330
	goto L35
L66:
	;
	goto L8
L67:
	;
	v359 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 100, 2))))
	v361 = int64(1) << (uint(base.I64_extend_i32_u(v359)) % 64)
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	v368 = v363 + int32(base.Ui32(v359)>>(uint(int32(3))%32))&int32(8184)
	v369 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 8)))
	if v361&v369 != int64(0) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v467 = v459
	goto L3
L69:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	if v465 != 0 {
		v347 = v459
		v348 = v465
		v349 = v349 + int32(4)
		goto L67
	} else {
		goto L85
	}
L70:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	v381 = v376 + int32(base.Ui32(v359)>>(uint(int32(3))%32))&int32(536870904)
	v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 8)))
	v384 = base.I64_extend_i32_u(v359)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 8))) = v382 | int64(1)<<(uint(v384)%64)
	v391 = base.I32_wrap_i64(int64(base.Ui64(v382)>>(uint(v384)%64))) & int32(1)
	goto L73
L71:
	;
	goto L72
L72:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 124, 4)))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 4, 4)))
	if v414 != int32(1) {
		goto L78
	} else {
		goto L79
	}
L73:
	;
	if v391 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 124, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 4)))
	v396 = int64(4294967784)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 8))) = v396
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = v396
	v406 = m.T0[v399].(func(*base.Module, int32, int32, int32, int32) int32)(m, v395, v15+int32(16), int32(0), int32(1))
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L17
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v459 = v347 | base.B2i32(v391 != int32(0))
	goto L69
L77:
	;
	goto L76
L78:
	;
	v417 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 97, 2))))
	if v417&int32(6208) == int32(0) {
		v459 = v347
		goto L69
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 8))) = v361 | v369
	v424 = int32(1)
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v426 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 100, 2))))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4)))
	v434 = v429 + int32(base.Ui32(v426)>>(uint(int32(3))%32))&int32(536870904)
	v435 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 8)))
	v437 = base.I64_extend_i32_u(v426)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 8))) = v435 | int64(1)<<(uint(v437)%64)
	goto L82
L81:
	;
	goto L80
L82:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v435)>>(uint(v437)%64)))&v424 != 0 {
		v459 = v424
		goto L69
	} else {
		goto L83
	}
L83:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 124, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 12, 4)))
	v447 = int64(4294967784)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 8))) = v447
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v447
	v457 = m.T0[v450].(func(*base.Module, int32, int32, int32, int32) int32)(m, v446, v15+int32(8), int32(0), int32(1))
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L17
	} else {
		goto L84
	}
L84:
	;
	v459 = v424
	goto L69
L85:
	;
	goto L68
L86:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 4)))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 120, 4)))
	m.T0[v485].(func(*base.Module, int32, int32))(m, v482, int32(0))
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L17
	} else {
		goto L87
	}
L87:
	;
	v498 = int32(1)
	goto L1
}
func F__ZN5TABLE31update_engine_independent_statsEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 284, 4)))
	if v6 == v8 {
		return
	} else {
		v12 = F___pthread_mutex_lock(m, v7+int32(176))
		mBase = m.M
		if v6 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
			v15 = v13 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v15
			v21 = base.B2i32(v15 != int32(0))
		} else {
			v21 = int32(1)
		}
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 284, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4))) = v23
		if v23 != 0 {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v25 + int32(1)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v30 = v29
		} else {
			v30 = v22
		}
		v33 = F___pthread_mutex_unlock(m, v30+int32(176))
		mBase = m.M
		if v21 != 0 {
			return
		} else {
			v34 = F__ZN19TABLE_STATISTICS_CBD2Ev(m, v6)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				if v34 == int32(0) {
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v39 == int32(0) {
					} else {
						v43 = F_malloc_usable_size(m, v34)
						mBase = m.M
						v46 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v43))
					}
				}
				F_dlfree(m, v34)
				mBase = m.M
				return
			}
		}
	}
}
func F__ZN5log_t6attachE10log_file_ty(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v152 int64
	_ = v152
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744032, 0, 8))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744180, 0, 4))) = l0
	goto L2
L1:
	;
	m.G0 = v7 + int32(16)
	return v170
L2:
	;
	if l1 == int64(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v170 = v153
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L47
	} else {
		goto L48
	}
L5:
	;
	v54 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744232, 0, 1))) = uint8(v54)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744024, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v57
	v62 = F_my_large_malloc(m, v7+int32(4), v54)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L4
	} else {
		goto L21
	}
L6:
	;
	if base.Ui64(int64(4294967295)) < base.Ui64(l1) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519688, 0, 4)))
	if base.Ui32(int32(4096)) < base.Ui32(v18) {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744232, 0, 1))))
	if v22 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v26 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742784, 0, 4)))
	if v30 < int32(2) {
		goto L5
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v34 = int32(1)
	v36 = F___wrap_mmap(m, base.I32_wrap_i64(l1), v34, v34, l0)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L4
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	if v36 == int32(-1) {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744176, 0, 4))) = int32(12555)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4))) = v36
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616808, 0, 4))) = int32(12524)
	goto L19
L19:
	;
	v170 = int32(1)
	goto L1
L20:
	;
	v152 = int64(0)
	v153 = int32(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8))), uint64(v152))
	F__Z15sql_print_errorPKcz(m, int32(8800136), v153)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L4
	} else {
		goto L46
	}
L21:
	;
	if v62 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4))) = int32(0)
	goto L20
L23:
	;
	goto L24
L24:
	;
	v69 = int32(0)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v72 = base.AtomicRmwAdd32(m, v69, int32(27547716), v70)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4))) = v62
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744024, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v76
	v81 = F_my_large_malloc(m, v7+int32(8), v69)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L4
	} else {
		goto L26
	}
L25:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744024, 0, 4)))
	v143 = base.AtomicRmwSub32(m, int32(0), int32(27547716), v141)
	F_my_large_free(m, v138, v141)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L4
	} else {
		goto L45
	}
L26:
	;
	if v81 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4))) = int32(0)
	goto L25
L28:
	;
	goto L29
L29:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v91 = base.AtomicRmwAdd32(m, int32(0), int32(27547716), v89)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4))) = v81
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744224, 0, 4)))
	v98 = F___wrap_posix_memalign(m, v7+int32(12), v97, v97)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L4
	} else {
		goto L30
	}
L30:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	if v98 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v103 = int32(0)
	goto L33
L32:
	;
	v103 = v102
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744264, 0, 4))) = v103
	if v103 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744024, 0, 4)))
	v113 = base.AtomicRmwSub32(m, int32(0), int32(27547716), v111)
	F_my_large_free(m, v108, v111)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L4
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744176, 0, 4))) = int32(12555)
	goto L38
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4))) = int32(0)
	goto L25
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616808, 0, 4))) = int32(12524)
	goto L41
L39:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744224, 0, 4)))
	if v129 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L39
L42:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744264, 0, 4)))
	base.MemoryFill(m, v131, int32(0), v129)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v170 = int32(1)
	goto L1
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4))) = int32(0)
	goto L20
L46:
	;
	goto L3
L47:
	;
	return int32(0)
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN5tpool10task_group14cancel_pendingEPNS_4taskE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	v8 = m.G0
	v10 = l0 + int32(24)
	F__ZNSt3__25mutex4lockEv(m, v10)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if l1 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
	F__ZNSt3__25mutex6unlockEv(m, v10)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v19 != v20 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	return
L7:
	;
	v25 = v19
	goto L10
L8:
	;
	goto L9
L9:
	;
	F__ZNSt3__25mutex6unlockEv(m, v10)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L1
	} else {
		goto L21
	}
L10:
	;
	v30 = v25 << (uint(int32(2)) % 32)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v31)), 0, 4)))
	if l1 == v33 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	goto L15
L13:
	;
	goto L14
L14:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v53 = base.I32_rem_u_s(v25+int32(1), v52)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v53 != v54 {
		v25 = v53
		goto L10
	} else {
		goto L20
	}
L15:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	m.T0[v36].(func(*base.Module, int32))(m, v33)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v30)), 0, 4))) = int32(0)
	goto L14
L17:
	;
	v39 = int32(m.ExcTag)
	v40 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	F__ZNSt3__25mutex6unlockEv(m, v10)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	{
		m.ExcTag = uint32(v39)
		m.ExcVals[0] = uint64(v40)
		m.ExcPending = 1
	}
	goto L1
L20:
	;
	goto L11
L21:
	;
	return
}
func F__ZN5tpool13simulated_aio22simulated_aio_callbackEPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	goto L1
L1:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v7 {
	case 0:
		goto L5
	case 1:
		goto L7
	default:
		goto L6
	}
L2:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	m.T0[v51].(func(*base.Module, int32, int32))(m, v47, l0+int32(44))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L8
	} else {
		goto L15
	}
L3:
	;
	goto L2
L4:
	;
	if v20 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v19 = F___wrap_pread(m, v15, v16, v17, v18)
	mBase = m.M
	v20 = v19
	goto L4
L6:
	;
	F_abort(m)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v12 = F___wrap_pwrite(m, v8, v9, v10, v11)
	mBase = m.M
	v20 = v12
	goto L4
L8:
	;
	return
L9:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
	v25 = m.G1
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v26
	goto L3
L11:
	;
	goto L12
L12:
	;
	v28 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v20
	if v20 == v28 {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v33 == v20 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v33 - v20
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v37 + v20
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v40 + base.I64_extend_i32_u(v20)
	goto L1
L15:
	;
	return
}
func F__ZN5tpool4task7executeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int64
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = m.G0
	v12 = v9 + int32(24)
	F__ZNSt3__25mutex4lockEv(m, v12)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	m.T0[v132].(func(*base.Module, int32))(m, v131)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L4
	} else {
		goto L38
	}
L4:
	;
	return
L5:
	;
	goto L7
L6:
	;
	return
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 4)))
	v17 = base.B2i32(v15 != v16)
	if v17 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v114 = int32(m.ExcTag)
	v115 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	if v17 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L10:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v24 = base.I32_rem_u_s(v20+int32(1), v23)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	if v24 == v25 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4))) = v15 + int32(1)
	v58 = l0
	goto L21
L13:
	;
	if base.Ui32(v20) < base.Ui32(v24) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v37 = v20
	goto L15
L15:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v37<<(uint(int32(2))%32))), 0, 4))) = l0
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v43 + int64(1)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v51 = base.I32_rem_u_s(v47+int32(1), v50)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v51
	F__ZNSt3__25mutex6unlockEv(m, v12)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L9
	} else {
		goto L20
	}
L16:
	;
	v30 = v23
	goto L18
L17:
	;
	v30 = int32(0)
	goto L18
L18:
	;
	F__ZN5tpool14circular_queueIPNS_4taskEE6resizeEm(m, v9, v20-v24+v30+int32(1024))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L9
	} else {
		goto L19
	}
L19:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v37 = v36
	goto L15
L20:
	;
	goto L6
L21:
	;
	F__ZNSt3__25mutex6unlockEv(m, v12)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L9
	} else {
		goto L23
	}
L22:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4))) = v100 - int32(1)
	F__ZNSt3__25mutex6unlockEv(m, v12)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L9
	} else {
		goto L33
	}
L23:
	;
	if v58 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	F__ZNSt3__25mutex4lockEv(m, v12)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L9
	} else {
		goto L29
	}
L25:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	m.T0[v71].(func(*base.Module, int32))(m, v70)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L9
	} else {
		goto L26
	}
L26:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 1))))
	if v74 != int32(1) {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
	m.T0[v78].(func(*base.Module, int32))(m, v58)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L9
	} else {
		goto L28
	}
L28:
	;
	goto L24
L29:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 8))) = v83 + int64(1)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	if v87 != v88 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v87<<(uint(int32(2))%32))), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v98 = base.I32_rem_u_s(v87+int32(1), v97)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v98
	v58 = v94
	goto L21
L31:
	;
	goto L32
L32:
	;
	goto L22
L33:
	;
	goto L6
L34:
	;
	F__ZNSt3__25mutex6unlockEv(m, v12)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L4
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	{
		m.ExcTag = uint32(v114)
		m.ExcVals[0] = uint64(v115)
		m.ExcPending = 1
	}
	goto L4
L37:
	;
	goto L36
L38:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
	m.T0[v136].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L4
	} else {
		goto L39
	}
L39:
	;
	return
}

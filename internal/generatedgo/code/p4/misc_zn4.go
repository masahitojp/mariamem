package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN41MDL_deadlock_and_lock_abort_error_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	if l2 == int32(1213) {
		v15 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v15)
		v18 = v15
	} else {
		if l2 == int32(1689) {
			v15 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v15)
			v18 = v15
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
			v18 = v14
		}
	}
	return v18 & int32(1)
}
func F__ZN44Frame_unbounded_following_set_count_no_nulls14next_partitionEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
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
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v6 = l0 + int32(24)
	v7 = F__ZN17Table_read_cursor5fetchEv(m, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	return
L3:
	;
	if v7 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v11 = int64(0)
	goto L5
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 348, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L2
	} else {
		goto L7
	}
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v30 = v27
	goto L10
L7:
	;
	v22 = v11 + base.I64_extend_i32_u(v17^int32(1))
	v23 = F__ZN21Partition_read_cursor4nextEv(m, v6)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	if v23 == int32(0) {
		v11 = v22
		goto L5
	} else {
		goto L9
	}
L9:
	;
	goto L6
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	if v32 == int32(0) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 924, 4)))
	m.T0[v36].(func(*base.Module, int32, int64))(m, v32, v22)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v30 = v39
	goto L10
}
func F__ZN4Item10check_colsEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	if l1 != int32(1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = l1
		F_my_error(m, int32(1241), int32(0), v5)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			m.G0 = v5 + int32(16)
			return base.B2i32(l1 != int32(1))
		}
	} else {
		m.G0 = v5 + int32(16)
		return base.B2i32(l1 != int32(1))
	}
}
func F__ZN4Item11save_resultEP5Field(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 184, 4)))
	m.T0[v4].(func(*base.Module, int32, int32))(m, l0, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		return
	}
}
func F__ZN4Item14set_expr_cacheEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101, v101__h uint64
	_, _ = v101, v101__h
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int64
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v176 int64
	_ = v176
	var v188 int32
	_ = v188
	var v193, v193__h uint64
	_, _ = v193, v193__h
	var v210 int32
	_ = v210
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v16 = F_alloc_root(m, v14, int32(108))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		m.ExcPending = 0
		m.G0 = v12
		F__ZSt9terminatev(m)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v16 == int32(0) {
			v227 = v3
			m.G0 = v12 + int32(16)
			return v227
		} else {
			v28 = m.G0
			v29 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v29
			v31 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10, 1))) = uint8(v31)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 2))) = uint16(v31)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v31
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16258368)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = int32(6)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v29
			v45, v45__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v16, int32(32), v45, v45__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 2))) = uint16(v31)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 8))) = int64(-72057594037927932)
			v52 = int32(61)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 1))) = uint8(v52)
			if v38&int32(4096) != 0 {
				v58 = int32(223)
			} else {
				v58 = int32(255)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v58
			v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 8))) = v61
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 8))) = v61
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v64
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
			v68 = v16 + int32(4)
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 2320, 4)))
			if v70 == int32(0) {
			} else {
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 560, 4)))
				v74 = int32(1)
				if base.Ui32(v74) < base.Ui32(v73-v74) {
				} else {
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 512, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 512, 4))) = v78 + int32(1)
				}
			}
			v82 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = v82
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v82
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16271204)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 4))) = int32(18584248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 100, 4))) = v16 + int32(96)
			v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 2))))
			v98 = v96 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 2))) = uint16(v98)
			v100 = int32(4)
			base.Simd_p_fx608(m, l0, v68)
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 16, 4))) = v104
			v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v111 = v96 | v106&int32(33) | v100
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 2))) = uint16(v111)
			v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 70, 2))))
			v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
			v115 = v113 | v114
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 70, 2))) = uint16(v115)
			v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 8))) = v117
			v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 92, 4)))
			v121 = m.T0[v120].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v122 = m.ExcPending
			if v122 != 0 {
				v137 = int32(m.ExcTag)
				v138 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v28
				v141 = F__ZN16Item_basic_valueD2Ev(m, v16)
				mBase = m.M
				v142 = m.ExcPending
				if v142 != 0 {
				} else {
					{
						m.ExcTag = uint32(v137)
						m.ExcVals[0] = uint64(v138)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 508, 4)))
				v125 = m.T0[v124].(func(*base.Module, int32, int32, int32) int32)(m, v121, l1, l0)
				mBase = m.M
				v126 = m.ExcPending
				if v126 != 0 {
					v137 = int32(m.ExcTag)
					v138 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v28
					v141 = F__ZN16Item_basic_valueD2Ev(m, v16)
					mBase = m.M
					v142 = m.ExcPending
					if v142 != 0 {
					} else {
						{
							m.ExcTag = uint32(v137)
							m.ExcVals[0] = uint64(v138)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4))) = v125
					if v125 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v16
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 44, 4)))
						v149 = m.T0[v148].(func(*base.Module, int32, int32, int32) int32)(m, v16, l1, v12+int32(12))
						mBase = m.M
						v150 = m.ExcPending
						if v150 != 0 {
							return int32(0)
						} else {
							if v149 != 0 {
								v227 = v3
								m.G0 = v12 + int32(16)
								return v227
							} else {
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								v152 = m.G1
								v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+int32(372))), 0, 4)))
								v157 = F_thd_alloc(m, v155, int32(248))
								mBase = m.M
								v158 = m.ExcPending
								if v158 != 0 {
									m.ExcPending = 0
									m.G0 = v12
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
									if v157 != 0 {
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 92, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = int32(16948496)
										v170 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 116, 4))) = v170
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 108, 1))) = uint8(v170)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 100, 4))) = v170
										v176 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 92, 8))) = v176
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 20, 8))) = v176
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 12, 4))) = int32(18584248)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 119, 4))) = v170
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 16, 4))) = v157 + int32(12)
										v188 = v157 + int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 72, 4))) = v170
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 64, 8))) = v176
										v193, v193__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v188, int32(80), v193, v193__h)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 104, 4))) = v170
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 96, 4))) = int32(1)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 113, 2))) = uint16(v170)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 109, 2))) = uint16(v170)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 28, 4))) = int32(8642653)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 236, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 232, 4))) = v167
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 228, 4))) = v151 + int32(96)
										v210 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 136, 4))) = v210
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 132, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 128, 4))) = v210
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 244, 1))) = uint8(v210)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 88, 4))) = v157
									v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									if v157 != 0 {
										v222 = v220
									} else {
										v222 = int32(0)
									}
									v227 = v222
									m.G0 = v12 + int32(16)
									return v227
								}
							}
						}
					} else {
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 4)))
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
						v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 860, 4)))
						v133 = m.T0[v132].(func(*base.Module, int32, int32, int32) int32)(m, v125, l1, v130)
						mBase = m.M
						v134 = m.ExcPending
						if v134 != 0 {
							v137 = int32(m.ExcTag)
							v138 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v28
							v141 = F__ZN16Item_basic_valueD2Ev(m, v16)
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
							} else {
								{
									m.ExcTag = uint32(v137)
									m.ExcVals[0] = uint64(v138)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v16
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 44, 4)))
							v149 = m.T0[v148].(func(*base.Module, int32, int32, int32) int32)(m, v16, l1, v12+int32(12))
							mBase = m.M
							v150 = m.ExcPending
							if v150 != 0 {
								return int32(0)
							} else {
								if v149 != 0 {
									v227 = v3
									m.G0 = v12 + int32(16)
									return v227
								} else {
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									v152 = m.G1
									v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+int32(372))), 0, 4)))
									v157 = F_thd_alloc(m, v155, int32(248))
									mBase = m.M
									v158 = m.ExcPending
									if v158 != 0 {
										m.ExcPending = 0
										m.G0 = v12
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
										if v157 != 0 {
											v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 92, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = int32(16948496)
											v170 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 116, 4))) = v170
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 108, 1))) = uint8(v170)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 100, 4))) = v170
											v176 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 92, 8))) = v176
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 20, 8))) = v176
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 12, 4))) = int32(18584248)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 119, 4))) = v170
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 16, 4))) = v157 + int32(12)
											v188 = v157 + int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 72, 4))) = v170
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 64, 8))) = v176
											v193, v193__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v188, int32(80), v193, v193__h)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 104, 4))) = v170
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 96, 4))) = int32(1)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 113, 2))) = uint16(v170)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 109, 2))) = uint16(v170)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 28, 4))) = int32(8642653)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 236, 8))) = int64(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 232, 4))) = v167
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 228, 4))) = v151 + int32(96)
											v210 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 136, 4))) = v210
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 132, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 128, 4))) = v210
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 244, 1))) = uint8(v210)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 88, 4))) = v157
										v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
										if v157 != 0 {
											v222 = v220
										} else {
											v222 = int32(0)
										}
										v227 = v222
										m.G0 = v12 + int32(16)
										return v227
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
func F__ZN4Item14top_level_itemEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	v2 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v4 = v2 | int32(64)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v4)
	return
}
func F__ZN4Item16set_join_tab_idxEh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = l1
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
	if base.Ui32(v2) < base.Ui32(v3) {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v2)
	} else {
	}
	return
}
func F__ZN4Item17top_level_compileEP3THDMS_FbPPhES3_MS_FPS_S1_S2_ES2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 8))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v14
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 420, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v15
	v24 = m.T0[v19].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, v12+int32(8), l3, v12, l5)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		m.G0 = v12 + int32(32)
		return v24
	}
}
func F__ZN4Item17val_native_resultEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 152, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 292, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = base.B2i32(l3 <= v13)
		if v15 == int32(0) {
			v18 = int32(40)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v18)
			v23 = F__ZN6String6appendEPKcm(m, l1, v9+int32(14), int32(1))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				v25 = m.G1
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(372))), 0, 4)))
				v30 = F__Z19check_stack_overrunP3THDlPh(m, v28, int32(16000))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					if v30 != 0 {
						v34 = F__ZN6String6appendEPKcm(m, l1, int32(8800834), int32(15))
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return
						} else {
							if v15 == int32(0) {
								v42 = int32(41)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v42)
								v47 = F__ZN6String6appendEPKcm(m, l1, v9+int32(15), int32(1))
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									return
								} else {
									m.G0 = v9 + int32(16)
									return
								}
							} else {
								m.G0 = v9 + int32(16)
								return
							}
						}
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 296, 4)))
						m.T0[v37].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return
						} else {
							if v15 == int32(0) {
								v42 = int32(41)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v42)
								v47 = F__ZN6String6appendEPKcm(m, l1, v9+int32(15), int32(1))
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									return
								} else {
									m.G0 = v9 + int32(16)
									return
								}
							} else {
								m.G0 = v9 + int32(16)
								return
							}
						}
					}
				}
			}
		} else {
			v25 = m.G1
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(372))), 0, 4)))
			v30 = F__Z19check_stack_overrunP3THDlPh(m, v28, int32(16000))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return
			} else {
				if v30 != 0 {
					v34 = F__ZN6String6appendEPKcm(m, l1, int32(8800834), int32(15))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						if v15 == int32(0) {
							v42 = int32(41)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v42)
							v47 = F__ZN6String6appendEPKcm(m, l1, v9+int32(15), int32(1))
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return
							} else {
								m.G0 = v9 + int32(16)
								return
							}
						} else {
							m.G0 = v9 + int32(16)
							return
						}
					}
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 296, 4)))
					m.T0[v37].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return
					} else {
						if v15 == int32(0) {
							v42 = int32(41)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v42)
							v47 = F__ZN6String6appendEPKcm(m, l1, v9+int32(15), int32(1))
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return
							} else {
								m.G0 = v9 + int32(16)
								return
							}
						} else {
							m.G0 = v9 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN4Item25raise_error_not_evaluableEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	v2 = int32(0)
	v3 = m.G0
	v5 = v3 - int32(32)
	m.G0 = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4))) = int32(18519724)
	v9, v9__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v5, int32(12), v9, v9__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 28, 2))) = uint16(v2)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 296, 4)))
	m.T0[v18].(func(*base.Module, int32, int32, int32))(m, l0, v5+int32(8), int32(0))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		v21 = int32(m.ExcTag)
		v22 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 28, 1))))
		if v25 == int32(1) {
			v28 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 28, 1))) = uint8(v28)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
			F_my_free(m, v30)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v21)
					m.ExcVals[0] = uint64(v22)
					m.ExcPending = 1
				}
				return
			}
		} else {
			{
				m.ExcTag = uint32(v21)
				m.ExcVals[0] = uint64(v22)
				m.ExcPending = 1
			}
			return
		}
	} else {
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v40
		F_my_error(m, int32(4172), int32(0), v5)
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			v46 = int32(m.ExcTag)
			v47 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v5
			v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 28, 1))))
			if v50 == int32(1) {
				v53 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 28, 1))) = uint8(v53)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
				F_my_free(m, v55)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v46)
						m.ExcVals[0] = uint64(v47)
						m.ExcPending = 1
					}
					return
				}
			} else {
				{
					m.ExcTag = uint32(v46)
					m.ExcVals[0] = uint64(v47)
					m.ExcPending = 1
				}
				return
			}
		} else {
			v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 28, 1))))
			if v65 == int32(1) {
				v68 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 28, 1))) = uint8(v68)
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
				F_my_free(m, v70)
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v78 = m.ExcPending
					if v78 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v5 + int32(32)
					return
				}
			} else {
				m.G0 = v5 + int32(32)
				return
			}
		}
	}
}
func F__ZN4Item7val_refEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	v6 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v6)
	return
}
func F__ZN4Item9transformEP3THDMS_FPS_S1_PhES3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v7 = int32(1)
	v9 = l0 + v6>>(uint(v7)%32)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v6&v7 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v10)), 0, 4)))
		v16 = v15
	} else {
		v16 = v10
	}
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32) int32)(m, v9, l1, l3)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		return v17
	}
}
func F__ZN4JOIN17get_examined_rowsEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v31 int32
	_ = v31
	var v40 int64
	_ = v40
	var v44 int32
	_ = v44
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
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v63 float64
	_ = v63
	var v66 float64
	_ = v66
	var v69 float64
	_ = v69
	var v73 int32
	_ = v73
	var v76 float64
	_ = v76
	var v78 float64
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v140 float64
	_ = v140
	var v142 float64
	_ = v142
	var v146 float64
	_ = v146
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int64
	_ = v163
	var v166 int32
	_ = v166
	var v175 int64
	_ = v175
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
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int64
	_ = v193
	var v195 int32
	_ = v195
	var v196 int64
	_ = v196
	var v198 float64
	_ = v198
	var v201 float64
	_ = v201
	var v204 float64
	_ = v204
	var v206 float64
	_ = v206
	var v210 float64
	_ = v210
	var v212 float64
	_ = v212
	var v216 float64
	_ = v216
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 740, 4)))
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if base.F64_ge(v66, float64(1.8446744073709552e+19)) != 0 {
		goto L23
	} else {
		goto L24
	}
L2:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4)))
	if base.Ui32(int32(16)) < base.Ui32(v31) {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	v18 = v13 + int32(24)
	goto L5
L4:
	;
	v18 = v12 + int32(16)
	goto L5
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v19 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v22 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 488, 4)))
	if v25 == int32(2) {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8)))
	v66 = base.F64_convert_i64_u(v28)
	goto L1
L9:
	;
	v63 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 264, 8)))
	v66 = v63
	goto L1
L10:
	;
	if int32(1)<<(uint(v31)%32)&int32(82368) == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 8)))
	if v40 != int64(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v66 = base.F64_convert_i64_u(v40)
	goto L1
L13:
	;
	goto L14
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v47 = int32(1)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 144, 4)))
	if v48 == int32(0) {
		v57 = v47
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v57 != 0 {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	goto L15
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 96, 4)))
	if v51 != 0 {
		v57 = v47
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v52 = F__ZN10TABLE_LIST13is_active_sjmEv(m, v48)
	mBase = m.M
	if v52 != 0 {
		v57 = v47
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 144, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 64, 4)))
	v57 = base.B2i32(v54 != int32(0))
	goto L16
L20:
	;
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 240, 8)))
	v66 = base.F64_convert_i64_u(v58)
	goto L1
L21:
	;
	goto L22
L22:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 392, 8)))
	v66 = base.F64_convert_i64_u(v61)
	goto L1
L23:
	;
	v69 = float64(1.8446744073709552e+19)
	goto L25
L24:
	;
	v69 = v66
	goto L25
L25:
	;
	v73 = v12
	v76 = float64(1)
	v78 = v69
	goto L26
L26:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 664, 4)))
	if v83 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	return v78
L28:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 64, 4)))
	v86 = v84 + v81
	goto L30
L29:
	;
	v86 = v81
	goto L30
L30:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 64, 4)))
	if v87 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	goto L27
L32:
	;
	v140 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 272, 8)))
	v142 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v142, v140), v76) != 0 {
		goto L49
	} else {
		goto L50
	}
L33:
	;
	v107 = v82 + v86*int32(824)
	if base.Ui32(v107) <= base.Ui32(v103) {
		goto L31
	} else {
		goto L41
	}
L34:
	;
	v90 = int32(824)
	v91 = v73 + v90
	if base.Ui32(v82+v86*v90) <= base.Ui32(v91) {
		v103 = v82
		goto L33
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 68, 1))))
	if v96 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v132 = v91
	goto L32
L38:
	;
	v132 = v73 + int32(824)
	goto L32
L39:
	;
	goto L40
L40:
	;
	v103 = v87 + int32(824)
	goto L33
L41:
	;
	v110 = v103
	goto L42
L42:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(72))), 0, 4)))
	if v121 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	if v127 == int32(0) {
		goto L31
	} else {
		goto L48
	}
L44:
	;
	v125 = v110 + int32(824)
	if base.Ui32(v125) < base.Ui32(v107) {
		v110 = v125
		goto L42
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	goto L43
L47:
	;
	goto L31
L48:
	;
	v132 = v127
	goto L32
L49:
	;
	v146 = base.F64_mul(v76, v140)
	goto L51
L50:
	;
	v146 = v142
	goto L51
L51:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 740, 4)))
	if v148 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	if base.F64_ge(v201, float64(1.8446744073709552e+19)) != 0 {
		goto L74
	} else {
		goto L75
	}
L53:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 532, 4)))
	if base.Ui32(int32(16)) < base.Ui32(v166) {
		goto L60
	} else {
		goto L61
	}
L54:
	;
	v153 = v148 + int32(24)
	goto L56
L55:
	;
	v153 = v132 + int32(16)
	goto L56
L56:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	if v154 == int32(0) {
		goto L53
	} else {
		goto L57
	}
L57:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	if v157 == int32(0) {
		goto L53
	} else {
		goto L58
	}
L58:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 488, 4)))
	if v160 == int32(2) {
		goto L53
	} else {
		goto L59
	}
L59:
	;
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 8)))
	v201 = base.F64_convert_i64_u(v163)
	goto L52
L60:
	;
	v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 264, 8)))
	v201 = v198
	goto L52
L61:
	;
	if int32(1)<<(uint(v166)%32)&int32(82368) == int32(0) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 552, 8)))
	if v175 != int64(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v201 = base.F64_convert_i64_u(v175)
	goto L52
L64:
	;
	goto L65
L65:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v182 = int32(1)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 144, 4)))
	if v183 == int32(0) {
		v192 = v182
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v192 != 0 {
		goto L71
	} else {
		goto L72
	}
L67:
	;
	goto L66
L68:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 96, 4)))
	if v186 != 0 {
		v192 = v182
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v187 = F__ZN10TABLE_LIST13is_active_sjmEv(m, v183)
	mBase = m.M
	if v187 != 0 {
		v192 = v182
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 144, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 64, 4)))
	v192 = base.B2i32(v189 != int32(0))
	goto L67
L71:
	;
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 240, 8)))
	v201 = base.F64_convert_i64_u(v193)
	goto L52
L72:
	;
	goto L73
L73:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 392, 8)))
	v201 = base.F64_convert_i64_u(v196)
	goto L52
L74:
	;
	v204 = float64(1.8446744073709552e+19)
	goto L76
L75:
	;
	v204 = v201
	goto L76
L76:
	;
	v206 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v206, v146), v204) != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v210 = base.F64_mul(v146, v204)
	goto L79
L78:
	;
	v210 = v206
	goto L79
L79:
	;
	v212 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v212, v210), v78) != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v216 = base.F64_add(v78, v210)
	goto L82
L81:
	;
	v216 = v212
	goto L82
L82:
	;
	v73 = v132
	v76 = v146
	v78 = v216
	goto L26
}
func F__ZN4JOIN9join_freeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	v2 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 1))))
	if v11 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4160, 1))))
	v19 = base.B2i32(v16 == int32(0))
	goto L3
L2:
	;
	v19 = v2
	goto L3
L3:
	;
	F__ZN4JOIN7cleanupEb(m, l0, v19)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if v23 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	return
L7:
	;
	if v19 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v112 = v19
	goto L9
L9:
	;
	if v112&int32(1) == int32(0) {
		goto L6
	} else {
		goto L43
	}
L10:
	;
	v28 = v23
	goto L13
L11:
	;
	goto L12
L12:
	;
	v65 = int32(1)
	v66 = v23
	goto L26
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1420, 4)))
	if v35 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v62 != 0 {
		v28 = v62
		goto L13
	} else {
		goto L25
	}
L16:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 128, 1))))
	if v36 != 0 {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	if v37 == int32(0) {
		goto L15
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	v45 = v37
	goto L21
L21:
	;
	F__ZN13st_select_lex17cleanup_all_joinsEb(m, v45, int32(0))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L4
	} else {
		goto L23
	}
L22:
	;
	goto L15
L23:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v52 != 0 {
		v45 = v52
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	goto L6
L26:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1420, 4)))
	if v73 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v112 = v102
	goto L9
L28:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v110 != 0 {
		v65 = v102
		v66 = v110
		goto L26
	} else {
		goto L42
	}
L29:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 128, 1))))
	if v74 != 0 {
		v102 = v65
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
	if v75 == int32(0) {
		v102 = v65
		goto L28
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	v79 = v65
	v83 = v75
	goto L34
L34:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 1408, 4)))
	if v88 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v102 = v99
	goto L28
L36:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 132, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 60, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32) int32)(m, v89)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L4
	} else {
		goto L39
	}
L37:
	;
	v96 = int32(1)
	goto L38
L38:
	;
	F__ZN13st_select_lex17cleanup_all_joinsEb(m, v83, v96)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L4
	} else {
		goto L40
	}
L39:
	;
	v96 = v92
	goto L38
L40:
	;
	v99 = v79 & v96
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	if v100 != 0 {
		v79 = v99
		v83 = v100
		goto L34
	} else {
		goto L41
	}
L41:
	;
	goto L35
L42:
	;
	goto L27
L43:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	if v124 == int32(0) {
		goto L6
	} else {
		goto L44
	}
L44:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 224, 4)))
	if v128 == int32(0) {
		goto L6
	} else {
		goto L45
	}
L45:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 232, 4)))
	if v131 != 0 {
		goto L6
	} else {
		goto L46
	}
L46:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 421, 1))))
	if v132&int32(2) != 0 {
		goto L6
	} else {
		goto L47
	}
L47:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 497, 1))))
	if v136&int32(4) != 0 {
		goto L6
	} else {
		goto L48
	}
L48:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 48, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 1552, 4)))
	if v140 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v142 = v140
	goto L51
L50:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 132, 4)))
	v142 = v141
	goto L51
L51:
	;
	if v135 != v142 {
		goto L6
	} else {
		goto L52
	}
L52:
	;
	v144 = int32(0)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	if v146 == v144 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 12, 4)))
	if v230 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L54:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v151 = v144
	v152 = v144
	v154 = v149
	v156 = v146
	v157 = v2
	goto L55
L55:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v151)), 0, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 552, 4)))
	if base.Ui32(int32(7)) <= base.Ui32(v162) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v175 == v181 {
		goto L53
	} else {
		goto L61
	}
L57:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = v161
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v151)), 0, 4))) = v165
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	v175 = v152 + int32(1)
	v176 = v154 + int32(4)
	v177 = v172
	goto L59
L58:
	;
	v175 = v152
	v176 = v154
	v177 = v156
	goto L59
L59:
	;
	v181 = v157 + int32(1)
	if base.Ui32(v181) < base.Ui32(v177) {
		v151 = v151 + int32(4)
		v152 = v175
		v154 = v176
		v156 = v177
		v157 = v181
		goto L55
	} else {
		goto L60
	}
L60:
	;
	goto L56
L61:
	;
	v185 = v175
	v188 = v176
	goto L62
L62:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 492, 4)))
	if v194 == int32(2) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4))) = v175
	goto L53
L64:
	;
	v218 = v185 + int32(1)
	if v181 != v218 {
		v185 = v218
		v188 = v188 + int32(4)
		goto L62
	} else {
		goto L69
	}
L65:
	;
	v197 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 492, 4))) = v197
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 4, 4)))
	v202 = F__ZN7handler16ha_external_lockEP3THDi(m, v200, v127, v197)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L4
	} else {
		goto L66
	}
L66:
	;
	if v202 == int32(0) {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 40, 4)))
	m.T0[v210].(func(*base.Module, int32, int32, int32))(m, v207, v202, int32(0))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L4
	} else {
		goto L68
	}
L68:
	;
	goto L64
L69:
	;
	goto L63
L70:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	if v284 != 0 {
		goto L80
	} else {
		goto L81
	}
L71:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	v234 = int32(0)
	v238 = v234
	v239 = v234
	v241 = v234
	v243 = v230
	v244 = v233
	goto L72
L72:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v241)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 32, 4)))
	if int32(7) <= v249 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	if v268 == v262 {
		goto L70
	} else {
		goto L78
	}
L74:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = v248
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+v241)), 0, 4))) = v252
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 12, 4)))
	v262 = v239 + int32(1)
	v263 = v259
	v264 = v244 + int32(4)
	goto L76
L75:
	;
	v262 = v239
	v263 = v243
	v264 = v244
	goto L76
L76:
	;
	v268 = v238 + int32(1)
	if base.Ui32(v268) < base.Ui32(v263) {
		v238 = v268
		v239 = v262
		v241 = v241 + int32(4)
		v243 = v263
		v244 = v264
		goto L72
	} else {
		goto L77
	}
L77:
	;
	goto L73
L78:
	;
	F_thr_multi_unlock(m, v264, v268-v262)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L4
	} else {
		goto L79
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 12, 4))) = v262
	goto L70
L80:
	;
	v285 = int32(0)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v289 = v286
	v292 = v286
	v295 = v285
	v296 = v285
	goto L83
L81:
	;
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = int32(0)
	goto L6
L83:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 452, 4))) = v295
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 448, 4))) = (v289 - v297) >> (uint(int32(2)) % 32)
	v304 = int32(4)
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 456, 4)))
	v311 = v296 + int32(1)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	if base.Ui32(v311) < base.Ui32(v312) {
		v289 = v289 + v304
		v292 = v292 + v304
		v295 = v308 + v295
		v296 = v311
		goto L83
	} else {
		goto L85
	}
L84:
	;
	goto L82
L85:
	;
	goto L84
}
func F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v33 int64
	_ = v33
	var v62 int32
	_ = v62
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v148, v148__h uint64
	_, _ = v148, v148__h
	var v169 int32
	_ = v169
	var v175 int64
	_ = v175
	var v189, v189__h uint64
	_, _ = v189, v189__h
	var v194 int32
	_ = v194
	var v215 int32
	_ = v215
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int64
	_ = v294
	var v298 int32
	_ = v298
	var v300, v300__h uint64
	_, _ = v300, v300__h
	var v311 int32
	_ = v311
	var v329 int32
	_ = v329
	var v353, v353__h uint64
	_, _ = v353, v353__h
	v6 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v6
	v11 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v11
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 1))) = uint8(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4))) = v6
	v33 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 8))) = v33
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 8))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l0 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = l0 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = l0 + int32(332)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4))) = l0 + int32(344)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = l0 + int32(356)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = l0 + int32(444)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 551, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4))) = v6
	v62 = l0 + int32(440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 72, 4))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 64, 8))) = v33
	v67, v67__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v62, int32(80), v67, v67__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 104, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 96, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 113, 2))) = uint16(v6)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 109, 2))) = uint16(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 28, 4))) = int32(8642653)
	v80 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4))) = v80
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 676, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4))) = l0 + int32(656)
	v89 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 672, 4))) = l0 + int32(668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 668, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 700, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4))) = l0 + int32(680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4))) = l0 + int32(692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 692, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 708, 4))) = l0 + int32(704)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4))) = l0 + int32(716)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 716, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4))) = l0 + int32(728)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = l0 + int32(744)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = l0 + int32(804)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 916, 4))) = v80
	v148, v148__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(824), v148, v148__h)
	base.Simd_p_v128_store(m, l0, int32(840), v148, v148__h)
	base.Simd_p_v128_store(m, l0, int32(856), v148, v148__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 908, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4))) = l0 + int32(908)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 928, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 924, 4))) = l0 + int32(920)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4))) = v89
	v169 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v169
	v175 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v175
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v175
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v175
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 933, 1))) = uint8(v169)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v169
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 78, 2))) = uint16(v169)
	v189, v189__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(120), v189, v189__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = v175
	v194 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 83, 1))) = uint8(v194)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v175
	base.Simd_p_v128_store(m, l0, int32(184), v189, v189__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4))) = v169
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 401, 8))) = v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4))) = v169
	base.Simd_p_v128_store(m, l0, int32(388), v189, v189__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4))) = l4
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v215
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 934, 1))) = uint8(v169)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 77, 1))) = uint8(v169)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 1))) = uint8(v169)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 872, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v169
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 8))) = v175
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(v189, v189__h, v169, base.I32_wrap_i64(l3)&v194)
	base.Simd_p_v128_store32_lane(m, l0, int32(597), v169, __sv1, __sv1__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 573, 1))) = uint8(v169)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v169
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 8))) = v175
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 604, 8))) = v175
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8))) = v175
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 612, 1))) = uint8(v169)
	base.Simd_p_v128_store(m, l0, int32(816), v189, v189__h)
	base.Simd_p_v128_store(m, l0, int32(832), v189, v189__h)
	base.Simd_p_v128_store(m, l0, int32(848), v189, v189__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 1))) = uint8(v169)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 8))) = v175
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 936, 8))) = v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4))) = v169
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4))) = v275
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v277
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v275 != 0 {
		v282 = v279
	} else {
		v282 = l0 + int32(656)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4))) = v282
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 4)))
	if l2 != v284 {
		v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 8, 4))) = v286
		v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4))) = v288
		v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		if v286 != 0 {
			v291 = v290
		} else {
			v291 = v284
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4))) = v291
	} else {
	}
	v294 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8))) = v294
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18584248)
	v298 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v298
	v300, v300__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(624), v300, v300__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4))) = v298
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v298
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l0 + int32(8)
	v311 = l0 + int32(440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 72, 4))) = v298
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 64, 8))) = v294
	base.Simd_p_v128_store(m, v311, int32(80), v300, v300__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 104, 4))) = v298
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 96, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 113, 2))) = uint16(v298)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 109, 2))) = uint16(v298)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 28, 4))) = int32(8642653)
	v329 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4))) = v329
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8))) = int64(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 1))) = uint8(v329)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 1))) = uint8(v329)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4))) = int32(11388)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v329
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 952, 1))) = uint8(v329)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v329
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 956, 4))) = v329
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 653, 1))) = uint8(v329)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v329
	v353, v353__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(104), v353, v353__h)
	return l0
}
func F__ZN4ListI4ItemE4makeEP11st_mem_rootPS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	v5 = m.G0
	v7 = F_alloc_root(m, l0, int32(12))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 == int32(0) {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(18584248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v7
			v27 = F_alloc_root(m, l0, int32(8))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v27 == int32(0) {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
					v38 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v38
					return v38
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(18584248)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v27
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v48
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v50 + int32(1)
					return v7
				}
			}
		}
	}
}
func F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v71 int32
	_ = v71
	var v73 int64
	_ = v73
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v117 int32
	_ = v117
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v124, v124__h uint64
	_, _ = v124, v124__h
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172, v172__h uint64
	_, _ = v172, v172__h
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v208, v208__h uint64
	_, _ = v208, v208__h
	v6 = m.G0
	v8 = v6 - int32(80)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	switch v10 + int32(1) {
	case 0:
		v208, v208__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(16), v208, v208__h)
		base.Simd_p_v128_store(m, l0, int32(0), v208, v208__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(2)
		m.G0 = v8 + int32(80)
		return
	case 1, 2:
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
		switch v13 {
		case 0:
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
			m.G0 = v8 + int32(80)
			return
		default:
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			switch v27 - int32(1) {
			case 0:
				v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v188|v189 != 0 {
					v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v191 | int32(16)
				} else {
					v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v195 + v196*int32(24)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(2)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
				m.G0 = v8 + int32(80)
				return
			default:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(2)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
				m.G0 = v8 + int32(80)
				return
			case 3:
				F__Z16set_current_dateP3THDP13st_mysql_time(m, l1, v8+int32(44))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return
				} else {
					v37 = int32(8)
					v38 = v8 + v37
					v39 = int32(0)
					v43, v43__h = 0x0, 0x0
					v44 = m.G0
					v45 = int32(16)
					v46 = v44 - v45
					m.G0 = v46
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4))) = v39
					base.Simd_p_v128_store(m, v38, v45, v43, v43__h)
					base.Simd_p_v128_store(m, v38, v39, v43, v43__h)
					v59 = F__Z14calc_time_diffPK13st_mysql_timeS1_iPyPm(m, l0, v8+int32(44), int32(1), v46+v37, v46+int32(4))
					mBase = m.M
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 1))) = uint8(v59)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
					v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8)))
					v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
					if v63 != 0 {
						v64 = int64(0)
						if base.B2i32(v61 == int32(0))&base.B2i32(v62 == v64) != 0 {
							v77 = v39
							v78 = v64
						} else {
							v71 = v59 ^ int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 1))) = uint8(v71)
							v73 = int64(2147483647)
							if base.Ui64(v73) <= base.Ui64(v62) {
								v76 = v73
							} else {
								v76 = v62
							}
							v77 = v61
							v78 = v76
						}
					} else {
						v73 = int64(2147483647)
						if base.Ui64(v73) <= base.Ui64(v62) {
							v76 = v73
						} else {
							v76 = v62
						}
						v77 = v61
						v78 = v76
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4))) = v77
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4))) = int32(2)
					v86 = base.I32_wrap_i64(v78)
					v87 = int32(3600)
					v88 = base.I32_div_u_s(v86, v87)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v88
					v92 = v86 - v88*v87
					v93 = int32(65535)
					v95 = int32(60)
					v96 = base.I32_div_u_s(v92&v93, v95)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = v96
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = (v92 - v96*v95) & v93
					m.G0 = v46 + int32(16)
					v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v117
					v125 = int32(0)
					v120, v120__h, v124, v124__h = base.Simd_p_fx650(m, v8, l0, v125)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v125
					v131 = v8 + int32(4)
					v136 = int32(1)
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if base.Ui32(int32(59)) < base.Ui32(v138) {
						v178 = v136
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v181 | v178
					} else {
						v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						if base.Ui32(int32(59)) < base.Ui32(v142) {
							v178 = v136
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v181 | v178
						} else {
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v153 = v149 + v150*int32(24)
							if base.Ui32(int32(839)) <= base.Ui32(v153) {
								v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 24, 16017600, 4)))
								v170 = v158
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v170
								v172, v172__h = 0x34600000000, 0x3b0000003b
								base.Simd_p_v128_store(m, l0, int32(8), v172, v172__h)
								v178 = int32(2)
								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v181 | v178
							} else {
								if v142 != int32(59) {
								} else {
									if v138 != int32(59) {
									} else {
										if v153 != int32(838) {
										} else {
											v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 24, 16017600, 4)))
											v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											if base.Ui32(v168) <= base.Ui32(v167) {
											} else {
												v170 = v167
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v170
												v172, v172__h = 0x34600000000, 0x3b0000003b
												base.Simd_p_v128_store(m, l0, int32(8), v172, v172__h)
												v178 = int32(2)
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v181 | v178
											}
										}
									}
								}
							}
						}
					}
					m.G0 = v8 + int32(80)
					return
				}
			}
		case 3:
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v14 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
				m.G0 = v8 + int32(80)
				return
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v15 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
					m.G0 = v8 + int32(80)
					return
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v16 == int32(0) {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
						switch v27 - int32(1) {
						case 0:
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							if v188|v189 != 0 {
								v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v191 | int32(16)
							} else {
								v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v195 + v196*int32(24)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(2)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
							m.G0 = v8 + int32(80)
							return
						default:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(2)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
							m.G0 = v8 + int32(80)
							return
						case 3:
							F__Z16set_current_dateP3THDP13st_mysql_time(m, l1, v8+int32(44))
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return
							} else {
								v37 = int32(8)
								v38 = v8 + v37
								v39 = int32(0)
								v43, v43__h = 0x0, 0x0
								v44 = m.G0
								v45 = int32(16)
								v46 = v44 - v45
								m.G0 = v46
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4))) = v39
								base.Simd_p_v128_store(m, v38, v45, v43, v43__h)
								base.Simd_p_v128_store(m, v38, v39, v43, v43__h)
								v59 = F__Z14calc_time_diffPK13st_mysql_timeS1_iPyPm(m, l0, v8+int32(44), int32(1), v46+v37, v46+int32(4))
								mBase = m.M
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 1))) = uint8(v59)
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
								v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8)))
								v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
								if v63 != 0 {
									v64 = int64(0)
									if base.B2i32(v61 == int32(0))&base.B2i32(v62 == v64) != 0 {
										v77 = v39
										v78 = v64
									} else {
										v71 = v59 ^ int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 1))) = uint8(v71)
										v73 = int64(2147483647)
										if base.Ui64(v73) <= base.Ui64(v62) {
											v76 = v73
										} else {
											v76 = v62
										}
										v77 = v61
										v78 = v76
									}
								} else {
									v73 = int64(2147483647)
									if base.Ui64(v73) <= base.Ui64(v62) {
										v76 = v73
									} else {
										v76 = v62
									}
									v77 = v61
									v78 = v76
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4))) = v77
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4))) = int32(2)
								v86 = base.I32_wrap_i64(v78)
								v87 = int32(3600)
								v88 = base.I32_div_u_s(v86, v87)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v88
								v92 = v86 - v88*v87
								v93 = int32(65535)
								v95 = int32(60)
								v96 = base.I32_div_u_s(v92&v93, v95)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = v96
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = (v92 - v96*v95) & v93
								m.G0 = v46 + int32(16)
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v117
								v125 = int32(0)
								v120, v120__h, v124, v124__h = base.Simd_p_fx650(m, v8, l0, v125)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v125
								v131 = v8 + int32(4)
								v136 = int32(1)
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								if base.Ui32(int32(59)) < base.Ui32(v138) {
									v178 = v136
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v181 | v178
								} else {
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if base.Ui32(int32(59)) < base.Ui32(v142) {
										v178 = v136
										v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v181 | v178
									} else {
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v153 = v149 + v150*int32(24)
										if base.Ui32(int32(839)) <= base.Ui32(v153) {
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 24, 16017600, 4)))
											v170 = v158
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v170
											v172, v172__h = 0x34600000000, 0x3b0000003b
											base.Simd_p_v128_store(m, l0, int32(8), v172, v172__h)
											v178 = int32(2)
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v181 | v178
										} else {
											if v142 != int32(59) {
											} else {
												if v138 != int32(59) {
												} else {
													if v153 != int32(838) {
													} else {
														v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 24, 16017600, 4)))
														v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
														if base.Ui32(v168) <= base.Ui32(v167) {
														} else {
															v170 = v167
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v170
															v172, v172__h = 0x34600000000, 0x3b0000003b
															base.Simd_p_v128_store(m, l0, int32(8), v172, v172__h)
															v178 = int32(2)
															v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v181 | v178
														}
													}
												}
											}
										}
									}
								}
								m.G0 = v8 + int32(80)
								return
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
						m.G0 = v8 + int32(80)
						return
					}
				}
			}
		}
	default:
		m.G0 = v8 + int32(80)
		return
	}
}
func F__ZN4Time5roundEj17time_round_mode_tPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97, v97__h uint64
	_, _ = v97, v97__h
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	if l2 != int32(64) {
		if l2 != int32(32) {
			if l2 != 0 {
				return
			} else {
				v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				if v9 != int32(2) {
					return
				} else {
					v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l1)<<(uint(int32(3))%32))), 18548192, 4)))
					v18 = base.I32_rem_s(v12, v17)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v12 - v18
					if v18 != v12 {
						return
					} else {
						v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
						if v22 == int32(0) {
							return
						} else {
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v25 != 0 {
								return
							} else {
								v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								if v26 != 0 {
									return
								} else {
									v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if v27 != 0 {
										return
									} else {
										v28 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v28)
										return
									}
								}
							}
						}
					}
				}
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if v30 != int32(2) {
				return
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l1)<<(uint(int32(3))%32))), 18548192, 4)))
				v39 = base.I32_rem_s(v33, v38)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v33 - v39
				if v39 != v33 {
					return
				} else {
					v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
					if v43 == int32(0) {
						return
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v46 != 0 {
							return
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if v47 != 0 {
								return
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v48 != 0 {
									return
								} else {
									v49 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v49)
									return
								}
							}
						}
					}
				}
			}
		}
	} else {
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v51 != int32(2) {
		} else {
			if l1 == int32(6) {
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(2))%32))), 16949776, 4)))
				v63 = base.I32_div_u_s(v59+int32(500), int32(1000))
				v64 = v56 + v63
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v64
				if base.Ui32(v64) < base.Ui32(int32(1000000)) {
				} else {
					v69 = base.I32_rem_u_s(v64, int32(1000000))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v69
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if base.Ui32(v71) <= base.Ui32(int32(58)) {
						v77 = v71 + int32(1)
					} else {
						v77 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v77
					if base.Ui32(v71) < base.Ui32(int32(59)) {
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if base.Ui32(v81) <= base.Ui32(int32(58)) {
							v87 = v81 + int32(1)
						} else {
							v87 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v87
						if base.Ui32(v81) < base.Ui32(int32(59)) {
						} else {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v93 = v91 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v93
							if base.Ui32(v93) < base.Ui32(int32(839)) {
							} else {
								v97, v97__h = 0x3b00000346, 0xf423f0000003b
								base.Simd_p_v128_store(m, l0, int32(12), v97, v97__h)
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v100 | int32(2)
							}
						}
					}
				}
			}
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l1)<<(uint(int32(3))%32))), 18548192, 4)))
			v111 = base.I32_rem_s(v105, v110)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v105 - v111
			if v111 != v105 {
			} else {
				v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
				if v115 == int32(0) {
				} else {
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v118 != 0 {
					} else {
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v119 != 0 {
						} else {
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							if v120 != 0 {
							} else {
								v121 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v121)
							}
						}
					}
				}
			}
		}
		return
	}
}
func F__ZN4UUIDILb0EE15cmp_swap_noswapERK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	v3 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763552, 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763556, 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763560, 0, 4)))
	if v13 == v3 {
		v38 = v3
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v181
L2:
	;
	if v38 != 0 {
		v181 = v38
		goto L1
	} else {
		goto L11
	}
L3:
	;
	goto L2
L4:
	;
	v19 = v4 + v6
	v20 = v8 + v10
	v21 = v13
	goto L5
L5:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v25 == v26 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v38 = v25 - v26
	goto L3
L7:
	;
	v28 = int32(1)
	v33 = v21 - v28
	if v33 != 0 {
		v19 = v19 + v28
		v20 = v20 + v28
		v21 = v33
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	v38 = v3
	goto L3
L11:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763540, 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763544, 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763548, 0, 4)))
	v49 = int32(0)
	if v48 == v49 {
		v73 = v49
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v73 != 0 {
		v181 = v73
		goto L1
	} else {
		goto L21
	}
L13:
	;
	goto L12
L14:
	;
	v54 = v4 + v42
	v55 = v8 + v45
	v56 = v48
	goto L15
L15:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if v60 == v61 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v73 = v60 - v61
	goto L13
L17:
	;
	v63 = int32(1)
	v68 = v56 - v63
	if v68 != 0 {
		v54 = v54 + v63
		v55 = v55 + v63
		v56 = v68
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	goto L16
L20:
	;
	v73 = v49
	goto L13
L21:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763528, 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763532, 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763536, 0, 4)))
	v84 = int32(0)
	if v83 == v84 {
		v108 = v84
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v108 != 0 {
		v181 = v108
		goto L1
	} else {
		goto L31
	}
L23:
	;
	goto L22
L24:
	;
	v89 = v4 + v77
	v90 = v8 + v80
	v91 = v83
	goto L25
L25:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	if v95 == v96 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v108 = v95 - v96
	goto L23
L27:
	;
	v98 = int32(1)
	v103 = v91 - v98
	if v103 != 0 {
		v89 = v89 + v98
		v90 = v90 + v98
		v91 = v103
		goto L25
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	goto L26
L30:
	;
	v108 = v84
	goto L23
L31:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763516, 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763520, 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763524, 0, 4)))
	v119 = int32(0)
	if v118 == v119 {
		v143 = v119
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v143 != 0 {
		v181 = v143
		goto L1
	} else {
		goto L41
	}
L33:
	;
	goto L32
L34:
	;
	v124 = v4 + v112
	v125 = v8 + v115
	v126 = v118
	goto L35
L35:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	if v130 == v131 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v143 = v130 - v131
	goto L33
L37:
	;
	v133 = int32(1)
	v138 = v126 - v133
	if v138 != 0 {
		v124 = v124 + v133
		v125 = v125 + v133
		v126 = v138
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	v143 = v119
	goto L33
L41:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763504, 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763508, 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18763512, 0, 4)))
	v154 = int32(0)
	if v153 == v154 {
		v178 = v154
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v181 = v178
	goto L1
L43:
	;
	goto L42
L44:
	;
	v159 = v4 + v147
	v160 = v8 + v150
	v161 = v153
	goto L45
L45:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	if v165 == v166 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v178 = v165 - v166
	goto L43
L47:
	;
	v168 = int32(1)
	v173 = v161 - v168
	if v173 != 0 {
		v159 = v159 + v168
		v160 = v160 + v168
		v161 = v173
		goto L45
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	goto L46
L50:
	;
	v178 = v154
	goto L43
}

package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK28Type_handler_datetime_common13default_valueEv(m *base.Module, l0 int32) int32 {
	return int32(18768140)
}
func F__ZNK28Type_handler_datetime_common14Item_get_cacheEP3THDPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(120))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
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
		if v7 != 0 {
			v18 = F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler(m, v7, l1, int32(18767828))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16304752)
				return v7
			}
		} else {
			return v7
		}
	}
}
func F__ZNK28Type_handler_datetime_common17make_schema_fieldEP11st_mem_rootP5TABLERK11Record_addrRK13ST_FIELD_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v50 int64
	_ = v50
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v10
	v13 = F_alloc_root(m, l1, int32(144))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v13 != 0 {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))))
			v25 = int32(0)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
			if v30 != 0 {
				v35 = int32(1) << (uint(v32) % 32)
			} else {
				v35 = v25
			}
			v37 = v35 & int32(255)
			v38 = int32(0)
			v41, v41__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v38
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16038456)
			v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v50
			base.Simd_p_v128_store(m, v13, int32(40), v41, v41__h)
			base.Simd_p_v128_store(m, v13, int32(56), v41, v41__h)
			base.Simd_p_v128_store(m, v13, int32(72), v41, v41__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 103, 1))) = uint8(v38)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 102, 1))) = uint8(v37)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4))) = v24 + base.B2i32(v24 != v25) + int32(19)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 89, 1))) = uint8(v38)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 1))) = uint8(v38)
			base.Simd_p_v128_store(m, v13, int32(116), v41, v41__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4))) = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = base.B2i32(v30 == v38)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4))) = v38
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 2))) = uint16(v38)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = int32(8951523)
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = v83 | int32(128)
			v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 1))))
			if v87&int32(254) == int32(22) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = v83 | int32(8320)
			} else {
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 136, 2))) = uint16(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16053076)
		} else {
		}
		m.G0 = v8 + int32(16)
		return v13
	}
}
func F__ZNK28Type_handler_datetime_common42Column_definition_implicit_upgrade_to_thisEP17Column_definition(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395715, 0, 1))))
	if v6 != 0 {
		v7 = int32(18767828)
	} else {
		v7 = int32(18767792)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v7
	return
}
func F__ZNK28Type_handler_temporal_result13Item_get_dateEP3THDP4ItemPN8Temporal4WarnEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10, v10__h uint64
	_, _ = v10, v10__h
	v7 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v7)
	v10, v10__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l4, int32(16), v10, v10__h)
	base.Simd_p_v128_store(m, l4, int32(0), v10, v10__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = int32(-2)
	return
}
func F__ZNK28Type_handler_temporal_result32Item_func_min_max_fix_attributesEP3THDP17Item_func_min_maxPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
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
	var v50 int32
	_ = v50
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 860, 4)))
	m.T0[v18].(func(*base.Module, int32, int32))(m, v13+int32(8), l2)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 568, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, v13+int32(8), l2+int32(128), l2, l3, l4)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 92, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, v33)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v39 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))) = uint16(v39)
	if l4 == v39 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if v29 != 0 {
		goto L43
	} else {
		goto L44
	}
L7:
	;
	if v37 != int32(11) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v50 = l3
	v51 = l4
	goto L11
L9:
	;
	goto L10
L10:
	;
	v88 = l3
	v89 = l4
	goto L27
L11:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 284, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32) int32)(m, v55)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L14
	}
L12:
	;
	goto L6
L13:
	;
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	if base.Ui32(v76) < base.Ui32(v75) {
		goto L23
	} else {
		goto L24
	}
L14:
	;
	if v58 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 92, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v55)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L1
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v68 = int32(6)
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 2))))
	if base.Ui32(v68) <= base.Ui32(v69) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 260, 4)))
	v66 = m.T0[v65].(func(*base.Module, int32, int32, int32) int32)(m, v62, l1, v55)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v75 = v66
	goto L13
L20:
	;
	v72 = v68
	goto L22
L21:
	;
	v72 = v69
	goto L22
L22:
	;
	v75 = v72
	goto L13
L23:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))) = uint16(v75)
	goto L25
L24:
	;
	goto L25
L25:
	;
	v82 = v51 - int32(1)
	if v82 != 0 {
		v50 = v50 + int32(4)
		v51 = v82
		goto L11
	} else {
		goto L26
	}
L26:
	;
	goto L12
L27:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 284, 4)))
	v96 = m.T0[v95].(func(*base.Module, int32) int32)(m, v93)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L1
	} else {
		goto L30
	}
L28:
	;
	goto L6
L29:
	;
	v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	if base.Ui32(v116) < base.Ui32(v115) {
		goto L39
	} else {
		goto L40
	}
L30:
	;
	if v96 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v100 = int32(6)
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 2))))
	if base.Ui32(v100) <= base.Ui32(v101) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 92, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32) int32)(m, v93)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L1
	} else {
		goto L37
	}
L34:
	;
	v104 = v100
	goto L36
L35:
	;
	v104 = v101
	goto L36
L36:
	;
	v115 = v104
	goto L29
L37:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 256, 4)))
	v111 = m.T0[v110].(func(*base.Module, int32, int32, int32) int32)(m, v107, l1, v93)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v115 = v111
	goto L29
L39:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))) = uint16(v115)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v122 = v89 - int32(1)
	if v122 != 0 {
		v88 = v88 + int32(4)
		v89 = v122
		goto L27
	} else {
		goto L42
	}
L42:
	;
	goto L28
L43:
	;
	m.G0 = v13 + int32(16)
	return v29
L44:
	;
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	if v133&int32(1) != 0 {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 92, 4)))
	v138 = m.T0[v137].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L1
	} else {
		goto L46
	}
L46:
	;
	if l4 == int32(0) {
		goto L43
	} else {
		goto L47
	}
L47:
	;
	v145 = l3
	v146 = l4
	goto L48
L48:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 92, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32) int32)(m, v152)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L1
	} else {
		goto L52
	}
L49:
	;
	v189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	v191 = v189 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v191)
	goto L43
L50:
	;
	goto L49
L51:
	;
	v186 = v146 - int32(1)
	if v186 != 0 {
		v145 = v145 + int32(4)
		v146 = v186
		goto L48
	} else {
		goto L61
	}
L52:
	;
	if v138 == v155 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 56, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32) int32)(m, v155)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L1
	} else {
		goto L54
	}
L54:
	;
	if v160 != int32(5) {
		goto L50
	} else {
		goto L55
	}
L55:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 64, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v138)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 64, 4)))
	v170 = m.T0[v169].(func(*base.Module, int32) int32)(m, v155)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L1
	} else {
		goto L57
	}
L57:
	;
	if v166 == v170 {
		goto L51
	} else {
		goto L58
	}
L58:
	;
	if base.B2i32(v170 == int32(0))&base.B2i32(v166 == int32(1)) != 0 {
		goto L51
	} else {
		goto L59
	}
L59:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1888, 1))))
	if v178&int32(4) != 0 {
		goto L50
	} else {
		goto L60
	}
L60:
	;
	goto L51
L61:
	;
	goto L43
}
func F__ZNK28Type_handler_temporal_result36Item_func_hybrid_field_type_val_realEP27Item_func_hybrid_field_type(m *base.Module, l0 int32, l1 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v71 int64
	_ = v71
	var v72 int32
	_ = v72
	var v77 float64
	_ = v77
	var v79 int32
	_ = v79
	var v80 float64
	_ = v80
	var v83 float64
	_ = v83
	var v84 float64
	_ = v84
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 896, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v11, v6+int32(12), int32(0))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return float64(0)
	} else {
		if v17 == int32(0) {
			v24 = v6 + int32(12)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
			switch v27 {
			case 0:
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v83 = base.F64_convert_i32_u(v38 + (v39*int32(100) + v42*int32(10000)))
			case 1:
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
				v50 = int32(100)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
				v53 = int32(10000)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v71 = base.I64_extend_i32_u(v48+(v49*v50+v52*v53)) + base.I64_extend_i32_u(v58+(v59*v50+v62*v53))*int64(1000000)
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
				v77 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v72), float64(1e+06)), base.F64_convert_i64_u(v71))
				v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 1))))
				if v79 != 0 {
					v80 = base.F64_neg(v77)
				} else {
					v80 = v77
				}
				v83 = v80
			case 2:
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
				v71 = base.I64_extend_i32_u(v28 + (v29*int32(100) + v32*int32(10000)))
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
				v77 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v72), float64(1e+06)), base.F64_convert_i64_u(v71))
				v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 1))))
				if v79 != 0 {
					v80 = base.F64_neg(v77)
				} else {
					v80 = v77
				}
				v83 = v80
			default:
				v71 = int64(0)
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
				v77 = base.F64_add(base.F64_div(base.F64_convert_i32_u(v72), float64(1e+06)), base.F64_convert_i64_u(v71))
				v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 1))))
				if v79 != 0 {
					v80 = base.F64_neg(v77)
				} else {
					v80 = v77
				}
				v83 = v80
			}
			v84 = v83
		} else {
			v84 = float64(0)
		}
		m.G0 = v6 + int32(48)
		return v84
	}
}
func F__ZNK28Type_handler_temporal_result44Item_func_in_fix_comparator_compatible_typesEP3THDP12Item_func_in(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	v8 = v6 - int32(1)
	if v8 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v45 = int32(1)
	v46 = F__ZN12Item_func_in31value_list_convert_const_to_intEP3THD(m, l2, l1)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L6
	} else {
		goto L14
	}
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v14 = v11 + int32(4)
	v18 = v8
	goto L3
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 284, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v37 = F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj(m, l2, l1, int32(32))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L6
	} else {
		goto L12
	}
L5:
	;
	goto L4
L6:
	;
	return int32(0)
L7:
	;
	if v22 == int32(0) {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 800, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, v19)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	if v30 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v35 = v18 - int32(1)
	if v35 != 0 {
		v14 = v14 + int32(4)
		v18 = v35
		goto L3
	} else {
		goto L11
	}
L11:
	;
	goto L1
L12:
	;
	return v37
L13:
	;
	return v63
L14:
	;
	if v46 != 0 {
		v63 = v45
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 676, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32, int32, int32, int32) int32)(m, v48, l1, l2, v49-int32(1))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L6
	} else {
		goto L16
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4))) = v54
	if v54 == int32(0) {
		v63 = v45
		goto L13
	} else {
		goto L17
	}
L17:
	;
	F__ZN12Item_func_in13fix_in_vectorEv(m, l2)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L6
	} else {
		goto L18
	}
L18:
	;
	v63 = int32(0)
	goto L13
}
func F__ZNK28Type_handler_uuid_dispatcher25make_table_field_from_defEP11TABLE_SHAREP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK8Bit_addrPK28Column_definition_attributesj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h uint64
	_, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 420, 4)))
	v14 = base.AtomicLoad32_8u(m, int32(27748936), int32(0))
	if v14&int32(1) != 0 {
		__sv1, __sv1__h = base.Simd_p_fx340(m, v11, 0xfffe7572fffe75d4, 0xfffe524dfffe750f, 0x5d0000005b, 0x600000005e)
		v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((base.Simd_p_v128_any_true(__sv1, __sv1__h)|(base.B2i32(base.Ui32(v11-int32(110102)) < base.Ui32(int32(97)))|base.B2i32(base.Ui32(v11-int32(110201)) < base.Ui32(int32(-110200)))))&int32(1)<<(uint(int32(2))%32))), 27748928, 4)))
		v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 388, 4)))
		v67 = m.T0[v66].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v64, l1, l2, l3, l4, l5, l6, l7)
		mBase = m.M
		v68 = m.ExcPending
		if v68 != 0 {
			return int32(0)
		} else {
			return v67
		}
	} else {
		v18 = F___cxa_guard_acquire(m, int32(27748936))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v18 == int32(0) {
				__sv2, __sv2__h = base.Simd_p_fx340(m, v11, 0xfffe7572fffe75d4, 0xfffe524dfffe750f, 0x5d0000005b, 0x600000005e)
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((base.Simd_p_v128_any_true(__sv2, __sv2__h)|(base.B2i32(base.Ui32(v11-int32(110102)) < base.Ui32(int32(97)))|base.B2i32(base.Ui32(v11-int32(110201)) < base.Ui32(int32(-110200)))))&int32(1)<<(uint(int32(2))%32))), 27748928, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 388, 4)))
				v67 = m.T0[v66].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v64, l1, l2, l3, l4, l5, l6, l7)
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					return int32(0)
				} else {
					return v67
				}
			} else {
				v25 = F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv(m)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					v30 = int32(m.ExcTag)
					v31 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F___cxa_guard_abort(m, int32(27748936))
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
					} else {
						{
							m.ExcTag = uint32(v30)
							m.ExcVals[0] = uint64(v31)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748928, 0, 4))) = v25
					v28 = F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9singletonEv(m)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						v30 = int32(m.ExcTag)
						v31 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						F___cxa_guard_abort(m, int32(27748936))
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
						} else {
							{
								m.ExcTag = uint32(v30)
								m.ExcVals[0] = uint64(v31)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748932, 0, 4))) = v28
						F___cxa_guard_release(m, int32(27748936))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							__sv3, __sv3__h = base.Simd_p_fx340(m, v11, 0xfffe7572fffe75d4, 0xfffe524dfffe750f, 0x5d0000005b, 0x600000005e)
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((base.Simd_p_v128_any_true(__sv3, __sv3__h)|(base.B2i32(base.Ui32(v11-int32(110102)) < base.Ui32(int32(97)))|base.B2i32(base.Ui32(v11-int32(110201)) < base.Ui32(int32(-110200)))))&int32(1)<<(uint(int32(2))%32))), 27748928, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 388, 4)))
							v67 = m.T0[v66].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v64, l1, l2, l3, l4, l5, l6, l7)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								return int32(0)
							} else {
								return v67
							}
						}
					}
				}
			}
		}
	}
}

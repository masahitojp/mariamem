package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK28Type_handler_datetime_common29Item_func_min_max_val_decimalEP17Item_func_min_maxP10my_decimal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v48 int64
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	v14 = F__ZN8DatetimeC2EP3THDP4Item(m, v6+int32(12), v13, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
		if v18 == int32(1) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v26 = int32(100)
			v32 = base.I64_extend_i32_u(v23 + (v24+v25*v26)*v26)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
			if int32(0) < v33 {
				v36 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))))
				v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))))
				v38 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))))
				v39 = int64(100)
				v48 = v36 + (v37+(v38+v32*v39)*v39)*v39
			} else {
				v48 = v32
			}
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
			v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = l2 + int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(9)
			v56 = F_longlong2decimal(m, v48, l2)
			mBase = m.M
			if v49 != 0 {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v62 = base.I32_div_s(v58-int32(1), int32(9))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v62<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v49 * int32(1000)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(6)
			} else {
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(base.B2i32(v50&int32(255) != int32(0)))
			v86 = l2
		} else {
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			v79 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v79
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v79)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
			v86 = v79
		}
		m.G0 = v6 + int32(48)
		return v86
	}
}
func F__ZNK28Type_handler_temporal_result26Item_func_min_max_get_dateEP3THDP17Item_func_min_maxP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int64
	_ = v16
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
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
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int64
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int64
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v90 int64
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int64
	_ = v106
	var v107 int64
	_ = v107
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v114 int64
	_ = v114
	var v116 int64
	_ = v116
	var v117 int64
	_ = v117
	var v118 int64
	_ = v118
	var v119 int64
	_ = v119
	var v122 int64
	_ = v122
	var v124 int64
	_ = v124
	var v128 int64
	_ = v128
	var v131 int64
	_ = v131
	var v134 int32
	_ = v134
	var v137 int64
	_ = v137
	var v140 int32
	_ = v140
	var v143 int64
	_ = v143
	var v146 int32
	_ = v146
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v178 int32
	_ = v178
	var v194 int32
	_ = v194
	if l4&int32(4) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
	if v16&int64(17179869184) == int64(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v26 = l4
	goto L3
L3:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	if v29 == int32(0) {
		v90 = int64(0)
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v21 = int32(32)
	goto L6
L5:
	;
	v21 = int32(64)
	goto L6
L6:
	;
	v26 = v21 | base.I32_wrap_i64(v16)&int32(58720256)
	goto L3
L7:
	;
	return v194
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v178)
	v194 = v178
	goto L7
L9:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 128, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 64, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32) int32)(m, v96)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L11
	} else {
		goto L28
	}
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 336, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32, int32) int64)(m, v33, l1)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 74, 1))))
	if v42 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v178 = int32(1)
	goto L8
L14:
	;
	goto L15
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	if base.Ui32(v44) < base.Ui32(int32(2)) {
		v90 = v36
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v47 = int32(1)
	v50 = int32(4)
	v55 = v36
	v56 = v40
	v58 = v47
	goto L17
L17:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v56)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 336, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32, int32) int64)(m, v62, l1)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L11
	} else {
		goto L19
	}
L18:
	;
	v90 = v78
	goto L9
L19:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v50)), 0, 4)))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 74, 1))))
	if v70 != 0 {
		v178 = v47
		goto L8
	} else {
		goto L20
	}
L20:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 164, 4)))
	if v65 < v55 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v75 = v71
	goto L23
L22:
	;
	v75 = int32(0) - v71
	goto L23
L23:
	;
	if int32(0) < v75 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v78 = v65
	goto L26
L25:
	;
	v78 = v55
	goto L26
L26:
	;
	v82 = v58 + int32(1)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	if base.Ui32(v82) < base.Ui32(v83) {
		v50 = v50 + int32(4)
		v55 = v78
		v56 = v67
		v58 = v82
		goto L17
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = v99
	v106 = int64(63)
	v107 = int64(base.Ui64(v90) >> (uint(v106) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 1))) = uint8(v107)
	v110 = v90 >> (uint(v106) % 64)
	v112 = v90 ^ v110 - v110
	v114 = base.I64_div_u_s(v112, int64(35942400000000))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = uint32(v114)
	v116 = int64(1000000)
	v117 = base.I64_div_u_s(v112, v116)
	v118 = int64(60)
	v119 = base.I64_rem_u_s(v117, v118)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))) = uint32(v119)
	v122 = base.I64_div_u_s(v112, int64(60000000))
	v124 = base.I64_rem_u_s(v122, v118)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = uint32(v124)
	v128 = v112 - v117*v116
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = uint32(v128)
	v131 = base.I64_div_u_s(v112, int64(3600000000))
	v134 = base.I32_rem_u_s(base.I32_wrap_i64(v131), int32(24))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v134
	v137 = base.I64_div_u_s(v112, int64(86400000000))
	v140 = base.I32_wrap_i64(v137) & int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v140
	v143 = base.I64_div_u_s(v112, int64(2764800000000))
	v146 = base.I32_rem_u_s(base.I32_wrap_i64(v143), int32(13))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v146
	switch v99 {
	case 0:
		goto L31
	default:
		goto L30
	case 2:
		goto L32
	}
L29:
	;
	v162 = int32(0)
	if v26&int32(4) != 0 {
		v178 = v162
		goto L8
	} else {
		goto L33
	}
L30:
	;
	goto L29
L31:
	;
	v159, v159__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l3+int32(12), int32(0), v159, v159__h)
	goto L30
L32:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = (v146<<(uint(int32(5))%32)|v140)*int32(24) + v134
	goto L29
L33:
	;
	v167 = F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m, l1, l3, v26&int32(58720281))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L11
	} else {
		goto L34
	}
L34:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v167)
	if v167 != 0 {
		v194 = int32(1)
		goto L7
	} else {
		goto L35
	}
L35:
	;
	v178 = v162
	goto L8
}
func F__ZNK28Type_handler_temporal_result27Item_func_hex_val_str_asciiEP13Item_func_hexP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, v14, l1+int32(152))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = m.G1
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(372))), 0, 4)))
		v28 = base.B2i32(v19 == int32(0))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v28)
		if v19 == int32(0) {
			v69 = v4
			m.G0 = v11 + int32(16)
			return v69
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2136, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
			if base.Ui32(v32) < base.Ui32(v33<<(uint(int32(1))%32)) {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2516, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1204, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 860, 4)))
				m.T0[v43].(func(*base.Module, int32, int32))(m, v11+int32(8), l1)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2136, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v47
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v46
					F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v26, int32(1), int32(1301), v39, v11)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						v54 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v54)
						v69 = v4
						m.G0 = v11 + int32(16)
						return v69
					}
				}
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18522012)
				v61 = F__ZN13Binary_string7set_hexEPKcj(m, l2+int32(4), v56, v33)
				mBase = m.M
				v62 = m.ExcPending
				if v62 != 0 {
					return int32(0)
				} else {
					if v61 == int32(0) {
						v69 = l2
						m.G0 = v11 + int32(16)
						return v69
					} else {
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 880, 4)))
						v67 = m.T0[v66].(func(*base.Module, int32, int32) int32)(m, l1, l2)
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							return int32(0)
						} else {
							v69 = v67
							m.G0 = v11 + int32(16)
							return v69
						}
					}
				}
			}
		}
	}
}
func F__ZNK28Type_handler_temporal_result28can_change_cond_ref_to_constEP15Item_bool_func2P4ItemS3_S1_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 892, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 == int32(5) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
				v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, l3)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 4)))
					v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v23)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						v32 = base.B2i32(v27 == int32(5))
						return v32
					}
				}
			} else {
				v32 = int32(0)
				return v32
			}
		}
	}
}
func F__ZNK28Type_handler_temporal_result39Item_func_hybrid_field_type_val_decimalEP27Item_func_hybrid_field_typeP10my_decimal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v58 int64
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v88 int32
	_ = v88
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = m.G1
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 896, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v12, v7+int32(12), int32(0))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 != 0 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			v23 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v23
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v23)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
			v88 = int32(0)
		} else {
			v30 = v7 + int32(12)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
			v36 = int32(100)
			v42 = base.I64_extend_i32_u(v33 + (v34+v35*v36)*v36)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4)))
			if int32(0) < v43 {
				v46 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))))
				v47 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))))
				v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))))
				v49 = int64(100)
				v58 = v46 + (v47+(v48+v42*v49)*v49)*v49
			} else {
				v58 = v42
			}
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
			v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = l2 + int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(9)
			v66 = F_longlong2decimal(m, v58, l2)
			mBase = m.M
			if v59 != 0 {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v72 = base.I32_div_s(v68-int32(1), int32(9))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v72<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v59 * int32(1000)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(6)
			} else {
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(base.B2i32(v60&int32(255) != int32(0)))
			v88 = l2
		}
		m.G0 = v7 + int32(48)
		return v88
	}
}

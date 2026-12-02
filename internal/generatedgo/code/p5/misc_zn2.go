package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20Explain_quick_select13print_key_lenEP6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int64
	_ = v61
	var v66 int32
	_ = v66
	var v72 int64
	_ = v72
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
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
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	v5 = m.G0
	v7 = v5 - int32(80)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.Ui32(int32(7)) < base.Ui32(v9) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v7 + int32(80)
	return
L2:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v141 = v140
	goto L32
L3:
	;
	if int32(1)<<(uint(v9)%32)&int32(137) == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v18 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))))
	v24 = m.G0
	v26 = v24 - int32(80)
	if int64(0) <= v18 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v130 != 0 {
		goto L26
	} else {
		goto L27
	}
L6:
	;
	goto L5
L7:
	;
	v45 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 1))) = uint8(v45)
	v48 = v26 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v18) {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	if v18 != int64(0) {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L8
L11:
	;
	v39 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 2))) = uint16(v39)
	v124 = v7 + int32(1)
	goto L6
L12:
	;
	v111 = v7 - int32(1)
	v112 = v103
	goto L23
L13:
	;
	v51 = v18
	v54 = v48
	goto L16
L14:
	;
	v72 = v18
	v75 = v48
	goto L15
L15:
	;
	v82 = base.I32_wrap_i64(v72)
	v83 = v75
	goto L20
L16:
	;
	v59 = v54 - int32(1)
	v61 = base.I64_div_u_s(v51, int64(10))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v51+v61*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))) = uint8(v66)
	if base.Ui64(int64(21474836479)) < base.Ui64(v51) {
		v51 = v61
		v54 = v59
		goto L16
	} else {
		goto L18
	}
L17:
	;
	if base.Ui64(v51) < base.Ui64(int64(10)) {
		v103 = v59
		goto L12
	} else {
		goto L19
	}
L18:
	;
	goto L17
L19:
	;
	v72 = v61
	v75 = v59
	goto L15
L20:
	;
	v88 = v83 - int32(1)
	v90 = base.I32_div_u_s(v82, int32(10))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v90*int32(246)+v82)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v96)
	if base.Ui32(int32(9)) < base.Ui32(v82) {
		v82 = v90
		v83 = v88
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v103 = v88
	goto L12
L22:
	;
	goto L21
L23:
	;
	v116 = int32(1)
	v117 = v111 + v116
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v118)
	if v118 != 0 {
		v111 = v117
		v112 = v112 + v116
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v124 = v117
	goto L6
L25:
	;
	goto L24
L26:
	;
	v131 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 79, 1))) = uint8(v131)
	v136 = F__ZN6String6appendEPKcm(m, l1, v7+int32(79), int32(1))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v138 = F__ZN6String6appendEPKcm(m, l1, v7, v124-v7)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L29
	} else {
		goto L31
	}
L29:
	;
	return
L30:
	;
	goto L28
L31:
	;
	goto L1
L32:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	if v145 == int32(0) {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	F__ZN20Explain_quick_select13print_key_lenEP6String(m, v145, l1)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L29
	} else {
		goto L35
	}
L35:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v141 = v150
	goto L32
}
func F__ZN20MDL_deadlock_handler16handle_conditionEP3THDjPKcPN21Sql_state_errno_level18enum_warning_levelES3_PP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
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
	var v39 int32
	_ = v39
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v8
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v13 = v10 | base.B2i32(l2 != int32(1213))
	if v13&int32(1) == v8 {
		v18 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v18)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 1))))
		if v21 == v18 {
			v25 = int32(0)
			F_my_error(m, int32(1213), v25, v25)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v32 = int32(1)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 7536, 4)))
				if v33 != 0 {
					v34 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10450, 1))) = uint8(v34)
				} else {
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 10449, 1))) = uint8(v32)
				v39 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v39)
				return (v13 ^ int32(-1)) & int32(1)
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4))) = int32(1)
			v39 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v39)
			return (v13 ^ int32(-1)) & int32(1)
		}
	} else {
		return (v13 ^ int32(-1)) & int32(1)
	}
}
func F__ZN20Write_rows_log_event27binlog_row_logging_functionEP3THDP5TABLEP9Event_logP17binlog_cache_databmPKhS9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v9 = F__ZN3THD16binlog_write_rowEP5TABLEP9Event_logP17binlog_cache_databPKh(m, l0, l1, l2, l3, l4, l7)
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v9 != int32(0))
	}
}
func F__ZN21Gcalc_result_receiver11start_shapeEN14Gcalc_function10shape_typeE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	v9 = F__ZN13Binary_string7reserveEmm(m, l0+int32(4), int32(8), int32(512))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 != 0 {
			v27 = int32(1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = l1
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v18
			if l1 != 0 {
				v22 = int32(8)
			} else {
				v22 = int32(4)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v18 + v22
			v27 = int32(0)
		}
		return v27
	}
}
func F__ZN21Gis_multi_line_string13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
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
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	v6 = int32(0)
	if base.Ui32(l2) < base.Ui32(int32(4)) {
		v101 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v101
L2:
	;
	if l3 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if v24 == int32(0) {
		v101 = v6
		goto L1
	} else {
		goto L7
	}
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = v11
	goto L3
L5:
	;
	goto L6
L6:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = int32(8)
	v24 = int32(base.Ui32((v12^base.I32_rotr(v12, int32(16)))&int32(-16711936))>>(uint(v18)%32)) ^ base.I32_rotr(v12, v18)
	goto L3
L7:
	;
	v27 = int32(4)
	v28 = l4 + v27
	v31 = F__ZN13Binary_string7reserveEmm(m, v28, v27, int32(512))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v31 != 0 {
		v101 = v6
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v36)), 0, 4))) = v24
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v40 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v39 + v40
	v47 = v24
	v49 = l1 + v40
	v50 = l2 - v40
	goto L11
L11:
	;
	if base.Ui32(v50) < base.Ui32(int32(5)) {
		v101 = v6
		goto L1
	} else {
		goto L13
	}
L12:
	;
	v101 = v91 - l1
	goto L1
L13:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v57) {
		v101 = v6
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v62 = F__ZN13Binary_string7reserveEmm(m, v28, int32(5), int32(512))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	if v62 != 0 {
		v101 = v6
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v65 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v64 + v65
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v68)), 0, 1))) = uint8(v65)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v73)), 0, 4))) = int32(2)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v77 + int32(4)
	v81 = int32(5)
	v82 = v49 + v81
	v84 = v50 - v81
	v85 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	v86 = F__ZN15Gis_line_string13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m, l4, v82, v84, v85, l4)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	if v86 == int32(0) {
		v101 = v6
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v91 = v86 + v82
	v93 = v47 - int32(1)
	if v93 != 0 {
		v47 = v93
		v49 = v91
		v50 = v84 - v86
		goto L11
	} else {
		goto L19
	}
L19:
	;
	goto L12
}
func F__ZN21Gis_multi_line_string13init_from_wktEP15Gis_read_streamP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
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
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v9 = int32(1)
	v10 = int32(4)
	v11 = l2 + v10
	v14 = F__ZN13Binary_string7reserveEmm(m, v11, v10, int32(512))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v117
L2:
	;
	return int32(0)
L3:
	;
	if v14 != 0 {
		v117 = v9
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v18 + int32(4)
	v24 = F__ZN13Binary_string7reserveEmm(m, v11, int32(5), int32(512))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v24 != 0 {
		v117 = v9
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v31 = int32(0)
	goto L7
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v34 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v33 + v34
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v37)), 0, 1))) = uint8(v34)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v42)), 0, 4))) = int32(2)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v46 + int32(4)
	v51 = F__ZN15Gis_read_stream17check_next_symbolEc(m, l1, int32(40))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L2
	} else {
		goto L9
	}
L8:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v8)), 0, 4))) = v95
	v117 = int32(0)
	goto L1
L9:
	;
	if v51 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(1)
L11:
	;
	goto L12
L12:
	;
	v55 = F__ZN15Gis_line_string13init_from_wktEP15Gis_read_streamP6String(m, v33, l1, l2)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	if v55 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(1)
L15:
	;
	goto L16
L16:
	;
	v60 = F__ZN15Gis_read_stream17check_next_symbolEc(m, l1, int32(41))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	if v60 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(1)
L19:
	;
	goto L20
L20:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v65) <= base.Ui32(v64) {
		v87 = v64
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v95 = v31 + int32(1)
	if base.Ui32(v65) <= base.Ui32(v87) {
		goto L27
	} else {
		goto L28
	}
L22:
	;
	v67 = v64
	goto L23
L23:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v76)), 1, 1))))
	if v78&int32(8) == int32(0) {
		v87 = v67
		goto L21
	} else {
		goto L25
	}
L24:
	;
	v87 = v84
	goto L21
L25:
	;
	v84 = v67 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v84
	if v84 != v65 {
		v67 = v84
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	goto L8
L28:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	if v97 != int32(44) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v100 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v87 + v100
	v106 = F__ZN13Binary_string7reserveEmm(m, v11, int32(5), int32(512))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L2
	} else {
		goto L30
	}
L30:
	;
	if v106 == int32(0) {
		v31 = v95
		goto L7
	} else {
		goto L31
	}
L31:
	;
	v117 = v100
	goto L1
}
func F__ZN21Json_schema_min_items14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 float64
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v15 != int32(4) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(8478006)
		F_my_error(m, int32(4193), int32(0), v11+int32(16))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v55 = int32(1)
			m.G0 = v11 + int32(32)
			return v55
		}
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 60, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 104, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
		v38 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v29, v30, v31, v11+int32(24), v11+int32(28))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			if base.F64_lt(v38, float64(0)) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8590492)
				F_my_error(m, int32(4193), int32(0), v11)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					v55 = int32(1)
					m.G0 = v11 + int32(32)
					return v55
				}
			} else {
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(v38))
				v55 = int32(0)
				m.G0 = v11 + int32(32)
				return v55
			}
		}
	}
}
func F__ZN21Type_handler_geometry26check_types_geom_or_binaryERK25st_mysql_const_lex_stringPKP4Itemjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v24 int32
	_ = v24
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l2 == v4 {
		v62 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v62
L2:
	;
	v16 = l1
	v19 = l2
	goto L3
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 92, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, v21)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v47
	F_my_error(m, int32(4079), int32(0), v10)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L6
	} else {
		goto L16
	}
L5:
	;
	goto L4
L6:
	;
	return int32(0)
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 116, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, v24)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	if v30 != int32(18768272) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 236, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v24)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L6
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v46 = v19 - int32(1)
	if v46 != 0 {
		v16 = v16 + int32(4)
		v19 = v46
		goto L3
	} else {
		goto L15
	}
L12:
	;
	if v36 == int32(0) {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	if v40 != int32(18519724) {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	v62 = v4
	goto L1
L16:
	;
	v62 = int32(1)
	goto L1
}
func F__ZN21set_var_authorization5checkEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	if v9 != int32(3) {
		v13 = int32(0)
		F_my_error(m, int32(1295), v13, v13)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v41 = int32(1)
			m.G0 = v6 + int32(16)
			return v41
		}
	} else {
		v19 = int32(1)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
		if v20&v19 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(8752840)
			F_my_error(m, int32(1568), int32(0), v6)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v41 = v19
				m.G0 = v6 + int32(16)
				return v41
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4)))
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1712, 1))))
			if v31 != int32(1) {
				v41 = int32(0)
				m.G0 = v6 + int32(16)
				return v41
			} else {
				v35 = int32(0)
				F_my_error(m, int32(1820), v35, v35)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					v41 = int32(1)
					m.G0 = v6 + int32(16)
					return v41
				}
			}
		}
	}
}
func F__ZN22Append_block_log_event6get_dbEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	return v2
}
func F__ZN22Histogram_json_builderD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17028964)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))))
	if v5 == int32(1) {
		v8 = m.G0
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v8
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
			return l0
		}
	} else {
		return l0
	}
}
func F__ZN22Sys_var_optimizer_cost13global_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 float64
	_ = v7
	var v8 float64
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v7 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	v8 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(27400680))), 0, 8))) = base.F64_div(v7, v8)
	return int32(0)
}
func F__ZN22Sys_var_optimizer_cost14session_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 float64
	_ = v8
	var v9 float64
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v8 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	v9 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v4+int32(1800))), 0, 8))) = base.F64_div(v8, v9)
	return int32(0)
}
func F__ZN23Annotate_rows_log_eventD0Ev(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	v3 = m.G0
	v4 = F__ZN23Annotate_rows_log_eventD2Ev(m, l0)
	v5 = m.ExcPending
	if v5 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		F_my_free(m, v4)
		v7 = m.ExcPending
		if v7 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	}
}
func F__ZN23Annotate_rows_log_eventD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	v8 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16750776)
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
	if v11 == int32(1) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2484, 4)))
		v19 = v16 + int32(5216)
		v20 = F___pthread_mutex_lock(m, v19)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4))) = v17
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v15
		v24 = F___pthread_mutex_unlock(m, v19)
		mBase = m.M
	} else {
		v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 73, 1))))
		if v25 != int32(1) {
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			v30 = v28 + int32(5216)
			v31 = F___pthread_mutex_lock(m, v30)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = int32(18519724)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 8))) = int64(0)
			v36 = F___pthread_mutex_unlock(m, v30)
			mBase = m.M
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v47 == int32(0) {
		return l0
	} else {
		v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
		if v50&int32(1) == int32(0) {
			return l0
		} else {
			F_my_free(m, v47)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		}
	}
}
func F__ZN23DML_prelocking_strategy14handle_routineEP3THDP17Query_tables_listP19Sroutine_hash_entryP7sp_headPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	if v7 == l3 {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 1))))
		if v9 == int32(4) {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 460, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4))) = v26 | v27
			return int32(0)
		} else {
			v12 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v12)
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 428, 4)))
			F__Z28sp_update_stmt_used_routinesP3THDP17Query_tables_listP8Hash_setI19Sroutine_hash_entryEP10TABLE_LIST(m, l1, l2, l4+int32(508), v16)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 428, 4)))
				F__ZN7sp_head29add_used_tables_to_table_listEP3THDPPP10TABLE_LISTS3_(m, l4, l1, l2+int32(8), v23)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 460, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4))) = v26 | v27
					return int32(0)
				}
			}
		}
	} else {
		v12 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v12)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 428, 4)))
		F__Z28sp_update_stmt_used_routinesP3THDP17Query_tables_listP8Hash_setI19Sroutine_hash_entryEP10TABLE_LIST(m, l1, l2, l4+int32(508), v16)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 428, 4)))
			F__ZN7sp_head29add_used_tables_to_table_listEP3THDPPP10TABLE_LISTS3_(m, l4, l1, l2+int32(8), v23)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 460, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4))) = v26 | v27
				return int32(0)
			}
		}
	}
}
func F__ZN23Database_qualified_name21copy_sp_name_internalEP11st_mem_rootRK12Lex_ident_dbRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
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
	var v33 int64
	_ = v33
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v14 == int32(1) {
		F_lex_string_casedn_root(m, v9+int32(8), l1, v12, v11)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			v29 = v23
			v30 = v24
			v33 = int64(32)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v29) | base.I64_extend_i32_u(v30)<<(uint(v33)%64)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v43 = F_strmake_root(m, l1, v42, v37)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				if v43 != 0 {
					v45 = base.I64_extend_i32_u(v37) << (uint(v33) % 64)
				} else {
					v45 = int64(0)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v45 | base.I64_extend_i32_u(v43)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				m.G0 = v9 + int32(16)
				v53 = int32(0)
				return base.B2i32(v49 == v53) | base.B2i32(v43 == v53)
			}
		}
	} else {
		v26 = F_strmake_root(m, l1, v12, v11)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			if v26 != 0 {
				v28 = v11
			} else {
				v28 = int32(0)
			}
			v29 = v26
			v30 = v28
			v33 = int64(32)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v29) | base.I64_extend_i32_u(v30)<<(uint(v33)%64)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v43 = F_strmake_root(m, l1, v42, v37)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				if v43 != 0 {
					v45 = base.I64_extend_i32_u(v37) << (uint(v33) % 64)
				} else {
					v45 = int64(0)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v45 | base.I64_extend_i32_u(v43)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				m.G0 = v9 + int32(16)
				v53 = int32(0)
				return base.B2i32(v49 == v53) | base.B2i32(v43 == v53)
			}
		}
	}
}
func F__ZN23Field_datetime_with_dec7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 428, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32) int32)(m, l0, v6+int32(12), int32(0))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int64(0)
	} else {
		v18 = v6 + int32(12)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
		v21 = int32(100)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
		v24 = int32(10000)
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		m.G0 = v6 + int32(48)
		return base.I64_extend_i32_u(v19+(v20*v21+v23*v24)) + base.I64_extend_i32_u(v29+(v30*v21+v33*v24))*int64(1000000)
	}
}
func F__ZN23Gis_geometry_collection14init_from_jsonEP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v14 != int32(2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v88
L2:
	;
	v85 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v85
	v88 = v85
	goto L1
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v18 = int32(4)
	v19 = l3 + v18
	v22 = F__ZN13Binary_string7reserveEmm(m, v19, v18, int32(512))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v88 = int32(1)
	goto L1
L7:
	;
	goto L8
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v27 + int32(4)
	v32 = F_json_scan_next(m, l1)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L4
	} else {
		goto L10
	}
L9:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v17)), 0, 4))) = v68
	v88 = int32(0)
	goto L1
L10:
	;
	if v32 != 0 {
		v68 = v5
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v38 = v5
	goto L12
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	switch v43 {
	case 0:
		goto L15
	default:
		v48 = v43
		goto L14
	case 5:
		v68 = v38
		goto L9
	}
L13:
	;
	v68 = v59
	goto L9
L14:
	;
	if v48 != int32(2) {
		goto L2
	} else {
		goto L20
	}
L15:
	;
	v44 = F_json_read_value(m, l1)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L16
	}
L16:
	;
	if v44 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v88 = int32(1)
	goto L1
L18:
	;
	goto L19
L19:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v48 = v47
	goto L14
L20:
	;
	v53 = F__ZN8Geometry16create_from_jsonEP15Geometry_bufferP16st_json_engine_tbP6String(m, v12+int32(4), l1, l2, l3)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	if v53 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v88 = int32(1)
	goto L1
L23:
	;
	goto L24
L24:
	;
	v59 = v38 + int32(1)
	v60 = F_json_scan_next(m, l1)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	if v60 == int32(0) {
		v38 = v59
		goto L12
	} else {
		goto L26
	}
L26:
	;
	goto L13
}
func F__ZN23Gis_geometry_collection18init_from_opresultEP6StringPKcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	v5 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v18 = int32(4)
	v19 = l1 + v18
	v22 = F__ZN13Binary_string7reserveEmm(m, v19, v18, int32(512))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v125
L2:
	;
	return int32(0)
L3:
	;
	if v22 != 0 {
		v125 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v29 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v27)), 0, 4))) = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v31 + int32(4)
	if l3 == v29 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v17)), 0, 4))) = v108
	v125 = v103
	goto L1
L6:
	;
	v103 = int32(1)
	v108 = v5
	goto L5
L7:
	;
	goto L8
L8:
	;
	v39 = int32(0)
	v41 = l2
	v42 = l3
	v44 = v5
	goto L9
L9:
	;
	v51 = int32(0)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	switch v53 {
	case 0:
		v58 = int32(1)
		v59 = v51
		goto L11
	case 1:
		goto L14
	case 2:
		goto L13
	default:
		goto L12
	}
L10:
	;
	v103 = v100
	v108 = v99
	goto L5
L11:
	;
	v62 = F__ZN13Binary_string7reserveEmm(m, v19, int32(5), int32(512))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L2
	} else {
		goto L15
	}
L12:
	;
	v58 = int32(0)
	v59 = int32(1)
	goto L11
L13:
	;
	v58 = int32(3)
	v59 = v51
	goto L11
L14:
	;
	v58 = int32(2)
	v59 = v51
	goto L11
L15:
	;
	if v62 != 0 {
		v125 = v5
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v65 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v64 + v65
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v68)), 0, 1))) = uint8(v65)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v73)), 0, 4))) = v58
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v76 + int32(4)
	if v59 != 0 {
		v125 = v5
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58<<(uint(int32(2))%32))), 18559024, 4)))
	if v82 == int32(0) {
		v125 = v5
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 20, 4)))
	v88 = m.T0[v87].(func(*base.Module, int32) int32)(m, v15+int32(4))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L2
	} else {
		goto L19
	}
L19:
	;
	if v88 == int32(0) {
		v125 = v5
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 24, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32, int32, int32, int32) int32)(m, v88, l1, v41, v42)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L2
	} else {
		goto L21
	}
L21:
	;
	if v94 == int32(0) {
		v125 = v5
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v99 = v44 + int32(1)
	v100 = v39 + v94
	v102 = v42 - v94
	if v102 != 0 {
		v39 = v100
		v41 = v41 + v94
		v42 = v102
		v44 = v99
		goto L9
	} else {
		goto L23
	}
L23:
	;
	goto L10
}
func F__ZN23Json_schema_conditional23get_validation_keywordsEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(44)
}
func F__ZN23Json_schema_multiple_of14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v15 == int32(4) {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 52, 1))))
		if v18&int32(2) == int32(0) {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 60, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 104, 4)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 64, 4)))
			v44 = m.T0[v43].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, v34, v35, v36, int32(10), v11+int32(24), v11+int32(28))
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				if v44 <= int64(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8610032)
					F_my_error(m, int32(4193), int32(0), v11)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v44
						v58 = int32(0)
						m.G0 = v11 + int32(32)
						return v58
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v44
					v58 = int32(0)
					m.G0 = v11 + int32(32)
					return v58
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(8610032)
			F_my_error(m, int32(4193), int32(0), v11+int32(16))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v58 = int32(1)
				m.G0 = v11 + int32(32)
				return v58
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(8610032)
		F_my_error(m, int32(4193), int32(0), v11+int32(16))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			v58 = int32(1)
			m.G0 = v11 + int32(32)
			return v58
		}
	}
}
func F__ZN23Mrr_simple_index_reader13get_rowid_ptrEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 124, 4)))
	return v3
}
func F__ZN24Count_distinct_field_bit3addEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 116, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int64)(m, v8)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = v11
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 536, 1))))
		if v17&int32(2) != 0 {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 484, 4)))
			v33 = F_tree_insert(m, v16+int32(200), v6+int32(8), int32(0), v32)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				v37 = base.B2i32(v33 == int32(0))
				m.G0 = v6 + int32(16)
				return v37
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 464, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
			if base.Ui32(v20) < base.Ui32(v21) {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 484, 4)))
				v33 = F_tree_insert(m, v16+int32(200), v6+int32(8), int32(0), v32)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					v37 = base.B2i32(v33 == int32(0))
					m.G0 = v6 + int32(16)
					return v37
				}
			} else {
				v24 = F__ZN6Unique5flushEv(m, v16)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					if v24 != 0 {
						v37 = int32(1)
						m.G0 = v6 + int32(16)
						return v37
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 484, 4)))
						v33 = F_tree_insert(m, v16+int32(200), v6+int32(8), int32(0), v32)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							v37 = base.B2i32(v33 == int32(0))
							m.G0 = v6 + int32(16)
							return v37
						}
					}
				}
			}
		}
	}
}
func F__ZN24Count_distinct_field_bitD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16836156)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v4 != 0 {
		F__ZN6UniqueD2Ev(m, v4)
		mBase = m.M
		v6 = m.ExcPending
		if v6 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN24PatternedSimdBloomFilterI11FVectorNodeE6InsertEPPKS0_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v11 int64
	_ = v11
	var v14 int64
	_ = v14
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v28 int64
	_ = v28
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v38 int64
	_ = v38
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v63 int64
	_ = v63
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v71 int64
	_ = v71
	var v77 int64
	_ = v77
	var v78 int64
	_ = v78
	var v85 int64
	_ = v85
	var v88 int64
	_ = v88
	var v90 int32
	_ = v90
	var v95 int64
	_ = v95
	var v100 int64
	_ = v100
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
	var v120 int64
	_ = v120
	var v123 int64
	_ = v123
	var v125 int64
	_ = v125
	var v128 int64
	_ = v128
	var v134 int64
	_ = v134
	var v135 int64
	_ = v135
	var v142 int64
	_ = v142
	var v145 int64
	_ = v145
	var v147 int32
	_ = v147
	var v152 int64
	_ = v152
	var v157 int64
	_ = v157
	var v158 int32
	_ = v158
	var v159 int64
	_ = v159
	var v168 int32
	_ = v168
	var v169 int64
	_ = v169
	var v177 int64
	_ = v177
	var v180 int64
	_ = v180
	var v182 int64
	_ = v182
	var v185 int64
	_ = v185
	var v191 int64
	_ = v191
	var v192 int64
	_ = v192
	var v199 int64
	_ = v199
	var v202 int64
	_ = v202
	var v204 int32
	_ = v204
	var v209 int64
	_ = v209
	var v214 int64
	_ = v214
	var v215 int32
	_ = v215
	var v216 int64
	_ = v216
	var v225 int32
	_ = v225
	var v226 int64
	_ = v226
	var v234 int64
	_ = v234
	var v237 int64
	_ = v237
	var v239 int64
	_ = v239
	var v242 int64
	_ = v242
	var v248 int64
	_ = v248
	var v249 int64
	_ = v249
	var v256 int64
	_ = v256
	var v259 int64
	_ = v259
	var v261 int32
	_ = v261
	var v266 int64
	_ = v266
	var v271 int64
	_ = v271
	var v272 int32
	_ = v272
	var v273 int64
	_ = v273
	var v282 int32
	_ = v282
	var v283 int64
	_ = v283
	var v291 int64
	_ = v291
	var v294 int64
	_ = v294
	var v296 int64
	_ = v296
	var v299 int64
	_ = v299
	var v305 int64
	_ = v305
	var v306 int64
	_ = v306
	var v313 int64
	_ = v313
	var v316 int64
	_ = v316
	var v318 int32
	_ = v318
	var v323 int64
	_ = v323
	var v328 int64
	_ = v328
	var v329 int32
	_ = v329
	var v330 int64
	_ = v330
	var v339 int32
	_ = v339
	var v340 int64
	_ = v340
	var v348 int64
	_ = v348
	var v351 int64
	_ = v351
	var v353 int64
	_ = v353
	var v356 int64
	_ = v356
	var v362 int64
	_ = v362
	var v363 int64
	_ = v363
	var v370 int64
	_ = v370
	var v373 int64
	_ = v373
	var v375 int32
	_ = v375
	var v380 int64
	_ = v380
	var v385 int64
	_ = v385
	var v386 int32
	_ = v386
	var v387 int64
	_ = v387
	var v396 int32
	_ = v396
	var v397 int64
	_ = v397
	var v405 int64
	_ = v405
	var v408 int64
	_ = v408
	var v410 int64
	_ = v410
	var v413 int64
	_ = v413
	var v419 int64
	_ = v419
	var v420 int64
	_ = v420
	var v427 int64
	_ = v427
	var v430 int64
	_ = v430
	var v432 int32
	_ = v432
	var v437 int64
	_ = v437
	var v442 int64
	_ = v442
	var v443 int32
	_ = v443
	var v444 int64
	_ = v444
	var v453 int32
	_ = v453
	var v454 int64
	_ = v454
	var v462 int64
	_ = v462
	v8 = l0 + int32(20)
	v9 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
	v11 = v9 ^ int64(-4090762196417718878)
	v14 = int64(16)
	v20 = int64(-6939452855193903323)
	v21 = (base.I64_rotl(v11, int64(40)) ^ (v11<<(uint(v14)%64) | int64(51002)) ^ v11) * v20
	v28 = (int64(base.Ui64(v21)>>(uint(int64(35))%64)) + int64(8) ^ v21) * v20
	v31 = int64(base.Ui64(v28)>>(uint(int64(28))%64)) ^ v28
	v33 = int32(3)
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(base.Ui32(base.I32_wrap_i64(v31))>>(uint(v33)%32))&int32(127))), 0, 8)))
	v43 = int64(base.Ui64(v38)>>(uint(v31&int64(7))%64)) & int64(144115188075855871)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v54 = v44 + base.I32_wrap_i64((v45-int64(1))&int64(base.Ui64(v31)>>(uint(v14)%64)))<<(uint(v33)%32)
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8)))
	if v31&int64(64512) != int64(0) {
		v63 = base.I64_rotl(v43, int64(base.Ui64(v31)>>(uint(int64(10))%64)))
	} else {
		v63 = v43
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 8))) = v55 | v63
	v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))))
	v68 = v66 ^ int64(-4090762196417718878)
	v71 = int64(16)
	v77 = int64(-6939452855193903323)
	v78 = (base.I64_rotl(v68, int64(40)) ^ (v68<<(uint(v71)%64) | int64(51002)) ^ v68) * v77
	v85 = (int64(base.Ui64(v78)>>(uint(int64(35))%64)) + int64(8) ^ v78) * v77
	v88 = int64(base.Ui64(v85)>>(uint(int64(28))%64)) ^ v85
	v90 = int32(3)
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(base.Ui32(base.I32_wrap_i64(v88))>>(uint(v90)%32))&int32(127))), 0, 8)))
	v100 = int64(base.Ui64(v95)>>(uint(v88&int64(7))%64)) & int64(144115188075855871)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v111 = v101 + base.I32_wrap_i64((v102-int64(1))&int64(base.Ui64(v88)>>(uint(v71)%64)))<<(uint(v90)%32)
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8)))
	if v88&int64(64512) != int64(0) {
		v120 = base.I64_rotl(v100, int64(base.Ui64(v88)>>(uint(int64(10))%64)))
	} else {
		v120 = v100
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8))) = v112 | v120
	v123 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))))
	v125 = v123 ^ int64(-4090762196417718878)
	v128 = int64(16)
	v134 = int64(-6939452855193903323)
	v135 = (base.I64_rotl(v125, int64(40)) ^ (v125<<(uint(v128)%64) | int64(51002)) ^ v125) * v134
	v142 = (int64(base.Ui64(v135)>>(uint(int64(35))%64)) + int64(8) ^ v135) * v134
	v145 = int64(base.Ui64(v142)>>(uint(int64(28))%64)) ^ v142
	v147 = int32(3)
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(base.Ui32(base.I32_wrap_i64(v145))>>(uint(v147)%32))&int32(127))), 0, 8)))
	v157 = int64(base.Ui64(v152)>>(uint(v145&int64(7))%64)) & int64(144115188075855871)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v168 = v158 + base.I32_wrap_i64((v159-int64(1))&int64(base.Ui64(v145)>>(uint(v128)%64)))<<(uint(v147)%32)
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 8)))
	if v145&int64(64512) != int64(0) {
		v177 = base.I64_rotl(v157, int64(base.Ui64(v145)>>(uint(int64(10))%64)))
	} else {
		v177 = v157
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 8))) = v169 | v177
	v180 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))))
	v182 = v180 ^ int64(-4090762196417718878)
	v185 = int64(16)
	v191 = int64(-6939452855193903323)
	v192 = (base.I64_rotl(v182, int64(40)) ^ (v182<<(uint(v185)%64) | int64(51002)) ^ v182) * v191
	v199 = (int64(base.Ui64(v192)>>(uint(int64(35))%64)) + int64(8) ^ v192) * v191
	v202 = int64(base.Ui64(v199)>>(uint(int64(28))%64)) ^ v199
	v204 = int32(3)
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(base.Ui32(base.I32_wrap_i64(v202))>>(uint(v204)%32))&int32(127))), 0, 8)))
	v214 = int64(base.Ui64(v209)>>(uint(v202&int64(7))%64)) & int64(144115188075855871)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v225 = v215 + base.I32_wrap_i64((v216-int64(1))&int64(base.Ui64(v202)>>(uint(v185)%64)))<<(uint(v204)%32)
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 8)))
	if v202&int64(64512) != int64(0) {
		v234 = base.I64_rotl(v214, int64(base.Ui64(v202)>>(uint(int64(10))%64)))
	} else {
		v234 = v214
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 8))) = v226 | v234
	v237 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v239 = v237 ^ int64(-4090762196417718878)
	v242 = int64(16)
	v248 = int64(-6939452855193903323)
	v249 = (base.I64_rotl(v239, int64(40)) ^ (v239<<(uint(v242)%64) | int64(51002)) ^ v239) * v248
	v256 = (int64(base.Ui64(v249)>>(uint(int64(35))%64)) + int64(8) ^ v249) * v248
	v259 = int64(base.Ui64(v256)>>(uint(int64(28))%64)) ^ v256
	v261 = int32(3)
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(base.Ui32(base.I32_wrap_i64(v259))>>(uint(v261)%32))&int32(127))), 0, 8)))
	v271 = int64(base.Ui64(v266)>>(uint(v259&int64(7))%64)) & int64(144115188075855871)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v282 = v272 + base.I32_wrap_i64((v273-int64(1))&int64(base.Ui64(v259)>>(uint(v242)%64)))<<(uint(v261)%32)
	v283 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 8)))
	if v259&int64(64512) != int64(0) {
		v291 = base.I64_rotl(v271, int64(base.Ui64(v259)>>(uint(int64(10))%64)))
	} else {
		v291 = v271
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 8))) = v283 | v291
	v294 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
	v296 = v294 ^ int64(-4090762196417718878)
	v299 = int64(16)
	v305 = int64(-6939452855193903323)
	v306 = (base.I64_rotl(v296, int64(40)) ^ (v296<<(uint(v299)%64) | int64(51002)) ^ v296) * v305
	v313 = (int64(base.Ui64(v306)>>(uint(int64(35))%64)) + int64(8) ^ v306) * v305
	v316 = int64(base.Ui64(v313)>>(uint(int64(28))%64)) ^ v313
	v318 = int32(3)
	v323 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(base.Ui32(base.I32_wrap_i64(v316))>>(uint(v318)%32))&int32(127))), 0, 8)))
	v328 = int64(base.Ui64(v323)>>(uint(v316&int64(7))%64)) & int64(144115188075855871)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v339 = v329 + base.I32_wrap_i64((v330-int64(1))&int64(base.Ui64(v316)>>(uint(v299)%64)))<<(uint(v318)%32)
	v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 8)))
	if v316&int64(64512) != int64(0) {
		v348 = base.I64_rotl(v328, int64(base.Ui64(v316)>>(uint(int64(10))%64)))
	} else {
		v348 = v328
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 8))) = v340 | v348
	v351 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v353 = v351 ^ int64(-4090762196417718878)
	v356 = int64(16)
	v362 = int64(-6939452855193903323)
	v363 = (base.I64_rotl(v353, int64(40)) ^ (v353<<(uint(v356)%64) | int64(51002)) ^ v353) * v362
	v370 = (int64(base.Ui64(v363)>>(uint(int64(35))%64)) + int64(8) ^ v363) * v362
	v373 = int64(base.Ui64(v370)>>(uint(int64(28))%64)) ^ v370
	v375 = int32(3)
	v380 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(base.Ui32(base.I32_wrap_i64(v373))>>(uint(v375)%32))&int32(127))), 0, 8)))
	v385 = int64(base.Ui64(v380)>>(uint(v373&int64(7))%64)) & int64(144115188075855871)
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v387 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v396 = v386 + base.I32_wrap_i64((v387-int64(1))&int64(base.Ui64(v373)>>(uint(v356)%64)))<<(uint(v375)%32)
	v397 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 8)))
	if v373&int64(64512) != int64(0) {
		v405 = base.I64_rotl(v385, int64(base.Ui64(v373)>>(uint(int64(10))%64)))
	} else {
		v405 = v385
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 8))) = v397 | v405
	v408 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))))
	v410 = v408 ^ int64(-4090762196417718878)
	v413 = int64(16)
	v419 = int64(-6939452855193903323)
	v420 = (base.I64_rotl(v410, int64(40)) ^ (v410<<(uint(v413)%64) | int64(51002)) ^ v410) * v419
	v427 = (int64(base.Ui64(v420)>>(uint(int64(35))%64)) + int64(8) ^ v420) * v419
	v430 = int64(base.Ui64(v427)>>(uint(int64(28))%64)) ^ v427
	v432 = int32(3)
	v437 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(base.Ui32(base.I32_wrap_i64(v430))>>(uint(v432)%32))&int32(127))), 0, 8)))
	v442 = int64(base.Ui64(v437)>>(uint(v430&int64(7))%64)) & int64(144115188075855871)
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v444 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v453 = v443 + base.I32_wrap_i64((v444-int64(1))&int64(base.Ui64(v430)>>(uint(v413)%64)))<<(uint(v432)%32)
	v454 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 8)))
	if v430&int64(64512) != int64(0) {
		v462 = base.I64_rotl(v442, int64(base.Ui64(v430)>>(uint(int64(10))%64)))
	} else {
		v462 = v442
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 8))) = v454 | v462
	return
}
func F__ZN24Time_and_counter_tracker13stop_trackingEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v20 int64
	_ = v20
	var v23 int64
	_ = v23
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v42 int32
	_ = v42
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = F_gettimeofday(m, v8)
	mBase = m.M
	if v11 == int32(0) {
		v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8)))
		v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8)))
		v23 = v14 + v15*int64(1000000)
	} else {
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
		v23 = v20 + int64(1)
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v23
	m.G0 = v8 + int32(16)
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v23 - v28 + v30
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10640, 4)))
	if v34 != 0 {
		v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
		v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10648, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = v35 + (v23 - v36)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10640, 4))) = int32(0)
	} else {
	}
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v42 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10648, 8))) = v23
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10640, 4))) = v42
	} else {
	}
	return
}
func F__ZN24Type_handler_assoc_array25check_key_expression_typeEP4Item(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(576)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 572, 4))) = int32(48)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 1))))
	if v12&int32(62) == v2 {
		v17 = int64(4294967892)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 8))) = v17
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 408, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v17
		v28 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v8+int32(8), v8+int32(572), int32(0))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			if v28 == int32(0) {
				v124 = v2
				m.G0 = v8 + int32(576)
				return v124
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 4))) = int32(18519724)
				v37, v37__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v8, int32(552), v37, v37__h)
				v40 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 2))) = uint16(v40)
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 296, 4)))
				m.T0[v46].(func(*base.Module, int32, int32, int32))(m, l0, v8+int32(548), int32(0))
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					v49 = int32(m.ExcTag)
					v50 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
					if v53 == int32(1) {
						v56 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v56)
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
						F_my_free(m, v58)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v49)
								m.ExcVals[0] = uint64(v50)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v49)
							m.ExcVals[0] = uint64(v50)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v69 = v8 + int32(24)
					base.MemoryFill(m, v69, int32(0), int32(512))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(16058220)
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 536, 4))) = v75
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 540, 4))) = v77
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 544, 4))) = v79
					v82 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v69, int32(512), v75, v77, v79)
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						v89 = int32(m.ExcTag)
						v90 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
						if v93 == int32(1) {
							v96 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v96)
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
							F_my_free(m, v98)
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v89)
									m.ExcVals[0] = uint64(v90)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v89)
								m.ExcVals[0] = uint64(v90)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v69
						F_my_error(m, int32(4172), int32(0), v8)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							v89 = int32(m.ExcTag)
							v90 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
							if v93 == int32(1) {
								v96 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v96)
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
								F_my_free(m, v98)
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v89)
									m.ExcVals[0] = uint64(v90)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v108 = int32(1)
							v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
							if v109 != v108 {
								v124 = v108
								m.G0 = v8 + int32(576)
								return v124
							} else {
								v112 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v112)
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
								F_my_free(m, v114)
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v122 = m.ExcPending
									if v122 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v124 = v108
									m.G0 = v8 + int32(576)
									return v124
								}
							}
						}
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 4))) = int32(18519724)
		v37, v37__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v8, int32(552), v37, v37__h)
		v40 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 2))) = uint16(v40)
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 296, 4)))
		m.T0[v46].(func(*base.Module, int32, int32, int32))(m, l0, v8+int32(548), int32(0))
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			v49 = int32(m.ExcTag)
			v50 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
			if v53 == int32(1) {
				v56 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v56)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
				F_my_free(m, v58)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v49)
						m.ExcVals[0] = uint64(v50)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v49)
					m.ExcVals[0] = uint64(v50)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v69 = v8 + int32(24)
			base.MemoryFill(m, v69, int32(0), int32(512))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(16058220)
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 536, 4))) = v75
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 540, 4))) = v77
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 544, 4))) = v79
			v82 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v69, int32(512), v75, v77, v79)
			mBase = m.M
			v83 = m.ExcPending
			if v83 != 0 {
				v89 = int32(m.ExcTag)
				v90 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
				if v93 == int32(1) {
					v96 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v96)
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
					F_my_free(m, v98)
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v89)
							m.ExcVals[0] = uint64(v90)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v89)
						m.ExcVals[0] = uint64(v90)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v69
				F_my_error(m, int32(4172), int32(0), v8)
				mBase = m.M
				v88 = m.ExcPending
				if v88 != 0 {
					v89 = int32(m.ExcTag)
					v90 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
					if v93 == int32(1) {
						v96 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v96)
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
						F_my_free(m, v98)
						mBase = m.M
						v100 = m.ExcPending
						if v100 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v89)
								m.ExcVals[0] = uint64(v90)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v89)
							m.ExcVals[0] = uint64(v90)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v108 = int32(1)
					v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
					if v109 != v108 {
						v124 = v108
						m.G0 = v8 + int32(576)
						return v124
					} else {
						v112 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v112)
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
						F_my_free(m, v114)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v122 = m.ExcPending
							if v122 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v124 = v108
							m.G0 = v8 + int32(576)
							return v124
						}
					}
				}
			}
		}
	}
}
func F__ZN24Type_handler_assoc_array26check_subscript_expressionEPK12Type_handlerP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	v6 = m.G0
	v8 = v6 - int32(576)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 572, 4))) = l0
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler(m, v8+int32(572), v15)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v19 != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
				v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, l1)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(8800440)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v25
					F_my_error(m, int32(4079), int32(0), v8)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						v135 = int32(1)
						m.G0 = v8 + int32(576)
						return v135
					}
				}
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 284, 4)))
				v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, l1)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					if v35 != 0 {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 800, 4)))
						v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, l1)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							if v40 == int32(0) {
								v135 = int32(0)
								m.G0 = v8 + int32(576)
								return v135
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 4))) = int32(18519724)
								v47, v47__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v8, int32(552), v47, v47__h)
								v50 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 2))) = uint16(v50)
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 296, 4)))
								m.T0[v56].(func(*base.Module, int32, int32, int32))(m, l1, v8+int32(548), int32(0))
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									v59 = int32(m.ExcTag)
									v60 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
									if v63 == int32(1) {
										v66 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v66)
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
										F_my_free(m, v68)
										mBase = m.M
										v70 = m.ExcPending
										if v70 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v76 = m.ExcPending
											if v76 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v59)
												m.ExcVals[0] = uint64(v60)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v59)
											m.ExcVals[0] = uint64(v60)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v79 = v8 + int32(24)
									base.MemoryFill(m, v79, int32(0), int32(512))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(16058220)
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 536, 4))) = v85
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 540, 4))) = v87
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 544, 4))) = v89
									v92 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v79, int32(512), v85, v87, v89)
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										v101 = int32(m.ExcTag)
										v102 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
										if v105 == int32(1) {
											v108 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v108)
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
											F_my_free(m, v110)
											mBase = m.M
											v112 = m.ExcPending
											if v112 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v118 = m.ExcPending
												if v118 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v101)
													m.ExcVals[0] = uint64(v102)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v101)
												m.ExcVals[0] = uint64(v102)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v79
										F_my_error(m, int32(4172), int32(0), v8+int32(16))
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											v101 = int32(m.ExcTag)
											v102 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
											if v105 == int32(1) {
												v108 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v108)
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
												F_my_free(m, v110)
												mBase = m.M
												v112 = m.ExcPending
												if v112 != 0 {
													m.ExcPending = 0
													m.G0 = v8
													F__ZSt9terminatev(m)
													mBase = m.M
													v118 = m.ExcPending
													if v118 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v101)
														m.ExcVals[0] = uint64(v102)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												{
													m.ExcTag = uint32(v101)
													m.ExcVals[0] = uint64(v102)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											v120 = int32(1)
											v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
											if v121 != v120 {
												v135 = v120
												m.G0 = v8 + int32(576)
												return v135
											} else {
												v124 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v124)
												v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
												F_my_free(m, v126)
												mBase = m.M
												v128 = m.ExcPending
												if v128 != 0 {
													m.ExcPending = 0
													m.G0 = v8
													F__ZSt9terminatev(m)
													mBase = m.M
													v134 = m.ExcPending
													if v134 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v135 = v120
													m.G0 = v8 + int32(576)
													return v135
												}
											}
										}
									}
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 4))) = int32(18519724)
						v47, v47__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v8, int32(552), v47, v47__h)
						v50 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 2))) = uint16(v50)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 296, 4)))
						m.T0[v56].(func(*base.Module, int32, int32, int32))(m, l1, v8+int32(548), int32(0))
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							v59 = int32(m.ExcTag)
							v60 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
							if v63 == int32(1) {
								v66 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v66)
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
								F_my_free(m, v68)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v76 = m.ExcPending
									if v76 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v59)
										m.ExcVals[0] = uint64(v60)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v59)
									m.ExcVals[0] = uint64(v60)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v79 = v8 + int32(24)
							base.MemoryFill(m, v79, int32(0), int32(512))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(16058220)
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 536, 4))) = v85
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 540, 4))) = v87
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 544, 4))) = v89
							v92 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v79, int32(512), v85, v87, v89)
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								v101 = int32(m.ExcTag)
								v102 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
								if v105 == int32(1) {
									v108 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v108)
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
									F_my_free(m, v110)
									mBase = m.M
									v112 = m.ExcPending
									if v112 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v118 = m.ExcPending
										if v118 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v101)
											m.ExcVals[0] = uint64(v102)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v101)
										m.ExcVals[0] = uint64(v102)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v79
								F_my_error(m, int32(4172), int32(0), v8+int32(16))
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									v101 = int32(m.ExcTag)
									v102 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
									if v105 == int32(1) {
										v108 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v108)
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
										F_my_free(m, v110)
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v118 = m.ExcPending
											if v118 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v101)
												m.ExcVals[0] = uint64(v102)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v101)
											m.ExcVals[0] = uint64(v102)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v120 = int32(1)
									v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))))
									if v121 != v120 {
										v135 = v120
										m.G0 = v8 + int32(576)
										return v135
									} else {
										v124 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 568, 1))) = uint8(v124)
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
										F_my_free(m, v126)
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v134 = m.ExcPending
											if v134 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v135 = v120
											m.G0 = v8 + int32(576)
											return v135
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
func F__ZN25Frame_unbounded_following18pre_next_partitionEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v5 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = l1
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v12 = v8 + v9*base.I32_wrap_i64(l1)
		if base.Ui32(v7) < base.Ui32(v12) {
			v14 = v7
		} else {
			v14 = v12
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v14
	}
	v20 = F__Z21test_if_group_changedR4ListI11Cached_itemE(m, l0+int32(80))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return
	} else {
		if v20 < int32(0) {
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
			if v24 != int32(1) {
			} else {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v27)
			}
		} else {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v27)
		}
		v29 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v29)
		return
	}
}
func F__ZN25Rowid_filter_sorted_array5allocEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v2 = int32(0)
	v5 = l0 + int32(12)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = F_init_dynamic_array2(m, v2, v5, v6, v2, v8, int32(512), v2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v16 = l0 + int32(40)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v5
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v18 + v19*v20
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v24 + v25*v26
		return int32(0)
	}
}
func F__ZN25Rowid_filter_sorted_array5checkEPvPc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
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
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	v4 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v11 = v9 - int32(1)
	if v11 < v4 {
		v53 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v53
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v17 = int32(0)
	v20 = v11
	goto L3
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v27 = int32(base.Ui32(v17+v20) >> (uint(int32(1)) % 32))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v31 = F_refpos_order_cmp(m, v14, v24+v27*v28, l2)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v53 = v36
	goto L1
L5:
	;
	return int32(0)
L6:
	;
	v36 = base.B2i32(v31 == int32(0))
	if v31 == int32(0) {
		v53 = v36
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v42 = base.B2i32(v31 < int32(0))
	if v31 < int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v43 = v27 + int32(1)
	goto L10
L9:
	;
	v43 = v17
	goto L10
L10:
	;
	if v31 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v46 = v20
	goto L13
L12:
	;
	v46 = v27 - int32(1)
	goto L13
L13:
	;
	if v43 <= v46 {
		v17 = v43
		v20 = v46
		goto L3
	} else {
		goto L14
	}
L14:
	;
	goto L4
}
func F__ZN25Rowid_filter_sorted_arrayD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17024800)
	F_delete_dynamic(m, l0+int32(12))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		return
	}
}
func F__ZN25Table_function_json_table15end_nested_pathEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v3 + int32(92)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = v7
	return
}
func F__ZN26Field_varstring_compressed4sendEP8Protocol(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZN5Field4sendEP8Protocol(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F__ZN26Field_varstring_compressed5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v16 = v14 - int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 4)))
	v21 = base.I32_div_u_s(v16, v20)
	v22 = F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm(m, l0, v11+v12, v14, l1, l2, v16, v9+int32(12), l3, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
		if v27 == int32(1) {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v26)
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 2))) = uint16(v26)
		}
		m.G0 = v9 + int32(16)
		return v22
	}
}
func F__ZN26Start_encryption_log_eventD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16749940)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v7 == int32(0) {
		F_my_free(m, l0)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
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
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
		if v10&int32(1) == int32(0) {
			F_my_free(m, l0)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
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
			F_my_free(m, v7)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				F_my_free(m, l0)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			}
		}
	}
}
func F__ZN27Frame_range_current_row_topD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17023976)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v8 != int32(18584248) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = v8
	goto L4
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(17023368)
	goto L13
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v15 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	m.T0[v18].(func(*base.Module, int32))(m, v15)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	if v16 != int32(18584248) {
		v12 = v16
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	goto L8
L11:
	;
	goto L5
L12:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v53 != int32(18584248) {
		goto L24
	} else {
		goto L25
	}
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v35 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L12
L15:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L9
	} else {
		goto L23
	}
L16:
	;
	F_my_free(m, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v38 == int32(0) {
		goto L12
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	F_end_slave_io_cache(m, v38)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	F_my_free(m, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L15
	} else {
		goto L22
	}
L22:
	;
	goto L14
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	v57 = v53
	goto L27
L25:
	;
	goto L26
L26:
	;
	return l0
L27:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v60 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
	m.T0[v63].(func(*base.Module, int32))(m, v60)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L9
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	if v61 != int32(18584248) {
		v57 = v61
		goto L27
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	goto L28
}
func F__ZN27No_such_table_error_handler21safely_trapped_errorsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	return base.B2i32(v2 == v3) & base.B2i32(v3 < v5)
}
func F__ZN27subselect_table_scan_engine13partial_matchEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	var v30 int32
	_ = v30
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v10 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v8, int32(1))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
	v85 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 352, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 404, 4))) = v85
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 644, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v84)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L2
	} else {
		goto L31
	}
L2:
	;
	return int32(0)
L3:
	;
	if v10 != 0 {
		v80 = int32(0)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v22 = v17
	goto L7
L6:
	;
	v18 = m.G1
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(372))), 0, 4)))
	goto L8
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2252, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 344, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, v15, int32(3), v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L2
	} else {
		goto L9
	}
L8:
	;
	v22 = v21
	goto L7
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v30 = v28
	goto L10
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4)))
	v36 = F__ZN7handler11ha_rnd_nextEPh(m, v34, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L2
	} else {
		goto L12
	}
L11:
	;
	v80 = int32(1)
	goto L1
L12:
	;
	if v36 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v38 = int32(0)
	if v36 == int32(137) {
		v80 = v38
		goto L1
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	if v45 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v42 = F__Z12report_errorP5TABLEi(m, v41, v36)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	v80 = v38
	goto L1
L18:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 588, 4)))
	if v70 != v75 {
		v30 = v73
		goto L10
	} else {
		goto L30
	}
L19:
	;
	v70 = int32(0)
	goto L18
L20:
	;
	goto L21
L21:
	;
	v51 = v45
	v52 = int32(0)
	v53 = v44
	goto L22
L22:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 132, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32) int64)(m, v51)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L2
	} else {
		goto L24
	}
L23:
	;
	v70 = v65
	goto L18
L24:
	;
	if v57 == int64(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 74, 1))))
	if v61 != int32(1) {
		v70 = v52
		goto L18
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v65 = v52 + int32(1)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	if v67 != 0 {
		v51 = v67
		v52 = v65
		v53 = v66
		goto L22
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	goto L23
L30:
	;
	goto L11
L31:
	;
	return v80
}
func F__ZN28Create_func_format_pico_time12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45, v45__h uint64
	_, _ = v45, v45__h
	v4, v4__h = 0x0, 0x0
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(192))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			v19 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v19
			v21 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v21
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v19)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v37 = v35 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v37)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v40 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4))) = v40
			v42 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 2))) = uint16(v42)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v39)
			v45, v45__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v18, int32(132), v45, v45__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 148, 2))) = uint16(v21)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 164, 4))) = v40
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16595272)
			base.Simd_p_v128_store(m, v18, int32(168), v4, v4__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 184, 2))) = uint16(v21)
		} else {
		}
		return v8
	}
}
func F__ZN28QUICK_INDEX_INTERSECT_SELECT11get_explainEP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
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
	var v34 int32
	_ = v34
	var v38 int64
	_ = v38
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v147 int32
	_ = v147
	v3 = int32(0)
	v8 = m.G0
	goto L1
L1:
	;
	v10 = F_alloc_root(m, l1, int32(44))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v10 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	return int32(0)
L8:
	;
	goto L9
L9:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v28 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v10 + int32(20)
	v34 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v28
	v38 = int64(-4294967296)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 8))) = v38
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 8))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v10 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v34
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v47 == v28 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	return v147
L12:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	if v89 != 0 {
		goto L25
	} else {
		goto L26
	}
L13:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 52, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32) int32)(m, v47, l1)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	if v52 == int32(0) {
		v147 = v3
		goto L11
	} else {
		goto L15
	}
L15:
	;
	goto L16
L16:
	;
	v56 = m.G1
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(372))), 0, 4)))
	goto L19
L17:
	;
	if v61 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L5
	} else {
		goto L21
	}
L19:
	;
	v61 = F_thd_alloc(m, v59, int32(8))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L22:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(0)
	goto L12
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(18584248)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v61
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v80
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v82 + int32(1)
	goto L12
L25:
	;
	v90 = v89
	v93 = v88
	goto L28
L26:
	;
	goto L27
L27:
	;
	v147 = v10
	goto L11
L28:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 52, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int32) int32)(m, v90, l1)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L5
	} else {
		goto L30
	}
L29:
	;
	goto L27
L30:
	;
	if v99 == int32(0) {
		v147 = v3
		goto L11
	} else {
		goto L31
	}
L31:
	;
	goto L32
L32:
	;
	v103 = m.G1
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(372))), 0, 4)))
	goto L35
L33:
	;
	if v108 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L34:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L5
	} else {
		goto L37
	}
L35:
	;
	v108 = F_thd_alloc(m, v106, int32(8))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	goto L33
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
	if v134 != 0 {
		v90 = v134
		v93 = v133
		goto L28
	} else {
		goto L42
	}
L39:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(0)
	goto L38
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4))) = v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = int32(18584248)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = v108
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v127
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v129 + int32(1)
	goto L38
L42:
	;
	goto L29
}
func F__ZN28Range_rowid_filter_cost_info12apply_filterEP3THDP5TABLEP13ALL_READ_COSTPdS6_jd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64) int32 {
	mBase := m.M
	_ = mBase
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 float64
	_ = v37
	var v38 float64
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 float64
	_ = v42
	var v43 int64
	_ = v43
	var v45 float64
	_ = v45
	var v47 float64
	_ = v47
	var v49 float64
	_ = v49
	var v51 float64
	_ = v51
	var v52 float64
	_ = v52
	var v53 float64
	_ = v53
	var v54 float64
	_ = v54
	var v56 float64
	_ = v56
	var v57 float64
	_ = v57
	var v58 float64
	_ = v58
	var v59 float64
	_ = v59
	var v60 float64
	_ = v60
	var v62 float64
	_ = v62
	var v63 float64
	_ = v63
	var v64 float64
	_ = v64
	var v66 float64
	_ = v66
	var v67 float64
	_ = v67
	var v68 int64
	_ = v68
	var v69 float64
	_ = v69
	var v71 float64
	_ = v71
	var v72 float64
	_ = v72
	var v73 float64
	_ = v73
	var v74 float64
	_ = v74
	var v75 int64
	_ = v75
	var v76 float64
	_ = v76
	var v78 float64
	_ = v78
	var v80 int32
	_ = v80
	var v81 float64
	_ = v81
	var v83 float64
	_ = v83
	var v87 float64
	_ = v87
	var v92 float64
	_ = v92
	var v94 float64
	_ = v94
	var v99 float64
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 float64
	_ = v123
	var v124 float64
	_ = v124
	var v125 int32
	_ = v125
	var v126 float64
	_ = v126
	var v128 float64
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 float64
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 float64
	_ = v150
	var v151 int64
	_ = v151
	var v152 float64
	_ = v152
	var v154 float64
	_ = v154
	var v155 float64
	_ = v155
	var v156 int64
	_ = v156
	var v157 float64
	_ = v157
	var v159 float64
	_ = v159
	var v161 int32
	_ = v161
	var v162 float64
	_ = v162
	var v164 float64
	_ = v164
	var v166 float64
	_ = v166
	var v167 float64
	_ = v167
	var v169 float64
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 float64
	_ = v176
	var v178 float64
	_ = v178
	var v180 int32
	_ = v180
	var v181 float64
	_ = v181
	var v183 float64
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 float64
	_ = v189
	var v190 float64
	_ = v190
	var v191 int32
	_ = v191
	var v192 float64
	_ = v192
	var v194 float64
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 float64
	_ = v201
	var v203 float64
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
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v226 int64
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v251 float64
	_ = v251
	var v254 int32
	_ = v254
	v33 = m.G0
	v35 = v33 - int32(16)
	m.G0 = v35
	v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	v38 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v40 != 0 {
		v49 = float64(0)
	} else {
		v42 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
		v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
		v45 = F_log2(m, base.F64_convert_i64_u(v43))
		mBase = m.M
		v47 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
		v49 = base.F64_add(base.F64_mul(v42, v45), v47)
	}
	v51 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
	v52 = base.F64_mul(v38, v51)
	v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2040, 8)))
	v54 = base.F64_mul(l6, v53)
	v56 = base.F64_mul(v38, v49)
	v57 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
	v58 = base.F64_add(v56, v57)
	v59 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8)))
	v60 = base.F64_mul(v51, v59)
	v62 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 48, 8)))
	v63 = base.F64_mul(v51, v62)
	v64 = base.F64_add(base.F64_add(v58, v60), v63)
	v66 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v67 = base.F64_mul(l6, v66)
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 8)))
	v69 = base.F64_convert_i64_s(v68)
	if base.F64_lt(v67, v69) != 0 {
		v71 = v67
	} else {
		v71 = v69
	}
	v72 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v73 = base.F64_mul(v51, v72)
	v74 = base.F64_mul(l6, v73)
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 8)))
	v76 = base.F64_convert_i64_s(v75)
	if base.F64_gt(v76, v74) != 0 {
		v78 = v74
	} else {
		v78 = v76
	}
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 4)))
	v81 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 8)))
	v83 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 48, 8)))
	v87 = base.F64_add(v37, base.F64_add(base.F64_mul(v52, v54), base.F64_add(base.F64_mul(v64, l6), base.F64_mul(base.F64_mul(base.F64_add(v71, v78), v81), v83))))
	v92 = base.F64_mul(l6, v72)
	if base.F64_lt(v92, v76) != 0 {
		v94 = v92
	} else {
		v94 = v76
	}
	v99 = base.F64_add(base.F64_mul(v38, v54), base.F64_add(base.F64_mul(base.F64_add(base.F64_add(v57, v59), v62), l6), base.F64_mul(base.F64_mul(base.F64_add(v71, v94), v81), v83)))
	if base.F64_lt(v87, v99) == int32(0) {
		v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))))
		v104 = v103
	} else {
		v104 = int32(1)
	}
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	if v105 == int32(0) {
		if v104&int32(1) != 0 {
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8))) = v60
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v73
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 48, 8))) = v63
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8))) = v58
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v66
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v52
			v251 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = base.F64_add(v37, v251)
			v254 = l0
		} else {
			v254 = int32(0)
		}
		m.G0 = v35 + int32(16)
		return v254
	} else {
		v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 36, 4)))
		if v108 != 0 {
			if v104&int32(1) != 0 {
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8))) = v60
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v73
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 48, 8))) = v63
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8))) = v58
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v66
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v52
				v251 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = base.F64_add(v37, v251)
				v254 = l0
			} else {
				v254 = int32(0)
			}
			m.G0 = v35 + int32(16)
			return v254
		} else {
			v110 = F__ZN18Json_writer_objectC2EP3THDPKc(m, v35, l1, int32(8529977))
			mBase = m.M
			v111 = m.ExcPending
			if v111 != 0 {
				v219 = l1
				v225 = int32(m.ExcTag)
				v226 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v35
				v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
				mBase = m.M
				v232 = m.ExcPending
				if v232 != 0 {
				} else {
					{
						m.ExcTag = uint32(v225)
						m.ExcVals[0] = uint64(v226)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v120 = F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m, v110, int32(8419492), v113+v114*int32(120)+int32(56))
				mBase = m.M
				v121 = m.ExcPending
				if v121 != 0 {
					v219 = v110
					v225 = int32(m.ExcTag)
					v226 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v35
					v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
					mBase = m.M
					v232 = m.ExcPending
					if v232 != 0 {
					} else {
						{
							m.ExcTag = uint32(v225)
							m.ExcVals[0] = uint64(v226)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v123 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
					v124 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 4)))
					v126 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 8)))
					v128 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 48, 8)))
					v131 = F__ZN18Json_writer_object3addEPKcd(m, v120, int32(8435289), base.F64_add(v123, base.F64_mul(base.F64_mul(v124, v126), v128)))
					mBase = m.M
					v132 = m.ExcPending
					if v132 != 0 {
						v219 = v110
						v225 = int32(m.ExcTag)
						v226 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v35
						v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
						mBase = m.M
						v232 = m.ExcPending
						if v232 != 0 {
						} else {
							{
								m.ExcTag = uint32(v225)
								m.ExcVals[0] = uint64(v226)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v134 = F__ZN18Json_writer_object3addEPKcd(m, v131, int32(8435522), v37)
						mBase = m.M
						v135 = m.ExcPending
						if v135 != 0 {
							v219 = v110
							v225 = int32(m.ExcTag)
							v226 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v35
							v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
							mBase = m.M
							v232 = m.ExcPending
							if v232 != 0 {
							} else {
								{
									m.ExcTag = uint32(v225)
									m.ExcVals[0] = uint64(v226)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v137 = F__ZN18Json_writer_object3addEPKcd(m, v134, int32(8435620), v56)
							mBase = m.M
							v138 = m.ExcPending
							if v138 != 0 {
								v219 = v110
								v225 = int32(m.ExcTag)
								v226 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v35
								v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
								mBase = m.M
								v232 = m.ExcPending
								if v232 != 0 {
								} else {
									{
										m.ExcTag = uint32(v225)
										m.ExcVals[0] = uint64(v226)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v140 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
								v141 = F__ZN18Json_writer_object3addEPKcd(m, v137, int32(8408013), v140)
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									v219 = v110
									v225 = int32(m.ExcTag)
									v226 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v35
									v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
									mBase = m.M
									v232 = m.ExcPending
									if v232 != 0 {
									} else {
										{
											m.ExcTag = uint32(v225)
											m.ExcVals[0] = uint64(v226)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v144 = F__ZN18Json_writer_object3addEPKcd(m, v141, int32(8458281), v38)
									mBase = m.M
									v145 = m.ExcPending
									if v145 != 0 {
										v219 = v110
										v225 = int32(m.ExcTag)
										v226 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v35
										v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
										mBase = m.M
										v232 = m.ExcPending
										if v232 != 0 {
										} else {
											{
												m.ExcTag = uint32(v225)
												m.ExcVals[0] = uint64(v226)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v147 = F__ZN18Json_writer_object3addEPKcd(m, v144, int32(8458224), v52)
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
											v219 = v110
											v225 = int32(m.ExcTag)
											v226 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v35
											v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
											mBase = m.M
											v232 = m.ExcPending
											if v232 != 0 {
											} else {
												{
													m.ExcTag = uint32(v225)
													m.ExcVals[0] = uint64(v226)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v150 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
											v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 8)))
											v152 = base.F64_convert_i64_s(v151)
											if base.F64_lt(v150, v152) != 0 {
												v154 = v150
											} else {
												v154 = v152
											}
											v155 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
											v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 8)))
											v157 = base.F64_convert_i64_s(v156)
											if base.F64_lt(v155, v157) != 0 {
												v159 = v155
											} else {
												v159 = v157
											}
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 4)))
											v162 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 8)))
											v164 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 48, 8)))
											v166 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
											v167 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8)))
											v169 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 48, 8)))
											v172 = F__ZN18Json_writer_object3addEPKcd(m, v147, int32(8435479), base.F64_add(base.F64_mul(base.F64_mul(base.F64_add(v154, v159), v162), v164), base.F64_add(base.F64_add(v166, v167), v169)))
											mBase = m.M
											v173 = m.ExcPending
											if v173 != 0 {
												v219 = v110
												v225 = int32(m.ExcTag)
												v226 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v35
												v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
												mBase = m.M
												v232 = m.ExcPending
												if v232 != 0 {
												} else {
													{
														m.ExcTag = uint32(v225)
														m.ExcVals[0] = uint64(v226)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												if base.F64_gt(v69, v66) != 0 {
													v176 = v66
												} else {
													v176 = v69
												}
												if base.F64_gt(v76, v73) != 0 {
													v178 = v73
												} else {
													v178 = v76
												}
												v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 4)))
												v181 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 8)))
												v183 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 48, 8)))
												v186 = F__ZN18Json_writer_object3addEPKcd(m, v172, int32(8435455), base.F64_add(base.F64_mul(base.F64_mul(base.F64_add(v176, v178), v181), v183), v64))
												mBase = m.M
												v187 = m.ExcPending
												if v187 != 0 {
													v219 = v110
													v225 = int32(m.ExcTag)
													v226 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v35
													v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
													mBase = m.M
													v232 = m.ExcPending
													if v232 != 0 {
													} else {
														{
															m.ExcTag = uint32(v225)
															m.ExcVals[0] = uint64(v226)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v189 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8)))
													v190 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
													v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 4)))
													v192 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8)))
													v194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 48, 8)))
													v197 = F__ZN18Json_writer_object3addEPKcd(m, v186, int32(8435430), base.F64_add(v189, base.F64_mul(base.F64_mul(v190, v192), v194)))
													mBase = m.M
													v198 = m.ExcPending
													if v198 != 0 {
														v219 = v110
														v225 = int32(m.ExcTag)
														v226 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v35
														v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
														mBase = m.M
														v232 = m.ExcPending
														if v232 != 0 {
														} else {
															{
																m.ExcTag = uint32(v225)
																m.ExcVals[0] = uint64(v226)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 4)))
														v201 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 8)))
														v203 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 48, 8)))
														v206 = F__ZN18Json_writer_object3addEPKcd(m, v197, int32(8435402), base.F64_add(v60, base.F64_mul(base.F64_mul(v73, v201), v203)))
														mBase = m.M
														v207 = m.ExcPending
														if v207 != 0 {
															v219 = v110
															v225 = int32(m.ExcTag)
															v226 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v35
															v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
															mBase = m.M
															v232 = m.ExcPending
															if v232 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v225)
																	m.ExcVals[0] = uint64(v226)
																	m.ExcPending = 1
																}
															}
															return int32(0)
														} else {
															v209 = F__ZN18Json_writer_object3addEPKcd(m, v206, int32(8435881), v99)
															mBase = m.M
															v210 = m.ExcPending
															if v210 != 0 {
																v219 = v110
																v225 = int32(m.ExcTag)
																v226 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v35
																v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
																mBase = m.M
																v232 = m.ExcPending
																if v232 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v225)
																		m.ExcVals[0] = uint64(v226)
																		m.ExcPending = 1
																	}
																}
																return int32(0)
															} else {
																v212 = F__ZN18Json_writer_object3addEPKcd(m, v209, int32(8435510), v87)
																mBase = m.M
																v213 = m.ExcPending
																if v213 != 0 {
																	v219 = v110
																	v225 = int32(m.ExcTag)
																	v226 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v35
																	v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
																	mBase = m.M
																	v232 = m.ExcPending
																	if v232 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v225)
																			m.ExcVals[0] = uint64(v226)
																			m.ExcPending = 1
																		}
																	}
																	return int32(0)
																} else {
																	v217 = F__ZN18Json_writer_object3addEPKcb(m, v212, int32(8675927), v104&int32(1))
																	mBase = m.M
																	v218 = m.ExcPending
																	if v218 != 0 {
																		v219 = v110
																		v225 = int32(m.ExcTag)
																		v226 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v35
																		v229 = F__ZN18Json_writer_objectD2Ev(m, v219)
																		mBase = m.M
																		v232 = m.ExcPending
																		if v232 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v225)
																				m.ExcVals[0] = uint64(v226)
																				m.ExcPending = 1
																			}
																		}
																		return int32(0)
																	} else {
																		v234 = F__ZN18Json_writer_objectD2Ev(m, v110)
																		mBase = m.M
																		v235 = m.ExcPending
																		if v235 != 0 {
																			return int32(0)
																		} else {
																			if v104&int32(1) != 0 {
																				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8))) = v60
																				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v73
																				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 48, 8))) = v63
																				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8))) = v58
																				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v66
																				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v52
																				v251 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
																				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = base.F64_add(v37, v251)
																				v254 = l0
																			} else {
																				v254 = int32(0)
																			}
																			m.G0 = v35 + int32(16)
																			return v254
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
func F__ZN28Select_fetch_protocol_binary13begin_datasetEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	v9 = int32(28)
	v10 = l0 + v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 8))) = int64(560)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v7 + v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v7 + int32(24)
	v23 = F_my_multi_malloc(m, int32(48), v7)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return
	} else {
		if v23 != 0 {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 552, 4))) = v26
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 560, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v26
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 560, 4))) = v31 + int32(12)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v31
			v38 = v35 + int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v38
			v40 = int32(0)
			F_init_alloc_root(m, v40, v38, int32(8192), v40, v40)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = int32(12)
				m.G0 = v7 + int32(32)
				return
			}
		} else {
			m.G0 = v7 + int32(32)
			return
		}
	}
}
func F__ZN28subselect_rowid_merge_engine22cmp_keys_by_cur_rownumEPvPKvS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int64
	_ = v17
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v8 = int32(3)
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+v7<<(uint(v8)%32))), 0, 8)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v13<<(uint(v8)%32))), 0, 8)))
	return base.B2i32(base.Ui64(v17) < base.Ui64(v11)) - base.B2i32(base.Ui64(v11) < base.Ui64(v17))
}
func F__ZN28subselect_rowid_merge_engineD0Ev(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = F__ZN28subselect_rowid_merge_engineD2Ev(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F__ZN29Frame_rows_current_row_bottom8next_rowEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v2 + int64(1)
	return
}
func F__ZN29my_var_sp_assoc_array_element3setEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(128)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v7 + int32(42)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 8))) = int64(343597383680)
	v23 = int32(18761152)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18761152, 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 764, 4)))
	m.T0[v32].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v7+int32(12), v23, l1, l0+int32(16), l0+int32(32), v7+int32(20))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		v49 = int32(m.ExcTag)
		v50 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
		if v53 == int32(1) {
			v56 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v56)
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
			F_my_free(m, v58)
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v49)
					m.ExcVals[0] = uint64(v50)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v49)
				m.ExcVals[0] = uint64(v50)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		if v36 == int32(0) {
			v73 = int32(1)
			v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
			if v74 == int32(1) {
				v77 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v77)
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
				F_my_free(m, v79)
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v87 = m.ExcPending
					if v87 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v7 + int32(128)
					return v73
				}
			} else {
				m.G0 = v7 + int32(128)
				return v73
			}
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
			v40 = F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext(m, l0, v39)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				v49 = int32(m.ExcTag)
				v50 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
				if v53 == int32(1) {
					v56 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v56)
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
					F_my_free(m, v58)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v49)
							m.ExcVals[0] = uint64(v50)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v49)
						m.ExcVals[0] = uint64(v50)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v47 = F__ZN11sp_rcontext30set_variable_composite_by_nameEP3THDjRK25st_mysql_const_lex_stringPP4Item(m, v40, l1, v42, v7+int32(12), v7+int32(124))
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					v49 = int32(m.ExcTag)
					v50 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
					if v53 == int32(1) {
						v56 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v56)
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
						F_my_free(m, v58)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v49)
								m.ExcVals[0] = uint64(v50)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v49)
							m.ExcVals[0] = uint64(v50)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v73 = base.B2i32(v47 != int32(0))
					v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))))
					if v74 == int32(1) {
						v77 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v77)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
						F_my_free(m, v79)
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v7 + int32(128)
							return v73
						}
					} else {
						m.G0 = v7 + int32(128)
						return v73
					}
				}
			}
		}
	}
}
func F__ZN2ib6loggerlsItEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v4 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, l0, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return l0
	}
}

package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Item_date_literal5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	v10 = F__ZN6String6appendEPKcm(m, l1, int32(8909438), int32(5))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		v13 = l0 + int32(84)
		v14 = int32(0)
		v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))))
		v17 = int32(45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 1))) = uint8(v17)
		v19 = int32(100)
		v20 = base.I32_div_u_s(v16, v19)
		v23 = int32(1)
		v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20&int32(255)<<(uint(v23)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v25)
		v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v16-v20*v19)&int32(65535)<<(uint(v23)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2, 2))) = uint16(v34)
		v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 7, 1))) = uint8(v17)
		v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36<<(uint(v23)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 5, 2))) = uint16(v41)
		v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 10, 1))) = uint8(v14)
		v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43<<(uint(v23)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 2))) = uint16(v48)
		v51 = F__ZN6String6appendEPKcm(m, l1, v6, int32(10))
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return
		} else {
			v53 = int32(39)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 31, 1))) = uint8(v53)
			v58 = F__ZN6String6appendEPKcm(m, l1, v6+int32(31), int32(1))
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return
			} else {
				m.G0 = v6 + int32(32)
				return
			}
		}
	}
}
func F__ZN17Item_fixed_hybrid10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v6 = v4 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v6)
	return int32(0)
}
func F__ZN17Item_fixed_hybrid7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v2 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v2)
	v4 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v4)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v6 != 0 {
		v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v7
	} else {
	}
	v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v11 = v9 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v11)
	return
}
func F__ZN17Item_func_between11get_mm_treeEP15RANGE_OPT_PARAMPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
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
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v149 int32
	_ = v149
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 284, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v149
L2:
	;
	return int32(0)
L3:
	;
	if v16 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v20 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 396, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L2
	} else {
		goto L8
	}
L7:
	;
	v149 = v20
	goto L1
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 112, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, v26)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	if v30 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 396, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, v35)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L2
	} else {
		goto L13
	}
L11:
	;
	v44 = v4
	goto L12
L12:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v45) < base.Ui32(int32(2)) {
		v133 = v4
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v41 = F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m, l0, l1, v38, int32(0))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L2
	} else {
		goto L14
	}
L14:
	;
	v44 = v41
	goto L12
L15:
	;
	v138 = F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v44, v133)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L2
	} else {
		goto L44
	}
L16:
	;
	v53 = int32(4)
	v54 = v4
	v58 = int32(1)
	goto L17
L17:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v53)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 396, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, v61)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L2
	} else {
		goto L21
	}
L18:
	;
	v133 = v121
	goto L15
L19:
	;
	v126 = v58 + int32(1)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v126) < base.Ui32(v127) {
		v53 = v53 + int32(4)
		v54 = v121
		v58 = v126
		goto L17
	} else {
		goto L43
	}
L20:
	;
	v118 = F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v54, v105)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L2
	} else {
		goto L42
	}
L21:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 112, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v64)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	if v68 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v53)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 396, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v74)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L2
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v114 == int32(0) {
		v121 = v54
		goto L19
	} else {
		goto L41
	}
L26:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 92, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v77)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L2
	} else {
		goto L27
	}
L27:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 116, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32) int32)(m, v81)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L2
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v85
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 92, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32) int32)(m, v91)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L2
	} else {
		goto L29
	}
L29:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 116, 4)))
	v98 = m.T0[v97].(func(*base.Module, int32) int32)(m, v94)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L2
	} else {
		goto L30
	}
L30:
	;
	v100 = F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler(m, v12+int32(12), v98)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L2
	} else {
		goto L31
	}
L31:
	;
	if v100 != 0 {
		v121 = v54
		goto L19
	} else {
		goto L32
	}
L32:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v102 != v103 {
		v121 = v54
		goto L19
	} else {
		goto L33
	}
L33:
	;
	v105 = F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m, l0, l1, v77, v58)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L2
	} else {
		goto L34
	}
L34:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v107 != int32(1) {
		goto L20
	} else {
		goto L35
	}
L35:
	;
	if v54 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v110 = F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v54, v105)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L2
	} else {
		goto L39
	}
L37:
	;
	v112 = v105
	goto L38
L38:
	;
	if v112 != 0 {
		v121 = v112
		goto L19
	} else {
		goto L40
	}
L39:
	;
	v112 = v110
	goto L38
L40:
	;
	v133 = int32(0)
	goto L15
L41:
	;
	v133 = int32(0)
	goto L15
L42:
	;
	v121 = v118
	goto L19
L43:
	;
	goto L18
L44:
	;
	v149 = v138
	goto L1
}
func F__ZN17Item_func_ceiling10decimal_opEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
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
	var v18 int32
	_ = v18
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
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
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v235 int32
	_ = v235
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v444 int32
	_ = v444
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v491 int32
	_ = v491
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v512 int32
	_ = v512
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v547 int32
	_ = v547
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v573 int32
	_ = v573
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v615 int32
	_ = v615
	var v631 int32
	_ = v631
	var v648 int32
	_ = v648
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v662 int32
	_ = v662
	v5 = m.G0
	v7 = v5 + int32(-64)
	m.G0 = v7
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = F__ZN4VDecC2EP4Item(m, v5+int32(-60), v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v7 - int32(-64)
	return v662
L2:
	;
	v662 = int32(0)
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v18 = int32(0)
	goto L10
L6:
	;
	goto L7
L7:
	;
	v658 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v658)
	goto L2
L8:
	;
	if v648&int32(30) != 0 {
		goto L148
	} else {
		goto L149
	}
L10:
	;
	v37 = int32(0)
	v41 = base.I32_div_u_s(v37, int32(9))
	v42 = v37 - v41
	goto L11
L11:
	;
	v45 = int32(0)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v45 < v46 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v49 = int32(8)
	goto L14
L13:
	;
	v49 = v45
	goto L14
L14:
	;
	v52 = base.I32_div_s(v49+v46, int32(9))
	v54 = int32(0)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v54 < v55 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v58 = int32(8)
	goto L17
L16:
	;
	v58 = v54
	goto L17
L17:
	;
	v61 = base.I32_div_s(v58+v55, int32(9))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	switch int32(3) {
	case 0:
		goto L19
	default:
		v73 = int32(5)
		goto L18
	case 3:
		goto L21
	case 4:
		goto L20
	}
L18:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v75 = v42 + v52
	if v62 < v75 {
		goto L28
	} else {
		goto L29
	}
L19:
	;
	v73 = int32(10)
	goto L18
L20:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))))
	if v70 != 0 {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))))
	if v66 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v67 = int32(10)
	goto L24
L23:
	;
	v67 = int32(0)
	goto L24
L24:
	;
	v73 = v67
	goto L18
L25:
	;
	v71 = int32(0)
	goto L27
L26:
	;
	v71 = int32(10)
	goto L27
L27:
	;
	v73 = v71
	goto L18
L28:
	;
	v78 = v62 - v52
	v81 = v78 * int32(9)
	v82 = v78
	v83 = int32(1)
	goto L30
L29:
	;
	v81 = v18
	v82 = v42
	v83 = v18
	goto L30
L30:
	;
	if v81+v46 < int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v87 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v87
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v87)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	v648 = v87
	goto L8
L32:
	;
	goto L33
L33:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	if v17 != l1 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if v82 < v61 {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	v162 = v74
	v163 = v94
	goto L36
L36:
	;
	if v61 < v82 {
		goto L52
	} else {
		goto L53
	}
L37:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v150)
	if v52 < v62 {
		goto L47
	} else {
		goto L48
	}
L38:
	;
	v97 = v61
	goto L40
L39:
	;
	v97 = v82
	goto L40
L40:
	;
	v100 = (v52 + v97) << (uint(int32(2)) % 32)
	if v100 <= int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v140 = v74
	v141 = v74
	goto L37
L42:
	;
	goto L43
L43:
	;
	v103 = int32(2)
	v116 = v52<<(uint(v103)%32) + v97<<(uint(v103)%32) + v74 - int32(4)
	v117 = v94 + v100
	goto L44
L44:
	;
	v127 = int32(4)
	v128 = v117 - v127
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v129
	if base.Ui32(v94) < base.Ui32(v128) {
		v116 = v116 - v127
		v117 = v128
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v140 = v134
	v141 = v134
	goto L37
L46:
	;
	goto L45
L47:
	;
	v153 = v52
	goto L49
L48:
	;
	v153 = v62
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v153 * int32(9)
	v162 = v140
	v163 = v141
	goto L36
L50:
	;
	v648 = v631
	goto L8
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v604
	v631 = v615
	goto L50
L52:
	;
	if v62 < v75 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v189 <= v81 {
		v604 = v81
		v615 = v83
		goto L51
	} else {
		goto L59
	}
L55:
	;
	v174 = v62
	goto L57
L56:
	;
	v174 = v75
	goto L57
L57:
	;
	v178 = (v174 - (v52 + v61)) << (uint(int32(2)) % 32)
	if v178 == int32(0) {
		v604 = v81
		v615 = v83
		goto L51
	} else {
		goto L58
	}
L58:
	;
	v181 = int32(2)
	base.MemoryFill(m, v162+v52<<(uint(v181)%32)+v61<<(uint(v181)%32), int32(0), v178)
	v604 = v81
	v615 = v83
	goto L51
L59:
	;
	v191 = v82 + v52
	v195 = v191<<(uint(int32(2))%32) - int32(4)
	v196 = v162 + v195
	v198 = v82 * int32(9)
	if v198 == v81 {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	if v361 <= int32(999999999) {
		goto L91
	} else {
		goto L92
	}
L61:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = v351 + int32(1)
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	v360 = v196
	v361 = v355
	goto L60
L62:
	;
	if int32(0) < v191 {
		goto L61
	} else {
		goto L89
	}
L63:
	;
	v200 = v195 + v163
	switch v73 {
	case 0:
		goto L70
	default:
		goto L68
	case 5:
		goto L69
	}
L64:
	;
	goto L65
L65:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	v281 = int32(2)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198<<(uint(v281)%32)+(v81^int32(-1))<<(uint(v281)%32)+int32(16035024))), 0, 4)))
	v291 = base.I32_div_s(v280, v290)
	v292 = int32(10)
	v293 = base.I32_div_s(v291, v292)
	v296 = v291 - v293*v292
	if v73 < v296 {
		goto L83
	} else {
		goto L84
	}
L66:
	;
	v273 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = v273
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v273)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	v648 = v273
	goto L8
L67:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	v360 = v196
	v361 = v272
	goto L60
L68:
	;
	if v191 == int32(0) {
		goto L66
	} else {
		goto L81
	}
L69:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4)))
	if int32(599999999) < v226 {
		goto L62
	} else {
		goto L76
	}
L70:
	;
	v201 = v61 - v82
	if v201 <= int32(0) {
		goto L68
	} else {
		goto L71
	}
L71:
	;
	v213 = v200 + v201<<(uint(int32(2))%32)
	goto L72
L72:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	if v222 != 0 {
		goto L62
	} else {
		goto L74
	}
L73:
	;
	goto L68
L74:
	;
	v224 = v213 - int32(4)
	if base.Ui32(v200) < base.Ui32(v224) {
		v213 = v224
		goto L72
	} else {
		goto L75
	}
L75:
	;
	goto L73
L76:
	;
	if v226 < int32(500000000) {
		goto L68
	} else {
		goto L77
	}
L77:
	;
	goto L78
L78:
	;
	if v191 <= int32(0) {
		goto L68
	} else {
		goto L79
	}
L79:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
	if v235&int32(1) == int32(0) {
		goto L67
	} else {
		goto L80
	}
L80:
	;
	goto L61
L81:
	;
	goto L67
L82:
	;
	v312 = (v310 - v296) * v290
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4))) = v312
	v360 = v196
	v361 = v312
	goto L60
L83:
	;
	v310 = v291 + int32(10)
	goto L82
L84:
	;
	if v73 != int32(5) {
		v310 = v291
		goto L82
	} else {
		goto L85
	}
L85:
	;
	if v296 != int32(5) {
		v310 = v291
		goto L82
	} else {
		goto L86
	}
L86:
	;
	goto L87
L87:
	;
	if v293&int32(1) == int32(0) {
		v310 = v291
		goto L82
	} else {
		goto L88
	}
L88:
	;
	goto L83
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4))) = int32(1000000000)
	v334 = v196 + int32(4)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	v360 = v334
	v361 = v335
	goto L60
L90:
	;
	if v61 <= v541 {
		goto L132
	} else {
		goto L133
	}
L91:
	;
	v373 = int32(2)
	v379 = int32(8)
	v385 = int32(-5) - v360
	v389 = v360
	v390 = v360 + v191<<(uint(v373)%32) - v52<<(uint(v373)%32) + v379
	v391 = v360 + v379
	goto L94
L92:
	;
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4))) = v361 - int32(1000000000)
	v444 = v360 - int32(4)
	goto L107
L94:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
	if v400 != 0 {
		v536 = v81
		v538 = v389
		v541 = v82
		v542 = v52
		v547 = v83
		goto L90
	} else {
		goto L96
	}
L95:
	;
	v411 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v411)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
	if v411 < v81 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	v401 = int32(4)
	v402 = v385 + v401
	v404 = v391 - v401
	v406 = v390 - v401
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v389 != v407 {
		v385 = v402
		v389 = v389 - v401
		v390 = v406
		v391 = v404
		goto L94
	} else {
		goto L97
	}
L97:
	;
	goto L95
L98:
	;
	v419 = v81
	goto L100
L99:
	;
	v419 = v411
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v419
	if v82 < int32(0) {
		v631 = v411
		goto L50
	} else {
		goto L101
	}
L101:
	;
	if base.Ui32(v404) < base.Ui32(v406) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v424 = v406
	goto L104
L103:
	;
	v424 = v404
	goto L104
L104:
	;
	v429 = (v424+v402)&int32(-4) + int32(4)
	if v429 == int32(0) {
		v631 = v411
		goto L50
	} else {
		goto L105
	}
L105:
	;
	v432 = int32(0)
	base.MemoryFill(m, v407, v432, v429)
	v648 = v432
	goto L8
L106:
	;
	v472 = v82 - int32(1)
	v473 = base.B2i32(v191 < v62)
	if v191 < v62 {
		goto L114
	} else {
		goto L115
	}
L107:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v444) < base.Ui32(v455) {
		goto L106
	} else {
		goto L109
	}
L108:
	;
	v536 = v81
	v538 = v466 + int32(4)
	v541 = v82
	v542 = v52
	v547 = v83
	goto L90
L109:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	v461 = base.B2i32(v459 < int32(999999999))
	if v459 < int32(999999999) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v462 = int32(1)
	goto L112
L111:
	;
	v462 = int32(-999999999)
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4))) = v462 + v459
	v466 = v444 - int32(4)
	if v461 == int32(0) {
		v444 = v466
		goto L107
	} else {
		goto L113
	}
L113:
	;
	goto L108
L114:
	;
	v474 = v82
	goto L116
L115:
	;
	v474 = v472
	goto L116
L116:
	;
	v475 = int32(0)
	if v475 < v474 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v478 = v474
	goto L119
L118:
	;
	v478 = v475
	goto L119
L119:
	;
	v479 = v52 + v478
	v482 = v455 + v479<<(uint(int32(2))%32)
	if int32(0) < v479 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v491 = v482
	goto L123
L121:
	;
	v512 = v482
	goto L122
L122:
	;
	if v191 < v62 {
		goto L126
	} else {
		goto L127
	}
L123:
	;
	v503 = v491 - int32(4)
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4))) = v504
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v506) < base.Ui32(v503) {
		v491 = v503
		goto L123
	} else {
		goto L125
	}
L124:
	;
	v512 = v503
	goto L122
L125:
	;
	goto L124
L126:
	;
	v523 = v81
	goto L128
L127:
	;
	v523 = v472 * int32(9)
	goto L128
L128:
	;
	if v191 < v62 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v525 = v83
	goto L131
L130:
	;
	v525 = int32(1)
	goto L131
L131:
	;
	v526 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4))) = v526
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v528 + v526
	v536 = v523
	v538 = v512
	v541 = v474
	v542 = v52 + v526
	v547 = v525
	goto L90
L132:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v585 = base.I32_rem_s(v583, int32(9))
	if v585 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L133:
	;
	if v536|v542 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v553 = v541 + v542
	goto L136
L135:
	;
	v553 = int32(1)
	goto L136
L136:
	;
	if v62 <= v553 {
		goto L132
	} else {
		goto L137
	}
L137:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v556 = int32(2)
	v557 = v553 << (uint(v556) % 32)
	v558 = v555 + v557
	v560 = v558 + int32(4)
	v563 = v62<<(uint(v556)%32) + v555
	if base.Ui32(v563) < base.Ui32(v560) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v565 = v560
	goto L140
L139:
	;
	v565 = v563
	goto L140
L140:
	;
	v573 = (v565+(v555^int32(-1))-v557)&int32(-4) + int32(4)
	if v573 == int32(0) {
		goto L132
	} else {
		goto L141
	}
L141:
	;
	base.MemoryFill(m, v558, int32(0), v573)
	goto L132
L142:
	;
	v598 = int32(0)
	if v598 < v536 {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 0, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585<<(uint(int32(2))%32)+int32(16035024))), 0, 4)))
	if v588 < v593 {
		goto L142
	} else {
		goto L144
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v583 + int32(1)
	goto L142
L145:
	;
	v601 = v536
	goto L147
L146:
	;
	v601 = v598
	goto L147
L147:
	;
	v604 = v601
	v615 = v547
	goto L51
L148:
	;
	v653 = F__Z25decimal_operation_resultsiPKcS0_(m, v648, int32(8951523), int32(8762854))
	mBase = m.M
	v654 = m.ExcPending
	if v654 != 0 {
		goto L3
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	v656 = base.B2i32(int32(1) < v648)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v656)
	if int32(1) < v648 {
		goto L2
	} else {
		goto L152
	}
L151:
	;
	goto L150
L152:
	;
	v662 = l1
	goto L1
}
func F__ZN17Item_func_charsetC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v11 int64
	_ = v11
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v4 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v5 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 96, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 112, 1))) = uint8(v5)
	v11 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 104, 8))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 120, 8))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 84, 4))) = v4 + int32(88)
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 68, 2))))
	v23 = v21 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 68, 2))) = uint16(v23)
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	v26 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 2))) = uint16(v26)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 70, 2))) = uint16(v25)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(16584988)
	return v4
}
func F__ZN17Item_func_collectD2Ev(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16615676)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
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
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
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
						return int32(0)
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
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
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
					return int32(0)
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
func F__ZN17Item_func_encrypt7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v27 int32
	_ = v27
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
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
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
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v213 int64
	_ = v213
	var v218 int64
	_ = v218
	var v223 int64
	_ = v223
	var v226 int64
	_ = v226
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v241 int32
	_ = v241
	var v244 int64
	_ = v244
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v636 int32
	_ = v636
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v663 int32
	_ = v663
	var v668 int32
	_ = v668
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v693 int32
	_ = v693
	var v698 int32
	_ = v698
	var v703 int32
	_ = v703
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v750 int32
	_ = v750
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v802 int32
	_ = v802
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v843 int32
	_ = v843
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v887 int32
	_ = v887
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v916 int32
	_ = v916
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32) int32)(m, v15, l1)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v24)
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v12 + int32(16)
	return v916
L4:
	;
	v916 = int32(0)
	goto L3
L5:
	;
	goto L6
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v27 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 880, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v34 == int32(1) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v916 = v32
	goto L3
L11:
	;
	v119 = v18 + int32(4)
	v121 = F___pthread_mutex_lock(m, int32(27404212))
	mBase = m.M
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v123 != 0 {
		goto L44
	} else {
		goto L45
	}
L12:
	;
	v37 = m.G1
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(372))), 0, 4)))
	goto L15
L13:
	;
	goto L14
L14:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 148, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32, int32) int32)(m, v74, l0+int32(128))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L1
	} else {
		goto L28
	}
L15:
	;
	v41 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))) = uint8(v41)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 7416, 4)))
	v45 = v43 & int32(63)
	if base.Ui32(int32(11)) < base.Ui32(v45) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v51 = int32(53)
	goto L18
L17:
	;
	v51 = int32(46)
	goto L18
L18:
	;
	if base.Ui32(int32(37)) < base.Ui32(v45) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v54 = int32(59)
	goto L21
L20:
	;
	v54 = v51
	goto L21
L21:
	;
	v55 = v45 + v54
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 13, 1))) = uint8(v55)
	v60 = int32(base.Ui32(v43)>>(uint(int32(5))%32)) & int32(63)
	if base.Ui32(int32(11)) < base.Ui32(v60) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v66 = int32(53)
	goto L24
L23:
	;
	v66 = int32(46)
	goto L24
L24:
	;
	if base.Ui32(int32(37)) < base.Ui32(v60) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v69 = int32(59)
	goto L27
L26:
	;
	v69 = v66
	goto L27
L27:
	;
	v70 = v60 + v69
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 1))) = uint8(v70)
	v117 = v12 + int32(13)
	goto L11
L28:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 74, 1))))
	if v83 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v97 = v79 + int32(4)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if v99 != 0 {
		goto L36
	} else {
		goto L37
	}
L30:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	v88 = base.B2i32(base.Ui32(v86) < base.Ui32(int32(2)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v88)
	if v88 == int32(0) {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v93 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v93)
	v916 = int32(0)
	goto L3
L33:
	;
	v916 = int32(0)
	goto L3
L34:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v117 = v112
	goto L11
L35:
	;
	v109 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v107)), 0, 1))) = uint8(v109)
	goto L34
L36:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
	if base.Ui32(v98) < base.Ui32(v100) {
		v107 = v99
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v104 = F__ZN13Binary_string11realloc_rawEm(m, v97, v98+int32(1))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L1
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	if v104 != 0 {
		goto L34
	} else {
		goto L41
	}
L41:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v107 = v106
	goto L35
L42:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	if v137 != int32(36) {
		goto L51
	} else {
		goto L52
	}
L43:
	;
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v131)), 0, 1))) = uint8(v133)
	goto L42
L44:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if base.Ui32(v122) < base.Ui32(v124) {
		v131 = v123
		goto L43
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v128 = F__ZN13Binary_string11realloc_rawEm(m, v119, v122+int32(1))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L1
	} else {
		goto L48
	}
L47:
	;
	goto L46
L48:
	;
	if v128 != 0 {
		goto L42
	} else {
		goto L49
	}
L49:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v131 = v130
	goto L43
L50:
	;
	if v887 == int32(0) {
		goto L220
	} else {
		goto L221
	}
L51:
	;
	v817 = m.G0
	v819 = v817 - int32(32)
	m.G0 = v819
	v821 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	v823 = F__crypt_extended_r_uut(m, v136, v117, int32(27464096))
	mBase = m.M
	v828 = base.B2i32(v821 == int32(95))
	if v821 == int32(95) {
		goto L200
	} else {
		goto L201
	}
L52:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 1, 1))))
	if v140 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 2, 1))))
	if v143 == int32(0) {
		goto L51
	} else {
		goto L54
	}
L54:
	;
	if v140 != int32(49) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	switch v140 - int32(50) {
	case 0:
		goto L75
	default:
		goto L51
	case 3:
		goto L74
	case 4:
		goto L73
	}
L56:
	;
	if v143 != int32(36) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v150 = m.G0
	v152 = v150 + int32(-64)
	m.G0 = v152
	v154 = int32(8863894)
	v156 = F_md5crypt(m, v136, v117, int32(27464096))
	mBase = m.M
	v159 = F_md5crypt(m, int32(16510848), int32(16510866), v152)
	mBase = m.M
	if v156 == int32(0) {
		v194 = v154
		goto L58
	} else {
		goto L59
	}
L58:
	;
	m.G0 = v152 - int32(-64)
	v887 = v194
	goto L50
L59:
	;
	if v152 != v159 {
		v194 = v154
		goto L58
	} else {
		goto L60
	}
L60:
	;
	goto L63
L61:
	;
	if v190 != 0 {
		goto L70
	} else {
		goto L71
	}
L62:
	;
	goto L61
L63:
	;
	v171 = v152
	v172 = int32(16510880)
	v173 = int32(35)
	goto L64
L64:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
	if v177 == v178 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v190 = v177 - v178
	goto L62
L66:
	;
	v180 = int32(1)
	v185 = v173 - v180
	if v185 != 0 {
		v171 = v171 + v180
		v172 = v172 + v180
		v173 = v185
		goto L64
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	goto L65
L69:
	;
	v190 = int32(0)
	goto L62
L70:
	;
	v193 = int32(8863894)
	goto L72
L71:
	;
	v193 = v156
	goto L72
L72:
	;
	v194 = v193
	goto L58
L73:
	;
	if v143 != int32(36) {
		goto L51
	} else {
		goto L180
	}
L74:
	;
	if v143 != int32(36) {
		goto L51
	} else {
		goto L162
	}
L75:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 3, 1))))
	if v200 != int32(36) {
		goto L51
	} else {
		goto L76
	}
L76:
	;
	v203 = m.G0
	v205 = v203 - int32(416)
	m.G0 = v205
	v209 = F_BF_crypt(m, v136, v117, int32(27464096), int32(16))
	mBase = m.M
	v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8424824, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(342))), 0, 8))) = v213
	v218 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8424818, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(336))), 0, 8))) = v218
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8424810, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(328))), 0, 8))) = v223
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8424802, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 320, 8))) = v226
	if v209 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v228 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 322, 1))) = uint8(v228)
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(16510991))), 0, 1))))
	v241 = v232&int32(1)*int32(34) + int32(16511008)
	goto L79
L78:
	;
	v241 = int32(16511008)
	goto L79
L79:
	;
	v244 = int64(6148914691236517205)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(404))), 0, 8))) = v244
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(398))), 0, 8))) = v244
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(390))), 0, 8))) = v244
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(382))), 0, 8))) = v244
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(374))), 0, 8))) = v244
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(366))), 0, 8))) = v244
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(358))), 0, 8))) = v244
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 350, 8))) = v244
	v272 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 412, 1))) = uint8(v272)
	v278 = v205 + int32(350)
	v280 = F_BF_crypt(m, int32(8390685), v205+int32(320), v278, int32(1))
	mBase = m.M
	if v280 != v278 {
		v344 = v3
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v345 = int32(8811748)
	v349 = v205 + int32(160)
	v351 = int32(0)
	v364 = m.G0
	v366 = v364 - int32(16)
	v378 = v345
	v382 = v351
	v383 = v351
	v384 = v351
	goto L102
L81:
	;
	goto L84
L82:
	;
	if v309 != 0 {
		v344 = v3
		goto L80
	} else {
		goto L91
	}
L83:
	;
	goto L82
L84:
	;
	v290 = v280
	v291 = v205 + int32(320)
	v292 = int32(29)
	goto L85
L85:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 1))))
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))))
	if v296 == v297 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v309 = v296 - v297
	goto L83
L87:
	;
	v299 = int32(1)
	v304 = v292 - v299
	if v304 != 0 {
		v290 = v290 + v299
		v291 = v291 + v299
		v292 = v304
		goto L85
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	goto L86
L90:
	;
	v309 = int32(0)
	goto L83
L91:
	;
	goto L94
L92:
	;
	v344 = base.B2i32(v339 == int32(0))
	goto L80
L93:
	;
	goto L92
L94:
	;
	v320 = v280 + int32(29)
	v321 = v241
	v322 = int32(34)
	goto L95
L95:
	;
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))))
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))))
	if v326 == v327 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v339 = v326 - v327
	goto L93
L97:
	;
	v329 = int32(1)
	v334 = v322 - v329
	if v334 != 0 {
		v320 = v320 + v329
		v321 = v321 + v329
		v322 = v334
		goto L95
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	goto L96
L100:
	;
	v339 = int32(0)
	goto L93
L101:
	;
	v487 = int32(8811748)
	v491 = int32(0)
	v504 = m.G0
	v506 = v504 - int32(16)
	v518 = v487
	v522 = v491
	v523 = v491
	v524 = v491
	goto L118
L102:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 8))) = int64(0)
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4))) = v393
	v397 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4))) = v397
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	v401 = v393 << (uint(int32(8)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4))) = v401
	if v399 != 0 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	v472 = int32(65536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4))) = v471 ^ (v472-(v458&int32(65535)|int32(base.Ui32(v458)>>(uint(int32(16))%32))))&(v472&(v466<<(uint(int32(9))%32)))
	goto L101
L104:
	;
	v405 = v378 + int32(1)
	goto L106
L105:
	;
	v405 = v345
	goto L106
L106:
	;
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 1))))
	v407 = v401 | v406
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4))) = v407
	v409 = int32(8)
	v410 = v397 << (uint(v409) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4))) = v410
	v412 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 1))))
	v413 = v410 | v412
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4))) = v413
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 1))))
	v417 = v407 << (uint(v409) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4))) = v417
	if v415 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v421 = v405 + int32(1)
	goto L109
L108:
	;
	v421 = v345
	goto L109
L109:
	;
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 1))))
	v423 = v417 | v422
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4))) = v423
	v425 = int32(8)
	v426 = v413 << (uint(v425) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4))) = v426
	v428 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 1))))
	v429 = v426 | v428
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4))) = v429
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 1))))
	v433 = v423 << (uint(v425) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4))) = v433
	if v431 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v437 = v421 + int32(1)
	goto L112
L111:
	;
	v437 = v345
	goto L112
L112:
	;
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 1))))
	v439 = v433 | v438
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4))) = v439
	v442 = v429 << (uint(int32(8)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4))) = v442
	v444 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 1))))
	v445 = v442 | v444
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 4))) = v445
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 1))))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(240)+v382)), 0, 4))) = v449
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+int32(16511116))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349+v382)), 0, 4))) = v449 ^ v454
	v458 = v439 ^ v445 | v383
	if v447 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v461 = v437 + int32(1)
	goto L115
L114:
	;
	v461 = v345
	goto L115
L115:
	;
	v466 = (v444|(v412|v428))&int32(128) | v384
	v468 = v382 + int32(4)
	if v468 != int32(72) {
		v378 = v461
		v382 = v468
		v383 = v458
		v384 = v466
		goto L102
	} else {
		goto L116
	}
L116:
	;
	goto L103
L117:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 160, 4))) = v627 ^ int32(65536)
	v631 = int32(0)
	if v344 == v631 {
		v703 = v631
		goto L133
	} else {
		goto L134
	}
L118:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 8))) = int64(0)
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v533
	v537 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 12, 4))) = v537
	v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))))
	v541 = v533 << (uint(int32(8)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v541
	if v539 != 0 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v611 ^ (int32(65536)-(v598&int32(65535)|int32(base.Ui32(v598)>>(uint(int32(16))%32))))&(int32(131072)&(v606<<(uint(int32(9))%32)))
	goto L117
L120:
	;
	v545 = v518 + int32(1)
	goto L122
L121:
	;
	v545 = v487
	goto L122
L122:
	;
	v546 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 1))))
	v547 = v541 | v546
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v547
	v549 = int32(8)
	v550 = v537 << (uint(v549) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 12, 4))) = v550
	v552 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 1))))
	v553 = v550 | v552
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 12, 4))) = v553
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 1))))
	v557 = v547 << (uint(v549) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v557
	if v555 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v561 = v545 + int32(1)
	goto L125
L124:
	;
	v561 = v487
	goto L125
L125:
	;
	v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 1))))
	v563 = v557 | v562
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v563
	v565 = int32(8)
	v566 = v553 << (uint(v565) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 12, 4))) = v566
	v568 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 1))))
	v569 = v566 | v568
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 12, 4))) = v569
	v571 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 1))))
	v573 = v563 << (uint(v565) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v573
	if v571 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v577 = v561 + int32(1)
	goto L128
L127:
	;
	v577 = v487
	goto L128
L128:
	;
	v578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 1))))
	v579 = v573 | v578
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v579
	v582 = v569 << (uint(int32(8)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 12, 4))) = v582
	v584 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 1))))
	v585 = v582 | v584
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 12, 4))) = v585
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 1))))
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+int32(80)+v522)), 0, 4))) = v589
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522+int32(16511116))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v522)), 0, 4))) = v589 ^ v594
	v598 = v579 ^ v585 | v523
	if v587 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v601 = v577 + int32(1)
	goto L131
L130:
	;
	v601 = v487
	goto L131
L131:
	;
	v606 = (v584|(v552|v568))&int32(128) | v524
	v608 = v522 + int32(4)
	if v608 != int32(72) {
		v518 = v601
		v522 = v608
		v523 = v598
		v524 = v606
		goto L118
	} else {
		goto L132
	}
L132:
	;
	goto L119
L133:
	;
	m.G0 = v205 + int32(416)
	if v703 != 0 {
		goto L156
	} else {
		goto L157
	}
L134:
	;
	if v627 != int32(-610444868) {
		v703 = v631
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 148, 4)))
	if v636 != int32(859059456) {
		v703 = v631
		goto L133
	} else {
		goto L136
	}
L136:
	;
	goto L139
L137:
	;
	if v668 != 0 {
		v703 = v631
		goto L133
	} else {
		goto L146
	}
L138:
	;
	goto L137
L139:
	;
	v649 = v205 + int32(240)
	v650 = v205 + int32(80)
	v651 = int32(72)
	goto L140
L140:
	;
	v655 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 0, 1))))
	v656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 1))))
	if v655 == v656 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	v668 = v655 - v656
	goto L138
L142:
	;
	v658 = int32(1)
	v663 = v651 - v658
	if v663 != 0 {
		v649 = v649 + v658
		v650 = v650 + v658
		v651 = v663
		goto L140
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	goto L141
L145:
	;
	v668 = int32(0)
	goto L138
L146:
	;
	goto L149
L147:
	;
	v703 = base.B2i32(v698 == int32(0))
	goto L133
L148:
	;
	goto L147
L149:
	;
	v679 = v205 + int32(160)
	v680 = v205
	v681 = int32(72)
	goto L150
L150:
	;
	v685 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 1))))
	v686 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 1))))
	if v685 == v686 {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v698 = v685 - v686
	goto L148
L152:
	;
	v688 = int32(1)
	v693 = v681 - v688
	if v693 != 0 {
		v679 = v679 + v688
		v680 = v680 + v688
		v681 = v693
		goto L150
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	goto L151
L155:
	;
	v698 = int32(0)
	goto L148
L156:
	;
	v708 = v209
	goto L158
L157:
	;
	v708 = int32(8863894)
	goto L158
L158:
	;
	if v209 != 0 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v710 = v708
	goto L161
L160:
	;
	v710 = int32(8863894)
	goto L161
L161:
	;
	v887 = v710
	goto L50
L162:
	;
	v713 = m.G0
	v715 = v713 - int32(128)
	m.G0 = v715
	v717 = int32(8863894)
	v719 = F_sha256crypt(m, v136, v117, int32(27464096))
	mBase = m.M
	v720 = m.ExcPending
	if v720 != 0 {
		goto L1
	} else {
		goto L163
	}
L163:
	;
	v723 = F_sha256crypt(m, int32(16515504), int32(16515536), v715)
	mBase = m.M
	v724 = m.ExcPending
	if v724 != 0 {
		goto L1
	} else {
		goto L164
	}
L164:
	;
	if v719 == int32(0) {
		v759 = v717
		goto L165
	} else {
		goto L166
	}
L165:
	;
	m.G0 = v715 + int32(128)
	v887 = v759
	goto L50
L166:
	;
	if v715 != v723 {
		v759 = v717
		goto L165
	} else {
		goto L167
	}
L167:
	;
	goto L170
L168:
	;
	if v755 != 0 {
		goto L177
	} else {
		goto L178
	}
L169:
	;
	goto L168
L170:
	;
	v736 = v715
	v737 = int32(16515568)
	v738 = int32(73)
	goto L171
L171:
	;
	v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 1))))
	v743 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 1))))
	if v742 == v743 {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	v755 = v742 - v743
	goto L169
L173:
	;
	v745 = int32(1)
	v750 = v738 - v745
	if v750 != 0 {
		v736 = v736 + v745
		v737 = v737 + v745
		v738 = v750
		goto L171
	} else {
		goto L176
	}
L174:
	;
	goto L175
L175:
	;
	goto L172
L176:
	;
	v755 = int32(0)
	goto L169
L177:
	;
	v758 = int32(8863894)
	goto L179
L178:
	;
	v758 = v719
	goto L179
L179:
	;
	v759 = v758
	goto L165
L180:
	;
	v765 = m.G0
	v767 = v765 - int32(128)
	m.G0 = v767
	v769 = int32(8863894)
	v771 = F_sha512crypt(m, v136, v117, int32(27464096))
	mBase = m.M
	v772 = m.ExcPending
	if v772 != 0 {
		goto L1
	} else {
		goto L181
	}
L181:
	;
	v775 = F_sha512crypt(m, int32(16516016), int32(16516048), v767)
	mBase = m.M
	v776 = m.ExcPending
	if v776 != 0 {
		goto L1
	} else {
		goto L182
	}
L182:
	;
	if v771 == int32(0) {
		v811 = v769
		goto L183
	} else {
		goto L184
	}
L183:
	;
	m.G0 = v767 + int32(128)
	v887 = v811
	goto L50
L184:
	;
	if v767 != v775 {
		v811 = v769
		goto L183
	} else {
		goto L185
	}
L185:
	;
	goto L188
L186:
	;
	if v807 != 0 {
		goto L195
	} else {
		goto L196
	}
L187:
	;
	goto L186
L188:
	;
	v788 = v767
	v789 = int32(16516080)
	v790 = int32(116)
	goto L189
L189:
	;
	v794 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 0, 1))))
	v795 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 0, 1))))
	if v794 == v795 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	v807 = v794 - v795
	goto L187
L191:
	;
	v797 = int32(1)
	v802 = v790 - v797
	if v802 != 0 {
		v788 = v788 + v797
		v789 = v789 + v797
		v790 = v802
		goto L189
	} else {
		goto L194
	}
L192:
	;
	goto L193
L193:
	;
	goto L190
L194:
	;
	v807 = int32(0)
	goto L187
L195:
	;
	v810 = int32(8863894)
	goto L197
L196:
	;
	v810 = v771
	goto L197
L197:
	;
	v811 = v810
	goto L183
L198:
	;
	m.G0 = v819 + int32(32)
	v887 = v876
	goto L50
L199:
	;
	v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	if v872 == int32(42) {
		goto L217
	} else {
		goto L218
	}
L200:
	;
	v829 = int32(8407575)
	goto L202
L201:
	;
	v829 = int32(8418702)
	goto L202
L202:
	;
	v830 = F__crypt_extended_r_uut(m, int32(8440793), v829, v819)
	mBase = m.M
	if v830 == int32(0) {
		goto L199
	} else {
		goto L203
	}
L203:
	;
	if v821 == int32(95) {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v835 = int32(8722065)
	goto L206
L205:
	;
	v835 = int32(8799809)
	goto L206
L206:
	;
	v838 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 0, 1))))
	v839 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 0, 1))))
	if v839 == int32(0) {
		v862 = v838
		v863 = v839
		goto L208
	} else {
		goto L209
	}
L207:
	;
	if v823 == int32(0) {
		goto L199
	} else {
		goto L215
	}
L208:
	;
	goto L207
L209:
	;
	if v838 != v839 {
		v862 = v838
		v863 = v839
		goto L208
	} else {
		goto L210
	}
L210:
	;
	v843 = int32(1)
	v847 = v830 + v843
	v848 = v835 + v843
	goto L211
L211:
	;
	v851 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 0, 1))))
	v852 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 0, 1))))
	if v852 == int32(0) {
		v862 = v851
		v863 = v852
		goto L208
	} else {
		goto L213
	}
L212:
	;
	v862 = v851
	v863 = v852
	goto L208
L213:
	;
	v855 = int32(1)
	if v851 == v852 {
		v847 = v847 + v855
		v848 = v848 + v855
		goto L211
	} else {
		goto L214
	}
L214:
	;
	goto L212
L215:
	;
	if v863-v862 == int32(0) {
		v876 = v823
		goto L198
	} else {
		goto L216
	}
L216:
	;
	goto L199
L217:
	;
	v875 = int32(8421964)
	goto L219
L218:
	;
	v875 = int32(8863894)
	goto L219
L219:
	;
	v876 = v875
	goto L198
L220:
	;
	v891 = F___pthread_mutex_unlock(m, int32(27404212))
	mBase = m.M
	v892 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v892)
	v916 = int32(0)
	goto L3
L221:
	;
	goto L222
L222:
	;
	v897 = F_strlen(m, v887)
	mBase = m.M
	v898 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
	if v898 == int32(1) {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v901 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(v901)
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	F_my_free(m, v903)
	mBase = m.M
	v905 = m.ExcPending
	if v905 != 0 {
		goto L1
	} else {
		goto L226
	}
L224:
	;
	goto L225
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v897
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v897
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v887
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519724)
	F__ZN13Binary_string4copyEv(m, l1+int32(4))
	mBase = m.M
	v912 = m.ExcPending
	if v912 != 0 {
		goto L1
	} else {
		goto L227
	}
L226:
	;
	goto L225
L227:
	;
	v914 = F___pthread_mutex_unlock(m, int32(27404212))
	mBase = m.M
	v916 = l1
	goto L3
}
func F__ZN17Item_func_int_divC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	var v44 int64
	_ = v44
	var v49 int32
	_ = v49
	v5 = int64(0)
	v6 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 80, 4))) = int32(0)
	v11 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 1))) = uint8(v11)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 8))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 120, 8))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 4))) = v6 + int32(88)
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))))
	v26 = v24 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))) = uint16(v26)
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16361128)
	v36 = v29 | v28
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 70, 2))) = uint16(v36)
	v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16372580)
	v44 = v39 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v44)>>(uint(int64(32))%64))) != 0 {
		v49 = int32(-1)
	} else {
		v49 = base.I32_wrap_i64(v44)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v49
	return v6
}
func F__ZN17Item_func_isemptyD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(16483040)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16482140)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
	if v8 == int32(1) {
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))) = uint8(v11)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		F_my_free(m, v13)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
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
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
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
func F__ZN17Item_func_isfalseC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v39 int64
	_ = v39
	var v44 int64
	_ = v44
	var v49 int32
	_ = v49
	v4 = int64(0)
	v5 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v6 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 104, 8))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 120, 8))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4))) = v5 + int32(88)
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v24 = v22 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))) = uint16(v24)
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))) = uint16(v26)
	v34 = int32(256)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 132, 2))) = uint16(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4))) = int32(16220652)
	v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16219748)
	v44 = v39 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v44)>>(uint(int64(32))%64))) != 0 {
		v49 = int32(-1)
	} else {
		v49 = base.I32_wrap_i64(v44)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v49
	return v5
}
func F__ZN17Item_func_min_max10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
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
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(112)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v11 + int32(30)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(343597383680)
	goto L2
L1:
	;
	m.G0 = v11 + int32(112)
	return v98
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v23 == int32(0) {
		v89 = v4
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L1
L4:
	;
	v123 = int32(m.ExcTag)
	v124 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
	if v127 == int32(1) {
		goto L34
	} else {
		goto L35
	}
L5:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
	if v101 != int32(1) {
		goto L1
	} else {
		goto L28
	}
L6:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v89)
	v98 = v89
	goto L5
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 592, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32) int32)(m, v13, l1, v27, l2)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
	if v30 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v98 = int32(1)
	goto L5
L10:
	;
	goto L11
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v34) < base.Ui32(int32(2)) {
		v89 = v4
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v45 = int32(1)
	goto L13
L13:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v45<<(uint(int32(2))%32))), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 592, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32) int32)(m, v13, l1, v50, v11+int32(12))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L4
	} else {
		goto L15
	}
L14:
	;
	v89 = v4
	goto L6
L15:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v55)
	if v55 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v98 = int32(1)
	goto L5
L17:
	;
	goto L18
L18:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 548, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32, int32, int32) int32)(m, v13, l2, v11+int32(12))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L4
	} else {
		goto L20
	}
L19:
	;
	v81 = v45 + int32(1)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v81) < base.Ui32(v82) {
		v45 = v81
		goto L13
	} else {
		goto L27
	}
L20:
	;
	v65 = int32(0)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	if v67 < v65 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v70 = v63
	goto L23
L22:
	;
	v70 = v65 - v63
	goto L23
L23:
	;
	if int32(0) <= v70 {
		goto L19
	} else {
		goto L24
	}
L24:
	;
	v75 = F__ZN13Binary_string4copyERKS_(m, l2, v11+int32(12))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	if v75 == int32(0) {
		goto L19
	} else {
		goto L26
	}
L26:
	;
	v89 = int32(1)
	goto L6
L27:
	;
	goto L14
L28:
	;
	v104 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v104)
	goto L29
L29:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	F_my_free(m, v106)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L3
L31:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L4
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
	v130 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v130)
	goto L37
L35:
	;
	goto L36
L36:
	;
	{
		m.ExcTag = uint32(v123)
		m.ExcVals[0] = uint64(v124)
		m.ExcPending = 1
	}
	goto L41
L37:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	F_my_free(m, v132)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L36
L39:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L38
L41:
	;
	return int32(0)
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN17Item_func_min_max18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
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
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v394 int32
	_ = v394
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	v3 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 860, 4)))
	m.T0[v28].(func(*base.Module, int32, int32))(m, v23+int32(8), l0)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v37 = m.G0
	v39 = v37 - int32(16)
	m.G0 = v39
	v42 = l0 + int32(128)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 92, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v46
	if base.Ui32(v36) < base.Ui32(int32(2)) {
		v394 = v3
		goto L4
	} else {
		goto L5
	}
L4:
	;
	m.G0 = v39 + int32(16)
	if v394 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L5:
	;
	v60 = v35 + int32(4)
	v63 = v3
	v64 = v36 - int32(1)
	goto L6
L6:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 92, 4)))
	v78 = m.T0[v77].(func(*base.Module, int32) int32)(m, v75)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v325 = int32(0)
	if v320&int32(1) == v325 {
		v394 = v325
		goto L4
	} else {
		goto L58
	}
L8:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v88 = v78
	v89 = v81
	goto L10
L9:
	;
	if v302 != 0 {
		goto L53
	} else {
		goto L54
	}
L10:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32) int32)(m, v89)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L1
	} else {
		goto L16
	}
L11:
	;
	v302 = int32(1)
	goto L9
L12:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 108, 4)))
	v272 = m.T0[v271].(func(*base.Module, int32) int32)(m, v89)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L1
	} else {
		goto L44
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v230
	v302 = int32(0)
	goto L9
L14:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749232, 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	if v125 == int32(0) {
		goto L12
	} else {
		goto L26
	}
L15:
	;
	if v115 == int32(0) {
		goto L14
	} else {
		goto L23
	}
L16:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32) int32)(m, v88)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	if v104 == v108 {
		v115 = v104
		goto L15
	} else {
		goto L18
	}
L18:
	;
	if v104 == int32(18768004) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v115 = v108
	goto L15
L20:
	;
	goto L21
L21:
	;
	if v108 != int32(18768004) {
		goto L14
	} else {
		goto L22
	}
L22:
	;
	v115 = v104
	goto L15
L23:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 20, 4)))
	v120 = m.T0[v119].(func(*base.Module, int32, int32, int32) int32)(m, v115, v89, v88)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	if v120 != 0 {
		v230 = v120
		goto L13
	} else {
		goto L25
	}
L25:
	;
	goto L14
L26:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	if v129&int32(1) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v206*int32(12))), 8, 4)))
	if v225 == int32(0) {
		goto L12
	} else {
		goto L43
	}
L28:
	;
	v137 = v128
	v139 = int32(0)
	goto L31
L29:
	;
	goto L30
L30:
	;
	v169 = v128
	v171 = int32(0)
	goto L38
L31:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	if v89 == v155 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L12
L33:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(4))), 0, 4)))
	if v159 == v88 {
		v206 = v139
		goto L27
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v164 = v139 + int32(1)
	if v125 != v164 {
		v137 = v137 + int32(12)
		v139 = v164
		goto L31
	} else {
		goto L37
	}
L36:
	;
	goto L35
L37:
	;
	goto L32
L38:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+int32(4))), 0, 4)))
	if base.B2i32(v89 == v187)&base.B2i32(v191 == v88) != 0 {
		v206 = v171
		goto L27
	} else {
		goto L40
	}
L39:
	;
	goto L12
L40:
	;
	if base.B2i32(v88 == v187)&base.B2i32(v89 == v191) != 0 {
		v206 = v171
		goto L27
	} else {
		goto L41
	}
L41:
	;
	v200 = v171 + int32(1)
	if v200 != v125 {
		v169 = v169 + int32(12)
		v171 = v200
		goto L38
	} else {
		goto L42
	}
L42:
	;
	goto L39
L43:
	;
	v230 = v225
	goto L13
L44:
	;
	if v272 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v274 = v272
	goto L47
L46:
	;
	v274 = v89
	goto L47
L47:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 108, 4)))
	v277 = m.T0[v276].(func(*base.Module, int32) int32)(m, v88)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L1
	} else {
		goto L48
	}
L48:
	;
	if v277 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v279 = v277
	goto L51
L50:
	;
	v279 = v88
	goto L51
L51:
	;
	if v272|v277 != 0 {
		v88 = v279
		v89 = v274
		goto L10
	} else {
		goto L52
	}
L52:
	;
	goto L11
L53:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4))) = v306
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = v305
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v304
	F_my_error(m, int32(4078), int32(0), v39)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L1
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v315 = int32(18767684)
	v320 = v63 | (base.B2i32(v78 == v315) ^ base.B2i32(v80 == v315))
	v324 = v64 - int32(1)
	if v324 != 0 {
		v60 = v60 + int32(4)
		v63 = v320
		v64 = v324
		goto L6
	} else {
		goto L57
	}
L56:
	;
	v394 = int32(1)
	goto L4
L57:
	;
	goto L7
L58:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v330 != int32(18767576) {
		v394 = v325
		goto L4
	} else {
		goto L59
	}
L59:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 104, 4)))
	v340 = m.T0[v339].(func(*base.Module, int32) int32)(m, v337)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L1
	} else {
		goto L60
	}
L60:
	;
	v345 = v35 + int32(4)
	v347 = v36 - int32(1)
	v353 = v340
	goto L61
L61:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 104, 4)))
	v365 = m.T0[v364].(func(*base.Module, int32) int32)(m, v362)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L1
	} else {
		goto L63
	}
L62:
	;
	if base.Ui32(v374) < base.Ui32(int32(12)) {
		goto L69
	} else {
		goto L70
	}
L63:
	;
	if base.Ui32(v353) < base.Ui32(v365) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 104, 4)))
	v371 = m.T0[v370].(func(*base.Module, int32) int32)(m, v368)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L1
	} else {
		goto L67
	}
L65:
	;
	v374 = v353
	goto L66
L66:
	;
	v378 = v347 - int32(1)
	if v378 != 0 {
		v345 = v345 + int32(4)
		v347 = v378
		v353 = v374
		goto L61
	} else {
		goto L68
	}
L67:
	;
	v374 = v371
	goto L66
L68:
	;
	goto L62
L69:
	;
	v383 = int32(18767540)
	goto L71
L70:
	;
	v383 = int32(18767576)
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v383
	v394 = v325
	goto L4
L72:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v413 = m.G1
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+int32(372))), 0, 4)))
	goto L75
L73:
	;
	goto L74
L74:
	;
	m.G0 = v23 + int32(16)
	return v394
L75:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 572, 4)))
	v419 = m.T0[v418].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v412, v416, l0, v410, v411)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L1
	} else {
		goto L76
	}
L76:
	;
	goto L74
}
func F__ZN17Item_func_nextval10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 148, 4)))
	if v5 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 652, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 != 0 {
				v16 = int32(1)
				return v16
			} else {
				v14 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l0)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					v16 = v14
					return v16
				}
			}
		}
	} else {
		v14 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l0)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v16 = v14
			return v16
		}
	}
}
func F__ZN17Item_func_quarter7val_intEv(m *base.Module, l0 int32) int64 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1884, 1))))
	if v19&int32(4) != 0 {
		v22 = int32(64)
	} else {
		v22 = int32(32)
	}
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(12), v14, v16, v22)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int64(0)
	} else {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
		if v27 == int32(0) {
			v30 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
			v41 = base.I32_div_u_s(v37+int32(2), int32(3))
			v44 = base.I64_extend_i32_u(v41)
		} else {
			v33 = base.B2i32(v27 != int32(1))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v33)
			if v27 != int32(1) {
				v44 = int64(0)
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
				v41 = base.I32_div_u_s(v37+int32(2), int32(3))
				v44 = base.I64_extend_i32_u(v41)
			}
		}
		m.G0 = v7 + int32(48)
		return v44
	}
}
func F__ZN17Item_func_to_date15get_date_commonEP3THDP13st_mysql_time11date_mode_t25enum_mysql_timestamp_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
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
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(96)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 2))) = uint16(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v12 + int32(30)
	goto L3
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v163)
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
	if v165 == int32(1) {
		goto L36
	} else {
		goto L37
	}
L2:
	;
	v163 = int32(1)
	goto L1
L3:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v30 = l0 + int32(136)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v32 = F__ZN4Item7val_strEP6StringS1_PK15charset_info_st(m, v26, v12+int32(8), v30, v31)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v149 = int32(0)
	if v122 == v149 {
		v163 = v149
		goto L1
	} else {
		goto L35
	}
L5:
	;
	v128 = int32(m.ExcTag)
	v129 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
	if v132 == int32(1) {
		goto L26
	} else {
		goto L27
	}
L6:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 74, 1))))
	if v36 != 0 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 74, 1))))
	if v38 == int32(1) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v41 == int32(2) {
		goto L2
	} else {
		goto L11
	}
L9:
	;
	v53 = v32
	goto L10
L10:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))))
	if v54 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v48 = F__ZN4Item7val_strEP6StringS1_PK15charset_info_st(m, v44, v12+int32(8), v30, v47)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 74, 1))))
	if v52 != 0 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v53 = v48
	goto L10
L14:
	;
	v57 = F__ZN17Item_func_to_date10get_formatEv(m, l0)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L5
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	base.Simd_p_fx562(m, l0, l2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = l4
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v72 == int32(1024) {
		goto L2
	} else {
		goto L19
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = v57
	if v57 == int32(0) {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v76 = l0 + int32(270)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v85 = l3 & int32(58720285)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v93 = F__ZL24extract_oracle_date_timeP3THDPtPKcjPK15charset_info_stS6_P13st_mysql_timePK9MY_LOCALES3_16date_conv_mode_tb(m, l1, v76, v77, v78, v79, v82, l2, v83, v85|v86&int32(58720256), base.B2i32(v90 == int32(2)))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v95 = int32(0)
	if v93 == v95 {
		v163 = v95
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v98 != int32(3) {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	v106 = F__ZN4Item7val_strEP6StringS1_PK15charset_info_st(m, v102, v12+int32(8), v30, v105)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L5
	} else {
		goto L23
	}
L23:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 4)))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 74, 1))))
	if v110 != 0 {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 12, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 4)))
	v122 = F__ZL24extract_oracle_date_timeP3THDPtPKcjPK15charset_info_stS6_P13st_mysql_timePK9MY_LOCALES3_16date_conv_mode_tb(m, l1, v76, v111, v112, v113, v115, l2, v116, v117&int32(58720256)|v85, int32(1))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	goto L4
L26:
	;
	v135 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v135)
	goto L29
L27:
	;
	goto L28
L28:
	;
	{
		m.ExcTag = uint32(v128)
		m.ExcVals[0] = uint64(v129)
		m.ExcPending = 1
	}
	goto L33
L29:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_free(m, v137)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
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
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L30
L33:
	;
	return int32(0)
L34:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L35:
	;
	goto L2
L36:
	;
	v168 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v168)
	goto L39
L37:
	;
	goto L38
L38:
	;
	m.G0 = v12 + int32(96)
	return v163
L39:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_free(m, v170)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L38
L41:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L33
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN17Item_func_to_dateC2EP3THDP4ItemS3_P25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v63 int32
	_ = v63
	var v65 int64
	_ = v65
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	v6, v6__h = 0x0, 0x0
	v7 = int32(0)
	v8 = int64(0)
	v9 = m.G0
	v10 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = v7
	v15 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 1))) = uint8(v15)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 8))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 120, 8))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4))) = v10 + int32(88)
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 2))))
	v30 = v28 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 2))) = uint16(v30)
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 128, 4))) = v7
	v36 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 136, 4))) = v36
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16681736)
	base.Simd_p_v128_store(m, v10, int32(140), v6, v6__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 156, 2))) = uint16(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 160, 4))) = v36
	base.Simd_p_v128_store(m, v10, int32(164), v6, v6__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 180, 2))) = uint16(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4))) = v36
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 228, 8))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 184, 4))) = v7
	base.Simd_p_v128_store(m, v10, int32(240), v6, v6__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 256, 2))) = uint16(v7)
	v63 = v33 | v32
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 70, 2))) = uint16(v63)
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 268, 1))) = uint8(v7)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 260, 8))) = v65
	v78 = F__ZN13Binary_string10real_allocEm(m, v10+int32(240), int32(64))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		v86 = int32(m.ExcTag)
		v87 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		F__ZN6StringD2Ev(m, v10+int32(236))
		mBase = m.M
		v93 = m.ExcPending
		if v93 != 0 {
		} else {
			F__ZN6StringD2Ev(m, v10+int32(160))
			mBase = m.M
			v95 = m.ExcPending
			if v95 != 0 {
			} else {
				F__ZN6StringD2Ev(m, v10+int32(136))
				mBase = m.M
				v97 = m.ExcPending
				if v97 != 0 {
				} else {
					v98 = F__ZN16Item_basic_valueD2Ev(m, v10)
					mBase = m.M
					v99 = m.ExcPending
					if v99 != 0 {
					} else {
						{
							m.ExcTag = uint32(v86)
							m.ExcVals[0] = uint64(v87)
							m.ExcPending = 1
						}
					}
				}
			}
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 244, 4))) = int32(0)
		F__ZN17Item_func_to_date15parse_nls_paramEP25st_mysql_const_lex_string(m, v10, v10+int32(260))
		mBase = m.M
		v85 = m.ExcPending
		if v85 != 0 {
			v86 = int32(m.ExcTag)
			v87 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			F__ZN6StringD2Ev(m, v10+int32(236))
			mBase = m.M
			v93 = m.ExcPending
			if v93 != 0 {
			} else {
				F__ZN6StringD2Ev(m, v10+int32(160))
				mBase = m.M
				v95 = m.ExcPending
				if v95 != 0 {
				} else {
					F__ZN6StringD2Ev(m, v10+int32(136))
					mBase = m.M
					v97 = m.ExcPending
					if v97 != 0 {
					} else {
						v98 = F__ZN16Item_basic_valueD2Ev(m, v10)
						mBase = m.M
						v99 = m.ExcPending
						if v99 != 0 {
						} else {
							{
								m.ExcTag = uint32(v86)
								m.ExcVals[0] = uint64(v87)
								m.ExcPending = 1
							}
						}
					}
				}
			}
			return int32(0)
		} else {
			return v10
		}
	}
}
func F__ZN17Item_func_uuid_vxI6UUIDv4E7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	v7 = m.G0
	v8 = int32(16)
	v9 = v7 - v8
	m.G0 = v9
	v12 = F_my_random_bytes(m, v9, v8)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			v16 = m.G1
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(372))), 0, 4)))
			v20 = int32(0)
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v19, v20, int32(1105), int32(8582744), v20)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 6, 1))))
				v32 = v28&int32(15) | int32(64)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 6, 1))) = uint8(v32)
				v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 1))))
				v38 = v34&int32(63) | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 1))) = uint8(v38)
				v41 = l1 + int32(4)
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if base.Ui32(v42) <= base.Ui32(int32(36)) {
					v47 = F__ZN13Binary_string10real_allocEm(m, v41, int32(37))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						if v47 != 0 {
							v89 = int32(0)
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
							v53 = int32(0)
							v55 = v50
							v57 = int32(680)
							for {
								v59 = v53 + v9
								v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
								v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v60)>>(uint(int32(4))%32)))), 9690432, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v63)
								v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
								v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65&int32(15)+int32(9690432))), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1, 1))) = uint8(v70)
								if v57&int32(1) != 0 {
									v74 = int32(45)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2, 1))) = uint8(v74)
									v80 = v55 + int32(3)
								} else {
									v80 = v55 + int32(2)
								}
								v81 = int32(1)
								v84 = v53 + v81
								if v84 != int32(16) {
									v53 = v84
									v55 = v80
									v57 = int32(base.Ui32(v57) >> (uint(v81) % 32))
									continue
								} else {
									break
								}
								break
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
							v89 = l1
						}
						m.G0 = v9 + int32(16)
						return v89
					}
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
					v53 = int32(0)
					v55 = v50
					v57 = int32(680)
					for {
						v59 = v53 + v9
						v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
						v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v60)>>(uint(int32(4))%32)))), 9690432, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v63)
						v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
						v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65&int32(15)+int32(9690432))), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1, 1))) = uint8(v70)
						if v57&int32(1) != 0 {
							v74 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2, 1))) = uint8(v74)
							v80 = v55 + int32(3)
						} else {
							v80 = v55 + int32(2)
						}
						v81 = int32(1)
						v84 = v53 + v81
						if v84 != int32(16) {
							v53 = v84
							v55 = v80
							v57 = int32(base.Ui32(v57) >> (uint(v81) % 32))
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
					v89 = l1
					m.G0 = v9 + int32(16)
					return v89
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 6, 1))))
			v32 = v28&int32(15) | int32(64)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 6, 1))) = uint8(v32)
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 1))))
			v38 = v34&int32(63) | int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 1))) = uint8(v38)
			v41 = l1 + int32(4)
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if base.Ui32(v42) <= base.Ui32(int32(36)) {
				v47 = F__ZN13Binary_string10real_allocEm(m, v41, int32(37))
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					if v47 != 0 {
						v89 = int32(0)
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
						v53 = int32(0)
						v55 = v50
						v57 = int32(680)
						for {
							v59 = v53 + v9
							v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
							v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v60)>>(uint(int32(4))%32)))), 9690432, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v63)
							v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
							v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65&int32(15)+int32(9690432))), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1, 1))) = uint8(v70)
							if v57&int32(1) != 0 {
								v74 = int32(45)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2, 1))) = uint8(v74)
								v80 = v55 + int32(3)
							} else {
								v80 = v55 + int32(2)
							}
							v81 = int32(1)
							v84 = v53 + v81
							if v84 != int32(16) {
								v53 = v84
								v55 = v80
								v57 = int32(base.Ui32(v57) >> (uint(v81) % 32))
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
						v89 = l1
					}
					m.G0 = v9 + int32(16)
					return v89
				}
			} else {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
				v53 = int32(0)
				v55 = v50
				v57 = int32(680)
				for {
					v59 = v53 + v9
					v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
					v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v60)>>(uint(int32(4))%32)))), 9690432, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v63)
					v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
					v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65&int32(15)+int32(9690432))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1, 1))) = uint8(v70)
					if v57&int32(1) != 0 {
						v74 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 2, 1))) = uint8(v74)
						v80 = v55 + int32(3)
					} else {
						v80 = v55 + int32(2)
					}
					v81 = int32(1)
					v84 = v53 + v81
					if v84 != int32(16) {
						v53 = v84
						v55 = v80
						v57 = int32(base.Ui32(v57) >> (uint(v81) % 32))
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
				v89 = l1
				m.G0 = v9 + int32(16)
				return v89
			}
		}
	}
}
func F__ZN17Item_func_uuid_vxI6UUIDv7E7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	F__ZN6UUIDv79constructEPc(m, v9)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
		v18 = l1 + int32(4)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		if base.Ui32(v19) <= base.Ui32(int32(36)) {
			v24 = F__ZN13Binary_string10real_allocEm(m, v18, int32(37))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				if v24 != 0 {
					v66 = int32(0)
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
					v30 = int32(0)
					v32 = v27
					v34 = int32(680)
					for {
						v36 = v30 + v9
						v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v37)>>(uint(int32(4))%32)))), 9690432, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v40)
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
						v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42&int32(15)+int32(9690432))), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))) = uint8(v47)
						if v34&int32(1) != 0 {
							v51 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 1))) = uint8(v51)
							v57 = v32 + int32(3)
						} else {
							v57 = v32 + int32(2)
						}
						v58 = int32(1)
						v61 = v30 + v58
						if v61 != int32(16) {
							v30 = v61
							v32 = v57
							v34 = int32(base.Ui32(v34) >> (uint(v58) % 32))
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
					v66 = l1
				}
				m.G0 = v9 + int32(16)
				return v66
			}
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v30 = int32(0)
			v32 = v27
			v34 = int32(680)
			for {
				v36 = v30 + v9
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v37)>>(uint(int32(4))%32)))), 9690432, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v40)
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
				v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42&int32(15)+int32(9690432))), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))) = uint8(v47)
				if v34&int32(1) != 0 {
					v51 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 1))) = uint8(v51)
					v57 = v32 + int32(3)
				} else {
					v57 = v32 + int32(2)
				}
				v58 = int32(1)
				v61 = v30 + v58
				if v61 != int32(16) {
					v30 = v61
					v32 = v57
					v34 = int32(base.Ui32(v34) >> (uint(v58) % 32))
					continue
				} else {
					break
				}
				break
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(36)
			v66 = l1
			m.G0 = v9 + int32(16)
			return v66
		}
	}
}
func F__ZN17Item_handled_func8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 float64
	_ = v6
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32) float64)(m, v3, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return float64(0)
	} else {
		return v6
	}
}
func F__ZN17Item_in_optimizer4walkEM4ItemFbPvES1_h(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v16 int32
	_ = v16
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		if v19 != int32(16) {
			v59 = v23
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v13
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v14
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 408, 4)))
			v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v66
			v71 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32) int32)(m, v61, v11+int32(8), l2, l3)
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return int32(0)
			} else {
				if v71 != 0 {
					v87 = int32(1)
					m.G0 = v11 + int32(32)
					return v87
				} else {
					v73 = int32(1)
					v75 = l0 + v13>>(uint(v73)%32)
					if v13&v73 != 0 {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v14)), 0, 4)))
						v81 = v80
					} else {
						v81 = v14
					}
					v82 = m.T0[v81].(func(*base.Module, int32, int32) int32)(m, v75, l2)
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int32(0)
					} else {
						v87 = v82
						m.G0 = v11 + int32(32)
						return v87
					}
				}
			}
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 856, 4)))
			v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v26)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				if v29 == int32(2) {
					v59 = v31
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v13
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v14
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 408, 4)))
					v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v66
					v71 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32) int32)(m, v61, v11+int32(8), l2, l3)
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						return int32(0)
					} else {
						if v71 != 0 {
							v87 = int32(1)
							m.G0 = v11 + int32(32)
							return v87
						} else {
							v73 = int32(1)
							v75 = l0 + v13>>(uint(v73)%32)
							if v13&v73 != 0 {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v14)), 0, 4)))
								v81 = v80
							} else {
								v81 = v14
							}
							v82 = m.T0[v81].(func(*base.Module, int32, int32) int32)(m, v75, l2)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								v87 = v82
								m.G0 = v11 + int32(32)
								return v87
							}
						}
					}
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 856, 4)))
					v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, v34)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						if v37 == int32(3) {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
							v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 249, 1))))
							if v43&int32(4) != 0 {
								v59 = v39
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v13
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v14
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 408, 4)))
								v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v66
								v71 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32) int32)(m, v61, v11+int32(8), l2, l3)
								mBase = m.M
								v72 = m.ExcPending
								if v72 != 0 {
									return int32(0)
								} else {
									if v71 != 0 {
										v87 = int32(1)
										m.G0 = v11 + int32(32)
										return v87
									} else {
										v73 = int32(1)
										v75 = l0 + v13>>(uint(v73)%32)
										if v13&v73 != 0 {
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v14)), 0, 4)))
											v81 = v80
										} else {
											v81 = v14
										}
										v82 = m.T0[v81].(func(*base.Module, int32, int32) int32)(m, v75, l2)
										mBase = m.M
										v83 = m.ExcPending
										if v83 != 0 {
											return int32(0)
										} else {
											v87 = v82
											m.G0 = v11 + int32(32)
											return v87
										}
									}
								}
							} else {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v13
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v14
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 408, 4)))
								v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v51
								v56 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32) int32)(m, v46, v11+int32(16), l2, l3)
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									return int32(0)
								} else {
									if v56 != 0 {
										v87 = int32(1)
										m.G0 = v11 + int32(32)
										return v87
									} else {
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
										v59 = v58
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v13
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v14
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 408, 4)))
										v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v66
										v71 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32) int32)(m, v61, v11+int32(8), l2, l3)
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											return int32(0)
										} else {
											if v71 != 0 {
												v87 = int32(1)
												m.G0 = v11 + int32(32)
												return v87
											} else {
												v73 = int32(1)
												v75 = l0 + v13>>(uint(v73)%32)
												if v13&v73 != 0 {
													v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
													v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v14)), 0, 4)))
													v81 = v80
												} else {
													v81 = v14
												}
												v82 = m.T0[v81].(func(*base.Module, int32, int32) int32)(m, v75, l2)
												mBase = m.M
												v83 = m.ExcPending
												if v83 != 0 {
													return int32(0)
												} else {
													v87 = v82
													m.G0 = v11 + int32(32)
													return v87
												}
											}
										}
									}
								}
							}
						} else {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v13
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v14
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 408, 4)))
							v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = v51
							v56 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32) int32)(m, v46, v11+int32(16), l2, l3)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								if v56 != 0 {
									v87 = int32(1)
									m.G0 = v11 + int32(32)
									return v87
								} else {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v59 = v58
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v13
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v14
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 408, 4)))
									v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v66
									v71 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32) int32)(m, v61, v11+int32(8), l2, l3)
									mBase = m.M
									v72 = m.ExcPending
									if v72 != 0 {
										return int32(0)
									} else {
										if v71 != 0 {
											v87 = int32(1)
											m.G0 = v11 + int32(32)
											return v87
										} else {
											v73 = int32(1)
											v75 = l0 + v13>>(uint(v73)%32)
											if v13&v73 != 0 {
												v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v14)), 0, 4)))
												v81 = v80
											} else {
												v81 = v14
											}
											v82 = m.T0[v81].(func(*base.Module, int32, int32) int32)(m, v75, l2)
											mBase = m.M
											v83 = m.ExcPending
											if v83 != 0 {
												return int32(0)
											} else {
												v87 = v82
												m.G0 = v11 + int32(32)
												return v87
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
func F__ZN17Item_in_subselect5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	if l2&int32(256) != 0 {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 292, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return
		} else {
			F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v17, l1, l2, v20)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return
			} else {
				v26 = F__ZN6String6appendEPKcm(m, l1, int32(8920236), int32(4))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return
				} else {
					F__ZN14Item_subselect5printEP6String15enum_query_type(m, l0, l1, l2)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 249, 1))))
		if v6&int32(4) == int32(0) {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 292, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v17, l1, l2, v20)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return
				} else {
					v26 = F__ZN6String6appendEPKcm(m, l1, int32(8920236), int32(4))
					mBase = m.M
					v27 = m.ExcPending
					if v27 != 0 {
						return
					} else {
						F__ZN14Item_subselect5printEP6String15enum_query_type(m, l0, l1, l2)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		} else {
			v13 = F__ZN6String6appendEPKcm(m, l1, int32(8800340), int32(8))
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return
			} else {
				F__ZN14Item_subselect5printEP6String15enum_query_type(m, l0, l1, l2)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
func F__ZN17Item_in_subselect7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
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
	var v32 int32
	_ = v32
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v4 == int32(1) {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
		v32 = v7
		return base.I64_extend_i32_u(v32) & int64(255)
	} else {
		v8 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v8)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 1))) = uint8(v8)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 872, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int64(0)
		} else {
			if v14 != 0 {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 864, 4)))
				m.T0[v19].(func(*base.Module, int32))(m, l0)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int64(0)
				} else {
					v32 = int32(0)
					return base.I64_extend_i32_u(v32) & int64(255)
				}
			} else {
				v22 = int32(1)
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 1))))
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 1))))
				if v24 != v22 {
					v32 = v23
				} else {
					if v23&int32(1) != 0 {
						v32 = v22
					} else {
						v29 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v29)
						v32 = int32(0)
					}
				}
				return base.I64_extend_i32_u(v32) & int64(255)
			}
		}
	}
}
func F__ZN17Item_result_field19get_tmp_table_fieldEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	return v2
}
func F__ZN17Item_sum_variance3addEv(m *base.Module, l0 int32) int32 {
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
	var v15 int32
	_ = v15
	var v16 float64
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v31 float64
	_ = v31
	var v34 float64
	_ = v34
	var v35 float64
	_ = v35
	var v38 float64
	_ = v38
	var v41 float64
	_ = v41
	var v44 float64
	_ = v44
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) float64)(m, v13)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 74, 1))))
		if v22 == int32(0) {
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
			v27 = v25 + int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v27
			if v25 == int64(0) {
				v44 = v16
			} else {
				v31 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = base.F64_sub(v16, v31)
				v34 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
				v35 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
				v38 = base.F64_add(v31, base.F64_div(v35, base.F64_convert_i64_u(v27)))
				v41 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = base.F64_add(base.F64_mul(v34, base.F64_sub(v16, v38)), v41)
				v44 = v38
			}
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v44
		} else {
		}
		m.G0 = v10 + int32(16)
		return int32(0)
	}
}
func F__ZN17Item_sum_varianceC2EP3THDP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v34 int32
	_ = v34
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
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v69, v69__h uint64
	_, _ = v69, v69__h
	v5 = int32(0)
	v7 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v8 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 88, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 144, 1))) = uint8(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16610892)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 148, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4))) = v7 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 160, 4))) = v7 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4))) = v7 + int32(148)
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))))
	v36 = v34 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 2))) = uint16(v36)
	v38 = int32(0)
	v39 = F__current_thd(m)
	mBase = m.M
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 48, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2320, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 596, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 596, 4))) = v42 + int32(1)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 496, 4)))
	v47 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 496, 4))) = v46 | v47
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 1))) = uint8(v38)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 122, 1))) = uint8(v38)
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))))
	v58 = v54&int32(65523) | v47
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 70, 2))) = uint16(v58)
	v63 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 116, 4))) = v63
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 120, 2))) = uint16(v63)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 176, 8))) = int64(0)
	v69, v69__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v7, int32(184), v69, v69__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 200, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16613776)
	return v7
}

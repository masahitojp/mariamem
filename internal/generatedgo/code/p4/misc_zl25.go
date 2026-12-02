package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL25get_field_item_for_havingP3THDP4ItemP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v12 int64
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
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
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v110 int64
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v141 int64
	_ = v141
	var v144 int64
	_ = v144
	var v146 int64
	_ = v146
	var v148 int64
	_ = v148
	var v154 int64
	_ = v154
	var v155 int32
	_ = v155
	var v165 int32
	_ = v165
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1412, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 148, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 440, 8)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 808, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v15 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v20 = v15 + int32(132)
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 1))))
	if v21 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v45 = l1
	goto L5
L5:
	;
	v51 = int32(0)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 396, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v45)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L1
	} else {
		goto L17
	}
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v25 = v24
	goto L8
L7:
	;
	v25 = v20
	goto L8
L8:
	;
	v29 = v25
	goto L9
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if v34 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v45 = v34
	goto L5
L11:
	;
	return int32(0)
L12:
	;
	goto L13
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 236, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32) int64)(m, v34)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	if v41 != v12 {
		v29 = v33
		goto L9
	} else {
		goto L15
	}
L15:
	;
	goto L10
L16:
	;
	return v165
L17:
	;
	if v54 == int32(0) {
		v165 = v51
		goto L16
	} else {
		goto L18
	}
L18:
	;
	goto L19
L19:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v60 = F_alloc_root(m, v58, int32(160))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	if v60 == int32(0) {
		v165 = v51
		goto L16
	} else {
		goto L24
	}
L21:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L1
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	v72 = int32(16784344)
	v75 = v54 + int32(128)
	v77 = int32(0)
	v78 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = v78
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 10, 1))) = uint8(v77)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 2))) = uint16(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v77
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 28, 4))) = v78
	v94, v94__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v60, int32(32), v94, v94__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 48, 2))) = uint16(v77)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 8))) = int64(-72057594037927932)
	v101 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 76, 1))) = uint8(v101)
	if v87&int32(4096) != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v165 = v60
	goto L16
L26:
	;
	v107 = int32(223)
	goto L28
L27:
	;
	v107 = int32(255)
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4))) = v107
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 60, 8))) = v110
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 52, 8))) = v110
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v60
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 2320, 4)))
	if v117 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v129 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16259232)
	v133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))))
	v135 = v133 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 68, 2))) = uint16(v135)
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 84, 8))) = v137
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 92, 8))) = v139
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 108, 4))) = l2 + int32(44)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 100, 8))) = v141
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 112, 8))) = v144
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 120, 8))) = v146
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 144, 4))) = int32(131071)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 136, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 128, 8))) = v148
	v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
	v155 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 156, 1))) = uint8(v155)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 152, 4))) = v129
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 148, 1))) = uint8(v129)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(16270336)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 52, 8))) = v154
	goto L25
L30:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 560, 4)))
	v121 = int32(1)
	if base.Ui32(v121) < base.Ui32(v120-v121) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 512, 4))) = v125 + int32(1)
	goto L29
}
func F__ZL25get_partition_id_hash_subP14partition_infoPj(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v12 = F__ZL16get_part_id_hashjP4ItemPjPx(m, v8, v9, l1, v6+int32(8))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		m.G0 = v6 + int32(16)
		return v12
	}
}
func F__ZL25innobase_vcol_build_templPK5TABLEP12dict_index_tP5FieldPK10dict_col_tP17mysql_row_templ_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l5
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v11 = v9 & int32(8192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 68, 4))) = int32(base.Ui32(v11) >> (uint(int32(13)) % 32))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v64
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v71 != 0 {
		goto L18
	} else {
		goto L19
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(-1)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v64 = v17 & int32(1023)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v24 = int32(base.Ui32(v20)>>(uint(int32(20))%32)) & int32(1023)
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v28
	v64 = v28
	goto L1
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v28 = int32(0)
	v32 = v25
	goto L9
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = int32(-1)
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8792517), int32(8706011), int32(5393))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(8))), 0, 2))))
	if v36&int32(4095) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v41 == l3 {
		goto L5
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v46 = v28 + int32(1)
	if v24 != v46 {
		v28 = v46
		v32 = v32 + int32(12)
		goto L9
	} else {
		goto L15
	}
L14:
	;
	goto L13
L15:
	;
	goto L10
L16:
	;
	return
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = v71 - v73
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 102, 1))))
	v78 = v76
	goto L20
L19:
	;
	v78 = int32(0)
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 36, 4))) = v78
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(36))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4))) = v82 - v85
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 152, 4)))
	v90 = m.T0[v89].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4))) = v90
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4))) = v93
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 240, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L16
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 44, 4))) = v97
	if v97 == int32(15) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 48, 4))) = v102
	goto L25
L24:
	;
	goto L25
L25:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4))) = v104 & int32(32767)
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 7, 1))))
	v109 = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 56, 4))) = v108 & v109
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 60, 4))) = int32(base.Ui32(v112)>>(uint(int32(27))%32)) & v109
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 64, 4))) = v118 & int32(512)
	return
}
func F__ZL25mysql_inplace_alter_tableP3THDP10TABLE_LISTP5TABLES4_P18Alter_inplace_infoP11MDL_requestP16st_ddl_log_stateP20TRIGGER_RENAME_PARAMP15Alter_table_ctxRbRyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int64
	_ = v29
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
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
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int64
	_ = v166
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int64
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int64
	_ = v261
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int64
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v396 int64
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int64
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int64
	_ = v425
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	v12 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(1376)
	m.G0 = v20
	v23 = v20 + int32(1340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = l0
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8))) = v29
	goto L3
L1:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 727, 1))))
	if v59 != 0 {
		v68 = int32(1)
		goto L8
	} else {
		goto L9
	}
L3:
	;
	goto L4
L4:
	;
	v38 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4))) = int32(34923)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = int32(31536000)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	if v43|v44 == v38 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v51 = base.B2i32(v48 != int32(0))
	goto L7
L6:
	;
	v51 = int32(1)
	goto L7
L7:
	;
	v52 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = v52
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 30, 2))) = uint16(v52)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 1))) = uint8(v51)
	goto L1
L8:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 92, 4)))
	F__Z26backup_set_alter_copy_lockP3THDP5TABLE(m, l0)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v60 = int32(0)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 432, 4)))
	if v61 == v60 {
		v68 = v60
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(36))), 0, 4)))
	v68 = v66
	goto L8
L11:
	;
	return int32(0)
L12:
	;
	if v70 == int32(7) {
		goto L25
	} else {
		goto L26
	}
L13:
	;
	m.G0 = v20 + int32(1376)
	return v575
L14:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v548 = int32(42)
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 52, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 20, 4)))
	if v551 != v552 {
		goto L191
	} else {
		goto L192
	}
L15:
	;
	F__ZN8TR_tableD2Ev(m, v308)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L11
	} else {
		goto L160
	}
L16:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v455 = F__ZN7handler29ha_commit_inplace_alter_tableEP5TABLEP18Alter_inplace_infob(m, v453, l3, l4, int32(0))
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L11
	} else {
		goto L158
	}
L17:
	;
	v446 = F__Z28backup_reset_alter_copy_lockP3THD(m, l0)
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L11
	} else {
		goto L157
	}
L18:
	;
	F__ZN8TR_tableD2Ev(m, v308)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L11
	} else {
		goto L156
	}
L19:
	;
	if v417 == int32(0) {
		goto L15
	} else {
		goto L155
	}
L20:
	;
	if v431 != 0 {
		goto L14
	} else {
		goto L154
	}
L21:
	;
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 8)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 552, 4)))
	if v143 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L22:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 664, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
	v138 = F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m, l0+int32(296), v134, int32(7), base.F64_convert_i32_u(v136))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L11
	} else {
		goto L51
	}
L23:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 192, 4)))
	if v128 != int32(2) {
		v140 = v127
		goto L21
	} else {
		goto L50
	}
L24:
	;
	if v70 == int32(8) {
		v131 = v124
		goto L22
	} else {
		goto L49
	}
L25:
	;
	v106 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, l0, l2, int32(21))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L11
	} else {
		goto L38
	}
L26:
	;
	if base.Ui32(v70-int32(1)) <= base.Ui32(int32(4)) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 192, 4)))
	if v88 == int32(3) {
		goto L25
	} else {
		goto L32
	}
L28:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	switch v81 - int32(1) {
	case 0, 2:
		goto L25
	default:
		goto L27
	}
L29:
	;
	goto L30
L30:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 192, 4)))
	if v85 != int32(3) {
		v124 = int32(0)
		goto L24
	} else {
		goto L31
	}
L31:
	;
	goto L25
L32:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 664, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
	v97 = F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m, l0+int32(296), v93, int32(9), base.F64_convert_i32_u(v95))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L11
	} else {
		goto L33
	}
L33:
	;
	if v97 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v575 = int32(1)
	goto L13
L35:
	;
	goto L36
L36:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 232, 4)))
	F__ZN11TDC_element5flushEP3THDb(m, v101, l0, int32(0))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L11
	} else {
		goto L37
	}
L37:
	;
	v127 = v12
	goto L23
L38:
	;
	if v106 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v575 = int32(1)
	goto L13
L40:
	;
	goto L41
L41:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v110 = int32(42)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 52, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 20, 4)))
	if v113 != v114 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v116 = v110
	goto L44
L43:
	;
	v116 = int32(2)
	goto L44
L44:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 44, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 12, 4)))
	if v117 != v118 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v120 = v110
	goto L47
L46:
	;
	v120 = v116
	goto L47
L47:
	;
	F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m, l0, v109, v120, l2)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L11
	} else {
		goto L48
	}
L48:
	;
	v124 = int32(1)
	goto L24
L49:
	;
	v127 = v124
	goto L23
L50:
	;
	v131 = v127
	goto L22
L51:
	;
	if v138 != 0 {
		v431 = v131
		goto L20
	} else {
		goto L52
	}
L52:
	;
	v140 = v131
	goto L21
L53:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4)))
	v163 = F__Z11lock_tablesP3THDP10TABLE_LISTjj(m, l0, l1, v161, int32(0))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L11
	} else {
		goto L62
	}
L54:
	;
	v146 = F__Z25write_bin_log_start_alterP3THDRbyb(m, l0, l8, l10)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L11
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	if v141 == int64(0) {
		goto L53
	} else {
		goto L59
	}
L57:
	;
	if v146 != 0 {
		v431 = v140
		goto L20
	} else {
		goto L58
	}
L58:
	;
	goto L53
L59:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v152
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v150
	F_my_error(m, int32(4188), int32(0), v20)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L11
	} else {
		goto L60
	}
L60:
	;
	if v140 != 0 {
		goto L14
	} else {
		goto L61
	}
L61:
	;
	v575 = int32(1)
	goto L13
L62:
	;
	if v163 != 0 {
		v431 = v140
		goto L20
	} else {
		goto L63
	}
L63:
	;
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547212, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v166, int64(32))
	if base.Ui32(int32(9)) < base.Ui32(v70) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	F__Z20ddl_log_update_phaseP16st_ddl_log_stateh(m, l5, int32(4))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L11
	} else {
		goto L68
	}
L65:
	;
	if int32(1)<<(uint(v70)%32)&int32(627) == int32(0) {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 192, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v178) {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
	v183 = v181 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v183)
	goto L64
L68:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v189 = F__ZN7handler30ha_prepare_inplace_alter_tableEP5TABLEP18Alter_inplace_info(m, v188, l3, l4)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L11
	} else {
		goto L69
	}
L69:
	;
	if v189 != 0 {
		goto L16
	} else {
		goto L70
	}
L70:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 348, 4)))
	v194 = m.T0[v193].(func(*base.Module, int32) int64)(m, v191)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L11
	} else {
		goto L71
	}
L71:
	;
	v196 = m.G0
	v198 = v196 - int32(16)
	m.G0 = v198
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v200 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	m.G0 = v198 + int32(16)
	F__Z20ddl_log_update_phaseP16st_ddl_log_stateh(m, l5, int32(3))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L11
	} else {
		goto L77
	}
L73:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 8))) = v194
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
	v208 = int32(8)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498796, 0, 4)))
	v218 = F_my_pwrite(m, v207, v198+v208, v208, base.I64_extend_i32_u(v204*v212+int32(34)), int32(20))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L11
	} else {
		goto L74
	}
L74:
	;
	if v218 != 0 {
		goto L72
	} else {
		goto L75
	}
L75:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
	v223 = F_my_sync(m, v221, int32(16))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L11
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
	if v232&int32(16) != 0 {
		v259 = v69
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547224, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v261, int64(32))
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
	if v265&int32(4) != 0 {
		goto L90
	} else {
		goto L91
	}
L79:
	;
	if base.Ui32(int32(3)) < base.Ui32(v70-int32(1)) {
		v259 = v69
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	switch v239 - int32(1) {
	case 0, 2:
		v259 = v69
		goto L78
	default:
		goto L81
	}
L81:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 192, 4)))
	if v242 == int32(3) {
		v259 = v242
		goto L78
	} else {
		goto L82
	}
L82:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 664, 4)))
	v246 = int32(7)
	if v242 == int32(2) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v251 = v246
	goto L85
L84:
	;
	v251 = int32(5)
	goto L85
L85:
	;
	if v70&int32(6) == int32(2) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v256 = v246
	goto L88
L87:
	;
	v256 = v251
	goto L88
L88:
	;
	F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m, v245, v256)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L11
	} else {
		goto L89
	}
L89:
	;
	v259 = v242
	goto L78
L90:
	;
	v274 = int32(0)
	goto L92
L91:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1882, 1))))
	v274 = base.B2i32(v269&int32(96) != int32(0))
	goto L92
L92:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v274)
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 596, 4)))
	v279 = m.T0[v278].(func(*base.Module, int32, int32, int32) int32)(m, v276, l3, l4)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L11
	} else {
		goto L93
	}
L93:
	;
	v281 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v281)
	if v279 != 0 {
		goto L16
	} else {
		goto L94
	}
L94:
	;
	v284 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, l0, l2, int32(42))
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L11
	} else {
		goto L95
	}
L95:
	;
	if v284 != 0 {
		goto L16
	} else {
		goto L96
	}
L96:
	;
	v286 = F__Z28backup_reset_alter_copy_lockP3THD(m, l0)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L11
	} else {
		goto L97
	}
L97:
	;
	if v286 != 0 {
		goto L16
	} else {
		goto L98
	}
L98:
	;
	v289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547236, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v289, int64(32))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 812, 4)))
	v296 = m.T0[v295].(func(*base.Module, int32) int32)(m, v293)
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L11
	} else {
		goto L99
	}
L99:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 10, 1))))
	if v298&int32(16) == int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v303 = F__ZL23notify_tabledef_changedP10TABLE_LIST(m, l1)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L11
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	goto L105
L103:
	;
	if v303 != 0 {
		goto L17
	} else {
		goto L104
	}
L104:
	;
	goto L102
L105:
	;
	goto L108
L107:
	;
	v424 = int32(m.ExcTag)
	v425 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	F__ZN8TR_tableD2Ev(m, v422)
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L11
	} else {
		goto L153
	}
L108:
	;
	v308 = F__ZN8TR_tableC2EP3THDb(m, v20+int32(24), l0, int32(1))
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v310 = int32(1)
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 24, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v311 != v312 {
		v381 = v310
		goto L113
	} else {
		goto L114
	}
L110:
	;
	v422 = v259
	goto L107
L111:
	;
	goto L109
L112:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v384 == int32(0) {
		v414 = v385
		goto L139
	} else {
		goto L140
	}
L113:
	;
	v384 = v381
	goto L112
L114:
	;
	if v311 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 20, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v316 = int32(0)
	if v311 == v316 {
		v340 = v316
		goto L119
	} else {
		goto L120
	}
L116:
	;
	goto L117
L117:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 32, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v343 != v344 {
		v381 = v310
		goto L113
	} else {
		goto L128
	}
L118:
	;
	if v340 != 0 {
		v381 = v310
		goto L113
	} else {
		goto L127
	}
L119:
	;
	goto L118
L120:
	;
	v321 = v314
	v322 = v315
	v323 = v311
	goto L121
L121:
	;
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))))
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))))
	if v327 == v328 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v340 = v327 - v328
	goto L119
L123:
	;
	v330 = int32(1)
	v335 = v323 - v330
	if v335 != 0 {
		v321 = v321 + v330
		v322 = v322 + v330
		v323 = v335
		goto L121
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	goto L122
L126:
	;
	v340 = v316
	goto L119
L127:
	;
	goto L117
L128:
	;
	v346 = int32(0)
	if v343 == v346 {
		v384 = v346
		goto L112
	} else {
		goto L129
	}
L129:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 28, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v351 = int32(0)
	if v343 == v351 {
		v375 = v351
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v381 = base.B2i32(v375 != int32(0))
	goto L113
L131:
	;
	goto L130
L132:
	;
	v356 = v349
	v357 = v350
	v358 = v343
	goto L133
L133:
	;
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))))
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
	if v362 == v363 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v375 = v362 - v363
	goto L131
L135:
	;
	v365 = int32(1)
	v370 = v358 - v365
	if v370 != 0 {
		v356 = v356 + v365
		v357 = v357 + v365
		v358 = v370
		goto L133
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	goto L134
L138:
	;
	v375 = v351
	goto L131
L139:
	;
	v417 = F__ZN7handler29ha_commit_inplace_alter_tableEP5TABLEP18Alter_inplace_infob(m, v414, l3, l4, int32(1))
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		v422 = v308
		goto L107
	} else {
		goto L152
	}
L140:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 112, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 80, 4)))
	if v389 == int32(0) {
		v414 = v385
		goto L139
	} else {
		goto L141
	}
L141:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = int64(0)
	v396 = m.T0[v389].(func(*base.Module, int32, int32) int64)(m, l0, v20+int32(16))
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		v422 = v308
		goto L107
	} else {
		goto L142
	}
L142:
	;
	if v396 != int64(0) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18630544, 0, 4)))
	if v401 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L144:
	;
	goto L145
L145:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v414 = v412
	goto L139
L146:
	;
	v405 = int32(0)
	F_my_error(m, int32(4133), v405, v405)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		v422 = v308
		goto L107
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8)))
	v410 = F__ZN8TR_table6updateEyy(m, v308, v409, v396)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		v422 = v308
		goto L107
	} else {
		goto L150
	}
L149:
	;
	goto L18
L150:
	;
	if v410 != 0 {
		goto L18
	} else {
		goto L151
	}
L151:
	;
	goto L145
L152:
	;
	goto L19
L153:
	;
	{
		m.ExcTag = uint32(v424)
		m.ExcVals[0] = uint64(v425)
		m.ExcPending = 1
	}
	goto L11
L154:
	;
	v575 = int32(1)
	goto L13
L155:
	;
	goto L18
L156:
	;
	goto L17
L157:
	;
	goto L16
L158:
	;
	if v140 != 0 {
		goto L14
	} else {
		goto L159
	}
L159:
	;
	v575 = int32(1)
	goto L13
L160:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	F__ZN10Alter_info32apply_statistics_deletes_renamesEP3THDP5TABLE(m, v460, l0, l2)
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L11
	} else {
		goto L161
	}
L161:
	;
	F__Z20ddl_log_update_phaseP16st_ddl_log_stateh(m, l5, int32(2))
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L11
	} else {
		goto L162
	}
L162:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 812, 4)))
	v470 = m.T0[v469].(func(*base.Module, int32) int32)(m, v467)
	mBase = m.M
	v471 = m.ExcPending
	if v471 != 0 {
		goto L11
	} else {
		goto L163
	}
L163:
	;
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 10, 1))))
	if v472&int32(16) != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v475 = F__ZL23notify_tabledef_changedP10TABLE_LIST(m, l1)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L11
	} else {
		goto L167
	}
L165:
	;
	v477 = int32(0)
	goto L166
L166:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	F__ZL36check_auto_increment_lower_than_nextP3THDPK14HA_CREATE_INFOP5TABLE(m, l0, v478, l2)
	mBase = m.M
	v480 = m.ExcPending
	if v480 != 0 {
		goto L11
	} else {
		goto L168
	}
L167:
	;
	v477 = v475
	goto L166
L168:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v482 = int32(42)
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 52, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 20, 4)))
	if v485 != v486 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v488 = v482
	goto L171
L170:
	;
	v488 = int32(2)
	goto L171
L171:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 44, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 12, 4)))
	if v489 != v490 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v492 = v482
	goto L174
L173:
	;
	v492 = v488
	goto L174
L174:
	;
	F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m, l0, v481, v492, int32(0))
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L11
	} else {
		goto L175
	}
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4))) = int32(0)
	v498 = int32(1)
	v500 = l7 + int32(44)
	v504 = l7 + int32(12)
	v506 = l7 + int32(36)
	v508 = l7 + int32(84)
	v510 = F__Z18mysql_rename_tableP10handlertonPK25st_mysql_const_lex_stringS3_S3_S3_PK34st_mysql_const_unsigned_lex_stringj(m, v68, v500, l7+int32(68), v504, v506, v508, int32(13))
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L11
	} else {
		goto L176
	}
L176:
	;
	if v510 != 0 {
		v575 = v498
		goto L13
	} else {
		goto L177
	}
L177:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 556, 4)))
	if v513 == int32(5) {
		v575 = v498
		goto L13
	} else {
		goto L178
	}
L178:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 44, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 12, 4)))
	if v516 != v517 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v522 = int32(20)
	v525 = l7 + int32(60)
	v527 = F__Z18mysql_rename_tableP10handlertonPK25st_mysql_const_lex_stringS3_S3_S3_PK34st_mysql_const_unsigned_lex_stringj(m, v68, v504, l7+v522, v500, v525, v508, v522)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L11
	} else {
		goto L182
	}
L180:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 52, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 20, 4)))
	if v519 != v520 {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v575 = v477
	goto L13
L182:
	;
	if v527 != 0 {
		v575 = v498
		goto L13
	} else {
		goto L183
	}
L183:
	;
	v529 = F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_(m, l0, l6, v504, v506, v500, v525)
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L11
	} else {
		goto L184
	}
L184:
	;
	if v529 != 0 {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v534 = F__Z18mysql_rename_tableP10handlertonPK25st_mysql_const_lex_stringS3_S3_S3_PK34st_mysql_const_unsigned_lex_stringj(m, v68, v500, v525, v504, v506, l7+int32(92), int32(84))
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L11
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	F__Z27rename_table_in_stat_tablesP3THDPK25st_mysql_const_lex_stringS3_S3_S3_(m, l0, v504, v506, v500, v525)
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L11
	} else {
		goto L190
	}
L188:
	;
	F__Z21ddl_log_disable_entryP16st_ddl_log_state(m, l5)
	mBase = m.M
	v537 = m.ExcPending
	if v537 != 0 {
		goto L11
	} else {
		goto L189
	}
L189:
	;
	v575 = v498
	goto L13
L190:
	;
	v575 = v477
	goto L13
L191:
	;
	v554 = v548
	goto L193
L192:
	;
	v554 = int32(2)
	goto L193
L193:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 44, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 12, 4)))
	if v555 != v556 {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v558 = v548
	goto L196
L195:
	;
	v558 = v554
	goto L196
L196:
	;
	F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m, l0, v547, v558, int32(0))
	mBase = m.M
	v561 = m.ExcPending
	if v561 != 0 {
		goto L11
	} else {
		goto L197
	}
L197:
	;
	v562 = int32(1)
	v564 = l0 + int32(10564)
	v566 = F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m, v564, l0, int32(0))
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L11
	} else {
		goto L198
	}
L198:
	;
	if v566 == int32(0) {
		v575 = v562
		goto L13
	} else {
		goto L199
	}
L199:
	;
	v570 = int32(0)
	F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m, v564, l0, v570, v570)
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L11
	} else {
		goto L200
	}
L200:
	;
	v575 = v562
	goto L13
}
func F__ZL25online_retry_drop_indexesP12dict_table_tP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	if v4&int32(16) != 0 {
		v8 = F__Z21innobase_trx_allocateP3THD(m, l1)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			F__Z21trx_start_for_ddl_lowP5trx_t(m, v8)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return
			} else {
				v12 = F__Z15lock_sys_tablesP5trx_t(m, v8)
				mBase = m.M
				v13 = m.ExcPending
				if v13 != 0 {
					return
				} else {
					if v12 == int32(0) {
						v18 = int32(0)
						v22 = base.AtomicRmwCmpxchg32(m, int32(18739648), v18, v18, int32(2147483647))
						if v22 != 0 {
							F__ZN10dict_sys_t9lock_waitEv(m)
							mBase = m.M
							v30 = m.ExcPending
							if v30 != 0 {
								return
							} else {
								v31 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1439, 1))) = uint8(v31)
								v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
								if v33&int32(16) != 0 {
									F__Z22row_merge_drop_indexesP5trx_tP12dict_table_tbPKS_(m, v8, l0, int32(1), int32(0))
									mBase = m.M
									v39 = m.ExcPending
									if v39 != 0 {
										return
									} else {
										F__ZL24commit_unlock_and_unlinkP5trx_t(m, v8)
										mBase = m.M
										v41 = m.ExcPending
										if v41 != 0 {
											return
										} else {
											F__ZN5trx_t4freeEv(m, v8)
											mBase = m.M
											v44 = m.ExcPending
											if v44 != 0 {
												return
											} else {
												return
											}
										}
									}
								} else {
									F__ZL24commit_unlock_and_unlinkP5trx_t(m, v8)
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										return
									} else {
										F__ZN5trx_t4freeEv(m, v8)
										mBase = m.M
										v44 = m.ExcPending
										if v44 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						} else {
							v31 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1439, 1))) = uint8(v31)
							v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
							if v33&int32(16) != 0 {
								F__Z22row_merge_drop_indexesP5trx_tP12dict_table_tbPKS_(m, v8, l0, int32(1), int32(0))
								mBase = m.M
								v39 = m.ExcPending
								if v39 != 0 {
									return
								} else {
									F__ZL24commit_unlock_and_unlinkP5trx_t(m, v8)
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										return
									} else {
										F__ZN5trx_t4freeEv(m, v8)
										mBase = m.M
										v44 = m.ExcPending
										if v44 != 0 {
											return
										} else {
											return
										}
									}
								}
							} else {
								F__ZL24commit_unlock_and_unlinkP5trx_t(m, v8)
								mBase = m.M
								v41 = m.ExcPending
								if v41 != 0 {
									return
								} else {
									F__ZN5trx_t4freeEv(m, v8)
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					} else {
						F__ZN5trx_t6commitEv(m, v8)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return
						} else {
							F__ZN5trx_t4freeEv(m, v8)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			}
		}
	} else {
		return
	}
}
func F__ZL25row_mysql_delay_if_neededv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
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
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v91 int64
	_ = v91
	var v94 int64
	_ = v94
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v131 int64
	_ = v131
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int64
	_ = v156
	var v160 int64
	_ = v160
	var v164 int64
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v196 int32
	_ = v196
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619020, 0, 4)))
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v9 + int32(16)
	return
L4:
	;
	v13 = int32(27744040)
	v16 = F___pthread_rwlock_tryrdlock(m, v13)
	mBase = m.M
	if v16 != int32(10) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v88 = int32(0)
	v89 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8)))))
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744256, 0, 8)))
	v94 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8)))))
	goto L32
L7:
	;
	goto L5
L8:
	;
	goto L7
L9:
	;
	v21 = int32(-100)
	goto L10
L10:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v23 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v36 = F___pthread_rwlock_tryrdlock(m, v13)
	mBase = m.M
	if v36 != int32(10) {
		goto L8
	} else {
		goto L18
	}
L12:
	;
	goto L11
L13:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v26 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v27 = base.AtomicFence(m)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v28 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v31 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v32 = base.AtomicFence(m)
	v34 = v21 + int32(2)
	if v34 != 0 {
		v21 = v34
		goto L10
	} else {
		goto L17
	}
L17:
	;
	goto L12
L18:
	;
	goto L19
L19:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v43 = int32(2147483647)
	if v42&v43 != v43 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L8
L21:
	;
	v78 = F___pthread_rwlock_tryrdlock(m, v13)
	mBase = m.M
	if v78 == int32(10) {
		goto L19
	} else {
		goto L31
	}
L22:
	;
	goto L23
L23:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v54 = base.AtomicRmwCmpxchg32(m, v13, int32(4), v50, v50+int32(1))
	if v50 != v54 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v56 = int32(-1)
	v58 = base.AtomicRmwCmpxchg32(m, v13, int32(0), v42, v56)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v61 = F___timedwait(m, v13, v56)
	mBase = m.M
	goto L26
L25:
	;
	goto L24
L26:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v69 = base.AtomicRmwCmpxchg32(m, v13, int32(4), v65, v65-int32(1))
	if v65 != v69 {
		goto L26
	} else {
		goto L28
	}
L27:
	;
	if v61 == int32(0) {
		goto L21
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	if v61 != int32(27) {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	goto L21
L31:
	;
	goto L20
L32:
	;
	goto L36
L33:
	;
	v131 = base.I64_div_u_s(v91, int64(5))
	if base.Ui64(v131) <= base.Ui64(int64(base.Ui64(v94-v89)>>(uint(int64(2))%64))) {
		goto L48
	} else {
		goto L49
	}
L35:
	;
	goto L33
L36:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v106 = int32(1)
	v110 = v105 & int32(2147483647)
	if v110 != v106 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v117 != 0 {
		goto L45
	} else {
		goto L46
	}
L38:
	;
	v113 = v105 - v106
	goto L40
L39:
	;
	v113 = int32(0)
	goto L40
L40:
	;
	if v110 != int32(2147483647) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v117 = v113
	goto L43
L42:
	;
	v117 = int32(0)
	goto L43
L43:
	;
	v119 = base.AtomicRmwCmpxchg32(m, v13, int32(0), v105, v117)
	if v119 != v105 {
		goto L36
	} else {
		goto L44
	}
L44:
	;
	goto L37
L45:
	;
	goto L35
L46:
	;
	v121 = int32(0)
	if base.B2i32(v104 == v121)&base.B2i32(v121 <= v105) != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	F___wasilibc_futex_wake_wasix(m, v13, v110)
	mBase = m.M
	goto L45
L48:
	;
	F__Z15buf_flush_aheadyb(m, v131+v89, int32(0))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	goto L53
L51:
	;
	return
L52:
	;
	goto L50
L53:
	;
	F__ZN11purge_sys_t18wake_if_not_activeEv(m)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L3
L55:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L51
	} else {
		goto L67
	}
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = base.I64_extend_i32_u(v12) * int64(1000)
	v152 = m.G0
	v154 = v152 - int32(16)
	m.G0 = v154
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(8))), 0, 8)))
	if v156 <= int64(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L54
L58:
	;
	m.G0 = v154 + int32(16)
	goto L57
L59:
	;
	v160 = base.I64_div_u_s(v156, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8))) = v160
	v164 = v160*int64(3294967296) + v156
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4))) = uint32(v164)
	v166 = m.G1
	goto L60
L60:
	;
	v172 = F_clock_nanosleep(m, v154)
	mBase = m.M
	if v172 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L58
L62:
	;
	v173 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v172
	v177 = int32(-1)
	goto L64
L63:
	;
	v177 = int32(0)
	goto L64
L64:
	;
	if v177 != int32(-1) {
		goto L58
	} else {
		goto L65
	}
L65:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	if v180 == int32(27) {
		goto L60
	} else {
		goto L66
	}
L66:
	;
	goto L61
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL25row_search_idx_cond_checkPhP14row_prebuilt_tPKhPKt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int64
	_ = v26
	var v28 int64
	_ = v28
	var v31 int64
	_ = v31
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int64
	_ = v141
	var v143 int64
	_ = v143
	var v146 int64
	_ = v146
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v162 int64
	_ = v162
	var v164 int64
	_ = v164
	var v167 int64
	_ = v167
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v201 int64
	_ = v201
	var v203 int64
	_ = v203
	var v206 int64
	_ = v206
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v222 int64
	_ = v222
	var v224 int64
	_ = v224
	var v227 int64
	_ = v227
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v243 int64
	_ = v243
	var v245 int64
	_ = v245
	var v248 int64
	_ = v248
	var v256 int32
	_ = v256
	var v267 int32
	_ = v267
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	if v11 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8704111), int32(4164))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L14
	} else {
		goto L63
	}
L2:
	;
	return v256
L3:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	if v39 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	v14 = int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	if v15 == int32(0) {
		v256 = v14
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v20 = int32(0)
	v21 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v20 <= v21 {
		goto L3
	} else {
		goto L9
	}
L7:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1080, 1))))
	if v18 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v256 = v14
	goto L2
L9:
	;
	v24 = int32(27566824)
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566824, 0, 8)))
	v28 = v26 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566824, 0, 8))) = v28
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566832, 0, 8)))
	if v26 < v31 {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566832, 0, 8))) = v28
	goto L3
L11:
	;
	F__ZL14mem_heap_emptyP16mem_block_info_t(m, v39)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 228, 4)))
	if v44 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	return int32(0)
L15:
	;
	goto L13
L16:
	;
	v45 = int32(0)
	v51 = v45
	v54 = v45
	v55 = v44
	goto L19
L17:
	;
	goto L18
L18:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	if v91 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L19:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v58 = v57 + v51
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(68))), 0, 4)))
	if v61 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(20))), 0, 4)))
	v68 = F__ZL25row_sel_store_mysql_fieldPhP14row_prebuilt_tPKhPK12dict_index_tPKtmPK17mysql_row_templ_t(m, l0, l1, l2, v64, l3, v67, v58)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L14
	} else {
		goto L24
	}
L22:
	;
	v75 = v55
	goto L23
L23:
	;
	v79 = v54 + int32(1)
	if base.Ui32(v79) < base.Ui32(v75) {
		v51 = v51 + int32(72)
		v54 = v79
		v55 = v75
		goto L19
	} else {
		goto L28
	}
L24:
	;
	if v68 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return int32(0)
L26:
	;
	goto L27
L27:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 228, 4)))
	v75 = v74
	goto L23
L28:
	;
	goto L20
L29:
	;
	v233 = int32(2)
	v235 = int32(0)
	v236 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567304), int32(0), 4)))))
	if v236&v233 == v235 {
		v256 = v233
		goto L2
	} else {
		goto L61
	}
L30:
	;
	v212 = int32(0)
	v215 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567304), int32(0), 4)))))
	if v215&int32(1) == v212 {
		v256 = v212
		goto L2
	} else {
		goto L59
	}
L31:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	if v99 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v94 = F_handler_index_cond_check(m, v91)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L14
	} else {
		goto L33
	}
L33:
	;
	switch v94 + int32(1) {
	case 0, 4:
		v256 = v94
		goto L2
	case 1:
		goto L30
	case 2:
		goto L31
	case 3:
		goto L29
	default:
		goto L1
	}
L34:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 19, 1))))
	if v175&int32(8) != 0 {
		goto L51
	} else {
		goto L52
	}
L35:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1080, 1))))
	if v102 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v105&int32(2) != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 32, 4)))
	v113 = v109&int32(1023) - int32(1)
	if v113 != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L39
L39:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	v129 = F_handler_rowid_filter_check(m, v128)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L14
	} else {
		goto L45
	}
L40:
	;
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v113<<(uint(int32(1))%32))), 4, 2))))
	v121 = v117 & int32(16383)
	goto L42
L41:
	;
	v121 = int32(0)
	goto L42
L42:
	;
	v122 = v121 + l2
	v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 2))) = uint16(v123)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v125
	goto L39
L43:
	;
	v152 = int32(2)
	v154 = int32(0)
	v155 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567304), int32(0), 4)))))
	if v155&v152 == v154 {
		v256 = v152
		goto L2
	} else {
		goto L48
	}
L44:
	;
	v131 = int32(0)
	v134 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567304), int32(0), 4)))))
	if v134&int32(1) == v131 {
		v256 = v131
		goto L2
	} else {
		goto L46
	}
L45:
	;
	switch v129 {
	case 0:
		goto L44
	case 1:
		goto L34
	case 2:
		goto L43
	default:
		v256 = v129
		goto L2
	}
L46:
	;
	v139 = int32(27566920)
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566920, 0, 8)))
	v143 = v141 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566920, 0, 8))) = v143
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566928, 0, 8)))
	if v141 < v146 {
		v256 = v131
		goto L2
	} else {
		goto L47
	}
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566928, 0, 8))) = v143
	return int32(0)
L48:
	;
	v160 = int32(27567016)
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27567016, 0, 8)))
	v164 = v162 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27567016, 0, 8))) = v164
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27567024, 0, 8)))
	if v162 < v167 {
		v256 = v152
		goto L2
	} else {
		goto L49
	}
L49:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27567024, 0, 8))) = v164
	return int32(2)
L50:
	;
	v191 = int32(1)
	v193 = int32(0)
	v194 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567304), int32(0), 4)))))
	if v194&int32(4) == v193 {
		v256 = v191
		goto L2
	} else {
		goto L57
	}
L51:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 24, 1))))
	if v178&int32(64) == int32(0) {
		goto L50
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v183 = int32(0)
	v186 = F__ZL23row_sel_store_mysql_recPhP14row_prebuilt_tPKhPK8dtuple_tbPK12dict_index_tPKt(m, l0, l1, l2, v183, v183, v174, l3)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L14
	} else {
		goto L55
	}
L54:
	;
	goto L53
L55:
	;
	if v186 == int32(0) {
		v256 = v183
		goto L2
	} else {
		goto L56
	}
L56:
	;
	goto L50
L57:
	;
	v199 = int32(27567112)
	v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27567112, 0, 8)))
	v203 = v201 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27567112, 0, 8))) = v203
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27567120, 0, 8)))
	if v201 < v206 {
		v256 = v191
		goto L2
	} else {
		goto L58
	}
L58:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27567120, 0, 8))) = v203
	return int32(1)
L59:
	;
	v220 = int32(27566920)
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566920, 0, 8)))
	v224 = v222 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566920, 0, 8))) = v224
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566928, 0, 8)))
	if v222 < v227 {
		v256 = v212
		goto L2
	} else {
		goto L60
	}
L60:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27566928, 0, 8))) = v224
	return int32(0)
L61:
	;
	v241 = int32(27567016)
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27567016, 0, 8)))
	v245 = v243 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27567016, 0, 8))) = v245
	v248 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27567024, 0, 8)))
	if v243 < v248 {
		v256 = v233
		goto L2
	} else {
		goto L62
	}
L62:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27567024, 0, 8))) = v245
	v256 = v233
	goto L2
L63:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}

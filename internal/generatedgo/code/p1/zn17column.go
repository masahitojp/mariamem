package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Column_definition22prepare_stage2_typelibEPKcjPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v172 int32
	_ = v172
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v17 = v14 - int32(1)
	if base.Ui32(v17) <= base.Ui32(int32(7)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v22 = v21 | l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 1))))
	if v25&int32(16) != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16063020, 1))))
	v21 = v20
	goto L4
L3:
	;
	v21 = int32(0)
	goto L4
L4:
	;
	goto L1
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v22 | int32(1)
	goto L7
L6:
	;
	goto L7
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v33 = m.G0
	v35 = v33 - int32(592)
	m.G0 = v35
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 8)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4)))
	v42 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 576, 4))) = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 568, 8))) = v40
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 560, 8))) = v39
	v48 = base.I32_wrap_i64(v39)
	if base.Ui32(v48) < base.Ui32(int32(2)) {
		v172 = v42
		goto L8
	} else {
		goto L9
	}
L8:
	;
	m.G0 = v35 + int32(592)
	return v172
L9:
	;
	v57 = v48
	v59 = v37
	v60 = v38
	goto L10
L10:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 568, 4)))
	v67 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 568, 4))) = v66 + v67
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 572, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 572, 4))) = v70 + v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 560, 4))) = v57 - int32(1)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v81 = F__Z10find_type2PK10st_typelibPKcmPcPK15charset_info_st(m, v35+int32(560), v79, v80, v24)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v172 = int32(0)
	goto L8
L12:
	;
	return int32(0)
L13:
	;
	if v81 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v85 = m.G1
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(372))), 0, 4)))
	goto L17
L15:
	;
	goto L16
L16:
	;
	v151 = int32(4)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 560, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v155) {
		v57 = v155
		v59 = v59 + v151
		v60 = v60 + v151
		goto L10
	} else {
		goto L26
	}
L17:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	base.MemoryFill(m, v35+int32(36), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 556, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 552, 4))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 548, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4))) = int32(16060348)
	v99 = m.G1
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(372))), 0, 4)))
	goto L18
L18:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 1882, 1))))
	if v103&int32(96) != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4)))
	m.T0[v111].(func(*base.Module, int32, int32))(m, v35+int32(584), v35+int32(32))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L12
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2516, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 1164, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4)))
	m.T0[v133].(func(*base.Module, int32, int32))(m, v35+int32(584), v35+int32(32))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L12
	} else {
		goto L24
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = l1
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 584, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4))) = v116
	F_my_error(m, int32(1291), int32(0), v35+int32(16))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	v172 = int32(1)
	goto L8
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = l1
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 584, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v138
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v88, int32(0), int32(1291), v127, v35)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L12
	} else {
		goto L25
	}
L25:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v144 + int32(1)
	goto L16
L26:
	;
	goto L11
}
func F__ZN17Column_definition27set_charset_collation_attrsEP8Sql_usedRK24Charset_collation_map_stRK45Lex_exact_charset_extended_collation_attrs_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v13 != int32(1) {
		v75 = v12
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v75
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v87 == int32(4) {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	if int32(0) < v16 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v65 | int32(16)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v75 = v69
	goto L1
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v26 = v16 - int32(1)
	v28 = int32(0)
	goto L7
L5:
	;
	goto L6
L6:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v61 | int32(16)
	v75 = v12
	goto L1
L7:
	;
	v35 = int32(base.Ui32(v26+v28) >> (uint(int32(1)) % 32))
	v38 = l2 + v35<<(uint(int32(3))%32)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v40 == v19 {
		goto L3
	} else {
		goto L9
	}
L8:
	;
	goto L6
L9:
	;
	v44 = base.B2i32(base.Ui32(v40) < base.Ui32(v19))
	if base.Ui32(v40) < base.Ui32(v19) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v45 = v35 + int32(1)
	goto L12
L11:
	;
	v45 = v28
	goto L12
L12:
	;
	if base.Ui32(v40) < base.Ui32(v19) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v48 = v26
	goto L15
L14:
	;
	v48 = v35 - int32(1)
	goto L15
L15:
	;
	if v45 <= v48 {
		v26 = v48
		v28 = v45
		goto L7
	} else {
		goto L16
	}
L16:
	;
	goto L8
L17:
	;
	v90 = int32(131072)
	goto L19
L18:
	;
	v90 = int32(0)
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v82&int32(-131073) | v90
	return
}

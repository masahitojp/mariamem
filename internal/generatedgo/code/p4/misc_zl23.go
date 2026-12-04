package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL23binlog_close_connectionP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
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
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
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
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471048, 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v5<<(uint(int32(5))%32))), 7552, 4)))
	goto L1
L1:
	;
	v10 = m.G0
	goto L2
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 396, 4)))
	if v11 == int32(-1) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L24
L4:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L22
	} else {
		goto L23
	}
L5:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 448, 4)))
	if v41 != 0 {
		goto L17
	} else {
		goto L18
	}
L6:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27402766, 0, 1))))
	if v15 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v19 = int32(8749734)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129040, 0, 4)))
	if base.Ui32(v21) <= base.Ui32(v11) {
		v36 = v19
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v39 = F_unlink(m, v36)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L4
	} else {
		goto L16
	}
L9:
	;
	goto L8
L10:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
	v27 = v24 + v11<<(uint(int32(3))%32)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v28 == int32(0) {
		v36 = v19
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if int32(0) <= v11 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v33 != 0 {
		v36 = v28
		goto L9
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v36 = int32(8793401)
	goto L9
L15:
	;
	goto L14
L16:
	;
	goto L5
L17:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 204, 4)))
	m.T0[v44].(func(*base.Module, int32))(m, v41)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L4
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	F_close_cached_file(m, v9+int32(272))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	goto L3
L22:
	;
	return int32(0)
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4)))
	if v60 == int32(-1) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	F_my_free(m, v9)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L22
	} else {
		goto L45
	}
L26:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L22
	} else {
		goto L44
	}
L27:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 184, 4)))
	if v90 != 0 {
		goto L39
	} else {
		goto L40
	}
L28:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27402766, 0, 1))))
	if v64 != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v68 = int32(8749734)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129040, 0, 4)))
	if base.Ui32(v70) <= base.Ui32(v60) {
		v85 = v68
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v88 = F_unlink(m, v85)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L26
	} else {
		goto L38
	}
L31:
	;
	goto L30
L32:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
	v76 = v73 + v60<<(uint(int32(3))%32)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	if v77 == int32(0) {
		v85 = v68
		goto L31
	} else {
		goto L33
	}
L33:
	;
	if int32(0) <= v60 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	if v82 != 0 {
		v85 = v77
		goto L31
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v85 = int32(8793401)
	goto L31
L37:
	;
	goto L36
L38:
	;
	goto L27
L39:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 204, 4)))
	m.T0[v93].(func(*base.Module, int32))(m, v90)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L26
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	F_close_cached_file(m, v9+int32(8))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L26
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	goto L25
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	return int32(0)
}
func F__ZL23check_net_buffer_lengthP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(12))), 0, 4)))
	if v12 != int32(2) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(8763379)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v15
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8753880)
		F_my_error(m, int32(1621), int32(0), v8)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			m.G0 = v8 + int32(32)
			return base.B2i32(v12 != int32(2))
		}
	} else {
		v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
		v29 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27403192, 0, 4))))
		if v27 <= v29 {
			m.G0 = v8 + int32(32)
			return base.B2i32(v12 != int32(2))
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2832, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(8590020)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(8455100)
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1708), v33, v8+int32(16))
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				m.G0 = v8 + int32(32)
				return base.B2i32(v12 != int32(2))
			}
		}
	}
}
func F__ZL23find_field_in_item_listP5FieldPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = v6
	v9 = v5
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 396, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if v36 != 0 {
		v8 = v36
		v9 = v35
		goto L4
	} else {
		goto L14
	}
L7:
	;
	return int32(0)
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v13)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if v19 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 396, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 152, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 144, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, v25, l0)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	if v28 == int32(0) {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	return int32(1)
L14:
	;
	goto L5
}
func F__ZL23is_part_of_a_key_prefixPK13Field_longstr(m *base.Module, l0 int32) int32 {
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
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
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 644, 4)))
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 260, 4)))
	v14 = int32(0)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v21 = v11 + v14*int32(120)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 2))))
	v26 = v23
	v28 = v22
	goto L9
L7:
	;
	goto L8
L8:
	;
	v54 = v14 + int32(1)
	if v54 != v10 {
		v14 = v54
		goto L4
	} else {
		goto L15
	}
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 100, 2))))
	if v33 != v24 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	v45 = v28 - int32(1)
	if v45 != 0 {
		v26 = v26 + int32(28)
		v28 = v45
		goto L9
	} else {
		goto L14
	}
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(12))), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v37 == v38 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	return int32(1)
L14:
	;
	goto L10
L15:
	;
	goto L5
}
func F__ZL23process_inner_relationsP3THDP9table_posPjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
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
	var v105 int32
	_ = v105
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v202 int32
	_ = v202
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v259 int32
	_ = v259
	v5 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(352)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v18 == v5 {
		v259 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(352)
	return v259
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v22 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v27 = v22
	v31 = v21
	goto L6
L4:
	;
	goto L5
L5:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	if v80 == int32(0) {
		v259 = v5
		goto L1
	} else {
		goto L20
	}
L6:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 1))))
	if v36 == int32(1) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L5
L8:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	if v65 != 0 {
		v27 = v65
		v31 = v64
		goto L6
	} else {
		goto L19
	}
L9:
	;
	v40 = F__ZL20check_directed_cycleP3THDP9table_posS2_jj(m, l0, v27, v27, int32(0), l3)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v52
	if v52 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	return int32(0)
L13:
	;
	if v40 == int32(0) {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v47 = int32(0)
	F_my_error(m, int32(4232), v47, v47)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v259 = int32(1)
	goto L1
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v27
	goto L18
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v27
	v56 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 1))) = uint8(v56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = l1
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v59 + v56
	goto L8
L19:
	;
	goto L7
L20:
	;
	v90 = v80
	v95 = v79
	goto L21
L21:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 53, 1))))
	if v96 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v259 = v5
	goto L1
L23:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	if v249 != 0 {
		v90 = v249
		v95 = v248
		goto L21
	} else {
		goto L55
	}
L24:
	;
	v98 = F__Z19check_stack_overrunP3THDlPh(m, l0, int32(16000))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L12
	} else {
		goto L26
	}
L25:
	;
	v259 = int32(1)
	goto L1
L26:
	;
	if v98 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v100 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 53, 1))) = uint8(v100)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 28, 4)))
	if v102 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v216 = F__ZL23process_inner_relationsP3THDP9table_posPjj(m, l0, v90, l2, l3)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L12
	} else {
		goto L53
	}
L29:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 20, 4)))
	v116 = v105
	goto L30
L30:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4)))
	if v119 == int32(0) {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 52, 1))))
	if v122 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v129 = v90
	goto L36
L34:
	;
	goto L35
L35:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v116 = v202
	goto L30
L36:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	if v138 == l1 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = v176
	if v176 != 0 {
		goto L48
	} else {
		goto L49
	}
L38:
	;
	goto L37
L39:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 48, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 48, 4)))
	if v140 <= v141 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v149 = v129 + int32(20)
	goto L41
L41:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
	if v138 != v159 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v159 == int32(0) {
		v129 = v138
		goto L36
	} else {
		goto L47
	}
L43:
	;
	if v159 != 0 {
		v149 = v158
		goto L41
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	goto L45
L47:
	;
	goto L38
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4))) = v119
	goto L50
L49:
	;
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = v119
	v180 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 52, 1))) = uint8(v180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4))) = v138
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v183 + v180
	v187 = F__ZL23process_inner_relationsP3THDP9table_posPjj(m, l0, v119, l2, l3)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L12
	} else {
		goto L51
	}
L51:
	;
	if v187 != 0 {
		goto L25
	} else {
		goto L52
	}
L52:
	;
	goto L35
L53:
	;
	if v216 == int32(0) {
		goto L23
	} else {
		goto L54
	}
L54:
	;
	v259 = int32(1)
	goto L1
L55:
	;
	goto L22
}
func F__ZL23trx_roll_count_callbackP21rw_trx_hash_element_tP27trx_roll_count_callback_arg(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v30 int32
	_ = v30
	v7 = l0 + int32(12)
	v8 = F___pthread_mutex_lock(m, v7)
	mBase = m.M
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v12 == int32(0) {
	} else {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1424, 1))))
		if v15 != int32(1) {
		} else {
			v19 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v12, int32(112), 4)))))
			if v19 != int32(2) {
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v22 + int32(1)
				v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
				v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1512, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v26 + v27
			}
		}
	}
	v30 = F___pthread_mutex_unlock(m, v7)
	mBase = m.M
	return int32(0)
}

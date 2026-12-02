package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20Count_distinct_fieldD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16836156)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v5 != 0 {
		F__ZN6UniqueD2Ev(m, v5)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			return l0
		}
	} else {
		return l0
	}
}
func F__ZN20Frame_range_n_bottomD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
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
	var v24 int32
	_ = v24
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(17023216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17023720)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v10 != int32(18584248) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v14 = v10
	goto L4
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(17023368)
	goto L13
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	m.T0[v20].(func(*base.Module, int32))(m, v17)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	if v18 != int32(18584248) {
		v14 = v18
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
	return l0
L13:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v37 != 0 {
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
	v54 = m.ExcPending
	if v54 != 0 {
		goto L9
	} else {
		goto L23
	}
L16:
	;
	F_my_free(m, v37)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v40 == int32(0) {
		goto L12
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	F_end_slave_io_cache(m, v40)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	F_my_free(m, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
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
}
func F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int64
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v12&int32(4) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(48)
	return
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2420, 4)))
	v19 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))))
	v20 = F__Z27set_statement_var_if_existsP3THDPKcmy(m, v16, int32(8433479), int32(17), v19)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	F__ZN15Lex_select_lock6set_toEP13st_select_lex(m, l0+int32(4), l1)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L5
	} else {
		goto L10
	}
L5:
	;
	return
L6:
	;
	if v20 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v24 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))))
	v25 = F__Z27set_statement_var_if_existsP3THDPKcmy(m, v16, int32(8433472), int32(24), v24)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	if v25 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	goto L4
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 440, 4))) = v32
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 432, 8))) = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v36 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v37 == int32(4) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v108 != 0 {
		goto L32
	} else {
		goto L33
	}
L14:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v60 != 0 {
		goto L22
	} else {
		goto L23
	}
L15:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 576, 4)))
	if v40 == int32(0) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	if v37 == int32(1) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 1))))
	if v45&int32(32) == int32(0) {
		goto L14
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(8719562)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = int32(8746918)
	F_my_error(m, int32(1221), int32(0), v10+int32(32))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L5
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	goto L1
L22:
	;
	v67 = v60
	goto L25
L23:
	;
	v87 = v36
	goto L24
L24:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 396, 4))) = v92
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 400, 4))) = v94
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
	if v92 != 0 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v72 = int64(4294967768)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = v72
	v81 = m.T0[v75].(func(*base.Module, int32, int32, int32, int32) int32)(m, v71, v10+int32(24), l1+int32(44), int32(0))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L5
	} else {
		goto L27
	}
L26:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v87 = v84
	goto L24
L27:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v83 != 0 {
		v67 = v83
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v99 = v96
	goto L31
L30:
	;
	v99 = l1 + int32(400)
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 404, 4))) = v99
	goto L13
L32:
	;
	v109 = int64(4294967768)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v109
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v109
	v120 = m.T0[v112].(func(*base.Module, int32, int32, int32, int32) int32)(m, v108, v10+int32(16), l1+int32(44), int32(0))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L5
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v123 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L34
L36:
	;
	v124 = int64(4294967768)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8))) = v124
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v124
	v135 = m.T0[v127].(func(*base.Module, int32, int32, int32, int32) int32)(m, v123, v10+int32(8), l1+int32(44), int32(0))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L5
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4))) = v138 | int32(4)
	goto L1
L39:
	;
	goto L38
}
func F__ZN20Show_explain_requestD0Ev(m *base.Module, l0 int32) {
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
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16835284)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v5 == int32(1) {
		v8 = m.G0
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if l0 == int32(0) {
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v24 == int32(0) {
				} else {
					v28 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			return
		}
	} else {
		if l0 == int32(0) {
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v24 == int32(0) {
			} else {
				v28 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
func F__ZN20select_value_catcher9send_dataER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = int32(0)
	v11 = v7
	v12 = v6
	goto L4
L2:
	;
	goto L3
L3:
	;
	v39 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v39)
	return int32(0)
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v10)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 868, 4)))
	m.T0[v18].(func(*base.Module, int32, int32))(m, v16, v11)
	mBase = m.M
	v22 = m.ExcPending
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
	return int32(0)
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v10)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 876, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	if v33 != 0 {
		v10 = v10 + int32(4)
		v11 = v33
		v12 = v32
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}
func F__ZN21Discovered_table_list8add_fileEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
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
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(208)
	m.G0 = v8
	v10 = int32(8573955)
	goto L4
L1:
	;
	m.G0 = v8 + int32(208)
	return v132
L2:
	;
	if v54 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L4:
	;
	goto L5
L5:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v17 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	v54 = v51 - v53
	goto L2
L7:
	;
	v49 = v10
	v51 = int32(0)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v25 = l1 + int32(1)
	v26 = v10
	v27 = int32(3)
	v28 = v17
	goto L11
L10:
	;
	v49 = v45
	v51 = v47
	goto L6
L11:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v28 != v30 {
		v45 = v26
		v47 = v28
		goto L10
	} else {
		goto L13
	}
L12:
	;
	v45 = v39
	v47 = int32(0)
	goto L10
L13:
	;
	if v30 == int32(0) {
		v45 = v26
		v47 = v28
		goto L10
	} else {
		goto L14
	}
L14:
	;
	if v27 == int32(0) {
		v45 = v26
		v47 = v28
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v36 = int32(1)
	v39 = v26 + v36
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v40 != 0 {
		v25 = v25 + v36
		v26 = v39
		v27 = v27 - v36
		v28 = v40
		goto L11
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v63&int32(1) == int32(0) {
		v132 = v3
		goto L1
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v68 = int32(8707736)
	goto L23
L20:
	;
	goto L19
L21:
	;
	if v109-v111 == int32(0) {
		v132 = v3
		goto L1
	} else {
		goto L36
	}
L23:
	;
	goto L24
L24:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v75 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 1))))
	goto L21
L26:
	;
	v107 = v68
	v109 = int32(0)
	goto L25
L27:
	;
	goto L28
L28:
	;
	v83 = l1 + int32(1)
	v84 = v68
	v85 = int32(7)
	v86 = v75
	goto L30
L29:
	;
	v107 = v103
	v109 = v105
	goto L25
L30:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v86 != v88 {
		v103 = v84
		v105 = v86
		goto L29
	} else {
		goto L32
	}
L31:
	;
	v103 = v97
	v105 = int32(0)
	goto L29
L32:
	;
	if v88 == int32(0) {
		v103 = v84
		v105 = v86
		goto L29
	} else {
		goto L33
	}
L33:
	;
	if v85 == int32(0) {
		v103 = v84
		v105 = v86
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v94 = int32(1)
	v97 = v84 + v94
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	if v98 != 0 {
		v83 = v83 + v94
		v84 = v97
		v85 = v85 - v94
		v86 = v98
		goto L30
	} else {
		goto L35
	}
L35:
	;
	goto L31
L36:
	;
	v124 = F__Z21filename_to_tablenamePKcPcmb(m, l1, v8, int32(202), base.B2i32(v54 == int32(0)))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	return int32(0)
L38:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v130 = m.T0[v129].(func(*base.Module, int32, int32, int32) int32)(m, l0, v8, v124)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v132 = v130
	goto L1
}
func F__ZN21Gis_multi_line_string18init_from_opresultEP6StringPKcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v16 = int32(4)
	v17 = l1 + v16
	v20 = F__ZN13Binary_string7reserveEmm(m, v17, v16, int32(512))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v98
L2:
	;
	return int32(0)
L3:
	;
	if v20 != 0 {
		v98 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v25)), 0, 4))) = int32(0)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v29 + int32(4)
	if l3 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v98 = int32(0)
	goto L1
L6:
	;
	v33 = l2
	v36 = l3
	v38 = v5
	goto L9
L7:
	;
	v83 = l2
	v88 = v5
	goto L8
L8:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v14)), 0, 4))) = v88
	v98 = v83 - l2
	goto L1
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(16764476)
	v46 = F__ZN13Binary_string7reserveEmm(m, v17, int32(5), int32(512))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L2
	} else {
		goto L11
	}
L10:
	;
	v83 = v81
	v88 = v80
	goto L8
L11:
	;
	if v46 != 0 {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v49 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v48 + v49
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v52)), 0, 1))) = uint8(v49)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v57)), 0, 4))) = int32(2)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v62 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v61 + v62
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v12+v62, v33+v62, int32(-1), v49, l1)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v76 = v73 + int32(4)
	if v76 == int32(0) {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v80 = v38 + int32(1)
	v81 = v33 + v76
	v82 = v36 - v76
	if v82 != 0 {
		v33 = v81
		v36 = v82
		v38 = v80
		goto L9
	} else {
		goto L15
	}
L15:
	;
	goto L10
}
func F__ZN21Json_schema_max_items14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(8477997)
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
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8477997)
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
func F__ZN21Json_schema_reference14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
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
	var v38 int64
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519724)
	v14, v14__h = 0x0, 0x0
	v15 = int32(12)
	base.Simd_p_v128_store(m, v10, v15, v14, v14__h)
	v17 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v17)
	v22 = F__ZN13Binary_string10real_allocEm(m, v10+v15, v17)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		v29 = F__ZN6String6appendEPKcm(m, v10+int32(8), l4, l5-l4)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			v37 = int32(m.ExcTag)
			v38 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
			if v41 == int32(1) {
				v44 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v44)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
				F_my_free(m, v46)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v37)
						m.ExcVals[0] = uint64(v38)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v37)
					m.ExcVals[0] = uint64(v38)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v31
			F_my_error(m, int32(4194), int32(0), v10)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v37 = int32(m.ExcTag)
				v38 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
				if v41 == int32(1) {
					v44 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v44)
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					F_my_free(m, v46)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v37)
							m.ExcVals[0] = uint64(v38)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v37)
						m.ExcVals[0] = uint64(v38)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
				if v56 == int32(1) {
					v59 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v59)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					F_my_free(m, v61)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 + int32(32)
						return int32(1)
					}
				} else {
					m.G0 = v10 + int32(32)
					return int32(1)
				}
			}
		}
	}
}
func F__ZN21Partition_read_cursorC2EP3THDP10SQL_I_ListI8st_orderE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17023216)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = l0 + int32(56)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = m.G0
	v23 = v18
	goto L4
L2:
	;
	goto L3
L3:
	;
	return l0
L4:
	;
	goto L6
L5:
	;
	goto L3
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v29 = F__Z15new_Cached_itemP3THDP4Itemb(m, l1, v27, int32(1))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L12
L8:
	;
	v31 = int32(m.ExcTag)
	v32 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v35 = F__ZN16Rowid_seq_cursorD2Ev(m, l0)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	{
		m.ExcTag = uint32(v31)
		m.ExcVals[0] = uint64(v32)
		m.ExcPending = 1
	}
	goto L10
L12:
	;
	v40 = m.G1
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(372))), 0, 4)))
	goto L15
L13:
	;
	if v45 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L10
	} else {
		goto L17
	}
L15:
	;
	v45 = F_thd_alloc(m, v43, int32(8))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	goto L13
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v70 != 0 {
		v23 = v70
		goto L4
	} else {
		goto L22
	}
L19:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = int32(0)
	goto L18
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = int32(18584248)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v45
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v64
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v66 + int32(1)
	goto L18
L22:
	;
	goto L5
}
func F__ZN21handler_binlog_readerD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16873732)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	F_my_free(m, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v3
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
		return l0
	}
}
func F__ZN22Append_block_log_event13get_data_sizeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	return v2 + int32(4)
}
func F__ZN22Append_block_log_event5writeEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v18 = F__ZN9Log_event12write_headerEP16Log_event_writerm(m, l0, l1, v15+int32(4))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 != 0 {
			v83 = int32(1)
			m.G0 = v10 + int32(16)
			return v83
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			if v22 != 0 {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				v27 = F_crc32_z(m, v23, v10+int32(12), int32(4))
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v27
			} else {
			}
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v30 = int32(1)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v34 = l1 + v31>>(uint(v30)%32)
			if v31&v30 != 0 {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v29)), 0, 4)))
				v43 = v42
			} else {
				v43 = v29
			}
			v44 = m.T0[v43].(func(*base.Module, int32, int32, int32) int32)(m, v34, v10+int32(12), int32(4))
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				if v44 != 0 {
					v83 = v30
					m.G0 = v10 + int32(16)
					return v83
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
					if v46 == int32(0) {
						v74 = F__ZN16Log_event_writer12write_footerEv(m, l1)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							v83 = base.B2i32(v74 != int32(0))
							m.G0 = v10 + int32(16)
							return v83
						}
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						if v50 != 0 {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
							v52 = F_crc32_z(m, v51, v49, v46)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v52
						} else {
						}
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v56 = int32(1)
						v58 = l1 + v55>>(uint(v56)%32)
						if v55&v56 != 0 {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v54)), 0, 4)))
							v64 = v63
						} else {
							v64 = v54
						}
						v65 = m.T0[v64].(func(*base.Module, int32, int32, int32) int32)(m, v58, v49, v46)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							if v65 == int32(0) {
								v74 = F__ZN16Log_event_writer12write_footerEv(m, l1)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									v83 = base.B2i32(v74 != int32(0))
									m.G0 = v10 + int32(16)
									return v83
								}
							} else {
								v83 = int32(1)
								m.G0 = v10 + int32(16)
								return v83
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN22Gcalc_poly_transporter13complete_polyEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v2
	return v2
}
func F__ZN22Partial_rows_log_event13get_type_codeEv(m *base.Module, l0 int32) int32 {
	return int32(172)
}
func F__ZN22Partial_rows_log_event15write_data_bodyEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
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
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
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
	var v52 int32
	_ = v52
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
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	if v10 == int64(0) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, v13)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v20 = F__ZN9Log_event12write_headerEP16Log_event_writerm(m, v13, l1, v16)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, v22, l1)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
					v28 = F__ZN14Rows_log_event24write_data_body_metadataEP16Log_event_writer(m, v27, l1)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
						v32 = v30
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 164, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 160, 4)))
						if v10 == v9 {
							v40 = v34 - v35
						} else {
							v40 = base.I32_wrap_i64(v9 - v10)
						}
						if v40 == int32(0) {
							return int32(0)
						} else {
							v46 = v35 + base.I32_wrap_i64(v32)
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							if v47 != 0 {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
								v49 = F_crc32_z(m, v48, v46, v40)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v49
							} else {
							}
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v52 = int32(1)
							v54 = l1 + v51>>(uint(v52)%32)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v51&v52 != 0 {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v55)), 0, 4)))
								v61 = v60
							} else {
								v61 = v55
							}
							v62 = m.T0[v61].(func(*base.Module, int32, int32, int32) int32)(m, v54, v46, v40)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
								return int32(0)
							} else {
								return base.B2i32(v62 != int32(0))
							}
						}
					}
				}
			}
		}
	} else {
		v32 = v10
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 164, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 160, 4)))
		if v10 == v9 {
			v40 = v34 - v35
		} else {
			v40 = base.I32_wrap_i64(v9 - v10)
		}
		if v40 == int32(0) {
			return int32(0)
		} else {
			v46 = v35 + base.I32_wrap_i64(v32)
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			if v47 != 0 {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				v49 = F_crc32_z(m, v48, v46, v40)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v49
			} else {
			}
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v52 = int32(1)
			v54 = l1 + v51>>(uint(v52)%32)
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v51&v52 != 0 {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v55)), 0, 4)))
				v61 = v60
			} else {
				v61 = v55
			}
			v62 = m.T0[v61].(func(*base.Module, int32, int32, int32) int32)(m, v54, v46, v40)
			mBase = m.M
			v63 = m.ExcPending
			if v63 != 0 {
				return int32(0)
			} else {
				return base.B2i32(v62 != int32(0))
			}
		}
	}
}
func F__ZN22select_union_recursive19create_result_tableEP3THDP4ListI4ItemEbyPK25st_mysql_const_lex_stringbbbj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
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
	var v69 int32
	_ = v69
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	v7 = l6
	v11 = int32(0)
	v13 = l0 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4))) = v11
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 8))) = int64(0)
	v18, v18__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(80), v18, v18__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 113, 2))) = uint16(v11)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 109, 2))) = uint16(v11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = int32(8642653)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 161, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = l9
	v36 = int32(1)
	v43 = F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb(m, l1, v13, l2, int32(0), l3, v36, l4, int64(-1), int32(16784352), l7^v36, l8)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v43
		if v43 == int32(0) {
			v106 = v36
			return v106
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 8))) = int64(0)
			if l7 != 0 {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 340, 4)))
				v57 = m.T0[v56].(func(*base.Module, int32, int32) int32)(m, v53, int32(14))
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 340, 4)))
					v64 = m.T0[v63].(func(*base.Module, int32, int32) int32)(m, v60, int32(25))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						v68 = l0 + int32(184)
						v69 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 72, 4))) = v69
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 64, 8))) = int64(0)
						v73, v73__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v68, int32(80), v73, v73__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 104, 4))) = v69
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 96, 4))) = int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 113, 2))) = uint16(v69)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 109, 2))) = uint16(v69)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 4))) = int32(8642653)
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 297, 1))) = uint8(v7)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v86
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v86
						v90 = int32(1)
						v91 = int32(0)
						v97 = F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb(m, l1, v68, l2, v91, v91, v90, l4, int64(-1), int32(16784352), v90, l8)
						mBase = m.M
						v98 = m.ExcPending
						if v98 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v97
							if v97 == int32(0) {
								v106 = v90
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 72, 8))) = int64(0)
								v106 = int32(0)
							}
							return v106
						}
					}
				}
			} else {
				v68 = l0 + int32(184)
				v69 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 72, 4))) = v69
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 64, 8))) = int64(0)
				v73, v73__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v68, int32(80), v73, v73__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 104, 4))) = v69
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 96, 4))) = int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 113, 2))) = uint16(v69)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 109, 2))) = uint16(v69)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 4))) = int32(8642653)
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 297, 1))) = uint8(v7)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v86
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v86
				v90 = int32(1)
				v91 = int32(0)
				v97 = F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb(m, l1, v68, l2, v91, v91, v90, l4, int64(-1), int32(16784352), v90, l8)
				mBase = m.M
				v98 = m.ExcPending
				if v98 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v97
					if v97 == int32(0) {
						v106 = v90
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 72, 8))) = int64(0)
						v106 = int32(0)
					}
					return v106
				}
			}
		}
	}
}
func F__ZN22select_union_recursiveD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	v7 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16841104)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	if v10 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16840844)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v57 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10-int32(4))), 0, 4)))
	if v15 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v21 = v15 * int32(76)
	goto L4
L4:
	;
	v26 = v21 + v10
	v28 = v26 - int32(12)
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if v29 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	v32 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v32)
	goto L9
L7:
	;
	goto L8
L8:
	;
	v48 = v21 - int32(76)
	if v48 != 0 {
		v21 = v48
		goto L4
	} else {
		goto L15
	}
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26-int32(28))), 0, 4)))
	F_my_free(m, v36)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	goto L5
L16:
	;
	return l0
L17:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57-int32(4))), 0, 4)))
	if v62 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v68 = v62 * int32(76)
	goto L19
L19:
	;
	v73 = v68 + v57
	v75 = v73 - int32(12)
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	if v76 == int32(1) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L16
L21:
	;
	v79 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v79)
	goto L24
L22:
	;
	goto L23
L23:
	;
	v93 = v68 - int32(76)
	if v93 != 0 {
		v68 = v93
		goto L19
	} else {
		goto L29
	}
L24:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73-int32(28))), 0, 4)))
	F_my_free(m, v83)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L13
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	goto L20
}
func F__ZN23Annotate_rows_log_event15write_data_bodyEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v6 == int32(0) {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		if v12 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			v14 = F_crc32_z(m, v13, v11, v6)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v14
		} else {
		}
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v17 = int32(1)
		v19 = l1 + v16>>(uint(v17)%32)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v16&v17 != 0 {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v20)), 0, 4)))
			v26 = v25
		} else {
			v26 = v20
		}
		v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, v19, v11, v6)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v27 != int32(0))
		}
	}
}
func F__ZN23Field_datetime_with_dec7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int64
	_ = v102
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 428, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32, int32, int32) int32)(m, l0, v9+int32(12), int32(0))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		v22 = v20 + int32(1)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		if v23 != 0 {
			v26 = base.B2i32(base.Ui32(v22) <= base.Ui32(v23))
		} else {
			v26 = int32(0)
		}
		if v26 != 0 {
			v32 = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v32
			v35 = v9 + int32(12)
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
			v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))))
			v41 = int32(45)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 1))) = uint8(v41)
			v43 = int32(100)
			v44 = base.I32_div_u_s(v40, v43)
			v47 = int32(1)
			v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44&int32(255)<<(uint(v47)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 2))) = uint16(v49)
			v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v40-v44*v43)&int32(65535)<<(uint(v47)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 2))) = uint16(v58)
			v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 7, 1))) = uint8(v41)
			v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60<<(uint(v47)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 5, 2))) = uint16(v65)
			v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 1))))
			v68 = int32(32)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10, 1))) = uint8(v68)
			v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(v47)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 2))) = uint16(v72)
			v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 1))))
			v75 = int32(58)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 13, 1))) = uint8(v75)
			v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(v47)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 11, 2))) = uint16(v79)
			if v37 == int32(39) {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
				if v85 != 0 {
					v86 = int32(6)
				} else {
					v86 = int32(0)
				}
				v87 = v86
			} else {
				v87 = v37
			}
			v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))))
			v89 = int32(58)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 1))) = uint8(v89)
			v91 = int32(1)
			v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88<<(uint(v91)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 14, 2))) = uint16(v93)
			v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 1))))
			v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95<<(uint(v91)%32))), 16017632, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 17, 2))) = uint16(v98)
			if v87 != 0 {
				v100 = int32(46)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 19, 1))) = uint8(v100)
				v102 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))))
				v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v87)<<(uint(int32(3))%32))), 18548192, 8)))
				v108 = base.I64_div_s(v102, v107)
				v112 = F_fmt_usec(m, base.I32_wrap_i64(v108), v36+int32(20), v87)
				mBase = m.M
				v115 = v112
			} else {
				v115 = v36 + int32(19)
			}
			v116 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v116)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
			m.G0 = v9 + int32(48)
			return l1
		} else {
			v29 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), v22)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				v32 = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v32
				v35 = v9 + int32(12)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
				v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))))
				v41 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 1))) = uint8(v41)
				v43 = int32(100)
				v44 = base.I32_div_u_s(v40, v43)
				v47 = int32(1)
				v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44&int32(255)<<(uint(v47)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 2))) = uint16(v49)
				v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v40-v44*v43)&int32(65535)<<(uint(v47)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 2))) = uint16(v58)
				v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 7, 1))) = uint8(v41)
				v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60<<(uint(v47)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 5, 2))) = uint16(v65)
				v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 1))))
				v68 = int32(32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 10, 1))) = uint8(v68)
				v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(v47)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 2))) = uint16(v72)
				v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 1))))
				v75 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 13, 1))) = uint8(v75)
				v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(v47)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 11, 2))) = uint16(v79)
				if v37 == int32(39) {
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
					if v85 != 0 {
						v86 = int32(6)
					} else {
						v86 = int32(0)
					}
					v87 = v86
				} else {
					v87 = v37
				}
				v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))))
				v89 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 1))) = uint8(v89)
				v91 = int32(1)
				v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88<<(uint(v91)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 14, 2))) = uint16(v93)
				v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 1))))
				v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95<<(uint(v91)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 17, 2))) = uint16(v98)
				if v87 != 0 {
					v100 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 19, 1))) = uint8(v100)
					v102 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))))
					v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v87)<<(uint(int32(3))%32))), 18548192, 8)))
					v108 = base.I64_div_s(v102, v107)
					v112 = F_fmt_usec(m, base.I32_wrap_i64(v108), v36+int32(20), v87)
					mBase = m.M
					v115 = v112
				} else {
					v115 = v36 + int32(19)
				}
				v116 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))) = uint8(v116)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
				m.G0 = v9 + int32(48)
				return l1
			}
		}
	}
}
func F__ZN24Log_to_csv_event_handler11log_generalEP3THD11my_hrtime_tPKcmyS4_mS4_mPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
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
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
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
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v117 int64
	_ = v117
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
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
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int64
	_ = v145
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
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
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
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v373 int32
	_ = v373
	var v382 int32
	_ = v382
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	v12 = int32(0)
	v17, v17__h = 0x0, 0x0
	v20 = m.G0
	v22 = v20 - int32(1904)
	m.G0 = v22
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1104, 8))) = int64(0)
	base.Simd_p_v128_store(m, v22, int32(1088), v17, v17__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1272, 4))) = v12
	base.Simd_p_v128_store(m, v22, int32(604), v17, v17__h)
	base.Simd_p_v128_store(m, v22, int32(620), v17, v17__h)
	base.Simd_p_v128_store(m, v22, int32(964), v17, v17__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1264, 4))) = int32(18584248)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 1))) = uint8(v12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4))) = int32(16749760)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 52, 4))) = v12
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	base.MemoryFill(m, v22+int32(584), v12, int32(1304))
	v53 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1162, 1))) = uint8(v53)
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630456, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 604, 8))) = v56
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630464, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 628, 8))) = v59
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 612, 8))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1140, 4))) = int32(8)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v22+int32(1340), int32(2), base.I32_wrap_i64(v56), base.I32_wrap_i64(v59), int32(4), v53, int32(8595233), int32(2687))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v78 = v22 - int32(-64)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	if v80 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v87 = F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup(m, l1, v22+int32(584), v22+int32(16))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L1
	} else {
		goto L12
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v80
	goto L6
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v78
	goto L3
L7:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v402&int32(-3) | v47&int32(2)
	m.G0 = v22 + int32(1904)
	return v396
L8:
	;
	F__Z15close_log_tableP3THDP18Open_tables_backup(m, l1, v22+int32(16))
	mBase = m.M
	v382 = m.ExcPending
	if v382 != 0 {
		goto L1
	} else {
		goto L73
	}
L9:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	v344 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 352, 4))) = v344
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 404, 4))) = v344
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 644, 4)))
	v350 = m.T0[v349].(func(*base.Module, int32) int32)(m, v343)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L1
	} else {
		goto L69
	}
L10:
	;
	v342 = int32(0)
	goto L9
L11:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v304 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L12:
	;
	if v87 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v298 = int32(8639840)
	v299 = v12
	goto L11
L14:
	;
	goto L15
L15:
	;
	v92 = int32(8531651)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 340, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32, int32) int32)(m, v93, int32(36))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if v97 != 0 {
		v298 = v92
		v299 = v12
		goto L11
	} else {
		goto L17
	}
L17:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	v101 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v99, int32(0))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	if v101 != 0 {
		v298 = v92
		v299 = v12
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 128, 4))) = v103
	v105 = int32(1)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 588, 4)))
	if base.Ui32(v107) < base.Ui32(int32(6)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v298 = int32(8644921)
	v299 = v105
	goto L11
L21:
	;
	goto L22
L22:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v113 = int64(1000000)
	v114 = base.I64_div_u_s(l2, v113)
	v117 = l2 - v114*v113
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1896, 4))) = uint32(v117)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1888, 8))) = base.I64_extend32_s(v114)
	v121 = int32(8876841)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 84, 4)))
	v127 = m.T0[v126].(func(*base.Module, int32, int32, int32) int32)(m, v112, v22+int32(1888), int32(6))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	if v127 != 0 {
		v298 = v121
		v299 = v105
		goto L11
	} else {
		goto L24
	}
L24:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 48, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32, int32, int32, int32) int32)(m, v130, l3, l4, l10)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L1
	} else {
		goto L25
	}
L25:
	;
	if v133 != 0 {
		v298 = v121
		v299 = v105
		goto L11
	} else {
		goto L26
	}
L26:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 72, 4)))
	v140 = m.T0[v139].(func(*base.Module, int32, int64, int32) int32)(m, v136, l5, int32(1))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	if v140 != 0 {
		v298 = v121
		v299 = v105
		goto L11
	} else {
		goto L28
	}
L28:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 12, 4)))
	v145 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27401232, 0, 4))))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 72, 4)))
	v149 = m.T0[v148].(func(*base.Module, int32, int64, int32) int32)(m, v143, v145, int32(1))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	if v149 != 0 {
		v298 = v121
		v299 = v105
		goto L11
	} else {
		goto L30
	}
L30:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 16, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 48, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32, int32, int32, int32) int32)(m, v152, l6, l7, l10)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	if v155 != 0 {
		v298 = v121
		v299 = v105
		goto L11
	} else {
		goto L32
	}
L32:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 20, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 96, 4))) = v159 | int32(65536)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 20, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 48, 4)))
	v167 = m.T0[v166].(func(*base.Module, int32, int32, int32, int32) int32)(m, v164, l8, l9, l10)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L1
	} else {
		goto L33
	}
L33:
	;
	if v167 < int32(0) {
		v298 = v121
		v299 = v105
		goto L11
	} else {
		goto L34
	}
L34:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 8, 4)))
	if v173 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 102, 1))))
	v178 = v174 & (v175 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))) = uint8(v178)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v181 = v180
	goto L37
L36:
	;
	v181 = v171
	goto L37
L37:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 8, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 8, 4)))
	if v183 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 102, 1))))
	v188 = v184 & (v185 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))) = uint8(v188)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v191 = v190
	goto L40
L39:
	;
	v191 = v181
	goto L40
L40:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 12, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
	if v193 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))))
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 102, 1))))
	v198 = v194 & (v195 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))) = uint8(v198)
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v201 = v200
	goto L43
L42:
	;
	v201 = v191
	goto L43
L43:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 16, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 8, 4)))
	if v203 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 102, 1))))
	v208 = v204 & (v205 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))) = uint8(v208)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v211 = v210
	goto L46
L45:
	;
	v211 = v201
	goto L46
L46:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 20, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4)))
	if v213 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))))
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 102, 1))))
	v218 = v214 & (v215 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))) = uint8(v218)
	goto L49
L48:
	;
	goto L49
L49:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 588, 4)))
	if base.Ui32(int32(7)) <= base.Ui32(v221) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v226 = int32(6)
	v239 = int32(24)
	goto L53
L51:
	;
	goto L52
L52:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 36, 4)))
	v280 = F__ZN7handler12ha_write_rowEPKh(m, v278, v279)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L1
	} else {
		goto L57
	}
L53:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v239)), 0, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 200, 4)))
	v250 = m.T0[v249].(func(*base.Module, int32) int32)(m, v247)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L1
	} else {
		goto L55
	}
L54:
	;
	goto L52
L55:
	;
	v255 = v226 + int32(1)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 588, 4)))
	if base.Ui32(v255) < base.Ui32(v257) {
		v226 = v255
		v239 = v239 + int32(4)
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	if v280 == int32(0) {
		goto L10
	} else {
		goto L58
	}
L58:
	;
	v298 = int32(8661214)
	v299 = v105
	goto L11
L59:
	;
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 1))))
	if v309 != 0 {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L61
L61:
	;
	if v299 != 0 {
		v342 = int32(1)
		goto L9
	} else {
		goto L66
	}
L62:
	;
	v310 = v22 + int32(72)
	goto L64
L63:
	;
	v310 = v298
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v310
	F__Z15sql_print_errorPKcz(m, int32(8514745), v22)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L1
	} else {
		goto L65
	}
L65:
	;
	goto L61
L66:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v317
	goto L67
L67:
	;
	v319 = int32(1)
	if v87 == int32(0) {
		v396 = v319
		goto L7
	} else {
		goto L68
	}
L68:
	;
	v373 = v319
	goto L8
L69:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	F__ZN7handler25ha_release_auto_incrementEv(m, v352)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v356
	goto L71
L71:
	;
	if v87 == int32(0) {
		v396 = v342
		goto L7
	} else {
		goto L72
	}
L72:
	;
	v373 = v342
	goto L8
L73:
	;
	v396 = v373
	goto L7
}
func F__ZN24Log_to_csv_event_handler8log_slowEP3THD11my_hrtime_tPKcmyybS4_m(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v38 int32
	_ = v38
	var v42 int64
	_ = v42
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v91 int64
	_ = v91
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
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
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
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
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int64
	_ = v154
	var v155 int64
	_ = v155
	var v158 int64
	_ = v158
	var v162 int32
	_ = v162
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
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int64
	_ = v268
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
	var v276 int64
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int64
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int64
	_ = v338
	var v340 int64
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int64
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
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int64
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int64
	_ = v405
	var v406 int64
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v488 int32
	_ = v488
	var v494 int32
	_ = v494
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	v11 = int32(0)
	v14 = int64(0)
	v17, v17__h = 0x0, 0x0
	v19 = m.G0
	v21 = v19 - int32(1936)
	m.G0 = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1136, 8))) = v14
	base.Simd_p_v128_store(m, v21, int32(1120), v17, v17__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1304, 4))) = v11
	base.Simd_p_v128_store(m, v21, int32(636), v17, v17__h)
	base.Simd_p_v128_store(m, v21, int32(652), v17, v17__h)
	base.Simd_p_v128_store(m, v21, int32(996), v17, v17__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1316, 4))) = v11
	v38 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1296, 4))) = v38
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1884, 8))) = v14
	v42 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1876, 8))) = v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1868, 8))) = v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1836, 8))) = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1828, 8))) = v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1820, 8))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1388, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1372, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1308, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1300, 4))) = v21 + int32(1296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1312, 4))) = v21 + int32(1308)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 1))) = uint8(v11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = int32(16749760)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 100, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v11
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	v75 = v21 + int32(96)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	if v77 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	base.MemoryFill(m, v21+int32(616), int32(0), int32(1304))
	v85 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1194, 1))) = uint8(v85)
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630456, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 636, 8))) = v88
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630472, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 660, 8))) = v91
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 644, 8))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1172, 4))) = int32(8)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v21+int32(1372), int32(2), base.I32_wrap_i64(v88), base.I32_wrap_i64(v91), int32(4), v85, int32(8595233), int32(2687))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4))) = v77
	goto L4
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v75
	goto L1
L5:
	;
	return int32(0)
L6:
	;
	v109 = int64(1000000)
	v110 = base.I64_div_u_s(l6, v109)
	v112 = base.I64_div_u_s(l5, v109)
	v117 = F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup(m, l1, v21+int32(616), v21+int32(48))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L5
	} else {
		goto L13
	}
L7:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v503&int32(-3) | v73&int32(2)
	m.G0 = v21 + int32(1936)
	return v500
L8:
	;
	F__Z15close_log_tableP3THDP18Open_tables_backup(m, l1, v21+int32(48))
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L5
	} else {
		goto L100
	}
L9:
	;
	v480 = int32(1)
	if v117 == int32(0) {
		v500 = v480
		goto L7
	} else {
		goto L99
	}
L10:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v469 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 352, 4))) = v469
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 404, 4))) = v469
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 644, 4)))
	v475 = m.T0[v474].(func(*base.Module, int32) int32)(m, v468)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L5
	} else {
		goto L97
	}
L11:
	;
	v467 = int32(0)
	goto L10
L12:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v444 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L13:
	;
	if v117 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v123
	goto L17
L15:
	;
	goto L16
L16:
	;
	v125 = int32(8531651)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 340, 4)))
	v130 = m.T0[v129].(func(*base.Module, int32, int32) int32)(m, v126, int32(36))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L5
	} else {
		goto L20
	}
L17:
	;
	v440 = v11
	v441 = int32(8639840)
	goto L12
L18:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 36, 4)))
	v427 = F__ZN7handler12ha_write_rowEPKh(m, v425, v426)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L5
	} else {
		goto L84
	}
L19:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v423
	goto L83
L20:
	;
	if v130 != 0 {
		v418 = v11
		v419 = v125
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v134 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v132, int32(0))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	if v134 != 0 {
		v418 = v11
		v419 = v125
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4))) = v136
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 424, 4)))
	if v139 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 36, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 288, 4)))
	base.MemoryCopy(m, v140, v141, v139)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v143 = int32(1)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 588, 4)))
	if base.Ui32(v145) < base.Ui32(int32(13)) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v150
	goto L30
L28:
	;
	goto L29
L29:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v154 = int64(1000000)
	v155 = base.I64_div_u_s(l2, v154)
	v158 = l2 - v155*v154
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1928, 4))) = uint32(v158)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1920, 8))) = base.I64_extend32_s(v155)
	v162 = int32(8876841)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 84, 4)))
	v168 = m.T0[v167].(func(*base.Module, int32, int32, int32) int32)(m, v153, v21+int32(1920), int32(6))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L5
	} else {
		goto L31
	}
L30:
	;
	v440 = v143
	v441 = int32(8644921)
	goto L12
L31:
	;
	if v168 != 0 {
		v418 = v143
		v419 = v162
		goto L19
	} else {
		goto L32
	}
L32:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 48, 4)))
	v174 = m.T0[v173].(func(*base.Module, int32, int32, int32, int32) int32)(m, v171, l3, l4, v72)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L5
	} else {
		goto L33
	}
L33:
	;
	if v174 != 0 {
		v418 = v143
		v419 = v162
		goto L19
	} else {
		goto L34
	}
L34:
	;
	v176 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 1))) = uint8(v176)
	v179 = v21 + int32(12)
	if base.Ui64(int64(3020399000000)) <= base.Ui64(l5) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v184 = int32(3020399)
	goto L37
L36:
	;
	v184 = base.I32_wrap_i64(v112)
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 24, 4))) = base.I32_wrap_i64(l5 - v112*int64(1000000))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 32, 4))) = int32(2)
	v196 = int32(3600)
	v197 = base.I32_div_u_s(v184, v196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 12, 4))) = v197
	v201 = v184 - v197*v196
	v202 = int32(65535)
	v204 = int32(60)
	v205 = base.I32_div_u_s(v201&v202, v204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16, 4))) = v205
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 20, 4))) = (v201 - v205*v204) & v202
	goto L38
L38:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 80, 4)))
	v220 = m.T0[v219].(func(*base.Module, int32, int32, int32) int32)(m, v214, v21+int32(12), int32(6))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L5
	} else {
		goto L39
	}
L39:
	;
	if v220 != 0 {
		v418 = v143
		v419 = v162
		goto L19
	} else {
		goto L40
	}
L40:
	;
	v223 = v21 + int32(12)
	if base.Ui64(int64(3020399000000)) <= base.Ui64(l6) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v228 = int32(3020399)
	goto L43
L42:
	;
	v228 = base.I32_wrap_i64(v110)
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 24, 4))) = base.I32_wrap_i64(l6 - v110*int64(1000000))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 32, 4))) = int32(2)
	v240 = int32(3600)
	v241 = base.I32_div_u_s(v228, v240)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 12, 4))) = v241
	v245 = v228 - v241*v240
	v246 = int32(65535)
	v248 = int32(60)
	v249 = base.I32_div_u_s(v245&v246, v248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 16, 4))) = v249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 20, 4))) = (v245 - v249*v248) & v246
	goto L44
L44:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 12, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 80, 4)))
	v264 = m.T0[v263].(func(*base.Module, int32, int32, int32) int32)(m, v258, v21+int32(12), int32(6))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L5
	} else {
		goto L45
	}
L45:
	;
	if v264 != 0 {
		v418 = v143
		v419 = v162
		goto L19
	} else {
		goto L46
	}
L46:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 16, 4)))
	v268 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10080, 8)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 72, 4)))
	v272 = m.T0[v271].(func(*base.Module, int32, int64, int32) int32)(m, v267, v268, int32(1))
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L5
	} else {
		goto L47
	}
L47:
	;
	if v272 != 0 {
		v418 = v143
		v419 = v162
		goto L19
	} else {
		goto L48
	}
L48:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 20, 4)))
	v276 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10096, 8)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 72, 4)))
	v280 = m.T0[v279].(func(*base.Module, int32, int64, int32) int32)(m, v275, v276, int32(1))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L5
	} else {
		goto L49
	}
L49:
	;
	if v280 != 0 {
		v418 = v143
		v419 = v162
		goto L19
	} else {
		goto L50
	}
L50:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	if v283 == int32(0) {
		v305 = v282
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v307 = int32(1)
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10016, 1))))
	if v308 != v307 {
		v331 = v305
		goto L56
	} else {
		goto L57
	}
L52:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 24, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 48, 4)))
	v290 = m.T0[v289].(func(*base.Module, int32, int32, int32, int32) int32)(m, v286, v283, v287, v72)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L5
	} else {
		goto L53
	}
L53:
	;
	if v290 != 0 {
		v418 = v143
		v419 = v162
		goto L19
	} else {
		goto L54
	}
L54:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 24, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 8, 4)))
	if v294 == int32(0) {
		v305 = v292
		goto L51
	} else {
		goto L55
	}
L55:
	;
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 1))))
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 102, 1))))
	v301 = v297 & (v298 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 1))) = uint8(v301)
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v305 = v303
	goto L51
L56:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10032, 4)))
	if v333 == int32(0) {
		v360 = v331
		goto L61
	} else {
		goto L62
	}
L57:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 28, 4)))
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10000, 8)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 72, 4)))
	v316 = m.T0[v315].(func(*base.Module, int32, int64, int32) int32)(m, v311, v312, int32(1))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L5
	} else {
		goto L58
	}
L58:
	;
	if v316 != 0 {
		v418 = v307
		v419 = v162
		goto L19
	} else {
		goto L59
	}
L59:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 28, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 8, 4)))
	if v320 == int32(0) {
		v331 = v318
		goto L56
	} else {
		goto L60
	}
L60:
	;
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))))
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 102, 1))))
	v327 = v323 & (v324 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))) = uint8(v327)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v331 = v329
	goto L56
L61:
	;
	v363 = int32(1)
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 36, 4)))
	v366 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27401232, 0, 4))))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 72, 4)))
	v370 = m.T0[v369].(func(*base.Module, int32, int64, int32) int32)(m, v364, v366, v363)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L5
	} else {
		goto L69
	}
L62:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 32, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10020, 4)))
	if v337 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v338 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 8)))
	v340 = v338
	goto L65
L64:
	;
	v340 = int64(0)
	goto L65
L65:
	;
	v341 = int32(1)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 72, 4)))
	v345 = m.T0[v344].(func(*base.Module, int32, int64, int32) int32)(m, v336, v340, v341)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L5
	} else {
		goto L66
	}
L66:
	;
	if v345 != 0 {
		v418 = v341
		v419 = v162
		goto L19
	} else {
		goto L67
	}
L67:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 32, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 8, 4)))
	if v349 == int32(0) {
		v360 = v347
		goto L61
	} else {
		goto L68
	}
L68:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 102, 1))))
	v356 = v352 & (v353 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))) = uint8(v356)
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v360 = v358
	goto L61
L69:
	;
	if v370 != 0 {
		v418 = v363
		v419 = v162
		goto L19
	} else {
		goto L70
	}
L70:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 36, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 8, 4)))
	if v374 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 1))))
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 102, 1))))
	v379 = v375 & (v376 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 1))) = uint8(v379)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v382 = v381
	goto L73
L72:
	;
	v382 = v372
	goto L73
L73:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 40, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 48, 4)))
	v386 = m.T0[v385].(func(*base.Module, int32, int32, int32, int32) int32)(m, v383, l8, l9, v72)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L5
	} else {
		goto L74
	}
L74:
	;
	if v386 < int32(0) {
		v418 = v363
		v419 = v162
		goto L19
	} else {
		goto L75
	}
L75:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 44, 4)))
	v392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10312, 8)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 72, 4)))
	v396 = m.T0[v395].(func(*base.Module, int32, int64, int32) int32)(m, v391, v392, int32(1))
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L5
	} else {
		goto L76
	}
L76:
	;
	if v396 != 0 {
		v418 = v363
		v419 = v162
		goto L19
	} else {
		goto L77
	}
L77:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 116, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 48, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 556, 4)))
	if v402 == int32(1) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 536, 8)))
	v406 = v405
	goto L80
L79:
	;
	v406 = int64(0)
	goto L80
L80:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 72, 4)))
	v410 = m.T0[v409].(func(*base.Module, int32, int64, int32) int32)(m, v400, v406, int32(1))
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L5
	} else {
		goto L81
	}
L81:
	;
	if v410 == int32(0) {
		goto L18
	} else {
		goto L82
	}
L82:
	;
	v418 = v363
	v419 = v162
	goto L19
L83:
	;
	v440 = v418
	v441 = v419
	goto L12
L84:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v430
	goto L85
L85:
	;
	if v427 == int32(0) {
		goto L11
	} else {
		goto L86
	}
L86:
	;
	v440 = int32(1)
	v441 = int32(8661214)
	goto L12
L87:
	;
	v467 = int32(1)
	goto L10
L88:
	;
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 1))))
	if v449 != 0 {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	goto L90
L90:
	;
	if v440 == int32(0) {
		goto L9
	} else {
		goto L96
	}
L91:
	;
	v450 = v21 + int32(104)
	goto L93
L92:
	;
	v450 = v441
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v450
	F__Z15sql_print_errorPKcz(m, int32(8514707), v21)
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L5
	} else {
		goto L94
	}
L94:
	;
	if v440 != 0 {
		goto L87
	} else {
		goto L95
	}
L95:
	;
	goto L9
L96:
	;
	goto L87
L97:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	F__ZN7handler25ha_release_auto_incrementEv(m, v477)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L5
	} else {
		goto L98
	}
L98:
	;
	v488 = v467
	goto L8
L99:
	;
	v488 = v480
	goto L8
L100:
	;
	v500 = v488
	goto L7
}
func F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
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
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int64
	_ = v229
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v360 int64
	_ = v360
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v377 int64
	_ = v377
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v393 int64
	_ = v393
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v409 int64
	_ = v409
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v425 int64
	_ = v425
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v441 int64
	_ = v441
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v458 int64
	_ = v458
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v475 int64
	_ = v475
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v491 int64
	_ = v491
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v506 int64
	_ = v506
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v522 int64
	_ = v522
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v539 int64
	_ = v539
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v556 int64
	_ = v556
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v572 int64
	_ = v572
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v587 int64
	_ = v587
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v603 int64
	_ = v603
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v620 int64
	_ = v620
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v637 int64
	_ = v637
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v653 int64
	_ = v653
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v669 int64
	_ = v669
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v686 int64
	_ = v686
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v703 int64
	_ = v703
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v720 int64
	_ = v720
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v737 int64
	_ = v737
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v754 int64
	_ = v754
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v770 int64
	_ = v770
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v785 int64
	_ = v785
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v800 int64
	_ = v800
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v816 int64
	_ = v816
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v833 int64
	_ = v833
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v849 int64
	_ = v849
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v865 int64
	_ = v865
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v881 int64
	_ = v881
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v896 int64
	_ = v896
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v912 int64
	_ = v912
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v928 int64
	_ = v928
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v944 int64
	_ = v944
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v960 int64
	_ = v960
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v975 int64
	_ = v975
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v990 int64
	_ = v990
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1003 int32
	_ = v1003
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1019 int32
	_ = v1019
	var v1024 int32
	_ = v1024
	var v1033 int32
	_ = v1033
	var v1036 int32
	_ = v1036
	var v1043 int32
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1075 int32
	_ = v1075
	var v1084 int32
	_ = v1084
	var v1089 int64
	_ = v1089
	var v1091 int32
	_ = v1091
	var v1096 int32
	_ = v1096
	var v1106 int32
	_ = v1106
	var v1108 int32
	_ = v1108
	var v1118 int32
	_ = v1118
	var v1124 int32
	_ = v1124
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1141 int32
	_ = v1141
	var v1150 int32
	_ = v1150
	var v1154 int32
	_ = v1154
	var v1163 int32
	_ = v1163
	var v1174 int32
	_ = v1174
	var v1182 int32
	_ = v1182
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1197 int32
	_ = v1197
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1214 int32
	_ = v1214
	var v1217 int32
	_ = v1217
	var v1219 int32
	_ = v1219
	var v1229 int32
	_ = v1229
	var v1234 int32
	_ = v1234
	var v1237 int32
	_ = v1237
	var v1239 int32
	_ = v1239
	var v1247 int32
	_ = v1247
	var v1250 int32
	_ = v1250
	var v1252 int32
	_ = v1252
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1266 int32
	_ = v1266
	var v1269 int32
	_ = v1269
	var v1271 int32
	_ = v1271
	var v1281 int32
	_ = v1281
	var v1286 int32
	_ = v1286
	var v1289 int32
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1303 int32
	_ = v1303
	var v1308 int32
	_ = v1308
	var v1320 int32
	_ = v1320
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v19) <= base.Ui32(v18) {
		v50 = v18
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v19) <= base.Ui32(v50) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v25 = v18
	goto L3
L3:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4)))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v36)), 1, 1))))
	if v38&int32(8) == int32(0) {
		v50 = v25
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v50 = v44
	goto L1
L5:
	;
	v44 = v25 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v44
	if v44 != v19 {
		v25 = v44
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	m.G0 = v16 + int32(16)
	return
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(8589934592)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
	goto L7
L9:
	;
	goto L10
L10:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if base.B2i32(v64 != int32(96))&base.B2i32(v64 != int32(34)) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 104, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 88, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32, int32, int32) int32)(m, v72, v50, v19)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	goto L13
L13:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 88, 4)))
	if v240 == int32(1) {
		goto L58
	} else {
		goto L59
	}
L14:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v223 + v224
	if base.Ui32(int32(3)) <= base.Ui32(v224) {
		goto L54
	} else {
		goto L55
	}
L15:
	;
	return
L16:
	;
	if v75 <= int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = int64(0)
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 1))))
	v83 = v81 & int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 1))) = uint8(v83)
	goto L14
L18:
	;
	goto L19
L19:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v86 = v50 + v75
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 104, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 88, 4)))
	v89 = m.T0[v88].(func(*base.Module, int32, int32, int32) int32)(m, v85, v86, v19)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	if int32(0) < v89 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v100 = v75
	v102 = v89
	v105 = v4
	v108 = v86
	goto L24
L22:
	;
	goto L23
L23:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = int64(0)
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 1))))
	v208 = v206 & int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 1))) = uint8(v208)
	goto L14
L24:
	;
	v110 = v100 + v102
	v111 = v102 + v108
	if v102 != v75 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L23
L26:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 104, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 88, 4)))
	v187 = m.T0[v186].(func(*base.Module, int32, int32, int32) int32)(m, v184, v182, v19)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L15
	} else {
		goto L52
	}
L27:
	;
	v180 = v110
	v181 = base.B2i32(v102 != int32(1))
	v182 = v111
	goto L26
L28:
	;
	v113 = int32(0)
	if v75 == v113 {
		v137 = v113
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v137 != 0 {
		goto L27
	} else {
		goto L38
	}
L30:
	;
	goto L29
L31:
	;
	v118 = v50
	v119 = v108
	v120 = v75
	goto L32
L32:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	if v124 == v125 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v137 = v124 - v125
	goto L30
L34:
	;
	v127 = int32(1)
	v132 = v120 - v127
	if v132 != 0 {
		v118 = v118 + v127
		v119 = v119 + v127
		v120 = v132
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	v137 = v113
	goto L30
L38:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 104, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 88, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32, int32, int32) int32)(m, v140, v111, v19)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L15
	} else {
		goto L40
	}
L39:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 1))) = uint8(v105)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v50
	goto L14
L40:
	;
	if v143 != v75 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v146 = int32(0)
	if v75 == v146 {
		v170 = v146
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v170 != 0 {
		goto L39
	} else {
		goto L51
	}
L43:
	;
	goto L42
L44:
	;
	v151 = v50
	v152 = v111
	v153 = v75
	goto L45
L45:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))))
	if v157 == v158 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v170 = v157 - v158
	goto L43
L47:
	;
	v160 = int32(1)
	v165 = v153 - v160
	if v165 != 0 {
		v151 = v151 + v160
		v152 = v152 + v160
		v153 = v165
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
	v170 = v146
	goto L43
L51:
	;
	v180 = v110 + v75
	v181 = base.B2i32(v75 != int32(1)) | int32(2)
	v182 = v75 + v111
	goto L26
L52:
	;
	if int32(0) < v187 {
		v100 = v180
		v102 = v187
		v105 = v181 | v105
		v108 = v182
		goto L24
	} else {
		goto L53
	}
L53:
	;
	goto L25
L54:
	;
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v229
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(105)
	goto L7
L55:
	;
	goto L56
L56:
	;
	v233 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v233
	goto L7
L57:
	;
	v346 = v336 + v337
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v346
	if v337 != 0 {
		goto L78
	} else {
		goto L79
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v50
	v244 = v19 - v50
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 76, 4)))
	v251 = int32(0)
	v252 = v4
	goto L62
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v50
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 76, 4)))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+v64)), 0, 1))))
	if v279 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v272
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 1))) = uint8(v273)
	v336 = v50
	v337 = v272
	v338 = v273
	goto L57
L62:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v251)), 0, 1))))
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v261)), 0, 1))))
	if v263 == int32(0) {
		v272 = v251
		v273 = v252
		goto L61
	} else {
		goto L64
	}
L63:
	;
	v272 = v244
	v273 = v268
	goto L61
L64:
	;
	v268 = int32(base.Ui32(v261)>>(uint(int32(7))%32)) | v252
	v270 = v251 + int32(1)
	if v244 != v270 {
		v251 = v270
		v252 = v268
		goto L62
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 1))) = uint8(v323)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v322
	v336 = v321
	v337 = v322
	v338 = v323
	goto L57
L67:
	;
	v321 = v50
	v322 = int32(0)
	v323 = v4
	goto L66
L68:
	;
	goto L69
L69:
	;
	v287 = v50
	v288 = int32(0)
	v289 = v4
	v293 = v239
	goto L70
L70:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 104, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 88, 4)))
	v299 = m.T0[v298].(func(*base.Module, int32, int32, int32) int32)(m, v293, v287, v19)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L15
	} else {
		goto L72
	}
L71:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v321 = v317
	v322 = v314
	v323 = v315
	goto L66
L72:
	;
	if int32(0) < v299 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v303 = v288 + v299
	v306 = v289 | base.B2i32(v299 != int32(1))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 76, 4)))
	v309 = v287 + v299
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))))
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v310)), 0, 1))))
	if v312 != 0 {
		v287 = v309
		v288 = v303
		v289 = v306
		v293 = v307
		goto L70
	} else {
		goto L76
	}
L74:
	;
	v314 = v288
	v315 = v289
	goto L75
L75:
	;
	goto L71
L76:
	;
	v314 = v303
	v315 = v306
	goto L75
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v1320
	goto L7
L78:
	;
	if v338&int32(1) == int32(0) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L80
L80:
	;
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v1091) <= base.Ui32(v346) {
		v1124 = v346
		goto L192
	} else {
		goto L193
	}
L81:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	switch v353 - int32(3) {
	case 0:
		goto L103
	default:
		v1005 = v353
		goto L85
	case 2:
		goto L102
	case 3:
		goto L101
	case 4:
		goto L100
	case 5:
		goto L99
	case 6:
		goto L98
	case 7:
		goto L97
	case 8:
		goto L96
	case 9:
		goto L95
	case 10:
		goto L94
	case 11:
		goto L93
	case 12:
		goto L92
	case 13:
		goto L91
	case 15:
		goto L90
	case 18:
		goto L89
	case 23:
		goto L88
	case 26:
		goto L87
	}
L82:
	;
	v1084 = int32(105)
	goto L83
L83:
	;
	v1089 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v1089
	v1320 = v1084
	goto L77
L84:
	;
	v1084 = v1075
	goto L83
L85:
	;
	if v1005 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L86:
	;
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v1005 = v1003
	goto L85
L87:
	;
	v990 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 4, 4)))
	v999 = m.T0[v998].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8749555), int32(29), base.I32_wrap_i64(v990), base.I32_wrap_i64(int64(base.Ui64(v990)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v1000 = m.ExcPending
	if v1000 != 0 {
		goto L15
	} else {
		goto L182
	}
L88:
	;
	v975 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 4, 4)))
	v984 = m.T0[v983].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8749558), int32(26), base.I32_wrap_i64(v975), base.I32_wrap_i64(int64(base.Ui64(v975)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v985 = m.ExcPending
	if v985 != 0 {
		goto L15
	} else {
		goto L180
	}
L89:
	;
	v944 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 4, 4)))
	v953 = m.T0[v952].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8752862), int32(21), base.I32_wrap_i64(v944), base.I32_wrap_i64(int64(base.Ui64(v944)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v954 = m.ExcPending
	if v954 != 0 {
		goto L15
	} else {
		goto L176
	}
L90:
	;
	v912 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 4, 4)))
	v921 = m.T0[v920].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8777066), int32(18), base.I32_wrap_i64(v912), base.I32_wrap_i64(int64(base.Ui64(v912)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v922 = m.ExcPending
	if v922 != 0 {
		goto L15
	} else {
		goto L172
	}
L91:
	;
	v896 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 4, 4)))
	v905 = m.T0[v904].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8744451), int32(16), base.I32_wrap_i64(v896), base.I32_wrap_i64(int64(base.Ui64(v896)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v906 = m.ExcPending
	if v906 != 0 {
		goto L15
	} else {
		goto L170
	}
L92:
	;
	v865 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 4, 4)))
	v874 = m.T0[v873].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8752884), int32(15), base.I32_wrap_i64(v865), base.I32_wrap_i64(int64(base.Ui64(v865)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v875 = m.ExcPending
	if v875 != 0 {
		goto L15
	} else {
		goto L166
	}
L93:
	;
	v816 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823)), 4, 4)))
	v825 = m.T0[v824].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8720541), int32(14), base.I32_wrap_i64(v816), base.I32_wrap_i64(int64(base.Ui64(v816)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v826 = m.ExcPending
	if v826 != 0 {
		goto L15
	} else {
		goto L160
	}
L94:
	;
	v800 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 4, 4)))
	v809 = m.T0[v808].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8720808), int32(13), base.I32_wrap_i64(v800), base.I32_wrap_i64(int64(base.Ui64(v800)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v810 = m.ExcPending
	if v810 != 0 {
		goto L15
	} else {
		goto L158
	}
L95:
	;
	v785 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 4, 4)))
	v794 = m.T0[v793].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8742817), int32(12), base.I32_wrap_i64(v785), base.I32_wrap_i64(int64(base.Ui64(v785)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v795 = m.ExcPending
	if v795 != 0 {
		goto L15
	} else {
		goto L156
	}
L96:
	;
	v669 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 4, 4)))
	v678 = m.T0[v677].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8755333), int32(11), base.I32_wrap_i64(v669), base.I32_wrap_i64(int64(base.Ui64(v669)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		goto L15
	} else {
		goto L142
	}
L97:
	;
	v603 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 4, 4)))
	v612 = m.T0[v611].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8765674), int32(10), base.I32_wrap_i64(v603), base.I32_wrap_i64(int64(base.Ui64(v603)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L15
	} else {
		goto L134
	}
L98:
	;
	v587 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 4, 4)))
	v596 = m.T0[v595].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8757155), int32(9), base.I32_wrap_i64(v587), base.I32_wrap_i64(int64(base.Ui64(v587)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v597 = m.ExcPending
	if v597 != 0 {
		goto L15
	} else {
		goto L132
	}
L99:
	;
	v522 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 4, 4)))
	v531 = m.T0[v530].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8755336), int32(8), base.I32_wrap_i64(v522), base.I32_wrap_i64(int64(base.Ui64(v522)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L15
	} else {
		goto L124
	}
L100:
	;
	v506 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 4, 4)))
	v515 = m.T0[v514].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8778562), int32(7), base.I32_wrap_i64(v506), base.I32_wrap_i64(int64(base.Ui64(v506)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L15
	} else {
		goto L122
	}
L101:
	;
	v441 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 4, 4)))
	v450 = m.T0[v449].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8799221), int32(6), base.I32_wrap_i64(v441), base.I32_wrap_i64(int64(base.Ui64(v441)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L15
	} else {
		goto L114
	}
L102:
	;
	v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 4, 4)))
	v418 = m.T0[v417].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8782612), int32(5), base.I32_wrap_i64(v409), base.I32_wrap_i64(int64(base.Ui64(v409)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L15
	} else {
		goto L110
	}
L103:
	;
	v360 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 4, 4)))
	v369 = m.T0[v368].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8799224), int32(3), base.I32_wrap_i64(v360), base.I32_wrap_i64(int64(base.Ui64(v360)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L15
	} else {
		goto L104
	}
L104:
	;
	if v369 == int32(0) {
		v1075 = int32(256)
		goto L84
	} else {
		goto L105
	}
L105:
	;
	v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 4)))
	v386 = m.T0[v385].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8758788), int32(3), base.I32_wrap_i64(v377), base.I32_wrap_i64(int64(base.Ui64(v377)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L15
	} else {
		goto L106
	}
L106:
	;
	if v386 == int32(0) {
		v1075 = int32(257)
		goto L84
	} else {
		goto L107
	}
L107:
	;
	v393 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 4, 4)))
	v402 = m.T0[v401].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8739086), int32(3), base.I32_wrap_i64(v393), base.I32_wrap_i64(int64(base.Ui64(v393)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L15
	} else {
		goto L108
	}
L108:
	;
	if v402 != 0 {
		goto L86
	} else {
		goto L109
	}
L109:
	;
	v1075 = int32(263)
	goto L84
L110:
	;
	if v418 == int32(0) {
		v1075 = int32(280)
		goto L84
	} else {
		goto L111
	}
L111:
	;
	v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 4, 4)))
	v434 = m.T0[v433].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8721073), int32(5), base.I32_wrap_i64(v425), base.I32_wrap_i64(int64(base.Ui64(v425)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L15
	} else {
		goto L112
	}
L112:
	;
	if v434 != 0 {
		goto L86
	} else {
		goto L113
	}
L113:
	;
	v1075 = int32(284)
	goto L84
L114:
	;
	if v450 == int32(0) {
		v1075 = int32(258)
		goto L84
	} else {
		goto L115
	}
L115:
	;
	v458 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 4, 4)))
	v467 = m.T0[v466].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8758785), int32(6), base.I32_wrap_i64(v458), base.I32_wrap_i64(int64(base.Ui64(v458)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L15
	} else {
		goto L116
	}
L116:
	;
	if v467 == int32(0) {
		v1075 = int32(259)
		goto L84
	} else {
		goto L117
	}
L117:
	;
	v475 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 4, 4)))
	v484 = m.T0[v483].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8747796), int32(6), base.I32_wrap_i64(v475), base.I32_wrap_i64(int64(base.Ui64(v475)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L15
	} else {
		goto L118
	}
L118:
	;
	if v484 == int32(0) {
		v1075 = int32(260)
		goto L84
	} else {
		goto L119
	}
L119:
	;
	v491 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 4, 4)))
	v500 = m.T0[v499].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8739083), int32(6), base.I32_wrap_i64(v491), base.I32_wrap_i64(int64(base.Ui64(v491)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L15
	} else {
		goto L120
	}
L120:
	;
	if v500 != 0 {
		goto L86
	} else {
		goto L121
	}
L121:
	;
	v1075 = int32(261)
	goto L84
L122:
	;
	if v515 != 0 {
		goto L86
	} else {
		goto L123
	}
L123:
	;
	v1075 = int32(264)
	goto L84
L124:
	;
	if v531 == int32(0) {
		v1075 = int32(266)
		goto L84
	} else {
		goto L125
	}
L125:
	;
	v539 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 4, 4)))
	v548 = m.T0[v547].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8718057), int32(8), base.I32_wrap_i64(v539), base.I32_wrap_i64(int64(base.Ui64(v539)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L15
	} else {
		goto L126
	}
L126:
	;
	if v548 == int32(0) {
		v1075 = int32(268)
		goto L84
	} else {
		goto L127
	}
L127:
	;
	v556 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 4, 4)))
	v565 = m.T0[v564].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8782565), int32(8), base.I32_wrap_i64(v556), base.I32_wrap_i64(int64(base.Ui64(v556)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L15
	} else {
		goto L128
	}
L128:
	;
	if v565 == int32(0) {
		v1075 = int32(281)
		goto L84
	} else {
		goto L129
	}
L129:
	;
	v572 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 4, 4)))
	v581 = m.T0[v580].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8720584), int32(8), base.I32_wrap_i64(v572), base.I32_wrap_i64(int64(base.Ui64(v572)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L15
	} else {
		goto L130
	}
L130:
	;
	if v581 != 0 {
		goto L86
	} else {
		goto L131
	}
L131:
	;
	v1075 = int32(285)
	goto L84
L132:
	;
	if v596 != 0 {
		goto L86
	} else {
		goto L133
	}
L133:
	;
	v1075 = int32(271)
	goto L84
L134:
	;
	if v612 == int32(0) {
		v1075 = int32(270)
		goto L84
	} else {
		goto L135
	}
L135:
	;
	v620 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627)), 4, 4)))
	v629 = m.T0[v628].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8731999), int32(10), base.I32_wrap_i64(v620), base.I32_wrap_i64(int64(base.Ui64(v620)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v630 = m.ExcPending
	if v630 != 0 {
		goto L15
	} else {
		goto L136
	}
L136:
	;
	if v629 == int32(0) {
		v1075 = int32(273)
		goto L84
	} else {
		goto L137
	}
L137:
	;
	v637 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 4, 4)))
	v646 = m.T0[v645].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8744363), int32(10), base.I32_wrap_i64(v637), base.I32_wrap_i64(int64(base.Ui64(v637)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L15
	} else {
		goto L138
	}
L138:
	;
	if v646 == int32(0) {
		v1075 = int32(276)
		goto L84
	} else {
		goto L139
	}
L139:
	;
	v653 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 4, 4)))
	v662 = m.T0[v661].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8720811), int32(10), base.I32_wrap_i64(v653), base.I32_wrap_i64(int64(base.Ui64(v653)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v663 = m.ExcPending
	if v663 != 0 {
		goto L15
	} else {
		goto L140
	}
L140:
	;
	if v662 != 0 {
		goto L86
	} else {
		goto L141
	}
L141:
	;
	v1075 = int32(286)
	goto L84
L142:
	;
	if v678 == int32(0) {
		v1075 = int32(267)
		goto L84
	} else {
		goto L143
	}
L143:
	;
	v686 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 4, 4)))
	v695 = m.T0[v694].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8722941), int32(11), base.I32_wrap_i64(v686), base.I32_wrap_i64(int64(base.Ui64(v686)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v696 = m.ExcPending
	if v696 != 0 {
		goto L15
	} else {
		goto L144
	}
L144:
	;
	if v695 == int32(0) {
		v1075 = int32(272)
		goto L84
	} else {
		goto L145
	}
L145:
	;
	v703 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 4, 4)))
	v712 = m.T0[v711].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8720323), int32(11), base.I32_wrap_i64(v703), base.I32_wrap_i64(int64(base.Ui64(v703)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v713 = m.ExcPending
	if v713 != 0 {
		goto L15
	} else {
		goto L146
	}
L146:
	;
	if v712 == int32(0) {
		v1075 = int32(274)
		goto L84
	} else {
		goto L147
	}
L147:
	;
	v720 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 4, 4)))
	v729 = m.T0[v728].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8720311), int32(11), base.I32_wrap_i64(v720), base.I32_wrap_i64(int64(base.Ui64(v720)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v730 = m.ExcPending
	if v730 != 0 {
		goto L15
	} else {
		goto L148
	}
L148:
	;
	if v729 == int32(0) {
		v1075 = int32(275)
		goto L84
	} else {
		goto L149
	}
L149:
	;
	v737 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 4, 4)))
	v746 = m.T0[v745].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8720544), int32(11), base.I32_wrap_i64(v737), base.I32_wrap_i64(int64(base.Ui64(v737)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v747 = m.ExcPending
	if v747 != 0 {
		goto L15
	} else {
		goto L150
	}
L150:
	;
	if v746 == int32(0) {
		v1075 = int32(290)
		goto L84
	} else {
		goto L151
	}
L151:
	;
	v754 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 4, 4)))
	v763 = m.T0[v762].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8720559), int32(11), base.I32_wrap_i64(v754), base.I32_wrap_i64(int64(base.Ui64(v754)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v764 = m.ExcPending
	if v764 != 0 {
		goto L15
	} else {
		goto L152
	}
L152:
	;
	if v763 == int32(0) {
		v1075 = int32(288)
		goto L84
	} else {
		goto L153
	}
L153:
	;
	v770 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 4, 4)))
	v779 = m.T0[v778].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8782534), int32(11), base.I32_wrap_i64(v770), base.I32_wrap_i64(int64(base.Ui64(v770)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v780 = m.ExcPending
	if v780 != 0 {
		goto L15
	} else {
		goto L154
	}
L154:
	;
	if v779 != 0 {
		goto L86
	} else {
		goto L155
	}
L155:
	;
	v1075 = int32(294)
	goto L84
L156:
	;
	if v794 != 0 {
		goto L86
	} else {
		goto L157
	}
L157:
	;
	v1075 = int32(292)
	goto L84
L158:
	;
	if v809 != 0 {
		goto L86
	} else {
		goto L159
	}
L159:
	;
	v1075 = int32(287)
	goto L84
L160:
	;
	if v825 == int32(0) {
		v1075 = int32(291)
		goto L84
	} else {
		goto L161
	}
L161:
	;
	v833 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 4, 4)))
	v842 = m.T0[v841].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8720556), int32(14), base.I32_wrap_i64(v833), base.I32_wrap_i64(int64(base.Ui64(v833)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v843 = m.ExcPending
	if v843 != 0 {
		goto L15
	} else {
		goto L162
	}
L162:
	;
	if v842 == int32(0) {
		v1075 = int32(289)
		goto L84
	} else {
		goto L163
	}
L163:
	;
	v849 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 4, 4)))
	v858 = m.T0[v857].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8782531), int32(14), base.I32_wrap_i64(v849), base.I32_wrap_i64(int64(base.Ui64(v849)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v859 = m.ExcPending
	if v859 != 0 {
		goto L15
	} else {
		goto L164
	}
L164:
	;
	if v858 != 0 {
		goto L86
	} else {
		goto L165
	}
L165:
	;
	v1075 = int32(295)
	goto L84
L166:
	;
	if v874 == int32(0) {
		v1075 = int32(269)
		goto L84
	} else {
		goto L167
	}
L167:
	;
	v881 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 4, 4)))
	v890 = m.T0[v889].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8742814), int32(15), base.I32_wrap_i64(v881), base.I32_wrap_i64(int64(base.Ui64(v881)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v891 = m.ExcPending
	if v891 != 0 {
		goto L15
	} else {
		goto L168
	}
L168:
	;
	if v890 != 0 {
		goto L86
	} else {
		goto L169
	}
L169:
	;
	v1075 = int32(293)
	goto L84
L170:
	;
	if v905 != 0 {
		goto L86
	} else {
		goto L171
	}
L171:
	;
	v1075 = int32(277)
	goto L84
L172:
	;
	if v921 == int32(0) {
		v1075 = int32(265)
		goto L84
	} else {
		goto L173
	}
L173:
	;
	v928 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 4, 4)))
	v937 = m.T0[v936].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8788218), int32(18), base.I32_wrap_i64(v928), base.I32_wrap_i64(int64(base.Ui64(v928)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v938 = m.ExcPending
	if v938 != 0 {
		goto L15
	} else {
		goto L174
	}
L174:
	;
	if v937 != 0 {
		goto L86
	} else {
		goto L175
	}
L175:
	;
	v1075 = int32(282)
	goto L84
L176:
	;
	if v953 == int32(0) {
		v1075 = int32(262)
		goto L84
	} else {
		goto L177
	}
L177:
	;
	v960 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 4, 4)))
	v969 = m.T0[v968].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8788215), int32(21), base.I32_wrap_i64(v960), base.I32_wrap_i64(int64(base.Ui64(v960)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v970 = m.ExcPending
	if v970 != 0 {
		goto L15
	} else {
		goto L178
	}
L178:
	;
	if v969 != 0 {
		goto L86
	} else {
		goto L179
	}
L179:
	;
	v1075 = int32(283)
	goto L84
L180:
	;
	if v984 != 0 {
		goto L86
	} else {
		goto L181
	}
L181:
	;
	v1075 = int32(278)
	goto L84
L182:
	;
	if v999 != 0 {
		goto L86
	} else {
		goto L183
	}
L183:
	;
	v1075 = int32(279)
	goto L84
L184:
	;
	v1075 = int32(105)
	goto L84
L185:
	;
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v1009 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1008)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v1009-int32(48))&int32(255)) {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	if v1005 == int32(1) {
		v1075 = int32(110)
		goto L84
	} else {
		goto L187
	}
L187:
	;
	v1019 = int32(1)
	v1024 = v1008 + v1019
	v1033 = v1005 - v1019
	goto L188
L188:
	;
	v1036 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 0, 1))))
	if base.Ui32((v1036-int32(58))&int32(255)) <= base.Ui32(int32(245)) {
		goto L184
	} else {
		goto L190
	}
L189:
	;
	v1075 = int32(110)
	goto L84
L190:
	;
	v1043 = int32(1)
	v1046 = v1033 - v1043
	if v1046 != 0 {
		v1024 = v1024 + v1043
		v1033 = v1046
		goto L188
	} else {
		goto L191
	}
L191:
	;
	goto L189
L192:
	;
	if base.Ui32(v1091) <= base.Ui32(v1124) {
		v1182 = v1124
		goto L199
	} else {
		goto L200
	}
L193:
	;
	v1096 = v346
	goto L194
L194:
	;
	v1106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1096)), 0, 1))))
	v1108 = v1106 - int32(10)
	if base.Ui32(int32(22)) < base.Ui32(v1108) {
		v1124 = v1096
		goto L192
	} else {
		goto L196
	}
L195:
	;
	v1124 = v1118
	goto L192
L196:
	;
	if int32(1)<<(uint(v1108)%32)&int32(4194313) == int32(0) {
		v1124 = v1096
		goto L192
	} else {
		goto L197
	}
L197:
	;
	v1118 = v1096 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1118
	if v1118 != v1091 {
		v1096 = v1118
		goto L194
	} else {
		goto L198
	}
L198:
	;
	goto L195
L199:
	;
	if base.Ui32(v1091) <= base.Ui32(v1182) {
		goto L211
	} else {
		goto L212
	}
L200:
	;
	v1135 = int32(44)
	v1136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1124)), 0, 1))))
	if v1136 != v1135 {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	v1150 = v1124 + int32(1)
	v1154 = v1136
	goto L205
L202:
	;
	goto L201
L203:
	;
	goto L204
L204:
	;
	v1141 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1124 + v1141
	v1320 = v1135
	goto L77
L205:
	;
	v1163 = v1154&int32(255) - int32(10)
	if base.Ui32(int32(22)) < base.Ui32(v1163) {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	v1182 = v1150 - int32(1)
	goto L199
L207:
	;
	goto L206
L208:
	;
	if int32(1)<<(uint(v1163)%32)&int32(4194313) == int32(0) {
		goto L207
	} else {
		goto L209
	}
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1150
	if v1150 == v1091 {
		v1182 = v1150
		goto L199
	} else {
		goto L210
	}
L210:
	;
	v1174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1150)), 0, 1))))
	v1150 = v1150 + int32(1)
	v1154 = v1174
	goto L205
L211:
	;
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v1210) <= base.Ui32(v1209) {
		v1234 = v1209
		goto L215
	} else {
		goto L216
	}
L212:
	;
	v1193 = int32(64)
	v1194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 0, 1))))
	if v1194 != v1193 {
		goto L211
	} else {
		goto L213
	}
L213:
	;
	v1197 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1182 + v1197
	v1320 = v1193
	goto L77
L214:
	;
	if v1247 == int32(0) {
		goto L225
	} else {
		goto L226
	}
L215:
	;
	v1237 = int32(1)
	if base.Ui32(v1210) <= base.Ui32(v1234) {
		v1247 = v1237
		goto L222
	} else {
		goto L223
	}
L216:
	;
	v1214 = v1209
	goto L217
L217:
	;
	v1217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 0, 1))))
	v1219 = v1217 - int32(10)
	if base.Ui32(int32(22)) < base.Ui32(v1219) {
		v1234 = v1214
		goto L215
	} else {
		goto L219
	}
L218:
	;
	v1234 = v1229
	goto L215
L219:
	;
	if int32(1)<<(uint(v1219)%32)&int32(4194313) == int32(0) {
		v1234 = v1214
		goto L215
	} else {
		goto L220
	}
L220:
	;
	v1229 = v1214 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1229
	if v1229 != v1210 {
		v1214 = v1229
		goto L217
	} else {
		goto L221
	}
L221:
	;
	goto L218
L222:
	;
	goto L214
L223:
	;
	v1239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1234)), 0, 1))))
	if v1239 != int32(40) {
		v1247 = v1237
		goto L222
	} else {
		goto L224
	}
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1234 + int32(1)
	v1247 = int32(0)
	goto L222
L225:
	;
	v1250 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1250
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1252 - v1250
	v1320 = int32(40)
	goto L77
L226:
	;
	goto L227
L227:
	;
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v1262) <= base.Ui32(v1261) {
		v1286 = v1261
		goto L229
	} else {
		goto L230
	}
L228:
	;
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v1299 == int32(0) {
		goto L239
	} else {
		goto L240
	}
L229:
	;
	v1289 = int32(1)
	if base.Ui32(v1262) <= base.Ui32(v1286) {
		v1299 = v1289
		goto L236
	} else {
		goto L237
	}
L230:
	;
	v1266 = v1261
	goto L231
L231:
	;
	v1269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1266)), 0, 1))))
	v1271 = v1269 - int32(10)
	if base.Ui32(int32(22)) < base.Ui32(v1271) {
		v1286 = v1266
		goto L229
	} else {
		goto L233
	}
L232:
	;
	v1286 = v1281
	goto L229
L233:
	;
	if int32(1)<<(uint(v1271)%32)&int32(4194313) == int32(0) {
		v1286 = v1266
		goto L229
	} else {
		goto L234
	}
L234:
	;
	v1281 = v1266 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1281
	if v1281 != v1262 {
		v1266 = v1281
		goto L231
	} else {
		goto L235
	}
L235:
	;
	goto L232
L236:
	;
	goto L228
L237:
	;
	v1291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 0, 1))))
	if v1291 != int32(41) {
		v1299 = v1289
		goto L236
	} else {
		goto L238
	}
L238:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1286 + int32(1)
	v1299 = int32(0)
	goto L236
L239:
	;
	v1303 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1303
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1300 - v1303
	v1320 = int32(41)
	goto L77
L240:
	;
	goto L241
L241:
	;
	v1308 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1300
	v1320 = v1308
	goto L77
}
func F__ZN24QUICK_INDEX_MERGE_SELECT20add_keys_and_lengthsEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v25 int64
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int64
	_ = v68
	var v73 int32
	_ = v73
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int64
	_ = v173
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int64
	_ = v206
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v216 int64
	_ = v216
	var v221 int32
	_ = v221
	var v227 int64
	_ = v227
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int64
	_ = v338
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v371 int64
	_ = v371
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v381 int64
	_ = v381
	var v386 int32
	_ = v386
	var v392 int64
	_ = v392
	var v395 int32
	_ = v395
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v416 int32
	_ = v416
	var v423 int32
	_ = v423
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	v9 = m.G0
	v11 = v9 - int32(80)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v11 + int32(80)
	return
L2:
	;
	v333 = v329 + v328*int32(120)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 56, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 60, 4)))
	v336 = F__ZN6String6appendEPKcm(m, l1, v334, v335)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L6
	} else {
		goto L65
	}
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	v20 = v16 + v17*int32(120)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4)))
	v23 = F__ZN6String6appendEPKcm(m, l1, v21, v22)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v317 == int32(0) {
		goto L1
	} else {
		goto L64
	}
L6:
	;
	return
L7:
	;
	v25 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))))
	v31 = m.G0
	v33 = v31 - int32(80)
	if int64(0) <= v25 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v137 = F__ZN6String6appendEPKcm(m, l2, v11, v131-v11)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L6
	} else {
		goto L29
	}
L9:
	;
	goto L8
L10:
	;
	v52 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 64, 1))) = uint8(v52)
	v55 = v33 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v25) {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	if v25 != int64(0) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L11
L14:
	;
	v46 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v46)
	v131 = v11 + int32(1)
	goto L9
L15:
	;
	v118 = v11 - int32(1)
	v119 = v110
	goto L26
L16:
	;
	v58 = v25
	v61 = v55
	goto L19
L17:
	;
	v79 = v25
	v82 = v55
	goto L18
L18:
	;
	v89 = base.I32_wrap_i64(v79)
	v90 = v82
	goto L23
L19:
	;
	v66 = v61 - int32(1)
	v68 = base.I64_div_u_s(v58, int64(10))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v58+v68*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v73)
	if base.Ui64(int64(21474836479)) < base.Ui64(v58) {
		v58 = v68
		v61 = v66
		goto L19
	} else {
		goto L21
	}
L20:
	;
	if base.Ui64(v58) < base.Ui64(int64(10)) {
		v110 = v66
		goto L15
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	v79 = v68
	v82 = v66
	goto L18
L23:
	;
	v95 = v90 - int32(1)
	v97 = base.I32_div_u_s(v89, int32(10))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v97*int32(246)+v89)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v103)
	if base.Ui32(int32(9)) < base.Ui32(v89) {
		v89 = v97
		v90 = v95
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v110 = v95
	goto L15
L25:
	;
	goto L24
L26:
	;
	v123 = int32(1)
	v124 = v118 + v123
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v125)
	if v125 != 0 {
		v118 = v124
		v119 = v119 + v123
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v131 = v124
	goto L9
L28:
	;
	goto L27
L29:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	if v140 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v145 = v140
	v146 = v139
	goto L33
L31:
	;
	goto L32
L32:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v297 == int32(0) {
		goto L1
	} else {
		goto L61
	}
L33:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 112, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 28, 4)))
	v152 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 79, 1))) = uint8(v152)
	v157 = F__ZN6String6appendEPKcm(m, l1, v11+int32(79), int32(1))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L6
	} else {
		goto L35
	}
L34:
	;
	goto L32
L35:
	;
	v159 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 79, 1))) = uint8(v159)
	v164 = F__ZN6String6appendEPKcm(m, l2, v11+int32(79), int32(1))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L6
	} else {
		goto L36
	}
L36:
	;
	v168 = v150 + v151*int32(120)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 56, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 60, 4)))
	v171 = F__ZN6String6appendEPKcm(m, l1, v169, v170)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L6
	} else {
		goto L37
	}
L37:
	;
	v173 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 4))))
	v179 = m.G0
	v181 = v179 - int32(80)
	if int64(0) <= v173 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	v285 = F__ZN6String6appendEPKcm(m, l2, v11, v279-v11)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L6
	} else {
		goto L59
	}
L39:
	;
	goto L38
L40:
	;
	v200 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 64, 1))) = uint8(v200)
	v203 = v181 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v173) {
		goto L46
	} else {
		goto L47
	}
L41:
	;
	if v173 != int64(0) {
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L41
L44:
	;
	v194 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v194)
	v279 = v11 + int32(1)
	goto L39
L45:
	;
	v266 = v11 - int32(1)
	v267 = v258
	goto L56
L46:
	;
	v206 = v173
	v209 = v203
	goto L49
L47:
	;
	v227 = v173
	v230 = v203
	goto L48
L48:
	;
	v237 = base.I32_wrap_i64(v227)
	v238 = v230
	goto L53
L49:
	;
	v214 = v209 - int32(1)
	v216 = base.I64_div_u_s(v206, int64(10))
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v206+v216*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))) = uint8(v221)
	if base.Ui64(int64(21474836479)) < base.Ui64(v206) {
		v206 = v216
		v209 = v214
		goto L49
	} else {
		goto L51
	}
L50:
	;
	if base.Ui64(v206) < base.Ui64(int64(10)) {
		v258 = v214
		goto L45
	} else {
		goto L52
	}
L51:
	;
	goto L50
L52:
	;
	v227 = v216
	v230 = v214
	goto L48
L53:
	;
	v243 = v238 - int32(1)
	v245 = base.I32_div_u_s(v237, int32(10))
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v245*int32(246)+v237)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v251)
	if base.Ui32(int32(9)) < base.Ui32(v237) {
		v237 = v245
		v238 = v243
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v258 = v243
	goto L45
L55:
	;
	goto L54
L56:
	;
	v271 = int32(1)
	v272 = v266 + v271
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 1))) = uint8(v273)
	if v273 != 0 {
		v266 = v272
		v267 = v267 + v271
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v279 = v272
	goto L39
L58:
	;
	goto L57
L59:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 4)))
	if v288 != 0 {
		v145 = v288
		v146 = v287
		goto L33
	} else {
		goto L60
	}
L60:
	;
	goto L34
L61:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 28, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 24, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 112, 4)))
	v303 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 79, 1))) = uint8(v303)
	v308 = F__ZN6String6appendEPKcm(m, l1, v11+int32(79), int32(1))
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L6
	} else {
		goto L62
	}
L62:
	;
	v310 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 79, 1))) = uint8(v310)
	v315 = F__ZN6String6appendEPKcm(m, l2, v11+int32(79), int32(1))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L6
	} else {
		goto L63
	}
L63:
	;
	v327 = v297
	v328 = v300
	v329 = v302
	goto L2
L64:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 28, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 24, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 112, 4)))
	v327 = v317
	v328 = v320
	v329 = v322
	goto L2
L65:
	;
	v338 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 32, 4))))
	v344 = m.G0
	v346 = v344 - int32(80)
	if int64(0) <= v338 {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v450 = F__ZN6String6appendEPKcm(m, l2, v11, v444-v11)
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L6
	} else {
		goto L87
	}
L67:
	;
	goto L66
L68:
	;
	v365 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 64, 1))) = uint8(v365)
	v368 = v346 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v338) {
		goto L74
	} else {
		goto L75
	}
L69:
	;
	if v338 != int64(0) {
		goto L68
	} else {
		goto L72
	}
L70:
	;
	goto L69
L72:
	;
	v359 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v359)
	v444 = v11 + int32(1)
	goto L67
L73:
	;
	v431 = v11 - int32(1)
	v432 = v423
	goto L84
L74:
	;
	v371 = v338
	v374 = v368
	goto L77
L75:
	;
	v392 = v338
	v395 = v368
	goto L76
L76:
	;
	v402 = base.I32_wrap_i64(v392)
	v403 = v395
	goto L81
L77:
	;
	v379 = v374 - int32(1)
	v381 = base.I64_div_u_s(v371, int64(10))
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v371+v381*int64(4294967286)))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v386)
	if base.Ui64(int64(21474836479)) < base.Ui64(v371) {
		v371 = v381
		v374 = v379
		goto L77
	} else {
		goto L79
	}
L78:
	;
	if base.Ui64(v371) < base.Ui64(int64(10)) {
		v423 = v379
		goto L73
	} else {
		goto L80
	}
L79:
	;
	goto L78
L80:
	;
	v392 = v381
	v395 = v379
	goto L76
L81:
	;
	v408 = v403 - int32(1)
	v410 = base.I32_div_u_s(v402, int32(10))
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v410*int32(246)+v402)&int32(255))), 9690384, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))) = uint8(v416)
	if base.Ui32(int32(9)) < base.Ui32(v402) {
		v402 = v410
		v403 = v408
		goto L81
	} else {
		goto L83
	}
L82:
	;
	v423 = v408
	goto L73
L83:
	;
	goto L82
L84:
	;
	v436 = int32(1)
	v437 = v431 + v436
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 1))) = uint8(v438)
	if v438 != 0 {
		v431 = v437
		v432 = v432 + v436
		goto L84
	} else {
		goto L86
	}
L85:
	;
	v444 = v437
	goto L67
L86:
	;
	goto L85
L87:
	;
	goto L1
}
func F__ZN25Field_dependency_recorder11visit_fieldEP10Item_field(m *base.Module, l0 int32, l1 int32) {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int64
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v61 int32
	_ = v61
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
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 460, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v11<<(uint(int32(2))%32))), 20, 4)))
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v16 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v78 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v78)
	return
L4:
	;
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 2))))
	v19 = v16
	goto L7
L5:
	;
	goto L6
L6:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v73 = v69 + v70*int32(24)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4))) = v74 + int32(1)
	return
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 100, 2))))
	if v26 == v17 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4)))
	v31 = v29 + v30
	v33 = int64(1) << (uint(base.I64_extend_i32_u(v31)) % 64)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 280, 4)))
	v38 = int32(base.Ui32(v31)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v38)), 0, 8)))
	if v33&v40 == int64(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	if v61 != 0 {
		v19 = v61
		goto L7
	} else {
		goto L15
	}
L12:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v47 = v44 + v29*int32(24)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v48 + int32(1)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 280, 4)))
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v38)), 0, 8)))
	v56 = v53
	v57 = v55
	goto L14
L13:
	;
	v56 = v34
	v57 = v40
	goto L14
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v38)), 0, 8))) = v57 | v33
	return
L15:
	;
	goto L8
}
func F__ZN25Frame_unbounded_following14next_partitionEy(m *base.Module, l0 int32, l1 int64) {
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
	var v11 int32
	_ = v11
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	v7 = l0 + int32(24)
	v8 = F__ZN17Table_read_cursor5fetchEv(m, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v30 = F__ZN21Partition_read_cursor4nextEv(m, v7)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L9
	}
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = v11
	goto L5
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v17 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 900, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v14 = v24
	goto L5
L9:
	;
	if v30 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	goto L13
L11:
	;
	goto L12
L12:
	;
	return
L13:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v39 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	v59 = F__ZN21Partition_read_cursor4nextEv(m, v7)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L21
	}
L16:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v43 = v40
	goto L17
L17:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v46 == int32(0) {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 900, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v46)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v43 = v53
	goto L17
L21:
	;
	if v59 == int32(0) {
		goto L13
	} else {
		goto L22
	}
L22:
	;
	goto L14
}
func F__ZN25Mrr_ordered_rndpos_reader13refill_bufferEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v5 != 0 {
		v65 = int32(137)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v65
L2:
	;
	if l1 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v54 != 0 {
		v65 = v53
		goto L1
	} else {
		goto L24
	}
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, v16, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L7
	} else {
		goto L11
	}
L5:
	;
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
	if v6&int32(1) != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v9 = F__ZN25Mrr_ordered_rndpos_reader24refill_from_index_readerEv(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	if v9 != int32(137) {
		v53 = v9
		goto L3
	} else {
		goto L9
	}
L9:
	;
	goto L4
L10:
	;
	if l1 != 0 {
		v65 = v50
		goto L1
	} else {
		goto L23
	}
L11:
	;
	if v19 != int32(137) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if v19 != 0 {
		v50 = v19
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v45 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v45)
	v50 = int32(137)
	goto L10
L15:
	;
	goto L16
L16:
	;
	v26 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))) = uint8(v26)
	v28 = F__ZN25Mrr_ordered_rndpos_reader24refill_from_index_readerEv(m, l0)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L7
	} else {
		goto L18
	}
L17:
	;
	if v36 != int32(137) {
		v50 = v36
		goto L10
	} else {
		goto L22
	}
L18:
	;
	if v28 != int32(137) {
		v50 = v28
		goto L10
	} else {
		goto L19
	}
L19:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32, int32) int32)(m, v32, int32(0))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L7
	} else {
		goto L20
	}
L20:
	;
	if v36 == int32(0) {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	goto L17
L22:
	;
	goto L14
L23:
	;
	v53 = v50
	goto L3
L24:
	;
	v55 = m.G1
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(372))), 0, 4)))
	goto L25
L25:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 3548, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 3548, 4))) = v59 + int32(1)
	v65 = v53
	goto L1
}
func F__ZN25Rowid_filter_sorted_arrayD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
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
		v17 = m.ExcPending
		if v17 != 0 {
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
func F__ZN25Sql_cmd_create_table_like7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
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
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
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
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int64
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v309 int64
	_ = v309
	var v310 int32
	_ = v310
	var v313 int64
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v366 int32
	_ = v366
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v420 int64
	_ = v420
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v459 int64
	_ = v459
	var v464 int64
	_ = v464
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v595 int64
	_ = v595
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v615 int32
	_ = v615
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v635, v635__h uint64
	_, _ = v635, v635__h
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v654 int64
	_ = v654
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v693 int32
	_ = v693
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v706, v706__h uint64
	_, _ = v706, v706__h
	var v709 int32
	_ = v709
	var v711 int64
	_ = v711
	var v739 int32
	_ = v739
	var v824 int32
	_ = v824
	var v847 int64
	_ = v847
	var v854 int32
	_ = v854
	var v856, v856__h uint64
	_, _ = v856, v856__h
	var v862 int32
	_ = v862
	var v866 int32
	_ = v866
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v882 int32
	_ = v882
	var v887 int32
	_ = v887
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v897 int32
	_ = v897
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v926 int32
	_ = v926
	var v927, v927__h uint64
	_, _ = v927, v927__h
	var v932 int64
	_ = v932
	var v935 int32
	_ = v935
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v980 int32
	_ = v980
	var v982 int32
	_ = v982
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v988 int32
	_ = v988
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1006 int64
	_ = v1006
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1042 int32
	_ = v1042
	var v1059 int32
	_ = v1059
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1136 int32
	_ = v1136
	var v1138 int32
	_ = v1138
	var v1147 int32
	_ = v1147
	var v1158 int64
	_ = v1158
	var v1160 int64
	_ = v1160
	var v1163 int64
	_ = v1163
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1181 int32
	_ = v1181
	var v1182 int32
	_ = v1182
	var v1184 int32
	_ = v1184
	var v1188 int32
	_ = v1188
	var v1190 int32
	_ = v1190
	var v1192 int32
	_ = v1192
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1225 int32
	_ = v1225
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1230 int32
	_ = v1230
	var v1237 int32
	_ = v1237
	var v1238 int32
	_ = v1238
	var v1239 int32
	_ = v1239
	var v1294 int32
	_ = v1294
	var v1297 int32
	_ = v1297
	var v1298 int32
	_ = v1298
	var v1299 int32
	_ = v1299
	var v1306 int32
	_ = v1306
	var v1313 int32
	_ = v1313
	var v1315 int32
	_ = v1315
	var v1319 int32
	_ = v1319
	var v1323 int32
	_ = v1323
	var v1334 int32
	_ = v1334
	var v1343 int32
	_ = v1343
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1346 int32
	_ = v1346
	var v1349 int32
	_ = v1349
	var v1350 int32
	_ = v1350
	var v1352 int32
	_ = v1352
	var v1355 int32
	_ = v1355
	var v1383 int32
	_ = v1383
	var v1384 int32
	_ = v1384
	var v1392 int32
	_ = v1392
	var v1394 int64
	_ = v1394
	var v1395 int64
	_ = v1395
	var v1400 int32
	_ = v1400
	var v1459 int32
	_ = v1459
	var v1490 int32
	_ = v1490
	var v1491 int32
	_ = v1491
	var v1492 int32
	_ = v1492
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1507 int32
	_ = v1507
	var v1508 int32
	_ = v1508
	var v1509 int64
	_ = v1509
	var v1511 int64
	_ = v1511
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1522 int32
	_ = v1522
	var v1528 int32
	_ = v1528
	var v1530 int32
	_ = v1530
	var v1538 int32
	_ = v1538
	var v1543 int32
	_ = v1543
	var v1544 int32
	_ = v1544
	var v1545 int32
	_ = v1545
	var v1549 int32
	_ = v1549
	var v1551 int32
	_ = v1551
	var v1553 int32
	_ = v1553
	var v1556 int32
	_ = v1556
	var v1558 int32
	_ = v1558
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1569 int32
	_ = v1569
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1576 int64
	_ = v1576
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1596 int32
	_ = v1596
	var v1597 int32
	_ = v1597
	var v1599 int32
	_ = v1599
	var v1600 int32
	_ = v1600
	var v1601 int32
	_ = v1601
	var v1603 int32
	_ = v1603
	var v1608 int32
	_ = v1608
	var v1609 int32
	_ = v1609
	var v1613 int32
	_ = v1613
	var v1614 int32
	_ = v1614
	var v1619 int64
	_ = v1619
	var v1620 int64
	_ = v1620
	var v1627 int32
	_ = v1627
	var v1633 int32
	_ = v1633
	var v1634 int32
	_ = v1634
	var v1637 int32
	_ = v1637
	var v1642 int32
	_ = v1642
	var v1649 int32
	_ = v1649
	var v1650 int32
	_ = v1650
	var v1651 int32
	_ = v1651
	var v1655 int32
	_ = v1655
	var v1659 int32
	_ = v1659
	var v1669 int32
	_ = v1669
	var v1675 int64
	_ = v1675
	var v1684 int32
	_ = v1684
	var v1689 int32
	_ = v1689
	var v1690 int32
	_ = v1690
	var v1694 int32
	_ = v1694
	var v1697 int32
	_ = v1697
	var v1698 int32
	_ = v1698
	var v1705 int32
	_ = v1705
	var v1706 int32
	_ = v1706
	var v1707 int32
	_ = v1707
	var v1708 int32
	_ = v1708
	var v1710 int32
	_ = v1710
	var v1713 int32
	_ = v1713
	var v1714 int32
	_ = v1714
	var v1721 int32
	_ = v1721
	var v1723 int32
	_ = v1723
	var v1724 int32
	_ = v1724
	var v1725 int32
	_ = v1725
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1730 int32
	_ = v1730
	var v1731 int32
	_ = v1731
	var v1737 int32
	_ = v1737
	var v1738 int32
	_ = v1738
	var v1739 int32
	_ = v1739
	var v1741 int32
	_ = v1741
	var v1742 int32
	_ = v1742
	var v1744 int32
	_ = v1744
	var v1745 int32
	_ = v1745
	var v1747 int32
	_ = v1747
	var v1750 int32
	_ = v1750
	var v1753 int32
	_ = v1753
	var v1761 int32
	_ = v1761
	var v1766 int32
	_ = v1766
	var v1767 int64
	_ = v1767
	var v1770 int32
	_ = v1770
	var v1773 int32
	_ = v1773
	var v1775 int32
	_ = v1775
	var v1777 int32
	_ = v1777
	var v1783 int32
	_ = v1783
	var v1786 int32
	_ = v1786
	var v1789 int32
	_ = v1789
	var v1790 int32
	_ = v1790
	var v1793 int32
	_ = v1793
	var v1795 int32
	_ = v1795
	var v1797 int32
	_ = v1797
	var v1803 int32
	_ = v1803
	var v1807 int32
	_ = v1807
	var v1818 int32
	_ = v1818
	var v1819 int64
	_ = v1819
	var v1824 int32
	_ = v1824
	var v1825 int32
	_ = v1825
	var v1828 int64
	_ = v1828
	var v1830 int32
	_ = v1830
	var v1833 int32
	_ = v1833
	var v1834 int32
	_ = v1834
	var v1843 int32
	_ = v1843
	var v1845 int32
	_ = v1845
	var v1849 int32
	_ = v1849
	var v1853 int32
	_ = v1853
	var v1858 int32
	_ = v1858
	var v1859 int32
	_ = v1859
	var v1860 int32
	_ = v1860
	var v1861 int32
	_ = v1861
	var v1862 int32
	_ = v1862
	var v1863 int32
	_ = v1863
	var v1864 int32
	_ = v1864
	var v1868 int32
	_ = v1868
	var v1876 int32
	_ = v1876
	var v1877 int32
	_ = v1877
	var v1878 int32
	_ = v1878
	var v1879 int32
	_ = v1879
	var v1880 int32
	_ = v1880
	var v1902 int32
	_ = v1902
	var v1903 int32
	_ = v1903
	var v1908, v1908__h uint64
	_, _ = v1908, v1908__h
	var v1918 int64
	_ = v1918
	var v1920 int64
	_ = v1920
	var v1923, v1923__h uint64
	_, _ = v1923, v1923__h
	var v1929 int32
	_ = v1929
	var v1931 int32
	_ = v1931
	var v1932 int32
	_ = v1932
	var v1934 int32
	_ = v1934
	var v1935 int32
	_ = v1935
	var v1960 int32
	_ = v1960
	var v1964 int32
	_ = v1964
	var v1971 int32
	_ = v1971
	var v1974 int32
	_ = v1974
	var v1975 int32
	_ = v1975
	var v1978 int32
	_ = v1978
	var v1979 int32
	_ = v1979
	var v1980 int32
	_ = v1980
	var v1982 int32
	_ = v1982
	var v1984 int32
	_ = v1984
	var v1986 int32
	_ = v1986
	var v1987 int32
	_ = v1987
	var v1989 int32
	_ = v1989
	var v1990 int32
	_ = v1990
	var v1995, v1995__h uint64
	_, _ = v1995, v1995__h
	var v2006 int32
	_ = v2006
	var v2009 int32
	_ = v2009
	var v2010 int32
	_ = v2010
	var v2011 int32
	_ = v2011
	var v2013 int32
	_ = v2013
	var v2014 int32
	_ = v2014
	var v2015 int32
	_ = v2015
	var v2017 int32
	_ = v2017
	var v2018 int32
	_ = v2018
	var v2021 int32
	_ = v2021
	var v2022 int32
	_ = v2022
	var v2025 int32
	_ = v2025
	var v2030 int32
	_ = v2030
	var v2032 int32
	_ = v2032
	var v2034 int32
	_ = v2034
	var v2035 int32
	_ = v2035
	var v2036 int32
	_ = v2036
	var v2037 int32
	_ = v2037
	var v2038 int32
	_ = v2038
	var v2043 int32
	_ = v2043
	var v2044 int32
	_ = v2044
	var v2045 int32
	_ = v2045
	var v2046 int32
	_ = v2046
	var v2049 int32
	_ = v2049
	var v2053 int32
	_ = v2053
	var v2060 int32
	_ = v2060
	var v2080 int32
	_ = v2080
	var v2081 int32
	_ = v2081
	var v2082 int32
	_ = v2082
	var v2083 int32
	_ = v2083
	var v2084 int32
	_ = v2084
	var v2085 int32
	_ = v2085
	var v2088 int32
	_ = v2088
	var v2091 int32
	_ = v2091
	var v2094 int32
	_ = v2094
	var v2098 int32
	_ = v2098
	var v2101 int32
	_ = v2101
	var v2106 int32
	_ = v2106
	var v2107 int32
	_ = v2107
	var v2108 int32
	_ = v2108
	var v2111 int32
	_ = v2111
	var v2112 int32
	_ = v2112
	var v2114 int32
	_ = v2114
	var v2116 int32
	_ = v2116
	var v2146 int64
	_ = v2146
	var v2158 int32
	_ = v2158
	var v2159 int32
	_ = v2159
	var v2162 int32
	_ = v2162
	var v2167 int32
	_ = v2167
	var v2173 int32
	_ = v2173
	var v2175 int32
	_ = v2175
	var v2183 int32
	_ = v2183
	var v2188 int32
	_ = v2188
	var v2189 int32
	_ = v2189
	var v2192 int32
	_ = v2192
	var v2195 int32
	_ = v2195
	var v2197 int32
	_ = v2197
	var v2199 int32
	_ = v2199
	var v2201 int32
	_ = v2201
	var v2203 int32
	_ = v2203
	var v2204 int32
	_ = v2204
	var v2207 int32
	_ = v2207
	var v2208 int32
	_ = v2208
	var v2218 int32
	_ = v2218
	var v2223 int32
	_ = v2223
	var v2237 int32
	_ = v2237
	var v2238 int32
	_ = v2238
	var v2243 int64
	_ = v2243
	var v2244 int64
	_ = v2244
	var v2252 int32
	_ = v2252
	var v2256 int32
	_ = v2256
	var v2265 int32
	_ = v2265
	var v2266 int32
	_ = v2266
	var v2267 int32
	_ = v2267
	var v2272 int32
	_ = v2272
	var v2288 int32
	_ = v2288
	var v2289 int32
	_ = v2289
	var v2295 int32
	_ = v2295
	var v2300 int32
	_ = v2300
	var v2308 int32
	_ = v2308
	var v2309 int32
	_ = v2309
	var v2312 int32
	_ = v2312
	var v2316 int64
	_ = v2316
	var v2321 int32
	_ = v2321
	var v2322 int32
	_ = v2322
	var v2325 int64
	_ = v2325
	var v2327 int32
	_ = v2327
	var v2328 int32
	_ = v2328
	var v2331 int32
	_ = v2331
	var v2332 int32
	_ = v2332
	var v2333 int32
	_ = v2333
	var v2334 int32
	_ = v2334
	var v2335 int32
	_ = v2335
	var v2336 int32
	_ = v2336
	var v2339 int32
	_ = v2339
	var v2344, v2344__h uint64
	_, _ = v2344, v2344__h
	var v2354 int64
	_ = v2354
	var v2357, v2357__h uint64
	_, _ = v2357, v2357__h
	var v2360 int64
	_ = v2360
	var v2362 int32
	_ = v2362
	var v2366 int32
	_ = v2366
	var v2370 int32
	_ = v2370
	var v2375 int32
	_ = v2375
	var v2379 int32
	_ = v2379
	var v2383 int32
	_ = v2383
	var v2387 int32
	_ = v2387
	var v2418 int32
	_ = v2418
	var v2422 int32
	_ = v2422
	var v2444 int32
	_ = v2444
	var v2447 int64
	_ = v2447
	var v2451 int32
	_ = v2451
	var v2452 int64
	_ = v2452
	var v2457 int64
	_ = v2457
	var v2464 int32
	_ = v2464
	var v2465 int32
	_ = v2465
	var v2466 int32
	_ = v2466
	var v2470 int32
	_ = v2470
	var v2473 int32
	_ = v2473
	v3 = int32(0)
	v28 = m.G0
	v30 = v28 - int32(1152)
	m.G0 = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3304, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4392, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 324, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4)))
	F__ZN3THD44charset_collation_context_create_table_in_dbEPKc(m, v30+int32(264), l1, v41)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v47 = v33 + int32(3548)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3548, 1))))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3556, 4)))
	if v48|v49 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 648, 8))) = v60
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 640, 8))) = v62
	if base.I32_wrap_i64(v62)&int32(1) != 0 {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	v59 = v33 + int32(3532)
	goto L3
L5:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3532, 1))))
	if v53 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3540, 4)))
	if v54 == int32(0) {
		v59 = v47
		goto L3
	} else {
		goto L7
	}
L7:
	;
	goto L4
L8:
	;
	m.G0 = v2473 + int32(1152)
	return v2470
L9:
	;
	if v34&int32(4096) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L10:
	;
	v2470 = int32(1)
	v2473 = v30
	goto L8
L11:
	;
	v89 = v33 + int32(3200)
	if v86&int32(1) != 0 {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	v78 = F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m, v30+int32(640), l1+int32(180), l1+int32(2576), v30+int32(264))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L1
	} else {
		goto L15
	}
L13:
	;
	if base.I32_wrap_i64(v60) != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 272, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3512, 4))) = v68
	v86 = v48
	v87 = v49
	goto L11
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3512, 4))) = v78
	if v78 == int32(0) {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3548, 1))))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3556, 4)))
	v86 = v83
	v87 = v84
	goto L11
L17:
	;
	v100 = F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m, v47, l1+int32(180), l1+int32(2576), v30+int32(264))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L1
	} else {
		goto L20
	}
L18:
	;
	if v87 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = int32(0)
	goto L9
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4))) = v100
	if v100 != 0 {
		goto L9
	} else {
		goto L21
	}
L21:
	;
	goto L10
L22:
	;
	v153 = int32(1)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3328, 4)))
	if v154&v153 != 0 {
		goto L34
	} else {
		goto L35
	}
L23:
	;
	v113 = int32(1)
	v117 = v33 + int32(3340)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3328, 4)))
	v121 = F__ZN19Storage_engine_name33resolve_storage_engine_with_errorEP3THDPP10handlertonb(m, l0+int32(12), l1, v117, v118&v113)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	if v121 != 0 {
		v2470 = v113
		v2473 = v30
		goto L8
	} else {
		goto L25
	}
L25:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	if v123 != 0 {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3328, 4)))
	if v124&int32(1) != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v131
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 1064, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 28, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137<<(uint(int32(2))%32))), 27458080, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4))) = v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 52, 4))) = v136
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1266), v135, v30+int32(48))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L1
	} else {
		goto L33
	}
L28:
	;
	v127 = F__Z25ha_default_tmp_handlertonP3THD(m, l1)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L1
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v129 = F__Z21ha_default_handlertonP3THD(m, l1)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L1
	} else {
		goto L32
	}
L31:
	;
	v131 = v127
	goto L27
L32:
	;
	v131 = v129
	goto L27
L33:
	;
	goto L22
L34:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2796, 4)))
	v158 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2796, 4))) = v157 - v158
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3440, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3440, 4))) = v161 + v158
	goto L36
L35:
	;
	goto L36
L36:
	;
	base.MemoryCopy(m, v30+int32(264), v89, int32(368))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v174 = F__ZN10Alter_infoC2ERKS_P11st_mem_root(m, v30-int32(-64), v33+int32(4168), v173)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
	if v176 != 0 {
		v2470 = v153
		v2473 = v30
		goto L8
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 584, 4))) = v174
	v178 = F__Z21create_table_precheckP3THDP10TABLE_LISTS2_(m, l1, v40)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L1
	} else {
		goto L39
	}
L39:
	;
	if v178 != 0 {
		v2470 = v153
		v2473 = v30
		goto L8
	} else {
		goto L40
	}
L40:
	;
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 44, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 292, 8))) = v180
	v183 = v30 + int32(640)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 632, 4))) = v183
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 28, 4)))
	v188 = F__Z21tablename_to_filenamePKcPcm(m, v185, v183)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L1
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 636, 4))) = v188
	v192 = v40 + int32(28)
	if v188 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v195
	v197 = int32(0)
	F_my_error(m, int32(1103), v197, v30)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L1
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v202 = int32(0)
	v207 = F__Z18append_file_to_dirP3THDPPKcPK25st_mysql_const_lex_string(m, l1, v30+int32(324), v30+int32(632))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L1
	} else {
		goto L46
	}
L45:
	;
	v2470 = v197
	v2473 = v30
	goto L8
L46:
	;
	if v207 != 0 {
		v2470 = v202
		v2473 = v30
		goto L8
	} else {
		goto L47
	}
L47:
	;
	v210 = v30 + int32(640)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 632, 4))) = v210
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v215 = F__Z21tablename_to_filenamePKcPcm(m, v212, v210)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L1
	} else {
		goto L48
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 636, 4))) = v215
	if v215 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = v220
	F_my_error(m, int32(1103), int32(0), v30+int32(16))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L1
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v232 = F__Z18append_file_to_dirP3THDPPKcPK25st_mysql_const_lex_string(m, l1, v30+int32(328), v30+int32(632))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L1
	} else {
		goto L53
	}
L52:
	;
	v2470 = v202
	v2473 = v30
	goto L8
L53:
	;
	if v232 != 0 {
		v2470 = v202
		v2473 = v30
		goto L8
	} else {
		goto L54
	}
L54:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 369, 1))))
	if v234&int32(16) == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 392, 4)))
	if v239&int32(1) != 0 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	goto L57
L57:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
	if v248 != int32(1) {
		goto L64
	} else {
		goto L65
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 404, 4))) = v246
	goto L57
L59:
	;
	v242 = F__Z25ha_default_tmp_handlertonP3THD(m, l1)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L1
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v244 = F__Z21ha_default_handlertonP3THD(m, l1)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L1
	} else {
		goto L63
	}
L62:
	;
	v246 = v242
	goto L58
L63:
	;
	v246 = v244
	goto L58
L64:
	;
	v262 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = v262
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 2536, 4)))
	if v265 == v262 {
		v272 = v202
		goto L68
	} else {
		goto L69
	}
L65:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18544940, 0, 4)))
	if v252 != int32(1) {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3528, 1))))
	if v255&int32(2) != 0 {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 592, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 592, 4))) = v258 | int32(48)
	goto L64
L68:
	;
	v274 = v40 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = v272
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 368, 4)))
	if v276 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L69:
	;
	v269 = F__ZN14partition_info9get_cloneEP3THDb(m, v265, l1, int32(0))
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L1
	} else {
		goto L70
	}
L70:
	;
	if v269 != 0 {
		v272 = v269
		goto L68
	} else {
		goto L71
	}
L71:
	;
	v2470 = int32(1)
	v2473 = v30
	goto L8
L72:
	;
	v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 592, 1))))
	if v693&int32(4) != 0 {
		goto L176
	} else {
		goto L177
	}
L73:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 152, 4)))
	if v279 == int32(0) {
		goto L72
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4059, 1))))
	if v282&int32(16) != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	goto L75
L77:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 108, 4))) = v285 | int32(16384)
	goto L79
L78:
	;
	goto L79
L79:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4080, 4)))
	if v289 == int32(1) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 108, 4))) = v292 | int32(32768)
	goto L82
L81:
	;
	goto L82
L82:
	;
	v299 = v39 + int32(360)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10480, 4)))
	if v300 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v420 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 8))) = v420 | int64(2199023255552)
	F__ZN18st_select_lex_unit9set_limitEP13st_select_lex(m, v33+int32(120), v39)
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L1
	} else {
		goto L102
	}
L84:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v32 != int32(1) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	if v304 == int32(1) {
		goto L83
	} else {
		goto L86
	}
L86:
	;
	v309 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8)))
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10544, 1))))
	if v310 == int32(1) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if v316 != 0 {
		goto L83
	} else {
		goto L91
	}
L88:
	;
	v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10552, 8)))
	v316 = base.B2i32(v313 <= v309)
	goto L90
L89:
	;
	v316 = int32(0)
	goto L90
L90:
	;
	goto L87
L91:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 4, 4)))
	if v318 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10480, 4)))
	if v366 == v386 {
		goto L83
	} else {
		goto L100
	}
L93:
	;
	v366 = int32(0)
	goto L92
L94:
	;
	goto L95
L95:
	;
	v325 = v318
	v330 = int32(0)
	v331 = v317
	goto L96
L96:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 784, 4)))
	v352 = m.T0[v351].(func(*base.Module, int32) int32)(m, v325)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L1
	} else {
		goto L98
	}
L97:
	;
	v366 = v356
	goto L92
L98:
	;
	v356 = v330 + base.B2i32(v352 != int32(0))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
	if v358 != 0 {
		v325 = v358
		v330 = v356
		v331 = v357
		goto L96
	} else {
		goto L99
	}
L99:
	;
	goto L97
L100:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(1105), int32(8842206))
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L1
	} else {
		goto L101
	}
L101:
	;
	goto L83
L102:
	;
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 368, 1))))
	if v426&int32(4) != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4))) = int32(8781794)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4))) = v430
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4))) = v429
	F_my_error(m, int32(1347), int32(0), v30+int32(32))
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L1
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 640, 4))) = int32(16768944)
	v445 = int32(1)
	v452 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l1, v30+int32(592), v442, v445, int32(0), v30+int32(640))
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L1
	} else {
		goto L107
	}
L106:
	;
	v2470 = int32(1)
	v2473 = v30
	goto L8
L107:
	;
	if v452 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 556, 4)))
	if v455 == int32(5) {
		v2470 = v445
		v2473 = v30
		goto L8
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 592, 1))))
	if v475&int32(16) == int32(0) {
		goto L121
	} else {
		goto L122
	}
L111:
	;
	v458 = int32(0)
	v459 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10064, 8))) = v459
	v464 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10256, 8)))
	goto L114
L112:
	;
	v2470 = v458
	v2473 = v30
	goto L8
L114:
	;
	goto L115
L115:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10256, 8))) = v464 + v459
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v472 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L112
L117:
	;
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 564, 1))))
	if v473 != 0 {
		goto L116
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m, v471, v459, v459, v458)
	mBase = m.M
	goto L116
L120:
	;
	goto L119
L121:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if v502 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L122:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 392, 4)))
	if v480&int32(1) != 0 {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 4, 4)))
	v486 = F__Z12unique_tableP3THDP10TABLE_LISTS2_j(m, l1, v483, v484, int32(6))
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L1
	} else {
		goto L124
	}
L124:
	;
	if v486 == int32(0) {
		goto L121
	} else {
		goto L125
	}
L125:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	F__Z29update_non_unique_table_errorP10TABLE_LISTPKcS0_(m, v490, int32(8774006), v486)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L1
	} else {
		goto L126
	}
L126:
	;
	v2470 = int32(1)
	v2473 = v30
	goto L8
L127:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 452, 4))) = v564
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 664, 8))) = int64(0)
	goto L146
L128:
	;
	goto L127
L129:
	;
	v506 = v33 + int32(8)
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4))) = v507
	if v507 != 0 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v511 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 4, 4))) = v511
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 324, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(632))), 0, 1))) = uint8(base.B2i32(v514 != v511))
	if v514 == v511 {
		goto L128
	} else {
		goto L134
	}
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 8, 4))) = v506
	goto L130
L132:
	;
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v506
	goto L130
L134:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 52, 4))) = v521
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 48, 4))) = v521
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 324, 4))) = v526
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 320, 4))) = v529 - int32(1)
	v533 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 4))) = v533
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 324, 4)))
	if v536 == v533 {
		goto L128
	} else {
		goto L135
	}
L135:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if v539 == v536 {
		goto L128
	} else {
		goto L136
	}
L136:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 8, 4)))
	v543 = v536 + int32(4)
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
	if v543 == v544 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v541
	goto L139
L138:
	;
	goto L139
L139:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	if v543 == v547 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4))) = v541
	goto L142
L141:
	;
	goto L142
L142:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 4))) = v550
	if v550 != 0 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 8, 4))) = v552
	goto L145
L144:
	;
	goto L145
L145:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 4, 4))) = v554
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 8, 4))) = v543
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 8, 4))) = v506
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4))) = v536
	goto L128
L146:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v570 = F_alloc_root(m, v568, int32(216))
	mBase = m.M
	v571 = m.ExcPending
	if v571 != 0 {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	if v570 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L148:
	;
	m.ExcPending = 0
	m.G0 = v30
	F__ZSt9terminatev(m)
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L1
	} else {
		goto L150
	}
L149:
	;
	goto L147
L150:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L151:
	;
	v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 632, 1))))
	if v40 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L152:
	;
	v662 = int32(0)
	goto L151
L153:
	;
	goto L154
L154:
	;
	v581 = int32(0)
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4080, 4)))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4058, 4)))
	v589 = int32(base.Ui32(v585&int32(4096)) >> (uint(int32(12)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 24, 1))) = uint8(v581)
	v595 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 16, 8))) = v595
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 4, 4))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 48, 8))) = v595
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 44, 4))) = v30 + int32(640)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 40, 4))) = v299
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 36, 4))) = v581
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 32, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 28, 4))) = v581
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4))) = int32(16784072)
	if v40 != 0 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v627 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 172, 1))) = uint8(v627)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 168, 4))) = v627
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 156, 4))) = v174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 152, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4))) = int32(16784160)
	v635, v635__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v570, int32(176), v635, v635__h)
	base.Simd_p_v128_store(m, v570, int32(192), v635, v635__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 208, 4))) = v627
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 148, 4))) = v30 + int32(264)
	v647 = F__Z13handle_selectP3THDP3LEXP13select_resulty(m, l1, v33, v570, int64(0))
	mBase = m.M
	v648 = m.ExcPending
	if v648 != 0 {
		goto L1
	} else {
		goto L163
	}
L156:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 244, 4)))
	v611 = base.B2i32(v608 != int32(0))
	goto L158
L157:
	;
	v611 = v581
	goto L158
L158:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 144, 1))) = uint8(v611)
	v615 = int32(0)
	base.MemoryFill(m, v570+int32(56), v615, int32(88))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 132, 4))) = v581
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 128, 4))) = v581
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 124, 1))) = uint8(v589)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 112, 4))) = v584
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 140, 4))) = v40
	if v622 != 0 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v625 = v40
	goto L161
L160:
	;
	v625 = v615
	goto L161
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 136, 4))) = v625
	goto L155
L162:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4)))
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 8, 4)))
	m.T0[v659].(func(*base.Module, int32))(m, v570)
	mBase = m.M
	v661 = m.ExcPending
	if v661 != 0 {
		goto L1
	} else {
		goto L166
	}
L163:
	;
	if v647 != 0 {
		goto L162
	} else {
		goto L164
	}
L164:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 392, 4)))
	if v649&int32(1) == int32(0) {
		goto L162
	} else {
		goto L165
	}
L165:
	;
	v654 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v654 | int64(8388608)
	goto L162
L166:
	;
	v662 = v647
	goto L151
L167:
	;
	v2470 = v662
	v2473 = v30
	goto L8
L168:
	;
	goto L167
L169:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = v669
	v672 = v40 + int32(4)
	if v669 != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4))) = v40
	if v664 == int32(0) {
		goto L168
	} else {
		goto L174
	}
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 8, 4))) = v672
	goto L170
L172:
	;
	goto L173
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v672
	goto L170
L174:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v679
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 48, 4))) = v40
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 324, 4))) = v40
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 320, 4))) = v686 + int32(1)
	goto L168
L175:
	;
	v2444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2422)), 392, 4)))
	if v2444&int32(1) != 0 {
		goto L512
	} else {
		goto L513
	}
L176:
	;
	v697 = v30 + int32(264)
	v698 = m.G0
	v700 = v698 - int32(5968)
	m.G0 = v700
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5820, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5816, 4))) = int32(8777238)
	v706, v706__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v700, int32(5824), v706, v706__h)
	v709 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5840, 1))) = uint8(v709)
	v711 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5844, 8))) = v711
	base.Simd_p_v128_store(m, v700, int32(5852), v706, v706__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5868, 1))) = uint8(v709)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5904, 8))) = v711
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5872, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5876, 8))) = v711
	base.Simd_p_v128_store(m, v700, int32(5884), v706, v706__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5900, 1))) = uint8(v709)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5424, 4))) = v709
	base.Simd_p_v128_store(m, v700, int32(5400), v706, v706__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5436, 4))) = v709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5420, 4))) = v700 + int32(5416)
	v739 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5416, 4))) = v739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5448, 4))) = v709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5432, 4))) = v700 + int32(5428)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5428, 4))) = v739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5460, 4))) = v709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5444, 4))) = v700 + int32(5440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5440, 4))) = v739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5456, 4))) = v700 + int32(5452)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5452, 4))) = v739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5488, 4))) = v709
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5472, 8))) = v711
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5468, 4))) = v700 + int32(5464)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5464, 4))) = v739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5500, 4))) = v709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5484, 4))) = v700 + int32(5480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5480, 4))) = v739
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5532, 8))) = v711
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5496, 4))) = v700 + int32(5492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5492, 4))) = v739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5520, 4))) = v709
	base.Simd_p_v128_store(m, v700, int32(5504), v706, v706__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5548, 4))) = v709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5528, 4))) = v700 + int32(5524)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5524, 4))) = v739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5560, 4))) = v709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5544, 4))) = v700 + int32(5540)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5540, 4))) = v739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5572, 4))) = v709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5556, 4))) = v700 + int32(5552)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5552, 4))) = v739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5584, 4))) = v709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5568, 4))) = v700 + int32(5564)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5564, 4))) = v739
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5588, 8))) = int64(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5580, 4))) = v700 + int32(5576)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5576, 4))) = v739
	v824 = v700 + int32(2160)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 4, 1))) = uint8(v709)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 0, 4))) = v709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 8, 4))) = v709
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 1304, 4))) = v709
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 582, 1))) = uint8(v709)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 1504, 4))) = v709
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 1108, 1))) = uint8(v709)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 1308, 1))) = uint8(v709)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 584, 8))) = v711
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 591, 4))) = v709
	v847 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 60, 8))) = v847
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 52, 8))) = v847
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 44, 8))) = v847
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 36, 8))) = v847
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 20, 8))) = v847
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 12, 8))) = v847
	goto L179
L177:
	;
	goto L178
L178:
	;
	v1971 = int32(0)
	v1974 = F__ZN34Table_scope_and_contents_source_st17fix_create_fieldsEP3THDP10Alter_infoRK10TABLE_LIST(m, v30+int32(264), l1, v174, v40)
	mBase = m.M
	v1975 = m.ExcPending
	if v1975 != 0 {
		goto L1
	} else {
		goto L417
	}
L179:
	;
	v854 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 2127, 1))) = uint8(v854)
	v856, v856__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v700, int32(2144), v856, v856__h)
	base.Simd_p_v128_store(m, v700, int32(2128), v856, v856__h)
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 64, 4))) = int32(16768944)
	v866 = v30 + int32(592)
	v874 = F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m, l1, v866, v862+int32(8), v700+int32(2120), v854, v700-int32(-64))
	mBase = m.M
	v875 = m.ExcPending
	if v875 != 0 {
		goto L1
	} else {
		goto L182
	}
L180:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v1932+int32(2128))
	mBase = m.M
	v1960 = m.ExcPending
	if v1960 != 0 {
		goto L1
	} else {
		goto L414
	}
L181:
	;
	if v1878 != 0 {
		v1931 = v1876
		v1932 = v1877
		v1934 = v1879
		v1935 = v1880
		goto L180
	} else {
		goto L410
	}
L182:
	;
	if v874 != 0 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 556, 4)))
	v878 = int32(5)
	v1876 = l1
	v1877 = v700
	v1878 = base.B2i32(v877 != v878)
	v1879 = base.B2i32(v877 == v878)
	v1880 = v30
	goto L181
L184:
	;
	goto L185
L185:
	;
	v882 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 0, 1))))
	if v882&int32(16) == int32(0) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v901 = v700 + int32(5904)
	v903 = v700 + int32(5876)
	v905 = v700 + int32(5844)
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 148, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 0, 4)))
	v909 = v907 + int32(312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 340, 4))) = v909
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 336, 4))) = v909
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 4, 4)))
	if v912 != 0 {
		goto L192
	} else {
		goto L193
	}
L187:
	;
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 128, 4)))
	if v887&int32(1) != 0 {
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v891 = F__Z12unique_tableP3THDP10TABLE_LISTS2_j(m, l1, v40, v36, int32(0))
	mBase = m.M
	v892 = m.ExcPending
	if v892 != 0 {
		goto L1
	} else {
		goto L189
	}
L189:
	;
	if v891 == int32(0) {
		goto L186
	} else {
		goto L190
	}
L190:
	;
	F__Z29update_non_unique_table_errorP10TABLE_LISTPKcS0_(m, v36, int32(8774006), v891)
	mBase = m.M
	v897 = m.ExcPending
	if v897 != 0 {
		goto L1
	} else {
		goto L191
	}
L191:
	;
	v1931 = l1
	v1932 = v700
	v1934 = int32(1)
	v1935 = v30
	goto L180
L192:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 0, 4)))
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 120, 4)))
	m.T0[v915].(func(*base.Module, int32, int32))(m, v912, int32(0))
	mBase = m.M
	v917 = m.ExcPending
	if v917 != 0 {
		goto L1
	} else {
		goto L195
	}
L193:
	;
	goto L194
L194:
	;
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 0, 4)))
	v919 = int32(0)
	base.MemoryFill(m, v700+int32(5600), v919, int32(216))
	v926 = v700 + int32(5824)
	v927, v927__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v926, v919, v927, v927__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 16, 1))) = uint8(v919)
	v932 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 0, 8))) = v932
	v935 = int32(8)
	base.Simd_p_v128_store(m, v905, v935, v927, v927__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 24, 1))) = uint8(v919)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 0, 8))) = v932
	base.Simd_p_v128_store(m, v903, v935, v927, v927__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 24, 1))) = uint8(v919)
	base.Simd_p_v128_store(m, v901, v919, v927, v927__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 13, 8))) = v932
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5820, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5816, 4))) = int32(8777238)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5872, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5928, 4))) = v918 & int32(18)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5932, 1))) = uint8(v919)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5960, 4))) = v919
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5952, 8))) = v932
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5936, 8))) = v932
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5941, 8))) = v932
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 148, 4)))
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971)), 0, 4)))
	v973 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 727, 1))))
	if v973 != 0 {
		v982 = int32(1)
		goto L196
	} else {
		goto L197
	}
L195:
	;
	goto L194
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5740, 4))) = v982
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971)), 0, 4)))
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5744, 4))) = v985
	v988 = v700 + int32(5400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5920, 4))) = v988
	v995 = F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx(m, l1, v971, v700+int32(5600), v988, v824)
	mBase = m.M
	v996 = m.ExcPending
	if v996 != 0 {
		goto L1
	} else {
		goto L199
	}
L197:
	;
	v974 = int32(0)
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 432, 4)))
	if v975 == v974 {
		v982 = v974
		goto L196
	} else {
		goto L198
	}
L198:
	;
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975+int32(36))), 0, 4)))
	v982 = v980
	goto L196
L199:
	;
	if v995 != 0 {
		v1876 = l1
		v1877 = v700
		v1878 = v919
		v1879 = int32(0)
		v1880 = v30
		goto L181
	} else {
		goto L200
	}
L200:
	;
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 148, 4)))
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 660, 4)))
	if v998 != 0 {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v1000 = F__ZN14partition_info9get_cloneEP3THDb(m, v998, l1, int32(1))
	mBase = m.M
	v1001 = m.ExcPending
	if v1001 != 0 {
		goto L1
	} else {
		goto L204
	}
L202:
	;
	goto L203
L203:
	;
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 224, 4)))
	if v1003 != 0 {
		goto L205
	} else {
		goto L206
	}
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10620, 4))) = v1000
	goto L203
L205:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5672, 8))) = int64(0)
	goto L207
L206:
	;
	goto L207
L207:
	;
	v1006 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5688, 8))) = v1006
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5660, 8))) = v1006
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 128, 4)))
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5728, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5728, 4))) = v1010 | v1011&int32(-2)
	v1016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 148, 4)))
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 0, 4)))
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 776, 4)))
	if v1018 != 0 {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v1019 = int32(0)
	v1021 = v700 + int32(5816)
	v1023 = m.G0
	v1025 = v1023 - int32(32)
	m.G0 = v1025
	v1028 = v700 + int32(5400)
	v1030 = v1028 - int32(-64)
	v1032 = v700 + int32(5600)
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1032)), 128, 4)))
	if v1033&int32(1) == v1019 {
		goto L216
	} else {
		goto L217
	}
L209:
	;
	goto L210
L210:
	;
	v1490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v1491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490)), 8, 4)))
	v1492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5788, 4))) = v1492
	if v1492 != 0 {
		goto L291
	} else {
		goto L292
	}
L211:
	;
	m.G0 = v1025 + int32(32)
	if v1459 != 0 {
		v1876 = l1
		v1877 = v700
		v1878 = v919
		v1879 = v1019
		v1880 = v30
		goto L181
	} else {
		goto L290
	}
L212:
	;
	v1459 = int32(0)
	goto L211
L213:
	;
	v1394 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1350)), 40, 8)))
	v1395 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1349)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 44, 8))) = v1395
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 36, 8))) = v1394
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 8, 8))) = v1394
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1021)), 16, 8))) = v1395
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1032)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1032)), 128, 4))) = v1400 | int32(32)
	goto L212
L214:
	;
	v1384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 20, 4))) = v1383
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 16, 4))) = v1384
	F_my_error(m, int32(4125), int32(0), v1025+int32(16))
	mBase = m.M
	v1392 = m.ExcPending
	if v1392 != 0 {
		goto L1
	} else {
		goto L289
	}
L215:
	;
	v1313 = v1039
	v1315 = v1038
	v1319 = v1019
	v1323 = v3
	goto L267
L216:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 4)))
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 4, 4)))
	if v1039 != 0 {
		goto L215
	} else {
		goto L219
	}
L217:
	;
	goto L218
L218:
	;
	v1042 = v700 + int32(5440)
	v1059 = v1030
	v1069 = int32(2)
	goto L220
L219:
	;
	v1383 = int32(8724901)
	goto L214
L220:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 4)))
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 4, 4)))
	if v1072 != 0 {
		goto L222
	} else {
		goto L223
	}
L221:
	;
	v1294 = m.G1
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294+int32(372))), 0, 4)))
	goto L265
L222:
	;
	v1073 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 71, 1))))
	if v1073&int32(24) == int32(0) {
		goto L226
	} else {
		goto L227
	}
L223:
	;
	goto L224
L224:
	;
	goto L221
L225:
	;
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 0, 4)))
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 4, 4)))
	if v1098 != 0 {
		goto L234
	} else {
		goto L235
	}
L226:
	;
	v1094 = v1071
	v1096 = v1069
	goto L225
L227:
	;
	goto L228
L228:
	;
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 0, 4)))
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 72, 4)))
	v1081 = v1079 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 72, 4))) = v1081
	if v1081 != 0 {
		goto L230
	} else {
		goto L231
	}
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 4))) = v1078
	v1094 = v1059
	v1096 = v1069 - int32(1)
	goto L225
L230:
	;
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 68, 4)))
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 4)))
	if v1083 != v1084 {
		goto L229
	} else {
		goto L233
	}
L231:
	;
	v1086 = v1030
	goto L232
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 68, 4))) = v1086
	goto L229
L233:
	;
	v1086 = v1059
	goto L232
L234:
	;
	v1111 = v1098
	v1112 = v1042
	v1125 = v1097
	goto L237
L235:
	;
	goto L236
L236:
	;
	if v1096 != 0 {
		v1059 = v1094
		v1069 = v1096
		goto L220
	} else {
		goto L264
	}
L237:
	;
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 44, 4)))
	v1127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 4, 4)))
	if v1127 != 0 {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	goto L236
L239:
	;
	v1129 = v1111 + int32(44)
	v1136 = v1127
	v1138 = v1126
	v1147 = v1129
	goto L242
L240:
	;
	goto L241
L241:
	;
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 52, 4)))
	if v1220 != 0 {
		goto L255
	} else {
		goto L256
	}
L242:
	;
	v1158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136)), 0, 8)))
	v1160 = int64(32)
	v1163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 40, 8)))
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 4, 4)))
	v1172 = m.T0[v1171].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v1158), base.I32_wrap_i64(int64(base.Ui64(v1158)>>(uint(v1160)%64))), base.I32_wrap_i64(v1163), base.I32_wrap_i64(int64(base.Ui64(v1163)>>(uint(v1160)%64))), int32(0))
	mBase = m.M
	v1173 = m.ExcPending
	if v1173 != 0 {
		goto L1
	} else {
		goto L245
	}
L243:
	;
	goto L241
L244:
	;
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1188)), 4, 4)))
	if v1192 != 0 {
		v1136 = v1192
		v1138 = v1188
		v1147 = v1190
		goto L242
	} else {
		goto L254
	}
L245:
	;
	if v1172 != 0 {
		goto L246
	} else {
		goto L247
	}
L246:
	;
	v1174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 0, 4)))
	v1188 = v1174
	v1190 = v1138
	goto L244
L247:
	;
	goto L248
L248:
	;
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 0, 4)))
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 0, 4)))
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 52, 4)))
	v1179 = v1177 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 52, 4))) = v1179
	if v1179 != 0 {
		goto L250
	} else {
		goto L251
	}
L249:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 0, 4))) = v1176
	v1188 = v1176
	v1190 = v1147
	goto L244
L250:
	;
	v1181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 48, 4)))
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 0, 4)))
	if v1181 != v1182 {
		goto L249
	} else {
		goto L253
	}
L251:
	;
	v1184 = v1129
	goto L252
L252:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 48, 4))) = v1184
	goto L249
L253:
	;
	v1184 = v1147
	goto L252
L254:
	;
	goto L243
L255:
	;
	v1237 = v1125
	goto L257
L256:
	;
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 0, 4)))
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 0, 4)))
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 48, 4)))
	v1225 = v1223 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 48, 4))) = v1225
	if v1225 != 0 {
		goto L259
	} else {
		goto L260
	}
L257:
	;
	v1238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 0, 4)))
	v1239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1238)), 4, 4)))
	if v1239 != 0 {
		v1111 = v1239
		v1112 = v1237
		v1125 = v1238
		goto L237
	} else {
		goto L263
	}
L258:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 0, 4))) = v1222
	v1237 = v1112
	goto L257
L259:
	;
	v1227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 44, 4)))
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 0, 4)))
	if v1227 != v1228 {
		goto L258
	} else {
		goto L262
	}
L260:
	;
	v1230 = v1042
	goto L261
L261:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 44, 4))) = v1230
	goto L258
L262:
	;
	v1230 = v1112
	goto L261
L263:
	;
	goto L238
L264:
	;
	goto L224
L265:
	;
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4)))
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 4, 4))) = v1299
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025)), 0, 4))) = v1298
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v1297, int32(1), int32(1105), int32(8714072), v1025)
	mBase = m.M
	v1306 = m.ExcPending
	if v1306 != 0 {
		goto L1
	} else {
		goto L266
	}
L266:
	;
	goto L212
L267:
	;
	v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1313)), 68, 4)))
	if v1334&int32(134217728) != 0 {
		goto L271
	} else {
		goto L272
	}
L268:
	;
	if v1349 != 0 {
		goto L282
	} else {
		goto L283
	}
L269:
	;
	goto L268
L270:
	;
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1315)), 0, 4)))
	v1346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 4, 4)))
	if v1346 != 0 {
		v1313 = v1346
		v1315 = v1345
		v1319 = v1343
		v1323 = v1344
		goto L267
	} else {
		goto L281
	}
L271:
	;
	if v1319 != 0 {
		goto L274
	} else {
		goto L275
	}
L272:
	;
	goto L273
L273:
	;
	if v1334&int32(268435456) == int32(0) {
		v1343 = v1319
		v1344 = v1323
		goto L270
	} else {
		goto L277
	}
L274:
	;
	v1349 = v1319
	v1350 = v1313
	goto L269
L275:
	;
	goto L276
L276:
	;
	v1343 = int32(0)
	v1344 = v1313
	goto L270
L277:
	;
	if v1323 != 0 {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	v1349 = v1313
	v1350 = v1323
	goto L269
L279:
	;
	goto L280
L280:
	;
	v1343 = v1313
	v1344 = int32(0)
	goto L270
L281:
	;
	v1349 = v1343
	v1350 = v1344
	goto L269
L282:
	;
	v1352 = v1350
	goto L284
L283:
	;
	v1352 = int32(0)
	goto L284
L284:
	;
	if v1352 != 0 {
		goto L213
	} else {
		goto L285
	}
L285:
	;
	if v1350 != 0 {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v1355 = int32(8786209)
	goto L288
L287:
	;
	v1355 = int32(8724901)
	goto L288
L288:
	;
	v1383 = v1355
	goto L214
L289:
	;
	v1459 = int32(1)
	goto L211
L290:
	;
	goto L210
L291:
	;
	v1494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1492)), 148, 4)))
	v1495 = v1494
	goto L293
L292:
	;
	v1495 = v919
	goto L293
L293:
	;
	v1507 = F__Z26mysql_create_table_no_lockP3THDP16st_ddl_log_stateS2_P22Table_specification_stP10Alter_infoPbiP10TABLE_LIST(m, l1, v700+int32(2144), v700+int32(2128), v700+int32(5600), v700+int32(5400), v700+int32(2127), int32(0), v40)
	mBase = m.M
	v1508 = m.ExcPending
	if v1508 != 0 {
		goto L1
	} else {
		goto L294
	}
L294:
	;
	v1509 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
	v1511 = v1509 & int64(68719476736)
	if int32(0) < v1507 {
		v1642 = int32(1)
		goto L299
	} else {
		goto L300
	}
L295:
	;
	v1876 = l1
	v1877 = v700
	v1878 = int32(0)
	v1879 = v1868
	v1880 = v30
	goto L181
L296:
	;
	v1819 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9608, 8))) = v1819
	F__Z18ddl_log_update_xidP16st_ddl_log_statey(m, v700+int32(2144), v1819)
	mBase = m.M
	v1824 = m.ExcPending
	if v1824 != 0 {
		goto L1
	} else {
		goto L396
	}
L297:
	;
	v1818 = v1807
	goto L296
L298:
	;
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1649)), 552, 4)))
	if v1651|v1650 == int32(0) {
		v1807 = v1558
		goto L297
	} else {
		goto L346
	}
L299:
	;
	if v1511 == int64(0) {
		v1868 = v1642
		goto L295
	} else {
		goto L345
	}
L300:
	;
	v1515 = int32(0)
	v1516 = int32(1)
	v1517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v1517 == v1515 {
		v1558 = v1515
		v1560 = v1516
		goto L301
	} else {
		goto L302
	}
L301:
	;
	v1561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1906, 1))))
	if v1561&int32(4) == int32(0) {
		goto L312
	} else {
		goto L313
	}
L302:
	;
	if v1495 == int32(0) {
		v1558 = v1515
		v1560 = v1516
		goto L301
	} else {
		goto L303
	}
L303:
	;
	v1522 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 0, 1))))
	if v1522&int32(16) == int32(0) {
		v1558 = v1515
		v1560 = v1516
		goto L301
	} else {
		goto L304
	}
L304:
	;
	v1528 = l1 + int32(10564)
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1528)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1495)), 8, 4))) = v1530
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1530)), 0, 4))) = v1495
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1528)), 40, 4))) = v1495 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1495)), 4, 4))) = int32(0)
	v1538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1528)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1528)), 48, 4))) = v1538 + int32(1)
	goto L305
L305:
	;
	v1543 = F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m, v1528, l1, int32(0))
	mBase = m.M
	v1544 = m.ExcPending
	if v1544 != 0 {
		goto L1
	} else {
		goto L306
	}
L306:
	;
	if v1543 != 0 {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	v1545 = int32(0)
	F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m, v1528, l1, v1545, v1545)
	mBase = m.M
	v1549 = m.ExcPending
	if v1549 != 0 {
		goto L1
	} else {
		goto L310
	}
L308:
	;
	goto L309
L309:
	;
	v1551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1495)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 148, 4))) = v1551
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1551)), 664, 4)))
	F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m, v1553, int32(8))
	mBase = m.M
	v1556 = m.ExcPending
	if v1556 != 0 {
		goto L1
	} else {
		goto L311
	}
L310:
	;
	v1558 = int32(1)
	v1560 = v1545
	goto L301
L311:
	;
	v1558 = v1515
	v1560 = v1516
	goto L301
L312:
	;
	if v1511 != int64(0) {
		v1807 = v1558
		goto L297
	} else {
		goto L315
	}
L313:
	;
	goto L314
L314:
	;
	v1569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v1569 == int32(1) {
		v1642 = v1558
		goto L299
	} else {
		goto L316
	}
L315:
	;
	v1868 = v1558
	goto L295
L316:
	;
	v1572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4)))
	v1573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 128, 4)))
	if v1573&int32(1) != 0 {
		goto L318
	} else {
		goto L319
	}
L317:
	;
	v1608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
	v1609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1608)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1608)), 32, 4))) = v1609 | int32(2)
	v1613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5788, 4)))
	v1614 = int32(0)
	if v1560&base.B2i32(v1613 != v1614) == v1614 {
		v1642 = v1558
		goto L299
	} else {
		goto L336
	}
L318:
	;
	v1576 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2008, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v1576)>>(uint(base.I64_extend_i32_u(v1572))%64)))&int32(1) == int32(0) {
		goto L321
	} else {
		goto L322
	}
L319:
	;
	goto L320
L320:
	;
	v1599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 148, 4)))
	v1600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1599)), 0, 4)))
	v1601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1600)), 636, 4)))
	v1603 = base.B2i32(v1601 == int32(0))
	if v1572 == int32(2) {
		v1649 = v1600
		v1650 = v1603
		goto L298
	} else {
		goto L334
	}
L321:
	;
	if v1511 != int64(0) {
		v1807 = v1558
		goto L297
	} else {
		goto L324
	}
L322:
	;
	goto L323
L323:
	;
	v1587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
	if v1587 != 0 {
		goto L325
	} else {
		goto L326
	}
L324:
	;
	v1868 = v1558
	goto L295
L325:
	;
	v1588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
	if v1588 != int32(1) {
		v1642 = v1558
		goto L299
	} else {
		goto L328
	}
L326:
	;
	goto L327
L327:
	;
	v1594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 148, 4)))
	v1595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594)), 0, 4)))
	v1596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1595)), 636, 4)))
	if v1596 != 0 {
		goto L329
	} else {
		goto L330
	}
L328:
	;
	goto L327
L329:
	;
	v1597 = base.B2i32(v1572 != int32(2))
	goto L331
L330:
	;
	v1597 = int32(0)
	goto L331
L331:
	;
	if v1597 != 0 {
		goto L317
	} else {
		goto L332
	}
L332:
	;
	if v1596 != 0 {
		v1642 = v1558
		goto L299
	} else {
		goto L333
	}
L333:
	;
	v1649 = v1595
	v1650 = int32(1)
	goto L298
L334:
	;
	if v1601 == int32(0) {
		v1649 = v1600
		v1650 = v1603
		goto L298
	} else {
		goto L335
	}
L335:
	;
	v1807 = v1558
	goto L297
L336:
	;
	v1619 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2008, 8)))
	v1620 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))))
	if base.I32_wrap_i64(int64(base.Ui64(v1619)>>(uint(v1620)%64)))&int32(1) == int32(0) {
		goto L337
	} else {
		goto L338
	}
L337:
	;
	v1627 = int32(0)
	if v1511 != int64(0) {
		v1818 = v1627
		goto L296
	} else {
		goto L340
	}
L338:
	;
	goto L339
L339:
	;
	v1633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
	if v1633 != 0 {
		goto L341
	} else {
		goto L342
	}
L340:
	;
	v1876 = l1
	v1877 = v700
	v1878 = v1627
	v1879 = v1627
	v1880 = v30
	goto L181
L341:
	;
	v1634 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
	if v1634 != int32(1) {
		v1642 = int32(0)
		goto L299
	} else {
		goto L344
	}
L342:
	;
	goto L343
L343:
	;
	v1637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1613)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1637)), 636, 4))) = int32(1)
	v1818 = int32(0)
	goto L296
L344:
	;
	goto L343
L345:
	;
	v1807 = v1642
	goto L297
L346:
	;
	v1655 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 56, 4))) = v1655
	v1659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 40, 4))) = v1659
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 60, 2))) = uint16(v1655)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 48, 8))) = int64(8796093022208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 44, 4))) = v700 - int32(-64)
	goto L348
L347:
	;
	v1790 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 60, 1))))
	if v1790 == int32(1) {
		goto L387
	} else {
		goto L388
	}
L348:
	;
	v1669 = v700 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 0, 4))) = l1
	v1675 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 8, 8))) = v1675
	goto L353
L349:
	;
	v1786 = v1558
	v1789 = v1739
	goto L347
L350:
	;
	v1766 = int32(m.ExcTag)
	v1767 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v700
	v1770 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 60, 1))))
	if v1770 == int32(1) {
		goto L379
	} else {
		goto L380
	}
L351:
	;
	if v1507 != 0 {
		v1786 = v1558
		v1789 = v1655
		goto L347
	} else {
		goto L358
	}
L353:
	;
	goto L354
L354:
	;
	v1684 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 24, 4))) = v1684
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 20, 4))) = int32(34923)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 16, 4))) = int32(31536000)
	v1689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 380, 4)))
	v1690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 384, 4)))
	if v1689|v1690 == v1684 {
		goto L355
	} else {
		goto L356
	}
L355:
	;
	v1694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 388, 4)))
	v1697 = base.B2i32(v1694 != int32(0))
	goto L357
L356:
	;
	v1697 = int32(1)
	goto L357
L357:
	;
	v1698 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 32, 4))) = v1698
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 30, 2))) = uint16(v1698)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 28, 1))) = uint8(v1697)
	goto L351
L358:
	;
	v1705 = base.I32_wrap_i64(int64(base.Ui64(v1511) >> (uint(int64(36)) % 64)))
	v1706 = int32(0)
	v1707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 148, 4)))
	if v1707 != 0 {
		v1721 = v1706
		goto L359
	} else {
		goto L360
	}
L359:
	;
	v1723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 244, 4)))
	if v1723 != 0 {
		v1786 = v1558
		v1789 = v1705
		goto L347
	} else {
		goto L366
	}
L360:
	;
	v1708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5788, 4)))
	if v1708 != 0 {
		goto L361
	} else {
		goto L362
	}
L361:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 148, 4))) = v1708
	v1721 = v1706
	goto L359
L362:
	;
	goto L363
L363:
	;
	v1710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 656, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 656, 4))) = int32(0)
	v1713 = F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context(m, l1, v40, v1669)
	mBase = m.M
	v1714 = m.ExcPending
	if v1714 != 0 {
		goto L350
	} else {
		goto L364
	}
L364:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 656, 4))) = v1710
	if v1713 == int32(0) {
		v1721 = int32(1)
		goto L359
	} else {
		goto L365
	}
L365:
	;
	v1786 = int32(1)
	v1789 = v1705
	goto L347
L366:
	;
	v1724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 148, 4)))
	v1725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1724)), 4, 4)))
	v1727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1725)), 0, 4)))
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 340, 4)))
	v1729 = m.T0[v1728].(func(*base.Module, int32, int32) int32)(m, v1725, int32(43))
	mBase = m.M
	v1730 = m.ExcPending
	if v1730 != 0 {
		goto L350
	} else {
		goto L367
	}
L367:
	;
	if v1729 != 0 {
		v1786 = v1558
		v1789 = v1705
		goto L347
	} else {
		goto L368
	}
L368:
	;
	v1731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 104, 4))) = v1731 | int32(4096)
	v1737 = F__Z17show_create_tableP3THDP10TABLE_LISTP6StringP22Table_specification_st17enum_with_db_name(m, l1, v40, v700+int32(40), v697)
	mBase = m.M
	v1738 = m.ExcPending
	if v1738 != 0 {
		goto L350
	} else {
		goto L369
	}
L369:
	;
	v1739 = int32(0)
	v1741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 44, 4)))
	v1742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 48, 4)))
	v1744 = F__Z13write_bin_logP3THDbPKcmb(m, l1, int32(1), v1741, v1742, v1739)
	mBase = m.M
	v1745 = m.ExcPending
	if v1745 != 0 {
		goto L350
	} else {
		goto L370
	}
L370:
	;
	if v1744 != 0 {
		goto L371
	} else {
		goto L372
	}
L371:
	;
	v1786 = int32(1)
	v1789 = v1739
	goto L347
L372:
	;
	goto L373
L373:
	;
	v1747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 5788, 4)))
	if v1747 == int32(0) {
		goto L374
	} else {
		goto L375
	}
L374:
	;
	if v1721 == int32(0) {
		v1786 = v1558
		v1789 = v1739
		goto L347
	} else {
		goto L377
	}
L375:
	;
	v1750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7190, 1))))
	if v1750 != int32(1) {
		goto L374
	} else {
		goto L376
	}
L376:
	;
	v1753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1747)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 636, 4))) = int32(1)
	goto L374
L377:
	;
	F__Z18close_thread_tableP3THDPP5TABLE(m, l1, l1+int32(208))
	mBase = m.M
	v1761 = m.ExcPending
	if v1761 != 0 {
		goto L350
	} else {
		goto L378
	}
L378:
	;
	goto L349
L379:
	;
	v1773 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 60, 1))) = uint8(v1773)
	goto L382
L380:
	;
	goto L381
L381:
	;
	{
		m.ExcTag = uint32(v1766)
		m.ExcVals[0] = uint64(v1767)
		m.ExcPending = 1
	}
	goto L1
L382:
	;
	v1775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 44, 4)))
	F_my_free(m, v1775)
	mBase = m.M
	v1777 = m.ExcPending
	if v1777 != 0 {
		goto L384
	} else {
		goto L385
	}
L383:
	;
	goto L381
L384:
	;
	m.ExcPending = 0
	m.G0 = v700
	F__ZSt9terminatev(m)
	mBase = m.M
	v1783 = m.ExcPending
	if v1783 != 0 {
		goto L1
	} else {
		goto L386
	}
L385:
	;
	goto L383
L386:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L387:
	;
	v1793 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 60, 1))) = uint8(v1793)
	goto L390
L388:
	;
	goto L389
L389:
	;
	if v1789 == int32(0) {
		v1868 = v1786
		goto L295
	} else {
		goto L395
	}
L390:
	;
	v1795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 44, 4)))
	F_my_free(m, v1795)
	mBase = m.M
	v1797 = m.ExcPending
	if v1797 != 0 {
		goto L392
	} else {
		goto L393
	}
L391:
	;
	goto L389
L392:
	;
	m.ExcPending = 0
	m.G0 = v700
	F__ZSt9terminatev(m)
	mBase = m.M
	v1803 = m.ExcPending
	if v1803 != 0 {
		goto L1
	} else {
		goto L394
	}
L393:
	;
	goto L391
L394:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L395:
	;
	v1807 = v1786
	goto L297
L396:
	;
	v1825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 2128, 4)))
	if v1825 != 0 {
		goto L397
	} else {
		goto L398
	}
L397:
	;
	v1828 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9608, 8)))
	F__Z18ddl_log_update_xidP16st_ddl_log_statey(m, v700+int32(2128), v1828)
	mBase = m.M
	v1830 = m.ExcPending
	if v1830 != 0 {
		goto L1
	} else {
		goto L400
	}
L398:
	;
	goto L399
L399:
	;
	if v1818 == int32(0) {
		goto L402
	} else {
		goto L403
	}
L400:
	;
	goto L399
L401:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9608, 8))) = int64(0)
	v1868 = v1864
	goto L295
L402:
	;
	v1858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v1859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v1860 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 2127, 1))))
	v1861 = F__Z13write_bin_logP3THDbPKcmb(m, l1, base.B2i32(v1818 == int32(0)), v1858, v1859, v1860)
	mBase = m.M
	v1862 = m.ExcPending
	if v1862 != 0 {
		goto L1
	} else {
		goto L406
	}
L403:
	;
	v1833 = int32(1)
	v1834 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 204, 1))))
	if v1834 != v1833 {
		goto L402
	} else {
		goto L404
	}
L404:
	;
	v1843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 140, 4)))
	v1845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395724, 0, 4)))
	v1849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 128, 4)))
	F__Z14log_drop_tableP3THDPK25st_mysql_const_lex_stringS3_S3_bPK34st_mysql_const_unsigned_lex_stringb(m, l1, v40+int32(20), v40+int32(28), v697+int32(36), base.B2i32(v1843 == v1845), v697+int32(12), v1849&int32(1))
	mBase = m.M
	v1853 = m.ExcPending
	if v1853 != 0 {
		goto L1
	} else {
		goto L405
	}
L405:
	;
	v1864 = v1833
	goto L401
L406:
	;
	if v1861 != 0 {
		goto L407
	} else {
		goto L408
	}
L407:
	;
	v1863 = int32(1)
	goto L409
L408:
	;
	v1863 = v1818
	goto L409
L409:
	;
	v1864 = v1863
	goto L401
L410:
	;
	if v1879 != 0 {
		v1931 = v1876
		v1932 = v1877
		v1934 = v1879
		v1935 = v1880
		goto L180
	} else {
		goto L411
	}
L411:
	;
	v1902 = int32(0)
	v1903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 128, 4)))
	if v1903&int32(1) != 0 {
		v1931 = v1876
		v1932 = v1877
		v1934 = v1902
		v1935 = v1880
		goto L180
	} else {
		goto L412
	}
L412:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 136, 4))) = int32(0)
	v1908, v1908__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1877, int32(120), v1908, v1908__h)
	base.Simd_p_v128_store(m, v1877, int32(104), v1908, v1908__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 68, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 64, 4))) = int32(8774006)
	v1918 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 5644, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 96, 8))) = v1918
	v1920 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 5604, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1877)), 72, 8))) = v1920
	base.Simd_p_fx590(m, v40, v1877)
	F__Z14backup_log_ddlPK15backup_log_info(m, v1877-int32(-64))
	mBase = m.M
	v1929 = m.ExcPending
	if v1929 != 0 {
		goto L1
	} else {
		goto L413
	}
L413:
	;
	v1931 = v1876
	v1932 = v1877
	v1934 = v1902
	v1935 = v1880
	goto L180
L414:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v1932+int32(2144))
	mBase = m.M
	v1964 = m.ExcPending
	if v1964 != 0 {
		goto L1
	} else {
		goto L415
	}
L415:
	;
	m.G0 = v1932 + int32(5968)
	if v1934 == int32(0) {
		v2418 = v1931
		v2422 = v1935
		goto L175
	} else {
		goto L416
	}
L416:
	;
	v2470 = int32(1)
	v2473 = v1935
	goto L8
L417:
	;
	if v1974 != 0 {
		v2470 = v1971
		v2473 = v30
		goto L8
	} else {
		goto L418
	}
L418:
	;
	v1978 = F__ZN34Table_scope_and_contents_source_st12check_fieldsEP3THDP10Alter_infoRK15Lex_ident_tableRK12Lex_ident_db(m, v30+int32(264), v174, v192, v274)
	mBase = m.M
	v1979 = m.ExcPending
	if v1979 != 0 {
		goto L1
	} else {
		goto L419
	}
L419:
	;
	if v1978 != 0 {
		v2470 = v1971
		v2473 = v30
		goto L8
	} else {
		goto L420
	}
L420:
	;
	v1980 = int32(0)
	v1982 = m.G0
	v1984 = v1982 - int32(112)
	m.G0 = v1984
	v1986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v1987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1986)), 3328, 4)))
	v1989 = v30 + int32(264)
	v1990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1989)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1986)), 3328, 4))) = v1987 | v1990
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 628, 4))) = v1980
	v1995, v1995__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1984, int32(96), v1995, v1995__h)
	base.Simd_p_v128_store(m, v1984, int32(80), v1995, v1995__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 79, 1))) = uint8(v1980)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 0, 4))) = int32(16768944)
	v2006 = v30 + int32(592)
	v2009 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l1, v2006, v40, v1980, v1980, v1984)
	mBase = m.M
	v2010 = m.ExcPending
	if v2010 != 0 {
		goto L1
	} else {
		goto L421
	}
L421:
	;
	v2011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2011)), 3328, 4))) = v1987
	if v2009 != 0 {
		goto L425
	} else {
		goto L426
	}
L422:
	;
	m.G0 = v1984 + int32(112)
	if v2387 == int32(0) {
		v2418 = l1
		v2422 = v30
		goto L175
	} else {
		goto L511
	}
L423:
	;
	if v2265&int32(1) != 0 {
		goto L483
	} else {
		goto L484
	}
L424:
	;
	v2237 = int32(0)
	v2238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1989)), 128, 4)))
	if v2238&int32(1) == v2237 {
		v2265 = v2238
		v2266 = v2237
		v2267 = v2218
		v2272 = v2223
		goto L423
	} else {
		goto L477
	}
L425:
	;
	v2013 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
	v2014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v2015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2014)), 556, 4)))
	v2017 = base.B2i32(v2015 == int32(5))
	v2018 = v2013 | v2017
	if v2013 != int32(1) {
		v2387 = v2018
		goto L422
	} else {
		goto L428
	}
L426:
	;
	goto L427
L427:
	;
	v2032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1989)), 188, 4))) = v2032
	if v2032 != 0 {
		goto L432
	} else {
		goto L433
	}
L428:
	;
	if v2015 == int32(5) {
		v2387 = v2018
		goto L422
	} else {
		goto L429
	}
L429:
	;
	v2021 = int32(0)
	v2022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 628, 4)))
	if v2022 == v2021 {
		v2387 = v2021
		goto L422
	} else {
		goto L430
	}
L430:
	;
	v2025 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2022)), 9, 1))))
	if v2025&int32(64) == int32(0) {
		v2387 = v2021
		goto L422
	} else {
		goto L431
	}
L431:
	;
	v2030 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v2030)
	v2218 = v1980
	v2223 = v1980
	goto L424
L432:
	;
	v2034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2032)), 664, 4)))
	v2035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2032)), 148, 4)))
	v2036 = v2035
	v2037 = v2034
	goto L434
L433:
	;
	v2036 = v1980
	v2037 = v1980
	goto L434
L434:
	;
	v2038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 72, 4)))
	if v2038 == int32(0) {
		goto L435
	} else {
		goto L436
	}
L435:
	;
	v2043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 48, 4)))
	if v2043 != 0 {
		goto L438
	} else {
		goto L439
	}
L436:
	;
	v2045 = v3
	goto L437
L437:
	;
	v2046 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1907, 1))))
	if v2046&int32(1) != 0 {
		goto L441
	} else {
		goto L442
	}
L438:
	;
	v2044 = int32(0)
	goto L440
L439:
	;
	v2044 = int32(-1)
	goto L440
L440:
	;
	v2045 = v2044
	goto L437
L441:
	;
	v2146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(base.B2i32(v2146&int64(6291456) != int64(0)))
	v2158 = F__Z26mysql_create_table_no_lockP3THDP16st_ddl_log_stateS2_P22Table_specification_stP10Alter_infoPbiP10TABLE_LIST(m, l1, v1984+int32(96), v1984+int32(80), v1989, v174, v1984+int32(79), v2045, v40)
	mBase = m.M
	v2159 = m.ExcPending
	if v2159 != 0 {
		goto L1
	} else {
		goto L465
	}
L442:
	;
	v2049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 64, 4)))
	if v2049 == int32(18584248) {
		goto L441
	} else {
		goto L443
	}
L443:
	;
	v2053 = int32(1)
	v2060 = v2049
	goto L444
L444:
	;
	v2080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2060)), 4, 4)))
	v2081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 0, 4)))
	v2082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2081)), 0, 4)))
	v2083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2082)), 76, 4)))
	v2084 = m.T0[v2083].(func(*base.Module, int32) int32)(m, v2081)
	mBase = m.M
	v2085 = m.ExcPending
	if v2085 != 0 {
		goto L1
	} else {
		goto L447
	}
L445:
	;
	goto L441
L446:
	;
	v2116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2060)), 0, 4)))
	if v2116 != int32(18584248) {
		v2053 = v2114
		v2060 = v2116
		goto L444
	} else {
		goto L462
	}
L447:
	;
	if v2084 == int32(0) {
		goto L448
	} else {
		goto L449
	}
L448:
	;
	v2088 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 34, 1))))
	if v2088 != int32(18) {
		v2114 = v2053
		goto L446
	} else {
		goto L451
	}
L449:
	;
	goto L450
L450:
	;
	v2091 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 92, 1))))
	if v2091 == int32(0) {
		goto L452
	} else {
		goto L453
	}
L451:
	;
	goto L450
L452:
	;
	v2094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 68, 4))) = v2094 | int32(1)
	goto L454
L453:
	;
	goto L454
L454:
	;
	v2098 = int32(0)
	if v2053 == v2098 {
		v2114 = v2098
		goto L446
	} else {
		goto L455
	}
L455:
	;
	v2101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 68, 4)))
	if v2101&int32(1) == int32(0) {
		v2114 = v2098
		goto L446
	} else {
		goto L456
	}
L456:
	;
	v2106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 100, 4)))
	if v2106 != 0 {
		v2114 = v2098
		goto L446
	} else {
		goto L457
	}
L457:
	;
	v2107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 34, 1))))
	if v2107 != 0 {
		v2114 = v2098
		goto L446
	} else {
		goto L458
	}
L458:
	;
	v2108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 96, 4)))
	if v2108 != 0 {
		v2114 = v2098
		goto L446
	} else {
		goto L459
	}
L459:
	;
	if v2101&int32(402653184) != 0 {
		v2114 = v2098
		goto L446
	} else {
		goto L460
	}
L460:
	;
	v2111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 112, 4)))
	if v2111 != 0 {
		v2114 = v2098
		goto L446
	} else {
		goto L461
	}
L461:
	;
	v2112 = int32(23)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 34, 1))) = uint8(v2112)
	v2114 = v2098
	goto L446
L462:
	;
	goto L445
L463:
	;
	v2203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2036)), 148, 4)))
	v2204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2203)), 664, 4)))
	F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m, v2204, int32(8))
	mBase = m.M
	v2207 = m.ExcPending
	if v2207 != 0 {
		goto L1
	} else {
		goto L476
	}
L464:
	;
	v2201 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v2201)
	v2218 = v2036
	v2223 = v2037
	goto L424
L465:
	;
	if v2158 <= int32(0) {
		goto L466
	} else {
		goto L467
	}
L466:
	;
	v2162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v2162 == int32(0) {
		goto L464
	} else {
		goto L469
	}
L467:
	;
	goto L468
L468:
	;
	v2197 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v2197)
	v2199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1989)), 128, 4)))
	v2265 = v2199
	v2266 = int32(1)
	v2267 = v2036
	v2272 = v2037
	goto L423
L469:
	;
	if v2036 == int32(0) {
		goto L464
	} else {
		goto L470
	}
L470:
	;
	v2167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2006)), 0, 1))))
	if v2167&int32(16) == int32(0) {
		goto L464
	} else {
		goto L471
	}
L471:
	;
	v2173 = l1 + int32(10564)
	v2175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2173)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2036)), 8, 4))) = v2175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2175)), 0, 4))) = v2036
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2173)), 40, 4))) = v2036 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2036)), 4, 4))) = int32(0)
	v2183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2173)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2173)), 48, 4))) = v2183 + int32(1)
	goto L472
L472:
	;
	v2188 = F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m, v2173, l1, int32(0))
	mBase = m.M
	v2189 = m.ExcPending
	if v2189 != 0 {
		goto L1
	} else {
		goto L473
	}
L473:
	;
	if v2188 == int32(0) {
		goto L463
	} else {
		goto L474
	}
L474:
	;
	v2192 = int32(0)
	F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m, v2173, l1, v2192, v2192)
	mBase = m.M
	v2195 = m.ExcPending
	if v2195 != 0 {
		goto L1
	} else {
		goto L475
	}
L475:
	;
	goto L468
L476:
	;
	v2208 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v2208)
	v2218 = v2036
	v2223 = v2037
	goto L424
L477:
	;
	v2243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2008, 8)))
	v2244 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2320, 4))))
	if int64(base.Ui64(v2243)>>(uint(v2244)%64))&int64(1) == int64(0) {
		goto L478
	} else {
		goto L479
	}
L478:
	;
	v2387 = int32(0)
	goto L422
L479:
	;
	goto L480
L480:
	;
	v2252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395732, 0, 4)))
	if v2252 == int32(0) {
		v2265 = v2238
		v2266 = v2237
		v2267 = v2218
		v2272 = v2223
		goto L423
	} else {
		goto L481
	}
L481:
	;
	v2256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
	if v2256 != int32(1) {
		v2387 = int32(0)
		goto L422
	} else {
		goto L482
	}
L482:
	;
	v2265 = v2238
	v2266 = v2237
	v2267 = v2218
	v2272 = v2223
	goto L423
L483:
	;
	v2288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
	v2289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2288)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2288)), 32, 4))) = v2289 | int32(2)
	goto L485
L484:
	;
	goto L485
L485:
	;
	if v2266 != 0 {
		goto L488
	} else {
		goto L489
	}
L486:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v1984+int32(80))
	mBase = m.M
	v2379 = m.ExcPending
	if v2379 != 0 {
		goto L1
	} else {
		goto L509
	}
L487:
	;
	v2316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9608, 8))) = v2316
	F__Z18ddl_log_update_xidP16st_ddl_log_statey(m, v1984+int32(96), v2316)
	mBase = m.M
	v2321 = m.ExcPending
	if v2321 != 0 {
		goto L1
	} else {
		goto L496
	}
L488:
	;
	v2295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1908, 1))))
	if v2295&int32(16) == int32(0) {
		v2375 = int32(1)
		goto L486
	} else {
		goto L491
	}
L489:
	;
	goto L490
L490:
	;
	v2309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1989)), 188, 4)))
	if v2309 == int32(0) {
		goto L487
	} else {
		goto L495
	}
L491:
	;
	v2300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1989)), 204, 1))))
	if v2300 != int32(1) {
		goto L487
	} else {
		goto L492
	}
L492:
	;
	if v2267 == int32(0) {
		goto L487
	} else {
		goto L493
	}
L493:
	;
	F__ZN18Locked_tables_list19unlock_locked_tableEP3THDP10MDL_ticket(m, l1+int32(10564), l1, v2272)
	mBase = m.M
	v2308 = m.ExcPending
	if v2308 != 0 {
		goto L1
	} else {
		goto L494
	}
L494:
	;
	goto L487
L495:
	;
	v2312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2309)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2312)), 636, 4))) = int32(1)
	goto L487
L496:
	;
	v2322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 80, 4)))
	if v2322 != 0 {
		goto L497
	} else {
		goto L498
	}
L497:
	;
	v2325 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9608, 8)))
	F__Z18ddl_log_update_xidP16st_ddl_log_statey(m, v1984+int32(80), v2325)
	mBase = m.M
	v2327 = m.ExcPending
	if v2327 != 0 {
		goto L1
	} else {
		goto L500
	}
L498:
	;
	goto L499
L499:
	;
	v2328 = int32(1)
	v2331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v2332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v2333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 79, 1))))
	v2334 = F__Z13write_bin_logP3THDbPKcmb(m, l1, v2266^v2328, v2331, v2332, v2333)
	mBase = m.M
	v2335 = m.ExcPending
	if v2335 != 0 {
		goto L1
	} else {
		goto L501
	}
L500:
	;
	goto L499
L501:
	;
	if v2334 != 0 {
		goto L502
	} else {
		goto L503
	}
L502:
	;
	v2336 = v2328
	goto L504
L503:
	;
	v2336 = v2266
	goto L504
L504:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9608, 8))) = int64(0)
	v2339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1989)), 128, 4)))
	if v2339&int32(1) == int32(0) {
		goto L505
	} else {
		goto L506
	}
L505:
	;
	v2344, v2344__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1984, int32(56), v2344, v2344__h)
	base.Simd_p_v128_store(m, v1984, int32(40), v2344, v2344__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 4, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 0, 4))) = int32(8774006)
	v2354 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1989)), 44, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 32, 8))) = v2354
	base.Simd_p_fx591(m, v40, v1984)
	v2360 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1989)), 4, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 8, 8))) = v2360
	v2362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1989)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 72, 4))) = int32(0)
	v2366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395724, 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1984)), 72, 1))) = uint8(base.B2i32(v2362 == v2366))
	F__Z14backup_log_ddlPK15backup_log_info(m, v1984)
	mBase = m.M
	v2370 = m.ExcPending
	if v2370 != 0 {
		goto L1
	} else {
		goto L508
	}
L506:
	;
	goto L507
L507:
	;
	v2375 = v2336
	goto L486
L508:
	;
	goto L507
L509:
	;
	F__Z16ddl_log_completeP16st_ddl_log_state(m, v1984+int32(96))
	mBase = m.M
	v2383 = m.ExcPending
	if v2383 != 0 {
		goto L1
	} else {
		goto L510
	}
L510:
	;
	v2387 = v2375
	goto L422
L511:
	;
	v2470 = int32(1)
	v2473 = v30
	goto L8
L512:
	;
	v2447 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2418)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2418)), 1904, 8))) = v2447 | int64(8388608)
	goto L514
L513:
	;
	goto L514
L514:
	;
	v2451 = int32(0)
	v2452 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2418)), 10064, 8))) = v2452
	v2457 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2418)), 10256, 8)))
	goto L517
L515:
	;
	v2470 = v2451
	v2473 = v2422
	goto L8
L517:
	;
	goto L518
L518:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2418)), 10256, 8))) = v2457 + v2452
	v2464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2418)), 16248, 4)))
	v2465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2418)), 7536, 4)))
	if v2465 != 0 {
		goto L520
	} else {
		goto L521
	}
L519:
	;
	goto L515
L520:
	;
	v2466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2464)), 564, 1))))
	if v2466 != 0 {
		goto L519
	} else {
		goto L523
	}
L521:
	;
	goto L522
L522:
	;
	F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m, v2464, v2452, v2452, v2451)
	mBase = m.M
	goto L519
L523:
	;
	goto L522
}
func F__ZN26Deadlock_detection_visitor12inspect_edgeEP11MDL_context(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = base.B2i32(l1 == v3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v4)
	return v4
}
func F__ZN27Field_iterator_natural_join4nameEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
	if v4 != 0 {
		v10 = v4 + int32(4)
	} else {
		v10 = v7 + int32(128)
	}
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v11
	return
}
func F__ZN27Frame_range_current_row_top4initEP11READ_RECORD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	v5 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v5)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v9 == int32(9902) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v14
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v17
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v38
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
		v41 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))) = uint8(v41)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v40
		return
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(0)
		v23 = F_my_malloc(m, int32(160), int32(0))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v23
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
			F_init_slave_io_cache(m, v26, v23)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				v31 = F_my_malloc(m, v29, int32(0))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return
				} else {
					v33 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v33)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v31
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v38
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
					v41 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))) = uint8(v41)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v40
					return
				}
			}
		}
	}
}
func F__ZN27Frame_range_current_row_top8next_rowEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
	if v7 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v11 = l0 + int32(40)
	v12 = F__ZN17Table_read_cursor5fetchEv(m, v11)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	if v12 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v15 = l0 + int32(96)
	v18 = v15
	goto L6
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v23 == int32(0) {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v32 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	if v28 == int32(0) {
		v18 = v22
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	goto L17
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v35 = v33
	goto L13
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if v40 == int32(0) {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 912, 4)))
	m.T0[v44].(func(*base.Module, int32))(m, v40)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v35 = v47
	goto L13
L17:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v60 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v77 = F__ZN17Table_read_cursor5fetchEv(m, v11)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L3
	} else {
		goto L25
	}
L20:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 8)))
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v63 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))))
	if base.Ui64(v61) <= base.Ui64(v62*v63) {
		goto L1
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v69 == v70 {
		goto L1
	} else {
		goto L24
	}
L23:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v62 + int64(1)
	goto L19
L24:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v69 + v72
	goto L19
L25:
	;
	if v77 != 0 {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v81 = v15
	goto L27
L27:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v86 == int32(0) {
		goto L1
	} else {
		goto L29
	}
L28:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v95 != 0 {
		goto L17
	} else {
		goto L32
	}
L29:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32) int32)(m, v86)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L3
	} else {
		goto L30
	}
L30:
	;
	if v91 == int32(0) {
		v81 = v85
		goto L27
	} else {
		goto L31
	}
L31:
	;
	goto L28
L32:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v98 = v96
	goto L33
L33:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	if v103 == int32(0) {
		goto L17
	} else {
		goto L35
	}
L35:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 912, 4)))
	m.T0[v107].(func(*base.Module, int32))(m, v103)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L3
	} else {
		goto L36
	}
L36:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v98 = v110
	goto L33
}
func F__ZN28Column_definition_attributes28frm_unpack_temporal_with_decEP11TABLE_SHAREjPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.I64_extend_i32_u(v7)
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 10, 1))))
	if base.Ui32(l2) < base.Ui32(v7) {
		v18 = v7 + (l2 ^ int32(-1))
	} else {
		v18 = int32(0)
	}
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 2))) = uint16(v18)
	v21 = v12 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))) = uint8(v21)
	v23 = F__ZN28Column_definition_attributes18frm_unpack_charsetEP11TABLE_SHAREPKh(m, l0, l1, l3)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		return v23
	}
}
func F__ZN28Create_func_json_merge_patch13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v44 int32
	_ = v44
	var v61 int32
	_ = v61
	v5, v5__h = 0x0, 0x0
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l3 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if int32(1) < v10 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v24 = F_alloc_root(m, v22, int32(416))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v24 == int32(0) {
					v61 = int32(0)
					m.G0 = v8 + int32(16)
					return v61
				} else {
					v35 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v24, l1, l3)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						v37 = int32(18519724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 128, 4))) = v37
						v39 = int32(39)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 2))) = uint16(v39)
						v41, v41__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v35, int32(132), v41, v41__h)
						v44 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 148, 2))) = uint16(v44)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 260, 4))) = v37
						base.Simd_p_v128_store(m, v35, int32(264), v5, v5__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 280, 2))) = uint16(v44)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 284, 4))) = v37
						base.Simd_p_v128_store(m, v35, int32(288), v5, v5__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 304, 2))) = uint16(v44)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(16727484)
						v61 = v35
						m.G0 = v8 + int32(16)
						return v61
					}
				}
			}
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v13
			v15 = int32(0)
			F_my_error(m, int32(1582), v15, v8)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v61 = v15
				m.G0 = v8 + int32(16)
				return v61
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v13
		v15 = int32(0)
		F_my_error(m, int32(1582), v15, v8)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v61 = v15
			m.G0 = v8 + int32(16)
			return v61
		}
	}
}
func F__ZN28Create_func_master_gtid_wait13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int64
	_ = v108
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v141 int64
	_ = v141
	var v146 int64
	_ = v146
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v163 int64
	_ = v163
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v187, v187__h uint64
	_, _ = v187, v187__h
	var v193 int64
	_ = v193
	var v198 int64
	_ = v198
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4))) = v14 | int32(64)
	if l3 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if base.Ui32(int32(-3)) < base.Ui32(v18-int32(3)) {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4058, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4058, 4))) = v34 & int32(-2049)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v38 != int32(18584248) {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v41
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
				v45 = v43 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v45
				if v45 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
				} else {
				}
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
				if v18 == int32(1) {
					v60 = v50
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v65 = F_alloc_root(m, v63, int32(152))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v65 == int32(0) {
							v208 = int32(0)
						} else {
							v156 = F__ZN4ItemC2EP3THD(m, v65, l1)
							mBase = m.M
							v157 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 96, 4))) = v157
							v159 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 80, 4))) = v159
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 112, 1))) = uint8(v157)
							v163 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 104, 8))) = v163
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 88, 4))) = v60
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 120, 8))) = v163
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = int32(16360184)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 84, 4))) = v156 + int32(88)
							v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 2))))
							v175 = v173 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 2))) = uint16(v175)
							v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 70, 2))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4))) = int32(18519836)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = int32(16361128)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 70, 2))) = uint16(v177)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 128, 4))) = int32(18519724)
							v187, v187__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v156, int32(132), v187, v187__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 148, 2))) = uint16(v159)
							v193 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = int32(16414392)
							v198 = v193 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v198)>>(uint(int64(32))%64))) != 0 {
								v203 = int32(-1)
							} else {
								v203 = base.I32_wrap_i64(v198)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4))) = v203
							v208 = v156
						}
						m.G0 = v11 + int32(16)
						return v208
					}
				} else {
					if v41 != int32(18584248) {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v73
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
						v77 = v75 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v77
						if v77 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
						} else {
						}
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
						v83 = v50
						v87 = v82
					} else {
						v83 = v50
						v87 = int32(0)
					}
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v90 = F_alloc_root(m, v88, int32(152))
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v97 = m.ExcPending
						if v97 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v90 == int32(0) {
							v208 = int32(0)
						} else {
							v101 = F__ZN4ItemC2EP3THD(m, v90, l1)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 96, 4))) = int32(2)
							v104 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 80, 4))) = v104
							v106 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 112, 1))) = uint8(v106)
							v108 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 104, 8))) = v108
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 92, 4))) = v87
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 88, 4))) = v83
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 120, 8))) = v108
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(16360184)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 84, 4))) = v101 + int32(88)
							v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 68, 2))))
							v121 = v119 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 68, 2))) = uint16(v121)
							v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 70, 2))))
							v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 70, 2))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4))) = int32(18519836)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(16361128)
							v131 = v124 | v123
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 70, 2))) = uint16(v131)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 128, 4))) = int32(18519724)
							v135, v135__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v101, int32(132), v135, v135__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 148, 2))) = uint16(v104)
							v141 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(16414392)
							v146 = v141 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v146)>>(uint(int64(32))%64))) != 0 {
								v151 = int32(-1)
							} else {
								v151 = base.I32_wrap_i64(v146)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4))) = v151
							v208 = v101
						}
						m.G0 = v11 + int32(16)
						return v208
					}
				}
			} else {
				v56 = int32(0)
				if v18 != int32(1) {
					v83 = v56
					v87 = v56
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v90 = F_alloc_root(m, v88, int32(152))
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v97 = m.ExcPending
						if v97 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v90 == int32(0) {
							v208 = int32(0)
						} else {
							v101 = F__ZN4ItemC2EP3THD(m, v90, l1)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 96, 4))) = int32(2)
							v104 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 80, 4))) = v104
							v106 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 112, 1))) = uint8(v106)
							v108 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 104, 8))) = v108
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 92, 4))) = v87
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 88, 4))) = v83
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 120, 8))) = v108
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(16360184)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 84, 4))) = v101 + int32(88)
							v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 68, 2))))
							v121 = v119 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 68, 2))) = uint16(v121)
							v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 70, 2))))
							v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 70, 2))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4))) = int32(18519836)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(16361128)
							v131 = v124 | v123
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 70, 2))) = uint16(v131)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 128, 4))) = int32(18519724)
							v135, v135__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v101, int32(132), v135, v135__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 148, 2))) = uint16(v104)
							v141 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = int32(16414392)
							v146 = v141 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v146)>>(uint(int64(32))%64))) != 0 {
								v151 = int32(-1)
							} else {
								v151 = base.I32_wrap_i64(v146)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4))) = v151
							v208 = v101
						}
						m.G0 = v11 + int32(16)
						return v208
					}
				} else {
					v60 = v56
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v65 = F_alloc_root(m, v63, int32(152))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v65 == int32(0) {
							v208 = int32(0)
						} else {
							v156 = F__ZN4ItemC2EP3THD(m, v65, l1)
							mBase = m.M
							v157 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 96, 4))) = v157
							v159 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 80, 4))) = v159
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 112, 1))) = uint8(v157)
							v163 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 104, 8))) = v163
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 88, 4))) = v60
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 120, 8))) = v163
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = int32(16360184)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 84, 4))) = v156 + int32(88)
							v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 2))))
							v175 = v173 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 68, 2))) = uint16(v175)
							v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 70, 2))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 12, 4))) = int32(18519836)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = int32(16361128)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 70, 2))) = uint16(v177)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 128, 4))) = int32(18519724)
							v187, v187__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v156, int32(132), v187, v187__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 148, 2))) = uint16(v159)
							v193 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = int32(16414392)
							v198 = v193 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v198)>>(uint(int64(32))%64))) != 0 {
								v203 = int32(-1)
							} else {
								v203 = base.I32_wrap_i64(v198)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4))) = v203
							v208 = v156
						}
						m.G0 = v11 + int32(16)
						return v208
					}
				}
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v24
			v26 = int32(0)
			F_my_error(m, int32(1582), v26, v11)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v208 = v26
				m.G0 = v11 + int32(16)
				return v208
			}
		}
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v24
		v26 = int32(0)
		F_my_error(m, int32(1582), v26, v11)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			v208 = v26
			m.G0 = v11 + int32(16)
			return v208
		}
	}
}
func F__ZN28Format_description_log_event16start_decryptionEP26Start_encryption_log_event(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v11
			v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v13
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = v16
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749912, 0, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, int32(1), v15)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = int32(32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v15
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v21
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749908, 0, 4)))
				v34 = m.T0[v33].(func(*base.Module, int32, int32, int32, int32) int32)(m, int32(1), v15, l0+int32(152), l0+int32(144))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v40 = base.B2i32(v34 != int32(0))
					return v40
				}
			}
		} else {
			v40 = int32(1)
			return v40
		}
	}
}
func F__ZN28Table_check_intact_log_error12report_errorEjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v33 int32
	_ = v33
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l3
	v12 = m.G1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
	goto L1
L1:
	;
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v16 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10465, 1))) = uint8(v16)
	goto L4
L3:
	;
	goto L4
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464452, 0, 4)))
	if v19 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v22 = v19
	v25 = int32(27464456)
	goto L8
L6:
	;
	goto L7
L7:
	;
	m.G0 = v9 + int32(16)
	return
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32) int32)(m, v22, int32(0), l2, l3)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v33 != 0 {
		v22 = v33
		v25 = v25 + int32(4)
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
}
func F__ZN29Sys_var_charset_collation_map14make_value_ptrEP3THDRK24Charset_collation_map_st(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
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
	var v33 int32
	_ = v33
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
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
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
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v12 = v10 * int32(98)
	v15 = F_alloc_root(m, v9, v12|int32(1))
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
	if base.Ui32(v12) < base.Ui32(int32(98)) {
		v90 = v15
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v98 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))) = uint8(v98)
	return v15
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	if v21 == int32(0) {
		v90 = v15
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	if v25 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	base.MemoryCopy(m, v15, v26, v25)
	goto L8
L7:
	;
	goto L8
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	v29 = v15 + v28
	v30 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v30)
	v33 = v29 + int32(1)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
	if v35 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4)))
	base.MemoryCopy(m, v33, v36, v35)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
	v39 = v33 + v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	if base.Ui32(v40) < base.Ui32(int32(2)) {
		v90 = v39
		goto L3
	} else {
		goto L12
	}
L12:
	;
	if base.Ui32(int32(-99)) < base.Ui32(v28-v12+v38) {
		v90 = v39
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v51 = v39
	v53 = int32(2)
	v54 = l1 + int32(12)
	goto L14
L14:
	;
	v59 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v59)
	v62 = v51 + int32(1)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54-int32(4))), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 4)))
	if v66 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v90 = v80
	goto L3
L16:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	base.MemoryCopy(m, v62, v67, v66)
	goto L18
L17:
	;
	goto L18
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 4)))
	v70 = v62 + v69
	v71 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v71)
	v74 = v70 + int32(1)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 28, 4)))
	if v76 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 24, 4)))
	base.MemoryCopy(m, v74, v77, v76)
	goto L21
L20:
	;
	goto L21
L21:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 28, 4)))
	v80 = v74 + v79
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	if base.Ui32(v81) <= base.Ui32(v53) {
		v90 = v80
		goto L3
	} else {
		goto L22
	}
L22:
	;
	if base.Ui32(int32(97)) < base.Ui32(v12+v15-v80) {
		v51 = v80
		v53 = v53 + int32(1)
		v54 = v54 + int32(8)
		goto L14
	} else {
		goto L23
	}
L23:
	;
	goto L15
}
func F__ZN2ib4infoD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v75 int64
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(4)
	F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m, v6+v8, l0+v8)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v6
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
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
		v17 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))))
		if v17 < int32(0) {
			v20 = v14
		} else {
			v20 = v6 + int32(4)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v20
		F__Z21sql_print_informationPKcz(m, int32(8517121), v6)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			m.ExcPending = 0
			m.G0 = v6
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
			v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))))
			if v31 < int32(0) {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
				if v35 == int32(0) {
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v39 == int32(0) {
					} else {
						v43 = F_malloc_usable_size(m, v35)
						mBase = m.M
						v46 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v43))
					}
				}
				F_dlfree(m, v35)
				mBase = m.M
			} else {
			}
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16855240, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v49
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49-int32(12))), 0, 4)))
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16855252, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v53)), 0, 4))) = v56
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16853964)
			v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
			if v60 < int32(0) {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				if v64 == int32(0) {
				} else {
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v68 == int32(0) {
					} else {
						v72 = F_malloc_usable_size(m, v64)
						mBase = m.M
						v75 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v72))
					}
				}
				F_dlfree(m, v64)
				mBase = m.M
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16853556)
			v81 = F__ZNSt3__26localeD1Ev(m, l0+int32(8))
			mBase = m.M
			v82 = m.ExcPending
			if v82 != 0 {
				return
			} else {
				v85 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(56))
				mBase = m.M
				v86 = m.ExcPending
				if v86 != 0 {
					return
				} else {
					m.G0 = v6 + int32(16)
					return
				}
			}
		}
	}
}

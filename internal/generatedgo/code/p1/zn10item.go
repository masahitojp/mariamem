package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10Item_cache19create_tmp_field_exEP11st_mem_rootP5TABLEP13Tmp_field_srcPK15Tmp_field_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32, int32) int32)(m, v12, l0)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v20 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))) = uint8(v20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v20
			v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			if v26&int32(1) != 0 {
				v29 = int32(8951523)
			} else {
				v29 = v20
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v29
			v35 = F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE(m, v18, l1, l0+int32(52), v8+int32(4), l0, l2)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				m.G0 = v8 + int32(16)
				return v35
			}
		}
	}
}
func F__ZN10Item_cache5setupEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = l2
	v5 = int32(4)
	base.Simd_p_fx113(m, l2, l0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v9
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	v15 = v11 | v12&int32(32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v15)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		if v19 == int32(0) {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 152, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v25
		} else {
		}
		return int32(0)
	}
}
func F__ZN10Item_equal7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
		m.T0[v5].(func(*base.Module, int32))(m, v3)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = int32(0)
			return
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = int32(0)
		return
	}
}
func F__ZN10Item_field15make_send_fieldEP3THDP10Send_field(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 360, 4)))
	m.T0[v6].(func(*base.Module, int32, int32))(m, v4, l2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		if v9 != 0 {
			v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 8))) = v10
		} else {
		}
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		if v12 != 0 {
			v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 8))) = v13
		} else {
		}
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
		if v15 != 0 {
			v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 8))) = v16
		} else {
		}
		return
	}
}
func F__ZN10Item_field16val_int_endpointEbPb(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 132, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int64(0)
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v11 != 0 {
			v12 = int64(-9223372036854775807 - 1)
		} else {
			v12 = v7
		}
		return v12
	}
}
func F__ZN10Item_field17fix_after_pulloutEP13st_select_lexPP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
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
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	v5 = int32(0)
	v6, v6__h = 0x0, 0x0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v7 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l1 == v21 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v21 = v5
	goto L1
L3:
	;
	goto L4
L4:
	;
	v12 = v7
	goto L5
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4)))
	if v16 != 0 {
		v12 = v16
		goto L5
	} else {
		goto L7
	}
L6:
	;
	v21 = v12
	goto L1
L7:
	;
	goto L6
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = int32(0)
	goto L10
L9:
	;
	goto L10
L10:
	;
	v26 = m.G0
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if v27 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return
L12:
	;
	v32 = v27
	goto L13
L13:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4)))
	if v36 != l1 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if l3 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L15:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v38 != 0 {
		v32 = v38
		goto L13
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	goto L14
L18:
	;
	goto L11
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v107
	goto L11
L20:
	;
	v107 = l1 + int32(44)
	goto L19
L21:
	;
	goto L22
L22:
	;
	goto L23
L23:
	;
	v43 = m.G1
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(372))), 0, 4)))
	goto L26
L24:
	;
	if v48 == int32(0) {
		goto L11
	} else {
		goto L30
	}
L25:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v48 = F_thd_alloc(m, v46, int32(44))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	goto L24
L28:
	;
	return
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L30:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 8))) = int64(0)
	v60, v60__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v48, int32(16), v60, v60__h)
	v63 = int32(0)
	base.Simd_p_v128_store(m, v48, v63, v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 40, 4))) = v63
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 1))) = uint8(v63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 4))) = int32(4229)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
	if l1 != v73 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v81
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 20, 4)))
	if v86 != 0 {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	if v72 == int32(0) {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	v78 = v72
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v78
	goto L31
L35:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v78 = v77
	goto L34
L36:
	;
	v87 = l1
	goto L38
L37:
	;
	v87 = int32(0)
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4))) = v87
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v90
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = v93
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 4))) = v96
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 28, 4))) = v99
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 1))) = uint8(v102)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 40, 4))) = v105
	v107 = v48
	goto L19
}
func F__ZN10Item_field18update_used_tablesEv(m *base.Module, l0 int32) {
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
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v9 == int32(0) {
		m.G0 = v7 + int32(16)
		return
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
		if v12 == int32(0) {
			m.G0 = v7 + int32(16)
			return
		} else {
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8)))
			v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 8))) = v15 & v16
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4)))
			if v19 == int32(0) {
				m.G0 = v7 + int32(16)
				return
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 100, 2))))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v31 = v26 + int32(base.Ui32(v23)>>(uint(int32(3))%32))&int32(536870904)
				v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
				v34 = base.I64_extend_i32_u(v23)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = v32 | int64(1)<<(uint(v34)%64)
				if base.I32_wrap_i64(int64(base.Ui64(v32)>>(uint(v34)%64)))&int32(1) != 0 {
					m.G0 = v7 + int32(16)
					return
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 124, 4)))
					if v42 == int32(0) {
						m.G0 = v7 + int32(16)
						return
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
						v46 = int64(4294967784)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = v46
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 408, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = v46
						v54 = m.T0[v49].(func(*base.Module, int32, int32, int32, int32) int32)(m, v45, v7, int32(0), int32(1))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return
						} else {
							m.G0 = v7 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN10Item_field19replace_equal_fieldEP3THDPh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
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
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v5 == int32(0) {
		v39 = l0
		return v39
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		if v5 != v8 {
			v39 = l0
			return v39
		} else {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 144, 1))))
			if v10 == int32(1) {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 132, 4)))
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
				if v14 != 0 {
					v39 = v14
					return v39
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v17 = F__ZN10Item_equal9get_firstEP13st_join_tableP4Item(m, v5, v16, l0)
					mBase = m.M
					v20 = m.ExcPending
					if v20 != 0 {
						return int32(0)
					} else {
						if v17 == int32(0) {
							v39 = l0
							return v39
						} else {
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 396, 4)))
							v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v17)
							mBase = m.M
							v26 = m.ExcPending
							if v26 != 0 {
								return int32(0)
							} else {
								if v25 == int32(0) {
									v39 = l0
									return v39
								} else {
									v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
									v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 152, 4)))
									v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
									v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 144, 4)))
									v33 = m.T0[v32].(func(*base.Module, int32, int32) int32)(m, v29, v30)
									mBase = m.M
									v34 = m.ExcPending
									if v34 != 0 {
										return int32(0)
									} else {
										if v33 == int32(0) {
											v39 = v25
										} else {
											v39 = l0
										}
										return v39
									}
								}
							}
						}
					}
				}
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v17 = F__ZN10Item_equal9get_firstEP13st_join_tableP4Item(m, v5, v16, l0)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					if v17 == int32(0) {
						v39 = l0
						return v39
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 396, 4)))
						v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v17)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							if v25 == int32(0) {
								v39 = l0
								return v39
							} else {
								v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
								v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 152, 4)))
								v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 144, 4)))
								v33 = m.T0[v32].(func(*base.Module, int32, int32) int32)(m, v29, v30)
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return int32(0)
								} else {
									if v33 == int32(0) {
										v39 = v25
									} else {
										v39 = l0
									}
									return v39
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN10Item_field21load_data_set_no_dataEP3THDPK15Load_data_param(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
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
	var v33 int32
	_ = v33
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 1))))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 340, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32, int32, int32) int32)(m, v9, l1, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 == int32(0) {
			v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10072, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10072, 8))) = v19 + int64(1)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1044, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 688, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v28
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1261), v25, v7)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				m.G0 = v7 + int32(16)
				return v13
			}
		} else {
			m.G0 = v7 + int32(16)
			return v13
		}
	}
}
func F__ZN10Item_field30get_context_for_vcol_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v3 == int32(0) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v6
	} else {
	}
	return int32(0)
}
func F__ZN10Item_field36grouping_field_transformer_for_whereEP3THDPh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	v6 = F__Z24find_matching_field_pairP4ItemR4ListI10Field_pairE(m, l0, l2+int32(444))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 852, 4)))
			v13 = m.T0[v12].(func(*base.Module, int32, int32) int32)(m, v10, l1)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				if v13 == int32(0) {
					return int32(0)
				} else {
					v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 2))))
					v21 = v19 | int32(1024)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 2))) = uint16(v21)
					v23 = v13
					return v23
				}
			}
		} else {
			v23 = l0
			return v23
		}
	}
}
func F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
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
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int64
	_ = v78
	var v82 int64
	_ = v82
	var v85 int64
	_ = v85
	var v89 int64
	_ = v89
	var v92 int64
	_ = v92
	var v95 int64
	_ = v95
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int64
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int64
	_ = v134
	var v139 int32
	_ = v139
	var v142 int64
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v152 int64
	_ = v152
	var v153 int64
	_ = v153
	var v156 int64
	_ = v156
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	v12 = m.G0
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v16 != 0 {
		v17 = F_strlen(m, v16)
		mBase = m.M
		v18 = v17
	} else {
		v18 = int32(0)
	}
	v19 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v19
	v21 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v21)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v21
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v19
	v35, v35__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(32), v35, v35__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v21)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(-72057594037927932)
	v42 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v42)
	if v28&int32(4096) != 0 {
		v48 = int32(223)
	} else {
		v48 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v48
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v51
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v51
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l0
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 2320, 4)))
	if v58 == int32(0) {
	} else {
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 560, 4)))
		v62 = int32(1)
		if base.Ui32(v62) < base.Ui32(v61-v62) {
		} else {
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 512, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 512, 4))) = v66 + int32(1)
		}
	}
	v70 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16259232)
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v76 = v74 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v76)
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 344, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 8))) = v78
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v82
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 344, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v85
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = int32(131071)
	v92 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8))) = v92
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = v89
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v70
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 1))) = uint8(v70)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = int32(16264684)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16263796)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v95
	v109 = base.I32_wrap_i64(v85)
	if v109 != 0 {
		v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v114 = F_strmake_root(m, v110, v109, base.I32_wrap_i64(int64(base.Ui64(v85)>>(uint(int64(32))%64))))
		mBase = m.M
		v115 = m.ExcPending
		if v115 != 0 {
			v165 = int32(m.ExcTag)
			v166 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v12
			v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
			mBase = m.M
			v172 = m.ExcPending
			if v172 != 0 {
			} else {
				{
					m.ExcTag = uint32(v165)
					m.ExcVals[0] = uint64(v166)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			if v114 != 0 {
				v120 = v85 & int64(-4294967296)
			} else {
				v120 = int64(0)
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 8))) = base.I64_extend_i32_u(v114) | v120
			v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
			v124 = v123
			if v124 != 0 {
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
				v127 = F_strmake_root(m, v125, v124, v126)
				mBase = m.M
				v128 = m.ExcPending
				if v128 != 0 {
					v165 = int32(m.ExcTag)
					v166 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
					mBase = m.M
					v172 = m.ExcPending
					if v172 != 0 {
					} else {
						{
							m.ExcTag = uint32(v165)
							m.ExcVals[0] = uint64(v166)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v127 != 0 {
						v134 = base.I64_extend_i32_u(v126) << (uint(int64(32)) % 64)
					} else {
						v134 = int64(0)
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 8))) = base.I64_extend_i32_u(v127) | v134
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
					if v139 == int32(0) {
						v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
						v156 = v142
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v156
						F__ZN10Item_field9set_fieldEP5Field(m, l0, l3)
						mBase = m.M
						v160 = m.ExcPending
						if v160 != 0 {
							v165 = int32(m.ExcTag)
							v166 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
							mBase = m.M
							v172 = m.ExcPending
							if v172 != 0 {
							} else {
								{
									m.ExcTag = uint32(v165)
									m.ExcVals[0] = uint64(v166)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
							v176 = v174 | int32(4)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v176)
							return l0
						}
					} else {
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
						v145 = F_strmake_root(m, v143, v139, v144)
						mBase = m.M
						v146 = m.ExcPending
						if v146 != 0 {
							v165 = int32(m.ExcTag)
							v166 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
							mBase = m.M
							v172 = m.ExcPending
							if v172 != 0 {
							} else {
								{
									m.ExcTag = uint32(v165)
									m.ExcVals[0] = uint64(v166)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							if v145 != 0 {
								v152 = base.I64_extend_i32_u(v144) << (uint(int64(32)) % 64)
							} else {
								v152 = int64(0)
							}
							v153 = base.I64_extend_i32_u(v145) | v152
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v153
							v156 = v153
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v156
							F__ZN10Item_field9set_fieldEP5Field(m, l0, l3)
							mBase = m.M
							v160 = m.ExcPending
							if v160 != 0 {
								v165 = int32(m.ExcTag)
								v166 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
								mBase = m.M
								v172 = m.ExcPending
								if v172 != 0 {
								} else {
									{
										m.ExcTag = uint32(v165)
										m.ExcVals[0] = uint64(v166)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
								v176 = v174 | int32(4)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v176)
								return l0
							}
						}
					}
				}
			} else {
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
				if v139 == int32(0) {
					v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
					v156 = v142
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v156
					F__ZN10Item_field9set_fieldEP5Field(m, l0, l3)
					mBase = m.M
					v160 = m.ExcPending
					if v160 != 0 {
						v165 = int32(m.ExcTag)
						v166 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
						mBase = m.M
						v172 = m.ExcPending
						if v172 != 0 {
						} else {
							{
								m.ExcTag = uint32(v165)
								m.ExcVals[0] = uint64(v166)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
						v176 = v174 | int32(4)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v176)
						return l0
					}
				} else {
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
					v145 = F_strmake_root(m, v143, v139, v144)
					mBase = m.M
					v146 = m.ExcPending
					if v146 != 0 {
						v165 = int32(m.ExcTag)
						v166 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
						mBase = m.M
						v172 = m.ExcPending
						if v172 != 0 {
						} else {
							{
								m.ExcTag = uint32(v165)
								m.ExcVals[0] = uint64(v166)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						if v145 != 0 {
							v152 = base.I64_extend_i32_u(v144) << (uint(int64(32)) % 64)
						} else {
							v152 = int64(0)
						}
						v153 = base.I64_extend_i32_u(v145) | v152
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v153
						v156 = v153
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v156
						F__ZN10Item_field9set_fieldEP5Field(m, l0, l3)
						mBase = m.M
						v160 = m.ExcPending
						if v160 != 0 {
							v165 = int32(m.ExcTag)
							v166 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
							mBase = m.M
							v172 = m.ExcPending
							if v172 != 0 {
							} else {
								{
									m.ExcTag = uint32(v165)
									m.ExcVals[0] = uint64(v166)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
							v176 = v174 | int32(4)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v176)
							return l0
						}
					}
				}
			}
		}
	} else {
		v124 = v16
		if v124 != 0 {
			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
			v127 = F_strmake_root(m, v125, v124, v126)
			mBase = m.M
			v128 = m.ExcPending
			if v128 != 0 {
				v165 = int32(m.ExcTag)
				v166 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
				mBase = m.M
				v172 = m.ExcPending
				if v172 != 0 {
				} else {
					{
						m.ExcTag = uint32(v165)
						m.ExcVals[0] = uint64(v166)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				if v127 != 0 {
					v134 = base.I64_extend_i32_u(v126) << (uint(int64(32)) % 64)
				} else {
					v134 = int64(0)
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 8))) = base.I64_extend_i32_u(v127) | v134
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
				if v139 == int32(0) {
					v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
					v156 = v142
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v156
					F__ZN10Item_field9set_fieldEP5Field(m, l0, l3)
					mBase = m.M
					v160 = m.ExcPending
					if v160 != 0 {
						v165 = int32(m.ExcTag)
						v166 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
						mBase = m.M
						v172 = m.ExcPending
						if v172 != 0 {
						} else {
							{
								m.ExcTag = uint32(v165)
								m.ExcVals[0] = uint64(v166)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
						v176 = v174 | int32(4)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v176)
						return l0
					}
				} else {
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
					v145 = F_strmake_root(m, v143, v139, v144)
					mBase = m.M
					v146 = m.ExcPending
					if v146 != 0 {
						v165 = int32(m.ExcTag)
						v166 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
						mBase = m.M
						v172 = m.ExcPending
						if v172 != 0 {
						} else {
							{
								m.ExcTag = uint32(v165)
								m.ExcVals[0] = uint64(v166)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						if v145 != 0 {
							v152 = base.I64_extend_i32_u(v144) << (uint(int64(32)) % 64)
						} else {
							v152 = int64(0)
						}
						v153 = base.I64_extend_i32_u(v145) | v152
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v153
						v156 = v153
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v156
						F__ZN10Item_field9set_fieldEP5Field(m, l0, l3)
						mBase = m.M
						v160 = m.ExcPending
						if v160 != 0 {
							v165 = int32(m.ExcTag)
							v166 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
							mBase = m.M
							v172 = m.ExcPending
							if v172 != 0 {
							} else {
								{
									m.ExcTag = uint32(v165)
									m.ExcVals[0] = uint64(v166)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
							v176 = v174 | int32(4)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v176)
							return l0
						}
					}
				}
			}
		} else {
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			if v139 == int32(0) {
				v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
				v156 = v142
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v156
				F__ZN10Item_field9set_fieldEP5Field(m, l0, l3)
				mBase = m.M
				v160 = m.ExcPending
				if v160 != 0 {
					v165 = int32(m.ExcTag)
					v166 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
					mBase = m.M
					v172 = m.ExcPending
					if v172 != 0 {
					} else {
						{
							m.ExcTag = uint32(v165)
							m.ExcVals[0] = uint64(v166)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
					v176 = v174 | int32(4)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v176)
					return l0
				}
			} else {
				v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				v145 = F_strmake_root(m, v143, v139, v144)
				mBase = m.M
				v146 = m.ExcPending
				if v146 != 0 {
					v165 = int32(m.ExcTag)
					v166 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
					mBase = m.M
					v172 = m.ExcPending
					if v172 != 0 {
					} else {
						{
							m.ExcTag = uint32(v165)
							m.ExcVals[0] = uint64(v166)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v145 != 0 {
						v152 = base.I64_extend_i32_u(v144) << (uint(int64(32)) % 64)
					} else {
						v152 = int64(0)
					}
					v153 = base.I64_extend_i32_u(v145) | v152
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v153
					v156 = v153
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v156
					F__ZN10Item_field9set_fieldEP5Field(m, l0, l3)
					mBase = m.M
					v160 = m.ExcPending
					if v160 != 0 {
						v165 = int32(m.ExcTag)
						v166 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						v169 = F__ZN16Item_basic_valueD2Ev(m, l0)
						mBase = m.M
						v172 = m.ExcPending
						if v172 != 0 {
						} else {
							{
								m.ExcTag = uint32(v165)
								m.ExcVals[0] = uint64(v166)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
						v176 = v174 | int32(4)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v176)
						return l0
					}
				}
			}
		}
	}
}
func F__ZN10Item_float8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 float64
	_ = v2
	v2 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	return base.F64_ne(v2, float64(0))
}
func F__ZN10Item_ident24change_context_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l1
	return int32(0)
}
func F__ZN10Item_param25raise_error_not_evaluableEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v3 = m.G1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(372))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 2516, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4)))
	F_my_message(m, int32(4032), v9, int32(0))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		return
	}
}
func F__ZN10Item_param5resetEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	if base.Ui32(int32(256)) <= base.Ui32(v2) {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 1))))
		if v5 == int32(1) {
			v8 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 1))) = uint8(v8)
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
			F_my_free(m, v10)
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return
			} else {
				v15, v15__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0+int32(228), int32(0), v15, v15__h)
				v20 = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v20
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v20
				v24 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v24
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v24
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v24)
				v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				v34 = v32 | int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v34)
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
				if v39&int32(4096) != 0 {
					v42 = int32(223)
				} else {
					v42 = int32(255)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v42
				return
			}
		} else {
			v15, v15__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0+int32(228), int32(0), v15, v15__h)
			v20 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v20
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v24)
			v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v34 = v32 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v34)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
			if v39&int32(4096) != 0 {
				v42 = int32(223)
			} else {
				v42 = int32(255)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v42
			return
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4))) = int32(0)
		v20 = int32(18519724)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v20
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v20
		v24 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v24
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v24
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v24)
		v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		v34 = v32 | int32(1)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v34)
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
		if v39&int32(4096) != 0 {
			v42 = int32(223)
		} else {
			v42 = int32(255)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v42
		return
	}
}
func F__ZN10Item_param7is_nullEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	return base.B2i32(v2 == int32(1))
}
func F__ZN10Item_param7set_strEPKcmPK15charset_info_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v17 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l0+int32(224), l1, l2, l3, l4, v11+int32(12))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 == int32(0) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))))
			if v26 == int32(1) {
				v29 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))) = uint8(v29)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
				F_my_free(m, v31)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v34 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v34
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v24
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v25
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v23
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l4
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
					v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
					v48 = v46 & int32(65534)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v34)
					if v44&int32(4096) != 0 {
						v56 = int32(223)
					} else {
						v56 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v56
					m.G0 = v11 + int32(16)
					return v17
				}
			} else {
				v34 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v24
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v25
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v23
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l4
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
				v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				v48 = v46 & int32(65534)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v34)
				if v44&int32(4096) != 0 {
					v56 = int32(223)
				} else {
					v56 = int32(255)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v56
				m.G0 = v11 + int32(16)
				return v17
			}
		} else {
			m.G0 = v11 + int32(16)
			return v17
		}
	}
}

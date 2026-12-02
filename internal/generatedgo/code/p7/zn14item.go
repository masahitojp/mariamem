package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Item_aes_cryptD2Ev(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16531200)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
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
func F__ZN14Item_bool_func31raise_note_if_key_become_unusedEP3THDRK9Item_args(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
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
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v102 int64
	_ = v102
	var v105 int64
	_ = v105
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int64
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1952, 1))))
	if v18&int32(2) == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(32)
	return
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v23 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v27 = v16 + int32(12)
	v34 = v4
	v40 = v4
	goto L4
L4:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v34)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v34)), 0, 4)))
	if v43 == v46 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	v173 = v40 + int32(1)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v173) < base.Ui32(v174) {
		v34 = v34 + int32(4)
		v40 = v173
		goto L4
	} else {
		goto L43
	}
L7:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 396, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v43)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return
L9:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 112, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v50)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	if v54 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 152, 4)))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 97, 1))))
	if v57&int32(64) == int32(0) {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v62, v62__h = 0x0, 0x0
	v63 = int32(0)
	base.Simd_p_v128_store(m, v27, v63, v62, v62__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 2))) = uint16(v63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(18519724)
	goto L13
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 296, 4)))
	m.T0[v73].(func(*base.Module, int32, int32, int32))(m, l0, v16+int32(8), int32(105))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L25
L15:
	;
	v76 = int32(m.ExcTag)
	v77 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))))
	if v80 == int32(1) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v83 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))) = uint8(v83)
	goto L20
L18:
	;
	goto L19
L19:
	;
	{
		m.ExcTag = uint32(v76)
		m.ExcVals[0] = uint64(v77)
		m.ExcPending = 1
	}
	goto L8
L20:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	F_my_free(m, v85)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L19
L22:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L8
	} else {
		goto L24
	}
L23:
	;
	goto L21
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	v95 = m.G0
	v97 = v95 - int32(32)
	m.G0 = v97
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 344, 8)))
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 352, 8)))
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(8))), 4, 8)))
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 24, 8)))
	v109 = int64(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(16))), 0, 8))) = base.I64_rotl(v108, v109)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(24))), 0, 8))) = base.I64_rotl(v105, v109)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 8))) = base.I64_rotl(v102, v109)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 8))) = base.I64_rotl(v101, v109)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(1105), int32(8745587), v97)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))))
	if v150 != int32(1) {
		goto L6
	} else {
		goto L37
	}
L27:
	;
	v131 = int32(m.ExcTag)
	v132 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))))
	if v135 == int32(1) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	m.G0 = v97 + int32(32)
	goto L26
L29:
	;
	v138 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))) = uint8(v138)
	goto L32
L30:
	;
	goto L31
L31:
	;
	{
		m.ExcTag = uint32(v131)
		m.ExcVals[0] = uint64(v132)
		m.ExcPending = 1
	}
	goto L8
L32:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	F_my_free(m, v140)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L31
L34:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L8
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L37:
	;
	v153 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 1))) = uint8(v153)
	goto L38
L38:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	F_my_free(m, v155)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L6
L40:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L8
	} else {
		goto L42
	}
L41:
	;
	goto L39
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L43:
	;
	goto L5
}
func F__ZN14Item_cache_row10keep_arrayEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v2)
	return
}
func F__ZN14Item_cache_row7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 880, 4)))
	m.T0[v3].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		v6 = int32(61)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v6)
		v8 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v8)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		if v10 != 0 {
			v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v11
		} else {
		}
		v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		v15 = v13 & int32(65531)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v15)
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
		if v17 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = int32(0)
		} else {
		}
		return
	}
}
func F__ZN14Item_cache_row8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(1)
	F_my_error(m, int32(1241), int32(0), v7)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return int32(1)
	}
}
func F__ZN14Item_case_expr14this_item_addrEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 108, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	return v5 + v6<<(uint(int32(2))%32)
}
func F__ZN14Item_composite7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	var v6 int32
	_ = v6
	F__ZN14Item_composite19illegal_method_callEPKc(m)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
func F__ZN14Item_copy_real13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 float64
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v4 == int32(1) {
		v7 = F__Z17set_field_to_nullP5Field(m, l1)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			return v7
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v12 != 0 {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
			v17 = v13 & (v14 ^ int32(-1))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v17)
		} else {
		}
		v19 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, float64) int32)(m, l1, v19)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			return v22
		}
	}
}
func F__ZN14Item_copy_real4copyEv(m *base.Module, l0 int32) {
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
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 128, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) float64)(m, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v6
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v10)
		return
	}
}
func F__ZN14Item_func_conv7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v29 int64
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
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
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
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int64
	_ = v117
	var v118 int32
	_ = v118
	var v122 int64
	_ = v122
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v150 int64
	_ = v150
	var v151 int32
	_ = v151
	var v159 int64
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v183 int64
	_ = v183
	var v184 int64
	_ = v184
	var v186 int32
	_ = v186
	var v195 int32
	_ = v195
	var v196 int64
	_ = v196
	var v201 int32
	_ = v201
	var v205 int64
	_ = v205
	var v207 int32
	_ = v207
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v272 int32
	_ = v272
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v322 int32
	_ = v322
	v13 = m.G0
	v15 = v13 - int32(96)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 148, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32) int32)(m, v18, l1)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 132, 4)))
		v29 = m.T0[v28].(func(*base.Module, int32) int64)(m, v26)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
			v35 = m.T0[v34].(func(*base.Module, int32) int64)(m, v32)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 74, 1))))
				if v39 != 0 {
					v72 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
					v322 = int32(0)
					m.G0 = v15 + int32(96)
					return v322
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 74, 1))))
					if v41 != 0 {
						v72 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
						v322 = int32(0)
						m.G0 = v15 + int32(96)
						return v322
					} else {
						v42 = base.I32_wrap_i64(v35)
						if v42 == int32(-2147483648) {
							v72 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
							v322 = int32(0)
							m.G0 = v15 + int32(96)
							return v322
						} else {
							v45 = base.I32_wrap_i64(v29)
							if v45 == int32(-2147483648) {
								v72 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
								v322 = int32(0)
								m.G0 = v15 + int32(96)
								return v322
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
								v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 74, 1))))
								if v49&int32(1) != 0 {
									v72 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
									v322 = int32(0)
									m.G0 = v15 + int32(96)
									return v322
								} else {
									v53 = v42 >> (uint(int32(31)) % 32)
									if base.Ui32(v42^v53-v53-int32(63)) < base.Ui32(int32(-61)) {
										v72 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
										v322 = int32(0)
										m.G0 = v15 + int32(96)
										return v322
									} else {
										v61 = v45 >> (uint(int32(31)) % 32)
										if base.Ui32(v45^v61-v61-int32(63)) < base.Ui32(int32(-61)) {
											v72 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
											v322 = int32(0)
											m.G0 = v15 + int32(96)
											return v322
										} else {
											v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
											if v68 != 0 {
												v74 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v74)
												v77 = base.B2i32(v74 <= v45)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v77)
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 92, 4)))
												v82 = m.T0[v81].(func(*base.Module, int32) int32)(m, v79)
												mBase = m.M
												v83 = m.ExcPending
												if v83 != 0 {
													return int32(0)
												} else {
													v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
													v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 28, 4)))
													v86 = m.T0[v85].(func(*base.Module, int32) int32)(m, v82)
													mBase = m.M
													v87 = m.ExcPending
													if v87 != 0 {
														return int32(0)
													} else {
														if v86 == int32(16) {
															v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
															v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
															v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
															v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 132, 4)))
															v94 = m.T0[v93].(func(*base.Module, int32) int64)(m, v91)
															mBase = m.M
															v95 = m.ExcPending
															if v95 != 0 {
																return int32(0)
															} else {
																v122 = v94
																v124 = v15 + int32(16)
																v132 = m.G0
																v134 = v132 - int32(80)
																if v42 < int32(0) {
																	if base.Ui32(v42+int32(1)) < base.Ui32(int32(-61)) {
																		v283 = int32(0)
																	} else {
																		if v122 < int64(0) {
																			v144 = int32(45)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v144)
																			v150 = int64(0) - v122
																			v151 = v15 + int32(17)
																		} else {
																			v150 = v122
																			v151 = v124
																		}
																		v159 = v150
																		v160 = v151
																		v161 = int32(0) - v42
																		if v159 == int64(0) {
																			v164 = int32(48)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 2))) = uint16(v164)
																			v283 = v160 + int32(1)
																		} else {
																			if base.Ui32(v42-int32(37)) < base.Ui32(int32(-73)) {
																				v176 = int32(9690320)
																			} else {
																				v176 = int32(9690384)
																			}
																			v177 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 64, 1))) = uint8(v177)
																			v180 = v134 - int32(-64)
																			if base.Ui64(int64(2147483648)) <= base.Ui64(v159) {
																				v183 = base.I64_extend_i32_u(v161)
																				v184 = v159
																				v186 = v180
																				for {
																					v195 = v186 - int32(1)
																					v196 = base.I64_div_u_s(v184, v183)
																					v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+base.I32_wrap_i64(v184-v196*v183))), 0, 1))))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))) = uint8(v201)
																					if base.Ui64(int64(2147483647)) < base.Ui64(v196) {
																						v184 = v196
																						v186 = v195
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v205 = v196
																				v207 = v195
																			} else {
																				v205 = v159
																				v207 = v180
																			}
																			v220 = base.I32_wrap_i64(v205)
																			v222 = v207 + int32(1)
																			for {
																				v230 = base.I32_div_u_s(v220, v161)
																				v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+(v220-v230*v161)&int32(255))), 0, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222-int32(2))), 0, 1))) = uint8(v236)
																				v239 = v222 - int32(1)
																				if base.Ui32(v161) <= base.Ui32(v220) {
																					v220 = v230
																					v222 = v239
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v236)
																			if v236 != 0 {
																				v245 = int32(0)
																				for {
																					v254 = int32(1)
																					v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v239)), 0, 1))))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v245+v254)), 0, 1))) = uint8(v257)
																					v260 = v245 + v254
																					if v257 != 0 {
																						v245 = v260
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v272 = v160 + v260
																			} else {
																				v272 = v160
																			}
																			v283 = v272
																		}
																	}
																} else {
																	if base.Ui32(int32(-61)) <= base.Ui32(v42-int32(63)) {
																		v159 = v122
																		v160 = v124
																		v161 = v42
																		if v159 == int64(0) {
																			v164 = int32(48)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 2))) = uint16(v164)
																			v283 = v160 + int32(1)
																		} else {
																			if base.Ui32(v42-int32(37)) < base.Ui32(int32(-73)) {
																				v176 = int32(9690320)
																			} else {
																				v176 = int32(9690384)
																			}
																			v177 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 64, 1))) = uint8(v177)
																			v180 = v134 - int32(-64)
																			if base.Ui64(int64(2147483648)) <= base.Ui64(v159) {
																				v183 = base.I64_extend_i32_u(v161)
																				v184 = v159
																				v186 = v180
																				for {
																					v195 = v186 - int32(1)
																					v196 = base.I64_div_u_s(v184, v183)
																					v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+base.I32_wrap_i64(v184-v196*v183))), 0, 1))))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))) = uint8(v201)
																					if base.Ui64(int64(2147483647)) < base.Ui64(v196) {
																						v184 = v196
																						v186 = v195
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v205 = v196
																				v207 = v195
																			} else {
																				v205 = v159
																				v207 = v180
																			}
																			v220 = base.I32_wrap_i64(v205)
																			v222 = v207 + int32(1)
																			for {
																				v230 = base.I32_div_u_s(v220, v161)
																				v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+(v220-v230*v161)&int32(255))), 0, 1))))
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222-int32(2))), 0, 1))) = uint8(v236)
																				v239 = v222 - int32(1)
																				if base.Ui32(v161) <= base.Ui32(v220) {
																					v220 = v230
																					v222 = v239
																					continue
																				} else {
																					break
																				}
																				break
																			}
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v236)
																			if v236 != 0 {
																				v245 = int32(0)
																				for {
																					v254 = int32(1)
																					v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v239)), 0, 1))))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v245+v254)), 0, 1))) = uint8(v257)
																					v260 = v245 + v254
																					if v257 != 0 {
																						v245 = v260
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v272 = v160 + v260
																			} else {
																				v272 = v160
																			}
																			v283 = v272
																		}
																	} else {
																		v283 = int32(0)
																	}
																}
																v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
																if v283 != 0 {
																	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 13, 1))))
																	if v285&int32(32) == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v284
																		v304 = v15 + int32(16)
																		v308 = F__ZN13Binary_string4copyEPKcm(m, l1+int32(4), v304, v283-v304)
																		mBase = m.M
																		v309 = m.ExcPending
																		if v309 != 0 {
																			return int32(0)
																		} else {
																			if v308 == int32(0) {
																				v322 = l1
																			} else {
																				v312 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v312)
																				v322 = int32(0)
																			}
																			m.G0 = v15 + int32(96)
																			return v322
																		}
																	} else {
																		v291 = v15 + int32(16)
																		v298 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l1, v291, v283-v291, int32(18519836), v284, v15+int32(8))
																		mBase = m.M
																		v299 = m.ExcPending
																		if v299 != 0 {
																			return int32(0)
																		} else {
																			if v298 != 0 {
																				v312 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v312)
																				v322 = int32(0)
																			} else {
																				v322 = l1
																			}
																			m.G0 = v15 + int32(96)
																			return v322
																		}
																	}
																} else {
																	v291 = v15 + int32(16)
																	v298 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l1, v291, v283-v291, int32(18519836), v284, v15+int32(8))
																	mBase = m.M
																	v299 = m.ExcPending
																	if v299 != 0 {
																		return int32(0)
																	} else {
																		if v298 != 0 {
																			v312 = int32(1)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v312)
																			v322 = int32(0)
																		} else {
																			v322 = l1
																		}
																		m.G0 = v15 + int32(96)
																		return v322
																	}
																}
															}
														} else {
															v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
															v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
															v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
															if v77 == int32(0) {
																v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 104, 4)))
																v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 64, 4)))
																v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, v98, v97, v96, int32(0)-v45, v15+int32(92), v15+int32(12))
																mBase = m.M
																v110 = m.ExcPending
																if v110 != 0 {
																	return int32(0)
																} else {
																	v122 = v109
																	v124 = v15 + int32(16)
																	v132 = m.G0
																	v134 = v132 - int32(80)
																	if v42 < int32(0) {
																		if base.Ui32(v42+int32(1)) < base.Ui32(int32(-61)) {
																			v283 = int32(0)
																		} else {
																			if v122 < int64(0) {
																				v144 = int32(45)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v144)
																				v150 = int64(0) - v122
																				v151 = v15 + int32(17)
																			} else {
																				v150 = v122
																				v151 = v124
																			}
																			v159 = v150
																			v160 = v151
																			v161 = int32(0) - v42
																			if v159 == int64(0) {
																				v164 = int32(48)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 2))) = uint16(v164)
																				v283 = v160 + int32(1)
																			} else {
																				if base.Ui32(v42-int32(37)) < base.Ui32(int32(-73)) {
																					v176 = int32(9690320)
																				} else {
																					v176 = int32(9690384)
																				}
																				v177 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 64, 1))) = uint8(v177)
																				v180 = v134 - int32(-64)
																				if base.Ui64(int64(2147483648)) <= base.Ui64(v159) {
																					v183 = base.I64_extend_i32_u(v161)
																					v184 = v159
																					v186 = v180
																					for {
																						v195 = v186 - int32(1)
																						v196 = base.I64_div_u_s(v184, v183)
																						v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+base.I32_wrap_i64(v184-v196*v183))), 0, 1))))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))) = uint8(v201)
																						if base.Ui64(int64(2147483647)) < base.Ui64(v196) {
																							v184 = v196
																							v186 = v195
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v205 = v196
																					v207 = v195
																				} else {
																					v205 = v159
																					v207 = v180
																				}
																				v220 = base.I32_wrap_i64(v205)
																				v222 = v207 + int32(1)
																				for {
																					v230 = base.I32_div_u_s(v220, v161)
																					v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+(v220-v230*v161)&int32(255))), 0, 1))))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222-int32(2))), 0, 1))) = uint8(v236)
																					v239 = v222 - int32(1)
																					if base.Ui32(v161) <= base.Ui32(v220) {
																						v220 = v230
																						v222 = v239
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v236)
																				if v236 != 0 {
																					v245 = int32(0)
																					for {
																						v254 = int32(1)
																						v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v239)), 0, 1))))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v245+v254)), 0, 1))) = uint8(v257)
																						v260 = v245 + v254
																						if v257 != 0 {
																							v245 = v260
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v272 = v160 + v260
																				} else {
																					v272 = v160
																				}
																				v283 = v272
																			}
																		}
																	} else {
																		if base.Ui32(int32(-61)) <= base.Ui32(v42-int32(63)) {
																			v159 = v122
																			v160 = v124
																			v161 = v42
																			if v159 == int64(0) {
																				v164 = int32(48)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 2))) = uint16(v164)
																				v283 = v160 + int32(1)
																			} else {
																				if base.Ui32(v42-int32(37)) < base.Ui32(int32(-73)) {
																					v176 = int32(9690320)
																				} else {
																					v176 = int32(9690384)
																				}
																				v177 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 64, 1))) = uint8(v177)
																				v180 = v134 - int32(-64)
																				if base.Ui64(int64(2147483648)) <= base.Ui64(v159) {
																					v183 = base.I64_extend_i32_u(v161)
																					v184 = v159
																					v186 = v180
																					for {
																						v195 = v186 - int32(1)
																						v196 = base.I64_div_u_s(v184, v183)
																						v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+base.I32_wrap_i64(v184-v196*v183))), 0, 1))))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))) = uint8(v201)
																						if base.Ui64(int64(2147483647)) < base.Ui64(v196) {
																							v184 = v196
																							v186 = v195
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v205 = v196
																					v207 = v195
																				} else {
																					v205 = v159
																					v207 = v180
																				}
																				v220 = base.I32_wrap_i64(v205)
																				v222 = v207 + int32(1)
																				for {
																					v230 = base.I32_div_u_s(v220, v161)
																					v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+(v220-v230*v161)&int32(255))), 0, 1))))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222-int32(2))), 0, 1))) = uint8(v236)
																					v239 = v222 - int32(1)
																					if base.Ui32(v161) <= base.Ui32(v220) {
																						v220 = v230
																						v222 = v239
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v236)
																				if v236 != 0 {
																					v245 = int32(0)
																					for {
																						v254 = int32(1)
																						v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v239)), 0, 1))))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v245+v254)), 0, 1))) = uint8(v257)
																						v260 = v245 + v254
																						if v257 != 0 {
																							v245 = v260
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v272 = v160 + v260
																				} else {
																					v272 = v160
																				}
																				v283 = v272
																			}
																		} else {
																			v283 = int32(0)
																		}
																	}
																	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
																	if v283 != 0 {
																		v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 13, 1))))
																		if v285&int32(32) == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v284
																			v304 = v15 + int32(16)
																			v308 = F__ZN13Binary_string4copyEPKcm(m, l1+int32(4), v304, v283-v304)
																			mBase = m.M
																			v309 = m.ExcPending
																			if v309 != 0 {
																				return int32(0)
																			} else {
																				if v308 == int32(0) {
																					v322 = l1
																				} else {
																					v312 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v312)
																					v322 = int32(0)
																				}
																				m.G0 = v15 + int32(96)
																				return v322
																			}
																		} else {
																			v291 = v15 + int32(16)
																			v298 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l1, v291, v283-v291, int32(18519836), v284, v15+int32(8))
																			mBase = m.M
																			v299 = m.ExcPending
																			if v299 != 0 {
																				return int32(0)
																			} else {
																				if v298 != 0 {
																					v312 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v312)
																					v322 = int32(0)
																				} else {
																					v322 = l1
																				}
																				m.G0 = v15 + int32(96)
																				return v322
																			}
																		}
																	} else {
																		v291 = v15 + int32(16)
																		v298 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l1, v291, v283-v291, int32(18519836), v284, v15+int32(8))
																		mBase = m.M
																		v299 = m.ExcPending
																		if v299 != 0 {
																			return int32(0)
																		} else {
																			if v298 != 0 {
																				v312 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v312)
																				v322 = int32(0)
																			} else {
																				v322 = l1
																			}
																			m.G0 = v15 + int32(96)
																			return v322
																		}
																	}
																}
															} else {
																v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 104, 4)))
																v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 68, 4)))
																v117 = m.T0[v116].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, v98, v97, v96, v45, v15+int32(92), v15+int32(12))
																mBase = m.M
																v118 = m.ExcPending
																if v118 != 0 {
																	return int32(0)
																} else {
																	v122 = v117
																	v124 = v15 + int32(16)
																	v132 = m.G0
																	v134 = v132 - int32(80)
																	if v42 < int32(0) {
																		if base.Ui32(v42+int32(1)) < base.Ui32(int32(-61)) {
																			v283 = int32(0)
																		} else {
																			if v122 < int64(0) {
																				v144 = int32(45)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v144)
																				v150 = int64(0) - v122
																				v151 = v15 + int32(17)
																			} else {
																				v150 = v122
																				v151 = v124
																			}
																			v159 = v150
																			v160 = v151
																			v161 = int32(0) - v42
																			if v159 == int64(0) {
																				v164 = int32(48)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 2))) = uint16(v164)
																				v283 = v160 + int32(1)
																			} else {
																				if base.Ui32(v42-int32(37)) < base.Ui32(int32(-73)) {
																					v176 = int32(9690320)
																				} else {
																					v176 = int32(9690384)
																				}
																				v177 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 64, 1))) = uint8(v177)
																				v180 = v134 - int32(-64)
																				if base.Ui64(int64(2147483648)) <= base.Ui64(v159) {
																					v183 = base.I64_extend_i32_u(v161)
																					v184 = v159
																					v186 = v180
																					for {
																						v195 = v186 - int32(1)
																						v196 = base.I64_div_u_s(v184, v183)
																						v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+base.I32_wrap_i64(v184-v196*v183))), 0, 1))))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))) = uint8(v201)
																						if base.Ui64(int64(2147483647)) < base.Ui64(v196) {
																							v184 = v196
																							v186 = v195
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v205 = v196
																					v207 = v195
																				} else {
																					v205 = v159
																					v207 = v180
																				}
																				v220 = base.I32_wrap_i64(v205)
																				v222 = v207 + int32(1)
																				for {
																					v230 = base.I32_div_u_s(v220, v161)
																					v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+(v220-v230*v161)&int32(255))), 0, 1))))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222-int32(2))), 0, 1))) = uint8(v236)
																					v239 = v222 - int32(1)
																					if base.Ui32(v161) <= base.Ui32(v220) {
																						v220 = v230
																						v222 = v239
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v236)
																				if v236 != 0 {
																					v245 = int32(0)
																					for {
																						v254 = int32(1)
																						v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v239)), 0, 1))))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v245+v254)), 0, 1))) = uint8(v257)
																						v260 = v245 + v254
																						if v257 != 0 {
																							v245 = v260
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v272 = v160 + v260
																				} else {
																					v272 = v160
																				}
																				v283 = v272
																			}
																		}
																	} else {
																		if base.Ui32(int32(-61)) <= base.Ui32(v42-int32(63)) {
																			v159 = v122
																			v160 = v124
																			v161 = v42
																			if v159 == int64(0) {
																				v164 = int32(48)
																				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 2))) = uint16(v164)
																				v283 = v160 + int32(1)
																			} else {
																				if base.Ui32(v42-int32(37)) < base.Ui32(int32(-73)) {
																					v176 = int32(9690320)
																				} else {
																					v176 = int32(9690384)
																				}
																				v177 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 64, 1))) = uint8(v177)
																				v180 = v134 - int32(-64)
																				if base.Ui64(int64(2147483648)) <= base.Ui64(v159) {
																					v183 = base.I64_extend_i32_u(v161)
																					v184 = v159
																					v186 = v180
																					for {
																						v195 = v186 - int32(1)
																						v196 = base.I64_div_u_s(v184, v183)
																						v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+base.I32_wrap_i64(v184-v196*v183))), 0, 1))))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))) = uint8(v201)
																						if base.Ui64(int64(2147483647)) < base.Ui64(v196) {
																							v184 = v196
																							v186 = v195
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v205 = v196
																					v207 = v195
																				} else {
																					v205 = v159
																					v207 = v180
																				}
																				v220 = base.I32_wrap_i64(v205)
																				v222 = v207 + int32(1)
																				for {
																					v230 = base.I32_div_u_s(v220, v161)
																					v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+(v220-v230*v161)&int32(255))), 0, 1))))
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222-int32(2))), 0, 1))) = uint8(v236)
																					v239 = v222 - int32(1)
																					if base.Ui32(v161) <= base.Ui32(v220) {
																						v220 = v230
																						v222 = v239
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v236)
																				if v236 != 0 {
																					v245 = int32(0)
																					for {
																						v254 = int32(1)
																						v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v239)), 0, 1))))
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v245+v254)), 0, 1))) = uint8(v257)
																						v260 = v245 + v254
																						if v257 != 0 {
																							v245 = v260
																							continue
																						} else {
																							break
																						}
																						break
																					}
																					v272 = v160 + v260
																				} else {
																					v272 = v160
																				}
																				v283 = v272
																			}
																		} else {
																			v283 = int32(0)
																		}
																	}
																	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
																	if v283 != 0 {
																		v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 13, 1))))
																		if v285&int32(32) == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v284
																			v304 = v15 + int32(16)
																			v308 = F__ZN13Binary_string4copyEPKcm(m, l1+int32(4), v304, v283-v304)
																			mBase = m.M
																			v309 = m.ExcPending
																			if v309 != 0 {
																				return int32(0)
																			} else {
																				if v308 == int32(0) {
																					v322 = l1
																				} else {
																					v312 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v312)
																					v322 = int32(0)
																				}
																				m.G0 = v15 + int32(96)
																				return v322
																			}
																		} else {
																			v291 = v15 + int32(16)
																			v298 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l1, v291, v283-v291, int32(18519836), v284, v15+int32(8))
																			mBase = m.M
																			v299 = m.ExcPending
																			if v299 != 0 {
																				return int32(0)
																			} else {
																				if v298 != 0 {
																					v312 = int32(1)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v312)
																					v322 = int32(0)
																				} else {
																					v322 = l1
																				}
																				m.G0 = v15 + int32(96)
																				return v322
																			}
																		}
																	} else {
																		v291 = v15 + int32(16)
																		v298 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l1, v291, v283-v291, int32(18519836), v284, v15+int32(8))
																		mBase = m.M
																		v299 = m.ExcPending
																		if v299 != 0 {
																			return int32(0)
																		} else {
																			if v298 != 0 {
																				v312 = int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v312)
																				v322 = int32(0)
																			} else {
																				v322 = l1
																			}
																			m.G0 = v15 + int32(96)
																			return v322
																		}
																	}
																}
															}
														}
													}
												}
											} else {
												v72 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v72)
												v322 = int32(0)
												m.G0 = v15 + int32(96)
												return v322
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
func F__ZN14Item_func_left18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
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
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v75 int64
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v86 int64
	_ = v86
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 860, 4)))
	m.T0[v18].(func(*base.Module, int32, int32))(m, v12+int32(8), l0)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = int32(1)
		v27 = l0 + int32(12)
		v33 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v27, v12+int32(8), v14, v23, int32(11), v23)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			if v33 != 0 {
				v95 = v23
				m.G0 = v12 + int32(16)
				return v95
			} else {
				v37 = int32(1)
				v40 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v27, v12+int32(8), v14, v37, v37, int32(0))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					if v40 != 0 {
						v95 = v23
						m.G0 = v12 + int32(16)
						return v95
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 88, 4)))
						v47 = base.I32_div_u_s(v44, v46)
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 284, 4)))
						v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v48)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							if v51 == int32(0) {
								v79 = v47
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
								v84 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 88, 4))))
								v86 = v84 * base.I64_extend_i32_u(v79)
								if base.I32_wrap_i64(int64(base.Ui64(v86)>>(uint(int64(32))%64))) != 0 {
									v91 = int32(-1)
								} else {
									v91 = base.I32_wrap_i64(v86)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4))) = v91
								v95 = int32(0)
								m.G0 = v12 + int32(16)
								return v95
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 800, 4)))
								v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, v48)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									if v57 != 0 {
										v79 = v47
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
										v84 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 88, 4))))
										v86 = v84 * base.I64_extend_i32_u(v79)
										if base.I32_wrap_i64(int64(base.Ui64(v86)>>(uint(int64(32))%64))) != 0 {
											v91 = int32(-1)
										} else {
											v91 = base.I32_wrap_i64(v86)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4))) = v91
										v95 = int32(0)
										m.G0 = v12 + int32(16)
										return v95
									} else {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 132, 4)))
										v63 = m.T0[v62].(func(*base.Module, int32) int64)(m, v60)
										mBase = m.M
										v64 = m.ExcPending
										if v64 != 0 {
											return int32(0)
										} else {
											v65 = int32(0)
											v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 74, 1))))
											if v66 != 0 {
												v79 = v65
											} else {
												if v63 < int64(0) {
													v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 10, 1))))
													if v69 != int32(1) {
														v79 = v65
													} else {
														v72 = int64(2147483647)
														if base.Ui64(v72) <= base.Ui64(v63) {
															v75 = v72
														} else {
															v75 = v63
														}
														v76 = base.I32_wrap_i64(v75)
														if base.Ui32(v47) < base.Ui32(v76) {
															v78 = v47
														} else {
															v78 = v76
														}
														v79 = v78
													}
												} else {
													v72 = int64(2147483647)
													if base.Ui64(v72) <= base.Ui64(v63) {
														v75 = v72
													} else {
														v75 = v63
													}
													v76 = base.I32_wrap_i64(v75)
													if base.Ui32(v47) < base.Ui32(v76) {
														v78 = v47
													} else {
														v78 = v76
													}
													v79 = v78
												}
											}
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
											v84 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 88, 4))))
											v86 = v84 * base.I64_extend_i32_u(v79)
											if base.I32_wrap_i64(int64(base.Ui64(v86)>>(uint(int64(32))%64))) != 0 {
												v91 = int32(-1)
											} else {
												v91 = base.I32_wrap_i64(v86)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4))) = v91
											v95 = int32(0)
											m.G0 = v12 + int32(16)
											return v95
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
func F__ZN14Item_func_leftD2Ev(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16547900)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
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
func F__ZN14Item_func_like18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v11 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v17
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 860, 4)))
	m.T0[v27].(func(*base.Module, int32, int32))(m, v11+int32(24), l0)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		v35 = l0 + int32(160)
		v41 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v35, v11+int32(24), v16, int32(2), int32(23), int32(1))
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			return int32(0)
		} else {
			if v41 != 0 {
				v59 = v13
				m.G0 = v11 + int32(32)
				return v59
			} else {
				v48 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v35, v11+int32(24), v16, int32(2), int32(1), int32(0))
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return int32(0)
				} else {
					if v48 != 0 {
						v59 = v13
						m.G0 = v11 + int32(32)
						return v59
					} else {
						v50 = m.G1
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(372))), 0, 4)))
						F__ZN14Item_bool_func31raise_note_if_key_become_unusedEP3THDRK9Item_args(m, l0, v53, v11+int32(8))
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return int32(0)
						} else {
							v59 = int32(0)
							m.G0 = v11 + int32(32)
							return v59
						}
					}
				}
			}
		}
	}
}
func F__ZN14Item_func_like8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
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
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v188 int32
	_ = v188
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v325 int32
	_ = v325
	v2 = int32(0)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 148, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, v19, l0+int32(172))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 74, 1))))
	if v30 == int32(1) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	return v325 & int32(1)
L4:
	;
	v33 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v33)
	v325 = int32(0)
	goto L3
L5:
	;
	goto L6
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 148, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32, int32) int32)(m, v36, l0+int32(196))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 74, 1))))
	if v45 == int32(1) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v48 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v48)
	v325 = int32(0)
	goto L3
L9:
	;
	goto L10
L10:
	;
	v51 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v51)
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))))
	if v53 == int32(1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v59 = v57 - v58
	v61 = v58 - int32(1)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 52, 4)))
	if v63 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	goto L13
L13:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v297 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18549393, 0, 1))))
	v299 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18549392, 0, 1))))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 108, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 28, 4)))
	v302 = m.T0[v301].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v288, v289, v289+v290, v292, v292+v293, v295, v297, v299)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L1
	} else {
		goto L83
	}
L14:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 1))))
	v325 = v285 ^ v286
	goto L3
L15:
	;
	v285 = v253
	goto L14
L16:
	;
	if v59 < int32(0) {
		v253 = v2
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if v59 < int32(0) {
		v253 = v2
		goto L15
	} else {
		goto L51
	}
L19:
	;
	if v58 <= int32(0) {
		v253 = int32(1)
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v73 = v58
	v76 = v2
	v80 = v2
	goto L21
L21:
	;
	v92 = v61
	goto L24
L22:
	;
	v253 = int32(0)
	goto L15
L23:
	;
	v126 = v61 - v92
	v127 = v76 - v126
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v111<<(uint(int32(2))%32))), 0, 4)))
	v133 = v131 - v61 + v92
	if v133 < v127 {
		goto L31
	} else {
		goto L32
	}
L24:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+(v80+v56))), 0, 1))))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v109)), 0, 1))))
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v71)), 0, 1))))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v113)), 0, 1))))
	if v111 != v115 {
		goto L23
	} else {
		goto L26
	}
L25:
	;
	v285 = int32(1)
	goto L14
L26:
	;
	v118 = v92 - int32(1)
	if v118 == v61-v73 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v121 = v76
	goto L29
L28:
	;
	v121 = int32(0)
	goto L29
L29:
	;
	v122 = v118 - v121
	if int32(0) <= v122 {
		v92 = v122
		goto L24
	} else {
		goto L30
	}
L30:
	;
	goto L25
L31:
	;
	v135 = v127
	goto L33
L32:
	;
	v135 = v133
	goto L33
L33:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v92<<(uint(int32(2))%32))), 0, 4)))
	if v139 < v135 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v141 = v135
	goto L36
L35:
	;
	v141 = v139
	goto L36
L36:
	;
	if v135 <= v139 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v157 = v153 + v80
	if v157 <= v59 {
		v73 = v153
		v76 = v155
		v80 = v157
		goto L21
	} else {
		goto L50
	}
L38:
	;
	v143 = v58 - v141
	if v143 < v126 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	v147 = v76 + int32(1)
	if v147 < v141 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v145 = v143
	goto L43
L42:
	;
	v145 = v126
	goto L43
L43:
	;
	v153 = v141
	v155 = v145
	goto L37
L44:
	;
	v149 = v141
	goto L46
L45:
	;
	v149 = v147
	goto L46
L46:
	;
	if v127 < v133 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v151 = v149
	goto L49
L48:
	;
	v151 = v141
	goto L49
L49:
	;
	v153 = v151
	v155 = int32(0)
	goto L37
L50:
	;
	goto L22
L51:
	;
	if v58 <= int32(0) {
		v253 = int32(1)
		goto L15
	} else {
		goto L52
	}
L52:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v169 = v58
	v173 = int32(0)
	v175 = v2
	goto L53
L53:
	;
	v188 = v61
	goto L56
L54:
	;
	v253 = int32(0)
	goto L15
L55:
	;
	v218 = v61 - v188
	v219 = v173 - v218
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v205<<(uint(int32(2))%32))), 0, 4)))
	v225 = v223 - v61 + v188
	if v225 < v219 {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+(v175+v56))), 0, 1))))
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+v166)), 0, 1))))
	if v205 != v207 {
		goto L55
	} else {
		goto L58
	}
L57:
	;
	v285 = int32(1)
	goto L14
L58:
	;
	v210 = v188 - int32(1)
	if v210 == v61-v169 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v213 = v173
	goto L61
L60:
	;
	v213 = int32(0)
	goto L61
L61:
	;
	v214 = v210 - v213
	if int32(0) <= v214 {
		v188 = v214
		goto L56
	} else {
		goto L62
	}
L62:
	;
	goto L57
L63:
	;
	v227 = v219
	goto L65
L64:
	;
	v227 = v225
	goto L65
L65:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+v188<<(uint(int32(2))%32))), 0, 4)))
	if v231 < v227 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v233 = v227
	goto L68
L67:
	;
	v233 = v231
	goto L68
L68:
	;
	if v227 <= v231 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v249 = v245 + v175
	if v249 <= v59 {
		v169 = v245
		v173 = v247
		v175 = v249
		goto L53
	} else {
		goto L82
	}
L70:
	;
	v235 = v58 - v233
	if v235 < v218 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L72
L72:
	;
	v239 = v173 + int32(1)
	if v239 < v233 {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	v237 = v235
	goto L75
L74:
	;
	v237 = v218
	goto L75
L75:
	;
	v245 = v233
	v247 = v237
	goto L69
L76:
	;
	v241 = v233
	goto L78
L77:
	;
	v241 = v239
	goto L78
L78:
	;
	if v219 < v225 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v243 = v241
	goto L81
L80:
	;
	v243 = v233
	goto L81
L81:
	;
	v245 = v243
	v247 = int32(0)
	goto L69
L82:
	;
	goto L54
L83:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 1))))
	v325 = base.B2i32(v302 == int32(0)) ^ v306
	goto L3
}
func F__ZN14Item_func_log28val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 float64
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 float64
	_ = v37
	var v40 float64
	_ = v40
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) float64)(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return float64(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v15)
		if v15 != 0 {
			v40 = float64(0)
			return v40
		} else {
			if base.F64_le(v9, float64(0)) != 0 {
				v19 = m.G1
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1883, 1))))
				if v23&int32(4) != 0 {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2516, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1460, 4)))
					F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v22, int32(1), int32(1365), v30)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return float64(0)
					} else {
						v33 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v33)
						return float64(0)
					}
				} else {
					v33 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v33)
					return float64(0)
				}
			} else {
				v37 = F_log(m, v9)
				mBase = m.M
				v40 = base.F64_div(v37, float64(0.6931471805599453))
				return v40
			}
		}
	}
}
func F__ZN14Item_func_plus10decimal_opEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v25 int32
	_ = v25
	var v36 int32
	_ = v36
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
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
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127, v127__h uint64
	_, _ = v127, v127__h
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(128)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v16 = F__ZN4VDecC2EP4Item(m, v9+int32(8), v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20, v20__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v16, int32(76), v20, v20__h)
		base.Simd_p_v128_store(m, v16, int32(60), v6, v6__h)
		v25 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4))) = v25
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 8))) = int64(0)
		base.Simd_p_v128_store(m, v16, int32(92), v6, v6__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = v16 + int32(84)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4))) = int32(9)
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		if v36 == v25 {
			v273 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v273)
			v278 = int32(0)
			m.G0 = v9 + int32(128)
			return v278
		} else {
			F__ZN4VDec3setEP4Item(m, v16+int32(60), v12)
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				if v43 == int32(0) {
					v273 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v273)
					v278 = int32(0)
					m.G0 = v9 + int32(128)
					return v278
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
					if v46 == int32(0) {
						v273 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v273)
						v278 = int32(0)
						m.G0 = v9 + int32(128)
						return v278
					} else {
						v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))))
						v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 1))))
						if v49 == v50 {
							v52 = F_do_add(m, v43, v46, l1)
							mBase = m.M
							v54 = v52
						} else {
							v53 = F_do_sub(m, v43, v46, l1)
							mBase = m.M
							v54 = v53
						}
						if v54&int32(28) != 0 {
							v59 = F__Z25decimal_operation_resultsiPKcS0_(m, v54, int32(8951523), int32(8762854))
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return int32(0)
							} else {
								if v54&int32(2) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
									v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
									v67 = int32(65)
									v68 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v68)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									v83 = int32(9)
									v84 = base.I32_div_u_s(v67, v83)
									v87 = v67 - v84*v83
									if v87&int32(65535) != 0 {
										v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v94 - int32(1)
										v100 = v78 + int32(4)
									} else {
										v100 = v78
									}
									v106 = v84 - int32(1)
									if base.Ui32(v106) < base.Ui32(int32(3)) {
										v135 = v100
										v139 = v84
										v143 = v135
										v147 = v139
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(999999999)
											v156 = v147 - int32(1)
											if v156&int32(65535) != 0 {
												v143 = v143 + int32(4)
												v147 = v156
												continue
											} else {
												break
											}
											break
										}
									} else {
										v112 = v106&int32(65535) + int32(1)
										v114 = v112 & int32(131068)
										v122 = v100
										v124 = v114
										for {
											v127, v127__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
											base.Simd_p_v128_store(m, v122, int32(0), v127, v127__h)
											v133 = v124 - int32(4)
											if v133 != 0 {
												v122 = v122 + int32(16)
												v124 = v133
												continue
											} else {
												break
											}
											break
										}
										if v114 == v112 {
										} else {
											v135 = v100 + v114<<(uint(int32(2))%32)
											v139 = v84 - v114
											v143 = v135
											v147 = v139
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(999999999)
												v156 = v147 - int32(1)
												if v156&int32(65535) != 0 {
													v143 = v143 + int32(4)
													v147 = v156
													continue
												} else {
													break
												}
												break
											}
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v68
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v66 != int32(0)))
								} else {
								}
								if v54 == int32(2) {
									F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8762854))
									mBase = m.M
									v265 = m.ExcPending
									if v265 != 0 {
										return int32(0)
									} else {
										v266 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v266)
										v278 = l1
										m.G0 = v9 + int32(128)
										return v278
									}
								} else {
									v269 = base.B2i32(int32(3) < v54)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v269)
									if int32(3) < v54 {
										v278 = int32(0)
									} else {
										v278 = l1
									}
									m.G0 = v9 + int32(128)
									return v278
								}
							}
						} else {
							if v54&int32(2) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
								v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
								v67 = int32(65)
								v68 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v68)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v67
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v83 = int32(9)
								v84 = base.I32_div_u_s(v67, v83)
								v87 = v67 - v84*v83
								if v87&int32(65535) != 0 {
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v94 - int32(1)
									v100 = v78 + int32(4)
								} else {
									v100 = v78
								}
								v106 = v84 - int32(1)
								if base.Ui32(v106) < base.Ui32(int32(3)) {
									v135 = v100
									v139 = v84
									v143 = v135
									v147 = v139
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(999999999)
										v156 = v147 - int32(1)
										if v156&int32(65535) != 0 {
											v143 = v143 + int32(4)
											v147 = v156
											continue
										} else {
											break
										}
										break
									}
								} else {
									v112 = v106&int32(65535) + int32(1)
									v114 = v112 & int32(131068)
									v122 = v100
									v124 = v114
									for {
										v127, v127__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v122, int32(0), v127, v127__h)
										v133 = v124 - int32(4)
										if v133 != 0 {
											v122 = v122 + int32(16)
											v124 = v133
											continue
										} else {
											break
										}
										break
									}
									if v114 == v112 {
									} else {
										v135 = v100 + v114<<(uint(int32(2))%32)
										v139 = v84 - v114
										v143 = v135
										v147 = v139
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(999999999)
											v156 = v147 - int32(1)
											if v156&int32(65535) != 0 {
												v143 = v143 + int32(4)
												v147 = v156
												continue
											} else {
												break
											}
											break
										}
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v68
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v66 != int32(0)))
							} else {
							}
							if v54 == int32(2) {
								F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8762854))
								mBase = m.M
								v265 = m.ExcPending
								if v265 != 0 {
									return int32(0)
								} else {
									v266 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v266)
									v278 = l1
									m.G0 = v9 + int32(128)
									return v278
								}
							} else {
								v269 = base.B2i32(int32(3) < v54)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v269)
								if int32(3) < v54 {
									v278 = int32(0)
								} else {
									v278 = l1
								}
								m.G0 = v9 + int32(128)
								return v278
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN14Item_func_trim7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v39 int32
	_ = v39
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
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
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v201 int32
	_ = v201
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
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
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v331 int32
	_ = v331
	var v332 int64
	_ = v332
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(800)
	m.G0 = v15
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = int64(3289944949502)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 2))) = uint16(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v15 + int32(32)
	goto L3
L1:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))))
	if v366 == int32(1) {
		goto L113
	} else {
		goto L114
	}
L2:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v352
	v357 = v297
	goto L1
L3:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 148, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32, int32) int32)(m, v30, l1)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v331 = int32(m.ExcTag)
	v332 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))))
	if v335 == int32(1) {
		goto L104
	} else {
		goto L105
	}
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v37)
	if v37 != 0 {
		v357 = v3
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v39 != int32(2) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 8, 4)))
	if v57 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L9:
	;
	v56 = l0 + int32(152)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32, int32) int32)(m, v44, v15+int32(8))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v53)
	if v53 != 0 {
		v357 = v3
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v56 = v49
	goto L8
L14:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v88 = v61 + v86
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	v93 = v3
	goto L29
L15:
	;
	v65 = l0 + int32(128)
	if v63 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	v63 = v60
	goto L15
L17:
	;
	goto L18
L18:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if base.Ui32(v57) <= base.Ui32(v61) {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v63 = v61
	goto L15
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 880, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32, int32) int32)(m, l0, v65)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L5
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v73
	v77 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(132), v72, v63)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L5
	} else {
		goto L24
	}
L23:
	;
	v357 = v70
	goto L1
L24:
	;
	if v77 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v79 = int32(0)
	F_my_error(m, int32(1037), v63, v79)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L5
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v84
	v357 = v65
	goto L1
L28:
	;
	v357 = v79
	goto L1
L29:
	;
	v102 = v86 + v93
	if base.Ui32(v88) < base.Ui32(v86+v57+v93) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v137 = int32(0) - v57
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 88, 4)))
	if base.Ui32(v139) <= base.Ui32(int32(1)) {
		goto L46
	} else {
		goto L47
	}
L31:
	;
	goto L30
L32:
	;
	v106 = int32(0)
	if v57 == v106 {
		v130 = v106
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v130 == int32(0) {
		v93 = v93 + v57
		goto L29
	} else {
		goto L42
	}
L34:
	;
	goto L33
L35:
	;
	v111 = v102
	v112 = v89
	v113 = v57
	goto L36
L36:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	if v117 == v118 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v130 = v117 - v118
	goto L34
L38:
	;
	v120 = int32(1)
	v125 = v113 - v120
	if v125 != 0 {
		v111 = v111 + v120
		v112 = v112 + v120
		v113 = v125
		goto L36
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	goto L37
L41:
	;
	v130 = v106
	goto L34
L42:
	;
	goto L31
L43:
	;
	v297 = l0 + int32(128)
	if v255 == v102 {
		goto L97
	} else {
		goto L98
	}
L44:
	;
	if v265 != v102 {
		goto L43
	} else {
		goto L85
	}
L45:
	;
	v255 = v145
	v265 = v86
	goto L44
L46:
	;
	v145 = v88
	goto L49
L47:
	;
	goto L48
L48:
	;
	v188 = v88
	goto L62
L49:
	;
	if base.Ui32(v145) < base.Ui32(v57+v102) {
		goto L45
	} else {
		goto L51
	}
L50:
	;
	goto L45
L51:
	;
	v156 = v145 + v137
	v157 = int32(0)
	if v57 == v157 {
		v181 = v157
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v181 == int32(0) {
		v145 = v156
		goto L49
	} else {
		goto L61
	}
L53:
	;
	goto L52
L54:
	;
	v162 = v156
	v163 = v89
	v164 = v57
	goto L55
L55:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 1))))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	if v168 == v169 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v181 = v168 - v169
	goto L53
L57:
	;
	v171 = int32(1)
	v176 = v164 - v171
	if v176 != 0 {
		v162 = v162 + v171
		v163 = v163 + v171
		v164 = v176
		goto L55
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	goto L56
L60:
	;
	v181 = v157
	goto L53
L61:
	;
	goto L50
L62:
	;
	v201 = v102
	goto L64
L63:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v255 = v188
	v265 = v251
	goto L44
L64:
	;
	v210 = v201 + v57
	if base.Ui32(v210) < base.Ui32(v188) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v210 != v188 {
		goto L73
	} else {
		goto L74
	}
L66:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 104, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 88, 4)))
	v216 = m.T0[v215].(func(*base.Module, int32, int32, int32) int32)(m, v213, v201, v188)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L5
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
	if v216 <= int32(1) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v220 = int32(1)
	goto L72
L71:
	;
	v220 = v216
	goto L72
L72:
	;
	v201 = v201 + v220
	goto L64
L73:
	;
	goto L63
L74:
	;
	v223 = int32(0)
	if v57 == v223 {
		v247 = v223
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v247 != 0 {
		goto L73
	} else {
		goto L84
	}
L76:
	;
	goto L75
L77:
	;
	v228 = v201
	v229 = v89
	v230 = v57
	goto L78
L78:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))))
	if v234 == v235 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v247 = v234 - v235
	goto L76
L80:
	;
	v237 = int32(1)
	v242 = v230 - v237
	if v242 != 0 {
		v228 = v228 + v237
		v229 = v229 + v237
		v230 = v242
		goto L78
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	goto L79
L83:
	;
	v247 = v223
	goto L76
L84:
	;
	v188 = v188 + v137
	goto L62
L85:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if v86+v267+v93 != v255 {
		goto L43
	} else {
		goto L86
	}
L86:
	;
	v272 = l0 + int32(128)
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if v273 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v357 = v295
	goto L1
L88:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 880, 4)))
	v278 = m.T0[v277].(func(*base.Module, int32, int32) int32)(m, l0, v272)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L5
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v281
	v285 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(132), v280, v273)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L5
	} else {
		goto L92
	}
L91:
	;
	v295 = v278
	goto L87
L92:
	;
	if v285 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	F_my_error(m, int32(1037), v273, int32(0))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L5
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v292
	v295 = v272
	goto L87
L96:
	;
	v295 = int32(0)
	goto L87
L97:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 880, 4)))
	v301 = m.T0[v300].(func(*base.Module, int32, int32) int32)(m, l0, v297)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L5
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v303
	v309 = v255 - v86 - v93
	v310 = F__ZN13Binary_string4copyEPKcm(m, l0+int32(132), v93+v86, v309)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L5
	} else {
		goto L101
	}
L100:
	;
	v357 = v301
	goto L1
L101:
	;
	if v310 == int32(0) {
		goto L2
	} else {
		goto L102
	}
L102:
	;
	v314 = int32(0)
	F_my_error(m, int32(1037), v309, v314)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L5
	} else {
		goto L103
	}
L103:
	;
	v357 = v314
	goto L1
L104:
	;
	v338 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v338)
	goto L107
L105:
	;
	goto L106
L106:
	;
	{
		m.ExcTag = uint32(v331)
		m.ExcVals[0] = uint64(v332)
		m.ExcPending = 1
	}
	goto L111
L107:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	F_my_free(m, v340)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L106
L109:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	goto L108
L111:
	;
	return int32(0)
L112:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L113:
	;
	v369 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v369)
	goto L116
L114:
	;
	goto L115
L115:
	;
	m.G0 = v15 + int32(800)
	return v357
L116:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	F_my_free(m, v371)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	goto L115
L118:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L111
	} else {
		goto L120
	}
L119:
	;
	goto L117
L120:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN14Item_long_func18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(11)
	return int32(0)
}
func F__ZN14Item_outer_ref17fix_after_pulloutEP13st_select_lexPP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v5 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v7 == v5 {
		v22 = v5
	} else {
		v14 = v7
		for {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4)))
			if v16 != 0 {
				v14 = v16
				continue
			} else {
				break
			}
			break
		}
		v22 = v14
	}
	if l1 == v22 {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v24
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4)))
		m.T0[v27].(func(*base.Module, int32, int32, int32, int32))(m, v24, l1, l2, l3)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN14Item_outer_ref20save_in_result_fieldEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 72, 4)))
	m.T0[v7].(func(*base.Module, int32, int32, int32))(m, v3, v4, int32(0))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		return
	}
}
func F__ZN14Item_real_func7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 float64
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) float64)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v11 != 0 {
			v17 = int32(0)
			return v17
		} else {
			v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v15 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l1, v7, v12, v13, int32(1))
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				v17 = l1
				return v17
			}
		}
	}
}
func F__ZN14Item_subselect14get_select_lexEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 12, 4)))
	return v3
}
func F__ZN14Item_subselect17fix_after_pulloutEP13st_select_lexPP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	F__ZN14Item_subselect18recalc_used_tablesEP13st_select_lexb(m, l0, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = l1
		return
	}
}
func F__ZN14Item_subselect18get_tmp_table_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v42 int32
	_ = v42
	v4 = m.G0
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 1))))
	if v5&int32(8) != 0 {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 388, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			return v27
		}
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 284, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v10 != 0 {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 388, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32, int32) int32)(m, l0, l1)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					return v27
				}
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
				v17 = F_alloc_root(m, v15, int32(176))
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v17 == int32(0) {
						return int32(0)
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						v35 = F__ZN10Item_fieldC2EP3THDP5Field(m, v17, l1, v34)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 152, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 480, 4)))
							if v41 != 0 {
								v42 = int32(1)
							} else {
								v42 = int32(2)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 172, 4))) = v42
							return v35
						}
					}
				}
			}
		}
	}
}
func F__ZN14Item_subselect28mark_as_eliminated_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 1))) = uint8(v3)
	return int32(0)
}
func F__ZN14Item_subselect30enumerate_field_refs_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v48 int32
	_ = v48
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return v48
L2:
	;
	v12 = v11
	v15 = v10
	goto L5
L3:
	;
	goto L4
L4:
	;
	v48 = int32(0)
	goto L1
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v17 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if v36 != 0 {
		v12 = v36
		v15 = v35
		goto L5
	} else {
		goto L12
	}
L8:
	;
	v20 = int64(4294967808)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v20
	v27 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32) int32)(m, v17, v8, l1, int32(0))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v27 == int32(0) {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v48 = int32(1)
	goto L1
L12:
	;
	goto L6
}

package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN4Item11get_mm_treeEP15RANGE_OPT_PARAMPPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v24 int64
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v140 int32
	_ = v140
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 284, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v140
L2:
	;
	return int32(0)
L3:
	;
	if v15 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v19 = F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m, l0, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v21 = int32(0)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 236, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L2
	} else {
		goto L8
	}
L7:
	;
	v140 = v19
	goto L1
L8:
	;
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	if v24&v26 != int64(0) {
		v140 = v21
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	if v24&(v30|v31^int64(-1)) != int64(0) {
		v140 = v21
		goto L1
	} else {
		goto L10
	}
L10:
	;
	goto L11
L11:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v40 = F_alloc_root(m, v38, int32(80))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v40 == int32(0) {
		v140 = v21
		goto L1
	} else {
		goto L16
	}
L13:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L2
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(2)
	v54 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v54
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v54
	if v50 == v54 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v127 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 56, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 32, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 40, 4))) = v127
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 36, 4))) = v40 + int32(32)
	v140 = v40
	goto L1
L18:
	;
	v65 = F_alloc_root(m, v51, v50<<(uint(int32(2))%32))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L2
	} else {
		goto L19
	}
L19:
	;
	if v65 == int32(0) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4)))
	if v69 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L29
L22:
	;
	v72 = int32(0)
	v73 = v21
	goto L25
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4))) = v65
	goto L21
L25:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v72)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v65)), 0, 4))) = v82
	v87 = v73 + int32(1)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4)))
	if base.Ui32(v87) < base.Ui32(v88) {
		v72 = v72 + int32(4)
		v73 = v87
		goto L25
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4))) = v65
	if v50 == v88 {
		goto L17
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	goto L21
L29:
	;
	v115 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, v40+int32(4), v11+int32(12))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L2
	} else {
		goto L31
	}
L30:
	;
	goto L17
L31:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4)))
	if v50 != v117 {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
}
func F__ZN4Item15remove_eq_condsEP3THDPNS_11cond_resultEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	v5 = int32(1)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 284, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(0) {
			v26 = l0
			v27 = v5
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v27
			return v26
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 800, 4)))
			v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v16 != 0 {
					v26 = l0
					v27 = v5
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v27
					return v26
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 172, 4)))
					v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						if v22 != 0 {
							v24 = int32(2)
						} else {
							v24 = int32(3)
						}
						v26 = int32(0)
						v27 = v24
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v27
						return v26
					}
				}
			}
		}
	}
}
func F__ZN4Item17cleanup_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v3&int32(4) != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4)))
		m.T0[v7].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
func F__ZN4Item17save_str_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v31 int32
	_ = v31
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
	var v62 int32
	_ = v62
	v8 = m.G0
	v10 = v8 - int32(768)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v13 == int32(0) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 8))) = int64(3289944949502)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v10
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v12
	v21 = l0 + int32(28)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 148, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, l0, v21)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v28 == int32(1) {
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v31 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(0)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v12
			v39 = F__Z34set_field_to_null_with_conversionsP5Fieldb(m, l1, l2)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v62 = v39
				m.G0 = v10 + int32(768)
				return v62
			}
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v41 != 0 {
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
				v46 = v42 & (v43 ^ int32(-1))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v46)
			} else {
			}
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 48, 4)))
			v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v48, v49, v12)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return int32(0)
			} else {
				v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v54 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(0)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v12
				v62 = v52
				m.G0 = v10 + int32(768)
				return v62
			}
		}
	}
}
func F__ZN4Item18save_safe_in_fieldEP5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 64, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, int32(1))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN4Item20set_name_no_truncateEP3THDPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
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
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(20))), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4)))
	v19 = v18 * l3
	v21 = v19 + int32(1)
	if v21 != 0 {
		v23 = v21
	} else {
		v23 = int32(-1)
	}
	v24 = F_alloc_root(m, v15, v23)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return
	} else {
		if v24 != 0 {
			v26 = int32(-2)
			if base.Ui32(v26) <= base.Ui32(v19) {
				v29 = v26
			} else {
				v29 = v19
			}
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
			if l4 == int32(18521900) {
				v35 = v31
			} else {
				v35 = l4
			}
			v39 = F_my_convert_using_func(m, v24, v29, v31, int32(4227), l2, l3, v35, int32(4228), v11+int32(12))
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return
			} else {
				v42 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v39)), 0, 1))) = uint8(v42)
				v44 = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v24
				m.G0 = v11 + int32(16)
				return
			}
		} else {
			v44 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v24
			m.G0 = v11 + int32(16)
			return
		}
	}
}
func F__ZN4Item25val_int_unsigned_typecastEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 100, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int64(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v5)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int64(0)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 612, 4)))
			v15 = m.T0[v14].(func(*base.Module, int32, int32) int64)(m, v11, l0)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int64(0)
			} else {
				return v15
			}
		}
	}
}
func F__ZN4Item37pushable_equality_checker_for_derivedEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 236, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		return base.B2i32(v5 == v9)
	}
}
func F__ZN4Item5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 204, 4)))
	m.T0[v11].(func(*base.Module, int32, int32))(m, v6+int32(8), l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		v16 = F__ZN6String6appendEPKcm(m, l1, v14, v15)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			m.G0 = v6 + int32(16)
			return
		}
	}
}
func F__ZN4Item7val_strEP6StringS1_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 148, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v17 != 0 {
			v31 = int32(0)
			m.G0 = v8 + int32(16)
			return v31
		} else {
			if l3 == int32(0) {
				v31 = v12
				m.G0 = v8 + int32(16)
				return v31
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v25 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, l2, v20, v21, v22, l3, v8+int32(12))
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v25)
					if v25 != 0 {
						v29 = int32(0)
					} else {
						v29 = l2
					}
					v31 = v29
					m.G0 = v8 + int32(16)
					return v31
				}
			}
		}
	}
}
func F__ZN4JOIN15Join_plan_stateD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	v3 = m.G0
	F_delete_dynamic(m, l0)
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		F_my_free(m, v6)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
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
func F__ZN4JOIN25add_keyuses_for_splittingEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v22 int32
	_ = v22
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
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v106 int64
	_ = v106
	var v116 int64
	_ = v116
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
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
	var v176 int32
	_ = v176
	var v178 int64
	_ = v178
	var v179 int64
	_ = v179
	var v180 int32
	_ = v180
	var v181 int64
	_ = v181
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int64
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int64
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v259 int64
	_ = v259
	var v260 int32
	_ = v260
	var v261 int64
	_ = v261
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 float64
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 float64
	_ = v334
	var v338 int64
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v356 float64
	_ = v356
	var v358 float64
	_ = v358
	var v360 float64
	_ = v360
	var v363 float64
	_ = v363
	var v369 float64
	_ = v369
	var v372 float64
	_ = v372
	var v373 float64
	_ = v373
	var v374 float64
	_ = v374
	var v375 float64
	_ = v375
	var v376 float64
	_ = v376
	var v383 float64
	_ = v383
	var v384 float64
	_ = v384
	var v387 float64
	_ = v387
	var v389 float64
	_ = v389
	var v390 int32
	_ = v390
	var v392 float64
	_ = v392
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v407 float64
	_ = v407
	var v408 float64
	_ = v408
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int64
	_ = v416
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int64
	_ = v463
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v476 int64
	_ = v476
	var v480 int32
	_ = v480
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v488 int64
	_ = v488
	var v489 int64
	_ = v489
	var v491, v491__h uint64
	_, _ = v491, v491__h
	var v494 int64
	_ = v494
	var v495 int64
	_ = v495
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v550 int64
	_ = v550
	var v552 int32
	_ = v552
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v629 int32
	_ = v629
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v745 int32
	_ = v745
	var v753 int32
	_ = v753
	var v754 int64
	_ = v754
	var v758 int64
	_ = v758
	var v759 int64
	_ = v759
	var v762 int64
	_ = v762
	var v764 int64
	_ = v764
	var v776 int32
	_ = v776
	var v782 int32
	_ = v782
	var v785 int64
	_ = v785
	var v786 int32
	_ = v786
	var v787 int64
	_ = v787
	var v790 int64
	_ = v790
	var v799 int32
	_ = v799
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v817 int32
	_ = v817
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v883 int64
	_ = v883
	var v884 int64
	_ = v884
	var v886, v886__h uint64
	_, _ = v886, v886__h
	var v889 int64
	_ = v889
	var v890 int64
	_ = v890
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v903 int32
	_ = v903
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v914 int32
	_ = v914
	var v916 int32
	_ = v916
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v926 int32
	_ = v926
	var v928 int64
	_ = v928
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v973 int32
	_ = v973
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	v2 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(160)
	m.G0 = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1412, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 148, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 4)))
	if v31 == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v24 + int32(160)
	return
L2:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 936, 4)))
	if v871 != 0 {
		goto L129
	} else {
		goto L130
	}
L3:
	;
	goto L4
L4:
	;
	goto L7
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4))) = v35
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	if v65 != 0 {
		goto L17
	} else {
		goto L18
	}
L6:
	;
	v46 = int32(m.ExcTag)
	v47 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	if v45 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v35 = F__Znwm(m, int32(28))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v37 = int32(0)
	v40 = int32(16)
	v43 = F_init_dynamic_array2(m, v37, v35, int32(72), v37, v40, v40, v37)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		v45 = v35
		goto L6
	} else {
		goto L11
	}
L9:
	;
	v45 = v2
	goto L6
L10:
	;
	goto L8
L11:
	;
	goto L5
L12:
	;
	{
		m.ExcTag = uint32(v46)
		m.ExcVals[0] = uint64(v47)
		m.ExcPending = 1
	}
	goto L16
L13:
	;
	F_dlfree(m, v45)
	mBase = m.M
	goto L12
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v53 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v57 = F_malloc_usable_size(m, v45)
	mBase = m.M
	v60 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v57))
	goto L13
L16:
	;
	return
L17:
	;
	v67 = v65
	v74 = v64
	goto L20
L18:
	;
	v290 = v35
	goto L19
L19:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 4, 4)))
	if v308 == int32(0) {
		goto L2
	} else {
		goto L50
	}
L20:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 644, 4)))
	if v90 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	v290 = v286
	goto L19
L22:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 4, 4)))
	if v285 != 0 {
		v67 = v285
		v74 = v284
		goto L20
	} else {
		goto L49
	}
L23:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	v106 = int64(0)
	goto L24
L24:
	;
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 672, 8)))
	if int64(base.Ui64(v116)>>(uint(v106)%64))&int64(1) == int64(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L22
L26:
	;
	v259 = v106 + int64(1)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v261 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 644, 4))))
	if base.Ui64(v259) < base.Ui64(v261) {
		v106 = v259
		goto L24
	} else {
		goto L48
	}
L27:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 112, 4)))
	v123 = base.I32_wrap_i64(v106)
	v126 = v122 + v123*int32(120)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4)))
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 1867, 1))))
	if v130&int32(8) != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v135 == int32(0) {
		goto L26
	} else {
		goto L32
	}
L29:
	;
	v133 = int32(24)
	goto L31
L30:
	;
	v133 = int32(16)
	goto L31
L31:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v133)), 0, 4)))
	goto L28
L32:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 72, 4)))
	v143 = v138
	v147 = int32(0)
	goto L33
L33:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 144, 4)))
	v164 = m.T0[v163].(func(*base.Module, int32, int32) int32)(m, v87, v161)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L16
	} else {
		goto L35
	}
L34:
	;
	goto L26
L35:
	;
	if v164 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 12, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 548, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 12, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 144, 4)))
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 481, 1))))
	if v173&int32(8) != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	goto L38
L38:
	;
	v235 = v147 + int32(1)
	if v135 != v235 {
		v143 = v143 + int32(28)
		v147 = v235
		goto L33
	} else {
		goto L47
	}
L39:
	;
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 232, 8)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 12, 4)))
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 672, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 232, 8))) = v179 | v178&v181
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4))) = v185
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 84, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4))) = v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 60, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4))) = int32(1) << (uint(v147) % 32)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 236, 4)))
	v198 = m.T0[v197].(func(*base.Module, int32) int64)(m, v189)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L16
	} else {
		goto L43
	}
L40:
	;
	v176 = int32(56)
	goto L42
L41:
	;
	v176 = int32(48)
	goto L42
L42:
	;
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v176)), 0, 8)))
	goto L39
L43:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 72, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 64, 4))) = v200 & int32(2)
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 21, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 1))) = uint8(v206)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v208
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 8))) = v198
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4))) = int32(0)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 236, 4)))
	v218 = m.T0[v217].(func(*base.Module, int32) int64)(m, v215)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L16
	} else {
		goto L44
	}
L44:
	;
	v220 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 104, 1))) = uint8(v220)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 8))) = v218 & int64(4611686018427387903)
	v227 = F_insert_dynamic(m, v93, v24+int32(40))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L16
	} else {
		goto L45
	}
L45:
	;
	if v227 != 0 {
		goto L22
	} else {
		goto L46
	}
L46:
	;
	goto L38
L47:
	;
	goto L34
L48:
	;
	goto L25
L49:
	;
	goto L21
L50:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	F_my_qsort(m, v311, v308, int32(72), int32(16628))
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L16
	} else {
		goto L51
	}
L51:
	;
	v317 = v24 + int32(40)
	base.MemoryFill(m, v317, int32(0), int32(72))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	v324 = F_insert_dynamic(m, v321, v317)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L16
	} else {
		goto L52
	}
L52:
	;
	if v324 != 0 {
		goto L2
	} else {
		goto L53
	}
L53:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
	v327 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 80, 8))) = v327
	v330 = v24 + int32(112)
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 640, 4)))
	v334 = float64(0)
	v338 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 1816, 8)))
	v340 = int32(4)
	v342 = v333 + int32(8)
	if base.Ui32(v342) <= base.Ui32(v340) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v383 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 120, 8)))
	v384 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 128, 8)))
	if base.F64_ne(v327, float64(0)) != 0 {
		goto L62
	} else {
		goto L63
	}
L55:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 16, 8))) = v376
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 8, 8))) = v376
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 40, 8))) = v372
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 8))) = v373
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 32, 8))) = v375
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 24, 8))) = v374
	goto L54
L56:
	;
	v345 = v340
	goto L58
L57:
	;
	v345 = v342
	goto L58
L58:
	;
	if base.F64_lt(base.F64_div(base.F64_convert_i64_u(v338), base.F64_convert_i32_u(v345&int32(-4)+int32(4))), v327) != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v356 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475512, 0, 8)))
	v358 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475456, 0, 8)))
	v360 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475504, 0, 8)))
	v363 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475488, 0, 8)))
	v372 = float64(4096)
	v373 = float64(1)
	v374 = v358
	v375 = v360
	v376 = base.F64_add(v356, base.F64_add(base.F64_mul(v358, v360), v363))
	goto L55
L60:
	;
	goto L61
L61:
	;
	v369 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475408, 0, 8)))
	v372 = float64(1)
	v373 = float64(0.025)
	v374 = v334
	v375 = v334
	v376 = base.F64_add(v369, float64(0.00016097))
	goto L55
L62:
	;
	v387 = F_log2(m, v327)
	mBase = m.M
	v389 = base.F64_mul(v327, v387)
	goto L64
L63:
	;
	v389 = float64(0)
	goto L64
L64:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
	v392 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18586336, 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 72, 8))) = base.F64_add(base.F64_mul(v389, v392), base.F64_add(base.F64_mul(v383, v327), base.F64_mul(v327, v384)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v407 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400+v401*int32(296)-int32(248))), 0, 8)))
	v408 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 72, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 64, 8))) = base.F64_add(v407, v408)
	v412 = F__Znwm(m, int32(48))
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L16
	} else {
		goto L65
	}
L65:
	;
	v414 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 44, 1))) = uint8(v414)
	v416 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 24, 8))) = v416
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 8))) = v416
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v421 = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v421)), 0, 4))) = v414
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(24))), 0, 4))) = v412 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(16))), 0, 4))) = v412 + int32(36)
	v435 = int32(28)
	v438 = v420 + int32(1)
	v440 = v438 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v435)), 0, 4))) = v440
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(20))), 0, 4))) = v438 << (uint(int32(3)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v412 + v421
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v412 + v435
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v440
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v420*int32(296) + int32(592)
	goto L66
L66:
	;
	v460 = F_my_multi_malloc(m, int32(16), v24)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 936, 4))) = v412
	v480 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 44, 1))) = uint8(base.B2i32(v460 == v480))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4))) = v486
	v488 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8)))
	v489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
	base.Simd_p_fx319(m, v412, l0)
	v494 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8)))
	v495 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8))) = v495
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 8))) = v494
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 8, 8))) = v489
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 16, 8))) = v488
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 24, 4))) = v485
	v501 = m.G0
	v503 = v501 - int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 24, 4))) = v485
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 16, 8))) = v488
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 8, 8))) = v489
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 8))) = v494
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v508 != 0 {
		goto L74
	} else {
		goto L75
	}
L68:
	;
	v462 = int32(m.ExcTag)
	v463 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	if v412 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L67
L70:
	;
	{
		m.ExcTag = uint32(v462)
		m.ExcVals[0] = uint64(v463)
		m.ExcPending = 1
	}
	goto L16
L71:
	;
	F_dlfree(m, v412)
	mBase = m.M
	goto L70
L72:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v469 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v473 = F_malloc_usable_size(m, v412)
	mBase = m.M
	v476 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v473))
	goto L71
L74:
	;
	v515 = int32(216)
	v519 = int32(0)
	v523 = v480
	v525 = v480
	goto L77
L75:
	;
	v592 = int32(296)
	goto L76
L76:
	;
	if v592 != 0 {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 32, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v536 = int32(208)
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534+v515-v536)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532+v519)), 0, 4))) = v538
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540+v515-v536)), 0, 4))) = int32(0)
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 36, 4)))
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v550 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548+v515)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546+v523)), 0, 8))) = v550
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552+v515)), 0, 8))) = int64(0)
	v563 = v525 + int32(1)
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if base.Ui32(v563) < base.Ui32(v564) {
		v515 = v515 + int32(824)
		v519 = v519 + int32(4)
		v523 = v523 + int32(8)
		v525 = v563
		goto L77
	} else {
		goto L79
	}
L78:
	;
	v566 = int32(296)
	v592 = v564*v566 + v566
	goto L76
L79:
	;
	goto L78
L80:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 28, 4)))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	base.MemoryCopy(m, v593, v594, v592)
	goto L82
L81:
	;
	goto L82
L82:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v597 = int32(296)
	v600 = v596*v597 + v597
	if v600 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	base.MemoryFill(m, v601, int32(0), v600)
	goto L85
L84:
	;
	goto L85
L85:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 244, 4)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 4, 4)))
	if v606 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 40, 4)))
	v612 = v607
	v614 = v605
	v616 = v606
	goto L89
L87:
	;
	goto L88
L88:
	;
	v657 = l0 + int32(616)
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	if v658 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L89:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 0, 4))) = v629
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 0, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 4, 4)))
	if v634 != 0 {
		v612 = v612 + int32(4)
		v614 = v633
		v616 = v634
		goto L89
	} else {
		goto L91
	}
L90:
	;
	goto L88
L91:
	;
	goto L90
L92:
	;
	v661 = int32(0)
	v667 = F_init_dynamic_array2(m, v661, v657, int32(56), v661, int32(20), int32(64), int32(65536))
	mBase = m.M
	v668 = m.ExcPending
	if v668 != 0 {
		goto L16
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 936, 4)))
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 4, 4)))
	v672 = F_allocate_dynamic(m, v657, v670+v308)
	mBase = m.M
	v673 = m.ExcPending
	if v673 != 0 {
		goto L16
	} else {
		goto L97
	}
L95:
	;
	if v667 != 0 {
		goto L2
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	if v672 != 0 {
		goto L2
	} else {
		goto L98
	}
L98:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 936, 4)))
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 4))) = v675
	if v675 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 0, 4)))
	v694 = v692
	v696 = v675
	v700 = v675*int32(56) + int32(52)
	v703 = v308
	goto L102
L100:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	v680 = v679 * v675
	if v680 == int32(0) {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 4)))
	base.MemoryCopy(m, v683, v684, v680)
	goto L99
L102:
	;
	F_set_dynamic(m, v657, v694, v696)
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L16
	} else {
		goto L104
	}
L103:
	;
	v729 = int32(1)
	v731 = F__Z22sort_and_filter_keyuseP4JOINP16st_dynamic_arraybb(m, l0, v657, v729, v729)
	mBase = m.M
	v732 = m.ExcPending
	if v732 != 0 {
		goto L16
	} else {
		goto L106
	}
L104:
	;
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716+v700)), 0, 4))) = v694 - int32(-64)
	v725 = int32(1)
	v728 = v703 - v725
	if v728 != 0 {
		v694 = v694 + int32(72)
		v696 = v696 + v725
		v700 = v700 + int32(56)
		v703 = v728
		goto L102
	} else {
		goto L105
	}
L105:
	;
	goto L103
L106:
	;
	if v731 != 0 {
		goto L2
	} else {
		goto L107
	}
L107:
	;
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 4, 4)))
	if v739 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v809 == int32(0) {
		goto L1
	} else {
		goto L125
	}
L109:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 4)))
	v745 = v740
	goto L112
L110:
	;
	goto L111
L111:
	;
	goto L108
L112:
	;
	v753 = v745 + int32(32)
	v754 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 0, 8))) = v754
	v758 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745+int32(8))), 0, 8)))
	v759 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v762 = v758 & (v759 ^ v754)
	v764 = v762 & int64(-4611686018427387905)
	if v764 == int64(0) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	goto L111
L114:
	;
	if v758 == int64(4611686018427387904) {
		goto L121
	} else {
		goto L122
	}
L115:
	;
	if base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v764)>>(uint(int64(32))%64))))+base.I32_popcnt(base.I32_wrap_i64(v762)) != int32(1) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776+base.I32_wrap_i64(base.I64_ctz(v764))<<(uint(int32(2))%32))), 0, 4)))
	if v782 == int32(0) {
		goto L114
	} else {
		goto L117
	}
L117:
	;
	v785 = int64(100)
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v782)), 4, 4)))
	v787 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 192, 8)))
	if base.Ui64(v787) <= base.Ui64(v785) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v790 = v785
	goto L120
L119:
	;
	v790 = v787
	goto L120
L120:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 0, 8))) = v790
	goto L114
L121:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 0, 8))) = int64(1)
	goto L123
L122:
	;
	goto L123
L123:
	;
	v799 = v745 + int32(56)
	if base.Ui32(v799) < base.Ui32(v740+v739*int32(56)) {
		v745 = v799
		goto L112
	} else {
		goto L124
	}
L124:
	;
	goto L113
L125:
	;
	v812 = int32(0)
	v815 = v812
	v817 = v812
	goto L126
L126:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v837 = v836 + v815
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 0, 4)))
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 460, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835+v839<<(uint(int32(2))%32))), 0, 4))) = v837
	v847 = v817 + int32(1)
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if base.Ui32(v847) < base.Ui32(v848) {
		v815 = v815 + int32(824)
		v817 = v847
		goto L126
	} else {
		goto L128
	}
L127:
	;
	goto L1
L128:
	;
	goto L127
L129:
	;
	v872 = int32(0)
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4))) = v881
	v883 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8)))
	v884 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
	base.Simd_p_fx319(m, v871, l0)
	v889 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8)))
	v890 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8))) = v890
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 0, 8))) = v889
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 8, 8))) = v884
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 16, 8))) = v883
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 24, 4))) = v880
	v896 = m.G0
	v898 = v896 - int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 24, 4))) = v880
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 16, 8))) = v883
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 8, 8))) = v884
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 0, 8))) = v889
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v903 != 0 {
		goto L133
	} else {
		goto L134
	}
L130:
	;
	goto L131
L131:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 668, 4)))
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989)), 0, 4)))
	v991 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 940, 4))) = v991
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 668, 4))) = v991
	goto L1
L132:
	;
	goto L131
L133:
	;
	v908 = int32(216)
	v909 = int32(0)
	v910 = v872
	v914 = v872
	goto L136
L134:
	;
	v955 = int32(296)
	goto L135
L135:
	;
	if v955 != 0 {
		goto L139
	} else {
		goto L140
	}
L136:
	;
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 32, 4)))
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920+v909)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v916+v908-int32(208))), 0, 4))) = v922
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 36, 4)))
	v928 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926+v910)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924+v908)), 0, 8))) = v928
	v937 = v914 + int32(1)
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if base.Ui32(v937) < base.Ui32(v938) {
		v908 = v908 + int32(824)
		v909 = v909 + int32(4)
		v910 = v910 + int32(8)
		v914 = v937
		goto L136
	} else {
		goto L138
	}
L137:
	;
	v940 = int32(296)
	v955 = v938*v940 + v940
	goto L135
L138:
	;
	goto L137
L139:
	;
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 28, 4)))
	base.MemoryCopy(m, v956, v957, v955)
	goto L141
L140:
	;
	goto L141
L141:
	;
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 244, 4)))
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960)), 4, 4)))
	if v961 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 40, 4)))
	v963 = v960
	v965 = v962
	v966 = v961
	goto L145
L143:
	;
	goto L144
L144:
	;
	goto L132
L145:
	;
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 108, 4))) = v973
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 0, 4)))
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v977)), 4, 4)))
	if v978 != 0 {
		v963 = v977
		v965 = v965 + int32(4)
		v966 = v978
		goto L145
	} else {
		goto L147
	}
L146:
	;
	goto L144
L147:
	;
	goto L146
}
func F__ZN4Time16round_or_set_maxEjPim(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	if base.Ui32(l3) < base.Ui32(int32(500)) {
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v11 = base.I32_div_u_s(l3+int32(500), int32(1000))
		v12 = v7 + v11
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v12
		if base.Ui32(v12) < base.Ui32(int32(1000000)) {
		} else {
			v17 = base.I32_rem_u_s(v12, int32(1000000))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v17
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if base.Ui32(v19) <= base.Ui32(int32(58)) {
				v25 = v19 + int32(1)
			} else {
				v25 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v25
			if base.Ui32(v19) < base.Ui32(int32(59)) {
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if base.Ui32(v29) <= base.Ui32(int32(58)) {
					v35 = v29 + int32(1)
				} else {
					v35 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v35
				if base.Ui32(v29) < base.Ui32(int32(59)) {
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v41 = v39 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v41
					if base.Ui32(v41) < base.Ui32(int32(839)) {
					} else {
						v45, v45__h = 0x3b00000346, 0xf423f0000003b
						base.Simd_p_v128_store(m, l0, int32(12), v45, v45__h)
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v48 | int32(2)
					}
				}
			}
		}
	}
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l1)<<(uint(int32(3))%32))), 18550368, 4)))
	v59 = base.I32_rem_s(v53, v58)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v53 - v59
	if v59 != v53 {
	} else {
		v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
		if v63 == int32(0) {
		} else {
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v66 != 0 {
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v67 != 0 {
				} else {
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if v68 != 0 {
					} else {
						v69 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v69)
					}
				}
			}
		}
	}
	return
}
func F__ZN4TimeC2EP3THDPiRK4Sec9RKNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v26 int64
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v48 int64
	_ = v48
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	if base.Ui64(v18-int64(99991231235960)) < base.Ui64(int64(-99991221235960)) {
		v30 = int32(838)
		v31 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v31
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v31
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(2)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v15)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v17
		v45 = int64(100)
		v46 = base.I64_div_u_s(v18, v45)
		v48 = base.I64_rem_u_s(v46, v45)
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = uint32(v48)
		v51 = base.I64_div_u_s(v18, int64(10000))
		v52 = base.I32_wrap_i64(v51)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v52
		v56 = v18 - v46*v45
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v56)
		v58 = int32(-1)
		v59 = int32(1)
		if base.Ui64(int64(59)) < base.Ui64(v48) {
			v74 = v58
			v75 = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v75
			v77 = v74
		} else {
			if base.Ui64(int64(59)) < base.Ui64(v56) {
				v74 = v58
				v75 = v59
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v75
				v77 = v74
			} else {
				if base.Ui32(int32(999998)) < base.Ui32(v17) {
					v74 = v58
					v75 = v59
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v75
					v77 = v74
				} else {
					v66 = int32(0)
					if base.Ui32(v52) <= base.Ui32(v30) {
						v77 = v66
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(999999)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(253403070523)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v30
						v74 = v66
						v75 = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v75
						v77 = v74
					}
				}
			}
		}
		v79 = v77
	} else {
		if v15&int32(1) != 0 {
			v30 = int32(838)
			v31 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(2)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v15)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v17
			v45 = int64(100)
			v46 = base.I64_div_u_s(v18, v45)
			v48 = base.I64_rem_u_s(v46, v45)
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = uint32(v48)
			v51 = base.I64_div_u_s(v18, int64(10000))
			v52 = base.I32_wrap_i64(v51)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v52
			v56 = v18 - v46*v45
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v56)
			v58 = int32(-1)
			v59 = int32(1)
			if base.Ui64(int64(59)) < base.Ui64(v48) {
				v74 = v58
				v75 = v59
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v75
				v77 = v74
			} else {
				if base.Ui64(int64(59)) < base.Ui64(v56) {
					v74 = v58
					v75 = v59
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v75
					v77 = v74
				} else {
					if base.Ui32(int32(999998)) < base.Ui32(v17) {
						v74 = v58
						v75 = v59
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v75
						v77 = v74
					} else {
						v66 = int32(0)
						if base.Ui32(v52) <= base.Ui32(v30) {
							v77 = v66
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(999999)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(253403070523)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v30
							v74 = v66
							v75 = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v75
							v77 = v74
						}
					}
				}
			}
			v79 = v77
		} else {
			v26 = F_number_to_datetime_or_date(m, v18, v17, l0, int64(33554432), l2)
			mBase = m.M
			v79 = base.I32_wrap_i64(int64(base.Ui64(v26) >> (uint(int64(63)) % 64)))
		}
	}
	if v79 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-2)
	} else {
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v16
	F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m, l0, l1, l2, v13)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		return int32(0)
	} else {
		v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v88 != int32(2) {
		} else {
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			if v91&int32(96) != int32(64) {
			} else {
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
				if base.Ui32(v97) < base.Ui32(int32(500)) {
				} else {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v104 = base.I32_div_u_s(v97+int32(500), int32(1000))
					v105 = v100 + v104
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v105
					if base.Ui32(v105) < base.Ui32(int32(1000000)) {
					} else {
						v110 = base.I32_rem_u_s(v105, int32(1000000))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v110
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						if base.Ui32(v112) <= base.Ui32(int32(58)) {
							v118 = v112 + int32(1)
						} else {
							v118 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v118
						if base.Ui32(v112) < base.Ui32(int32(59)) {
						} else {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if base.Ui32(v122) <= base.Ui32(int32(58)) {
								v128 = v122 + int32(1)
							} else {
								v128 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v128
							if base.Ui32(v122) < base.Ui32(int32(59)) {
							} else {
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v134 = v132 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v134
								if base.Ui32(v134) < base.Ui32(int32(839)) {
								} else {
									v138, v138__h = 0x3b00000346, 0xf423f0000003b
									base.Simd_p_v128_store(m, l0, int32(12), v138, v138__h)
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v141 | int32(2)
								}
							}
						}
					}
				}
				v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 18550368, 4)))
				v152 = base.I32_rem_s(v146, v151)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v146 - v152
				if v152 != v146 {
				} else {
					v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
					if v156 == int32(0) {
					} else {
						v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						if v159 != 0 {
						} else {
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if v160 != 0 {
							} else {
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v161 != 0 {
								} else {
									v162 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v162)
								}
							}
						}
					}
				}
			}
		}
		m.G0 = v13 + int32(16)
		return l0
	}
}
